package httpapi

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestNFS36(t *testing.T) {
	path := os.Getenv("HL_TEST_EMPTY_NAS")
	if path == "" {
		t.Skip()
	}
	state, home := t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("HOME")
	}
	if RegisterNAS(state, home, "bad="+home) == nil {
		t.Fatal("local")
	}
	if e := RegisterNAS(state, home, "vault="+path); e != nil {
		t.Fatal(e)
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	x := target{ID: "vtest", Name: "NAS", Enabled: true, Volume: "vault"}
	d := m.targetDir(x, true)
	if d == "" || atomicWrite(state+"/targets", []target{x}) != nil {
		t.Fatal("dir")
	}
	base := m.folder("database/SQLite")
	db, e := sqlite(base+"/notes.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(k INTEGER);INSERT INTO sample VALUES(36)"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	name := m.archive("notes")
	copy := filepath.Join(d, name+".db")
	if name == "" || len(m.missingCopies(name)) != 0 || len(m.copies(nil)) != 1 || !validDB(copy) || !copyDB(copy, base+"/restored.db") {
		t.Fatal("backup", name, m.copies(nil))
	}
	db, _ = sqlite(base+"/restored.db", false)
	defer db.Close()
	var n int
	if db.QueryRow("SELECT k FROM sample").Scan(&n) != nil || n != 36 {
		t.Fatal("restore")
	}
	files := m.folder("Files")
	if os.WriteFile(files+"/sample", []byte("37"), 0600) != nil {
		t.Fatal("files")
	}
	b, failed, ok := m.pack("files:all", "")
	archive := m.bundlePath(b, x.ID)
	dir := t.TempDir()
	if !ok || len(failed) > 0 || digest(archive) != b.Hash || !unpack(archive, dir) {
		t.Fatal("ZIP", failed)
	}
	data, e := os.ReadFile(dir + "/sample")
	if e != nil || string(data) != "37" {
		t.Fatal("ZIP restore")
	}
	t.Log(m.volumes(), n)
}
func TestSMBInterrupt40(t *testing.T) {
	mount := os.Getenv("HL_TEST_EMPTY_NAS")
	if mount == "" || medium(mount) != "SMB" {
		t.Skip()
	}
	if os.Getenv("HL_TEST_CHILD40") == "1" {
		root := os.Getenv("HL_TEST_DIR40")
		m := (&auth{dir: root + "/state"}).modules(http.NewServeMux(), "localhost", root+"/home")
		m.operation("Salinan SMB", "test", func() bool { return publishCopy(root+"/pending", mount+"/partial.zip") })
		return
	}
	root := t.TempDir()
	home, state := root+"/home", root+"/state"
	if os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil {
		t.Fatal("state")
	}
	dir, e := os.MkdirTemp(mount, "lab40-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	if os.WriteFile(root+"/old", []byte("v40"), 0600) != nil || !publishCopy(root+"/old", dir+"/prior.zip") {
		t.Fatal("prior")
	}
	f, e := os.Create(root + "/pending")
	if e != nil {
		t.Fatal(e)
	}
	if f.Truncate(32<<20) != nil || f.Close() != nil {
		t.Fatal("source")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run", "^TestSMBInterrupt40$")
	cmd.Env = append(os.Environ(), "HL_TEST_CHILD40=1", "HL_TEST_DIR40="+root, "HL_TEST_EMPTY_NAS="+dir)
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	stopped := false
	for until := time.Now().Add(45 * time.Second); time.Now().Before(until); {
		matches, _ := filepath.Glob(dir + "/.part-*")
		if len(matches) == 1 {
			st, e := os.Stat(matches[0])
			if e == nil && st.Size() > 0 && st.Size() < 32<<20 {
				stopped = cmd.Process.Kill() == nil
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !stopped {
		cmd.Process.Kill()
	}
	err := cmd.Wait()
	if !stopped || err == nil {
		t.Fatal("interruption not observed")
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	m.reconcile()
	files, _ := filepath.Glob(state + "/job-*")
	var job obj
	if len(files) != 1 || !readJSON(files[0], &job) || job["state"] != "interrupted" {
		t.Fatal("journal")
	}
	if _, e = os.Stat(dir + "/partial.zip"); !os.IsNotExist(e) {
		t.Fatal("published incomplete file")
	}
	data, e := os.ReadFile(dir + "/prior.zip")
	if e != nil || string(data) != "v40" {
		t.Fatal("prior lost")
	}
	t.Log("interrupted transfer, prior intact")
}
