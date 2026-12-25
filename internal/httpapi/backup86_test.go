package httpapi

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestScheduledArchiveMarkerFullNoOrphan86(t *testing.T) {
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
	db, e := sqlite(srcDir+"/catatan86.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT);INSERT INTO t VALUES('baik86')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	for i := 0; ; i++ {
		var fs unix.Statfs_t
		if unix.Statfs(home, &fs) != nil {
			t.Fatal("statfs")
		}
		if fs.Ffree <= 3 {
			break
		}
		if os.WriteFile(fmt.Sprintf("%s/filler86-%d", home, i), nil, 0600) != nil {
			t.Fatal("pengisi inode", i)
		}
	}
	plan := schedule{ID: "jadwal86", Name: "catatan86", Retention: 1}
	if m.scheduled(plan) {
		t.Fatal("jadwal diterima tanpa ruang penanda .schedule")
	}
	entries, e := os.ReadDir(backupDir)
	if e != nil {
		t.Fatal(e)
	}
	if len(entries) != 0 {
		t.Fatal("arsip terjadwal yatim tanpa penanda tertinggal", entries)
	}
	fillers, _ := filepath.Glob(home + "/filler86-*")
	for _, filler := range fillers {
		if os.Remove(filler) != nil {
			t.Fatal("hapus pengisi")
		}
	}
	if !m.scheduled(plan) {
		t.Fatal("retry sesudah ruang bebas gagal")
	}
	entries, e = os.ReadDir(backupDir)
	if e != nil {
		t.Fatal(e)
	}
	names := []string{}
	for _, entry := range entries {
		if name, found := strings.CutSuffix(entry.Name(), ".db"); found {
			names = append(names, name)
		}
	}
	if len(names) != 1 {
		t.Fatal("jumlah arsip retry", names, entries)
	}
	base := backupDir + "/" + names[0] + ".db"
	var marker, sum string
	if !validDB(base) || !readJSON(base+".schedule", &marker) || marker != plan.ID || !readJSON(base+".json", &sum) || digest(base) != sum {
		t.Fatal("arsip retry tanpa penanda jadwal yang sah", names[0], marker)
	}
}
