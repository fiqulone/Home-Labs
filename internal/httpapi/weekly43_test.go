package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestWeekly43(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 12, 21, 2, 0, 0, 0, loc)
	for day, delta := range map[string]int{"": 7, "Senin": 7, "Selasa": 1, "Rabu": 2, "Kamis": 3, "Jumat": 4, "Sabtu": 5, "Minggu": 6} {
		s := schedule{Day: day, Frequency: "Mingguan", Clock: "02:00"}
		if s.nextRun(now.UTC()) != now.AddDate(0, 0, delta).Unix() {
			t.Fatal(day)
		}
	}
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/bukti", []byte("isi"), 0600) != nil {
		t.Fatal("Sumber")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	in := schedule{Frequency: "Mingguan", Clock: "02:00", Name: "files:all", Enabled: true, Retention: 7}
	call := func(method, path string, want int) {
		t.Helper()
		data, _ := json.Marshal(in)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/_core/backups/schedules"+path, bytes.NewReader(data)))
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	call("POST", "", 200)
	in.Day = "Senin"
	in.Clock = "2:00"
	call("POST", "", 409)
	in.Day = "salah"
	call("POST", "", 400)
	in.Day = "Jumat"
	call("POST", "", 200)
	rows, e := m.readSchedules()
	if e != nil || len(rows) != 2 || rows[1].Day != "Jumat" || rows[1].Clock != "02:00" {
		t.Fatal(rows, e)
	}
	path := "/" + rows[1].ID
	call("POST", path+"/run", 200)
	rows, e = m.readSchedules()
	archives := m.bundles()
	if e != nil || len(rows) != 2 || rows[1].Result != "Berhasil" || len(archives) != 1 || archives[0].Schedule != rows[1].ID || archives[0].Hash == "" || digest(m.bundlePath(archives[0], "")) != archives[0].Hash {
		t.Fatal("hasil jadwal")
	}
	in.Day = "Minggu"
	call("PATCH", path, 200)
	if os.Remove(home+"/Files/bukti") != nil {
		t.Fatal("Berkas uji")
	}
	call("POST", path+"/run", 503)
	if digest(m.bundlePath(archives[0], "")) != archives[0].Hash {
		t.Fatal("arsip lama")
	}
	in.Enabled = false
	call("PATCH", path, 200)
	in.Enabled = true
	call("PATCH", path, 422)
	rows, e = m.readSchedules()
	if e != nil || rows[1].Enabled || rows[1].Day != "Minggu" {
		t.Fatal(rows, e)
	}
	call("DELETE", path, 200)
}
