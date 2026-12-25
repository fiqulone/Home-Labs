package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPBKDF2Lock57(t *testing.T) {
	dir := t.TempDir() + "/private"
	if Init(dir) != nil {
		t.Fatal("init")
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password") != 303 {
		t.Fatal("create", e)
	}
	login := func(auth *auth, password string) int {
		r := httptest.NewRequest("POST", "/_core/login", strings.NewReader(`{"username":"admin","password":"`+password+`"}`))
		w := httptest.NewRecorder()
		auth.post(w, r)
		return w.Code
	}
	codes := make(chan int, 12)
	var group sync.WaitGroup
	for i := 0; i < 12; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			codes <- login(a, "wrong-password")
		}()
	}
	group.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[401] != 6 || counts[429] != 6 || len(counts) != 2 {
		t.Fatal("paralel melewati kunci", counts)
	}
	if login(a, "testing-password") != 429 {
		t.Fatal("kata sandi benar diterima saat terkunci")
	}
	restarted, e := load(dir)
	if e != nil || login(restarted, "testing-password") != 429 {
		t.Fatal("restart membuka kunci", e)
	}
	a = restarted
	a.sessions["browser"] = time.Now().Add(time.Hour)
	m := a.modules(http.NewServeMux(), "localhost", t.TempDir())
	r := httptest.NewRequest("PATCH", "/_core/security/password", strings.NewReader(`{"currentPassword":"testing-password","newPassword":"replacement-password"}`))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "browser"})
	w := httptest.NewRecorder()
	m.settings(w, r)
	if w.Code != 429 {
		t.Fatal("ganti kata sandi melewati kunci", w.Code, w.Body.String())
	}
	a.mu.Lock()
	a.locked = time.Now().Add(-time.Second)
	a.mu.Unlock()
	if login(a, "wrong-password") != 401 {
		t.Fatal("percobaan sesudah kunci pertama")
	}
	a.mu.Lock()
	remaining := time.Until(a.locked)
	a.locked = time.Now().Add(-time.Second)
	a.mu.Unlock()
	if remaining <= time.Minute || remaining > 5*time.Minute {
		t.Fatal("kunci tidak bereskalasi", remaining)
	}
	if login(a, "testing-password") != 204 {
		t.Fatal("login benar sesudah kunci berakhir")
	}
	raw, e := os.ReadFile(dir + "/login-lock")
	var gate struct{ Attempts int }
	if e != nil || json.Unmarshal(raw, &gate) != nil || gate.Attempts != 0 {
		t.Fatal("keberhasilan tidak membersihkan kunci", e, string(raw))
	}
	if os.WriteFile(dir+"/login-lock", []byte("rusak"), 0600) != nil {
		t.Fatal("tulis kunci rusak")
	}
	corrupt, e := load(dir)
	if e != nil || login(corrupt, "testing-password") != 429 {
		t.Fatal("kunci rusak tidak fail-closed", e)
	}
}
