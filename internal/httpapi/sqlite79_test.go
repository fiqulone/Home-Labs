package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSQLiteGeneratedVirtual79(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	path := dir + "/campuran.db"
	db, e := sqlite(path, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(a INTEGER,b INTEGER GENERATED ALWAYS AS (a+1) STORED,c TEXT GENERATED ALWAYS AS ('gen'||a) VIRTUAL);INSERT INTO t(a) VALUES(41);CREATE VIRTUAL TABLE ft USING fts5(x);INSERT INTO ft VALUES('halo79');CREATE VIEW v AS SELECT a FROM t"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	preview := func(query string) (int, string) {
		t.Helper()
		ro, e := sqlite(path, false)
		if e != nil {
			t.Fatal(e)
		}
		defer ro.Close()
		w := httptest.NewRecorder()
		previewTable(w, httptest.NewRequest("GET", "/?"+query, nil), ro)
		return w.Code, w.Body.String()
	}
	if code, body := preview("table=t"); code != 200 || !strings.Contains(body, `"columns":["a","b","c"]`) || !strings.Contains(body, `"42"`) || !strings.Contains(body, "gen41") {
		t.Fatal("kolom generated hilang dari pratinjau", code, body)
	}
	if code, body := preview("table=t&q=gen41&sort=b&dir=desc"); code != 200 || !strings.Contains(body, "gen41") {
		t.Fatal("cari atau urut kolom generated", code, body)
	}
	if code, body := preview("table=ft"); code != 200 || !strings.Contains(body, `"columns":["x"]`) || !strings.Contains(body, "halo79") || strings.Contains(body, "rank") {
		t.Fatal("tabel virtual tidak terpratinjau bersih", code, body)
	}
	for _, table := range []string{"ft_data", "v"} {
		if code, body := preview("table=" + table); code != 404 {
			t.Fatal("shadow atau view ikut terpratinjau", table, code, body)
		}
	}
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
	raw, e := os.ReadFile(path)
	if e != nil || os.WriteFile(dbdir+"/campuran.db", raw, 0600) != nil {
		t.Fatal("salin database", e)
	}
	req := httptest.NewRequest("GET", "/_core/databases/sqlite/files/campuran", nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "local-test"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ft"`) || !strings.Contains(w.Body.String(), `"t"`) || strings.Contains(w.Body.String(), "ft_data") || strings.Contains(w.Body.String(), `"v"`) {
		t.Fatal("daftar tabel virtual atau shadow salah", w.Code, w.Body.String())
	}
}
