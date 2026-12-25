package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginSlowBodyDoesNotBlockSession91(t *testing.T) {
	a := &auth{dir: t.TempDir(), sessions: map[string]time.Time{"tab": time.Now().Add(time.Minute)}}
	body, writer := io.Pipe()
	r := httptest.NewRequest("POST", "/_core/login", body)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.post(w, r)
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
			t.Fatal("sesi sah ditolak selama body login lambat")
		}
	case <-time.After(2 * time.Second):
		writer.Close()
		<-done
		t.Fatal("body login lambat memblokir pemeriksaan sesi lain")
	}
	writer.Close()
	<-done
	if w.Code != 400 {
		t.Fatal("login body kosong harus 400, dapat", w.Code)
	}
}
