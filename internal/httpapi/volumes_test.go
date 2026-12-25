package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestExtraVolumes(t *testing.T) {
	state, home, vol := t.TempDir()+"/state", t.TempDir(), t.TempDir()
	if Init(state) != nil || Register(state, home) != nil || RegisterVolume(state, home, "disk="+vol) == nil {
		t.Fatal("same filesystem")
	}
	path := vol + "/HomeLabsBackup"
	os.Mkdir(path, 0700)
	atomicWrite(path+"/.volume", "unique")
	spec := volumeSpec{"disk", vol, stamp(vol), "unique", identity(path).Ino, "Lokal"}
	atomicWrite(state+"/drive-disk", spec)
	if ShareRoot(state, home, "disk", "") != "" || ShareRoot(state, home, "disk", "disk") != vol {
		t.Fatal("files access")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	call := func(method, url, data string, code int) obj {
		t.Helper()
		r := httptest.NewRequest(method, "/_core/"+url, strings.NewReader(data))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatal(w.Code, w.Body.String())
		}
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	call("POST", "databases/sqlite/files", `{"name":"notes"}`, 200)
	call("POST", "backups/targets", `{"volumeId":"disk","name":"second","enabled":true}`, 200)
	call("POST", "backups/targets", `{"volumeId":"disk","name":"other","enabled":true}`, 409)
	s := schedule{Name: "notes", ID: "one", Retention: 1}
	if !m.scheduled(s) {
		t.Fatal("schedule")
	}
	list := m.copies(nil)
	if len(list) != 1 {
		t.Fatal(list)
	}
	id := list[0]["id"].(string)
	base := "backups/" + id
	call("POST", base+"/verify", "{}", 200)
	plan := call("POST", base+"/restore-plan", "{}", 200)["planId"].(string)
	atomicWrite(path+"/.volume", "other")
	if m.volumes()[1]["ready"] != false || m.scheduled(s) {
		t.Fatal("wrong identity")
	}
	call("POST", base+"/restore", `{"name":"clone","confirmName":"`+id+`","planId":"`+plan+`"}`, 503)
	if len(m.copies(nil)) != 0 || regular(home+"/database/SQLite/clone.db") {
		t.Fatal("offline")
	}
	atomicWrite(path+"/.volume", "unique")
	call("POST", base+"/restore", `{"name":"clone","confirmName":"`+id+`","planId":"`+plan+`"}`, 200)
	if !validDB(home + "/database/SQLite/clone.db") {
		t.Fatal("restore")
	}
	rows, _ := m.loadTargets()
	dst := m.targetDir(rows[0], false)
	os.WriteFile(dst+"/"+strings.Split(id, "~")[1]+".db", []byte("broken"), 0600)
	call("POST", base+"/verify", "{}", 422)
}
