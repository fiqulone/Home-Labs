package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestArchiveLimits(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("register")
	}
	mux := http.NewServeMux()
	a := auth{dir: dir}
	m := a.modules(mux, "localhost", home)
	run := func(method, path, data string, code int) obj {
		req := httptest.NewRequest(method, "/_core/"+path, strings.NewReader(data))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "local"})
		if method == "DELETE" {
			req.Header.Set("X-Confirm-Name", "notes")
			req.Header.Set("X-Confirmation-Token", data)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
		var v obj
		json.Unmarshal(w.Body.Bytes(), &v)
		return v
	}
	files := "databases/sqlite/files"
	run("POST", files, `{"name":"notes"}`, 200)
	id := m.archive("notes")
	if id == "" {
		t.Fatal("archive")
	}
	first := "backups/" + id
	if run("GET", first+"/removal-plan", "", 200)["blocked"] != true {
		t.Fatal("last version")
	}
	run("PATCH", first, `{"protected":true}`, 200)
	for range 3 {
		if !m.scheduled(schedule{ID: "daily", Name: "notes", Retention: 1}) {
			t.Fatal("scheduled")
		}
	}
	entries, _ := os.ReadDir(home + "/backup/database")
	n := 0
	for _, v := range entries {
		if strings.HasSuffix(v.Name(), ".db") {
			n++
		}
	}
	if n != 2 || run("GET", first+"/removal-plan", "", 200)["blocked"] != true {
		t.Fatal("retention", n)
	}
	run("PATCH", first, `{"protected":false}`, 200)
	if run("GET", first+"/removal-plan", "", 200)["blocked"] != false {
		t.Fatal("unprotect")
	}
	job := run("POST", "databases/sqlite/exports", `{"targetId":"notes"}`, 202)["jobId"].(string)
	data, e := os.ReadFile(dir + "/export-" + job)
	if e != nil {
		t.Fatal(e)
	}
	path := "databases/sqlite/exports/" + job + "/download"
	run("GET", path, "", 200)
	if os.WriteFile(dir+"/export-"+job, []byte("rusak"), 0600) != nil {
		t.Fatal("Ekspor")
	}
	run("GET", path, "", 404)
	if atomicWrite(dir+"/export-"+job+".json", obj{"until": 1}) != nil {
		t.Fatal("Metadata")
	}
	m.reconcile()
	if _, err := os.Stat(dir + "/export-" + job); !os.IsNotExist(err) {
		t.Fatal("Kedaluwarsa")
	}
	var buf bytes.Buffer
	upload := multipart.NewWriter(&buf)
	upload.WriteField("newName", "copy")
	file, _ := upload.CreateFormFile("file", "copy.db")
	file.Write(data)
	upload.Close()
	req := httptest.NewRequest("POST", "/_core/databases/sqlite/imports", &buf)
	req.Header.Set("Content-Type", upload.FormDataContentType())
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 202 || !validDB(home+"/database/SQLite/copy.db") {
		t.Fatal(w.Code, w.Body)
	}
	key := run("GET", files+"/notes/removal-plan", "", 200)["confirmationToken"].(string)
	run("DELETE", files+"/notes", "wrong", 409)
	run("DELETE", files+"/notes", key, 204)
}
func TestMulti(t *testing.T) {
	spec := "services:\n  web:\n    image: repo/web@sha256:" + strings.Repeat("a", 64) + "\n    depends_on: [db]\n    ports: ['8098:80']\n    volumes: ['./data/web:/data']\n  db:\n    image: repo/db@sha256:" + strings.Repeat("b", 64) + "\n    volumes: ['./data/db:/data']\n"
	x := installRequest{Name: "test", Compose: spec}
	if _, ok := x.custom(); !ok || len(x.services) != 2 || x.Port != 8098 {
		t.Fatal(x)
	}
	x.Compose += "    ports: ['8098:9000']\n"
	if _, ok := x.custom(); ok {
		t.Fatal("conflict")
	}
}
