package httpapi

import (
	"context"
	"encoding/json"
	"homelabs/internal/monitor"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSocketPeer50(t *testing.T) {
	path := t.TempDir() + "/engine.sock"
	t.Setenv("HL_DOCKER_SOCKET", path)
	if socketPeer(path) != 0 {
		t.Fatal("missing")
	}
	l, e := net.Listen("unix", path)
	if e != nil {
		t.Skip(e)
	}
	defer l.Close()
	if socketPeer(path) != os.Getpid() || engineEpoch("boot") != "boot" {
		t.Fatal("peer")
	}
}
func TestDrives50(t *testing.T) {
	if os.Getenv("HL_TEST_ENGINE50") != "1" {
		t.Skip()
	}
	mux := http.NewServeMux()
	m := (&auth{dir: t.TempDir()}).modules(mux, "localhost", t.TempDir())
	m.cache = monitor.Start(t.Context(), m.home+"/absent")
	for i := 0; i < 15; i++ {
		time.Sleep(time.Second)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/_core/storage/drives", nil))
		var rows []obj
		if w.Code == 200 && json.Unmarshal(w.Body.Bytes(), &rows) == nil {
			for _, d := range rows {
				if d["name"] == "vda" && d["size"] == float64(768<<20) {
					t.Log("vda 768 MiB")
					return
				}
			}
		}
	}
	t.Fatal("drive")
}
func testEvidence50(t *testing.T, a *auth, m *module, mux http.Handler, id, app string) {
	t.Helper()
	a.mu.Lock()
	a.sessions["stream50"] = time.Now().Add(time.Minute)
	a.mu.Unlock()
	for path, match := range map[string]string{"containers": id, "deployments/active": "homelabs-" + app, "containers/" + id + "/logs/stream": "ready35"} {
		ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
		req := httptest.NewRequestWithContext(ctx, "GET", "/_core/"+path, nil)
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "stream50"})
		w := httptest.NewRecorder()
		if strings.HasSuffix(path, "stream") {
			time.AfterFunc(4*time.Second, cancel)
		}
		mux.ServeHTTP(w, req)
		cancel()
		if w.Code != 200 || !strings.Contains(w.Body.String(), match) {
			t.Fatal(path, w.Code)
		}
		if strings.HasSuffix(path, "stream") && !strings.Contains(w.Body.String(), "event: logs") {
			t.Fatal("SSE")
		}
		t.Log(path, "sesuai")
	}
	testContainerPTY42(t, a, m, mux, id)
}
