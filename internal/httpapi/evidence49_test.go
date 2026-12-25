package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestInstallationReadback49(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	t.Setenv("HL_DOCKER_SOCKET", state+"/isolated.sock")
	dir := home + "/lab"
	if os.Mkdir(dir, 0700) != nil || atomicWrite(dir+"/compose.yaml", obj{"services": obj{}}) != nil {
		t.Fatal("manifest")
	}
	if atomicWrite(state+"/installed-lab", obj{"id": "lab", "manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino, "limits": installLimits{CPU: 1, RAM: 256}}) != nil {
		t.Fatal("metadata")
	}
	for i := 0; i < 2; i++ {
		mux := http.NewServeMux()
		a, e := load(state)
		if e != nil {
			t.Fatal(e)
		}
		a.modules(mux, "localhost", home)
		get := func(suffix string, status int) obj {
			t.Helper()
			req := httptest.NewRequest("GET", "/_core/installations/lab"+suffix, nil)
			req.AddCookie(&http.Cookie{Name: "hl_session", Value: "owner"})
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != status {
				t.Fatal(w.Code, w.Body.String())
			}
			var v obj
			if json.Unmarshal(w.Body.Bytes(), &v) != nil {
				t.Fatal("data")
			}
			return v
		}
		detail := get("", 200)
		if detail["folder"] != dir || detail["name"] != "lab" || detail["limits"].(obj)["ramMaxMiB"] != float64(256) {
			t.Fatal(detail)
		}
		plan := get("/removal-plan", 200)
		if plan["blocked"] != false || plan["confirmationToken"] == "" || plan["name"] != "lab" {
			t.Fatal("plan")
		}
		req := httptest.NewRequest("DELETE", "/_core/installations/lab", nil)
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "other"})
		req.Header.Set("X-Confirm-Name", "lab")
		req.Header.Set("X-Confirmation-Token", plan["confirmationToken"].(string))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 409 || !regular(dir+"/compose.yaml") {
			t.Fatal("konfirmasi lintas sesi")
		}
		if i == 1 {
			if os.WriteFile(dir+"/compose.yaml", []byte("changed"), 0600) != nil {
				t.Fatal("write")
			}
			get("", 409)
			get("/removal-plan", 409)
		}
	}
}
