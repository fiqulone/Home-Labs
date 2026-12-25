package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func auth74(t *testing.T) *auth {
	t.Helper()
	dir := t.TempDir() + "/private"
	if e := Init(dir); e != nil {
		t.Fatal(e)
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password-74") != 303 {
		t.Fatal(e)
	}
	a.sessions["browser74"] = time.Now().Add(time.Hour)
	return a
}

func req74(method, path, raw string) (*httptest.ResponseRecorder, *http.Request) {
	r := httptest.NewRequest(method, path, strings.NewReader(raw))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "browser74"})
	return httptest.NewRecorder(), r
}

func TestLoginTrailingJSON74(t *testing.T) {
	a := auth74(t)
	valid := `{"username":"admin","password":"testing-password-74"}`
	for _, raw := range []string{valid + `{"username":"lain"}`, valid + " sampah", valid + " null"} {
		w, r := req74("POST", "/_core/login", raw)
		a.post(w, r)
		if w.Code != 400 {
			t.Fatalf("login ekor diterima: %q -> %d", raw, w.Code)
		}
	}
	w, r := req74("POST", "/_core/login", valid+" \n\t")
	a.post(w, r)
	if w.Code != 204 {
		t.Fatalf("login sah ditolak: %d %s", w.Code, w.Body.String())
	}
}

func TestSecurityTrailingJSON74(t *testing.T) {
	a := auth74(t)
	valid := `{"currentPassword":"testing-password-74"}`
	for _, raw := range []string{valid + `{}`, valid + " sampah"} {
		w, r := req74("POST", "/_core/security/2fa/enrollments", raw)
		a.security(w, r)
		if w.Code != 403 {
			t.Fatalf("security ekor diterima: %q -> %d %s", raw, w.Code, w.Body.String())
		}
	}
	w, r := req74("POST", "/_core/security/2fa/enrollments", valid)
	a.security(w, r)
	if w.Code != 200 {
		t.Fatalf("security sah ditolak: %d %s", w.Code, w.Body.String())
	}
}

func TestPasswordSettingsTrailingJSON74(t *testing.T) {
	a := auth74(t)
	m := &module{auth: a}
	valid := `{"currentPassword":"testing-password-74","newPassword":"password-baru-74"}`
	for _, raw := range []string{valid + `{}`, valid + " sampah"} {
		w, r := req74("PATCH", "/_core/security/password", raw)
		m.settings(w, r)
		if w.Code != 400 {
			t.Fatalf("ganti password ekor diterima: %q -> %d %s", raw, w.Code, w.Body.String())
		}
	}
	w, r := req74("PATCH", "/_core/security/password", valid)
	m.settings(w, r)
	if w.Code != 200 {
		t.Fatalf("ganti password sah ditolak: %d %s", w.Code, w.Body.String())
	}
}

func mux74(t *testing.T) (http.Handler, string) {
	t.Helper()
	dir, home := t.TempDir(), t.TempDir()
	if e := os.WriteFile(dir+"/account", []byte("pending"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := Register(dir, home); e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	a := auth{dir: dir}
	a.modules(mux, "localhost", home)
	return mux, home
}

func call74(t *testing.T, mux http.Handler, method, path, raw string, want int) *httptest.ResponseRecorder {
	t.Helper()
	w, r := req74(method, path, raw)
	mux.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s %q -> %d, mau %d: %s", method, path, raw, w.Code, want, w.Body.String())
	}
	return w
}

func TestLocalDataTrailingJSON74(t *testing.T) {
	mux, home := mux74(t)
	call74(t, mux, "POST", "/_core/databases/sqlite/files", `{"name":"ekor74"}{"name":"lain"}`, 400)
	call74(t, mux, "POST", "/_core/databases/sqlite/files", `{"name":"sampah74"} sampah`, 400)
	for _, name := range []string{"ekor74", "sampah74"} {
		if _, e := os.Stat(home + "/database/SQLite/" + name + ".db"); !os.IsNotExist(e) {
			t.Fatalf("database %s tercipta dari request berekor", name)
		}
	}
	call74(t, mux, "POST", "/_core/databases/sqlite/files", `{"name":"data74"}`, 200)
}

func TestScheduleTrailingJSON74(t *testing.T) {
	mux, _ := mux74(t)
	call74(t, mux, "POST", "/_core/databases/sqlite/files", `{"name":"data74"}`, 200)
	base := `{"name":"data74","clock":"01:45","frequency":"Harian","retention":7,"enabled":true}`
	call74(t, mux, "POST", "/_core/backups/schedules", strings.Replace(base, "01:45", "02:45", 1)+`{}`, 400)
	call74(t, mux, "POST", "/_core/backups/schedules", strings.Replace(base, "01:45", "03:45", 1)+" sampah", 400)
	call74(t, mux, "POST", "/_core/backups/schedules", base, 200)
	w := call74(t, mux, "GET", "/_core/backups/schedules", "", 200)
	if strings.Count(w.Body.String(), `"name":"data74"`) != 1 {
		t.Fatalf("jadwal berekor ikut tersimpan: %s", w.Body.String())
	}
}
