package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func expand68(t *testing.T, id string, real bool) installRequest {
	t.Helper()
	pins := pinSet{Images: map[string]string{}}
	for _, svc := range templates[id].Services {
		pins.Images[svc.Image] = svc.Image[:strings.LastIndex(svc.Image, ":")] + "@sha256:" + strings.Repeat("a", 64)
	}
	in := installRequest{Port: 19080}
	if _, ok := in.expand(id, pins, real); !ok {
		t.Fatal("expand", id, real)
	}
	return in
}

func env68(t *testing.T, in installRequest, service string) map[string]string {
	t.Helper()
	row, ok := in.services[service].(obj)
	if !ok {
		t.Fatal("layanan", service)
	}
	env, _ := row["environment"].(map[string]string)
	return env
}

func TestBundledStackSeparation68(t *testing.T) {
	seen := map[string]string{}
	for _, id := range []string{"nextcloud", "paperlessngx"} {
		plan := expand68(t, id, false)
		if env68(t, plan, "database")["APP_DB_PASSWORD"] != "@db" || env68(t, plan, "redis")["REDISCLI_AUTH"] != "@redis" {
			t.Fatal("rencana harus memakai placeholder", id)
		}
		in := expand68(t, id, true)
		app, database, redis := env68(t, in, "app"), env68(t, in, "database"), env68(t, in, "redis")
		dbPass, rootPass := database["APP_DB_PASSWORD"], database["POSTGRES_PASSWORD"]
		if database["POSTGRES_USER"] != "postgres" || database["POSTGRES_DB"] != "postgres" || dbPass == "" || rootPass == "" || dbPass == rootPass {
			t.Fatal("akun database bawaan tidak terpisah", id, database)
		}
		appDBPass := app["POSTGRES_PASSWORD"]
		if id == "paperlessngx" {
			appDBPass = app["PAPERLESS_DBPASS"]
		}
		if appDBPass != dbPass {
			t.Fatal("kata sandi app tidak cocok dengan peran app", id)
		}
		redisPass := redis["REDISCLI_AUTH"]
		command := in.services["redis"].(obj)["command"].([]string)
		if redisPass == "" || command[len(command)-1] != redisPass || command[len(command)-2] != "--requirepass" {
			t.Fatal("redis bawaan tanpa kata sandi", id, command)
		}
		if id == "nextcloud" && app["REDIS_HOST_PASSWORD"] != redisPass {
			t.Fatal("nextcloud tidak memakai kata sandi redis")
		}
		if id == "paperlessngx" && app["PAPERLESS_REDIS"] != "redis://:"+redisPass+"@redis:6379" {
			t.Fatal("paperless tidak memakai kata sandi redis", app["PAPERLESS_REDIS"])
		}
		secrets := map[string]string{"db": dbPass, "root": rootPass, "redis": redisPass}
		if id == "paperlessngx" {
			secrets["secret"] = app["PAPERLESS_SECRET_KEY"]
			secrets["admin"] = app["PAPERLESS_ADMIN_PASSWORD"]
		}
		for kind, value := range secrets {
			if len(value) < 40 || strings.HasPrefix(value, "@") {
				t.Fatal("rahasia lemah", id, kind)
			}
			if other, dup := seen[value]; dup {
				t.Fatal("rahasia dipakai ulang", id, kind, other)
			}
			seen[value] = id + "/" + kind
			if strings.Contains(strings.Join(in.details, " "), value) {
				t.Fatal("rahasia bocor ke rincian rencana", id, kind)
			}
		}
		sources := map[string]string{}
		for name, raw := range in.services {
			row := raw.(obj)
			ports, _ := row["ports"].([]string)
			if name != "app" && len(ports) > 0 {
				t.Fatal("layanan internal membuka port", id, name, ports)
			}
			for _, port := range ports {
				if !strings.HasPrefix(port, "127.0.0.1:") {
					t.Fatal("port app tidak loopback", id, port)
				}
			}
			for _, mount := range row["volumes"].([]obj) {
				source := mount["source"].(string)
				if other, dup := sources[source]; dup {
					t.Fatal("data layanan berbagi folder", id, source, other, name)
				}
				sources[source] = name
			}
		}
		configs, ok := in.configs["db-init"].(obj)
		if !ok || !strings.Contains(configs["content"].(string), "CREATE ROLE app LOGIN NOSUPERUSER") || !strings.Contains(configs["content"].(string), "REVOKE CONNECT, TEMPORARY ON DATABASE postgres FROM PUBLIC") || strings.Contains(configs["content"].(string), "$") {
			t.Fatal("skrip init database tidak lengkap", id)
		}
		for _, value := range secrets {
			if strings.Contains(configs["content"].(string), value) {
				t.Fatal("rahasia tertanam di skrip init", id)
			}
		}
		mounts := in.services["database"].(obj)["configs"].([]obj)
		if len(mounts) != 1 || mounts[0]["target"] != "/docker-entrypoint-initdb.d/10-app.sh" {
			t.Fatal("skrip init tidak terpasang", id, mounts)
		}
		spec := obj{"services": in.services, "configs": in.configs}
		raw, e := json.Marshal(spec)
		if e != nil {
			t.Fatal(e)
		}
		if cli := os.Getenv("HL_TEST_COMPOSE"); cli != "" {
			file := filepath.Join(t.TempDir(), "compose.yaml")
			if os.WriteFile(file, raw, 0600) != nil {
				t.Fatal("tulis compose")
			}
			if out, e := exec.Command(cli, "-f", file, "config", "--quiet").CombinedOutput(); e != nil {
				t.Fatal("compose tidak valid", id, e, string(out))
			}
		}
	}
}

type pg68 struct {
	dir, bin, rootPass, appPass string
	port                        int
	cmd                         *exec.Cmd
	log                         *os.File
}

func (p *pg68) run(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(p.bin, name), args...)
	cmd.Env = append(os.Environ(), "HOME="+p.dir)
	if os.Geteuid() == 0 {
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
	}
	return cmd
}

func (p *pg68) start(t *testing.T) {
	t.Helper()
	log, e := os.Create(p.dir + "/log")
	if e != nil {
		t.Fatal(e)
	}
	p.log = log
	p.cmd = p.run("postgres", "-D", p.dir+"/data", "-p", strconv.Itoa(p.port), "-k", p.dir, "-c", "listen_addresses=127.0.0.1")
	p.cmd.Stdout, p.cmd.Stderr = log, log
	if e = p.cmd.Start(); e != nil {
		t.Fatal(e)
	}
	profile := profile{Engine: "postgresql", Host: "127.0.0.1", Port: p.port}
	profile.Manager.Username = "postgres"
	profile.Manager.Password = p.rootPass
	deadline := time.Now().Add(20 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		db, e := profile.postgres(ctx, "postgres")
		cancel()
		if e == nil {
			db.Close()
			return
		}
		if time.Now().After(deadline) {
			b, _ := os.ReadFile(p.dir + "/log")
			t.Fatal("postgres tidak siap", e, string(b))
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (p *pg68) stop() {
	if p.cmd != nil && p.cmd.Process != nil {
		p.cmd.Process.Signal(syscall.SIGINT)
		done := make(chan error, 1)
		go func() { done <- p.cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			p.cmd.Process.Kill()
			<-done
		}
		p.cmd = nil
	}
	if p.log != nil {
		p.log.Close()
		p.log = nil
	}
}

func startBundledPG68(t *testing.T, marker string) *pg68 {
	t.Helper()
	bins, _ := filepath.Glob("/usr/lib/postgresql/*/bin/postgres")
	if len(bins) == 0 {
		t.Skip("PostgreSQL tidak tersedia")
	}
	dir, e := os.MkdirTemp("", "hl-pg68-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if os.Geteuid() == 0 {
		os.Chmod(dir, 0755)
		os.Chown(dir, 65534, 65534)
	}
	p := &pg68{dir: dir, bin: filepath.Dir(bins[len(bins)-1]), rootPass: "root-pass-68-" + marker, appPass: "app-pass-68-" + marker, port: freePort62(t)}
	pwfile := dir + "/pw"
	if os.WriteFile(pwfile, []byte(p.rootPass+"\n"), 0600) != nil {
		t.Fatal("pwfile")
	}
	if os.Geteuid() == 0 {
		os.Chown(pwfile, 65534, 65534)
	}
	if out, e := p.run("initdb", "-D", dir+"/data", "-U", "postgres", "--auth=scram-sha-256", "--pwfile="+pwfile).CombinedOutput(); e != nil {
		t.Fatalf("initdb %v %s", e, out)
	}
	p.start(t)
	t.Cleanup(p.stop)
	script := exec.Command("/bin/sh", "-c", dbInitScript)
	script.Env = append(os.Environ(), "PATH="+p.bin+":/usr/bin:/bin", "PGHOST="+dir, "PGPORT="+strconv.Itoa(p.port), "PGPASSWORD="+p.rootPass, "POSTGRES_USER=postgres", "POSTGRES_DB=postgres", "APP_DB_PASSWORD="+p.appPass)
	if os.Geteuid() == 0 {
		script.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
	}
	if out, e := script.CombinedOutput(); e != nil {
		t.Fatalf("skrip init %v %s", e, out)
	}
	return p
}

func (p *pg68) appDB(t *testing.T, password, dbName string) bool {
	t.Helper()
	profile := profile{Engine: "postgresql", Host: "127.0.0.1", Port: p.port}
	profile.Manager.Username = "app"
	profile.Manager.Password = password
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, e := profile.postgres(ctx, dbName)
	if e != nil {
		return false
	}
	defer db.Close()
	return db.PingContext(ctx) == nil
}

func TestBundledPostgresRights68(t *testing.T) {
	first := startBundledPG68(t, "satu")
	second := startBundledPG68(t, "dua")
	for _, item := range []struct {
		p      *pg68
		marker string
	}{{first, "satu"}, {second, "dua"}} {
		profile := profile{Engine: "postgresql", Host: "127.0.0.1", Port: item.p.port}
		profile.Manager.Username = "app"
		profile.Manager.Password = item.p.appPass
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		db, e := profile.postgres(ctx, "app")
		if e != nil {
			cancel()
			t.Fatal("login app", item.marker, e)
		}
		var super, createDB, createRole bool
		if e = db.QueryRowContext(ctx, "SELECT rolsuper, rolcreatedb, rolcreaterole FROM pg_roles WHERE rolname='app'").Scan(&super, &createDB, &createRole); e != nil || super || createDB || createRole {
			t.Fatal("hak app berlebih", item.marker, super, createDB, createRole, e)
		}
		if _, e = db.ExecContext(ctx, "CREATE TABLE marker (value text)"); e != nil {
			t.Fatal("buat tabel", item.marker, e)
		}
		if _, e = db.ExecContext(ctx, "INSERT INTO marker VALUES ($1)", item.marker); e != nil {
			t.Fatal("isi tabel", item.marker, e)
		}
		if _, e = db.ExecContext(ctx, "CREATE EXTENSION IF NOT EXISTS pg_trgm"); e != nil {
			t.Fatal("ekstensi tepercaya pemilik database", item.marker, e)
		}
		if _, e = db.ExecContext(ctx, "CREATE DATABASE lain"); e == nil {
			t.Fatal("app dapat membuat database", item.marker)
		}
		if _, e = db.ExecContext(ctx, "CREATE ROLE lain LOGIN"); e == nil {
			t.Fatal("app dapat membuat peran", item.marker)
		}
		db.Close()
		cancel()
		if item.p.appDB(t, item.p.appPass, "postgres") {
			t.Fatal("app dapat masuk database postgres", item.marker)
		}
		if item.p.appDB(t, item.p.rootPass, "app") {
			t.Fatal("kata sandi superuser diterima sebagai app", item.marker)
		}
	}
	if first.appDB(t, second.appPass, "app") || second.appDB(t, first.appPass, "app") {
		t.Fatal("kata sandi app lintas stack diterima")
	}
	first.stop()
	first.start(t)
	profile := profile{Engine: "postgresql", Host: "127.0.0.1", Port: first.port}
	profile.Manager.Username = "app"
	profile.Manager.Password = first.appPass
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, e := profile.postgres(ctx, "app")
	if e != nil {
		t.Fatal("login sesudah restart", e)
	}
	defer db.Close()
	var marker string
	if e = db.QueryRowContext(ctx, "SELECT value FROM marker").Scan(&marker); e != nil || marker != "satu" {
		t.Fatal("data sesudah restart", marker, e)
	}
}

func TestContainerDependencyGate68(t *testing.T) {
	state, home := t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("registrasi")
	}
	a, e := load(state)
	if e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", home)
	dir := m.appDir("nextcloud")
	ids := map[string]string{"app": strings.Repeat("a", 64), "database": strings.Repeat("b", 64), "redis": strings.Repeat("c", 64)}
	targets := map[string]string{"app": "/var/www/html", "database": "/var/lib/postgresql/data", "redis": "/data"}
	for _, folder := range []string{dir, dir + "/data", dir + "/config", dir + "/data/app", dir + "/data/database", dir + "/data/database/global", dir + "/data/redis", dir + "/data/redis/appendonlydir"} {
		if os.Mkdir(folder, 0700) != nil {
			t.Fatal("folder", folder)
		}
	}
	for file, content := range map[string]string{dir + "/data/app/isi": "x", dir + "/data/database/PG_VERSION": "16", dir + "/data/database/global/pg_control": "x", dir + "/data/redis/appendonlydir/appendonly.aof.manifest": "x"} {
		if os.WriteFile(file, []byte(content), 0600) != nil {
			t.Fatal("berkas", file)
		}
	}
	spec := obj{"services": obj{}}
	if atomicWrite(dir+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	manifest := digest(dir + "/compose.yaml")
	if atomicWrite(state+"/installed-nextcloud", obj{"id": "nextcloud", "manifest": manifest, "inode": identity(dir).Ino}) != nil {
		t.Fatal("installed")
	}
	plan := resumePlan{Manifest: manifest, Order: []string{"database", "redis", "app"}, Services: map[string]resumeService{}}
	for name, id := range ids {
		source := dir + "/data/" + name
		service := resumeService{ID: id, Source: source, Target: targets[name], Inode: identity(source).Ino, Enabled: true}
		if name == "app" {
			service.Depends = []string{"database", "redis"}
		}
		plan.Services[name] = service
	}
	if atomicWrite(state+"/resume-nextcloud", plan) != nil {
		t.Fatal("resume")
	}
	states := map[string]string{"app": "exited", "database": "exited", "redis": "exited"}
	health := map[string]string{"database": "healthy", "redis": "healthy"}
	calls := []string{}
	m.engine = func(ctx context.Context, verb, path string) ([]byte, error) {
		calls = append(calls, verb+" "+path)
		if verb == "GET" && path == "/containers/json?all=true" {
			rows := []obj{}
			for name, id := range ids {
				rows = append(rows, obj{"Id": id, "Names": []string{"/homelabs-nextcloud-" + name + "-1"}, "Image": "x", "ImageID": "sha256:" + strings.Repeat("d", 64), "State": states[name], "Status": states[name], "Labels": map[string]string{"com.docker.compose.project": "homelabs-nextcloud", "com.docker.compose.service": name}})
			}
			return json.Marshal(rows)
		}
		for name, id := range ids {
			if verb == "GET" && path == "/containers/"+id+"/json" {
				return json.Marshal(obj{"State": obj{"Status": states[name], "Health": obj{"Status": health[name]}}})
			}
			if verb == "POST" && strings.HasPrefix(path, "/containers/"+id+"/") {
				action := strings.TrimPrefix(path, "/containers/"+id+"/")
				if action == "stop" {
					states[name] = "exited"
				} else {
					states[name] = "running"
				}
				return nil, nil
			}
		}
		return nil, fmt.Errorf("panggilan tak dikenal %s %s", verb, path)
	}
	call := func(service, action string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "/_core/containers/"+ids[service]+"/"+action, bytes.NewReader([]byte("{}")))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(service, action, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	enabled := func(service string) bool {
		t.Helper()
		var saved resumePlan
		if !readJSON(state+"/resume-nextcloud", &saved) {
			t.Fatal("baca resume")
		}
		return saved.Services[service].Enabled
	}
	if body := call("app", "start", 409); !strings.Contains(body, "dependensi") || states["app"] != "exited" {
		t.Fatal("app mulai sebelum dependensi", body, states)
	}
	call("database", "start", 200)
	health["redis"] = "starting"
	call("redis", "start", 200)
	if body := call("app", "start", 409); !strings.Contains(body, "sehat") {
		t.Fatal("app mulai sebelum redis sehat", body)
	}
	health["redis"] = "healthy"
	call("app", "start", 200)
	if body := call("database", "stop", 409); !strings.Contains(body, "pemakai") || states["database"] != "running" || !enabled("database") {
		t.Fatal("database berhenti saat app jalan", body, states)
	}
	if body := call("redis", "stop", 409); !strings.Contains(body, "pemakai") || states["redis"] != "running" {
		t.Fatal("redis berhenti saat app jalan", body, states)
	}
	call("app", "stop", 200)
	if enabled("app") {
		t.Fatal("niat stop app tidak tersimpan")
	}
	reloaded, e := load(state)
	if e != nil {
		t.Fatal(e)
	}
	mux2 := http.NewServeMux()
	m2 := reloaded.modules(mux2, "localhost", home)
	m2.engine = m.engine
	var saved resumePlan
	if !readJSON(state+"/resume-nextcloud", &saved) || saved.Services["app"].Enabled || !saved.Services["database"].Enabled {
		t.Fatal("niat layanan tidak terbaca ulang sesudah restart panel", saved.Services)
	}
	call("database", "stop", 200)
	call("redis", "stop", 200)
	if enabled("database") || enabled("redis") {
		t.Fatal("niat stop dependensi tidak tersimpan")
	}
	for _, entry := range calls {
		if strings.Contains(entry, "/containers/"+ids["app"]+"/start") && states["app"] == "running" {
			t.Fatal("app berjalan tanpa dependensi")
		}
	}
}

func TestAPIEffectReread68(t *testing.T) {
	state, home := t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("registrasi")
	}
	a, e := load(state)
	if e != nil {
		t.Fatal(e)
	}
	if a.create("buruk\nnama", "kata-sandi-68") != 400 {
		t.Fatal("username kontrol diterima")
	}
	if a.create("operator", "kata-sandi-68") != 303 {
		t.Fatal("akun")
	}
	if atomicWrite(state+"/preferences", obj{"backupRetention": 7, "theme": "night", "serverName": "buruk\nnama", "zone": "Mars/Olympus", "unit": "Kelvin", "clock": "25 jam", "timeout": 30, "alerts": obj{"backup": false}}) != nil {
		t.Fatal("preferensi rusak")
	}
	serve := func() (*http.ServeMux, *auth) {
		loaded, e := load(state)
		if e != nil {
			t.Fatal(e)
		}
		loaded.sessions["owner"] = time.Now().Add(time.Hour)
		loaded.sessions["second"] = time.Now().Add(time.Hour)
		mux := http.NewServeMux()
		loaded.modules(mux, "localhost", home)
		return mux, loaded
	}
	mux, _ := serve()
	call := func(mux *http.ServeMux, method, path string, body obj, session string, want int) obj {
		t.Helper()
		raw, _ := json.Marshal(body)
		if body == nil {
			raw = nil
		}
		r := httptest.NewRequest(method, "/_core/"+path, bytes.NewReader(raw))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
		var out obj
		if w.Body.Len() > 0 {
			json.Unmarshal(w.Body.Bytes(), &out)
		}
		return out
	}
	if got := call(mux, "PATCH", "me", obj{"displayName": "  Bang Fiqul  "}, "owner", 200); got["displayName"] != "Bang Fiqul" {
		t.Fatal("nama tampilan", got)
	}
	call(mux, "PATCH", "me", obj{"displayName": "buruk\nnama"}, "owner", 422)
	call(mux, "PATCH", "me", obj{"displayName": strings.Repeat("a", 33)}, "owner", 422)
	if got := call(mux, "GET", "me", nil, "owner", 200); got["displayName"] != "Bang Fiqul" {
		t.Fatal("nama berubah oleh permintaan gagal", got)
	}
	settings := call(mux, "GET", "settings", nil, "owner", 200)
	prefs := settings["preferences"].(obj)
	if prefs["zone"] != "Asia/Jakarta" || prefs["unit"] != "Celsius" || prefs["clock"] != "24 jam" || prefs["serverName"] != "Home Labs" || len(prefs["alerts"].(obj)) != 5 || prefs["alerts"].(obj)["backup"] != false {
		t.Fatal("preferensi rusak tidak dinormalkan", prefs)
	}
	settings = call(mux, "PATCH", "settings", obj{"unit": "Fahrenheit"}, "owner", 200)
	if settings["preferences"].(obj)["unit"] != "Fahrenheit" {
		t.Fatal("patch sebagian gagal", settings)
	}
	call(mux, "PATCH", "settings", obj{"zone": "Mars/Olympus"}, "owner", 422)
	t.Setenv("HL_RELEASE_URL", "")
	if atomicWrite(state+"/release.json", obj{"version": 68}) != nil {
		t.Fatal("manifest")
	}
	checked := call(mux, "POST", "updates/check", nil, "owner", 200)
	if checked["latest"] != float64(68) {
		t.Fatal("cek update", checked)
	}
	raw := httptest.NewRequest("GET", "/_core/security/sessions", nil)
	raw.AddCookie(&http.Cookie{Name: "hl_session", Value: "owner"})
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, raw)
	var rows []obj
	if json.Unmarshal(recorder.Body.Bytes(), &rows) != nil || len(rows) != 2 {
		t.Fatal("daftar sesi", recorder.Body.String())
	}
	other := ""
	for _, row := range rows {
		if row["current"] != true {
			other = row["id"].(string)
		}
	}
	call(mux, "DELETE", "security/sessions/"+other, nil, "owner", 200)
	call(mux, "DELETE", "security/sessions/"+other, nil, "owner", 404)
	mux, _ = serve()
	if got := call(mux, "GET", "me", nil, "owner", 200); got["displayName"] != "Bang Fiqul" {
		t.Fatal("nama tidak terbaca ulang", got)
	}
	settings = call(mux, "GET", "settings", nil, "owner", 200)
	if settings["preferences"].(obj)["unit"] != "Fahrenheit" || settings["preferences"].(obj)["zone"] != "Asia/Jakarta" {
		t.Fatal("pengaturan tidak terbaca ulang", settings)
	}
	updates := call(mux, "GET", "updates", nil, "owner", 200)
	if updates["latest"] != float64(68) {
		t.Fatal("hasil update tidak terbaca ulang", updates)
	}
}
