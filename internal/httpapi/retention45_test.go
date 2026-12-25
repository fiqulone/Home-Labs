package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRetention45(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("Penyimpanan")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	call := func(method, path, data string, status int) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/_core/"+path, strings.NewReader(data)))
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	call("POST", "databases/sqlite/files", `{"name":"catatan"}`, 200)
	call("PATCH", "settings", `{"backupRetention":9}`, 422)
	call("PATCH", "settings", `{"backupRetention":14}`, 200)
	payload := `{"name":"catatan","frequency":"Harian","clock":"02:00","enabled":true}`
	call("POST", "backups/schedules", payload, 200)
	plans, e := m.readSchedules()
	if e != nil || len(plans) != 1 || plans[0].Retention != 14 {
		t.Fatal("Nilai awal")
	}
	call("PATCH", "settings", `{"backupRetention":3}`, 200)
	call("PATCH", "backups/schedules/"+plans[0].ID, payload, 200)
	updated, e := m.readSchedules()
	if e != nil || updated[0].Retention != 14 || prefs(dir).BackupRetention != 3 {
		t.Fatal("Perubahan jadwal lama")
	}
	plan := plans[0]
	plan.Retention = 2
	paths := []string{}
	for i := range 4 {
		id := m.archive("catatan")
		path := home + "/backup/database/" + id + ".db"
		stamp := time.Now().Add(time.Duration(i-10) * time.Hour)
		if id == "" || atomicWrite(path+".schedule", plan.ID) != nil || os.Chtimes(path, stamp, stamp) != nil {
			t.Fatal("Persiapan")
		}
		paths = append(paths, path)
	}
	if atomicWrite(paths[3]+".lock", true) != nil || os.WriteFile(paths[2], []byte("rusak"), 0600) != nil {
		t.Fatal("Penanda")
	}
	if !m.scheduled(plan) || regular(paths[0]) || !validDB(paths[1]) || !regular(paths[2]) || !validDB(paths[3]) {
		t.Fatal("Retensi SQLite")
	}
}

func TestProgress45(t *testing.T) {
	j := &backupTask{file: t.TempDir() + "/job", total: 8}
	if !j.phase("Menyalin data", false) {
		t.Fatal("Tahap")
	}
	var out strings.Builder
	w := countedWriter{&out, j}
	j.last = time.Time{}
	if _, e := w.Write([]byte("awal")); e != nil {
		t.Fatal(e)
	}
	var row obj
	if !readJSON(j.file, &row) || row["processedBytes"] != float64(4) || row["totalBytes"] != float64(8) {
		t.Fatal("Hitungan")
	}
	if !j.phase("Memeriksa arsip", false) || j.processed != 0 {
		t.Fatal("Reset tahap")
	}
	j.stop.Store(1)
	if _, e := w.Write([]byte("lagi")); e == nil || out.String() != "awal" {
		t.Fatal("Pembatalan")
	}
}
