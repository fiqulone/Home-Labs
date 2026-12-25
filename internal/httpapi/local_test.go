package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	dir := t.TempDir()
	home := t.TempDir()
	mux := http.NewServeMux()
	os.WriteFile(dir+"/account", []byte("pending"), 0600)
	if e := Register(dir, home); e != nil {
		t.Fatal(e)
	}
	a := auth{dir: dir}
	m := a.modules(mux, "localhost", home)
	call := func(method, path, body string, status int) obj {
		req := httptest.NewRequest(method, "/_core/"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "local-test"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got %d %s", path, w.Code, w.Body.String())
		}
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	base := "databases/sqlite/files"
	call("POST", base, `{"name":"data"}`, 200)
	call("POST", base, `{"name":"data"}`, 409)
	db, e := sqlite(home+"/database/SQLite/data.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE notes(title TEXT);INSERT INTO notes VALUES ('Halo')"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	call("GET", base+"/data", "", 200)
	plan := call("POST", "backups/validate", `{"sourceId":"data"}`, 200)["planId"].(string)
	id := call("POST", "backups", `{"sourceId":"data","planId":"`+plan+`"}`, 200)["id"].(string)
	p := "backups/" + id
	call("POST", p+"/verify", "{}", 200)
	for _, name := range []string{"data", "salinan"} {
		key := call("POST", p+"/restore-plan", "{}", 200)["planId"].(string)
		code := 200
		if name == "data" {
			code = 409
		}
		call("POST", p+"/restore", `{"planId":"`+key+`","confirmName":"`+id+`","name":"`+name+`"}`, code)
	}
	restored, e := sqlite(home+"/database/SQLite/salinan.db", false)
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	var title string
	if e = restored.QueryRow("SELECT title FROM notes").Scan(&title); e != nil || title != "Halo" {
		t.Fatal(title, e)
	}
	os.WriteFile(filepath.Join(home, "backup", "database", id+".db"), []byte("broken"), 0600)
	call("POST", p+"/verify", "{}", 422)
	if os.Rename(home, home+"-old") != nil || m.ready() {
		t.Fatal("mount")
	}
	os.Rename(home+"-old", home)
}
func TestSchedule(t *testing.T) {
	now := time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)
	for _, f := range []string{"Harian", "Mingguan", "Bulanan"} {
		s := schedule{Clock: "01:45", Frequency: f}
		next := time.Unix(s.nextRun(now), 0).UTC().Add(7 * time.Hour)
		if !next.After(now) || next.Hour() != 1 || next.Minute() != 45 || f == "Mingguan" && next.Weekday() != time.Monday || f == "Bulanan" && next.Day() != 1 {
			t.Fatal(f, next)
		}
	}
}
