package httpapi

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type profile struct {
	ID      string                              `json:"id"`
	Name    string                              `json:"name"`
	Engine  string                              `json:"engine"`
	Host    string                              `json:"host"`
	Port    int                                 `json:"port"`
	Manager struct{ Username, Password string } `json:"manager"`
}
type dbInput struct {
	EndpointID string
	Type       string
	profile
	PlanID, TargetID, Username, Password, ConfirmName, NewPassword, AccountType, UserID string
	Rights                                                                              []string
	Value                                                                               string
	TTLSeconds                                                                          int64
}

func (p profile) public() obj {
	return obj{"id": p.ID, "name": p.Name, "engine": p.Engine, "host": p.Host, "port": p.Port, "connected": p.Manager.Password != ""}
}
func (m *module) profiles(write map[string]profile) (map[string]profile, error) {
	file := m.dir + "/connections"
	keyPath := file + ".key"
	out := map[string]profile{}
	if _, e := os.Stat(file); os.IsNotExist(e) && write == nil {
		return out, nil
	}
	key, e := os.ReadFile(keyPath)
	if os.IsNotExist(e) && write != nil {
		key = make([]byte, 32)
		rand.Read(key)
		if e = os.WriteFile(keyPath, key, 0600); e != nil {
			return nil, e
		}
	} else if e != nil {
		return nil, e
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	box, e := cipher.NewGCMWithRandomNonce(block)
	if e != nil {
		return nil, e
	}
	if write != nil {
		b, _ := json.Marshal(write)
		return write, atomicWrite(file, box.Seal(nil, nil, b, nil))
	}
	var b []byte
	if !readJSON(file, &b) {
		return nil, os.ErrInvalid
	}
	plain, e := box.Open(nil, nil, b, nil)
	if e != nil {
		return nil, e
	}
	e = json.Unmarshal(plain, &out)
	return out, e
}
func (m *module) sources() []obj {
	rows := []obj{{"id": "sqlite", "name": "SQLite", "engine": "sqlite", "available": m.ready()}}
	all, _ := m.profiles(nil)
	for _, p := range all {
		rows = append(rows, p.public())
	}
	return rows
}
func (p profile) addr() string { return net.JoinHostPort(p.Host, strconv.Itoa(p.Port)) }
func (p profile) local() bool  { return p.Host == "127.0.0.1" || p.Host == "::1" }
func (p profile) postgres(ctx context.Context, dbName string) (*sql.DB, error) {
	u := url.URL{Scheme: "postgres", Host: p.addr(), Path: "/" + dbName, User: url.UserPassword(p.Manager.Username, p.Manager.Password)}
	mode := "verify-full"
	if p.local() {
		mode = "disable"
	}
	u.RawQuery = "connect_timeout=4&sslmode=" + mode
	db, e := sql.Open("postgres", u.String())
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	if e = db.PingContext(ctx); e != nil {
		db.Close()
		return nil, e
	}
	return db, nil
}
func (p profile) redis() *redis.Client {
	o := &redis.Options{Addr: p.addr(), Username: p.Manager.Username, Password: p.Manager.Password, MaxRetries: -1, DialTimeout: 4 * time.Second}
	if !p.local() {
		o.TLSConfig = &tls.Config{ServerName: p.Host, MinVersion: tls.VersionTLS12}
	}
	return redis.NewClient(o)
}
func (p profile) ping(ctx context.Context, dbName string) bool {
	if p.Engine == "redis" {
		c := p.redis()
		defer c.Close()
		return c.Ping(ctx).Err() == nil
	}
	if p.Engine != "postgresql" {
		conn, e := p.connect(ctx)
		if e != nil {
			return false
		}
		defer conn.close()
		if dbName != "" {
			if !managedName.MatchString(dbName) {
				return false
			}
			if conn.sqlDB != nil {
				_, e = conn.sqlDB.ExecContext(ctx, "USE "+dbName)
				return e == nil
			}
			names, err := conn.list()
			if err != nil {
				return false
			}
			for _, n := range names {
				if n == dbName {
					return true
				}
			}
			return false
		}
		return true
	}
	if dbName == "" {
		dbName = "postgres"
	}
	if !safeName.MatchString(dbName) {
		return false
	}
	db, e := p.postgres(ctx, dbName)
	if e != nil {
		return false
	}
	db.Close()
	return true
}
func (m *module) remote(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	path := r.URL.Path
	id := r.PathValue("id")
	if path == "/_core/databases/discovery" {
		send(w, m.sources())
		return
	}
	if id == "sqlite" {
		if strings.HasSuffix(path, "/endpoints") {
			send(w, []obj{{"kind": "file", "available": m.ready()}})
			return
		}
		if path == "/_core/databases/sqlite" {
			send(w, m.sources()[0])
			return
		}
		fail(w, 422, "Gunakan berkas SQLite.")
		return
	}
	all, e := m.profiles(nil)
	if e != nil {
		fail(w, 503, "Registri profil gagal dibaca.")
		return
	}
	p, exists := all[id]
	if id != "" && !exists {
		w.WriteHeader(404)
		return
	}
	var x dbInput
	if r.Method != "GET" && r.ContentLength != 0 && !body(r, &x) {
		w.WriteHeader(400)
		return
	}
	if path == "/_core/databases/"+id {
		send(w, p.public())
		return
	}
	if strings.HasSuffix(path, "/endpoints") {
		send(w, []obj{{"endpointId": id, "kind": "tcp", "host": p.Host, "port": p.Port}})
		return
	}
	if strings.HasSuffix(path, "/profile") && r.Method == "DELETE" {
		p.Manager.Username = ""
		p.Manager.Password = ""
		all[id] = p
		if _, e = m.profiles(all); e != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
		return
	}
	if id == "" {
		p = x.profile
		p.ID = rand.Text()
		p.Engine = strings.ToLower(p.Engine)
	} else if strings.HasSuffix(path, "/profile") {
		if (x.EndpointID != "" && x.EndpointID != id) || (r.Method == "POST" && x.EndpointID == "") {
			fail(w, 422, "Endpoint tidak sesuai.")
			return
		}
		if (r.Method == "POST") != (p.Manager.Password == "") {
			fail(w, 409, "Status profil berubah. Muat ulang.")
			return
		}
		p.Manager = x.Manager
	}
	allowed := false
	for _, s := range strings.Split(os.Getenv("HL_DB_ENDPOINTS"), ",") {
		if s == p.Engine+"@"+p.addr() {
			allowed = true
		}
	}
	if !allowed || p.Port < 1 || p.Port > 65535 || p.Manager.Password == "" {
		fail(w, 403, "Periksa daftar tujuan operator dan profil pengelola.")
		return
	}
	if id == "" || strings.HasSuffix(path, "/profile") || strings.HasSuffix(path, "/connection-tests") {
		if x.AccountType == "application" && strings.HasSuffix(path, "/connection-tests") {
			p.Manager.Username = x.UserID
			p.Manager.Password = x.Password
		}
		if !p.ping(ctx, x.TargetID) {
			fail(w, 422, "Koneksi database gagal.")
			return
		}
		if strings.HasSuffix(path, "/connection-tests") {
			send(w, obj{"ok": true})
			return
		}
		if p.Name == "" || len(p.Name) > 100 {
			w.WriteHeader(422)
			return
		}
		for _, other := range all {
			if other.ID != p.ID && other.addr() == p.addr() {
				w.WriteHeader(409)
				return
			}
		}
		all[p.ID] = p
		if _, e = m.profiles(all); e != nil {
			w.WriteHeader(503)
			return
		}
		send(w, p.public())
		return
	}
	if p.Engine == "redis" && r.Method == "GET" && path == "/_core/databases/"+id+"/users" {
		m.redisAccess(ctx, w, p, r.URL.Query().Get("targetId"))
		return
	}
	if p.Engine == "redis" && strings.HasPrefix(path, "/_core/databases/"+id+"/users") {
		m.changeACL(ctx, w, r, p, x)
		return
	}
	if p.Engine == "redis" && strings.Contains(path, "/keys") {
		m.redisKeys(ctx, w, r, p, x)
		return
	}
	if p.Engine == "mysql" || p.Engine == "mariadb" || p.Engine == "mongodb" {
		m.catalogs(ctx, w, r, p, x)
		return
	}
	if p.Engine != "postgresql" || strings.Contains(path, "/keys") {
		w.WriteHeader(422)
		return
	}
	m.pg(ctx, w, r, p, x)
}

var managedName = regexp.MustCompile("^hl_[a-z][a-z0-9_]{0,45}$")

func (m *module) redisKeys(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, x dbInput) {
	c := p.redis()
	defer c.Close()
	id := r.PathValue("keyId")
	if id == "" && r.Method == "GET" {
		raw := r.URL.Query().Get("cursor")
		cursor, err := strconv.ParseUint(raw, 10, 64)
		if raw != "" && err != nil {
			fail(w, 400, "Posisi key tidak valid.")
			return
		}
		size := int64(50)
		if raw := r.URL.Query().Get("pageSize"); raw != "" {
			size, err = strconv.ParseInt(raw, 10, 32)
			if err != nil || size < 1 || size > 100 {
				fail(w, 400, "Ukuran halaman harus antara 1 dan 100.")
				return
			}
		}
		names, next, e := c.Scan(ctx, cursor, "hl_*", size).Result()
		if e != nil {
			w.WriteHeader(502)
			return
		}
		rows := []obj{}
		type keyState struct {
			name string
			kind *redis.StatusCmd
			ttl  *redis.DurationCmd
		}
		pending := []keyState{}
		_, e = c.Pipelined(ctx, func(pipe redis.Pipeliner) error {
			for _, n := range names {
				if managedName.MatchString(n) {
					pending = append(pending, keyState{n, pipe.Type(ctx, n), pipe.TTL(ctx, n)})
				}
			}
			return nil
		})
		if e != nil {
			fail(w, 502, "Metadata key tidak tersedia.")
			return
		}
		for _, key := range pending {
			if key.kind.Val() == "none" || key.ttl.Val() == -2 {
				continue
			}
			rows = append(rows, obj{"keyId": key.name, "name": key.name, "type": key.kind.Val(), "ttl": redisSeconds(key.ttl.Val())})
		}
		send(w, obj{"items": rows, "nextCursor": fmt.Sprint(next)})
		return
	}
	if r.Method == "POST" {
		if !managedName.MatchString(x.Name) || x.TTLSeconds < 0 || x.TTLSeconds > 31536000 {
			w.WriteHeader(422)
			return
		}
		kind := strings.ToLower(x.Type)
		ttl := time.Duration(x.TTLSeconds) * time.Second
		switch kind {
		case "", "string":
			if ok, e := c.SetNX(ctx, x.Name, x.Value, ttl).Result(); e != nil || !ok {
				fail(w, 409, "Key tidak dibuat.")
				return
			}
		case "list", "set":
			if x.Value == "" {
				fail(w, 422, "Masukkan nilai awal.")
				return
			}
			err := c.Watch(ctx, func(tx *redis.Tx) error {
				count, err := tx.Exists(ctx, x.Name).Result()
				if err != nil {
					return err
				}
				if count != 0 {
					return os.ErrExist
				}
				_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
					if kind == "list" {
						pipe.RPush(ctx, x.Name, x.Value)
					} else {
						pipe.SAdd(ctx, x.Name, x.Value)
					}
					if ttl > 0 {
						pipe.Expire(ctx, x.Name, ttl)
					}
					return nil
				})
				return err
			}, x.Name)
			if err != nil {
				fail(w, 409, "Key sudah ada, berubah atau tidak dapat dibuat.")
				return
			}
		default:
			fail(w, 422, "Pilih String, List atau Set.")
			return
		}
		send(w, obj{"keyId": x.Name})
		return
	}
	if !managedName.MatchString(id) {
		w.WriteHeader(404)
		return
	}
	dump, e := c.Dump(ctx, id).Result()
	if e != nil {
		w.WriteHeader(404)
		return
	}
	if r.Method == "GET" && !strings.HasSuffix(r.URL.Path, "/removal-plan") {
		kind, err := c.Type(ctx, id).Result()
		ttl, e := c.TTL(ctx, id).Result()
		if err != nil || e != nil {
			fail(w, 502, "Metadata key tidak tersedia.")
			return
		}
		if kind == "none" || ttl == -2 {
			w.WriteHeader(404)
			return
		}
		item := obj{"name": id, "type": kind, "ttl": redisSeconds(ttl), "bytes": len(dump)}
		var count *redis.IntCmd
		switch kind {
		case "list":
			count = c.LLen(ctx, id)
		case "set":
			count = c.SCard(ctx, id)
		case "hash":
			count = c.HLen(ctx, id)
		case "zset":
			count = c.ZCard(ctx, id)
		}
		if count != nil && count.Err() == nil {
			item["count"] = count.Val()
		}
		w.Header().Set("Cache-Control", "private, no-store")
		send(w, item)
		return
	}
	if !m.confirm(w, r, id, fingerprint(dump), false) {
		return
	}
	n, e := c.Eval(ctx, "if redis.call('DUMP',KEYS[1]) == ARGV[1] then return redis.call('DEL',KEYS[1]) else return 0 end", []string{id}, dump).Int()
	if e != nil || n != 1 {
		w.WriteHeader(409)
		return
	}
	w.WriteHeader(204)
}
func (m *module) pg(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, x dbInput) {
	db, e := p.postgres(ctx, "postgres")
	if e != nil {
		fail(w, 502, "Pengelola tidak terhubung.")
		return
	}
	defer db.Close()
	path := r.URL.Path
	if strings.Contains(path, "/catalogs") {
		id := r.PathValue("catalogId")
		if r.Method == "POST" {
			if !managedName.MatchString(x.Name) {
				fail(w, 422, "Nama harus diawali hl_ dan memakai huruf kecil.")
				return
			}
			scope := p.ID + "/create/" + x.Name
			if strings.HasSuffix(path, "/validate") {
				var exists bool
				if db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)", x.Name).Scan(&exists) != nil || exists {
					w.WriteHeader(409)
					return
				}
				key := rand.Text()
				until := time.Now().Add(time.Minute)
				m.plans[key] = plan{token(r), scope, until}
				send(w, obj{"planId": key, "expiresAt": until.Unix()})
				return
			}
			if !m.consume(x.PlanID, r, scope) {
				w.WriteHeader(409)
				return
			}
			name := pq.QuoteIdentifier(x.Name)
			if _, e = db.ExecContext(ctx, "CREATE DATABASE "+name); e != nil {
				fail(w, 409, "Database gagal dibuat.")
				return
			}
			if _, e = db.ExecContext(ctx, "REVOKE ALL ON DATABASE "+name+" FROM PUBLIC"); e != nil {
				fail(w, 409, "Database dibuat, izin PUBLIC perlu diperiksa.")
				return
			}
			send(w, obj{"id": x.Name})
			return
		}
		rows, e := db.QueryContext(ctx, "SELECT d.oid::text,d.datname,pg_get_userbyid(datdba),pg_database_size(d.datname),numbackends FROM pg_database d JOIN pg_stat_database ON datid=d.oid WHERE NOT datistemplate ORDER BY 2")
		if e != nil {
			w.WriteHeader(502)
			return
		}
		defer rows.Close()
		list := []obj{}
		for rows.Next() {
			var oid, n, owner string
			var size int64
			var active int
			if rows.Scan(&oid, &n, &owner, &size, &active) != nil {
				w.WriteHeader(502)
				return
			}
			blocked := !managedName.MatchString(n) || owner != p.Manager.Username || active > 0
			row := obj{"id": n, "name": n, "owner": owner, "bytes": size, "protected": blocked}
			if n == id {
				if strings.HasSuffix(path, "/removal-plan") || r.Method == "DELETE" {
					rows.Close()
					if !m.confirm(w, r, n, oid, blocked) {
						return
					}
					if _, e = db.ExecContext(ctx, "DROP DATABASE "+pq.QuoteIdentifier(n)); e != nil {
						w.WriteHeader(409)
						return
					}
					w.WriteHeader(204)
					return
				}
				catalogObjects(w, r, p, catalogs{}, row)
				return
			}
			list = append(list, row)
		}
		if id != "" {
			w.WriteHeader(404)
			return
		}
		send(w, list)
		return
	}
	if r.Method == "GET" {
		rows, e := db.QueryContext(ctx, "SELECT rolname FROM pg_roles WHERE rolcanlogin AND NOT rolsuper ORDER BY 1")
		if e != nil {
			w.WriteHeader(502)
			return
		}
		list := []obj{}
		names := []string{}
		for rows.Next() {
			var name string
			if rows.Scan(&name) == nil && managedName.MatchString(name) && name != p.Manager.Username {
				names = append(names, name)
			}
		}
		rows.Close()
		if rows.Err() != nil {
			w.WriteHeader(502)
			return
		}
		grants := map[string]map[string][]string{}
		rows, e = db.QueryContext(ctx, "SELECT r.rolname,d.datname,a.privilege_type FROM pg_roles r JOIN pg_database d ON d.datname ~ '^hl_[a-z][a-z0-9_]{0,45}$', aclexplode(d.datacl) a WHERE a.grantee=r.oid AND r.rolcanlogin AND NOT r.rolsuper ORDER BY 1,2,CASE a.privilege_type WHEN 'CONNECT' THEN 0 WHEN 'TEMPORARY' THEN 1 ELSE 2 END")
		if e != nil {
			w.WriteHeader(502)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var user, database, privilege string
			if rows.Scan(&user, &database, &privilege) != nil {
				w.WriteHeader(502)
				return
			}
			if grants[user] == nil {
				grants[user] = map[string][]string{}
			}
			grants[user][database] = append(grants[user][database], privilege)
		}
		if rows.Err() != nil {
			w.WriteHeader(502)
			return
		}
		for _, name := range names {
			roles := []obj{}
			databases := []string{}
			for database := range grants[name] {
				databases = append(databases, database)
			}
			sort.Strings(databases)
			for _, database := range databases {
				roles = append(roles, obj{"db": database, "role": strings.Join(grants[name][database], ", ")})
			}
			list = append(list, obj{"name": name, "id": name, "roles": roles})
		}
		send(w, list)
		return
	}
	user := r.PathValue("userId")
	create := user == ""
	if create {
		user = x.Username
	}
	if !managedName.MatchString(user) || user == p.Manager.Username {
		w.WriteHeader(403)
		return
	}
	role := pq.QuoteIdentifier(user)
	if !create {
		var ok bool
		if db.QueryRowContext(ctx, "SELECT rolcanlogin AND NOT rolsuper AND NOT rolcreaterole AND NOT rolcreatedb AND NOT rolreplication AND NOT rolbypassrls AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=pg_roles.oid) FROM pg_roles WHERE rolname=$1", user).Scan(&ok) != nil || !ok {
			w.WriteHeader(403)
			return
		}
	}
	if strings.HasSuffix(path, "/password-reset") {
		if len(x.NewPassword) < 12 || x.ConfirmName != user {
			w.WriteHeader(422)
			return
		}
		if _, e = db.ExecContext(ctx, "ALTER ROLE "+role+" PASSWORD "+pq.QuoteLiteral(x.NewPassword)); e != nil {
			w.WriteHeader(409)
			return
		}
		if terminatePG(ctx, db, user, "") != nil {
			w.WriteHeader(409)
			return
		}
		w.WriteHeader(204)
		return
	}
	target := r.PathValue("grantId")
	if target == "" {
		target = x.TargetID
	}
	if !managedName.MatchString(target) {
		w.WriteHeader(422)
		return
	}
	if r.Method == "DELETE" {
		if x.ConfirmName != user && r.Header.Get("X-Confirm-Name") != user {
			w.WriteHeader(403)
			return
		}
		if revokePGObjects(ctx, p, target, user, true) != nil {
			w.WriteHeader(409)
			return
		}
	}
	if r.Method == "PATCH" || r.Method == "POST" {
		next := 0
		for _, right := range x.Rights {
			switch strings.ToUpper(right) {
			case "CONNECT":
			case "TEMPORARY":
				next = max(next, 1)
			case "CREATE":
				next = 2
			default:
				fail(w, 422, "Izin tidak didukung.")
				return
			}
		}
		if create {
			if len(x.Password) < 12 {
				w.WriteHeader(422)
				return
			}
			var exists bool
			if db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname=$1)", user).Scan(&exists) != nil || exists {
				w.WriteHeader(409)
				return
			}
		}
		if next < 2 && revokePGObjects(ctx, p, target, user, false) != nil {
			w.WriteHeader(409)
			return
		}
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		w.WriteHeader(503)
		return
	}
	defer tx.Rollback()
	if create {
		if len(x.Password) < 12 {
			w.WriteHeader(422)
			return
		}
		_, e = tx.ExecContext(ctx, "CREATE ROLE "+role+" LOGIN PASSWORD "+pq.QuoteLiteral(x.Password))
		if e != nil {
			w.WriteHeader(409)
			return
		}
	}
	name := pq.QuoteIdentifier(target)
	if r.Method == "DELETE" {
		if x.ConfirmName != user && r.Header.Get("X-Confirm-Name") != user {
			w.WriteHeader(403)
			return
		}
		_, e = tx.ExecContext(ctx, "REVOKE ALL ON DATABASE "+name+" FROM "+role)
	} else {
		rights := []string{"CONNECT"}
		for _, right := range x.Rights {
			switch strings.ToUpper(right) {
			case "CONNECT":
			case "TEMPORARY", "CREATE":
				rights = append(rights, strings.ToUpper(right))
			default:
				fail(w, 422, "Izin tidak didukung.")
				return
			}
		}
		_, e = tx.ExecContext(ctx, "REVOKE ALL ON DATABASE "+name+" FROM "+role)
		if e == nil {
			_, e = tx.ExecContext(ctx, "GRANT "+strings.Join(rights, ",")+" ON DATABASE "+name+" TO "+role)
		}
	}
	if e != nil || tx.Commit() != nil {
		w.WriteHeader(409)
		return
	}
	if r.Method == "DELETE" {
		if terminatePG(ctx, db, user, target) != nil {
			w.WriteHeader(409)
			return
		}
		w.WriteHeader(204)
		return
	}
	send(w, obj{"userId": user, "grantId": target})
}

func revokePGObjects(ctx context.Context, p profile, database, user string, full bool) error {
	db, e := p.postgres(ctx, database)
	if e != nil {
		return e
	}
	defer db.Close()
	if pgPublicExcess(ctx, db, database, full) {
		return os.ErrPermission
	}
	if !full {
		var owned int
		owner := "(SELECT oid FROM pg_roles WHERE rolname=$1)"
		query := "SELECT COUNT(*) FROM (SELECT 1 FROM pg_database WHERE datname=$2 AND datdba=" + owner +
			" UNION ALL SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.relowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace WHERE f.proowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_namespace WHERE nspowner=" + owner + " AND nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace WHERE t.typowner=" + owner + " AND t.typelem=0 AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_extension WHERE extowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_publication WHERE pubowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_subscription WHERE subowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_event_trigger WHERE evtowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_foreign_data_wrapper WHERE fdwowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_foreign_server WHERE srvowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_language WHERE lanowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_tablespace WHERE spcowner=" + owner +
			" UNION ALL SELECT 1 FROM pg_collation c JOIN pg_namespace n ON n.oid=c.collnamespace WHERE c.collowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_conversion c JOIN pg_namespace n ON n.oid=c.connamespace WHERE c.conowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_operator o JOIN pg_namespace n ON n.oid=o.oprnamespace WHERE o.oprowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_opclass o JOIN pg_namespace n ON n.oid=o.opcnamespace WHERE o.opcowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_opfamily o JOIN pg_namespace n ON n.oid=o.opfnamespace WHERE o.opfowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_ts_config c JOIN pg_namespace n ON n.oid=c.cfgnamespace WHERE c.cfgowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_ts_dict d JOIN pg_namespace n ON n.oid=d.dictnamespace WHERE d.dictowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'" +
			" UNION ALL SELECT 1 FROM pg_statistic_ext s JOIN pg_namespace n ON n.oid=s.stxnamespace WHERE s.stxowner=" + owner + " AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$') owned"
		if db.QueryRowContext(ctx, query, user, database).Scan(&owned) != nil || owned > 0 {
			return os.ErrPermission
		}
	}
	role := pq.QuoteIdentifier(user)
	rows, e := db.QueryContext(ctx, "SELECT m.oid::text,m.lomowner=(SELECT oid FROM pg_roles WHERE rolname=$1) FROM pg_largeobject_metadata m WHERE m.lomowner=(SELECT oid FROM pg_roles WHERE rolname=$1) OR EXISTS(SELECT 1 FROM aclexplode(m.lomacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1))", user)
	if e != nil {
		return e
	}
	objects := []uint64{}
	for rows.Next() {
		var oid string
		var owned bool
		if rows.Scan(&oid, &owned) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		if owned {
			rows.Close()
			return os.ErrPermission
		}
		parsed, e := strconv.ParseUint(oid, 10, 32)
		if e != nil {
			rows.Close()
			return os.ErrInvalid
		}
		objects = append(objects, parsed)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, oid := range objects {
		if _, e = db.ExecContext(ctx, "REVOKE ALL ON LARGE OBJECT "+strconv.FormatUint(oid, 10)+" FROM "+role); e != nil {
			return e
		}
	}
	if len(objects) > 0 {
		var residue int
		if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pg_largeobject_metadata m, aclexplode(m.lomacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", user).Scan(&residue) != nil || residue != 0 {
			return os.ErrPermission
		}
	}
	queries := []struct {
		find   string
		revoke string
	}{}
	if full {
		queries = []struct {
			find   string
			revoke string
		}{
			{"SELECT DISTINCT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE ALL ON ALL TABLES IN SCHEMA %s FROM " + role},
			{"SELECT DISTINCT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND c.relkind='S' AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE ALL ON ALL SEQUENCES IN SCHEMA %s FROM " + role},
			{"SELECT DISTINCT n.nspname FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace, aclexplode(f.proacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE ALL ON ALL FUNCTIONS IN SCHEMA %s FROM " + role},
			{"SELECT n.nspname FROM pg_namespace n, aclexplode(n.nspacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE ALL ON SCHEMA %s FROM " + role},
		}
	} else {
		queries = []struct {
			find   string
			revoke string
		}{
			{"SELECT DISTINCT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace LEFT JOIN pg_attribute at ON at.attrelid=c.oid, aclexplode(COALESCE(c.relacl,at.attacl)) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND a.privilege_type IN ('INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER') AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER ON ALL TABLES IN SCHEMA %s FROM " + role},
			{"SELECT DISTINCT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND c.relkind='S' AND a.privilege_type IN ('UPDATE','USAGE') AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE UPDATE,USAGE ON ALL SEQUENCES IN SCHEMA %s FROM " + role},
			{"SELECT DISTINCT n.nspname FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace, aclexplode(f.proacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND a.privilege_type='EXECUTE' AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA %s FROM " + role},
			{"SELECT n.nspname FROM pg_namespace n, aclexplode(n.nspacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND a.privilege_type='CREATE' AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", "REVOKE CREATE ON SCHEMA %s FROM " + role},
		}
	}
	for _, q := range queries {
		rows, e := db.QueryContext(ctx, q.find, user)
		if e != nil {
			return e
		}
		schemas := []string{}
		for rows.Next() {
			var schema string
			if rows.Scan(&schema) != nil {
				rows.Close()
				return os.ErrInvalid
			}
			schemas = append(schemas, schema)
		}
		if e = rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()
		for _, schema := range schemas {
			if _, e = db.ExecContext(ctx, fmt.Sprintf(q.revoke, pq.QuoteIdentifier(schema))); e != nil {
				return e
			}
		}
	}
	rows, e = db.QueryContext(ctx, "SELECT n.nspname,c.relname,at.attname,a.privilege_type FROM pg_attribute at JOIN pg_class c ON c.oid=at.attrelid JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(at.attacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'"+map[bool]string{true: "", false: " AND a.privilege_type IN ('INSERT','UPDATE','DELETE','REFERENCES')"}[full], user)
	if e != nil {
		return e
	}
	type columnGrant struct{ schema, table, column, privilege string }
	columnGrants := []columnGrant{}
	for rows.Next() {
		var grant columnGrant
		if rows.Scan(&grant.schema, &grant.table, &grant.column, &grant.privilege) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		columnGrants = append(columnGrants, grant)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, grant := range columnGrants {
		if _, e = db.ExecContext(ctx, "REVOKE "+grant.privilege+" ("+pq.QuoteIdentifier(grant.column)+") ON "+pq.QuoteIdentifier(grant.schema)+"."+pq.QuoteIdentifier(grant.table)+" FROM "+role); e != nil {
			return e
		}
	}
	rows, e = db.QueryContext(ctx, "SELECT DISTINCT n.nspname,t.typname FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace, aclexplode(t.typacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND t.typelem=0 AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$'", user)
	if e != nil {
		return e
	}
	types := [][2]string{}
	for rows.Next() {
		var schema, name string
		if rows.Scan(&schema, &name) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		types = append(types, [2]string{schema, name})
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, item := range types {
		if _, e = db.ExecContext(ctx, "REVOKE ALL ON TYPE "+pq.QuoteIdentifier(item[0])+"."+pq.QuoteIdentifier(item[1])+" FROM "+role); e != nil {
			return e
		}
	}
	rows, e = db.QueryContext(ctx, "SELECT DISTINCT pg_get_userbyid(d.defaclrole),COALESCE(n.nspname,''),d.defaclobjtype::text FROM pg_default_acl d LEFT JOIN pg_namespace n ON n.oid=d.defaclnamespace, aclexplode(d.defaclacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", user)
	if e != nil {
		return e
	}
	type defaultGrant struct{ owner, schema, kind string }
	defaults := []defaultGrant{}
	for rows.Next() {
		var grant defaultGrant
		if rows.Scan(&grant.owner, &grant.schema, &grant.kind) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		defaults = append(defaults, grant)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	kinds := map[string]string{"r": "TABLES", "S": "SEQUENCES", "f": "FUNCTIONS", "T": "TYPES", "n": "SCHEMAS"}
	for _, grant := range defaults {
		kind, ok := kinds[grant.kind]
		if !ok || grant.owner == "" {
			return os.ErrInvalid
		}
		statement := "ALTER DEFAULT PRIVILEGES FOR ROLE " + pq.QuoteIdentifier(grant.owner)
		if grant.schema != "" {
			statement += " IN SCHEMA " + pq.QuoteIdentifier(grant.schema)
		}
		if _, e = db.ExecContext(ctx, statement+" REVOKE ALL ON "+kind+" FROM "+role); e != nil {
			return e
		}
	}
	rows, e = db.QueryContext(ctx, "SELECT DISTINCT p.parname FROM pg_parameter_acl p, aclexplode(p.paracl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", user)
	if e != nil {
		return e
	}
	parameters := []string{}
	for rows.Next() {
		var name string
		if rows.Scan(&name) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		parameters = append(parameters, name)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, name := range parameters {
		if !regexp.MustCompile(`^[a-z_][a-z0-9_]*(\.[a-z_][a-z0-9_]*)?$`).MatchString(name) {
			return os.ErrInvalid
		}
		if _, e = db.ExecContext(ctx, "REVOKE SET, ALTER SYSTEM ON PARAMETER "+name+" FROM "+role); e != nil {
			return e
		}
	}
	if len(parameters) > 0 {
		var residue int
		if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pg_parameter_acl p, aclexplode(p.paracl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", user).Scan(&residue) != nil || residue != 0 {
			return os.ErrPermission
		}
	}
	for _, item := range []struct{ find, revoke string }{
		{"SELECT f.fdwname FROM pg_foreign_data_wrapper f, aclexplode(f.fdwacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", "REVOKE ALL ON FOREIGN DATA WRAPPER %s FROM " + role},
		{"SELECT v.srvname FROM pg_foreign_server v, aclexplode(v.srvacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", "REVOKE ALL ON FOREIGN SERVER %s FROM " + role},
		{"SELECT l.lanname FROM pg_language l, aclexplode(l.lanacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", "REVOKE ALL ON LANGUAGE %s FROM " + role},
		{"SELECT t.spcname FROM pg_tablespace t, aclexplode(t.spcacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", "REVOKE ALL ON TABLESPACE %s FROM " + role},
	} {
		rows, e = db.QueryContext(ctx, item.find, user)
		if e != nil {
			return e
		}
		names := []string{}
		for rows.Next() {
			var name string
			if rows.Scan(&name) != nil {
				rows.Close()
				return os.ErrInvalid
			}
			names = append(names, name)
		}
		if e = rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()
		for _, name := range names {
			if _, e = db.ExecContext(ctx, fmt.Sprintf(item.revoke, pq.QuoteIdentifier(name))); e != nil {
				return e
			}
		}
		if len(names) > 0 {
			var residue int
			if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+item.find+") residue", user).Scan(&residue) != nil || residue != 0 {
				return os.ErrPermission
			}
		}
	}
	return nil
}

func terminatePG(ctx context.Context, db *sql.DB, user, database string) error {
	rows, e := db.QueryContext(ctx, "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE usename=$1 AND pid<>pg_backend_pid() AND ($2='' OR datname=$2)", user, database)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var ok bool
		if rows.Scan(&ok) != nil || !ok {
			return os.ErrPermission
		}
	}
	return rows.Err()
}

func redisSeconds(v time.Duration) int64 {
	if v < 0 {
		return -1
	}
	return int64(v / time.Second)
}

func (m *module) redisAccess(ctx context.Context, w http.ResponseWriter, p profile, target string) {
	if target != "" && !managedName.MatchString(target) {
		fail(w, 422, "Nama key tidak valid.")
		return
	}
	c := p.redis()
	defer c.Close()
	users, err := c.Do(ctx, "ACL", "USERS").StringSlice()
	if err != nil {
		fail(w, 503, "Daftar ACL tidak tersedia. Periksa izin pengelola Redis.")
		return
	}
	rows := []obj{}
	for _, name := range users {
		if !managedName.MatchString(name) || name == p.Manager.Username {
			continue
		}
		if len(rows) >= 100 {
			fail(w, 422, "Daftar ACL melebihi batas 100 akun terkelola.")
			return
		}
		var a aclAccount
		managed := readJSON(m.aclFile(p, name), &a)
		rows = append(rows, obj{"userId": name, "name": name, "managed": managed, "targetId": a.Target, "access": a.Right})
	}
	if target != "" && len(rows) > 0 {
		pipe := c.Pipeline()
		checks := make([][2]*redis.StringCmd, len(rows))
		for i, row := range rows {
			user := row["name"].(string)
			checks[i] = [2]*redis.StringCmd{pipe.ACLDryRun(ctx, user, "GET", target), pipe.ACLDryRun(ctx, user, "SET", target, "")}
		}
		_, _ = pipe.Exec(ctx)
		for i, pair := range checks {
			rights := []string{}
			for j, cmd := range pair {
				v, e := cmd.Result()
				if e == nil && v == "OK" {
					rights = append(rights, []string{"GET", "SET"}[j])
					continue
				}
				if e != nil || !(strings.HasPrefix(v, "This user has no permissions ") || strings.HasPrefix(v, "User "+rows[i]["name"].(string)+" has no permissions ")) {
					fail(w, 503, "Tidak dapat memeriksa ACL. Pastikan Redis mendukung ACL DRYRUN dan pengelola memiliki izin.")
					return
				}
			}
			rows[i]["rights"] = rights
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	send(w, obj{"items": rows, "targetId": target, "editable": p.local() && os.Getenv("HL_REDIS_ACL") == "1"})
}

func pgPublicExcess(ctx context.Context, db *sql.DB, database string, full bool) bool {
	dbRights := "'CREATE','TEMPORARY'"
	if full {
		dbRights = "'CONNECT','CREATE','TEMPORARY'"
	}
	queries := []string{
		"SELECT COUNT(*) FROM pg_database d, aclexplode(d.datacl) a WHERE d.datname=$1 AND a.grantee=0 AND a.privilege_type IN (" + dbRights + ")",
		"SELECT COUNT(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=0 AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type IN ('INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER')",
		"SELECT COUNT(*) FROM pg_namespace n, aclexplode(n.nspacl) a WHERE a.grantee=0 AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type='CREATE'",
		"SELECT COUNT(*) FROM pg_largeobject_metadata m, aclexplode(m.lomacl) a WHERE a.grantee=0 AND a.privilege_type='UPDATE'",
		"SELECT COUNT(*) FROM pg_attribute at JOIN pg_class c ON c.oid=at.attrelid JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(at.attacl) a WHERE a.grantee=0 AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type IN ('INSERT','UPDATE','REFERENCES')",
		"SELECT COUNT(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=0 AND c.relkind='S' AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type IN ('USAGE','UPDATE')",
		"SELECT COUNT(*) FROM pg_default_acl d LEFT JOIN pg_namespace n ON n.oid=d.defaclnamespace, aclexplode(d.defaclacl) a WHERE a.grantee=0 AND (d.defaclnamespace=0 OR (n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$')) AND ((d.defaclobjtype='r' AND a.privilege_type IN ('INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER')) OR (d.defaclobjtype='S' AND a.privilege_type IN ('USAGE','UPDATE')) OR (d.defaclobjtype='n' AND a.privilege_type='CREATE'))",
		"SELECT COUNT(*) FROM pg_parameter_acl p, aclexplode(p.paracl) a WHERE a.grantee=0 AND a.privilege_type IN ('SET','ALTER SYSTEM')",
		"SELECT COUNT(*) FROM pg_foreign_data_wrapper f, aclexplode(f.fdwacl) a WHERE a.grantee=0 AND a.privilege_type='USAGE'",
		"SELECT COUNT(*) FROM pg_foreign_server v, aclexplode(v.srvacl) a WHERE a.grantee=0 AND a.privilege_type='USAGE'",
		"SELECT COUNT(*) FROM pg_tablespace t, aclexplode(t.spcacl) a WHERE a.grantee=0 AND a.privilege_type='CREATE'",
	}
	if !full {
		queries = append(queries, "SELECT COUNT(*) FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace WHERE n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND (f.provolatile='v' OR f.prosecdef) AND (f.proacl IS NULL OR EXISTS(SELECT 1 FROM aclexplode(f.proacl) a WHERE a.grantee=0 AND a.privilege_type='EXECUTE'))")
		queries = append(queries, "SELECT COUNT(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=0 AND c.relkind IN ('r','p','v','m','f') AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type='SELECT'")
		queries = append(queries, "SELECT COUNT(*) FROM pg_attribute at JOIN pg_class c ON c.oid=at.attrelid JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(at.attacl) a WHERE a.grantee=0 AND at.attnum>0 AND NOT at.attisdropped AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type='SELECT'")
		queries = append(queries, "SELECT COUNT(*) FROM pg_default_acl d LEFT JOIN pg_namespace n ON n.oid=d.defaclnamespace, aclexplode(d.defaclacl) a WHERE a.grantee=0 AND (d.defaclnamespace=0 OR (n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$')) AND d.defaclobjtype='r' AND a.privilege_type='SELECT'")
		queries = append(queries, "SELECT COUNT(*) FROM pg_largeobject_metadata m, aclexplode(m.lomacl) a WHERE a.grantee=0 AND a.privilege_type='SELECT'")
		queries = append(queries, "SELECT COUNT(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace, aclexplode(c.relacl) a WHERE a.grantee=0 AND c.relkind='S' AND n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$' AND a.privilege_type='SELECT'")
		queries = append(queries, "SELECT COUNT(*) FROM pg_default_acl d LEFT JOIN pg_namespace n ON n.oid=d.defaclnamespace, aclexplode(d.defaclacl) a WHERE a.grantee=0 AND (d.defaclnamespace=0 OR (n.nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND n.nspname !~ '^pg_(temp|toast_temp)_[0-9]+$')) AND d.defaclobjtype='S' AND a.privilege_type='SELECT'")
	}
	for i, q := range queries {
		var n int
		var e error
		if i == 0 {
			e = db.QueryRowContext(ctx, q, database).Scan(&n)
		} else {
			e = db.QueryRowContext(ctx, q).Scan(&n)
		}
		if e != nil || n > 0 {
			return true
		}
	}
	return false
}
