package httpapi

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSQLitePreviewForeignKey71(t *testing.T) {
	dir := t.TempDir()
	orphan := dir + "/yatim.db"
	db, e := sqlite(orphan, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("PRAGMA foreign_keys=OFF;CREATE TABLE parent(id INTEGER PRIMARY KEY);CREATE TABLE t(id INTEGER PRIMARY KEY,p INTEGER REFERENCES parent(id),v TEXT);INSERT INTO t VALUES(1,999,'yatim71')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if validDB(orphan) {
		t.Fatal("validDB meloloskan foreign key yatim")
	}
	if code, body := previewSQLite67(t, orphan); code != 422 || strings.Contains(body, "yatim71") {
		t.Fatal("preview menyajikan foreign key yatim", code, body)
	}
	dst := dir + "/yatim-salinan.db"
	if copyDB(orphan, dst) {
		t.Fatal("salinan foreign key yatim terbit")
	}
	if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		t.Fatal("berkas salinan yatim tertinggal", e)
	}
	healthy := dir + "/sehat.db"
	db, e = sqlite(healthy, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE parent(id INTEGER PRIMARY KEY);CREATE TABLE t(id INTEGER PRIMARY KEY,p INTEGER REFERENCES parent(id),v TEXT);INSERT INTO parent VALUES(999);INSERT INTO t VALUES(1,999,'sehat71')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if !validDB(healthy) {
		t.Fatal("validDB menolak foreign key sehat")
	}
	if code, body := previewSQLite67(t, healthy); code != 200 || !strings.Contains(body, "sehat71") {
		t.Fatal("preview foreign key sehat", code, body)
	}
	if !copyDB(healthy, dir+"/sehat-salinan.db") {
		t.Fatal("salinan foreign key sehat gagal")
	}
}

func TestSQLitePreviewIndexCell71(t *testing.T) {
	dir := t.TempDir()
	origPath := dir + "/asli.db"
	db, e := sqlite(origPath, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(id INTEGER PRIMARY KEY,v TEXT UNIQUE)"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 50; i++ {
		if _, e = db.Exec("INSERT INTO t VALUES(?,?)", i, fmt.Sprintf("nilai-%04d-unik71", i)); e != nil {
			t.Fatal(e)
		}
	}
	db.Close()
	orig, e := os.ReadFile(origPath)
	if e != nil {
		t.Fatal(e)
	}
	if code, body := previewSQLite67(t, origPath); code != 200 || !strings.Contains(body, "nilai-0000-unik71") {
		t.Fatal("preview indeks sehat", code, body)
	}
	corrupt := append([]byte{}, orig...)
	at := bytes.Index(corrupt, []byte("nilai-0010-unik71"))
	if at < 0 {
		t.Fatal("sel indeks tidak ditemukan")
	}
	corrupt[at+6] = '9'
	path := dir + "/rusak.db"
	if os.WriteFile(path, corrupt, 0600) != nil {
		t.Fatal("tulis korupsi sel")
	}
	if validDB(path) {
		t.Fatal("validDB meloloskan korupsi sel terindeks")
	}
	if code, body := previewSQLite67(t, path); code != 422 || strings.Contains(body, "nilai-") {
		t.Fatal("preview menyajikan korupsi sel terindeks", code, body)
	}
	dst := dir + "/rusak-salinan.db"
	if copyDB(path, dst) {
		t.Fatal("salinan korupsi sel terindeks terbit")
	}
	if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		t.Fatal("berkas salinan rusak tertinggal", e)
	}
}

func TestSQLitePreviewEmpty71(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	mux := http.NewServeMux()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	if e := Register(dir, home); e != nil {
		t.Fatal(e)
	}
	a := auth{dir: dir}
	a.modules(mux, "localhost", home)
	dbdir := home + "/database/SQLite"
	if os.MkdirAll(dbdir, 0700) != nil {
		t.Fatal("siapkan folder SQLite")
	}
	if os.WriteFile(dbdir+"/kosong.db", nil, 0600) != nil {
		t.Fatal("tulis berkas kosong")
	}
	healthy, e := sqlite(dbdir+"/sehat.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = healthy.Exec("CREATE TABLE t(v TEXT);INSERT INTO t VALUES('sehat71')"); e != nil {
		t.Fatal(e)
	}
	healthy.Close()
	call := func(path string) (int, string) {
		req := httptest.NewRequest("GET", "/_core/"+path, nil)
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "local-test"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, body := call("databases/sqlite/files/kosong"); code != 422 {
		t.Fatal("daftar tabel berkas kosong", code, body)
	}
	if code, body := call("databases/sqlite/files/kosong?table=t"); code != 422 {
		t.Fatal("preview berkas kosong", code, body)
	}
	if code, body := call("databases/sqlite/files/sehat"); code != 200 || !strings.Contains(body, "\"t\"") {
		t.Fatal("daftar tabel sehat", code, body)
	}
	if code, body := call("databases/sqlite/files/sehat?table=t"); code != 200 || !strings.Contains(body, "sehat71") {
		t.Fatal("preview sehat", code, body)
	}
}
