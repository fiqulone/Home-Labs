package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"github.com/gorilla/websocket"
	"homelabs/internal/monitor"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func bridge57(t *testing.T) (*auth, *httptest.Server, chan bool, func() (*websocket.Conn, error)) {
	return bridge57uid(t, -1)
}

func bridge57uid(t *testing.T, uid int) (*auth, *httptest.Server, chan bool, func() (*websocket.Conn, error)) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	a.sessions["demo"] = time.Now().Add(5 * time.Minute)
	m := a.modules(http.NewServeMux(), "localhost", dir)
	finished := make(chan bool, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cmd := exec.Command("/bin/bash", "--norc", "--noprofile", "-i")
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "HISTFILE=/dev/null", "TERM=xterm"}
		m.bridgeAs(w, r, cmd, uid)
		finished <- cmd.ProcessState != nil
	}))
	t.Cleanup(server.Close)
	dial := func() (*websocket.Conn, error) {
		ws, _, e := websocket.DefaultDialer.Dial("ws"+server.URL[4:], http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=demo"}})
		return ws, e
	}
	return a, server, finished, dial
}

func collect57(ws *websocket.Conn) func() string {
	var mu sync.Mutex
	out := ""
	go func() {
		for {
			_, b, e := ws.ReadMessage()
			if e != nil {
				return
			}
			mu.Lock()
			out += string(b)
			mu.Unlock()
		}
	}()
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return out
	}
}

func wait57(t *testing.T, limit time.Duration, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal(what)
}

func shrink57(t *testing.T, ping, pongWait, grace time.Duration) {
	t.Helper()
	oldPing, oldPong, oldGrace := terminalPing, terminalPongWait, terminalGrace
	terminalPing, terminalPongWait, terminalGrace = ping, pongWait, grace
	t.Cleanup(func() { terminalPing, terminalPongWait, terminalGrace = oldPing, oldPong, oldGrace })
}

func TestTerminalHeartbeat57(t *testing.T) {
	shrink57(t, 100*time.Millisecond, 450*time.Millisecond, 300*time.Millisecond)
	_, _, finished, dial := bridge57(t)
	ws, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	out := collect57(ws)
	time.Sleep(1300 * time.Millisecond)
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker57\r"}); e != nil {
		t.Fatal("sesi idle mati", e)
	}
	wait57(t, 3*time.Second, "marker57 tidak keluar: "+out(), func() bool { return strings.Contains(out(), "marker57") })
	ws.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("bridge tidak selesai sesudah tutup")
	}
	dead, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	defer dead.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("peer mati tidak terdeteksi")
	}
	again, e := dial()
	if e != nil {
		t.Fatal("slot terminal tidak bebas", e)
	}
	again.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("bridge sesi baru tidak selesai")
	}
}

func TestTerminalDescendants57(t *testing.T) {
	shrink57(t, time.Second, 5*time.Second, 400*time.Millisecond)
	a, _, finished, dial := bridge57(t)
	ws, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	defer ws.Close()
	out := collect57(ws)
	command := "setsid bash -c 'echo A$$; exec sleep 60' & nohup sleep 60 >/dev/null 2>&1 & echo B$!; setsid bash -c 'echo C$$; trap \"\" TERM HUP; while :; do sleep 1; done' &\r"
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": command}); e != nil {
		t.Fatal(e)
	}
	pids := map[string]int{}
	wait57(t, 5*time.Second, "pid turunan tidak keluar: "+out(), func() bool {
		for _, key := range []string{"A", "B", "C"} {
			if hit := regexp.MustCompile(key + `(\d+)`).FindStringSubmatch(out()); hit != nil {
				pids[key], _ = strconv.Atoi(hit[1])
			}
		}
		return len(pids) == 3
	})
	for key, pid := range pids {
		defer syscall.Kill(pid, syscall.SIGKILL)
		if _, _, state, ok := procStat(pid); !ok || state == 'Z' {
			t.Fatal(key, pid, "tidak hidup sebelum pencabutan")
		}
	}
	time.Sleep(1200 * time.Millisecond)
	a.mu.Lock()
	a.endSession("demo")
	a.mu.Unlock()
	select {
	case <-finished:
	case <-time.After(6 * time.Second):
		t.Fatal("bridge tidak selesai sesudah pencabutan")
	}
	for key, pid := range pids {
		wait57(t, 3*time.Second, key+" turunan masih hidup", func() bool {
			_, _, state, ok := procStat(pid)
			return !ok || state == 'Z'
		})
	}
}

func TestEngineMissing57(t *testing.T) {
	t.Setenv("HL_DOCKER_SOCKET", "")
	dir := t.TempDir()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", dir)
	m.engine = func(context.Context, string, string) ([]byte, error) {
		return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
	}
	id := strings.Repeat("a", 64)
	call := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/_core/"+path, nil))
		return w
	}
	for _, path := range []string{"containers", "containers/" + id, "deployments/active", "containers/" + id + "/logs", "containers/" + id + "/stats", "containers/" + id + "/logs/stream", "containers/" + id + "/terminal/ws"} {
		w := call("GET", path)
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || strings.Contains(w.Body.String(), "no such file") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	if w := call("POST", "containers/"+id+"/start"); w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") {
		t.Fatal("start", w.Code, w.Body.String())
	}
	for _, path := range []string{"apps", "deployments/history", "deployments/options", "installations"} {
		if w := call("GET", path); w.Code != 200 || w.Body.Len() == 0 {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	apps := call("GET", "apps").Body.String()
	if !strings.Contains(apps, "qucloud") || !strings.Contains(apps, "networkserver") || strings.Contains(apps, "immich") {
		t.Fatal("katalog native berubah", apps)
	}
}

func TestEventsHeartbeat57(t *testing.T) {
	old := eventsPing
	eventsPing = 150 * time.Millisecond
	t.Cleanup(func() { eventsPing = old })
	dir := t.TempDir() + "/state"
	if e := Init(dir); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cache := monitor.Start(ctx, t.TempDir())
	host := "127.0.0.1:8787"
	h, e := Handler(host, dir, cache, nil)
	if e != nil {
		t.Fatal(e)
	}
	call := func(path string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://"+host+path, strings.NewReader(`{"username":"operator","password":"ExampleTest123"}`))
		r.Header.Set("Origin", "http://"+host)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if call("/_core/setup", nil).Code != 303 {
		t.Fatal("setup")
	}
	h, e = Handler(host, dir, cache, nil)
	if e != nil {
		t.Fatal(e)
	}
	w := call("/_core/login", nil)
	if w.Code != 204 {
		t.Fatal("login", w.Code)
	}
	cookie := w.Result().Cookies()[0]
	server := httptest.NewServer(h)
	defer server.Close()
	req, _ := http.NewRequest("GET", server.URL+"/_core/events", nil)
	req.Host = host
	req.AddCookie(cookie)
	res, e := server.Client().Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	lines := make(chan string, 64)
	go func() {
		defer close(lines)
		reader := bufio.NewReader(res.Body)
		for {
			line, e := reader.ReadString('\n')
			if line != "" {
				lines <- line
			}
			if e != nil {
				return
			}
		}
	}()
	pinged := false
	deadline := time.After(3 * time.Second)
	for !pinged {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("aliran tertutup sebelum ping")
			}
			pinged = strings.HasPrefix(line, ": ping")
		case <-deadline:
			t.Fatal("heartbeat events tidak datang")
		}
	}
	if call("/_core/logout", cookie).Code != 303 {
		t.Fatal("logout")
	}
	deadline = time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-lines:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("aliran tidak tertutup sesudah pencabutan")
		}
	}
}

func TestTerminalQuickExit57(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("perlu root untuk setpriv ke uid terminal")
	}
	if _, e := exec.LookPath("setpriv"); e != nil {
		t.Skip("setpriv tidak ada")
	}
	shrink57(t, time.Second, 5*time.Second, 400*time.Millisecond)
	_, _, finished, dial := bridge57uid(t, 65534)
	ws, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	defer ws.Close()
	out := collect57(ws)
	command := "setsid bash -c 'echo Q$$; exec setpriv --reuid=65534 --regid=65534 --clear-groups sleep 60 </dev/null >/dev/null 2>&1' &\r"
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": command}); e != nil {
		t.Fatal(e)
	}
	pid := 0
	wait57(t, 5*time.Second, "pid turunan cepat tidak keluar: "+out(), func() bool {
		if hit := regexp.MustCompile(`Q(\d+)`).FindStringSubmatch(out()); hit != nil {
			pid, _ = strconv.Atoi(hit[1])
		}
		return pid > 0
	})
	child, ok := readProc(pid)
	if !ok || child.state == 'Z' || child.session != pid {
		t.Fatal("turunan belum aktif di sesi terpisah")
	}
	defer signalProcess(pid, child.start, syscall.SIGKILL)
	wait57(t, 3*time.Second, "turunan belum berjalan sebagai akun terminal", func() bool {
		info, ok := readProc(pid)
		return ok && info.start == child.start && info.state != 'Z' && info.uid == 65534
	})
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": "exit\r"}); e != nil {
		t.Fatal(e)
	}
	select {
	case <-finished:
	case <-time.After(6 * time.Second):
		t.Fatal("bridge tidak selesai sesudah exit cepat")
	}
	wait57(t, 3*time.Second, "turunan cepat masih hidup", func() bool {
		_, _, state, ok := procStat(pid)
		return !ok || state == 'Z'
	})
}

func TestEngineMidway57(t *testing.T) {
	state, home := t.TempDir(), t.TempDir()
	os.WriteFile(state+"/account", []byte("pending"), 0600)
	if e := Register(state, home); e != nil {
		t.Fatal(e)
	}
	dir := home + "/demo"
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(dir+"/compose.yaml", []byte("services: {}\n"), 0600); e != nil {
		t.Fatal(e)
	}
	id := strings.Repeat("b", 64)
	if e := atomicWrite(state+"/installed-demo", obj{"id": "demo", "manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino}); e != nil {
		t.Fatal(e)
	}
	if e := atomicWrite(state+"/resume-demo", resumePlan{Services: map[string]resumeService{"app": {ID: id}}}); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	a, e := load(state)
	if e != nil {
		t.Fatal(e)
	}
	a.sessions["demo"] = time.Now().Add(5 * time.Minute)
	m := a.modules(mux, "localhost", home)
	m.engine = func(_ context.Context, _ string, path string) ([]byte, error) {
		if path == "/containers/json?all=true" {
			return json.Marshal([]container{{ID: id, Names: []string{"/demo-app"}, State: "running", Labels: map[string]string{"com.docker.compose.project": "homelabs-demo", "com.docker.compose.service": "app"}}})
		}
		return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
	}
	for _, path := range []string{"containers/" + id + "/stats", "containers/" + id + "/logs"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/_core/"+path, nil))
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || strings.Contains(w.Body.String(), "no such file") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/_core/containers/"+id+"/logs/stream", nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "demo"})
	mux.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || strings.Contains(w.Body.String(), "no such file") {
		t.Fatal("logs/stream", w.Code, w.Body.String())
	}
}
