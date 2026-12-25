package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func fakeNative(t *testing.T, dir, name, script string) string {
	t.Helper()
	p := dir + "/" + name
	if os.WriteFile(p, []byte("#!/bin/sh\n"+script), 0700) != nil {
		t.Fatal(name)
	}
	if name == "qucloud" {
		if os.MkdirAll(dir+"/web", 0700) != nil || os.WriteFile(dir+"/web/index.html", []byte("<title>Qucloud</title>"), 0600) != nil {
			t.Fatal("bundle web palsu")
		}
	}
	return p
}

func nativeModule(t *testing.T) (*module, string, string) {
	t.Helper()
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	return &module{home: home, auth: &auth{dir: state}, plans: map[string]plan{}}, home, state
}

func nativeDeploy(t *testing.T, m *module, in installRequest) obj {
	t.Helper()
	call := func(path string) obj {
		b, _ := json.Marshal(in)
		r := httptest.NewRequest("POST", "/_core/deployments"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		m.deploy(w, r)
		var reply obj
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return reply
	}
	in.PlanID = call("/validate")["planId"].(string)
	job := call("")["jobId"].(string)
	for range 200 {
		var row obj
		if readJSON(m.dir+"/job-"+job, &row) && row["state"] != "running" {
			if row["state"] != "ready" {
				t.Fatal("job", row)
			}
			return row
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("job timeout")
	return nil
}

func TestCatalogNative56(t *testing.T) {
	var apps []app
	if json.Unmarshal(catalog, &apps) != nil {
		t.Fatal("catalog")
	}
	seen := map[string]bool{}
	for _, a := range apps {
		seen[a.ID] = true
		if a.ID == "immich" || a.ID == "wireguard" {
			t.Fatal("removed app present", a.ID)
		}
	}
	if !seen["qucloud"] || !seen["networkserver"] || templates["immich"].Port != 0 || templates["wireguard"].Port != 0 || templates["qucloud"].Port != 0 || templates["networkserver"].Port != 0 {
		t.Fatal("native catalog", seen)
	}
}

func TestQucloudNative56(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := fakeNative(t, state, "qucloud", "if [ \"$1\" = admin ]; then cat > \"$HOME/admin-input\"; echo \"$2 $3 $4 $5 $6\" > \"$HOME/admin-args\"; exit 0; fi\nexec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"LISTEN_ADDR\"].split(\":\")[1])),type(\"H\",(http.server.BaseHTTPRequestHandler,),{\"do_GET\":lambda s:(s.send_response(200),s.end_headers(),s.wfile.write(b\"ok\")),\"log_message\":lambda *a:None})).serve_forever()'\n")
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "qucloud", Port: freePort62(t), AdminName: "Bang Fiqul", AdminEmail: "admin@example.org", InitialPassword: "kata-sandi-admin-15"}
	if !in.nativeValid("qucloud") {
		t.Fatal("valid setup rejected")
	}
	bad := in
	bad.InitialPassword = "pendek"
	if bad.nativeValid("qucloud") {
		t.Fatal("short password accepted")
	}
	nativeDeploy(t, m, in)
	if rows := m.history(); len(rows) != 1 || rows[0]["name"] != "qucloud" || rows[0]["ok"] != true {
		t.Fatal(rows)
	}
	env, e := os.ReadFile(home + "/qucloud/config/env")
	if e != nil || !strings.Contains(string(env), "STORAGE_LOCAL_DIR="+home+"/qucloud/storage") || !strings.Contains(string(env), "DB_DRIVER=sqlite") || !strings.Contains(string(env), "ENCRYPTION_KEYS=v1=") || strings.Contains(string(env), "ENCRYPTION_KEYS=v1:") {
		t.Fatal("local storage env", e)
	}
	args, _ := os.ReadFile(state + "/admin-args")
	input, _ := os.ReadFile(state + "/admin-input")
	if !strings.Contains(string(args), "bootstrap --email admin@example.org --name Bang Fiqul") || strings.TrimSpace(string(input)) != in.InitialPassword {
		t.Fatal("bootstrap", args)
	}
	if !regular(state+"/installed-qucloud") || !regular(state+"/native-units/homelabs-qucloud.service") {
		t.Fatal("installed marker")
	}
	if pid, e := os.ReadFile(home + "/qucloud/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range strings.TrimSpace(s) {
		n = n*10 + int(c-'0')
	}
	return n
}

func TestNetworkServerNative56(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := fakeNative(t, state, "wgdash", "if [ \"$1\" = passwd ]; then mkdir -p \"$WG_DIR\"; cat > \"$WG_DIR/password\"; exit 0; fi\nexec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"WG_LISTEN\"].split(\":\")[1])),http.server.SimpleHTTPRequestHandler).serve_forever()'\n")
	t.Setenv("HL_NETWORK_SERVER_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "networkserver", Port: 18787, InitialPassword: "admin-network-1"}
	nativeDeploy(t, m, in)
	b, e := os.ReadFile(home + "/networkserver/data/password")
	if e != nil || !strings.Contains(string(b), in.InitialPassword) || !regular(state+"/installed-networkserver") {
		t.Fatal("password setup", e)
	}
	if pid, e := os.ReadFile(home + "/networkserver/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
	_ = http.MethodPost
}

func TestQucloudMigration56(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := fakeNative(t, state, "qucloud", "if [ \"$1\" = migration ] && [ \"$2\" = verify ]; then test -n \"$QUCLOUD_MIGRATION_PASSPHRASE\" && test -f \"$4\"; exit $?; fi\nif [ \"$1\" = migration ] && [ \"$2\" = import ]; then mkdir -p \"$6/data\" \"$6/storage\"; printf 'db' > \"$6/data/qucloud.db\"; printf 'ENCRYPTION_KEYS=v1=tetap\\nCSRF_HMAC_KEY=tetap\\nAPP_ORIGIN=http://lama:1\\nSTORAGE_LOCAL_DIR=/lama/storage\\n' > \"$6/.env\"; exit 0; fi\nexec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"LISTEN_ADDR\"].split(\":\")[1])),type(\"H\",(http.server.BaseHTTPRequestHandler,),{\"do_GET\":lambda s:(s.send_response(200),s.end_headers(),s.wfile.write(b\"ok\")),\"log_message\":lambda *a:None})).serve_forever()'\n")
	pkg := state + "/pindah.qcmig"
	if os.WriteFile(pkg, []byte("paket-migrasi"), 0600) != nil {
		t.Fatal("pkg")
	}
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "qucloud", Port: 18081, MigrationFile: pkg, MigrationPassphrase: "passphrase-paket-12"}
	if !in.nativeValid("qucloud") {
		t.Fatal("valid migration rejected")
	}
	bad := in
	bad.MigrationPassphrase = "pendek"
	if bad.nativeValid("qucloud") {
		t.Fatal("short passphrase accepted")
	}
	nativeDeploy(t, m, in)
	env, e := os.ReadFile(home + "/qucloud/config/env")
	if b, e2 := os.ReadFile(pkg); e2 != nil || string(b) != "paket-migrasi" || !regular(home+"/qucloud/data/qucloud.db") || e != nil {
		t.Fatal("migration result", e)
	}
	for _, want := range []string{"ENCRYPTION_KEYS=v1=tetap", "APP_ORIGIN=http://127.0.0.1:18081", "LISTEN_ADDR=127.0.0.1:28081", "HL_QC_PORT=18081", "STORAGE_LOCAL_DIR=" + home + "/qucloud/storage", "DATABASE_URL=sqlite://" + home + "/qucloud/data/qucloud.db"} {
		if !strings.Contains(string(env), want) {
			t.Fatal("env keep-key", want, string(env))
		}
	}
	if pid, e := os.ReadFile(home + "/qucloud/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}
