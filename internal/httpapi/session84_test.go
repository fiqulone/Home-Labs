package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExpiredSessionCount84(t *testing.T) {
	now := time.Now()
	a := &auth{dir: t.TempDir(), sessions: map[string]time.Time{
		"current": now.Add(time.Hour),
		"other":   now.Add(30 * time.Minute),
		"expired": now.Add(-time.Minute),
	}, maximum: map[string]time.Time{
		"current": now.Add(8 * time.Hour),
		"other":   now.Add(8 * time.Hour),
		"expired": now.Add(8 * time.Hour),
	}}
	m := a.modules(http.NewServeMux(), "localhost", t.TempDir())
	req := httptest.NewRequest(http.MethodGet, "/_core/settings", nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "current"})
	w := httptest.NewRecorder()
	m.preferences(w, req)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var out obj
	if json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatal(w.Body.String())
	}
	if out["sessions"] != float64(2) {
		t.Fatal("sessions", out["sessions"], w.Body.String())
	}
	if _, ok := a.sessions["expired"]; ok {
		t.Fatal("expired session retained", a.sessions)
	}
	if _, ok := a.maximum["expired"]; ok {
		t.Fatal("expired maximum retained", a.maximum)
	}
}
