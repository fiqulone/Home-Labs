package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDestinations47(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/t", []byte("47"), 0600) != nil {
		t.Fatal("volume")
	}
	var m *module
	var mux *http.ServeMux
	restart := func() { mux = http.NewServeMux(); m = (&auth{dir: dir}).modules(mux, "localhost", home) }
	restart()
	call := func(method, path string, in obj, status int, confirm ...string) []byte {
		t.Helper()
		b, _ := json.Marshal(in)
		r := httptest.NewRequest(method, "/_core/backups/"+path, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
		if len(confirm) == 2 {
			r.Header.Set("X-Confirm-Name", confirm[0])
			r.Header.Set("X-Confirmation-Token", confirm[1])
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var rows []target
	for _, name := range []string{"satu", "dua"} {
		if json.Unmarshal(call("POST", "targets", obj{"name": name, "enabled": true}, 200), &rows) != nil {
			t.Fatal("buat")
		}
	}
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	p := "targets/" + rows[0].ID
	call("PATCH", p, obj{"name": "DUA"}, 409)
	call("PATCH", p, obj{"name": "pertama", "enabled": false}, 200)
	restart()
	if json.Unmarshal(call("GET", "targets", nil, 200), &rows) != nil || len(rows) != 3 || rows[1].Name != "pertama" || rows[1].Enabled {
		t.Fatal(rows)
	}
	call("POST", p+"/test", nil, 200)
	entries, e := os.ReadDir(m.targetDir(rows[1], false))
	if e != nil || len(entries) != 0 {
		t.Fatal("residu")
	}
	call("DELETE", p, nil, 200)
	call("DELETE", "targets/"+rows[2].ID, nil, 200)
	restart()
	if json.Unmarshal(call("GET", "targets", nil, 200), &rows) != nil || len(rows) != 1 || rows[0].ID != "local" {
		t.Fatal(rows)
	}
	b, _, ok := m.pack("files:all", "")
	if !ok {
		t.Fatal("arsip")
	}
	plan := func(id string) string {
		var data obj
		if json.Unmarshal(call("GET", id+"/removal-plan", nil, 200), &data) != nil {
			t.Fatal("rencana")
		}
		return data["confirmationToken"].(string)
	}
	if plan(b.ID) != "" {
		t.Fatal("salinan terakhir")
	}
	other, _, ok := m.pack("files:all", "")
	if !ok {
		t.Fatal("arsip kedua")
	}
	call("PATCH", b.ID, obj{"protected": true}, 200)
	restart()
	if plan(b.ID) != "" {
		t.Fatal("proteksi")
	}
	call("PATCH", b.ID, obj{"protected": false}, 200)
	token := plan(b.ID)
	call("DELETE", b.ID, nil, 409, b.ID, "salah")
	call("DELETE", b.ID, nil, 204, b.ID, token)
	restart()
	if len(m.bundles()) != 1 || plan(other.ID) != "" || digest(m.bundlePath(other, "")) != other.Hash {
		t.Fatal("arsip tersisa")
	}
}
