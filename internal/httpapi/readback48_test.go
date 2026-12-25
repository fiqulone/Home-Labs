package httpapi

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestReadback48(t *testing.T) {
	state, home := t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	a, err := load(state)
	pass, next := rand.Text(), rand.Text()
	if err != nil || a.create("operator", pass) != 303 {
		t.Fatal("akun")
	}
	mux := http.NewServeMux()
	a.sessions["owner"] = time.Now().Add(time.Hour)
	a.sessions["second"] = time.Now().Add(time.Hour)
	a.modules(mux, "localhost", home)
	invoke := func(method, path string, v obj, session string, status int) any {
		t.Helper()
		b, _ := json.Marshal(v)
		if v == nil {
			b = nil
		}
		r := httptest.NewRequest(method, "/_core/"+path, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
		if method == "DELETE" {
			r.Header.Set("X-Confirm-Name", v["name"].(string))
			r.Header.Set("X-Confirmation-Token", v["confirmationToken"].(string))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status || bytes.Contains(w.Body.Bytes(), []byte(pass)) || bytes.Contains(w.Body.Bytes(), []byte(next)) {
			t.Fatal(path, w.Code)
		}
		var out any
		if w.Body.Len() > 0 && status == 200 && json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(path)
		}
		return out
	}
	t.Setenv("HL_RELEASE_URL", "")
	invoke("POST", "updates/check", nil, "owner", 503)
	if atomicWrite(state+"/release.json", obj{"version": 51}) != nil {
		t.Fatal("manifest")
	}
	if result := invoke("POST", "updates/check", nil, "owner", 200).(obj); result["available"] != false || result["latest"] != float64(51) {
		t.Fatal("versi")
	}
	path := "databases/sqlite/files"
	invoke("POST", path, obj{"name": "lab"}, "owner", 200)
	values := obj{"sourceId": "lab"}
	values["planId"] = invoke("POST", "backups/validate", values, "owner", 200).(obj)["planId"]
	id := invoke("POST", "backups", values, "owner", 200).(obj)["id"].(string)
	for _, item := range []struct{ path, needle string }{{"backups", id}, {"backups/sources", "lab"}, {"backups/" + id, "verified"}} {
		data, _ := json.Marshal(invoke("GET", item.path, nil, "owner", 200))
		if !bytes.Contains(data, []byte(item.needle)) {
			t.Fatal(item.path)
		}
	}
	path += "/lab"
	plan := func() obj { return invoke("GET", path+"/removal-plan", nil, "owner", 200).(obj) }
	key := plan()
	invoke("DELETE", path, key, "second", 409)
	file := home + "/database/SQLite/lab.db"
	if !validDB(file) {
		t.Fatal("sumber")
	}
	if os.WriteFile(file+"-journal", nil, 0600) != nil {
		t.Fatal("journal")
	}
	if plan()["blocked"] != true {
		t.Fatal("blokir")
	}
	if os.Remove(file+"-journal") != nil {
		t.Fatal("journal")
	}
	key = plan()
	invoke("DELETE", path, key, "owner", 204)
	invoke("DELETE", path, key, "owner", 404)
	if regular(file) || regular(file+".owned") {
		t.Fatal("residu")
	}
	invoke("PATCH", "security/password", obj{"currentPassword": next, "newPassword": pass}, "owner", 403)
	invoke("PATCH", "security/password", obj{"currentPassword": pass, "newPassword": next}, "owner", 200)
	if len(a.sessions) != 0 {
		t.Fatal("sesi")
	}
	a, err = load(state)
	if err != nil || !bytes.Equal(hash(next, a.admin.Salt), a.admin.Hash) || bytes.Equal(hash(pass, a.admin.Salt), a.admin.Hash) {
		t.Fatal("persistensi")
	}
	mux = http.NewServeMux()
	a.modules(mux, "localhost", home)
	if result := invoke("GET", "updates", nil, "new", 200).(obj); result["available"] != false || result["latest"] != float64(51) {
		t.Fatal("versi tersimpan")
	}
	invoke("GET", "backups/"+id, nil, "new", 200)
	invoke("GET", path+"/removal-plan", nil, "new", 404)
}
