package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPreferencesRevision69(t *testing.T) {
	dir := t.TempDir()
	legacy := obj{"backupRetention": 7, "theme": "night", "serverName": "Lama", "zone": "Asia/Jakarta", "unit": "Celsius", "clock": "24 jam", "timeout": 30, "alerts": obj{"access": true, "updates": false, "storage": true, "container": true, "backup": true}}
	if atomicWrite(dir+"/preferences", legacy) != nil {
		t.Fatal("legacy")
	}
	a := &auth{dir: dir, sessions: map[string]time.Time{"test": time.Now().Add(time.Hour)}}
	m := a.modules(http.NewServeMux(), "localhost", t.TempDir())
	call := func(method, payload string, status int) obj {
		t.Helper()
		req := httptest.NewRequest(method, "/_core/settings", strings.NewReader(payload))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
		w := httptest.NewRecorder()
		m.preferences(w, req)
		if w.Code != status {
			t.Fatal(method, payload, w.Code, w.Body.String())
		}
		var out obj
		if json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatal(w.Body.String())
		}
		return out
	}
	revision := func(out obj) float64 {
		t.Helper()
		p, ok := out["preferences"].(obj)
		if !ok {
			t.Fatal(out)
		}
		rev, ok := p["revision"].(float64)
		if !ok {
			t.Fatal(out)
		}
		return rev
	}
	if got := revision(call("GET", "", 200)); got != 0 {
		t.Fatal("revision data lama", got)
	}
	if got := revision(call("PATCH", `{"revision":0,"unit":"Fahrenheit"}`, 200)); got != 1 {
		t.Fatal("revision sesudah PATCH cocok", got)
	}
	before, e := os.ReadFile(dir + "/preferences")
	if e != nil {
		t.Fatal(e)
	}
	conflict := call("PATCH", `{"revision":0,"unit":"Celsius","serverName":"Tab lama"}`, 409)
	if revision(conflict) != 1 || conflict["preferences"].(obj)["unit"] != "Fahrenheit" || conflict["preferences"].(obj)["serverName"] != "Lama" || conflict["error"] == nil || conflict["error"] == "" {
		t.Fatal("respons konflik", conflict)
	}
	after, e := os.ReadFile(dir + "/preferences")
	if e != nil || string(after) != string(before) {
		t.Fatal("PATCH basi menulis", e, string(after))
	}
	if got := revision(call("PATCH", `{"zone":"Asia/Makassar"}`, 200)); got != 2 {
		t.Fatal("PATCH tanpa revision", got)
	}
	if got := prefs(dir).Revision; got != 2 {
		t.Fatal("revision persisten", got)
	}
	if got := revision(call("GET", "", 200)); got != 2 {
		t.Fatal("revision baca ulang", got)
	}
	restored := prefs(dir)
	restored.Unit = "Celsius"
	restored.Revision = 0
	if atomicWrite(dir+"/preferences", restored) != nil {
		t.Fatal("restore lama")
	}
	if got := prefs(dir).Revision; got != 3 {
		t.Fatal("revision sesudah restore lama", got)
	}
	call("PATCH", `{"revision":2,"unit":"Fahrenheit"}`, 409)
	if got := revision(call("PATCH", `{"revision":3,"unit":"Fahrenheit"}`, 200)); got != 4 {
		t.Fatal("PATCH sesudah restore", got)
	}
	if got := prefs(dir).Revision; got != 4 {
		t.Fatal("revision akhir persisten", got)
	}
}
