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

	"golang.org/x/sys/unix"
)

func TestPartialRemoval54(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	t.Setenv("HL_DOCKER_SOCKET", state+"/isolated.sock")
	dir := home + "/vendorapp"
	services := map[string]resumeService{}
	order := []string{"database", "redis", "app", "worker"}
	rows := []container{}
	for i, name := range order {
		source := dir + "/data/" + name
		if os.MkdirAll(source, 0700) != nil || os.WriteFile(source+"/probe", []byte(name), 0600) != nil {
			t.Fatal("data")
		}
		id := strings.Repeat(string(rune('a'+i)), 64)
		services[name] = resumeService{ID: id, Source: source, Target: "/data", Inode: identity(source).Ino, Enabled: true}
		rows = append(rows, container{ID: id, Names: []string{"/" + name}, State: "running", Labels: map[string]string{"com.docker.compose.project": "homelabs-vendorapp", "com.docker.compose.service": name}})
	}
	if atomicWrite(dir+"/compose.yaml", obj{"services": obj{}}) != nil {
		t.Fatal("manifest")
	}
	saved := resumePlan{Manifest: digest(dir + "/compose.yaml"), Services: services, Order: order}
	if atomicWrite(state+"/resume-vendorapp", saved) != nil {
		t.Fatal("resume")
	}
	script := "#!/bin/sh\nif test -f " + state + "/down-once; then rm " + state + "/down-once; exit 0; fi\ntouch " + state + "/down-once\nexit 1\n"
	if os.WriteFile(state+"/docker", []byte(script), 0700) != nil {
		t.Fatal("docker")
	}
	t.Setenv("PATH", state)
	m := &module{home: home, auth: &auth{dir: state}, plans: map[string]plan{}}
	m.engine = func(context.Context, string, string) ([]byte, error) {
		if regular(state + "/down-once") {
			return json.Marshal(rows[2:])
		}
		if regular(state + "/gone") {
			return json.Marshal([]container{})
		}
		return json.Marshal(rows)
	}
	remove := func() int {
		req := httptest.NewRequest("GET", "/_core/installations/vendorapp/removal-plan", nil)
		req.SetPathValue("id", "vendorapp")
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "owner"})
		w := httptest.NewRecorder()
		m.installations(w, req)
		if w.Code != 200 {
			t.Fatal("plan", w.Code, w.Body.String())
		}
		var result obj
		if json.Unmarshal(w.Body.Bytes(), &result) != nil || result["blocked"] != false {
			t.Fatal("plan result", result)
		}
		req = httptest.NewRequest("DELETE", "/_core/installations/vendorapp", nil)
		req.SetPathValue("id", "vendorapp")
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "owner"})
		req.Header.Set("X-Confirm-Name", "vendorapp")
		req.Header.Set("X-Confirmation-Token", result["confirmationToken"].(string))
		w = httptest.NewRecorder()
		m.installations(w, req)
		return w.Code
	}
	if remove() != 409 {
		t.Fatal("first removal")
	}
	var kept resumePlan
	var journal removalJournal
	if !regular(dir+"/data/app/probe") || !readJSON(state+"/resume-vendorapp", &kept) || !kept.Disabled || len(kept.Services) != 4 || !readJSON(state+"/removing-vendorapp", &journal) || journal.Phase != "down" {
		t.Fatal("evidence lost", kept, journal)
	}
	if os.WriteFile(state+"/gone", []byte("1"), 0600) != nil {
		t.Fatal("gone")
	}
	if remove() != 204 {
		t.Fatal("retry removal")
	}
	for _, path := range []string{dir, state + "/resume-vendorapp", state + "/removing-vendorapp", state + "/installed-vendorapp"} {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("residue", path)
		}
	}
}

func TestRemovalResidueWithoutJournal54(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	dir := home + "/lab"
	if os.MkdirAll(dir+"/data/app", 0700) != nil || os.WriteFile(dir+"/data/app/probe", []byte("keep"), 0600) != nil {
		t.Fatal("data")
	}
	m := &module{home: home, auth: &auth{dir: state}, plans: map[string]plan{}}
	req := httptest.NewRequest("GET", "/_core/installations/lab/removal-plan", nil)
	req.SetPathValue("id", "lab")
	w := httptest.NewRecorder()
	m.installations(w, req)
	if w.Code != 409 || !regular(dir+"/data/app/probe") {
		t.Fatal("foreign data", w.Code)
	}
}

func TestFullNAS54(t *testing.T) {
	dir := t.TempDir()
	if unix.Mount("tmpfs", dir, "tmpfs", 0, "size=1048576,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(dir, 0)
	src := t.TempDir() + "/data"
	if os.WriteFile(src, make([]byte, 2<<20), 0600) != nil {
		t.Fatal("source")
	}
	prior := t.TempDir() + "/prior"
	if os.WriteFile(prior, []byte("good"), 0600) != nil || !publishCopy(prior, dir+"/prior") {
		t.Fatal("prior")
	}
	if publishCopy(src, dir+"/new") {
		t.Fatal("full published")
	}
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != 1 || digest(dir+"/prior") != digest(prior) {
		t.Fatal("partial", entries, e)
	}
}

func TestVolumeIdentityChanged54(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil || !Registered(state, home) {
		t.Fatal("register")
	}
	if os.WriteFile(home+"/.homelabs-volume", []byte(strings.Repeat("x", 32)), 0600) != nil || Registered(state, home) {
		t.Fatal("marker changed accepted")
	}
}

func TestPublishAdopt55(t *testing.T) {
	dir := t.TempDir()
	src, dst := dir+"/src", dir+"/dst"
	if os.WriteFile(src, []byte("good"), 0600) != nil || !publishCopy(src, dst) || !publishCopy(src, dst) {
		t.Fatal("adopt")
	}
	if os.WriteFile(src, []byte("other"), 0600) != nil || publishCopy(src, dst) || digest(dst) == digest(src) {
		t.Fatal("overwrite")
	}
}

func TestReconcileStaging55(t *testing.T) {
	state := t.TempDir()
	m := &module{auth: &auth{dir: state}}
	old := state + "/.restore-old"
	if os.WriteFile(old, []byte("x"), 0600) != nil || os.Chtimes(old, time.Now().Add(-48*time.Hour), time.Now().Add(-48*time.Hour)) != nil {
		t.Fatal("stage")
	}
	m.reconcile()
	if _, e := os.Lstat(old); !os.IsNotExist(e) {
		t.Fatal("staging remains")
	}
}
