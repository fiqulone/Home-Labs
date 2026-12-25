package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTOTPSlowBodyDoesNotBlockSession93(t *testing.T) {
	dir := t.TempDir() + "/private"
	if Init(dir) != nil {
		t.Fatal("init")
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password") != 303 {
		t.Fatal("create", e)
	}
	a.sessions["admin-tab"] = time.Now().Add(time.Hour)
	a.sessions["other-tab"] = time.Now().Add(time.Hour)
	for _, tc := range []struct{ name, method, path, id string }{
		{"enroll", "POST", "/_core/security/2fa/enrollments", ""},
		{"verify", "POST", "/_core/security/2fa/enrollments/x/verify", "x"},
		{"disable", "DELETE", "/_core/security/2fa", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, writer := io.Pipe()
			r := httptest.NewRequest(tc.method, tc.path, body)
			if tc.id != "" {
				r.SetPathValue("id", tc.id)
			}
			r.AddCookie(&http.Cookie{Name: "hl_session", Value: "admin-tab"})
			w := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				defer close(done)
				a.security(w, r)
			}()
			time.Sleep(100 * time.Millisecond)
			checked := make(chan bool, 1)
			go func() {
				req := httptest.NewRequest("GET", "/_core/session", nil)
				req.AddCookie(&http.Cookie{Name: "hl_session", Value: "other-tab"})
				checked <- a.valid(req)
			}()
			select {
			case ok := <-checked:
				if !ok {
					writer.Close()
					<-done
					t.Fatal("sesi sah ditolak selama body TOTP lambat")
				}
			case <-time.After(2 * time.Second):
				writer.Close()
				<-done
				t.Fatal("body TOTP lambat sesi admin memblokir pemeriksaan sesi lain")
			}
			writer.Close()
			<-done
			if w.Code != 403 {
				t.Fatal("body TOTP kosong harus 403, dapat", w.Code)
			}
		})
	}
}
