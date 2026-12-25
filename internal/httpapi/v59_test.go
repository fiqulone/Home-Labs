package httpapi

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSQLiteDSN59(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a?mode=rwc#b%c d")
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("folder")
	}
	path := filepath.Join(dir, "data?x=1#y%20.db")
	db, e := sqlite(path, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT); INSERT INTO t VALUES('utuh')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if !validDB(path) {
		t.Fatal("validDB jalur khusus")
	}
	ro, e := sqlite(path, false)
	if e != nil {
		t.Fatal(e)
	}
	defer ro.Close()
	var v string
	if ro.QueryRow("SELECT v FROM t").Scan(&v) != nil || v != "utuh" {
		t.Fatal("baca jalur khusus", v)
	}
	if _, e := os.Lstat(filepath.Join(filepath.Dir(dir), "a")); !os.IsNotExist(e) {
		t.Fatal("berkas liar dari DSN terpotong", e)
	}
	dst := filepath.Join(dir, "salinan?2.db")
	if !copyDB(path, dst) || !validDB(dst) {
		t.Fatal("salin jalur khusus")
	}
}

func TestPowerActivity59(t *testing.T) {
	dir := t.TempDir()
	m := &module{auth: &auth{dir: dir}}
	if m.powerRecord("reboot", "hl-test", func() error { return nil }) != nil {
		t.Fatal("reboot")
	}
	if m.powerRecord("poweroff", "hl-test", func() error { return errors.New("ditolak") }) == nil {
		t.Fatal("poweroff gagal harus error")
	}
	rows := []obj{}
	if !readJSON(dir+"/activities", &rows) || len(rows) != 2 {
		t.Fatal("aktivitas", rows)
	}
	want := []string{"Permintaan daya ditolak host", "Permintaan mulai ulang server"}
	for i, action := range want {
		if rows[i]["action"] != action || rows[i]["name"] != "hl-test" {
			t.Fatal(i, rows[i])
		}
	}
}
