package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRestorePreferences47(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("volume")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir, sessions: map[string]time.Time{"lab": time.Now().Add(time.Minute)}}).modules(mux, "localhost", home)
	p := prefs(dir)
	p.Theme = "light"
	p.ServerName = "Sebelum"
	if atomicWrite(dir+"/preferences", p) != nil {
		t.Fatal("sumber")
	}
	b, _, ok := m.pack("settings:panel", "")
	if !ok {
		t.Fatal("backup")
	}
	p.Theme = "night"
	p.ServerName = "Sesudah"
	p.Timeout = 15
	if atomicWrite(dir+"/preferences", p) != nil {
		t.Fatal("aktif")
	}
	data := obj{"mode": "preferences", "name": "lab", "confirmName": b.ID}
	call := func(op string, status int) obj {
		t.Helper()
		body, _ := json.Marshal(data)
		req := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(body))
		req.Header.Set("Prefer", "respond-async")
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatal(op, w.Code, w.Body.String())
		}
		var row obj
		json.Unmarshal(w.Body.Bytes(), &row)
		return row
	}
	call("restore-plan", 422)
	p.Timeout = 30
	if atomicWrite(dir+"/preferences", p) != nil {
		t.Fatal("aktif")
	}
	data["planId"] = call("restore-plan", 200)["planId"]
	id := call("restore", 202)["jobId"].(string)
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); {
		if _, busy := m.backupJobs.Load(id); !busy {
			var row obj
			var old, now preferences
			if !readJSON(dir+"/job-"+id, &row) || row["state"] != "ready" || row["kind"] != "restore" || !readJSON(dir+"/preferences-before-lab", &old) || old.ServerName != "Sesudah" || !readJSON(dir+"/preferences", &now) || now.ServerName != "Sebelum" || now.Theme != "night" {
				t.Fatal(row)
			}
			call("restore", 409)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("waktu")
}
