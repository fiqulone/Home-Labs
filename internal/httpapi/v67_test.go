package httpapi

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dial67(t *testing.T, server *httptest.Server, cookie string) (*websocket.Conn, error) {
	t.Helper()
	ws, res, e := websocket.DefaultDialer.Dial("ws"+server.URL[4:], http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=" + cookie}})
	if e != nil && res != nil {
		return nil, fmt.Errorf("status %d: %w", res.StatusCode, e)
	}
	return ws, e
}

func TestTerminalReconnectSameSession67(t *testing.T) {
	shrink57(t, time.Minute, 2*time.Minute, 300*time.Millisecond)
	oldProbe := terminalProbeWait
	terminalProbeWait = 600 * time.Millisecond
	t.Cleanup(func() { terminalProbeWait = oldProbe })
	a, server, finished, dial := bridge57(t)
	a.sessions["other"] = time.Now().Add(5 * time.Minute)
	first, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	var swallowPing atomic.Bool
	first.SetPingHandler(func(data string) error {
		if swallowPing.Load() {
			return nil
		}
		return first.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(time.Second))
	})
	outFirst := collect57(first)
	if e = first.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker67first\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "marker pertama tidak keluar: "+outFirst(), func() bool { return strings.Contains(outFirst(), "marker67first") })
	if _, e = dial67(t, server, "other"); e == nil || !strings.Contains(e.Error(), "409") {
		t.Fatal("sesi lain harus ditolak 409 saat terminal aktif", e)
	}
	if _, e = dial67(t, server, "demo"); e == nil || !strings.Contains(e.Error(), "409") {
		t.Fatal("sesi sama yang masih menjawab harus ditolak 409", e)
	}
	for range 2 {
		select {
		case <-finished:
		case <-time.After(3 * time.Second):
			t.Fatal("handler penolakan tidak selesai")
		}
	}
	swallowPing.Store(true)
	second, e := dial()
	if e != nil {
		t.Fatal("reconnect sesi sama ditolak", e)
	}
	defer second.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("sesi lama tidak ditutup oleh reconnect")
	}
	first.Close()
	outSecond := collect57(second)
	if e = second.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker67second\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "marker reconnect tidak keluar: "+outSecond(), func() bool { return strings.Contains(outSecond(), "marker67second") })
	second.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("bridge reconnect tidak selesai")
	}
}

func TestTerminalReconnectAfterRevoke67(t *testing.T) {
	shrink57(t, time.Minute, 2*time.Minute, 300*time.Millisecond)
	a, server, finished, dial := bridge57(t)
	a.sessions["baru"] = time.Now().Add(5 * time.Minute)
	first, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	defer first.Close()
	outFirst := collect57(first)
	if e = first.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker67revoke\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "marker tidak keluar: "+outFirst(), func() bool { return strings.Contains(outFirst(), "marker67revoke") })
	a.mu.Lock()
	a.endSession("demo")
	a.mu.Unlock()
	second, e := dial67(t, server, "baru")
	if e != nil {
		t.Fatal("reconnect sesudah pencabutan ditolak", e)
	}
	defer second.Close()
	outSecond := collect57(second)
	if e = second.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker67baru\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "marker sesi baru tidak keluar: "+outSecond(), func() bool { return strings.Contains(outSecond(), "marker67baru") })
	second.Close()
	for range 2 {
		select {
		case <-finished:
		case <-time.After(3 * time.Second):
			t.Fatal("bridge tidak selesai")
		}
	}
}

func TestTerminalInputFlood67(t *testing.T) {
	shrink57(t, time.Minute, 2*time.Minute, 300*time.Millisecond)
	oldInput, oldWrite := terminalInputWait, terminalWriteWait
	terminalInputWait, terminalWriteWait = 800*time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { terminalInputWait, terminalWriteWait = oldInput, oldWrite })
	_, _, finished, dial := bridge57(t)
	ws, e := dial()
	if e != nil {
		t.Fatal(e)
	}
	collect57(ws)
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": "stty raw -echo; exec sleep 60\r"}); e != nil {
		t.Fatal(e)
	}
	time.Sleep(600 * time.Millisecond)
	flood := strings.Repeat("x", 4000)
	go func() {
		for range 64 {
			if ws.WriteJSON(obj{"data": flood}) != nil {
				return
			}
		}
	}()
	select {
	case <-finished:
	case <-time.After(8 * time.Second):
		t.Fatal("banjir input mengunci bridge terminal")
	}
	ws.Close()
	again, e := dial()
	if e != nil {
		t.Fatal("slot terminal tidak bebas sesudah banjir input", e)
	}
	defer again.Close()
	out := collect57(again)
	if e = again.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo marker67flood\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "terminal sesudah banjir tidak jalan: "+out(), func() bool { return strings.Contains(out(), "marker67flood") })
	again.Close()
	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("bridge sesudah banjir tidak selesai")
	}
}

func TestStreamTimeoutTogether67(t *testing.T) {
	shrink57(t, time.Minute, 2*time.Minute, 300*time.Millisecond)
	oldPrivate := privateWriteTimeout
	privateWriteTimeout = 30 * time.Second
	t.Cleanup(func() { privateWriteTimeout = oldPrivate })
	var logBuf bytes.Buffer
	var logMu sync.Mutex
	log.SetOutput(&lockedWriter{&logBuf, &logMu})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	dir := t.TempDir()
	if e := os.WriteFile(dir+"/account", []byte("pending"), 0600); e != nil {
		t.Fatal(e)
	}
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	const canaryToken = "canary67-token-rahasia"
	const canaryInput = "canary67-input-rahasia"
	expiry := time.Now().Add(1800 * time.Millisecond)
	a.sessions[canaryToken] = expiry
	m := a.modules(http.NewServeMux(), "localhost", dir)
	done := make(chan string, 4)
	started := make(chan string, 4)
	mux := http.NewServeMux()
	wrap := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ctx, stop := a.streamContext(r)
			defer stop()
			r = r.WithContext(ctx)
			if !strings.HasSuffix(r.URL.Path, "/ws") {
				defer watchStreamCancel(ctx, w)()
			}
			next(w, r)
		}
	}
	mux.HandleFunc("GET /_core/events", wrap(func(w http.ResponseWriter, r *http.Request) {
		started <- "sse"
		big := strings.Repeat("y", 2<<20)
		m.stream(w, r, "logs", func() (any, bool) { return obj{"text": big}, false })
		done <- "sse"
	}))
	mux.HandleFunc("GET /_core/files/download", wrap(func(w http.ResponseWriter, r *http.Request) {
		started <- "download"
		pw := privateWriter{w, a, r}
		chunk := make([]byte, 1<<20)
		var err error
		for range 64 {
			if _, err = pw.Write(chunk); err != nil {
				break
			}
		}
		if err == nil {
			done <- "download-complete"
			return
		}
		done <- "download"
	}))
	mux.HandleFunc("GET /_core/terminal/ws", wrap(func(w http.ResponseWriter, r *http.Request) {
		started <- "terminal"
		cmd := exec.Command("/bin/bash", "--norc", "--noprofile", "-i")
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "HISTFILE=/dev/null", "TERM=xterm"}
		m.bridgeAs(w, r, cmd, -1)
		done <- "terminal"
	}))
	server := httptest.NewServer(mux)
	defer server.Close()
	cookie := &http.Cookie{Name: "hl_session", Value: canaryToken}
	get := func(path string) *http.Response {
		req, _ := http.NewRequest("GET", server.URL+path, nil)
		req.AddCookie(cookie)
		res, e := server.Client().Do(req)
		if e != nil {
			t.Fatal(path, e)
		}
		return res
	}
	sse := get("/_core/events")
	defer sse.Body.Close()
	if _, e = io.ReadFull(sse.Body, make([]byte, 1)); e != nil {
		t.Fatal("sse awal", e)
	}
	download := get("/_core/files/download")
	defer download.Body.Close()
	if _, e = io.ReadFull(download.Body, make([]byte, 1)); e != nil {
		t.Fatal("unduhan awal", e)
	}
	ws, _, e := websocket.DefaultDialer.Dial("ws"+server.URL[4:]+"/_core/terminal/ws", http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=" + canaryToken}})
	if e != nil {
		t.Fatal(e)
	}
	defer ws.Close()
	out := collect57(ws)
	if e = ws.WriteJSON(obj{"cols": 80, "rows": 24, "data": "echo " + canaryInput + "\r"}); e != nil {
		t.Fatal(e)
	}
	wait57(t, 3*time.Second, "terminal tidak jalan: "+out(), func() bool { return strings.Contains(out(), canaryInput) })
	for range 3 {
		select {
		case <-started:
		default:
			t.Fatal("aliran belum mulai semua")
		}
	}
	ended := map[string]time.Duration{}
	deadline := time.After(time.Until(expiry) + 4*time.Second)
	for len(ended) < 3 {
		select {
		case name := <-done:
			ended[name] = time.Since(expiry)
		case <-deadline:
			t.Fatalf("aliran tidak berhenti serentak sesudah timeout sesi: %v", ended)
		}
	}
	for _, name := range []string{"sse", "download", "terminal"} {
		delay, ok := ended[name]
		if !ok {
			t.Fatalf("aliran %s tidak berhenti: %v", name, ended)
		}
		if delay > 2500*time.Millisecond {
			t.Fatalf("aliran %s berhenti %v sesudah timeout sesi", name, delay)
		}
	}
	activities, _ := os.ReadFile(dir + "/activities")
	logMu.Lock()
	logged := logBuf.String()
	logMu.Unlock()
	for _, canary := range []string{canaryToken, canaryInput} {
		if bytes.Contains(activities, []byte(canary)) {
			t.Fatal("rahasia masuk jurnal aktivitas")
		}
		if strings.Contains(logged, canary) {
			t.Fatal("rahasia masuk log server")
		}
	}
	if !bytes.Contains(activities, []byte("Terminal dibuka")) {
		t.Fatal("jurnal aktivitas terminal hilang", string(activities))
	}
}

type lockedWriter struct {
	buf *bytes.Buffer
	mu  *sync.Mutex
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}
