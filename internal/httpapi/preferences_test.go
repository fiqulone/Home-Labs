package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPreferences40(t *testing.T) {
	dir := t.TempDir()
	a := &auth{dir: dir, sessions: map[string]time.Time{}}
	m := a.modules(http.NewServeMux(), "localhost", t.TempDir())
	now := time.Now()
	if atomicWrite(dir+"/preferences", "light") != nil {
		t.Fatal("legacy")
	}
	a.beginSession("test", now)
	call := func(payload string, status int) {
		req := httptest.NewRequest("PATCH", "/_core/settings", strings.NewReader(payload))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
		w := httptest.NewRecorder()
		m.preferences(w, req)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	call(`{"zone":"Asia/Jayapura","alerts":{"storage":false}}`, 200)
	p := prefs(dir)
	call(`{"theme":"light"}`, 422)
	if p.Theme != "night" || p.Zone != "Asia/Jayapura" || p.Alerts["storage"] || !p.Alerts["access"] {
		t.Fatal(p)
	}
	call(`{"zone":"unknown"}`, 422)
	call(`{"timeout":15}`, 403)
	m.proof["test"] = now.Add(time.Minute)
	call(`{"hostname":"bad name"}`, 422)
	call(`{"timeout":15}`, 200)
	if time.Until(a.sessions["test"]) > 15*time.Minute {
		t.Fatal("timeout")
	}
	call(`{"timeout":240}`, 403)
	req := httptest.NewRequest("GET", "/_core/session", nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
	req.Header.Set("X-Home-Labs-Activity", "1")
	a.maximum["test"] = now.Add(2 * time.Minute)
	a.touch(req)
	if !a.sessions["test"].Equal(a.maximum["test"]) {
		t.Fatal("absolute")
	}
	a.sessions["test"] = now.Add(-time.Second)
	a.touch(req)
	if a.valid(req) {
		t.Fatal("expired")
	}
}
