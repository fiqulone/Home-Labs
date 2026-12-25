package httpapi

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestLayarRumah113(t *testing.T) {
	home := t.TempDir()
	for _, dir := range []string{"/Files/Film", "/backup", "/jellyfin"} {
		if os.MkdirAll(home+dir, 0700) != nil {
			t.Fatal(dir)
		}
	}
	os.WriteFile(home+"/jellyfin/compose.yaml", []byte("{}"), 0600)
	os.Symlink(home+"/Files", home+"/tautan")
	m := &module{home: home}
	good := installRequest{AppID: layarID, Port: 18080, InitialPassword: "keluarga$123", AdminPassword: "admin-rahasia-1", MediaFolder: "Files/Film"}
	media, ok := good.layarValid(m)
	if !ok || media != home+"/Files/Film" {
		t.Fatal("valid", media, ok)
	}
	if _, ok := (installRequest{InitialPassword: "keluarga123", AdminPassword: "admin12345"}).layarValid(m); !ok {
		t.Fatal("bawaan Files")
	}
	for _, bad := range []installRequest{
		{InitialPassword: "pendek", AdminPassword: "admin12345"},
		{InitialPassword: "sama12345", AdminPassword: "sama12345"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "../keluar"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "backup"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "jellyfin"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "tautan"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "tidak-ada"},
		{InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "/etc"},
	} {
		if _, ok := bad.layarValid(m); ok {
			t.Fatal("seharusnya ditolak", bad.MediaFolder)
		}
	}
	old := layarDRI
	layarDRI = home + "/tidak-ada"
	defer func() { layarDRI = old }()
	in := good
	x := in.layarExpand(media)
	if x.Image != layarImage || x.Port != 8080 || x.Data != "/data" || len(in.bindings) != 1 || in.bindings[0] != 18080 {
		t.Fatal("recipe", x, in.bindings)
	}
	row := in.services["app"].(obj)
	probe := row["healthcheck"].(obj)["test"].([]string)
	if len(probe) != 4 || probe[0] != "CMD" || probe[1] != "/bin/bash" || probe[2] != "-ec" || !strings.Contains(probe[3], `test "$$status" = 200`) {
		t.Fatal(probe)
	}
	env := row["environment"].(map[string]string)
	if env["APP_PASSWORD"] != "keluarga$$123" || env["ADMIN_PASSWORD"] != "admin-rahasia-1" || env["APP_USER"] != "keluarga" || env["COOKIE_SECURE"] != "false" || env["HWACCEL"] != "" {
		t.Fatal("env", env)
	}
	if row["build"].(obj)["context"] != "./source" || row["devices"] != nil {
		t.Fatal("build", row)
	}
	volumes := row["volumes"].([]obj)
	if volumes[0]["source"] != "./data/app" || volumes[0]["target"] != "/data" || volumes[1]["source"] != media || volumes[1]["target"] != "/media" || volumes[1]["read_only"] != true {
		t.Fatal("volumes", volumes)
	}
	spec := obj{"services": in.services}
	dir := t.TempDir()
	os.Mkdir(dir+"/data", 0700)
	if !prepareData(dir, spec) || identity(dir+"/data/app").Ino == 0 {
		t.Fatal("prepareData")
	}
	if !m.bindAllowed(layarID, home+"/layarrumah", media, "/media") || m.bindAllowed(layarID, home+"/layarrumah", home+"/backup", "/media") || m.bindAllowed("jellyfin", home+"/jellyfin", media, "/media") {
		t.Fatal("bindAllowed")
	}
	if resolveBind(dir, media) != media || resolveBind(dir, "./data/app") != dir+"/data/app" {
		t.Fatal("resolveBind")
	}
	home2 := t.TempDir()
	stage := home2 + "/layarrumah"
	os.Mkdir(stage, 0700)
	for _, sub := range []string{"/data", "/data/app", "/config"} {
		os.Mkdir(stage+sub, 0700)
	}
	if !extractLayarSource(stage) {
		t.Fatal("extract")
	}
	for _, name := range []string{"/source/Dockerfile", "/source/backend/main.go", "/source/frontend/package-lock.json", "/source/frontend/public/icon-512.png"} {
		if !regular(stage + name) {
			t.Fatal("source hilang", name)
		}
	}
	if _, e := os.Lstat(stage + "/source/frontend/node_modules"); !os.IsNotExist(e) {
		t.Fatal("node_modules ikut")
	}
	if atomicWrite(stage+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	raw, _ := os.ReadFile(stage + "/compose.yaml")
	var decoded obj
	if json.Unmarshal(raw, &decoded) != nil || !strings.Contains(string(raw), `"context":"./source"`) {
		t.Fatal("compose json", string(raw))
	}
	m2 := &module{auth: &auth{dir: t.TempDir()}, home: home2}
	os.WriteFile(m2.dir+"/account", []byte("pending"), 0600)
	if Register(m2.dir, home2) != nil {
		t.Fatal("register")
	}
	s := m2.staged(stage, digest(stage+"/compose.yaml"), spec)
	if !m2.discardStage(s) {
		t.Fatal("discard")
	}
	if _, e := os.Lstat(stage); !os.IsNotExist(e) {
		t.Fatal("stage tersisa")
	}
	var apps []app
	json.Unmarshal(catalog, &apps)
	found := false
	for _, a := range apps {
		if a.ID == layarID && a.Name == "Layar Rumah" && a.Category == "Media" {
			found = true
		}
	}
	if !found || connectorPath(layarID) != "/" {
		t.Fatal("katalog")
	}
}
