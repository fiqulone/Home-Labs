package httpapi

import (
	"encoding/json"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPasskeyLoginSlowBodyDoesNotBlockSession92(t *testing.T) {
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
	m := a.modules(http.NewServeMux(), "localhost", t.TempDir())
	a.sessions["tab"] = time.Now().Add(time.Hour)
	begin := httptest.NewRequest("POST", "http://localhost/_core/login", strings.NewReader(`{}`))
	begin.Header.Set("X-Passkey", "begin")
	beginWriter := httptest.NewRecorder()
	m.keys(beginWriter, begin)
	var result struct{ ID string }
	if beginWriter.Code != 200 || json.Unmarshal(beginWriter.Body.Bytes(), &result) != nil || result.ID == "" {
		t.Fatal("begin login passkey", beginWriter.Code, beginWriter.Body.String())
	}
	body, writer := io.Pipe()
	r := httptest.NewRequest("POST", "http://localhost/_core/login", body)
	r.Header.Set("X-Passkey", result.ID)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.keys(w, r)
	}()
	time.Sleep(100 * time.Millisecond)
	checked := make(chan bool, 1)
	go func() {
		req := httptest.NewRequest("GET", "/_core/session", nil)
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "tab"})
		checked <- a.valid(req)
	}()
	select {
	case ok := <-checked:
		if !ok {
			t.Fatal("sesi sah ditolak selama body login passkey lambat")
		}
	case <-time.After(2 * time.Second):
		writer.Close()
		<-done
		t.Fatal("body login passkey lambat tanpa autentikasi memblokir pemeriksaan sesi lain")
	}
	writer.Close()
	<-done
	if w.Code != 401 {
		t.Fatal("login passkey body kosong harus 401, dapat", w.Code)
	}
}
