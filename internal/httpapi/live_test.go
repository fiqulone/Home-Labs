package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestLab35SQL(t *testing.T) {
	secret := os.Getenv("HL_LAB_SQL")
	if secret == "" {
		t.Skip()
	}
	for engine, port := range map[string]int{"mariadb": 59434, "mysql": 59435} {
		t.Run(engine, func(t *testing.T) {
			p := profile{ID: "local", Engine: engine, Host: "127.0.0.1", Port: port}
			p.Manager.Username = "tester"
			p.Manager.Password = secret
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
			defer cancel()
			c, e := p.connect(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer c.close()
			m := (&auth{dir: t.TempDir()}).modules(http.NewServeMux(), "localhost", t.TempDir())
			name := "hl_test" + strings.ToLower(rand.Text()[:8])
			if e = c.create(name); e != nil {
				t.Fatal(e)
			}
			defer c.sqlDB.Exec("DROP DATABASE " + name)
			if _, e = c.sqlDB.Exec("CREATE TABLE " + name + ".sample (id INT)"); e != nil {
				t.Fatal(e)
			}
			testEmptyCatalog(t, ctx, m, p, c)
			x := dbInput{Username: name, Password: rand.Text(), NewPassword: rand.Text(), Rights: []string{"read"}, TargetID: name, ConfirmName: name}
			call := func(method, path string, code int) {
				t.Helper()
				r := httptest.NewRequest(method, "/_core/databases/local/users"+path, nil)
				if path != "" {
					r.SetPathValue("userId", name)
				}
				w := httptest.NewRecorder()
				m.catalogs(ctx, w, r, p, x)
				if w.Code != code {
					t.Fatal(method, path, w.Code, w.Body.String())
				}
				if method == "GET" && !strings.Contains(w.Body.String(), name) {
					t.Fatal("user list")
				}
			}
			call("POST", "", 200)
			defer c.sqlDB.Exec("DROP USER '" + name + "'@'127.0.0.1'")
			call("GET", "", 200)
			details, err := sqlDetails(ctx, c.sqlDB)
			if err != nil || details[name]["tables"] != uint64(1) {
				t.Fatal("metadata", err, details[name])
			}
			grants, err := sqlPermissions(ctx, c.sqlDB)
			if err != nil || len(grants[name]) != 1 || grants[name][0]["role"] != "SELECT" {
				t.Fatal("permissions", err, grants[name])
			}
			check := func(read, write bool) {
				t.Helper()
				a := p
				a.Manager.Username = name
				a.Manager.Password = x.Password
				app, e := a.connect(ctx)
				if e != nil {
					t.Fatal(e)
				}
				defer app.close()
				if a.ping(ctx, name) != read {
					t.Fatal("database permission", read)
				}
				var n int
				e = app.sqlDB.QueryRow("SELECT COUNT(*) FROM " + name + ".sample").Scan(&n)
				if (e == nil) != read {
					t.Fatal("read", e)
				}
				_, e = app.sqlDB.Exec("INSERT INTO " + name + ".sample VALUES (1)")
				if (e == nil) != write {
					t.Fatal("write", e)
				}
			}
			path := "/" + name + "/grants/" + name
			check(true, false)
			x.Rights = []string{"readWrite"}
			call("PATCH", path, 200)
			check(true, true)
			if os.Getenv("HL_TEST_DUMP") == "1" {
				testDump(t, p, name)
			}
			x.Rights = []string{"read"}
			call("PATCH", path, 200)
			check(true, false)
			call("POST", "/"+name+"/password-reset", 204)
			x.Password = x.NewPassword
			check(true, false)
			call("DELETE", path, 204)
			check(false, false)
		})
	}
}
func TestLab35Engine(t *testing.T) {
	if os.Getenv("HL_LAB_DOCKER") != "1" {
		t.Skip()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()
	home, state := t.TempDir(), t.TempDir()
	os.WriteFile(state+"/account", []byte("pending"), 0600)
	if e := Register(state, home); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	a, err := load(state)
	if err != nil || a.create("operator", rand.Text()) != 303 {
		t.Fatal("akun")
	}
	m := a.modules(mux, "localhost", home)
	app := "lab" + strings.ToLower(rand.Text()[:6])
	dir := home + "/" + app
	os.MkdirAll(dir+"/data", 0700)
	os.WriteFile(dir+"/data/input", []byte("persist"), 0600)
	spec := obj{"services": obj{"app": obj{"image": "homelabs-test:local", "restart": "no", "volumes": bindData("./data", "/data")}}}
	atomicWrite(dir+"/compose.yaml", spec)
	hash := digest(dir + "/compose.yaml")
	cli := func(args ...string) string {
		cmd := exec.CommandContext(ctx, "docker", append([]string{"--host", "unix://" + socket()}, args...)...)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	id := cli("run", "-d", "--stop-timeout=1", "--network=none", "--label", "com.docker.compose.project=homelabs-"+app, "--label", "com.docker.compose.service=app", "--mount", "type=bind,src="+dir+"/data,dst=/data", "homelabs-test:local", "/bin/busybox", "sh", "-c", "echo ready35; exec /bin/busybox sleep 3600")
	defer cli("rm", "-f", id)
	if !dockerID.MatchString(id) || !m.capture(ctx, app, hash, spec) {
		t.Fatal("capture", id)
	}
	atomicWrite(state+"/installed-"+app, obj{"id": app, "manifest": hash, "inode": identity(dir).Ino})
	cli("stop", "-t", "1", id)
	if m.resume(ctx, app, "next") || !m.resume(ctx, app, "next") {
		t.Fatal("resume")
	}
	if cli("exec", id, "/bin/busybox", "cat", "/data/input") != "persist" {
		t.Fatal("data")
	}
	call := func(method, path string) string {
		t.Helper()
		req := httptest.NewRequest(method, fmt.Sprintf("/_core/containers/%s%s", id, path), nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if !strings.Contains(call("GET", ""), "running") || !strings.Contains(call("GET", "/logs"), "ready35") || !strings.Contains(call("GET", "/stats"), "cpu") {
		t.Fatal("container status")
	}
	if os.Getenv("HL_TEST_ENGINE50") == "1" {
		testEvidence50(t, a, m, mux, id, app)
	}
	call("POST", "/restart")
	restart := func() {
		before := engineEpoch(bootID())
		if before == bootID() {
			t.Fatal("identitas Docker")
		}
		restartCmd := exec.CommandContext(ctx, "systemctl", "restart", "docker")
		if os.Getenv("HL_TEST_ENGINE50") == "1" {
			restartCmd = exec.CommandContext(ctx, "/bin/sh", "/restart")
		}
		if out, err := restartCmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
		after := engineEpoch(bootID())
		if after == before || after == bootID() {
			t.Fatal("generasi Docker")
		}
		if cli("inspect", "-f", "{{.State.Status}}", id) != "exited" {
			t.Fatal("status Docker")
		}
		done, ended := make(chan struct{}), make(chan struct{})
		go func() { defer close(ended); m.recoverBoot(done) }()
		defer func() { close(done); <-ended }()
		for until := time.Now().Add(85 * time.Second); time.Now().Before(until); time.Sleep(time.Second) {
			var plan resumePlan
			if readJSON(state+"/resume-"+app, &plan) && plan.Boot == after {
				t.Log("loop otomatis", after)
				return
			}
		}
		t.Fatal("pemulihan Docker otomatis")
	}
	line, _ := os.ReadFile("/proc/cmdline")
	vm := os.Getenv("HL_TEST_RESTART48") == "1" && (strings.Contains(string(line), "hlvm47") || strings.Contains(string(line), "hlvm50"))
	if vm {
		restart()
		if cli("exec", id, "/bin/busybox", "cat", "/data/input") != "persist" {
			t.Fatal("isi")
		}
	}
	call("POST", "/stop")
	if vm {
		restart()
	}
	if !m.resume(ctx, app, "later") || cli("inspect", "-f", "{{.State.Status}}", id) != "exited" {
		t.Fatal("manual stop")
	}
	call("POST", "/start")
	if !strings.Contains(call("GET", ""), "running") {
		t.Fatal("start")
	}
}
