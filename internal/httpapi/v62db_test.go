package httpapi

import (
	"context"
	"database/sql"
	"net"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func freePort62(t *testing.T) int {
	t.Helper()
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func startPG62(t *testing.T) int {
	t.Helper()
	bins, _ := filepath.Glob("/usr/lib/postgresql/*/bin/postgres")
	if len(bins) == 0 {
		t.Skip("PostgreSQL tidak tersedia")
	}
	bin := filepath.Dir(bins[len(bins)-1])
	dir, e := os.MkdirTemp("", "hl-pg62-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root := os.Geteuid() == 0
	if root {
		os.Chmod(dir, 0755)
		os.Chown(dir, 65534, 65534)
	}
	run := func(name string, args ...string) *exec.Cmd {
		cmd := exec.Command(filepath.Join(bin, name), args...)
		cmd.Env = append(os.Environ(), "HOME="+dir)
		if root {
			cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
		}
		return cmd
	}
	if out, e := run("initdb", "-D", dir+"/data", "-U", "manager62", "--auth=trust").CombinedOutput(); e != nil {
		t.Fatalf("initdb %v %s", e, out)
	}
	port := freePort62(t)
	log, e := os.Create(dir + "/log")
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	cmd := run("postgres", "-D", dir+"/data", "-p", strconv.Itoa(port), "-k", dir, "-c", "listen_addresses=127.0.0.1")
	cmd.Stdout, cmd.Stderr = log, log
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		cmd.Process.Signal(syscall.SIGINT)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			<-done
		}
	})
	p := profile{Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	deadline := time.Now().Add(15 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		db, e := p.postgres(ctx, "postgres")
		cancel()
		if e == nil {
			db.Close()
			return port
		}
		if time.Now().After(deadline) {
			b, _ := os.ReadFile(dir + "/log")
			t.Fatalf("postgres tidak siap %v %s", e, b)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func startMaria62(t *testing.T) int {
	t.Helper()
	server, e1 := exec.LookPath("mariadbd")
	install, e2 := exec.LookPath("mariadb-install-db")
	if e1 != nil || e2 != nil {
		t.Skip("MariaDB tidak tersedia")
	}
	dir, e := os.MkdirTemp("", "hl-my62-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	username := "root"
	if os.Geteuid() != 0 {
		current, e := user.Current()
		if e != nil {
			t.Fatal(e)
		}
		username = current.Username
	}
	small := []string{"--innodb-data-file-path=ibdata1:10M:autoextend", "--innodb-temp-data-file-path=ibtmp1:1M:autoextend:max:8M", "--innodb-log-file-size=4M", "--innodb-buffer-pool-size=16M"}
	if out, e := exec.Command(install, append([]string{"--datadir=" + dir + "/data", "--auth-root-authentication-method=normal", "--skip-test-db", "--user=" + username}, small...)...).CombinedOutput(); e != nil {
		t.Fatalf("mariadb-install-db %v %s", e, out)
	}
	port := freePort62(t)
	log, e := os.Create(dir + "/log")
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	cmd := exec.Command(server, append([]string{"--user=" + username, "--datadir=" + dir + "/data", "--port=" + strconv.Itoa(port), "--bind-address=127.0.0.1", "--socket=" + dir + "/my.sock", "--pid-file=" + dir + "/my.pid", "--skip-name-resolve"}, small...)...)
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
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
			<-done
		}
	})
	deadline := time.Now().Add(20 * time.Second)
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
			t.Fatalf("mariadbd tidak siap %v %s", e, b)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func sql62(t *testing.T, port int, username, password, database string) *sql.DB {
	t.Helper()
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	cfg.User = username
	cfg.Passwd = password
	cfg.DBName = database
	cfg.Timeout = 5 * time.Second
	cfg.AllowNativePasswords = true
	connector, e := mysql.NewConnector(cfg)
	if e != nil {
		t.Fatal(e)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	return db
}

func sessionDead62(t *testing.T, label string, before int64, query func() (int64, error)) {
	t.Helper()
	after, e := query()
	if e == nil && after == before {
		t.Fatal(label, "sesi lama masih hidup", before)
	}
}

func TestPGRevokeSession62(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg62", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	for _, q := range []string{"CREATE DATABASE hl_db62", "REVOKE ALL ON DATABASE hl_db62 FROM PUBLIC"} {
		if _, e = manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside, e := p.postgres(ctx, "hl_db62")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "CREATE TABLE catatan62(v text)"); e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "INSERT INTO catatan62 VALUES('isi-62')"); e != nil {
		t.Fatal(e)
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
			t.Fatalf("%s %s %d != %d", method, path, w.Code, want)
		}
	}
	call("POST", "/_core/databases/pg62/users", "", "", dbInput{Username: "hl_user62", Password: "password-awal-62", TargetID: "hl_db62", Rights: []string{"CONNECT"}}, 200)
	inside, e = p.postgres(ctx, "hl_db62")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "GRANT SELECT ON catatan62 TO hl_user62"); e != nil {
		t.Fatal(e)
	}
	inside.Close()
	userProfile := p
	userProfile.Manager.Username = "hl_user62"
	userProfile.Manager.Password = "password-awal-62"
	connect := func() *sql.DB {
		t.Helper()
		db, e := userProfile.postgres(ctx, "hl_db62")
		if e != nil {
			t.Fatal("koneksi pengguna", e)
		}
		return db
	}
	db := connect()
	var pid int64
	var value string
	if db.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid) != nil || db.QueryRowContext(ctx, "SELECT v FROM catatan62").Scan(&value) != nil || value != "isi-62" {
		t.Fatal("baca awal", value)
	}
	call("DELETE", "/_core/databases/pg62/users/hl_user62/grants/hl_db62", "hl_user62", "hl_db62", dbInput{ConfirmName: "hl_user62"}, 204)
	sessionDead62(t, "revoke", pid, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&now)
		return now, e
	})
	db.Close()
	if db, e := userProfile.postgres(ctx, "hl_db62"); e == nil {
		db.Close()
		t.Fatal("koneksi baru lolos sesudah revoke")
	}
	call("DELETE", "/_core/databases/pg62/users/hl_user62/grants/hl_db62", "hl_user62", "hl_db62", dbInput{ConfirmName: "hl_user62"}, 204)
	call("POST", "/_core/databases/pg62/users/hl_user62/grants", "hl_user62", "", dbInput{TargetID: "hl_db62", Rights: []string{"CONNECT"}}, 200)
	db = connect()
	if db.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid) != nil {
		t.Fatal("pid sesudah grant ulang")
	}
	call("POST", "/_core/databases/pg62/users/hl_user62/password-reset", "hl_user62", "", dbInput{ConfirmName: "hl_user62", NewPassword: "password-baru-62"}, 204)
	sessionDead62(t, "reset", pid, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&now)
		return now, e
	})
	db.Close()
}

func TestSQLRevokeSession62(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my62", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{"CREATE DATABASE hl_db62", "CREATE TABLE hl_db62.catatan62(v VARCHAR(50))", "INSERT INTO hl_db62.catatan62 VALUES('isi-62')"} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db62"}, nil }, sqlDB: manager}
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
	call("POST", "/_core/databases/my62/users", "", "", dbInput{Username: "hl_user62", Password: "password-awal-62", TargetID: "hl_db62", Rights: []string{"readWrite"}}, 200)
	db := sql62(t, port, "hl_user62", "password-awal-62", "hl_db62")
	var id int64
	var value string
	if db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id) != nil || db.QueryRowContext(ctx, "SELECT v FROM catatan62").Scan(&value) != nil || value != "isi-62" {
		t.Fatal("baca awal", value)
	}
	if _, e := db.ExecContext(ctx, "INSERT INTO catatan62 VALUES('tulis-awal')"); e != nil {
		t.Fatal("tulis awal", e)
	}
	call("PATCH", "/_core/databases/my62/users/hl_user62/grants/hl_db62", "hl_user62", "hl_db62", dbInput{Rights: []string{"read"}}, 200)
	sessionDead62(t, "turun hak", id, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	db.Close()
	db = sql62(t, port, "hl_user62", "password-awal-62", "hl_db62")
	if db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id) != nil {
		t.Fatal("koneksi sesudah turun hak")
	}
	if _, e := db.ExecContext(ctx, "INSERT INTO catatan62 VALUES('tulis-ditolak')"); e == nil {
		t.Fatal("tulis lolos sesudah turun hak")
	}
	call("DELETE", "/_core/databases/my62/users/hl_user62/grants/hl_db62", "hl_user62", "hl_db62", dbInput{ConfirmName: "hl_user62"}, 204)
	sessionDead62(t, "revoke", id, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	db.Close()
	call("DELETE", "/_core/databases/my62/users/hl_user62/grants/hl_db62", "hl_user62", "hl_db62", dbInput{ConfirmName: "hl_user62"}, 204)
	call("POST", "/_core/databases/my62/users/hl_user62/grants", "hl_user62", "", dbInput{TargetID: "hl_db62", Rights: []string{"readWrite"}}, 200)
	db = sql62(t, port, "hl_user62", "password-awal-62", "hl_db62")
	if db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id) != nil {
		t.Fatal("koneksi sesudah grant ulang")
	}
	call("POST", "/_core/databases/my62/users/hl_user62/password-reset", "hl_user62", "", dbInput{ConfirmName: "hl_user62", NewPassword: "password-baru-62"}, 204)
	sessionDead62(t, "reset", id, func() (int64, error) {
		var now int64
		e := db.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&now)
		return now, e
	})
	db.Close()
	old := sql62(t, port, "hl_user62", "password-awal-62", "hl_db62")
	if old.PingContext(ctx) == nil {
		t.Fatal("kata sandi lama lolos sesudah reset")
	}
	old.Close()
	fresh := sql62(t, port, "hl_user62", "password-baru-62", "hl_db62")
	if fresh.PingContext(ctx) != nil {
		t.Fatal("kata sandi baru ditolak")
	}
	fresh.Close()
}
