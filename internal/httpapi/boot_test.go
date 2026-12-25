package httpapi

import (
	"context"
	"encoding/json"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestSessionPTY(t *testing.T) {
	t.Run("WS", func(t *testing.T) { sessionPTY(t, false) })
	t.Run("WSS", func(t *testing.T) { sessionPTY(t, true) })
}
func sessionPTY(t *testing.T, secure bool) {
	dir := t.TempDir()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	a.sessions["demo"] = time.Now().Add(time.Minute)
	m := a.modules(http.NewServeMux(), "localhost", dir)
	finished := make(chan bool, 2)
	serve := httptest.NewServer
	if secure {
		serve = httptest.NewTLSServer
	}
	server := serve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cmd := exec.Command("/bin/bash", "--norc", "--noprofile", "-i")
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "HISTFILE=/dev/null", "TERM=xterm"}
		m.bridge(w, r, cmd)
		finished <- cmd.ProcessState != nil
	}))
	defer server.Close()
	client := *websocket.DefaultDialer
	if secure {
		client.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	}
	dial := func() (*websocket.Conn, *http.Response, error) {
		return client.Dial("ws"+server.URL[4:], http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=demo"}})
	}
	ws, _, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	defer ws.Close()
	out := collect57(ws)
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": "stty size\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 5*time.Second, "PTY pertama belum aktif", func() bool { return strings.Contains(out(), "24 80") })
	second, res, e := dial()
	if second != nil {
		defer second.Close()
	}
	if e == nil || res == nil || res.StatusCode != 409 {
		if res == nil {
			t.Fatal("koneksi kedua tanpa respons", e)
		}
		t.Fatal("status koneksi kedua", res.StatusCode, e)
	}
	res.Body.Close()
	<-finished
	if e = ws.WriteJSON(obj{"cols": 100, "rows": 31, "data": "stty size\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 5*time.Second, "ukuran PTY tidak keluar: "+out(), func() bool { return strings.Contains(out(), "31 100") })
	a.mu.Lock()
	delete(a.sessions, "demo")
	a.mu.Unlock()
	select {
	case ok := <-finished:
		if !ok {
			t.Fatal("process")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("session")
	}
}
func TestLateVolume(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	if Register(dir, home) != nil {
		t.Fatal("register")
	}
	os.Rename(home, home+"-saved")
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	if m.storageState() != "Menunggu penyimpanan" || m.folder("data") != "" {
		t.Fatal("missing")
	}
	os.Mkdir(home, 0700)
	b, _ := os.ReadFile(dir + "/volume")
	os.WriteFile(home+"/.homelabs-volume", b, 0600)
	if m.ready() {
		t.Fatal("wrong")
	}
	os.RemoveAll(home)
	os.Rename(home+"-saved", home)
	if !m.ready() {
		t.Fatal("late")
	}
	path := home + "/demo"
	os.MkdirAll(path+"/data", 0700)
	spec := obj{"services": obj{"app": obj{"image": "demo@sha256:" + strings.Repeat("a", 64), "restart": "no", "volumes": bindData("./data", "/data")}}}
	atomicWrite(path+"/compose.yaml", spec)
	if cli := os.Getenv("HL_TEST_COMPOSE"); cli != "" {
		cmd := exec.Command(cli, "-f", path+"/compose.yaml", "config", "--quiet")
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(e, string(b))
		}
	}
	hash := digest(path + "/compose.yaml")
	atomicWrite(dir+"/installed-demo", obj{"id": "demo", "manifest": hash, "inode": identity(path).Ino})
	id := strings.Repeat("a", 64)
	labels := map[string]string{"com.docker.compose.project": "homelabs-demo", "com.docker.compose.service": "app"}
	status := "exited"
	starts := 0
	m.engine = func(ctx context.Context, verb, url string) ([]byte, error) {
		if verb == "POST" {
			starts++
			status = "running"
			return nil, nil
		}
		if strings.Contains(url, "?") {
			return json.Marshal([]container{{ID: id, Names: []string{"demo"}, State: "running", Labels: labels}})
		}
		return json.Marshal(obj{"Id": id, "Config": obj{"Labels": labels}, "HostConfig": obj{"RestartPolicy": obj{"Name": "no"}}, "State": obj{"Status": status}, "Mounts": []obj{{"Source": path + "/data", "Destination": "/data", "Type": "bind"}}})
	}
	ctx := context.Background()
	if !m.capture(ctx, "demo", hash, spec) || m.resume(ctx, "demo", "next") || starts != 0 {
		t.Fatal("empty")
	}
	os.WriteFile(path+"/data/db", []byte("x"), 0600)
	if m.resume(ctx, "demo", "next") || !m.resume(ctx, "demo", "next") || starts != 1 {
		t.Fatal("start")
	}
	rows, _ := m.containers(ctx)
	if !m.intent(rows[0], "/stop", true) {
		t.Fatal("stop")
	}
	status = "exited"
	if !m.resume(ctx, "demo", "later") || starts != 1 {
		t.Fatal("manual")
	}
	atomicWrite(dir+"/job-demo", obj{"state": "running"})
	m.reconcile()
	var job obj
	if !readJSON(dir+"/job-demo", &job) || job["state"] != "interrupted" {
		t.Fatal(job)
	}
}
func TestCycle(t *testing.T) {
	if _, ok := order(obj{"aa": obj{"depends_on": []string{"bb"}}, "bb": obj{"depends_on": []string{"aa"}}}); ok {
		t.Fatal("cycle")
	}
	names, ok := order(obj{"aa": obj{"depends_on": []string{"bb"}}, "bb": obj{}})
	if !ok || names[0] != "bb" {
		t.Fatal(names)
	}
}
func TestExistingVolume(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	os.WriteFile(dir+"/volume", []byte(strings.Repeat("A", 26)), 0600)
	os.WriteFile(home+"/.homelabs-volume", []byte(strings.Repeat("B", 26)), 0600)
	if BindExisting(dir, home) == nil {
		t.Fatal("mismatch")
	}
	os.WriteFile(home+"/.homelabs-volume", []byte(strings.Repeat("A", 26)), 0600)
	if BindExisting(dir, home) != nil || !Registered(dir, home) || BindExisting(dir, home) == nil {
		t.Fatal("migration")
	}
}

func testContainerPTY42(t *testing.T, a *auth, m *module, mux http.Handler, id string) {
	t.Helper()
	t.Setenv("HL_CONTAINER_SHELL", "1")
	server := httptest.NewServer(mux)
	defer server.Close()
	a.mu.Lock()
	a.sessions["uji42"] = time.Now().Add(3 * time.Minute)
	a.mu.Unlock()
	url := "ws" + server.URL[4:] + "/_core/containers/" + id + "/terminal/ws"
	h := http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=uji42"}}
	_, res, e := websocket.DefaultDialer.Dial(url, h)
	if e == nil || res == nil || res.StatusCode != 403 {
		t.Fatal("Akses tanpa verifikasi")
	}
	res.Body.Close()
	m.guard.Lock()
	m.proof["uji42"] = time.Now().Add(time.Minute)
	m.guard.Unlock()
	ws, _, e := websocket.DefaultDialer.Dial(url, h)
	if e != nil {
		t.Fatal(e)
	}
	defer ws.Close()
	ws.SetReadDeadline(time.Now().Add(35 * time.Second))
	out := ""
	for _, step := range []struct{ cmd, want string }{{"/bin/busybox id -u", "65534"}, {"/bin/busybox stty size", "31 100"}} {
		if e = ws.WriteJSON(obj{"cols": 100, "rows": 31, "data": step.cmd + "\r"}); e != nil {
			t.Fatal(e)
		}
		for !strings.Contains(out, step.want) {
			_, b, err := ws.ReadMessage()
			if err != nil {
				t.Fatal(err, out)
			}
			out += string(b)
		}
	}
	a.mu.Lock()
	delete(a.sessions, "uji42")
	a.mu.Unlock()
	ws.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
				t.Fatal("Sesi tidak ditutup")
			}
			break
		}
	}
	t.Log("PTY container, UID, ukuran dan pencabutan sesi sesuai")
}
