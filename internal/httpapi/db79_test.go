package httpapi

import (
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
)

func TestPGForeignTablespaceDowngrade79(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db79")
	dir, e := os.MkdirTemp("", "hl-ts79-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if os.Geteuid() == 0 {
		if e = os.Chown(dir, 65534, 65534); e != nil {
			t.Fatal(e)
		}
	}
	if e = os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"CREATE TABLESPACE ts79 LOCATION '" + dir + "'",
		"CREATE FOREIGN DATA WRAPPER fdw79",
		"CREATE SERVER srv79 FOREIGN DATA WRAPPER fdw79",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-76", TargetID: "hl_db79", Rights: []string{"CREATE", "TEMPORARY"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user79",
		"GRANT SELECT ON app76.catatan76 TO hl_user79",
		"GRANT USAGE ON FOREIGN DATA WRAPPER fdw79 TO hl_user79",
		"GRANT USAGE ON FOREIGN SERVER srv79 TO hl_user79",
		"GRANT USAGE ON LANGUAGE plpgsql TO hl_user79",
		"GRANT CREATE ON TABLESPACE ts79 TO hl_user79",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	user := pg76User(t, ctx, p, "hl_db79", "hl_user79")
	if _, e = user.ExecContext(ctx, "CREATE TEMP TABLE sementara79(v int) TABLESPACE ts79"); e != nil {
		t.Fatal("CREATE tablespace awal tidak terbukti", e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"CONNECT"}}, 200)
	var fdw, server, tablespace bool
	var language int
	if inside.QueryRowContext(ctx, "SELECT has_foreign_data_wrapper_privilege('hl_user79','fdw79','USAGE'), has_server_privilege('hl_user79','srv79','USAGE'), has_tablespace_privilege('hl_user79','ts79','CREATE'), (SELECT COUNT(*) FROM pg_language l, aclexplode(l.lanacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname='hl_user79'))").Scan(&fdw, &server, &tablespace, &language) != nil || fdw || server || tablespace || language != 0 {
		t.Fatal("grant FDW/server/language/tablespace tersisa sesudah downgrade", fdw, server, language, tablespace)
	}
	if _, e = inside.ExecContext(ctx, "GRANT TEMPORARY ON DATABASE hl_db79 TO hl_user79"); e != nil {
		t.Fatal(e)
	}
	if _, e = user.ExecContext(ctx, "CREATE TEMP TABLE sementara79b(v int) TABLESPACE ts79"); e == nil {
		t.Fatal("CREATE TEMP TABLE di tablespace lolos sesudah downgrade")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah downgrade", value)
	}
	for _, pair := range [][2]string{
		{"GRANT USAGE ON FOREIGN DATA WRAPPER fdw79 TO PUBLIC", "REVOKE USAGE ON FOREIGN DATA WRAPPER fdw79 FROM PUBLIC"},
		{"GRANT USAGE ON FOREIGN SERVER srv79 TO PUBLIC", "REVOKE USAGE ON FOREIGN SERVER srv79 FROM PUBLIC"},
		{"GRANT CREATE ON TABLESPACE ts79 TO PUBLIC", "REVOKE CREATE ON TABLESPACE ts79 FROM PUBLIC"},
	} {
		if _, e = inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baca79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"CONNECT"}}, 409)
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_baca79')").Scan(&exists) != nil || exists {
			t.Fatal("pengguna baca tercipta padahal PUBLIC berlebih:", pair[0])
		}
		if _, e = inside.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baca79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"CONNECT"}}, 200)
}

func sqlCall79(t *testing.T, ctx context.Context, m *module, p profile, cat catalogs) func(string, string, string, string, dbInput, int) {
	t.Helper()
	return func(method, path, userID, grantID string, x dbInput, want int) {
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
}

func TestSQLWildcardGrantBlocksDowngrade79(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my79", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db79",
		"CREATE TABLE hl_db79.catatan79(v VARCHAR(50))",
		"INSERT INTO hl_db79.catatan79 VALUES('isi-79')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db79"}, nil }, sqlDB: manager}
	call := sqlCall79(t, ctx, m, p, cat)
	call("POST", "/_core/databases/my79/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	for _, pair := range [][2]string{
		{"GRANT INSERT ON `hl%`.* TO 'hl_user79'@'127.0.0.1'", "REVOKE INSERT ON `hl%`.* FROM 'hl_user79'@'127.0.0.1'"},
		{"GRANT UPDATE ON `hl_db7%`.* TO 'hl_user79'@'127.0.0.1'", "REVOKE UPDATE ON `hl_db7%`.* FROM 'hl_user79'@'127.0.0.1'"},
		{"GRANT DELETE ON `%`.* TO 'hl_user79'@'127.0.0.1'", "REVOKE DELETE ON `%`.* FROM 'hl_user79'@'127.0.0.1'"},
	} {
		if _, e := manager.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		call("PATCH", "/_core/databases/my79/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 409)
		var insertPriv string
		if manager.QueryRowContext(ctx, "SELECT Insert_priv FROM mysql.db WHERE User='hl_user79' AND Host='127.0.0.1' AND Db LIKE 'hl%' ORDER BY Db LIMIT 1").Scan(&insertPriv) != nil || insertPriv != "Y" {
			t.Fatal("hak lama berubah padahal downgrade ditolak wildcard", pair[0], insertPriv)
		}
		if _, e := manager.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	call("PATCH", "/_core/databases/my79/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user79", "password-awal-79", "hl_db79")
	defer db.Close()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM catatan79 LIMIT 1").Scan(&value) != nil || value != "isi-79" {
		t.Fatal("baca sesudah downgrade", value)
	}
	if _, e := db.ExecContext(ctx, "INSERT INTO catatan79 VALUES('tulis')"); e == nil {
		t.Fatal("INSERT lolos sesudah downgrade")
	}
}

func TestSQLDeletedUserNotResurrected79(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my79b", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db79",
		"CREATE TABLE hl_db79.catatan79(v VARCHAR(50))",
		"INSERT INTO hl_db79.catatan79 VALUES('isi-79')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db79"}, nil }, sqlDB: manager}
	call := sqlCall79(t, ctx, m, p, cat)
	call("POST", "/_core/databases/my79b/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	if _, e := manager.ExecContext(ctx, "DROP USER 'hl_user79'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my79b/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 409)
	call("POST", "/_core/databases/my79b/users/hl_user79/grants", "hl_user79", "", dbInput{TargetID: "hl_db79", Rights: []string{"readWrite"}}, 409)
	var count int
	if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.user WHERE User='hl_user79'").Scan(&count) != nil || count != 0 {
		t.Fatal("pengguna terhapus bangkit lagi", count)
	}
	empty := sql62(t, port, "hl_user79", "", "hl_db79")
	defer empty.Close()
	if empty.PingContext(ctx) == nil {
		t.Fatal("login kata sandi kosong lolos untuk pengguna terhapus")
	}
}

func TestSQLProxyGlobalPrivBlocksDowngrade79(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my79c", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db79",
		"CREATE TABLE hl_db79.catatan79(v VARCHAR(50))",
		"INSERT INTO hl_db79.catatan79 VALUES('isi-79')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db79"}, nil }, sqlDB: manager}
	call := sqlCall79(t, ctx, m, p, cat)
	call("POST", "/_core/databases/my79c/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	for _, pair := range [][2]string{
		{"GRANT PROXY ON 'root'@'127.0.0.1' TO 'hl_user79'@'127.0.0.1'", "REVOKE PROXY ON 'root'@'127.0.0.1' FROM 'hl_user79'@'127.0.0.1'"},
		{"GRANT BINLOG ADMIN ON *.* TO 'hl_user79'@'127.0.0.1'", "REVOKE BINLOG ADMIN ON *.* FROM 'hl_user79'@'127.0.0.1'"},
	} {
		if _, e := manager.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		call("PATCH", "/_core/databases/my79c/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 409)
		call("DELETE", "/_core/databases/my79c/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{ConfirmName: "hl_user79"}, 409)
		if _, e := manager.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	call("PATCH", "/_core/databases/my79c/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user79", "password-awal-79", "hl_db79")
	defer db.Close()
	if _, e := db.ExecContext(ctx, "INSERT INTO catatan79 VALUES('tulis')"); e == nil {
		t.Fatal("INSERT lolos sesudah downgrade")
	}
}

func TestMySQL8WildcardProxyBlocksDowngrade79(t *testing.T) {
	port := startMySQL75(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my879", Engine: "mysql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"SET GLOBAL partial_revokes=ON",
		"CREATE DATABASE hl_db79",
		"CREATE TABLE hl_db79.catatan79(v VARCHAR(50))",
		"INSERT INTO hl_db79.catatan79 VALUES('isi-79')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db79"}, nil }, sqlDB: manager}
	call := sqlCall79(t, ctx, m, p, cat)
	call("POST", "/_core/databases/my879/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	for _, pair := range [][2]string{
		{"GRANT INSERT ON `hl%`.* TO 'hl_user79'@'127.0.0.1'", "REVOKE INSERT ON `hl%`.* FROM 'hl_user79'@'127.0.0.1'"},
		{"GRANT PROXY ON 'root'@'127.0.0.1' TO 'hl_user79'@'127.0.0.1'", "REVOKE PROXY ON 'root'@'127.0.0.1' FROM 'hl_user79'@'127.0.0.1'"},
	} {
		if _, e := manager.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		call("PATCH", "/_core/databases/my879/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 409)
		if _, e := manager.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	call("PATCH", "/_core/databases/my879/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user79", "password-awal-79", "hl_db79")
	defer db.Close()
	if _, e := db.ExecContext(ctx, "INSERT INTO catatan79 VALUES('tulis')"); e == nil {
		t.Fatal("INSERT lolos sesudah downgrade MySQL 8.4")
	}
}

func TestMongoShadowAuthSourceBlocks79(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "mg79", Engine: "mongodb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager63"
	p.Manager.Password = "manager-pass-63"
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	if e = conn.create("hl_db79"); e != nil {
		t.Fatal(e)
	}
	if _, e = conn.mongoDB.Database("hl_db79").Collection("catatan79").InsertOne(ctx, bson.M{"v": "isi-79"}); e != nil {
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
	call("POST", "/_core/databases/mg79/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	if e = conn.mongoDB.Database("hl_db79").RunCommand(ctx, bson.D{{Key: "createUser", Value: "hl_user79"}, {Key: "pwd", Value: "shadow-pass-79"}, {Key: "roles", Value: bson.A{bson.D{{Key: "role", Value: "readWrite"}, {Key: "db", Value: "hl_db79"}}}}}).Err(); e != nil {
		t.Fatal("buat akun bayangan", e)
	}
	shadow, e := mongo.Connect(options.Client().SetHosts([]string{"127.0.0.1:" + strconv.Itoa(port)}).SetDirect(true).SetAuth(options.Credential{Username: "hl_user79", Password: "shadow-pass-79", AuthSource: "hl_db79"}))
	if e != nil {
		t.Fatal(e)
	}
	defer shadow.Disconnect(ctx)
	if _, e = shadow.Database("hl_db79").Collection("catatan79").InsertOne(ctx, bson.M{"v": "dari-bayangan"}); e != nil {
		t.Fatal("tulis bayangan awal tidak terbukti", e)
	}
	call("PATCH", "/_core/databases/mg79/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 409)
	call("DELETE", "/_core/databases/mg79/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{ConfirmName: "hl_user79"}, 409)
	call("POST", "/_core/databases/mg79/users/hl_user79/password-reset", "hl_user79", "", dbInput{ConfirmName: "hl_user79", NewPassword: "password-baru-79"}, 409)
	call("POST", "/_core/databases/mg79/users", "", "", dbInput{Username: "hl_baru79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"read"}}, 200)
	if e = conn.mongoDB.Database("hl_db79").RunCommand(ctx, bson.D{{Key: "dropUser", Value: "hl_user79"}}).Err(); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/mg79/users/hl_user79/grants/hl_db79", "hl_user79", "hl_db79", dbInput{Rights: []string{"read"}}, 200)
	userProfile := p
	userProfile.Manager.Username = "hl_user79"
	userProfile.Manager.Password = "password-awal-79"
	userConn, e := userProfile.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer userConn.close()
	if _, e = userConn.mongoDB.Database("hl_db79").Collection("catatan79").InsertOne(ctx, bson.M{"v": "tulis"}); e == nil {
		t.Fatal("INSERT lolos sesudah downgrade Mongo")
	}
}

func TestSQLPostGrantReadCleansWrite79(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my79d", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db79",
		"CREATE TABLE hl_db79.catatan79(v VARCHAR(50))",
		"INSERT INTO hl_db79.catatan79 VALUES('isi-79')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db79"}, nil }, sqlDB: manager}
	call := sqlCall79(t, ctx, m, p, cat)
	call("POST", "/_core/databases/my79d/users", "", "", dbInput{Username: "hl_user79", Password: "password-awal-79", TargetID: "hl_db79", Rights: []string{"readWrite"}}, 200)
	if _, e := manager.ExecContext(ctx, "GRANT CREATE,DROP ON hl_db79.* TO 'hl_user79'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("POST", "/_core/databases/my79d/users/hl_user79/grants", "hl_user79", "", dbInput{TargetID: "hl_db79", Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user79", "password-awal-79", "hl_db79")
	defer db.Close()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM catatan79 LIMIT 1").Scan(&value) != nil || value != "isi-79" {
		t.Fatal("baca sesudah POST grants read", value)
	}
	for _, q := range []string{"INSERT INTO catatan79 VALUES('tulis')", "CREATE TABLE baru79(v INT)", "DROP TABLE catatan79"} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis lolos sesudah POST grants read:", q)
		}
	}
}
