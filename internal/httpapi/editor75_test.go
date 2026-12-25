package httpapi

import (
	"context"
	"database/sql"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func startMySQL75(t *testing.T) int {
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
	cmd := exec.Command(bin, "--no-defaults", "--basedir="+basedir, "--user=root", "--datadir="+dir+"/data", "--port="+strconv.Itoa(port), "--bind-address=127.0.0.1,127.0.0.2", "--socket="+dir+"/my.sock", "--pid-file="+dir+"/my.pid", "--skip-name-resolve", "--mysqlx=OFF", "--init-file="+dir+"/init.sql", "--innodb-buffer-pool-size=16M", "--innodb-log-file-size=4M")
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

func sqlShadow75(t *testing.T, port int, username, password, database string) *sql.DB {
	t.Helper()
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort("127.0.0.2", strconv.Itoa(port))
	cfg.User = username
	cfg.Passwd = password
	cfg.DBName = database
	cfg.Timeout = 5 * time.Second
	cfg.AllowNativePasswords = true
	dialer := &net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP("127.0.0.2")}, Timeout: 5 * time.Second}
	cfg.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return dialer.DialContext(ctx, network, addr)
	}
	connector, e := mysql.NewConnector(cfg)
	if e != nil {
		t.Fatal(e)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	return db
}

func TestMySQL8DowngradePartialWrite75(t *testing.T) {
	downgradeMySQL75(t, true)
}

func TestMySQL8DowngradePartialRevokesOff75(t *testing.T) {
	downgradeMySQL75(t, false)
}

func downgradeMySQL75(t *testing.T, partialRevokes bool) {
	t.Helper()
	port := startMySQL75(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my875", Engine: "mysql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	var version string
	if manager.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version) != nil || !strings.HasPrefix(version, "8.4.") {
		t.Fatal("versi server bukan katalog 8.4", version)
	}
	if partialRevokes {
		if _, e := manager.ExecContext(ctx, "SET GLOBAL partial_revokes=ON"); e != nil {
			t.Fatal(e)
		}
	}
	for _, q := range []string{
		"CREATE DATABASE hl_db75",
		"CREATE TABLE hl_db75.catatan75(v VARCHAR(50))",
		"INSERT INTO hl_db75.catatan75 VALUES('isi-75')",
		"CREATE PROCEDURE hl_db75.tulis75() INSERT INTO hl_db75.catatan75 VALUES('dari-prosedur')",
		"CREATE USER 'hl_grantee75'@'127.0.0.1' IDENTIFIED BY 'grantee-pass-75'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db75"}, nil }, sqlDB: manager}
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
	call("POST", "/_core/databases/my875/users", "", "", dbInput{Username: "hl_user75", Password: "password-awal-75", TargetID: "hl_db75", Rights: []string{"readWrite"}}, 200)
	dbScope := "hl_db75.*"
	if !partialRevokes {
		dbScope = "`hl\\_db75`.*"
	}
	for _, q := range []string{
		"GRANT CREATE,DROP,ALTER,INDEX,TRIGGER,EXECUTE,CREATE ROUTINE,ALTER ROUTINE,EVENT,CREATE VIEW,SHOW VIEW,LOCK TABLES,CREATE TEMPORARY TABLES,REFERENCES ON " + dbScope + " TO 'hl_user75'@'127.0.0.1' WITH GRANT OPTION",
		"GRANT DROP,ALTER,INDEX,REFERENCES,CREATE VIEW,SHOW VIEW,TRIGGER ON hl_db75.catatan75 TO 'hl_user75'@'127.0.0.1'",
		"GRANT UPDATE ON hl_db75.catatan75 TO 'hl_user75'@'127.0.0.1' WITH GRANT OPTION",
		"GRANT SELECT (v), UPDATE (v), REFERENCES (v) ON hl_db75.catatan75 TO 'hl_user75'@'127.0.0.1'",
		"GRANT EXECUTE ON PROCEDURE hl_db75.tulis75 TO 'hl_user75'@'127.0.0.1' WITH GRANT OPTION",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	permissions, e := sqlPermissions(ctx, manager)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, grant := range permissions["hl_user75"] {
		role, _ := grant["role"].(string)
		if strings.Contains(role, "GRANT OPTION") {
			seen["grantOption"] = true
		}
		if strings.Contains(role, "UPDATE (v)") {
			seen["column"] = true
		}
		if strings.Contains(role, "EXECUTE") && strings.Contains(role, "tulis75") {
			seen["procedure"] = true
		}
		if strings.Contains(role, "CREATE") && grant["table"] == nil {
			seen["database"] = true
		}
	}
	if !seen["grantOption"] || !seen["column"] || !seen["procedure"] || !seen["database"] {
		t.Fatal("izin parsial MySQL 8.4 tidak tampil lengkap", seen, permissions["hl_user75"])
	}
	db := sql62(t, port, "hl_user75", "password-awal-75", "hl_db75")
	var id int64
	var who, value string
	if db.QueryRowContext(ctx, "SELECT CONNECTION_ID(), CURRENT_USER()").Scan(&id, &who) != nil || who != "hl_user75@127.0.0.1" {
		t.Fatal("identitas sesi awal", who)
	}
	awal := []string{"GRANT SELECT ON " + dbScope + " TO 'hl_grantee75'@'127.0.0.1'"}
	for _, q := range append(awal, []string{
		"GRANT UPDATE ON hl_db75.catatan75 TO 'hl_grantee75'@'127.0.0.1'",
		"GRANT EXECUTE ON PROCEDURE hl_db75.tulis75 TO 'hl_grantee75'@'127.0.0.1'",
		"CREATE TABLE sementara75(v INT)",
		"DROP TABLE sementara75",
	}...) {
		if _, e := db.ExecContext(ctx, q); e != nil {
			t.Fatal("hak awal tidak terbukti", q, e)
		}
	}
	call("PATCH", "/_core/databases/my875/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 200)
	sessionDead62(t, "turun hak MySQL 8.4", id, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	db.Close()
	db = sql62(t, port, "hl_user75", "password-awal-75", "hl_db75")
	defer db.Close()
	if db.QueryRowContext(ctx, "SELECT v FROM catatan75 LIMIT 1").Scan(&value) != nil || value != "isi-75" {
		t.Fatal("baca sesudah turun hak MySQL 8.4", value)
	}
	for _, q := range []string{
		"CREATE TABLE baru75(v INT)",
		"DROP TABLE catatan75",
		"ALTER TABLE catatan75 ADD COLUMN x INT",
		"CREATE INDEX idx75 ON catatan75(v)",
		"INSERT INTO catatan75 VALUES('tulis')",
		"UPDATE catatan75 SET v='ubah'",
		"DELETE FROM catatan75",
		"CALL tulis75()",
		"CREATE VIEW lihat75 AS SELECT v FROM catatan75",
		"CREATE PROCEDURE buat75() SELECT 1",
		"DROP PROCEDURE tulis75",
		"CREATE EVENT acara75 ON SCHEDULE EVERY 1 DAY DO SELECT 1",
		"CREATE TRIGGER pemicu75 BEFORE INSERT ON catatan75 FOR EACH ROW SET NEW.v='x'",
		"CREATE TEMPORARY TABLE temp75(v INT)",
		"LOCK TABLES catatan75 READ",
		"GRANT SELECT ON hl_db75.* TO 'hl_grantee75'@'127.0.0.1'",
		"GRANT UPDATE ON hl_db75.catatan75 TO 'hl_grantee75'@'127.0.0.1'",
		"GRANT EXECUTE ON PROCEDURE hl_db75.tulis75 TO 'hl_grantee75'@'127.0.0.1'",
	} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis/grant parsial MySQL 8.4 lolos sesudah turun hak:", q)
		}
	}
	var count int
	if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM hl_db75.catatan75").Scan(&count) != nil || count != 1 {
		t.Fatal("isi berubah sesudah turun hak", count)
	}
	var privs string
	if manager.QueryRowContext(ctx, "SELECT CONCAT(Select_priv,Show_view_priv,Insert_priv,Update_priv,Delete_priv,Create_priv,Drop_priv,Alter_priv,Index_priv,Trigger_priv,Execute_priv,Create_routine_priv,Alter_routine_priv,Event_priv,Create_view_priv,Lock_tables_priv,Create_tmp_table_priv,References_priv,Grant_priv) FROM mysql.db WHERE User='hl_user75' AND Host='127.0.0.1' AND Db IN ('hl_db75','hl\\\\_db75')").Scan(&privs) != nil || privs != "YY"+strings.Repeat("N", 17) {
		t.Fatal("residu privilege database MySQL 8.4", privs)
	}
	for _, check := range []struct{ table, column, pattern string }{
		{"mysql.tables_priv", "Table_priv", "%Insert%"},
		{"mysql.tables_priv", "Table_priv", "%Update%"},
		{"mysql.tables_priv", "Table_priv", "%Delete%"},
		{"mysql.tables_priv", "Table_priv", "%Create%"},
		{"mysql.tables_priv", "Table_priv", "%Drop%"},
		{"mysql.tables_priv", "Table_priv", "%Alter%"},
		{"mysql.tables_priv", "Table_priv", "%Index%"},
		{"mysql.tables_priv", "Table_priv", "%Trigger%"},
		{"mysql.tables_priv", "Table_priv", "%Grant%"},
		{"mysql.columns_priv", "Column_priv", "%Update%"},
		{"mysql.procs_priv", "Proc_priv", "%"},
	} {
		if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+check.table+" WHERE User='hl_user75' AND Db='hl_db75' AND "+check.column+" LIKE '"+check.pattern+"'").Scan(&count) != nil || count != 0 {
			t.Fatal("residu grant parsial MySQL 8.4", check.table, check.pattern, count)
		}
	}
	if _, e := manager.ExecContext(ctx, "GRANT SELECT ON *.* TO 'hl_user75'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my875/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 409)
	if _, e := manager.ExecContext(ctx, "REVOKE SELECT ON *.* FROM 'hl_user75'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"CREATE ROLE hl_role75",
		"GRANT hl_role75 TO 'hl_user75'@'127.0.0.1'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	call("PATCH", "/_core/databases/my875/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 409)
	if _, e := manager.ExecContext(ctx, "REVOKE hl_role75 FROM 'hl_user75'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	if _, e := manager.ExecContext(ctx, "GRANT BACKUP_ADMIN ON *.* TO 'hl_user75'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my875/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 409)
	if _, e := manager.ExecContext(ctx, "REVOKE BACKUP_ADMIN ON *.* FROM 'hl_user75'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my875/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 200)
}

func TestMySQL8ShadowSession75(t *testing.T) {
	port := startMySQL75(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my875s", Engine: "mysql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"SET GLOBAL partial_revokes=ON",
		"CREATE DATABASE hl_db75",
		"CREATE TABLE hl_db75.catatan75(v VARCHAR(50))",
		"INSERT INTO hl_db75.catatan75 VALUES('isi-75')",
		"CREATE USER 'hl_grantee75'@'%' IDENTIFIED BY 'grantee-pass-75'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db75"}, nil }, sqlDB: manager}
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
	call("POST", "/_core/databases/my875s/users", "", "", dbInput{Username: "hl_user75", Password: "password-awal-75", TargetID: "hl_db75", Rights: []string{"readWrite"}}, 200)
	for _, q := range []string{
		"CREATE USER 'hl_user75'@'%' IDENTIFIED BY 'shadow-pass-75'",
		"GRANT SELECT,INSERT,UPDATE,DELETE,CREATE,DROP ON hl_db75.* TO 'hl_user75'@'%' WITH GRANT OPTION",
		"GRANT UPDATE ON hl_db75.catatan75 TO 'hl_user75'@'%' WITH GRANT OPTION",
		"GRANT UPDATE (v) ON hl_db75.catatan75 TO 'hl_user75'@'%'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	shadow := sqlShadow75(t, port, "hl_user75", "shadow-pass-75", "hl_db75")
	var shadowID int64
	var who, value string
	if shadow.QueryRowContext(ctx, "SELECT CONNECTION_ID(), CURRENT_USER()").Scan(&shadowID, &who) != nil || who != "hl_user75@%" {
		t.Fatal("sesi bayangan tidak login sebagai host %", who)
	}
	if _, e := shadow.ExecContext(ctx, "INSERT INTO catatan75 VALUES('dari-bayangan')"); e != nil {
		t.Fatal("tulis sesi bayangan awal", e)
	}
	if _, e := shadow.ExecContext(ctx, "GRANT SELECT ON hl_db75.* TO 'hl_grantee75'@'%'"); e != nil {
		t.Fatal("grant sesi bayangan awal", e)
	}
	main := sql62(t, port, "hl_user75", "password-awal-75", "hl_db75")
	var mainID int64
	if main.QueryRowContext(ctx, "SELECT CONNECTION_ID(), CURRENT_USER()").Scan(&mainID, &who) != nil || who != "hl_user75@127.0.0.1" {
		t.Fatal("sesi utama tidak login sebagai 127.0.0.1", who)
	}
	call("PATCH", "/_core/databases/my875s/users/hl_user75/grants/hl_db75", "hl_user75", "hl_db75", dbInput{Rights: []string{"read"}}, 200)
	sessionDead62(t, "turun hak sesi bayangan", shadowID, func() (int64, error) {
		var now int64
		e := shadow.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	sessionDead62(t, "turun hak sesi utama", mainID, func() (int64, error) {
		var now int64
		e := main.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	shadow.Close()
	main.Close()
	shadow = sqlShadow75(t, port, "hl_user75", "shadow-pass-75", "hl_db75")
	defer shadow.Close()
	if shadow.QueryRowContext(ctx, "SELECT CURRENT_USER()").Scan(&who) != nil || who != "hl_user75@%" {
		t.Fatal("login ulang bayangan", who)
	}
	if shadow.QueryRowContext(ctx, "SELECT v FROM catatan75 ORDER BY v LIMIT 1").Scan(&value) != nil || value != "dari-bayangan" {
		t.Fatal("baca bayangan sesudah turun hak", value)
	}
	for _, q := range []string{
		"INSERT INTO catatan75 VALUES('tulis-bayangan')",
		"UPDATE catatan75 SET v='ubah'",
		"DELETE FROM catatan75",
		"CREATE TABLE baru75(v INT)",
		"DROP TABLE catatan75",
		"GRANT SELECT ON hl_db75.* TO 'hl_grantee75'@'%'",
		"GRANT UPDATE ON hl_db75.catatan75 TO 'hl_grantee75'@'%'",
	} {
		if _, e := shadow.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis/grant bayangan lolos sesudah turun hak:", q)
		}
	}
	var privs string
	if manager.QueryRowContext(ctx, "SELECT CONCAT(Select_priv,Insert_priv,Update_priv,Delete_priv,Create_priv,Drop_priv,Grant_priv) FROM mysql.db WHERE User='hl_user75' AND Host='%' AND Db='hl_db75'").Scan(&privs) != nil || privs != "YNNNNNN" {
		t.Fatal("residu privilege bayangan", privs)
	}
	call("POST", "/_core/databases/my875s/users/hl_user75/password-reset", "hl_user75", "", dbInput{ConfirmName: "hl_user75", NewPassword: "password-baru-75"}, 409)
	if shadow.QueryRowContext(ctx, "SELECT CURRENT_USER()").Scan(&who) != nil || who != "hl_user75@%" {
		t.Fatal("sesi bayangan berubah sesudah reset ditolak", who)
	}
	if _, e := manager.ExecContext(ctx, "DROP USER 'hl_user75'@'%'"); e != nil {
		t.Fatal(e)
	}
	call("POST", "/_core/databases/my875s/users/hl_user75/password-reset", "hl_user75", "", dbInput{ConfirmName: "hl_user75", NewPassword: "password-baru-75"}, 204)
	old := sql62(t, port, "hl_user75", "password-awal-75", "hl_db75")
	if old.PingContext(ctx) == nil {
		t.Fatal("kata sandi lama lolos sesudah reset")
	}
	old.Close()
	fresh := sql62(t, port, "hl_user75", "password-baru-75", "hl_db75")
	defer fresh.Close()
	if fresh.QueryRowContext(ctx, "SELECT v FROM catatan75 ORDER BY v LIMIT 1").Scan(&value) != nil || value != "dari-bayangan" {
		t.Fatal("baca sesudah reset", value)
	}
	if _, e := fresh.ExecContext(ctx, "INSERT INTO catatan75 VALUES('tulis-baru')"); e == nil {
		t.Fatal("hak tulis bangkit sesudah reset")
	}
}
