package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func testTransfer42(t *testing.T, p profile, n string) {
	t.Helper()
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("Volume")
	}
	t.Setenv("HL_DB_RESTORE", "1")
	t.Setenv("HL_DB_ENDPOINTS", p.Engine+"@"+p.addr())
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	p.ID = "local42"
	if _, e := m.profiles(map[string]profile{p.ID: p}); e != nil {
		t.Fatal(e)
	}
	if p.Engine == "redis" {
		n = ""
	}
	invoke := func(path, session string, in obj, status int) *httptest.ResponseRecorder {
		t.Helper()
		verb := "GET"
		if in != nil {
			verb = "POST"
		}
		data, _ := json.Marshal(in)
		r := httptest.NewRequest(verb, "/_core/databases/"+p.ID+path, bytes.NewReader(data))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s %d", p.Engine, path, w.Code)
		}
		return w
	}
	reply := func(path string, in obj, status int) obj {
		t.Helper()
		w := invoke(path, "a", in, status)
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	ex := reply("/exports", obj{"targetId": n}, 200)
	id := ex["exportId"].(string)
	path := "/exports/" + id + "/download"
	invoke(path, "b", nil, 404)
	w := invoke(path, "a", nil, 200)
	file := dir + "/check.zip"
	if w.Header().Get("Content-Type") != "application/zip" || os.WriteFile(file, w.Body.Bytes(), 0600) != nil || !unpack(file, "") {
		t.Fatal("Unduhan")
	}
	if os.WriteFile(dir+"/export-"+id, []byte("rusak"), 0600) != nil {
		t.Fatal("Berkas")
	}
	invoke(path, "a", nil, 404)
	b, _, ok := m.pack("db:"+p.ID+":"+n, "")
	if !ok {
		t.Fatal(p.Engine, "Cadangan")
	}
	x := obj{"backupId": b.ID, "name": "hl_transfer", "confirmName": b.ID}
	x["planId"] = reply("/imports", x, 200)["planId"]
	invoke("/imports", "b", x, 409)
	if reply("/imports", x, 200)["imported"] != true {
		t.Fatal("Impor")
	}
	reply("/imports", x, 409)
	t.Log("Transfer privat dan penolakan lintas sesi", p.Engine)
}
