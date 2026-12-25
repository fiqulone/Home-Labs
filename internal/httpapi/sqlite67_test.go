package httpapi

import (
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func seedSQLite67(t *testing.T, path, journal string) {
	t.Helper()
	db, e := sqlite(path, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("PRAGMA journal_mode=" + journal); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT); INSERT INTO t VALUES('halo67')"); e != nil {
		t.Fatal(e)
	}
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	os.Remove(path + "-shm")
	os.Remove(path + "-wal")
}

func previewSQLite67(t *testing.T, path string) (int, string) {
	t.Helper()
	db, e := sqlite(path, false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	w := httptest.NewRecorder()
	previewTable(w, httptest.NewRequest("GET", "/?table=t", nil), db)
	return w.Code, w.Body.String()
}

func TestSQLiteReadOnlyWAL67(t *testing.T) {
	mnt := t.TempDir() + "/mnt"
	if os.Mkdir(mnt, 0700) != nil {
		t.Fatal("siapkan")
	}
	if e := unix.Mount("tmpfs", mnt, "tmpfs", 0, "size=16m"); e != nil {
		t.Skip("mount tidak diizinkan:", e)
	}
	defer unix.Unmount(mnt, 0)
	path := mnt + "/wal.db"
	seedSQLite67(t, path, "WAL")
	if e := unix.Mount("", mnt, "", unix.MS_REMOUNT|unix.MS_RDONLY, ""); e != nil {
		t.Fatal("remount read-only", e)
	}
	if !validDB(path) {
		t.Fatal("WAL bersih di filesystem read-only ditolak")
	}
	if code, body := previewSQLite67(t, path); code != 200 || !strings.Contains(body, "halo67") {
		t.Fatal("preview WAL read-only", code, body)
	}
	for _, suffix := range []string{"-shm", "-wal", "-journal"} {
		if _, e := os.Lstat(path + suffix); !os.IsNotExist(e) {
			t.Fatal("preview membuat sidecar", suffix, e)
		}
	}
}

func TestSQLitePreviewNoSidecar67(t *testing.T) {
	path := t.TempDir() + "/wal.db"
	seedSQLite67(t, path, "WAL")
	if code, body := previewSQLite67(t, path); code != 200 || !strings.Contains(body, "halo67") {
		t.Fatal("preview WAL", code, body)
	}
	if !validDB(path) {
		t.Fatal("validDB WAL bersih")
	}
	for _, suffix := range []string{"-shm", "-wal", "-journal"} {
		if _, e := os.Lstat(path + suffix); !os.IsNotExist(e) {
			t.Fatal("editor read-only menulis sidecar", suffix, e)
		}
	}
	db, e := sqlite(path, false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec("INSERT INTO t VALUES('tulis')"); e == nil {
		t.Fatal("koneksi editor bisa menulis")
	}
	w := httptest.NewRecorder()
	previewTable(w, httptest.NewRequest("GET", "/?table=t%22%3B+DROP+TABLE+t%3B--", nil), db)
	if w.Code != 404 {
		t.Fatal("injeksi nama tabel", w.Code, w.Body.String())
	}
	var v string
	if db.QueryRow("SELECT v FROM t").Scan(&v) != nil || v != "halo67" {
		t.Fatal("tabel rusak sesudah injeksi", v)
	}
}

func TestSQLiteHotWAL67(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/hot.db"
	db, e := sqlite(path, true)
	if e != nil {
		t.Fatal(e)
	}
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("CREATE TABLE t(v TEXT); INSERT INTO t VALUES('awal')")
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	if _, e = db.Exec("INSERT INTO t VALUES('di-wal')"); e != nil {
		t.Fatal(e)
	}
	if !hotSidecar(path) {
		t.Fatal("WAL panas tidak terdeteksi")
	}
	if code, body := previewSQLite67(t, path); code != 200 || !strings.Contains(body, "di-wal") {
		t.Fatal("preview mengabaikan WAL panas", code, body)
	}
	dst := dir + "/salinan.db"
	if !copyDB(path, dst) {
		t.Fatal("salin WAL panas")
	}
	if code, body := previewSQLite67(t, dst); code != 200 || !strings.Contains(body, "di-wal") {
		t.Fatal("salinan kehilangan isi WAL", code, body)
	}
	db.Close()
}

func TestSQLiteHotWALReadOnlyFS67(t *testing.T) {
	src := t.TempDir() + "/hot.db"
	db, e := sqlite(src, true)
	if e != nil {
		t.Fatal(e)
	}
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("CREATE TABLE t(v TEXT); INSERT INTO t VALUES('awal')")
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	db.Exec("INSERT INTO t VALUES('di-wal')")
	main, e := os.ReadFile(src)
	if e != nil {
		t.Fatal(e)
	}
	wal, e := os.ReadFile(src + "-wal")
	if e != nil || len(wal) == 0 {
		t.Fatal("baca WAL panas", e, len(wal))
	}
	db.Close()
	mnt := t.TempDir() + "/mnt"
	if os.Mkdir(mnt, 0700) != nil {
		t.Fatal("siapkan")
	}
	if e := unix.Mount("tmpfs", mnt, "tmpfs", 0, "size=16m"); e != nil {
		t.Skip("mount tidak diizinkan:", e)
	}
	defer unix.Unmount(mnt, 0)
	path := mnt + "/hot.db"
	if os.WriteFile(path, main, 0600) != nil || os.WriteFile(path+"-wal", wal, 0600) != nil {
		t.Fatal("salin ke tmpfs")
	}
	if e := unix.Mount("", mnt, "", unix.MS_REMOUNT|unix.MS_RDONLY, ""); e != nil {
		t.Fatal("remount read-only", e)
	}
	if validDB(path) {
		t.Fatal("WAL panas tanpa shm di fs read-only dinyatakan valid")
	}
	if code, body := previewSQLite67(t, path); code == 200 || strings.Contains(body, "di-wal") {
		t.Fatal("preview menyajikan data basi tanpa WAL", code, body)
	}
}

func TestSQLiteCorruptPreview67(t *testing.T) {
	dir := t.TempDir()
	origPath := dir + "/orig.db"
	db, e := sqlite(origPath, true)
	if e != nil {
		t.Fatal(e)
	}
	db.Exec("PRAGMA page_size=512")
	db.Exec("CREATE TABLE t(id INTEGER PRIMARY KEY, v TEXT)")
	for i := 0; i < 200; i++ {
		db.Exec("INSERT INTO t(v) VALUES(?)", fmt.Sprintf("baris-%04d-%s", i, strings.Repeat("x", 40)))
	}
	db.Close()
	orig, e := os.ReadFile(origPath)
	if e != nil {
		t.Fatal(e)
	}
	variants := map[string]func([]byte) []byte{
		"truncate": func(b []byte) []byte { return b[:len(b)/2] },
		"zero-page": func(b []byte) []byte {
			for i := 512; i < 1024; i++ {
				b[i] = 0
			}
			return b
		},
		"freelist": func(b []byte) []byte { b[35] = 99; return b },
		"schema": func(b []byte) []byte {
			for i := 100; i < 512; i++ {
				b[i] = 0
			}
			return b
		},
	}
	for name, corrupt := range variants {
		path := dir + "/" + name + ".db"
		if os.WriteFile(path, corrupt(append([]byte{}, orig...)), 0600) != nil {
			t.Fatal(name)
		}
		if validDB(path) {
			t.Fatal(name, "validDB meloloskan korupsi")
		}
		if code, body := previewSQLite67(t, path); code != 422 || strings.Contains(body, "baris-") {
			t.Fatal(name, "preview menyajikan database rusak", code, body)
		}
		dst := dir + "/" + name + "-salinan.db"
		if copyDB(path, dst) {
			t.Fatal(name, "salinan database rusak terbit")
		}
		if _, e := os.Lstat(dst); !os.IsNotExist(e) {
			t.Fatal(name, "berkas salinan rusak tertinggal", e)
		}
	}
	if code, body := previewSQLite67(t, origPath); code != 200 || !strings.Contains(body, "baris-0000") {
		t.Fatal("preview database sehat", code, body)
	}
}
