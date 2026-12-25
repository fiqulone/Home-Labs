package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestLoginCodePromptDoesNotLock87(t *testing.T) {
	dir := t.TempDir() + "/private"
	if Init(dir) != nil {
		t.Fatal("init")
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password") != 303 {
		t.Fatal("create", e)
	}
	a.admin.Secret = "JBSWY3DPEHPK3PXP"
	if !a.save(a.admin) {
		t.Fatal("simpan secret")
	}
	a.attempts = 5
	a.last = time.Now()
	login := func(code string) int {
		t.Helper()
		r := httptest.NewRequest("POST", "/_core/login", strings.NewReader(`{"username":"admin","password":"testing-password","code":"`+code+`"}`))
		w := httptest.NewRecorder()
		a.post(w, r)
		return w.Code
	}
	if code := login(""); code != 428 {
		t.Fatal("kata sandi benar tanpa kode", code)
	}
	if a.attempts != 5 || !a.locked.IsZero() {
		t.Fatal("prompt kode dihitung percobaan gagal", a.attempts, a.locked)
	}
	fresh, e := totp.GenerateCode(a.admin.Secret, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	if code := login(fresh); code != 204 {
		t.Fatal("kode benar sesudah prompt ditolak", code)
	}
}
