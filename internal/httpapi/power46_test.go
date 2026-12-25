package httpapi

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCutArchive46(t *testing.T) {
	base := os.Getenv("HL_TEST_CUT46")
	step := os.Getenv("HL_TEST_PHASE46")
	if base == "" {
		t.Skip("VM terisolasi")
	}
	if step != "backup" && step != "extract" && step != "sync" {
		t.Fatal("fase")
	}
	root := filepath.Join(base, step)
	state, home := root+"/state", root+"/home"
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	jobFile := state + "/job-backup-46"
	if os.Getenv("HL_TEST_REBOOT46") == "1" {
		if !m.ready() {
			t.Fatal("volume")
		}
		m.reconcile()
		var row obj
		if !readJSON(jobFile, &row) || row["state"] != "interrupted" || row["cancelable"] != false {
			t.Fatal(row)
		}
		b := m.bundles()
		if len(b) != 1 || digest(m.bundlePath(b[0], "")) != b[0].Hash || !unpack(m.bundlePath(b[0], ""), "") {
			t.Fatal("cadangan sebelumnya")
		}
		if _, e := os.Stat(home + "/Files/hasil"); !os.IsNotExist(e) {
			t.Fatal("hasil tidak boleh terbit")
		}
		if v, e := os.ReadFile(home + "/Files/asli"); e != nil || string(v) != "tetap" {
			t.Fatal("isi asli")
		}
		return
	}
	if os.Mkdir(root, 0700) != nil || os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/asli", []byte("tetap"), 0600) != nil {
		t.Fatal("siapkan volume baru")
	}
	file, err := os.Open(home + "/Files/asli")
	if err != nil || file.Sync() != nil || file.Close() != nil {
		t.Fatal("sinkronisasi isi awal")
	}
	add := func() {
		f, e := os.Create(home + "/Files/besar")
		if e != nil || f.Truncate(32<<20) != nil || f.Sync() != nil || f.Close() != nil {
			t.Fatal("berkas")
		}
	}
	if step != "backup" {
		add()
	}
	b, _, ok := m.pack("files:all", "")
	if !ok {
		t.Fatal("arsip")
	}
	if step == "backup" {
		add()
	}
	if syncDir(home+"/Files") != nil || syncDir(home) != nil || syncDir(root) != nil || syncDir(base) != nil {
		t.Fatal("sinkronisasi awal")
	}
	job := &backupTask{file: jobFile, volume: stamp(home), started: time.Now().Unix(), restoring: step != "backup"}
	if !job.phase(step, false) {
		t.Fatal("jurnal")
	}
	cut := func() { fmt.Println("PUTUS46", step); time.Sleep(2 * time.Minute); t.Fatal("VM belum dihentikan") }
	stage := m.folder("restore") + "/.restore-46"
	if os.Mkdir(stage, 0700) != nil {
		t.Fatal("folder")
	}
	done := make(chan bool, 1)
	if step == "backup" {
		go func() { _, _, ok := m.packJob("files:all", "", job); done <- ok }()
	} else {
		go func() { done <- unpackEntries(m.bundlePath(b, ""), stage, job, false) }()
	}
	for {
		select {
		case ok := <-done:
			if step == "sync" && ok {
				cut()
			}
			t.Fatal("fase terlewat", step, ok)
		case <-time.After(5 * time.Millisecond):
			if step == "backup" {
				if matches, _ := filepath.Glob(home + "/backup/files/.pack-*"); len(matches) > 0 {
					cut()
				}
			} else if st, e := os.Stat(stage + "/besar"); step == "extract" && e == nil && st.Size() > 0 && st.Size() < 32<<20 {
				cut()
			}
		}
	}
}
