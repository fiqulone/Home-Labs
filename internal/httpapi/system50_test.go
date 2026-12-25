package httpapi

import (
	"crypto/rand"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGuest50(t *testing.T) {
	line, _ := os.ReadFile("/proc/cmdline")
	host, _ := os.Hostname()
	if os.Getenv("HL_GUEST50") != "1" || !strings.Contains(string(line), " hlvm50 ") || host != "hl-isolated50" {
		t.Skip()
	}
	state := t.TempDir()
	if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil {
		t.Fatal("state")
	}
	a, e := load(state)
	if e != nil || a.create("operator", rand.Text()) != 303 {
		t.Fatal("setup")
	}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", t.TempDir())
	a.sessions["vm"] = time.Now().Add(3 * time.Minute)
	if os.Getuid() != 0 {
		t.Setenv("HL_TERMINAL_USER", "console")
		server := httptest.NewServer(mux)
		defer server.Close()
		ws, _, e := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/_core/terminal/ws", http.Header{"Origin": {server.URL}, "Cookie": {"hl_session=vm"}})
		if e != nil {
			t.Fatal(e)
		}
		defer ws.Close()
		ws.SetReadDeadline(time.Now().Add(25 * time.Second))
		if ws.WriteJSON(obj{"cols": 103, "rows": 33, "data": "id -u; stty size\r"}) != nil {
			t.Fatal("write")
		}
		out := ""
		for !strings.Contains(out, "1002") || !strings.Contains(out, "33 103") {
			_, b, err := ws.ReadMessage()
			if err != nil {
				t.Fatal(err, out)
			}
			out += string(b)
		}
		a.mu.Lock()
		delete(a.sessions, "vm")
		a.mu.Unlock()
		ws.SetReadDeadline(time.Now().Add(6 * time.Second))
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				if !websocket.IsCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
					t.Fatal(err)
				}
				break
			}
		}
		t.Log("PTY50 UID 1002, resize, revoke")
		return
	}
	action := os.Getenv("HL_GUEST_ACTION")
	if action != "restart" && action != "shutdown" || !strings.Contains(string(line), "cut="+action) {
		t.Fatal("mode")
	}
	t.Setenv("HL_POWER", "1")
	call := func(name string, want int) {
		req := httptest.NewRequest("POST", "/_core/system/"+action, strings.NewReader(fmt.Sprintf(`{"hostname":%q}`, name)))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "vm"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	call(host, 403)
	m.proof["vm"] = time.Now().Add(time.Minute)
	call("salah", 403)
	call(host, 202)
	t.Log("ACCEPT50", action, 202)
}
