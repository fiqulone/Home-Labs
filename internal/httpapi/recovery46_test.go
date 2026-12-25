package httpapi

import (
	"archive/zip"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestInterruptedExtract46(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("volume")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	root := m.folder("restore")
	src := root + "/sumber.zip"
	f, e := os.Create(src)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create("lapis/salinan/isi")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write([]byte("tetap")); e != nil || z.Close() != nil || f.Close() != nil {
		t.Fatal("arsip")
	}
	stage := root + "/.restore-lab"
	if os.Mkdir(stage, 0700) != nil {
		t.Fatal("stage")
	}
	file := dir + "/job-backup-lab"
	j := &backupTask{restoring: true, file: file, started: time.Now().Unix(), volume: stamp(home)}
	if !j.phase("Ekstraksi", false) || !unpackEntries(src, stage, j, false) {
		t.Fatal("ekstraksi")
	}
	m.reconcile()
	m.reconcile()
	var row obj
	if !readJSON(file, &row) || row["state"] != "interrupted" || row["cancelable"] != false || row["kind"] != "restore" {
		t.Fatal(row)
	}
	if _, e = os.Stat(root + "/lapis"); !os.IsNotExist(e) {
		t.Fatal("publikasi otomatis")
	}
	if b, e := os.ReadFile(stage + "/lapis/salinan/isi"); e != nil || string(b) != "tetap" {
		t.Fatal("tempat pemulihan")
	}
	if !syncFolders(stage, nil) {
		t.Fatal("sinkronisasi")
	}
	if os.Symlink(root, stage+"/tautan") != nil || syncFolders(stage, nil) {
		t.Fatal("tautan")
	}
	m.backupJobs.Store("backup-lab", j)
	r := httptest.NewRecorder()
	m.fleet(r, func() *http.Request {
		q := httptest.NewRequest("POST", "/_core/jobs/backup-lab/cancel", nil)
		q.SetPathValue("id", "backup-lab")
		return q
	}())
	if r.Code != 202 || j.phase("Terbitkan", true) || publishCopyJob(src, root+"/baru.zip", j) || unpackEntries(src, root, j, false) {
		t.Fatal("pembatalan")
	}
	if _, e := os.Stat(root + "/baru.zip"); !os.IsNotExist(e) {
		t.Fatal("arsip parsial")
	}
}
