package httpapi

import (
	"encoding/json"
	"github.com/pquerna/otp/totp"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSecondFactor(t *testing.T) {
	dir := t.TempDir() + "/private"
	if e := Init(dir); e != nil {
		t.Fatal(e)
	}
	a, e := load(dir)
	if e != nil || a.create("admin", "testing-password") != 303 {
		t.Fatal(e)
	}
	a.sessions["browser"] = time.Now().Add(time.Hour)
	a.sessions["other"] = time.Now().Add(time.Hour)
	mux := http.NewServeMux()
	a.modules(mux, "localhost", t.TempDir())
	mux.HandleFunc("POST /_core/login", a.post)
	session := "browser"
	call := func(path, code string, status int) obj {
		t.Helper()
		method := "POST"
		if path == "security/2fa" {
			method = "DELETE"
		}
		r := httptest.NewRequest(method, "/_core/"+path, strings.NewReader(`{"username":"admin","password":"testing-password","currentPassword":"testing-password","code":"`+code+`"}`))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
		if path == "login" && w.Code == 204 {
			cookies := w.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Name != "hl_session" || cookies[0].Value == session || cookies[0].Value == "" {
				t.Fatal("rotasi")
			}
			if _, ok := a.sessions[session]; ok {
				t.Fatal("sesi lama")
			}
			session = cookies[0].Value
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	key := call("security/2fa/enrollments", "", 200)
	verify := "security/2fa/enrollments/" + key["id"].(string) + "/verify"
	call(verify, "x", 403)
	if time.Now().Unix()%30 >= 27 {
		time.Sleep(3 * time.Second)
	}
	code, _ := totp.GenerateCode(key["secret"].(string), time.Now())
	call(verify, code, 200)
	if len(a.sessions) != 1 {
		t.Fatal("sessions")
	}
	call("login", "", 428)
	call("login", code, 403)
	for time.Now().Unix()/30 <= a.admin.Last {
		time.Sleep(100 * time.Millisecond)
	}
	fresh, err := totp.GenerateCode(key["secret"].(string), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	call("login", fresh, 204)
	call("login", fresh, 403)
	call("security/2fa", "x", 403)
	call("security/2fa", fresh, 403)
	for time.Now().Unix()/30 <= a.admin.Last {
		time.Sleep(100 * time.Millisecond)
	}
	final, err := totp.GenerateCode(key["secret"].(string), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if call("security/2fa", final, 200)["enabled"] != false || len(a.sessions) != 1 {
		t.Fatal("2FA")
	}
	reloaded, err := load(dir)
	if err != nil || reloaded.admin.Secret != "" || reloaded.admin.Last != 0 {
		t.Fatal("persistensi")
	}
	call("login", "", 204)
}
