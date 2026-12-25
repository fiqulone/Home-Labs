package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSchedulePausedEditWithoutSource96(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/bukti96", []byte("isi96"), 0600) != nil {
		t.Fatal("sumber96")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	in := schedule{Frequency: "Harian", Clock: "02:00", Name: "files:all", Enabled: true, Retention: 7}
	call := func(method, path string, want int) {
		t.Helper()
		data, _ := json.Marshal(in)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/_core/backups/schedules"+path, bytes.NewReader(data)))
		if w.Code != want {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
	}
	call("POST", "", 200)
	rows, e := m.readSchedules()
	if e != nil || len(rows) != 1 {
		t.Fatal("jadwal96", rows, e)
	}
	path := "/" + rows[0].ID
	if os.Remove(home+"/Files/bukti96") != nil {
		t.Fatal("hapus sumber96")
	}
	in.Enabled = false
	in.Retention = 14
	in.Clock = "03:30"
	call("PATCH", path, 200)
	rows, e = m.readSchedules()
	if e != nil || len(rows) != 1 || rows[0].Enabled || rows[0].Retention != 14 || rows[0].Clock != "03:30" {
		t.Fatal("edit jeda96", rows, e)
	}
	in.Retention = 21
	call("PATCH", path, 200)
	in.Enabled = true
	call("PATCH", path, 422)
	rows, e = m.readSchedules()
	if e != nil || len(rows) != 1 || rows[0].Enabled || rows[0].Retention != 21 {
		t.Fatal("aktifkan tanpa sumber96", rows, e)
	}
}
