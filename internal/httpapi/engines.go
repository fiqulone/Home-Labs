package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http"
	"os"
	"strings"
	"time"
)

type catalogs struct {
	list    func() ([]string, error)
	create  func(string) error
	close   func()
	sqlDB   *sql.DB
	mongoDB *mongo.Client
}

func (p profile) connect(ctx context.Context) (catalogs, error) {
	switch p.Engine {
	case "mysql", "mariadb":
		cfg := mysql.NewConfig()
		cfg.Net = "tcp"
		cfg.Addr = p.addr()
		cfg.User = p.Manager.Username
		cfg.Passwd = p.Manager.Password
		cfg.Timeout = 5 * time.Second
		if !p.local() {
			cfg.TLSConfig = "true"
		}
		connector, e := mysql.NewConnector(cfg)
		if e != nil {
			return catalogs{}, e
		}
		db := sql.OpenDB(connector)
		if e = db.PingContext(ctx); e != nil {
			db.Close()
			return catalogs{}, e
		}
		return catalogs{func() ([]string, error) {
			rows, e := db.QueryContext(ctx, "SHOW DATABASES")
			if e != nil {
				return nil, e
			}
			defer rows.Close()
			names := []string{}
			for rows.Next() {
				var n string
				if e = rows.Scan(&n); e != nil {
					return nil, e
				}
				names = append(names, n)
			}
			return names, rows.Err()
		}, func(n string) error {
			if !managedName.MatchString(n) {
				return os.ErrInvalid
			}
			_, e := db.ExecContext(ctx, "CREATE DATABASE "+n+" CHARACTER SET utf8mb4")
			return e
		}, func() { db.Close() }, db, nil}, nil
	case "mongodb":
		cfg := options.Client().SetHosts([]string{p.addr()}).SetDirect(true).SetServerSelectionTimeout(5 * time.Second).SetAuth(options.Credential{Username: p.Manager.Username, Password: p.Manager.Password, AuthSource: "admin"})
		if !p.local() {
			cfg.SetTLSConfig(&tls.Config{ServerName: p.Host, MinVersion: tls.VersionTLS12})
		}
		client, e := mongo.Connect(cfg)
		if e != nil {
			return catalogs{}, e
		}
		closeDB := func() { client.Disconnect(ctx) }
		if e = client.Ping(ctx, nil); e != nil {
			closeDB()
			return catalogs{}, e
		}
		return catalogs{func() ([]string, error) { return client.ListDatabaseNames(ctx, bson.D{}) }, func(n string) error {
			if !managedName.MatchString(n) {
				return os.ErrInvalid
			}
			return client.Database(n).CreateCollection(ctx, "home_labs")
		}, closeDB, nil, client}, nil
	}
	return catalogs{}, os.ErrInvalid
}
func (m *module) catalogs(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, x dbInput) {
	if !strings.Contains(r.URL.Path, "/catalogs") && !strings.Contains(r.URL.Path, "/users") {
		fail(w, 422, "Operasi tidak tersedia untuk mesin ini.")
		return
	}
	conn, e := p.connect(ctx)
	if e != nil {
		w.WriteHeader(502)
		return
	}
	defer conn.close()
	if strings.Contains(r.URL.Path, "/users") {
		m.accounts(ctx, w, r, p, x, conn)
		return
	}
	names, e := conn.list()
	if e != nil {
		w.WriteHeader(502)
		return
	}
	if r.Method == "POST" {
		if !managedName.MatchString(x.Name) {
			fail(w, 422, "Gunakan awalan hl_ dan huruf kecil.")
			return
		}
		for _, n := range names {
			if strings.EqualFold(x.Name, n) {
				w.WriteHeader(409)
				return
			}
		}
		scope := "create/" + p.ID + "/" + x.Name
		if strings.HasSuffix(r.URL.Path, "/validate") {
			key := rand.Text()
			m.plans[key] = plan{token(r), scope, time.Now().Add(time.Minute)}
			send(w, obj{"planId": key})
			return
		}
		if !m.consume(x.PlanID, r, scope) || conn.create(x.Name) != nil {
			w.WriteHeader(409)
			return
		}
		if atomicWrite(m.catalogFile(p, x.Name), rand.Text()) != nil {
			fail(w, 503, "Database dibuat, tetapi identitasnya belum tercatat. Penghapusan diblokir.")
			return
		}
		send(w, obj{"id": x.Name})
		return
	}
	var details map[string]obj
	if conn.sqlDB != nil && r.Method == "GET" && !strings.HasSuffix(r.URL.Path, "/removal-plan") {
		details, _ = sqlDetails(ctx, conn.sqlDB)
	}
	id := r.PathValue("catalogId")
	rows := []obj{}
	for _, name := range names {
		row := obj{"name": name, "id": name, "protected": true, "managed": managedName.MatchString(name) && regular(m.catalogFile(p, name))}
		for k, v := range details[name] {
			row[k] = v
		}
		if name == id {
			if strings.HasSuffix(r.URL.Path, "/removal-plan") || r.Method == "DELETE" {
				m.removeEmpty(ctx, w, r, p, conn, name)
				return
			}
			catalogObjects(w, r, p, conn, row)
			return
		}
		rows = append(rows, row)
	}
	if id != "" {
		w.WriteHeader(404)
		return
	}
	send(w, rows)
}
