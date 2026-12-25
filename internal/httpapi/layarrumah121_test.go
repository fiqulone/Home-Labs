package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLayarRumahLogoutKeluarga121(t *testing.T) {
	files := map[string][]string{
		"layarrumah/frontend/src/Family.tsx": {
			"api('/auth/logout', 'POST')",
			"aria-label=\"Keluar dari akun keluarga\"",
			"<Icon name=\"logout\" />",
			"onLogout={logout}",
		},
		"layarrumah/frontend/src/Profiles.tsx": {
			"onLogout: () => Promise<void>",
			"aria-label=\"Keluar dari akun keluarga\"",
			"<Icon name=\"logout\" />",
		},
		"layarrumah/frontend/src/ui.tsx": {
			"logout:",
		},
		"layarrumah/frontend/src/family.css": {
			".links a,.links button",
			".profile-actions{justify-content:center}",
		},
		"layarrumah/backend/main.go.txt": {
			"POST /api/auth/logout",
		},
		"layarrumah/backend/auth.go.txt": {
			"DELETE FROM sessions WHERE token=?",
			"MaxAge: -1",
		},
	}
	for name, wants := range files {
		data, e := os.ReadFile(name)
		if e != nil {
			t.Fatal(name, e)
		}
		for _, want := range wants {
			if !strings.Contains(string(data), want) {
				t.Fatal(name, "tidak memuat", want)
			}
		}
	}
}

func TestLayarRumahUpdate121(t *testing.T) {
	state, home := t.TempDir(), t.TempDir()
	if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	for _, dir := range []string{"/Files", "/layarrumah/data/app", "/layarrumah/config", "/layarrumah/source/frontend/src"} {
		if os.MkdirAll(home+dir, 0700) != nil {
			t.Fatal(dir)
		}
	}
	dir := home + "/layarrumah"
	in := installRequest{AppID: layarID, Port: 18981, InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "Files"}
	media, ok := in.layarValid(&module{home: home})
	if !ok {
		t.Fatal("media")
	}
	in.layarExpand(media)
	spec := obj{"services": in.services}
	if atomicWrite(dir+"/compose.yaml", spec) != nil || os.WriteFile(dir+"/data/app/bukti", []byte("tetap"), 0600) != nil || os.WriteFile(dir+"/source/frontend/src/Family.tsx", []byte("lama"), 0600) != nil {
		t.Fatal("fixture")
	}
	manifest := digest(dir + "/compose.yaml")
	oldID, newID := strings.Repeat("a", 64), strings.Repeat("b", 64)
	plan := resumePlan{Manifest: manifest, Order: []string{"app"}, Services: map[string]resumeService{"app": {ID: oldID, Source: dir + "/data/app", Target: "/data", Inode: identity(dir + "/data/app").Ino, Enabled: true, Extra: []volumeBind{{media, "/media", "bind", identity(media).Ino}}}}}
	if atomicWrite(state+"/installed-"+layarID, obj{"id": layarID, "manifest": manifest, "inode": identity(dir).Ino, "port": 18981, "primaryService": "app"}) != nil || atomicWrite(state+"/resume-"+layarID, plan) != nil {
		t.Fatal("metadata")
	}
	if os.Mkdir(state+"/bin", 0700) != nil {
		t.Fatal("bin")
	}
	script := "#!/bin/sh\necho \"$@\" >> " + state + "/compose121.log\ncase \" $* \" in\n*\" up \"*) /usr/bin/touch " + state + "/recreated121 ;;\nesac\ntest -f compose.yaml && test -f source/frontend/src/Family.tsx\n"
	if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
		t.Fatal("docker palsu")
	}
	t.Setenv("HL_DOCKER_SOCKET", state+"/docker.sock")
	t.Setenv("PATH", state+"/bin")
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	m.engine = func(_ context.Context, _ string, path string) ([]byte, error) {
		id := oldID
		if _, e := os.Lstat(state + "/recreated121"); e == nil {
			id = newID
		}
		if strings.HasPrefix(path, "/containers/json") {
			return json.Marshal([]container{{ID: id, Names: []string{"/homelabs-layarrumah-app"}, State: "running", Labels: map[string]string{"com.docker.compose.project": "homelabs-layarrumah", "com.docker.compose.service": "app"}}})
		}
		var out startupState
		out.ID = id
		out.Config.Labels = map[string]string{"com.docker.compose.project": "homelabs-layarrumah", "com.docker.compose.service": "app"}
		out.State.Status = "running"
		out.Mounts = []volumeBind{{dir + "/data/app", "/data", "bind", 0}, {media, "/media", "bind", 0}}
		return json.Marshal(out)
	}
	if !m.owned(layarID) {
		t.Fatal("owned")
	}
	r := httptest.NewRequest("POST", "/_core/installations/layarrumah/update", strings.NewReader("{}"))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "testing"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var out obj
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		t.Fatal("update", w.Code, w.Body.String())
	}
	job, _ := out["jobId"].(string)
	var row obj
	for range 300 {
		if readJSON(state+"/job-"+job, &row) && row["state"] != "running" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if row["state"] != "ready" || row["phase"] != "Layar Rumah diperbarui" {
		t.Fatal("job", row)
	}
	family, _ := os.ReadFile(dir + "/source/frontend/src/Family.tsx")
	data, _ := os.ReadFile(dir + "/data/app/bukti")
	log, _ := os.ReadFile(state + "/compose121.log")
	if !strings.Contains(string(family), "Keluar dari akun keluarga") || string(data) != "tetap" || digest(dir+"/compose.yaml") != manifest {
		t.Fatal("source/data/compose berubah salah")
	}
	for _, want := range []string{"config -q", "build --progress=plain -t homelabs-layarrumah:local", "up -d --wait --force-recreate --no-deps app"} {
		if !strings.Contains(string(log), want) {
			t.Fatal("compose", want, string(log))
		}
	}
	if !readJSON(state+"/resume-"+layarID, &plan) || plan.Services["app"].ID != newID || !plan.Services["app"].Enabled || !m.owned(layarID) {
		t.Fatal("resume", plan)
	}
}
