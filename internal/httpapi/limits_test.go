package httpapi

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLimits42(t *testing.T) {
	c := obj{"allocatableCpu": 2.0, "allocatableRamMiB": uint64(1024), "revision": "r"}
	for _, v := range []installLimits{{.2, 128, "r"}, {2.25, 128, "r"}, {1, 127, "r"}, {1, 1152, "r"}, {1, 1024, "lama"}} {
		if v.valid(c) {
			t.Fatal(v)
		}
	}
	v := installLimits{.75, 384, "r"}
	if !v.valid(c) || !(containerLimits{NanoCPUs: 750000000, Memory: 384 << 20}).matches(v) {
		t.Fatal("Batas")
	}
	cfg := "services:\n  web:\n    image: repo/web@sha256:" + strings.Repeat("b", 64) + "\n    volumes: ['./data/web:/data','./data/web-1:/cache']\n    environment: {VALUE: 'rahasia$PORT'}\n    ports: ['8090:80/tcp','8090:80/udp']\n    depends_on: [db]\n  db:\n    image: repo/db@sha256:" + strings.Repeat("c", 64) + "\n    volumes: ['./data/db:/db']\n"
	in := installRequest{Limits: &v, Name: "batas", Compose: cfg}
	if _, ok := in.custom(); !ok || len(in.udp) != 1 || len(in.bindings) != 1 || strings.Contains(strings.Join(in.details, ""), "rahasia") {
		t.Fatal("Rencana")
	}
	spec := obj{"services": in.services}
	in.bound(spec)
	web := in.services["web"].(obj)
	if web["cpus"] != "0.75" || web["mem_limit"] != "384m" || in.services["db"].(obj)["cpus"] != nil || web["environment"].(map[string]string)["VALUE"] != "rahasia$$PORT" {
		t.Fatal("Batas layanan")
	}
	if cli := os.Getenv("HL_TEST_COMPOSE"); cli != "" {
		dir := t.TempDir()
		if atomicWrite(dir+"/compose.yaml", spec) != nil {
			t.Fatal("compose")
		}
		b, e := exec.Command(cli, "-p", "uji42", "-f", dir+"/compose.yaml", "config", "--format", "json").Output()
		var data struct {
			Services map[string]struct{ Environment map[string]string }
		}
		if e != nil || json.Unmarshal(b, &data) != nil || !strings.Contains(data.Services["web"].Environment["VALUE"], "rahasia") {
			t.Fatal("Validasi Compose", e)
		}
	}
	for _, spec := range []string{strings.Replace(cfg, "/cache", "/data", 1), strings.Replace(cfg, "/udp", "/tcp", 1), strings.Replace(cfg, "./data/web-1", "/tmp", 1)} {
		in.Compose = spec
		if _, ok := in.custom(); ok {
			t.Fatal("Masukan ditolak")
		}
	}
}
func TestPGAdminAccess42(t *testing.T) {
	dir := t.TempDir()
	target := dir + "/data"
	if os.Mkdir(target, 0700) != nil || os.Symlink(target, dir+"/link") != nil || grantPGAdmin(dir+"/link") {
		t.Fatal("Tautan")
	}
	if !grantPGAdmin(target) {
		t.Skip("Filesystem tanpa ACL")
	}
	st, e := os.Stat(target)
	if e != nil || st.Mode().Perm()&7 != 0 || !st.IsDir() {
		t.Fatal("Izin")
	}
}

func TestResourceState52(t *testing.T) {
	c := obj{"allocatableCpu": 1.0, "allocatableRamMiB": uint64(384), "revision": "new"}
	m := &module{auth: &auth{dir: t.TempDir()}}
	file := m.dir + "/installed-lab"
	s := resourceState{Manifest: "first"}
	s.set("app", "app", installLimits{.5, 128, "old"})
	s.set("db", "app", installLimits{.5, 256, "old"})
	if !s.fits(c) || s.ServiceLimits["db"].Revision != "old" || atomicWrite(file, s) != nil {
		t.Fatal("initial")
	}
	s.set("db", "app", installLimits{.75, 128, "new"})
	if s.fits(c) {
		t.Fatal("cpu")
	}
	s.set("db", "app", installLimits{.25, 384, "new"})
	if s.fits(c) {
		t.Fatal("ram")
	}
	s.set("db", "app", installLimits{.25, 128, "new"})
	if !s.fits(c) || atomicWrite(file+".limits", s) != nil {
		t.Fatal("updated")
	}
	out, ok := m.resources(t.Context(), "lab", file, "app")
	if !ok || out.Limits.CPU != .5 || out.ServiceLimits["db"].CPU != .25 || len(out.ServiceLimits) != 1 {
		t.Fatal("state")
	}
	s.Manifest = "other"
	if atomicWrite(file, s) != nil {
		t.Fatal("write")
	}
	if _, ok := m.resources(t.Context(), "lab", file, "app"); ok {
		t.Fatal("manifest")
	}
	if os.WriteFile(file+".limits", []byte("{"), 0600) != nil {
		t.Fatal("write")
	}
	if _, ok := m.resources(t.Context(), "lab", file, "app"); ok {
		t.Fatal("invalid")
	}
}
