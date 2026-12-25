package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRestore42(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc", []byte("data42"), 0600) != nil {
		t.Fatal("Volume")
	}
	if err := os.MkdirAll(home+"/Files/arsip/kosong", 0700); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	pref := prefs(dir)
	pref.ServerName = "Asal"
	if atomicWrite(dir+"/preferences", pref) != nil {
		t.Fatal("Preferensi")
	}
	for _, src := range []string{"files:all", "settings:panel"} {
		b, _, ok := m.pack(src, "")
		if !ok {
			t.Fatal(src)
		}
		mode := "files"
		if b.Kind == "settings" {
			mode = "preferences"
			pref.ServerName = "Sekarang"
			if atomicWrite(dir+"/preferences", pref) != nil {
				t.Fatal("Perubahan")
			}
		}
		x := obj{"mode": mode, "name": "baru", "confirmName": b.ID}
		call := func(op string, status int) obj {
			t.Helper()
			data, _ := json.Marshal(x)
			req := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(data))
			req.AddCookie(&http.Cookie{Name: "hl_session", Value: "tester"})
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != status {
				t.Fatal(src, op, w.Code, w.Body.String())
			}
			var result obj
			json.Unmarshal(w.Body.Bytes(), &result)
			return result
		}
		x["planId"] = call("restore-plan", 200)["planId"]
		x["confirmName"] = "salah"
		call("restore", 409)
		x["confirmName"] = b.ID
		if mode == "preferences" {
			pref.ServerName = "Perubahan lain"
			atomicWrite(dir+"/preferences", pref)
			call("restore", 409)
			x["planId"] = call("restore-plan", 200)["planId"]
		}
		call("restore", 200)
		call("restore", 409)
		call("restore-plan", 409)
		if mode == "files" {
			if info, err := os.Stat(home + "/Files/baru/arsip/kosong"); err != nil || !info.IsDir() {
				t.Fatal("Folder kosong hilang")
			}
			for _, file := range []string{"doc", "baru/doc"} {
				data, _ := os.ReadFile(home + "/Files/" + file)
				if string(data) != "data42" {
					t.Fatal(file)
				}
			}
		} else {
			var old preferences
			if !readJSON(dir+"/preferences-before-baru", &old) || old.ServerName != "Perubahan lain" || prefs(dir).ServerName != "Asal" {
				t.Fatal("Isi preferensi")
			}
		}
	}
}
