package httpapi

import (
	"encoding/json"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPasskeyChallengeFlood89(t *testing.T) {
	dir := t.TempDir() + "/private"
	if Init(dir) != nil {
		t.Fatal("init")
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password") != 303 {
		t.Fatal("create", e)
	}
	if atomicWrite(dir+"/passkeys", []wa.Credential{{ID: []byte{1, 2, 3, 4}}}) != nil {
		t.Fatal("seed passkey")
	}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", t.TempDir())
	a.sessions["browser"] = time.Now().Add(time.Hour)
	m.proof["browser"] = time.Now().Add(time.Hour)
	login := func(id string) (int, string) {
		t.Helper()
		r := httptest.NewRequest("POST", "http://localhost/_core/login", strings.NewReader(`{}`))
		r.Header.Set("X-Passkey", id)
		w := httptest.NewRecorder()
		m.keys(w, r)
		var result struct{ ID string }
		json.Unmarshal(w.Body.Bytes(), &result)
		return w.Code, result.ID
	}
	first, last := "", ""
	for i := 0; i < 64; i++ {
		code, id := login("begin")
		if code != 200 || id == "" {
			t.Fatalf("begin login %d: %d", i, code)
		}
		if i == 0 {
			first = id
		}
		last = id
	}
	code, id := login("begin")
	if code != 200 || id == "" {
		t.Fatal("begin login sah sesudah banjir challenge ditolak", code)
	}
	last = id
	if code, _ := login(first); code != 403 {
		t.Fatal("challenge login tertua tidak ter-evict", code)
	}
	if code, _ := login(last); code != 401 {
		t.Fatal("challenge login terbaru hilang", code)
	}
	r := httptest.NewRequest("POST", "http://localhost/_core/security/passkeys/registrations", strings.NewReader(`{}`))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "browser"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("registrasi passkey sah sesudah banjir challenge login ditolak", w.Code, w.Body.String())
	}
	if len(m.challenges) > 64 {
		t.Fatal("challenge tidak terbatas", len(m.challenges))
	}
}
