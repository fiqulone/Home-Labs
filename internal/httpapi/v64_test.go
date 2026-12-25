package httpapi

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/sys/unix"
)

func TestMongoRevokeEmpty64(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "mg64", Engine: "mongodb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager63"
	p.Manager.Password = "manager-pass-63"
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	if e = conn.create("hl_db64"); e != nil {
		t.Fatal(e)
	}
	if _, e = conn.mongoDB.Database("hl_db64").Collection("catatan").InsertOne(ctx, bson.M{"v": "isi-64"}); e != nil {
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
	call("POST", "/_core/databases/mg64/users", "", "", dbInput{Username: "hl_user64", Password: "password-awal-64", TargetID: "hl_db64", Rights: []string{"readWrite"}}, 200)
	admin := conn.mongoDB.Database("admin")
	if e = admin.RunCommand(ctx, bson.D{{Key: "updateUser", Value: "hl_user64"}, {Key: "customData", Value: bson.M{"profile": "mg64", "extra": "utuh64"}}}).Err(); e != nil {
		t.Fatal(e)
	}
	userConn := func(password string) catalogs {
		t.Helper()
		up := p
		up.Manager.Username = "hl_user64"
		up.Manager.Password = password
		c, e := up.connect(ctx)
		if e != nil {
			t.Fatal("koneksi pengguna", e)
		}
		return c
	}
	old := userConn("password-awal-64")
	defer old.close()
	col := old.mongoDB.Database("hl_db64").Collection("catatan")
	if n, e := col.CountDocuments(ctx, bson.M{}); e != nil || n != 1 {
		t.Fatal("baca awal", n, e)
	}
	call("DELETE", "/_core/databases/mg64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{ConfirmName: "hl_user64"}, 204)
	if _, e = col.CountDocuments(ctx, bson.M{}); e == nil {
		t.Fatal("baca lolos di koneksi lama sesudah revoke ke kosong")
	}
	call("POST", "/_core/databases/mg64/users/hl_user64/grants", "hl_user64", "", dbInput{TargetID: "hl_db64", Rights: []string{"readWrite"}}, 200)
	if _, e = col.CountDocuments(ctx, bson.M{}); e == nil {
		t.Fatal("koneksi lama hidup lagi sesudah grant ulang")
	}
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-lama"}); e == nil {
		t.Fatal("tulis koneksi lama lolos sesudah grant ulang")
	}
	fresh := userConn("password-awal-64")
	freshCol := fresh.mongoDB.Database("hl_db64").Collection("catatan")
	if _, e = freshCol.InsertOne(ctx, bson.M{"v": "tulis-baru"}); e != nil {
		t.Fatal("kata sandi lama ditolak sesudah buat ulang", e)
	}
	var info struct {
		Users []mongoUser `bson:"users"`
	}
	if e = admin.RunCommand(ctx, bson.D{{Key: "usersInfo", Value: bson.M{"user": "hl_user64", "db": "admin"}}}).Decode(&info); e != nil || len(info.Users) != 1 {
		t.Fatal("usersInfo", e, info)
	}
	if info.Users[0].Custom["profile"] != "mg64" || info.Users[0].Custom["extra"] != "utuh64" || len(info.Users[0].Roles) != 1 || info.Users[0].Roles[0].Role != "readWrite" {
		t.Fatal("customData atau peran berubah", info.Users[0])
	}
	call("DELETE", "/_core/databases/mg64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{ConfirmName: "hl_user64"}, 204)
	call("POST", "/_core/databases/mg64/users/hl_user64/password-reset", "hl_user64", "", dbInput{ConfirmName: "hl_user64", NewPassword: "password-baru-64"}, 204)
	if _, e = freshCol.CountDocuments(ctx, bson.M{}); e == nil {
		t.Fatal("koneksi lama hidup sesudah reset peran kosong")
	}
	fresh.close()
	call("POST", "/_core/databases/mg64/users/hl_user64/grants", "hl_user64", "", dbInput{TargetID: "hl_db64", Rights: []string{"read"}}, 200)
	fresh = userConn("password-baru-64")
	defer fresh.close()
	freshCol = fresh.mongoDB.Database("hl_db64").Collection("catatan")
	if n, e := freshCol.CountDocuments(ctx, bson.M{}); e != nil || n != 2 {
		t.Fatal("baca sesudah reset dan grant ulang", n, e)
	}
	if _, e = freshCol.InsertOne(ctx, bson.M{"v": "tulis-baca"}); e == nil {
		t.Fatal("tulis lolos pada peran read")
	}
}

func TestPGDefaultType64(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg64", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	if _, e = manager.ExecContext(ctx, "CREATE DATABASE hl_db64"); e != nil {
		t.Fatal(e)
	}
	if _, e = manager.ExecContext(ctx, "REVOKE ALL ON DATABASE hl_db64 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	inside, e := p.postgres(ctx, "hl_db64")
	if e != nil {
		t.Fatal(e)
	}
	defer inside.Close()
	for _, q := range []string{
		"CREATE SCHEMA app64",
		"CREATE TABLE app64.catatan64(v text)",
		"INSERT INTO app64.catatan64 VALUES('isi-64')",
		"CREATE TYPE app64.status64 AS ENUM('baru','selesai')",
		"CREATE DOMAIN app64.kode64 AS text CHECK(VALUE <> '')",
		"CREATE SEQUENCE app64.urut64",
		"REVOKE USAGE ON TYPE app64.status64 FROM PUBLIC",
		"REVOKE USAGE ON DOMAIN app64.kode64 FROM PUBLIC",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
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
	call("POST", "/_core/databases/pg64/users", "", "", dbInput{Username: "hl_user64", Password: "password-awal-64", TargetID: "hl_db64", Rights: []string{"CREATE"}}, 200)
	grantPartial := func() {
		t.Helper()
		for _, q := range []string{
			"GRANT USAGE ON SCHEMA app64 TO hl_user64",
			"GRANT SELECT ON app64.catatan64 TO hl_user64",
			"GRANT USAGE ON TYPE app64.status64 TO hl_user64",
			"GRANT USAGE ON DOMAIN app64.kode64 TO hl_user64",
			"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app64 GRANT SELECT ON TABLES TO hl_user64",
			"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app64 GRANT USAGE ON TYPES TO hl_user64",
			"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app64 GRANT USAGE,SELECT ON SEQUENCES TO hl_user64",
			"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 GRANT SELECT ON TABLES TO hl_user64",
		} {
			if _, e = inside.ExecContext(ctx, q); e != nil {
				t.Fatal(q, e)
			}
		}
	}
	grantPartial()
	if _, e = inside.ExecContext(ctx, "CREATE TABLE app64.baru64(v text)"); e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "INSERT INTO app64.baru64 VALUES('default-64')"); e != nil {
		t.Fatal(e)
	}
	userProfile := p
	userProfile.Manager.Username = "hl_user64"
	userProfile.Manager.Password = "password-awal-64"
	db, e := userProfile.postgres(ctx, "hl_db64")
	if e != nil {
		t.Fatal(e)
	}
	var value string
	if db.QueryRowContext(ctx, "SELECT 'baru'::app64.status64::text").Scan(&value) != nil || value != "baru" {
		t.Fatal("tipe awal", value)
	}
	if db.QueryRowContext(ctx, "SELECT v FROM app64.baru64").Scan(&value) != nil || value != "default-64" {
		t.Fatal("default privileges awal", value)
	}
	db.Close()
	call("PATCH", "/_core/databases/pg64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{Rights: []string{"CONNECT"}}, 200)
	var residue int
	if inside.QueryRowContext(ctx, "SELECT (SELECT COUNT(*) FROM pg_default_acl d, aclexplode(d.defaclacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname='hl_user64')) + (SELECT COUNT(*) FROM pg_type t, aclexplode(t.typacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname='hl_user64'))").Scan(&residue) != nil || residue != 0 {
		t.Fatal("residu default atau tipe sesudah downgrade", residue)
	}
	if _, e = inside.ExecContext(ctx, "CREATE TABLE app64.baru2_64(v text)"); e != nil {
		t.Fatal(e)
	}
	db, e = userProfile.postgres(ctx, "hl_db64")
	if e != nil {
		t.Fatal(e)
	}
	if db.QueryRowContext(ctx, "SELECT v FROM app64.catatan64").Scan(&value) != nil || value != "isi-64" {
		t.Fatal("grant tabel lama ikut hilang saat downgrade", value)
	}
	var usable bool
	if inside.QueryRowContext(ctx, "SELECT has_type_privilege('hl_user64','app64.status64','USAGE') OR has_type_privilege('hl_user64','app64.kode64','USAGE')").Scan(&usable) != nil || usable {
		t.Fatal("grant tipe atau domain bangkit sesudah downgrade", usable)
	}
	if db.QueryRowContext(ctx, "SELECT v FROM app64.baru2_64").Scan(&value) == nil {
		t.Fatal("default privileges bangkit sesudah downgrade")
	}
	db.Close()
	grantPartial()
	call("DELETE", "/_core/databases/pg64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{ConfirmName: "hl_user64"}, 204)
	call("POST", "/_core/databases/pg64/users/hl_user64/grants", "hl_user64", "", dbInput{TargetID: "hl_db64", Rights: []string{"CONNECT"}}, 200)
	if _, e = inside.ExecContext(ctx, "CREATE TABLE app64.baru3_64(v text)"); e != nil {
		t.Fatal(e)
	}
	db, e = userProfile.postgres(ctx, "hl_db64")
	if e != nil {
		t.Fatal("koneksi sesudah grant ulang", e)
	}
	defer db.Close()
	if inside.QueryRowContext(ctx, "SELECT has_type_privilege('hl_user64','app64.status64','USAGE') OR has_type_privilege('hl_user64','app64.kode64','USAGE')").Scan(&usable) != nil || usable {
		t.Fatal("grant tipe atau domain bangkit sesudah CONNECT ulang", usable)
	}
	if db.QueryRowContext(ctx, "SELECT v FROM app64.baru3_64").Scan(&value) == nil {
		t.Fatal("default privileges bangkit sesudah CONNECT ulang")
	}
	if db.QueryRowContext(ctx, "SELECT v FROM app64.catatan64").Scan(&value) == nil {
		t.Fatal("grant tabel bangkit sesudah CONNECT ulang")
	}
}

func sqlHostOther64(t *testing.T, engine string, port int) {
	t.Helper()
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my64", Engine: engine, Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	if engine == "mysql" {
		if _, e := manager.ExecContext(ctx, "SET GLOBAL partial_revokes=ON"); e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{
		"CREATE DATABASE hl_db64 CHARACTER SET utf8mb4",
		"CREATE TABLE hl_db64.catatan64(v VARCHAR(50))",
		"CREATE TABLE hl_db64.`catatan_é64`(`nilai_é` VARCHAR(50))",
		"INSERT INTO hl_db64.catatan64 VALUES('isi-64')",
		"INSERT INTO hl_db64.`catatan_é64` VALUES('héllo 🌍')",
		"CREATE PROCEDURE hl_db64.`halo_é64`() SELECT 1",
		"CREATE USER 'hl_shadow64'@'%' IDENTIFIED BY 'shadow-pass-64'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db64"}, nil }, sqlDB: manager}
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
	call("POST", "/_core/databases/my64/users", "", "", dbInput{Username: "hl_shadow64", Password: "password-awal-64", TargetID: "hl_db64", Rights: []string{"readWrite"}}, 409)
	call("POST", "/_core/databases/my64/users", "", "", dbInput{Username: "hl_pengguna_é", Password: "password-awal-64", TargetID: "hl_db64", Rights: []string{"read"}}, 422)
	call("POST", "/_core/databases/my64/users", "", "", dbInput{Username: "hl_user64", Password: "password-awal-64", TargetID: "hl_db_é", Rights: []string{"read"}}, 422)
	if _, e := manager.ExecContext(ctx, "DROP USER 'hl_shadow64'@'%'"); e != nil {
		t.Fatal(e)
	}
	call("POST", "/_core/databases/my64/users", "", "", dbInput{Username: "hl_user64", Password: "password-awal-64", TargetID: "hl_db64", Rights: []string{"readWrite"}}, 200)
	for _, q := range []string{
		"CREATE USER 'hl_user64'@'%' IDENTIFIED BY 'shadow-pass-64'",
		"GRANT SELECT,INSERT,UPDATE,DELETE ON hl_db64.* TO 'hl_user64'@'%'",
		"GRANT INSERT ON hl_db64.`catatan_é64` TO 'hl_user64'@'%'",
		"GRANT SELECT (`nilai_é`), UPDATE (`nilai_é`) ON hl_db64.`catatan_é64` TO 'hl_user64'@'%'",
		"GRANT EXECUTE ON PROCEDURE hl_db64.`halo_é64` TO 'hl_user64'@'%'",
		"GRANT INSERT ON hl_db64.`catatan_é64` TO 'hl_user64'@'127.0.0.1'",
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
	for _, grant := range permissions["hl_user64"] {
		if grant["host"] == "%" && grant["table"] == "catatan_é64" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("grant host lain non-ASCII tidak tampil", permissions["hl_user64"])
	}
	call("POST", "/_core/databases/my64/users/hl_user64/password-reset", "hl_user64", "", dbInput{ConfirmName: "hl_user64", NewPassword: "password-baru-64"}, 409)
	db := sql62(t, port, "hl_user64", "password-awal-64", "hl_db64")
	var value string
	if db.QueryRowContext(ctx, "SELECT `nilai_é` FROM `catatan_é64`").Scan(&value) != nil || value != "héllo 🌍" {
		t.Fatal("data non-ASCII", value)
	}
	db.Close()
	call("PATCH", "/_core/databases/my64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{Rights: []string{"read"}}, 200)
	var writePrivs string
	if manager.QueryRowContext(ctx, "SELECT CONCAT(Insert_priv,Update_priv,Delete_priv) FROM mysql.db WHERE User='hl_user64' AND Host='%' AND Db LIKE 'hl%'").Scan(&writePrivs) != nil || writePrivs != "NNN" {
		t.Fatal("hak tulis host lain utuh sesudah downgrade", writePrivs)
	}
	for table, column := range map[string]string{"mysql.tables_priv": "Table_priv", "mysql.columns_priv": "Column_priv"} {
		var count int
		if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE User='hl_user64' AND Db='hl_db64' AND ("+column+" LIKE '%Insert%' OR "+column+" LIKE '%Update%' OR "+column+" LIKE '%Delete%')").Scan(&count) != nil || count != 0 {
			t.Fatal("residu parsial tulis", table, count)
		}
	}
	db = sql62(t, port, "hl_user64", "password-awal-64", "hl_db64")
	if db.QueryRowContext(ctx, "SELECT v FROM catatan64").Scan(&value) != nil || value != "isi-64" {
		t.Fatal("baca sesudah downgrade", value)
	}
	if _, e = db.ExecContext(ctx, "INSERT INTO catatan64 VALUES('tulis-baca')"); e == nil {
		t.Fatal("tulis lolos pada hak read")
	}
	db.Close()
	for _, q := range []string{
		"GRANT SELECT ON hl_db64.`catatan_é64` TO 'hl_user64'@'%'",
		"GRANT SELECT ON hl_db64.catatan64 TO 'hl_user64'@'127.0.0.1'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	call("DELETE", "/_core/databases/my64/users/hl_user64/grants/hl_db64", "hl_user64", "hl_db64", dbInput{ConfirmName: "hl_user64"}, 204)
	for _, table := range []string{"mysql.db", "mysql.tables_priv", "mysql.columns_priv", "mysql.procs_priv"} {
		var count int
		if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE User='hl_user64' AND Db LIKE 'hl%'").Scan(&count) != nil || count != 0 {
			t.Fatal("residu grant semua host", table, count)
		}
	}
	db = sql62(t, port, "hl_user64", "password-awal-64", "")
	defer db.Close()
	if db.QueryRowContext(ctx, "SELECT v FROM hl_db64.catatan64").Scan(&value) == nil {
		t.Fatal("baca lolos sesudah revoke semua host")
	}
	if manager.QueryRowContext(ctx, "SELECT `nilai_é` FROM hl_db64.`catatan_é64`").Scan(&value) != nil || value != "héllo 🌍" {
		t.Fatal("data non-ASCII berubah", value)
	}
}

func TestSQLHostOther64(t *testing.T) {
	sqlHostOther64(t, "mariadb", startMaria62(t))
}

func TestMySQL8HostOther64(t *testing.T) {
	sqlHostOther64(t, "mysql", startMySQL63(t))
}

func sqlRestoreConflict64(t *testing.T, engine string, port int) {
	t.Helper()
	if _, e := exec.LookPath(engine); e != nil {
		t.Skip("klien " + engine + " tidak tersedia")
	}
	ctx := context.Background()
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE USER 'manager64'@'127.0.0.1' IDENTIFIED BY 'manager-pass-64'",
		"GRANT ALL PRIVILEGES ON *.* TO 'manager64'@'127.0.0.1' WITH GRANT OPTION",
		"CREATE DATABASE hl_tujuan64 CHARACTER SET utf8mb4",
		"CREATE TABLE hl_tujuan64.penjaga64(v VARCHAR(50))",
		"INSERT INTO hl_tujuan64.penjaga64 VALUES('utuh-64')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	dir := t.TempDir()
	dump := "SET NAMES utf8mb4;\nCREATE TABLE `catatan_é64`(`nilai_é` VARCHAR(50)) CHARACTER SET utf8mb4;\nINSERT INTO `catatan_é64` VALUES('héllo 🌍');\nDROP TABLE IF EXISTS penjaga64;\nCREATE TABLE penjaga64(v VARCHAR(50));\nINSERT INTO penjaga64 VALUES('timpa-64');\n"
	if os.WriteFile(dir+"/hl_sumber64.sql", []byte(dump), 0600) != nil {
		t.Fatal("dump")
	}
	p := profile{ID: "my64", Engine: engine, Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager64"
	p.Manager.Password = "manager-pass-64"
	set := inputSet{profile: p, database: "hl_sumber64"}
	if set.restoreDB(dir, "hl_sumber64") == nil || set.restoreDB(dir, "hl_tujuan_é") == nil {
		t.Fatal("target sama atau non-ASCII diterima")
	}
	if e := set.restoreDB(dir, "hl_tujuan64"); e == nil {
		t.Fatal("restore menimpa target yang sudah ada")
	}
	var value string
	if manager.QueryRowContext(ctx, "SELECT v FROM hl_tujuan64.penjaga64").Scan(&value) != nil || value != "utuh-64" {
		t.Fatal("target konflik berubah", value)
	}
	var count int
	if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA='hl_tujuan64' AND TABLE_NAME='catatan_é64'").Scan(&count) != nil || count != 0 {
		t.Fatal("tabel restore masuk target konflik", count)
	}
	if e := set.restoreDB(dir, "hl_baru64"); e != nil {
		t.Fatal("restore target baru", e)
	}
	if manager.QueryRowContext(ctx, "SELECT `nilai_é` FROM hl_baru64.`catatan_é64`").Scan(&value) != nil || value != "héllo 🌍" {
		t.Fatal("data non-ASCII hasil restore", value)
	}
	if e := set.restoreDB(dir, "hl_baru64"); e == nil {
		t.Fatal("restore ulang menimpa hasil sebelumnya")
	}
	if manager.QueryRowContext(ctx, "SELECT `nilai_é` FROM hl_baru64.`catatan_é64`").Scan(&value) != nil || value != "héllo 🌍" {
		t.Fatal("hasil restore berubah sesudah konflik", value)
	}
}

func TestSQLRestoreConflict64(t *testing.T) {
	sqlRestoreConflict64(t, "mariadb", startMaria62(t))
}

func TestMySQL8RestoreConflict64(t *testing.T) {
	sqlRestoreConflict64(t, "mysql", startMySQL63(t))
}

func TestNASBundleRetry64(t *testing.T) {
	m, _, vol, x, nasDir := nasSetup63(t, "SMB")
	home := m.home
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc64", []byte("baik64"), 0600) != nil {
		t.Fatal("sumber")
	}
	marker := vol + "/HomeLabsBackup/.volume"
	if atomicWrite(marker, "salah64") != nil {
		t.Fatal("penanda rusak")
	}
	var probes atomic.Int32
	recoverNASOnProbe(t, marker, &probes)
	b, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 || b.Copies[x.ID] != x.Name || digest(nasDir+"/"+b.ID+".zip") != b.Hash {
		t.Fatal("replikasi bundle sesudah autentikasi pulih gagal", ok, failed, probes.Load())
	}
	if probes.Load() < 1 {
		t.Fatal("probe autentikasi tidak dipakai")
	}
	if atomicWrite(marker, "salah64") != nil {
		t.Fatal("penanda rusak kedua")
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ESTALE }
	nasRetryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	next, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 1 || failed[0] != x.Name || len(next.Copies) != 0 {
		t.Fatal("autentikasi permanen bundle", ok, failed, next.Copies)
	}
	if digest(m.bundlePath(next, "")) != next.Hash || !unpack(m.bundlePath(next, ""), "") {
		t.Fatal("bundle lokal rusak")
	}
	if regular(nasDir + "/" + next.ID + ".zip") {
		t.Fatal("bundle parsial terbit di NAS")
	}
	if digest(nasDir+"/"+b.ID+".zip") != b.Hash {
		t.Fatal("versi baik bundle berubah")
	}
	if parts, _ := filepath.Glob(nasDir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ENOSPC }
	third, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 1 || probes.Load() != 1 || regular(nasDir+"/"+third.ID+".zip") {
		t.Fatal("galat non-autentikasi bundle diulang", ok, failed, probes.Load())
	}
	if !strings.HasPrefix(third.ID, "zip-") {
		t.Fatal("bundle ketiga", third.ID)
	}
}
