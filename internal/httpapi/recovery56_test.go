package httpapi

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestHomeMountDetach56(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if unix.Mount("tmpfs", home, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	mounted := true
	defer func() {
		if mounted {
			unix.Unmount(home, 0)
		}
	}()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	m := &module{home: home, auth: &auth{dir: state}}
	if !m.ready() || m.folder("data") == "" {
		t.Fatal("ready")
	}
	if unix.Unmount(home, 0) != nil {
		t.Fatal("unmount")
	}
	mounted = false
	if m.ready() || m.storageState() != "Menunggu penyimpanan" || m.folder("data") != "" {
		t.Fatal("detached accepted", m.storageState())
	}
	if _, e := os.Lstat(home + "/data"); !os.IsNotExist(e) {
		t.Fatal("underlying directory polluted")
	}
	if unix.Mount("tmpfs", home, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Fatal("remount")
	}
	mounted = true
	if m.ready() || m.storageState() != "Menunggu penyimpanan" {
		t.Fatal("empty remount accepted", m.storageState())
	}
	key, e := os.ReadFile(state + "/volume")
	if e != nil || os.WriteFile(home+"/.homelabs-volume", key, 0600) != nil {
		t.Fatal("forge marker")
	}
	if m.ready() {
		t.Fatal("forged marker on different filesystem accepted")
	}
}

func TestVolumeMountDetach56(t *testing.T) {
	home, state, root := t.TempDir(), t.TempDir()+"/state", t.TempDir()
	if unix.Mount("tmpfs", root, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	mounted := true
	defer func() {
		if mounted {
			unix.Unmount(root, 0)
		}
	}()
	if Init(state) != nil || Register(state, home) != nil || RegisterVolume(state, home, "nas="+root) != nil {
		t.Fatal("register volume")
	}
	m := &module{home: home, auth: &auth{dir: state}}
	if m.targetDir(target{ID: "copy", Volume: "nas"}, true) == "" {
		t.Fatal("target ready")
	}
	if unix.Unmount(root, 0) != nil {
		t.Fatal("unmount")
	}
	mounted = false
	if m.targetDir(target{ID: "copy", Volume: "nas"}, true) != "" {
		t.Fatal("detached target accepted")
	}
	if _, e := os.Lstat(root + "/HomeLabsBackup"); !os.IsNotExist(e) {
		t.Fatal("underlying directory polluted")
	}
	status := ""
	for _, row := range m.volumes() {
		if row["id"] == "nas" {
			status = row["status"].(string)
		}
	}
	if status != "Menunggu penyimpanan" {
		t.Fatal("status", status)
	}
	if unix.Mount("tmpfs", root, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Fatal("remount")
	}
	mounted = true
	if os.MkdirAll(root+"/HomeLabsBackup", 0700) != nil || os.WriteFile(root+"/HomeLabsBackup/.volume", []byte(`"forged"`), 0600) != nil {
		t.Fatal("forge")
	}
	if m.targetDir(target{ID: "copy", Volume: "nas"}, true) != "" {
		t.Fatal("forged volume accepted")
	}
}

func TestSystemdUnit56(t *testing.T) {
	for _, path := range []string{"../../tools/homelabs.service", "../../tools/install.py"} {
		b, e := os.ReadFile(path)
		if e != nil || !strings.Contains(string(b), "After=network.target docker.service") || !strings.Contains(string(b), "TimeoutStopSec=30s") || !strings.Contains(string(b), "Restart=on-failure") {
			t.Fatal(path, e)
		}
	}
}

func TestSQLiteForeignKey56(t *testing.T) {
	path := t.TempDir() + "/fk.db"
	db, e := sqlite(path, true)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec("PRAGMA foreign_keys=OFF;CREATE TABLE parent(id INTEGER PRIMARY KEY);CREATE TABLE child(id INTEGER PRIMARY KEY,p INTEGER REFERENCES parent(id));INSERT INTO child VALUES(1,99)")
	db.Close()
	if e != nil || validDB(path) {
		t.Fatal("foreign key violation accepted", e)
	}
}

func TestSQLiteMarkCleanup56(t *testing.T) {
	path := t.TempDir() + "/orphan.db"
	if os.WriteFile(path, []byte("x"), 0600) != nil || os.Mkdir(path+".owned", 0700) != nil {
		t.Fatal("setup")
	}
	if markOrCleanSQLite(path) {
		t.Fatal("mark accepted")
	}
	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		t.Fatal("orphan remains")
	}
}
