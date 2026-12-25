package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCorruptBundleManageable88(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc88", []byte("baik88"), 0600) != nil {
		t.Fatal("persiapan")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	old, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) > 0 {
		t.Fatal("versi lama", failed)
	}
	if os.WriteFile(home+"/Files/doc88", []byte("lebih baru88"), 0600) != nil {
		t.Fatal("ubah sumber")
	}
	good, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) > 0 || digest(m.bundlePath(good, "")) != good.Hash {
		t.Fatal("versi baik", failed)
	}
	oldPath := m.bundlePath(old, "")
	if os.WriteFile(oldPath, []byte("arsip rusak88"), 0600) != nil {
		t.Fatal("rusakkan arsip lama")
	}
	run := func(method, path, data, confirmName, confirmToken string, code int) obj {
		t.Helper()
		req := httptest.NewRequest(method, "/_core/"+path, strings.NewReader(data))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "local"})
		if confirmName != "" {
			req.Header.Set("X-Confirm-Name", confirmName)
			req.Header.Set("X-Confirmation-Token", confirmToken)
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
	run("PATCH", "backups/"+old.ID, `{"protected":true}`, "", "", 200)
	var saved bundle
	if !readJSON(dir+"/bundle-"+old.ID, &saved) || !saved.Protected {
		t.Fatal("proteksi arsip rusak tidak tersimpan", saved)
	}
	if run("GET", "backups/"+old.ID+"/removal-plan", "", "", "", 200)["blocked"] != true {
		t.Fatal("arsip rusak terlindungi bisa dihapus")
	}
	run("PATCH", "backups/"+old.ID, `{"protected":false}`, "", "", 200)
	plan := run("GET", "backups/"+old.ID+"/removal-plan", "", "", "", 200)
	if plan["blocked"] != false {
		t.Fatal("arsip rusak tidak bisa dibersihkan manual", plan)
	}
	run("DELETE", "backups/"+old.ID, "", old.ID, plan["confirmationToken"].(string), 204)
	if regular(oldPath) || regular(dir+"/bundle-"+old.ID) {
		t.Fatal("arsip rusak atau metadatanya tertinggal")
	}
	if digest(m.bundlePath(good, "")) != good.Hash || !unpack(m.bundlePath(good, ""), "") {
		t.Fatal("versi baik ikut rusak")
	}
	goodPath := m.bundlePath(good, "")
	if os.WriteFile(goodPath, []byte("satu-satunya rusak88"), 0600) != nil {
		t.Fatal("rusakkan versi terakhir")
	}
	run("PATCH", "backups/"+good.ID, `{"protected":true}`, "", "", 200)
	if run("GET", "backups/"+good.ID+"/removal-plan", "", "", "", 200)["blocked"] != true {
		t.Fatal("versi rusak terakhir tidak tertahan")
	}
	run("DELETE", "backups/"+good.ID, "", good.ID, "token-salah", 409)
	if !regular(goodPath) || !regular(dir+"/bundle-"+good.ID) {
		t.Fatal("versi rusak terakhir terhapus")
	}
}
