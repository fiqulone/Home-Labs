package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAccountState46(t *testing.T) {
	dir := t.TempDir()
	a := &auth{dir: dir, sessions: map[string]time.Time{"one": time.Now().Add(time.Hour), "two": time.Now().Add(time.Hour)}}
	mux := http.NewServeMux()
	a.modules(mux, "localhost", "")
	call := func(session, method, path string, body obj, want int) []byte {
		t.Helper()
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, "/_core/"+path, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s %d", method, path, w.Code)
		}
		return w.Body.Bytes()
	}
	call("one", "PATCH", "me", obj{"displayName": "  Ruang uji  "}, 200)
	call("one", "PATCH", "me", obj{"displayName": "   "}, 422)
	mux = http.NewServeMux()
	a.modules(mux, "localhost", "")
	var profile obj
	if json.Unmarshal(call("one", "GET", "me", nil, 200), &profile) != nil || profile["displayName"] != "Ruang uji" {
		t.Fatal("profil")
	}
	var sessions []struct {
		ID      string
		Current bool
	}
	if json.Unmarshal(call("one", "GET", "security/sessions", nil, 200), &sessions) != nil || len(sessions) != 2 {
		t.Fatal("sesi")
	}
	for _, s := range sessions {
		if !s.Current {
			path := "security/sessions/" + s.ID
			call("one", "DELETE", path, nil, 200)
			call("one", "DELETE", path, nil, 404)
		}
	}
	call("two", "GET", "security/sessions", nil, 401)
	call("one", "GET", "security/sessions", nil, 200)
	if len(a.sessions) != 1 {
		t.Fatal("pencabutan")
	}
}
