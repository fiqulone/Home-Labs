package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func module68(t *testing.T) (*module, *http.ServeMux, string, string) {
	t.Helper()
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("volume")
	}
	mux := http.NewServeMux()
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	a.admin.Username = "operator"
	a.sessions = map[string]time.Time{"lab": time.Now().Add(time.Hour)}
	m := a.modules(mux, "localhost", home)
	return m, mux, dir, home
}

func TestRestoreSessionExpiryPhases68(t *testing.T) {
	_, _, dir, home := module68(t)
	archive := home + "/kosong.zip"
	f, e := os.Create(archive)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	for i := 0; i < 200; i++ {
		w, e := z.Create(fmt.Sprintf("folder/berkas-%03d", i))
		if e != nil || w == nil {
			t.Fatal("entri")
		}
	}
	if z.Close() != nil || f.Close() != nil {
		t.Fatal("arsip")
	}
	expired := &backupTask{file: dir + "/job-lab", started: time.Now().Unix(), volume: stamp(home), active: func() bool { return false }}
	root := home + "/hasil"
	if os.Mkdir(root, 0700) != nil {
		t.Fatal("root")
	}
	if unpackEntries(archive, root, expired, false) {
		t.Fatal("ekstraksi entri kosong lanjut sesudah sesi habis")
	}
	if entries, e := os.ReadDir(root); e != nil || len(entries) != 0 {
		t.Fatal("hasil parsial", entries, e)
	}
	if syncFolders(root, expired) {
		t.Fatal("sinkronisasi folder lanjut sesudah sesi habis")
	}
	cancelled := &backupTask{file: dir + "/job-lab2", started: time.Now().Unix(), volume: stamp(home)}
	cancelled.stop.Store(1)
	if digestJob(archive, cancelled) != "" || unpackEntries(archive, root, cancelled, false) || syncFolders(root, cancelled) {
		t.Fatal("pembatalan fase")
	}
}

func TestAsyncRestoreCorruptDeferred68(t *testing.T) {
	m, mux, dir, _ := module68(t)
	p := prefs(dir)
	p.ServerName = "Sebelum"
	if atomicWrite(dir+"/preferences", p) != nil {
		t.Fatal("preferensi")
	}
	b, _, ok := m.pack("settings:panel", "")
	if !ok {
		t.Fatal("backup")
	}
	data := obj{"mode": "preferences", "name": "lab", "confirmName": b.ID}
	call := func(op string) (int, obj) {
		t.Helper()
		body, _ := json.Marshal(data)
		req := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(body))
		req.Header.Set("Prefer", "respond-async")
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var row obj
		json.Unmarshal(w.Body.Bytes(), &row)
		return w.Code, row
	}
	code, plan := call("restore-plan")
	if code != 200 {
		t.Fatal("rencana", code, plan)
	}
	data["planId"] = plan["planId"]
	path := m.bundlePath(b, "")
	reader, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal("arsip")
	}
	var saved []byte
	for _, entry := range reader.File {
		if entry.Name == "preferences" {
			rc, e := entry.Open()
			if e != nil {
				t.Fatal("entri preferensi")
			}
			saved = make([]byte, entry.UncompressedSize64)
			if _, e = rc.Read(saved); e != nil && len(saved) == 0 {
				t.Fatal("isi preferensi")
			}
			rc.Close()
		}
	}
	reader.Close()
	if len(saved) == 0 {
		t.Fatal("preferensi kosong")
	}
	out, e := os.Create(path)
	if e != nil {
		t.Fatal("ganti arsip")
	}
	zw := zip.NewWriter(out)
	w, e := zw.Create("preferences")
	if e != nil {
		t.Fatal("entri baru")
	}
	if _, e = w.Write(saved); e != nil {
		t.Fatal("tulis preferensi")
	}
	w, e = zw.Create("tambahan")
	if e != nil {
		t.Fatal("entri tambahan")
	}
	if _, e = w.Write([]byte("berbeda")); e != nil || zw.Close() != nil || out.Close() != nil {
		t.Fatal("arsip berbeda")
	}
	code, result := call("restore")
	if code != 202 {
		t.Fatal("async restore memeriksa arsip sinkron sebelum 202", code, result)
	}
	id, _ := result["jobId"].(string)
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
		if _, busy := m.backupJobs.Load(id); busy {
			continue
		}
		var row obj
		if !readJSON(dir+"/job-"+id, &row) || row["state"] != "failed" || row["kind"] != "restore" {
			t.Fatal("jurnal", row)
		}
		if prefs(dir).ServerName != "Sebelum" {
			t.Fatal("preferensi berubah")
		}
		if _, e := os.Lstat(dir + "/preferences-before-lab"); !os.IsNotExist(e) {
			t.Fatal("salinan lama terbuat")
		}
		return
	}
	t.Fatal("waktu")
}

func schedule68(t *testing.T, m *module, dir, home string, rows []schedule) {
	t.Helper()
	if os.MkdirAll(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/bukti", []byte("isi"), 0600) != nil {
		t.Fatal("sumber")
	}
	if atomicWrite(dir+"/schedules", rows) != nil {
		t.Fatal("jadwal")
	}
	_ = m
}

func TestScheduleZoneHealRetry68(t *testing.T) {
	m, _, dir, home := module68(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 12, 23, 1, 0, 0, 0, loc)
	base := schedule{ID: "jadwal68", Name: "files:all", Clock: "02:00", Frequency: "Harian", Enabled: true, Retention: 7}
	base.Next = base.nextRun(now)
	schedule68(t, m, dir, home, []schedule{base})
	p := prefs(dir)
	p.Zone = "Asia/Jayapura"
	if atomicWrite(dir+"/preferences", p) != nil {
		t.Fatal("zona")
	}
	m.tick(now)
	rows, e := m.readSchedules()
	if e != nil || len(rows) != 1 || rows[0].Next != base.Next {
		t.Fatal("zona tampilan menggeser jadwal WIB", rows, e)
	}
	rows[0].Next = 0
	if atomicWrite(dir+"/schedules", rows) != nil {
		t.Fatal("simpan")
	}
	m.tick(now)
	rows, _ = m.readSchedules()
	if rows[0].Next != base.Next || len(m.bundles()) != 0 {
		t.Fatal("Next kosong tidak dipulihkan", rows)
	}
	rows[0].Next = base.Next + 3600
	atomicWrite(dir+"/schedules", rows)
	m.tick(now)
	rows, _ = m.readSchedules()
	if rows[0].Next != base.Next || len(m.bundles()) != 0 {
		t.Fatal("Next tidak selaras jam WIB tidak dipulihkan", rows)
	}
	if os.Remove(home+"/Files/bukti") != nil {
		t.Fatal("putus sumber")
	}
	due := time.Unix(base.Next, 0)
	m.tick(due)
	rows, _ = m.readSchedules()
	if rows[0].Result != "Gagal · ulang 1 jam" || rows[0].Next != due.Unix()+3600 || len(m.bundles()) != 0 {
		t.Fatal("sumber putus tidak dijadwalkan ulang sekali", rows)
	}
	if os.WriteFile(home+"/Files/bukti", []byte("isi"), 0600) != nil {
		t.Fatal("sumber kembali")
	}
	m.tick(due.Add(time.Hour))
	rows, _ = m.readSchedules()
	if rows[0].Result != "Berhasil" || len(m.bundles()) != 1 || rows[0].Next != base.nextRun(due.Add(time.Hour)) {
		t.Fatal("pengulangan sumber kembali", rows, len(m.bundles()))
	}
}

func TestScheduleSourceVolumePutus68(t *testing.T) {
	m, _, dir, home := module68(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 12, 23, 1, 0, 0, 0, loc)
	row := schedule{ID: "jadwal68", Name: "files:all", Clock: "02:00", Frequency: "Harian", Enabled: true, Retention: 7}
	row.Next = row.nextRun(now)
	schedule68(t, m, dir, home, []schedule{row})
	marker := home + "/.homelabs-volume"
	saved, e := os.ReadFile(marker)
	if e != nil || os.Remove(marker) != nil {
		t.Fatal("penanda volume")
	}
	due := time.Unix(row.Next, 0)
	m.tick(due.Add(2 * time.Hour))
	rows, _ := m.readSchedules()
	if rows[0].Next != row.Next || rows[0].Result != "" || len(m.bundles()) != 0 {
		t.Fatal("volume putus menghabiskan jadwal", rows)
	}
	if os.WriteFile(marker, saved, 0600) != nil {
		t.Fatal("volume kembali")
	}
	m.tick(due.Add(2 * time.Hour))
	rows, _ = m.readSchedules()
	if rows[0].Result != "Berhasil" || len(m.bundles()) != 1 {
		t.Fatal("jadwal terlewat tidak dikejar", rows)
	}
}

func TestRebootStatusRecovery68(t *testing.T) {
	m, _, dir, home := module68(t)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Date(2026, 12, 23, 1, 0, 0, 0, loc)
	row := schedule{ID: "jadwal68", Name: "files:all", Clock: "02:00", Frequency: "Harian", Enabled: true, Retention: 7, Result: "Perlu pemeriksaan"}
	row.Next = row.nextRun(time.Now())
	schedule68(t, m, dir, home, []schedule{row})
	job := obj{"kind": "restore", "state": "running", "phase": "Menukar folder data", "cancelable": false, "at": now.Unix(), "volume": stamp(home)}
	if atomicWrite(dir+"/job-backup-reboot68", job) != nil {
		t.Fatal("jurnal")
	}
	m.reconcile()
	var got obj
	if !readJSON(dir+"/job-backup-reboot68", &got) || got["state"] != "interrupted" || got["cancelable"] != false {
		t.Fatal("status reboot", got)
	}
	rows, _ := m.readSchedules()
	if len(rows) != 1 || rows[0].Next > time.Now().Unix() {
		t.Fatal("jadwal terputus reboot tidak diulang", rows)
	}
	m.tick(time.Now())
	rows, _ = m.readSchedules()
	if rows[0].Result != "Berhasil" || len(m.bundles()) != 1 || rows[0].Next <= time.Now().Unix() {
		t.Fatal("hasil pengulangan reboot", rows, len(m.bundles()))
	}
	m.reconcile()
	rows, _ = m.readSchedules()
	if rows[0].Result != "Berhasil" || len(m.bundles()) != 1 {
		t.Fatal("reconcile kedua mengulang lagi", rows)
	}
}

func TestRestorePhaseHelpers68(t *testing.T) {
	_, _, dir, home := module68(t)
	archive := home + "/aplikasi.zip"
	f, e := os.Create(archive)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	info, e := os.Stat(home)
	if e != nil {
		t.Fatal(e)
	}
	w, e := archiveEntry(z, "data/", info, true)
	if e != nil || w == nil || z.Close() != nil || f.Close() != nil {
		t.Fatal("arsip aplikasi")
	}
	expired := &backupTask{file: dir + "/job-lab", active: func() bool { return false }}
	if stackAttributesJob(archive, "", expired) {
		t.Fatal("atribut aplikasi lanjut sesudah sesi habis")
	}
	if !stackAttributesJob(archive, "", nil) {
		t.Fatal("atribut aplikasi sah ditolak")
	}
	job := &backupTask{file: dir + "/job-lab2"}
	ctx, cancel := job.context()
	job.stop.Store(1)
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("konteks fase tidak dibatalkan")
	}
	cancel()
	cancel()
}

func TestAsyncSQLiteRestoreCorruptDeferred68(t *testing.T) {
	m, mux, dir, home := module68(t)
	dbdir := m.folder("database/SQLite")
	db, e := sqlite(dbdir+"/data.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT); INSERT INTO t VALUES('isi')"); e != nil || db.Close() != nil {
		t.Fatal("database")
	}
	id := m.archive("data")
	if id == "" {
		t.Fatal("backup SQLite")
	}
	call := func(op string, data obj, async bool) (int, obj) {
		t.Helper()
		body, _ := json.Marshal(data)
		req := httptest.NewRequest("POST", "/_core/backups/"+id+"/"+op, bytes.NewReader(body))
		if async {
			req.Header.Set("Prefer", "respond-async")
		}
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		var row obj
		json.Unmarshal(w.Body.Bytes(), &row)
		return w.Code, row
	}
	code, plan := call("restore-plan", obj{}, false)
	if code != 200 {
		t.Fatal("rencana", code, plan)
	}
	path := home + "/backup/database/" + id + ".db"
	raw, e := os.ReadFile(path)
	if e != nil || len(raw) < 128 {
		t.Fatal("arsip SQLite")
	}
	for i := 100; i < 128; i++ {
		raw[i] ^= 0xff
	}
	if os.WriteFile(path, raw, 0600) != nil {
		t.Fatal("rusak")
	}
	code, result := call("restore", obj{"planId": plan["planId"], "confirmName": id, "name": "salinan68"}, true)
	if code != 202 {
		t.Fatal("async SQLite memeriksa arsip sinkron sebelum 202", code, result)
	}
	jobID, _ := result["jobId"].(string)
	for until := time.Now().Add(10 * time.Second); time.Now().Before(until); time.Sleep(10 * time.Millisecond) {
		if _, busy := m.backupJobs.Load(jobID); busy {
			continue
		}
		var row obj
		if !readJSON(dir+"/job-"+jobID, &row) || row["state"] != "failed" {
			t.Fatal("jurnal", row)
		}
		if _, e := os.Lstat(dbdir + "/salinan68.db"); !os.IsNotExist(e) {
			t.Fatal("database parsial terbit")
		}
		return
	}
	t.Fatal("waktu")
}

func TestSealJournal68(t *testing.T) {
	_, _, dir, home := module68(t)
	job := &backupTask{file: dir + "/job-seal68", started: time.Now().Unix(), volume: stamp(home)}
	if !job.phase("Menyalin salinan ke tujuan", false) {
		t.Fatal("fase")
	}
	job.seal()
	var row obj
	if !readJSON(job.file, &row) || row["state"] != "running" || row["cancelable"] != false {
		t.Fatal("jurnal sesudah seal", row)
	}
	if job.stop.CompareAndSwap(0, 1) {
		t.Fatal("batal sesudah seal diterima")
	}
}
