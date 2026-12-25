package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func startMongo63(t *testing.T) int {
	t.Helper()
	bin := os.Getenv("HL_TEST_MONGOD")
	if bin == "" {
		var e error
		bin, e = exec.LookPath("mongod")
		if e != nil {
			t.Skip("MongoDB tidak tersedia")
		}
	}
	dir := t.TempDir()
	port := freePort62(t)
	cmd := exec.Command(bin, "--dbpath", dir, "--bind_ip", "127.0.0.1", "--port", strconv.Itoa(port), "--auth", "--wiredTigerCacheSizeGB", "0.25", "--quiet")
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			<-done
		}
	})
	ctx := context.Background()
	deadline := time.Now().Add(30 * time.Second)
	for {
		c, e := mongo.Connect(options.Client().SetHosts([]string{"127.0.0.1:" + strconv.Itoa(port)}).SetDirect(true).SetServerSelectionTimeout(2 * time.Second))
		if e == nil {
			e = c.Ping(ctx, nil)
			if e == nil {
				e = c.Database("admin").RunCommand(ctx, bson.D{{Key: "createUser", Value: "manager63"}, {Key: "pwd", Value: "manager-pass-63"}, {Key: "roles", Value: bson.A{"root"}}}).Err()
				c.Disconnect(ctx)
				if e == nil {
					return port
				}
				t.Fatal("bootstrap manager", e)
			}
			c.Disconnect(ctx)
		}
		if time.Now().After(deadline) {
			t.Fatal("mongod tidak siap", e)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestMongoSession63(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "mg63", Engine: "mongodb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager63"
	p.Manager.Password = "manager-pass-63"
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	if e = conn.create("hl_db63"); e != nil {
		t.Fatal(e)
	}
	if _, e = conn.mongoDB.Database("hl_db63").Collection("catatan").InsertOne(ctx, bson.M{"v": "isi-63"}); e != nil {
		t.Fatal(e)
	}
	call := func(method, path, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.accounts(ctx, w, r, p, x, conn)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
	}
	call("POST", "/_core/databases/mg63/users", "", "", dbInput{Username: "hl_user63", Password: "password-awal-63", TargetID: "hl_db63", Rights: []string{"readWrite"}}, 200)
	userConn := func(password string) catalogs {
		t.Helper()
		up := p
		up.Manager.Username = "hl_user63"
		up.Manager.Password = password
		c, e := up.connect(ctx)
		if e != nil {
			t.Fatal("koneksi pengguna", e)
		}
		return c
	}
	c := userConn("password-awal-63")
	col := c.mongoDB.Database("hl_db63").Collection("catatan")
	if n, e := col.CountDocuments(ctx, bson.M{}); e != nil || n != 1 {
		t.Fatal("baca awal", n, e)
	}
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-awal"}); e != nil {
		t.Fatal("tulis awal", e)
	}
	call("PATCH", "/_core/databases/mg63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{Rights: []string{"read"}}, 200)
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-ditolak"}); e == nil {
		t.Fatal("tulis lolos di koneksi lama sesudah turun hak")
	}
	if _, e = col.CountDocuments(ctx, bson.M{}); e != nil {
		t.Fatal("baca ditolak sesudah turun hak", e)
	}
	call("PATCH", "/_core/databases/mg63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{Rights: []string{"readWrite"}}, 200)
	call("POST", "/_core/databases/mg63/users/hl_user63/password-reset", "hl_user63", "", dbInput{ConfirmName: "hl_user63", NewPassword: "password-baru-63"}, 204)
	if _, e = col.CountDocuments(ctx, bson.M{}); e == nil {
		t.Fatal("koneksi lama masih terautentikasi sesudah reset")
	}
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-lama"}); e == nil {
		t.Fatal("tulis koneksi lama lolos sesudah reset")
	}
	c.close()
	old := p
	old.Manager.Username = "hl_user63"
	old.Manager.Password = "password-awal-63"
	if oc, e := old.connect(ctx); e == nil {
		oc.close()
		t.Fatal("kata sandi lama lolos sesudah reset")
	}
	c = userConn("password-baru-63")
	defer c.close()
	col = c.mongoDB.Database("hl_db63").Collection("catatan")
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-baru"}); e != nil {
		t.Fatal("peran tidak utuh sesudah reset", e)
	}
	call("DELETE", "/_core/databases/mg63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{ConfirmName: "hl_user63"}, 204)
	if _, e = col.CountDocuments(ctx, bson.M{}); e == nil {
		t.Fatal("baca lolos di koneksi lama sesudah revoke")
	}
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-revoke"}); e == nil {
		t.Fatal("tulis lolos di koneksi lama sesudah revoke")
	}
}

func TestSQLPartialGrant63(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my63", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db63",
		"CREATE TABLE hl_db63.catatan63(v VARCHAR(50))",
		"CREATE TABLE hl_db63.rahasia63(v VARCHAR(50))",
		"INSERT INTO hl_db63.catatan63 VALUES('isi-63')",
		"INSERT INTO hl_db63.rahasia63 VALUES('rahasia-63')",
		"CREATE PROCEDURE hl_db63.halo63() SELECT 1",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db63"}, nil }, sqlDB: manager}
	call := func(method, path, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.accounts(ctx, w, r, p, x, cat)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
	}
	call("POST", "/_core/databases/my63/users", "", "", dbInput{Username: "hl_user63", Password: "password-awal-63", TargetID: "hl_db63", Rights: []string{"readWrite"}}, 200)
	for _, q := range []string{
		"GRANT INSERT ON hl_db63.rahasia63 TO 'hl_user63'@'127.0.0.1'",
		"GRANT SELECT (v), UPDATE (v) ON hl_db63.rahasia63 TO 'hl_user63'@'127.0.0.1'",
		"GRANT EXECUTE ON PROCEDURE hl_db63.halo63 TO 'hl_user63'@'127.0.0.1'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	permissions, e := sqlPermissions(ctx, manager)
	if e != nil {
		t.Fatal(e)
	}
	seen := false
	for _, grant := range permissions["hl_user63"] {
		if grant["table"] == "rahasia63" && strings.Contains(grant["role"].(string), "INSERT") {
			seen = true
		}
	}
	if !seen {
		t.Fatal("grant tabel parsial tidak tampil", permissions["hl_user63"])
	}
	call("PATCH", "/_core/databases/my63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user63", "password-awal-63", "hl_db63")
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM catatan63").Scan(&value) != nil || value != "isi-63" {
		t.Fatal("baca sesudah turun hak", value)
	}
	if _, e = db.ExecContext(ctx, "INSERT INTO rahasia63 VALUES('tulis-parsial')"); e == nil {
		t.Fatal("INSERT tabel parsial lolos sesudah turun hak")
	}
	if _, e = db.ExecContext(ctx, "UPDATE rahasia63 SET v='ubah-parsial'"); e == nil {
		t.Fatal("UPDATE kolom parsial lolos sesudah turun hak")
	}
	db.Close()
	if _, e = manager.ExecContext(ctx, "GRANT SELECT ON hl_db63.rahasia63 TO 'hl_user63'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("DELETE", "/_core/databases/my63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{ConfirmName: "hl_user63"}, 204)
	db = sql62(t, port, "hl_user63", "password-awal-63", "")
	defer db.Close()
	if db.QueryRowContext(ctx, "SELECT v FROM hl_db63.catatan63").Scan(&value) == nil {
		t.Fatal("baca database lolos sesudah revoke")
	}
	if db.QueryRowContext(ctx, "SELECT v FROM hl_db63.rahasia63").Scan(&value) == nil {
		t.Fatal("baca tabel parsial lolos sesudah revoke")
	}
	if _, e = db.ExecContext(ctx, "CALL hl_db63.halo63()"); e == nil {
		t.Fatal("EXECUTE prosedur parsial lolos sesudah revoke")
	}
	for _, table := range []string{"mysql.db", "mysql.tables_priv", "mysql.columns_priv", "mysql.procs_priv"} {
		var count int
		if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE User='hl_user63' AND Db LIKE 'hl%'").Scan(&count) != nil || count != 0 {
			t.Fatal("residu grant", table, count)
		}
	}
}

func startMySQL63(t *testing.T) int {
	t.Helper()
	bin := os.Getenv("HL_TEST_MYSQLD")
	if bin == "" {
		var e error
		bin, e = exec.LookPath("mysqld")
		if e != nil {
			t.Skip("MySQL tidak tersedia")
		}
	}
	env := os.Environ()
	if lib := os.Getenv("HL_TEST_MYSQL_LIB"); lib != "" {
		env = append(env, "LD_LIBRARY_PATH="+lib)
	}
	version := exec.Command(bin, "--version")
	version.Env = env
	out, e := version.CombinedOutput()
	if e != nil || strings.Contains(string(out), "MariaDB") || !strings.Contains(string(out), "MySQL") {
		t.Skip("mysqld bukan MySQL 8:", string(out))
	}
	dir := t.TempDir()
	basedir := filepath.Dir(filepath.Dir(bin))
	init := exec.Command(bin, "--no-defaults", "--basedir="+basedir, "--initialize-insecure", "--datadir="+dir+"/data", "--user=root")
	init.Env = env
	if out, e = init.CombinedOutput(); e != nil {
		t.Fatalf("initialize %v %s", e, out)
	}
	if e := os.WriteFile(dir+"/init.sql", []byte("CREATE USER 'root'@'127.0.0.1' IDENTIFIED BY ''; GRANT ALL PRIVILEGES ON *.* TO 'root'@'127.0.0.1' WITH GRANT OPTION;"), 0600); e != nil {
		t.Fatal(e)
	}
	port := freePort62(t)
	log, e := os.Create(dir + "/log")
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	cmd := exec.Command(bin, "--no-defaults", "--basedir="+basedir, "--user=root", "--datadir="+dir+"/data", "--port="+strconv.Itoa(port), "--bind-address=127.0.0.1", "--socket="+dir+"/my.sock", "--pid-file="+dir+"/my.pid", "--skip-name-resolve", "--mysqlx=OFF", "--init-file="+dir+"/init.sql", "--innodb-buffer-pool-size=16M", "--innodb-log-file-size=4M")
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = log, log
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			cmd.Process.Kill()
			<-done
		}
	})
	deadline := time.Now().Add(30 * time.Second)
	for {
		db := sql62(t, port, "root", "", "")
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		e := db.PingContext(ctx)
		cancel()
		db.Close()
		if e == nil {
			return port
		}
		if time.Now().After(deadline) {
			b, _ := os.ReadFile(dir + "/log")
			t.Fatalf("mysqld tidak siap %v %s", e, b)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func TestMySQL8CatalogPartial63(t *testing.T) {
	recipes, e := os.ReadFile("recipes.json")
	if e != nil {
		t.Fatal(e)
	}
	var catalog map[string]struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	}
	if json.Unmarshal(recipes, &catalog) != nil || catalog["mysql"].Services["app"].Image != "mysql:8.4" {
		t.Fatal("katalog MySQL bukan 8.4", catalog["mysql"])
	}
	digests, e := os.ReadFile("digests.json")
	if e != nil {
		t.Fatal(e)
	}
	var pins map[string]map[string]string
	if json.Unmarshal(digests, &pins) != nil || !strings.HasPrefix(pins["mysql:8.4"]["amd64"], "sha256:") || !strings.HasPrefix(pins["mysql:8.4"]["arm64"], "sha256:") {
		t.Fatal("digest mysql:8.4 tidak lengkap", pins["mysql:8.4"])
	}
	port := startMySQL63(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my863", Engine: "mysql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	var version string
	if manager.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version) != nil || !strings.HasPrefix(version, "8.4.") {
		t.Fatal("versi server bukan katalog 8.4", version)
	}
	for _, q := range []string{
		"SET GLOBAL partial_revokes=ON",
		"CREATE DATABASE hl_db63",
		"CREATE TABLE hl_db63.catatan63(v VARCHAR(50))",
		"CREATE TABLE hl_db63.rahasia63(v VARCHAR(50))",
		"INSERT INTO hl_db63.catatan63 VALUES('isi-63')",
		"INSERT INTO hl_db63.rahasia63 VALUES('rahasia-63')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db63"}, nil }, sqlDB: manager}
	call := func(method, path, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.accounts(ctx, w, r, p, x, cat)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
	}
	call("POST", "/_core/databases/my863/users", "", "", dbInput{Username: "hl_user63", Password: "password-awal-63", TargetID: "hl_db63", Rights: []string{"readWrite"}}, 200)
	for _, q := range []string{
		"GRANT SELECT, INSERT ON hl_db63.rahasia63 TO 'hl_user63'@'127.0.0.1'",
		"GRANT UPDATE (v) ON hl_db63.rahasia63 TO 'hl_user63'@'127.0.0.1'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	db := sql62(t, port, "hl_user63", "password-awal-63", "hl_db63")
	var id int64
	var value string
	if db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id) != nil || db.QueryRowContext(ctx, "SELECT v FROM catatan63").Scan(&value) != nil || value != "isi-63" {
		t.Fatal("baca awal MySQL 8.4", value)
	}
	call("DELETE", "/_core/databases/my863/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{ConfirmName: "hl_user63"}, 204)
	sessionDead62(t, "revoke MySQL 8.4 partial_revokes", id, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	db.Close()
	db = sql62(t, port, "hl_user63", "password-awal-63", "")
	defer db.Close()
	if db.QueryRowContext(ctx, "SELECT v FROM hl_db63.catatan63").Scan(&value) == nil {
		t.Fatal("baca database lolos sesudah revoke MySQL 8.4")
	}
	if db.QueryRowContext(ctx, "SELECT v FROM hl_db63.rahasia63").Scan(&value) == nil {
		t.Fatal("baca tabel parsial lolos sesudah revoke MySQL 8.4")
	}
	for _, table := range []string{"mysql.db", "mysql.tables_priv", "mysql.columns_priv"} {
		var count int
		if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE User='hl_user63' AND Db='hl_db63'").Scan(&count) != nil || count != 0 {
			t.Fatal("residu grant MySQL 8.4", table, count)
		}
	}
}

func TestPGPartialGrant63(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg63", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	if _, e = manager.ExecContext(ctx, "CREATE DATABASE hl_db63"); e != nil {
		t.Fatal(e)
	}
	if _, e = manager.ExecContext(ctx, "REVOKE ALL ON DATABASE hl_db63 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	inside, e := p.postgres(ctx, "hl_db63")
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"CREATE SCHEMA app63",
		"CREATE TABLE app63.catatan63(v text)",
		"INSERT INTO app63.catatan63 VALUES('isi-63')",
		"CREATE SEQUENCE app63.urut63",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside.Close()
	call := func(method, path, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.pg(ctx, w, r, p, x)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
	}
	call("POST", "/_core/databases/pg63/users", "", "", dbInput{Username: "hl_user63", Password: "password-awal-63", TargetID: "hl_db63", Rights: []string{"CONNECT"}}, 200)
	inside, e = p.postgres(ctx, "hl_db63")
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"GRANT USAGE, CREATE ON SCHEMA app63 TO hl_user63",
		"GRANT SELECT ON app63.catatan63 TO hl_user63",
		"GRANT USAGE ON SEQUENCE app63.urut63 TO hl_user63",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside.Close()
	userProfile := p
	userProfile.Manager.Username = "hl_user63"
	userProfile.Manager.Password = "password-awal-63"
	db, e := userProfile.postgres(ctx, "hl_db63")
	if e != nil {
		t.Fatal(e)
	}
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM app63.catatan63").Scan(&value) != nil || value != "isi-63" {
		t.Fatal("baca awal parsial", value)
	}
	call("DELETE", "/_core/databases/pg63/users/hl_user63/grants/hl_db63", "hl_user63", "hl_db63", dbInput{ConfirmName: "hl_user63"}, 204)
	db.Close()
	call("POST", "/_core/databases/pg63/users/hl_user63/grants", "hl_user63", "", dbInput{TargetID: "hl_db63", Rights: []string{"CONNECT"}}, 200)
	db, e = userProfile.postgres(ctx, "hl_db63")
	if e != nil {
		t.Fatal("koneksi sesudah grant ulang", e)
	}
	defer db.Close()
	if db.QueryRowContext(ctx, "SELECT v FROM app63.catatan63").Scan(&value) == nil {
		t.Fatal("SELECT tabel parsial bangkit sesudah grant ulang CONNECT")
	}
	if _, e = db.ExecContext(ctx, "CREATE TABLE app63.baru63(v text)"); e == nil {
		t.Fatal("CREATE skema parsial bangkit sesudah grant ulang CONNECT")
	}
	var next int64
	if db.QueryRowContext(ctx, "SELECT nextval('app63.urut63')").Scan(&next) == nil {
		t.Fatal("USAGE sequence parsial bangkit sesudah grant ulang CONNECT")
	}
}
