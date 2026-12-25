package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCopyTempSweep82(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	old := time.Now().Add(-48 * time.Hour)
	write := func(path string, at time.Time) {
		t.Helper()
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, []byte("residu82"), 0600) != nil || os.Chtimes(path, at, at) != nil {
			t.Fatal("persiapan", path)
		}
	}
	gone := []string{
		dir + "/export-ABCDEFGHIJKLMNOPQRSTUVWXYZ-QRSTUVWXYZABCDEFGHIJKLMNOP",
		home + "/backup/database/catatan-20260101-020000-aaaaaa.db-ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		home + "/database/SQLite/pulih82.db-234567ABCDEFGHIJKLMNOPQRST",
		home + "/database/SQLite/pulih82.db.owned-ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	}
	kept := []string{
		home + "/backup/database/keep82.db",
		home + "/backup/database/keep82.db-pendek",
		home + "/database/SQLite/keep82.db",
		dir + "/export-ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	}
	for _, path := range gone {
		write(path, old)
	}
	for _, path := range kept {
		write(path, old)
	}
	fresh := home + "/backup/database/fresh82.db-ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	write(fresh, time.Now())
	m.sweepKnownTemp()
	for _, path := range gone {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("residu salinan tertinggal", path, e)
		}
	}
	for _, path := range append(kept, fresh) {
		if !regular(path) {
			t.Fatal("berkas sah terhapus", path)
		}
	}
}
