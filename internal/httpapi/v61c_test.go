package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func statLine61c(pid int, comm, state, start string) string {
	return fmt.Sprintf("%d (%s) %s %s%s", pid, comm, state, strings.Repeat("0 ", 18), start)
}
func TestEpochPeer61c(t *testing.T) {
	dir := t.TempDir()
	pidFile := dir + "/docker.pid"
	if os.WriteFile(pidFile, []byte("222\n"), 0600) != nil {
		t.Fatal("pidfile")
	}
	stats := map[int]string{111: statLine61c(111, "dockerd", "S", "100"), 222: statLine61c(222, "dockerd", "S", "200"), 333: statLine61c(333, "docker-proxy", "S", "300")}
	stat := func(pid int) (string, error) {
		line, ok := stats[pid]
		if !ok {
			return "", os.ErrNotExist
		}
		return line, nil
	}
	peer := func(pid int) func(string) int { return func(string) int { return pid } }
	rootless := filepath.Join(dir, "run", "user", "1000", "docker.sock")
	if os.MkdirAll(filepath.Dir(rootless), 0700) != nil || os.WriteFile(rootless, nil, 0600) != nil {
		t.Fatal("rootless")
	}
	link := dir + "/docker.sock"
	if os.Symlink(rootless, link) != nil {
		t.Fatal("symlink")
	}
	for _, path := range []string{rootless, link, "/run/docker.sock", "/var/run/docker.sock"} {
		if got := engineEpochFrom("boot", path, pidFile, peer(111), stat); got != "boot/111/100" {
			t.Fatal(path, got)
		}
	}
	for _, path := range []string{rootless, link} {
		if got := engineEpochFrom("boot", path, pidFile, peer(0), stat); got != "boot" {
			t.Fatal("pidfile rootless", path, got)
		}
		if got := engineEpochFrom("boot", path, pidFile, peer(333), stat); got != "boot" {
			t.Fatal("peer bukan dockerd", path, got)
		}
	}
	if standardSocket("/run/docker.sock") {
		if got := engineEpochFrom("boot", "/run/docker.sock", pidFile, peer(0), stat); got != "boot/222/200" {
			t.Fatal("fallback pidfile", got)
		}
		if got := engineEpochFrom("boot", "/run/docker.sock", pidFile, peer(333), stat); got != "boot/222/200" {
			t.Fatal("fallback peer proxy", got)
		}
	}
	for _, line := range []string{statLine61c(112, "dockerd", "S", "100"), statLine61c(111, "dockerd) palsu", "S", "100"), statLine61c(111, "dockerd", "Z", "100"), statLine61c(111, "dockerd", "X", "100"), statLine61c(111, "dockerd", "S", "0"), "111 (dockerd) S 0 0"} {
		if daemonEpoch("boot", 111, line) != "boot" {
			t.Fatal("stat tidak aman", line)
		}
	}
	target := dir + "/engine.sock"
	listener, e := net.Listen("unix", target)
	if e != nil {
		t.Skip(e)
	}
	defer listener.Close()
	realLink := dir + "/real.sock"
	if os.Symlink(target, realLink) != nil || socketPeer(realLink) != os.Getpid() {
		t.Fatal("peer symlink nyata")
	}
}
func TestEngineError61c(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/docker.sock"
	listener, e := net.Listen("unix", path)
	if e != nil {
		t.Skip(e)
	}
	defer listener.Close()
	go http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/hilang/"):
			w.WriteHeader(404)
			w.Write([]byte(`{"message":"No such container: hilang"}`))
		case strings.Contains(r.URL.Path, "/konflik/"):
			w.WriteHeader(409)
			w.Write([]byte(`{"message":"container is not running"}`))
		case strings.Contains(r.URL.Path, "/mati/"):
			w.WriteHeader(503)
			w.Write([]byte(`{"message":"engine unavailable"}`))
		default:
			w.WriteHeader(500)
			w.Write([]byte("bukan json"))
		}
	}))
	t.Setenv("HL_DOCKER_SOCKET", path)
	for path, want := range map[string]int{"/containers/hilang/json": 404, "/containers/konflik/stats": 409, "/containers/mati/json": 503, "/containers/rusak/json": 500} {
		_, e := engine(context.Background(), "GET", path)
		var target *engineError
		if !errors.As(e, &target) || target.Status != want || engineStatus(e) != want {
			t.Fatal(path, e)
		}
		if want == 404 && target.Message != "No such container: hilang" {
			t.Fatal(target)
		}
	}
	t.Setenv("HL_DOCKER_SOCKET", "")
	if socket() == "" {
		if _, e := engine(context.Background(), "GET", "/_ping"); engineStatus(e) != 503 {
			t.Fatal(e)
		}
	} else if _, e := engine(context.Background(), "GET", "/_ping"); e != nil {
		t.Fatal(e)
	}
}

type fixture61c struct {
	m      *module
	mux    *http.ServeMux
	state  string
	home   string
	appDir string
	id     string
	labels map[string]string
}

func setup61c(t *testing.T, enabled bool) fixture61c {
	t.Helper()
	state, home := t.TempDir(), t.TempDir()
	if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	appDir := home + "/demo"
	if os.MkdirAll(appDir+"/data", 0700) != nil || os.WriteFile(appDir+"/data/db", []byte("x"), 0600) != nil {
		t.Fatal("data")
	}
	spec := obj{"services": obj{"app": obj{"image": "demo@sha256:" + strings.Repeat("a", 64), "restart": "no", "volumes": bindData("./data", "/data")}}}
	if atomicWrite(appDir+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	hash := digest(appDir + "/compose.yaml")
	if atomicWrite(state+"/installed-demo", obj{"id": "demo", "manifest": hash, "inode": identity(appDir).Ino}) != nil {
		t.Fatal("installed")
	}
	id := strings.Repeat("a", 64)
	plan := resumePlan{Manifest: hash, Boot: "old", Services: map[string]resumeService{"app": {ID: id, Source: appDir + "/data", Target: "/data", Inode: identity(appDir + "/data").Ino, Enabled: enabled}}, Order: []string{"app"}}
	if atomicWrite(state+"/resume-demo", plan) != nil {
		t.Fatal("resume")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	return fixture61c{m, mux, state, home, appDir, id, map[string]string{"com.docker.compose.project": "homelabs-demo", "com.docker.compose.service": "app"}}
}
func (f fixture61c) plan(t *testing.T) resumePlan {
	t.Helper()
	var plan resumePlan
	if !readJSON(f.state+"/resume-demo", &plan) {
		t.Fatal("plan")
	}
	return plan
}
func (f fixture61c) records(action string) int {
	var rows []obj
	readJSON(f.state+"/activities", &rows)
	count := 0
	for _, row := range rows {
		if row["action"] == action {
			count++
		}
	}
	return count
}
func TestStats61c(t *testing.T) {
	f := setup61c(t, true)
	valid := `{"cpu_stats":{"cpu_usage":{"total_usage":123,"percpu_usage":[1,2]},"system_cpu_usage":456,"online_cpus":2},"memory_stats":{"usage":789,"limit":1024,"stats":{"anon":10}},"networks":{"eth0":{"rx_bytes":11,"tx_bytes":22}},"blkio_stats":{"io_service_bytes_recursive":[{"major":8,"minor":0,"op":"Read","value":33}]}}`
	var reply []byte
	var replyErr error
	f.m.engine = func(_ context.Context, _ string, path string) ([]byte, error) {
		if path == "/containers/json?all=true" {
			return json.Marshal([]container{{ID: f.id, Names: []string{"/demo-app"}, State: "running", Labels: f.labels}})
		}
		return reply, replyErr
	}
	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		f.mux.ServeHTTP(w, httptest.NewRequest("GET", "/_core/containers/"+f.id+"/stats", nil))
		return w
	}
	reply = []byte(valid)
	w := call()
	var got obj
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || len(got) != 7 {
		t.Fatal(w.Code, w.Body.String())
	}
	cpu := got["cpu"].(map[string]any)["cpu_usage"].(map[string]any)
	networks := got["networks"].(map[string]any)["eth0"].(map[string]any)
	blockIO := got["blockIO"].(map[string]any)["io_service_bytes_recursive"].([]any)[0].(map[string]any)
	if cpu["total_usage"] != float64(123) || got["memory"].(map[string]any)["usage"] != float64(789) || networks["rx_bytes"] != float64(11) || blockIO["value"] != float64(33) {
		t.Fatal(got)
	}
	reply = []byte(`{"cpu_stats":{"cpu_usage":{"total_usage":1}},"memory_stats":{"usage":2},"networks":null}`)
	if w := call(); w.Code != 200 || !strings.Contains(w.Body.String(), `"networks":null`) || !strings.Contains(w.Body.String(), `"blockIO":null`) {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, bad := range []string{`null`, `[]`, `{}`, `{"cpu_stats":null,"memory_stats":{"usage":1}}`, `{"cpu_stats":{"cpu_usage":{"total_usage":"123"},"system_cpu_usage":1},"memory_stats":{"usage":1}}`, `{"cpu_stats":{"cpu_usage":{"total_usage":-1},"system_cpu_usage":1},"memory_stats":{"usage":1}}`, `{"cpu_stats":{"cpu_usage":{"total_usage":1},"system_cpu_usage":1},"memory_stats":{"usage":1},"networks":[]}`, `{"cpu_stats":{"cpu_usage":{"total_usage":1},"system_cpu_usage":1},"memory_stats":{"usage":1},"networks":{"eth0":{"tx_bytes":1}}}`, `{"cpu_stats":{"cpu_usage":{"total_usage":1},"system_cpu_usage":1},"memory_stats":{"usage":1},"blkio_stats":{"io_service_bytes_recursive":[{"op":"Read","value":"33"}]}}`, `{"cpu_stats":{"cpu_usage":{"total_usage":1},"system_cpu_usage":1},"memory_stats":{"usage":1},"blkio_stats":{"io_service_bytes_recursive":[{"op":"","value":33}]}}`} {
		reply, replyErr = []byte(bad), nil
		if w := call(); w.Code != 502 {
			t.Fatal(bad, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct {
		err  error
		code int
		text string
	}{{&engineError{Status: 404}, 404, "tidak ditemukan"}, {&engineError{Status: 409}, 409, "tidak berjalan"}, {&engineError{Status: 503}, 503, "tidak tersedia"}, {errors.New("dial unix /hilang.sock: connect: no such file"), 503, "tidak tersedia"}, {&engineError{Status: 500}, 502, "Statistik tidak tersedia"}} {
		reply, replyErr = nil, tc.err
		w := call()
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.text) || strings.Contains(w.Body.String(), "hilang.sock") {
			t.Fatal(tc.err, w.Code, w.Body.String())
		}
	}
}

type fake61c struct {
	fixture   fixture61c
	status    string
	actions   []string
	inspect   error
	actionErr map[string]error
}

func (fake *fake61c) engine(_ context.Context, verb, path string) ([]byte, error) {
	if verb == "GET" {
		if fake.inspect != nil {
			return nil, fake.inspect
		}
		return json.Marshal(obj{"Id": fake.fixture.id, "Config": obj{"Labels": fake.fixture.labels}, "HostConfig": obj{"RestartPolicy": obj{"Name": "no"}}, "State": obj{"Status": fake.status}, "Mounts": []obj{{"Source": fake.fixture.appDir + "/data", "Destination": "/data", "Type": "bind"}}})
	}
	action := path[strings.LastIndex(path, "/"):]
	fake.actions = append(fake.actions, action)
	if e := fake.actionErr[action]; e != nil {
		if engineStatus(e) == 404 {
			fake.inspect = e
		}
		return nil, e
	}
	if action == "/stop" {
		fake.status = "exited"
	} else {
		fake.status = "running"
	}
	return nil, nil
}
func TestResume61c(t *testing.T) {
	const epoch = "boot61c/111/100"
	ctx := context.Background()
	for _, tc := range []struct{ status, action, label string }{{"created", "/start", "Mulai setelah boot"}, {"paused", "/unpause", "Lanjutkan setelah boot"}, {"exited", "/start", "Mulai setelah boot"}} {
		t.Run("enabled-"+tc.status, func(t *testing.T) {
			f := setup61c(t, true)
			fake := &fake61c{fixture: f, status: tc.status}
			f.m.engine = fake.engine
			if f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 1 || fake.actions[0] != tc.action || f.records(tc.label) != 1 {
				t.Fatal(fake.actions, f.plan(t))
			}
			if !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 1 || f.plan(t).Boot != epoch {
				t.Fatal(fake.actions, f.plan(t))
			}
		})
	}
	t.Run("enabled-hilang", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake61c{fixture: f, inspect: &engineError{Status: 404, Message: "No such container"}}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || f.m.resume(ctx, "demo", epoch) {
			t.Fatal("hilang dianggap sukses")
		}
		plan := f.plan(t)
		if len(fake.actions) != 0 || plan.Boot != "old" || plan.Services["app"].Missing != epoch || f.records("Container tidak ditemukan setelah boot") != 1 || f.records("Pemeriksaan boot selesai") != 0 || f.records("Mulai setelah boot") != 0 {
			t.Fatal(fake.actions, plan)
		}
	})
	t.Run("enabled-engine-mati", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake61c{fixture: f, inspect: &engineError{Status: 503}}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || f.plan(t).Services["app"].Missing != "" || f.records("Container tidak ditemukan setelah boot") != 0 {
			t.Fatal(f.plan(t))
		}
	})
	t.Run("enabled-start-hilang", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake61c{fixture: f, status: "created", actionErr: map[string]error{"/start": &engineError{Status: 404}}}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 1 || f.records("Container tidak ditemukan setelah boot") != 1 || f.records("Mulai setelah boot") != 0 || f.plan(t).Boot != "old" {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("enabled-unpause-gagal-lalu-berhasil", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake61c{fixture: f, status: "paused", actionErr: map[string]error{"/unpause": &engineError{Status: 500}}}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || f.plan(t).Services["app"].Attempt != "" {
			t.Fatal(f.plan(t))
		}
		delete(fake.actionErr, "/unpause")
		if f.m.resume(ctx, "demo", epoch) || !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 2 {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("disabled-hilang", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake61c{fixture: f, inspect: &engineError{Status: 404}}
		f.m.engine = fake.engine
		if !f.m.resume(ctx, "demo", epoch) || !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 0 || f.plan(t).Boot != epoch || f.records("Container layanan nonaktif tidak ditemukan") != 1 {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("disabled-paused", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake61c{fixture: f, status: "paused"}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || strings.Join(fake.actions, ",") != "/unpause,/stop" {
			t.Fatal(fake.actions)
		}
		if !f.m.resume(ctx, "demo", epoch) || f.plan(t).Boot != epoch || len(fake.actions) != 2 {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("disabled-running", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake61c{fixture: f, status: "running"}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || !f.m.resume(ctx, "demo", epoch) || strings.Join(fake.actions, ",") != "/stop" {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("disabled-engine-mati", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake61c{fixture: f, inspect: errors.New("dial unix /hilang.sock: connect: no such file")}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", epoch) || f.plan(t).Boot != "old" || f.plan(t).Services["app"].Missing != "" || f.records("Container layanan nonaktif tidak ditemukan") != 0 {
			t.Fatal(f.plan(t))
		}
	})
}
