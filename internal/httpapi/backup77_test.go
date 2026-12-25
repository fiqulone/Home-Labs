package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func fillLeave77(t *testing.T, path string, leave int64) {
	t.Helper()
	var st unix.Statfs_t
	if unix.Statfs(filepath.Dir(path), &st) != nil {
		t.Fatal("statfs")
	}
	avail := int64(st.Bavail) * int64(st.Bsize)
	if avail <= leave || os.WriteFile(path, bytes.Repeat([]byte{77}, int(avail-leave)), 0600) != nil {
		t.Fatal("pengisi", avail, leave)
	}
}

func TestRetentionEqualModTime77(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	srcDir := m.folder("database/SQLite")
	db, e := sqlite(srcDir+"/catatan.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT);INSERT INTO t VALUES('baru77')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	backupDir := m.folder("backup/database")
	plan := schedule{ID: "jadwal77", Name: "catatan", Retention: 2}
	stamp := time.Date(2026, 1, 4, 2, 0, 0, 0, time.UTC)
	names := []string{"catatan-20260101-020000-aaaaaa", "catatan-20260102-020000-aaaaaa", "catatan-20260103-020000-aaaaaa"}
	for _, name := range names {
		path := backupDir + "/" + name + ".db"
		if !copyDB(srcDir+"/catatan.db", path) || atomicWrite(path+".json", digest(path)) != nil || atomicWrite(path+".source", "catatan") != nil || atomicWrite(path+".schedule", plan.ID) != nil || os.Chtimes(path, stamp, stamp) != nil {
			t.Fatal("persiapan", name)
		}
	}
	if !m.scheduled(plan) {
		t.Fatal("jadwal gagal")
	}
	if regular(backupDir+"/"+names[0]+".db") || regular(backupDir+"/"+names[1]+".db") || !validDB(backupDir+"/"+names[2]+".db") {
		t.Fatal("retensi mtime sama menghapus versi nama terbaru")
	}
}

func TestArchiveMetadataFullNoOrphan77(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if unix.Mount("tmpfs", home, "tmpfs", 0, "size=4194304,nr_inodes=1024,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(home, 0)
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	srcDir := m.folder("database/SQLite")
	backupDir := m.folder("backup/database")
	db, e := sqlite(srcDir+"/catatan.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT);INSERT INTO t VALUES('baik77')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	for i := 0; ; i++ {
		var fs unix.Statfs_t
		if unix.Statfs(home, &fs) != nil {
			t.Fatal("statfs")
		}
		if fs.Ffree <= 2 {
			break
		}
		if os.WriteFile(fmt.Sprintf("%s/filler77-%d", home, i), nil, 0600) != nil {
			t.Fatal("pengisi inode", i)
		}
	}
	if name := m.archive("catatan"); name != "" {
		t.Fatal("arsip diterima tanpa ruang sidecar", name)
	}
	entries, e := os.ReadDir(backupDir)
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".db") {
			t.Fatal("arsip yatim tanpa sidecar tertinggal", entry.Name())
		}
	}
	fillers, _ := filepath.Glob(home + "/filler77-*")
	for _, filler := range fillers {
		if os.Remove(filler) != nil {
			t.Fatal("hapus pengisi")
		}
	}
	name := m.archive("catatan")
	if name == "" || !validDB(backupDir+"/"+name+".db") || !regular(backupDir+"/"+name+".db.json") || !regular(backupDir+"/"+name+".db.source") {
		t.Fatal("retry sesudah ruang bebas gagal", name)
	}
}

func TestPackMetadataFullNoOrphan77(t *testing.T) {
	home, stateMount := t.TempDir(), t.TempDir()
	mount61b(t, stateMount, "1048576")
	state := stateMount + "/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc77", []byte("baik77"), 0600) != nil {
		t.Fatal("sumber berkas")
	}
	bundleDir := m.folder("backup/files")
	fillLeave77(t, stateMount+"/filler77", 4096)
	if _, _, ok := m.pack("files:all", ""); ok {
		t.Fatal("bundle diterima tanpa ruang metadata")
	}
	entries, e := os.ReadDir(bundleDir)
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".zip") {
			t.Fatal("bundle yatim tanpa metadata tertinggal", entry.Name())
		}
	}
	if os.Remove(stateMount+"/filler77") != nil {
		t.Fatal("hapus pengisi")
	}
	b, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 || digest(m.bundlePath(b, "")) != b.Hash {
		t.Fatal("retry sesudah ruang bebas gagal", failed)
	}
}
