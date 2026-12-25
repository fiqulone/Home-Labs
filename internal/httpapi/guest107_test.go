package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestComposeGuest107(t *testing.T) {
	if os.Getenv("HL107_COMPOSE_GUEST") != "1" {
		t.Skip("khusus guest vendor")
	}
	if len(templates) != 25 {
		t.Fatal("jumlah resep", len(templates))
	}
	m := &module{auth: &auth{dir: "/state"}}
	for id := range templates {
		t.Run(id, func(t *testing.T) {
			pins, ok := m.locks(id)
			if !ok {
				t.Fatal("lock")
			}
			in := installRequest{Port: 19019}
			if _, ok := in.expand(id, pins, true); !ok {
				t.Fatal("expand")
			}
			spec := obj{"services": in.services}
			if len(in.configs) != 0 {
				spec["configs"] = in.configs
			}
			in.bound(spec)
			data, err := json.Marshal(spec)
			path := filepath.Join(t.TempDir(), "compose.yaml")
			if err != nil || os.WriteFile(path, data, 0600) != nil {
				t.Fatal("compose.yaml")
			}
			if err := exec.Command("docker", "compose", "-p", "homelabs-"+id, "-f", path, "config", "-q").Run(); err != nil {
				t.Fatal("compose config", err)
			}
		})
	}
}

func TestRootlessGuest107(t *testing.T) {
	if os.Getenv("HL107_ROOTLESS_GUEST") != "1" {
		t.Skip("khusus guest rootless")
	}
	if os.Geteuid() != 1000 || os.Getenv("HL_DOCKER_SOCKET") != "" || socket() != "/run/user/1000/docker.sock" {
		t.Fatal("socket XDG")
	}
	if phase := os.Getenv("HL107_PANEL_PHASE"); phase != "" {
		rootlessRecovery107(t, phase)
		return
	}
	data, err := engine(context.Background(), "GET", "/containers/hl102r/json")
	var row struct {
		ID    string
		State struct{ Running bool }
	}
	if err != nil || json.Unmarshal(data, &row) != nil || !row.State.Running || row.ID == "" || row.ID != os.Getenv("HL107_CONTAINER") {
		t.Fatal("identitas container via panel")
	}
}

func rootlessRecovery107(t *testing.T, phase string) {
	t.Helper()
	const home = "/home/hl/lab"
	const dir = "/home/hl/panel-state"
	if phase == "capture" {
		if os.Mkdir(dir, 0700) != nil || os.WriteFile(dir+"/account", []byte("pending"), 0600) != nil || Register(dir, home) != nil {
			t.Fatal("register guest")
		}
	}
	a, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if phase == "capture" && a.create("guest", rand.Text()) != 303 {
		t.Fatal("setup guest")
	}
	m := a.modules(http.NewServeMux(), "localhost", home)
	if phase == "capture" {
		services := obj{}
		for _, name := range []string{"app", "idle"} {
			services[name] = obj{"image": "hl102:latest", "restart": "no", "volumes": bindData("./data/"+name, "/data")}
		}
		spec := obj{"services": services}
		path := home + "/demo"
		if atomicWrite(path+"/compose.yaml", spec) != nil {
			t.Fatal("manifest")
		}
		hash := digest(path + "/compose.yaml")
		if atomicWrite(dir+"/installed-demo", obj{"id": "demo", "manifest": hash, "inode": identity(path).Ino}) != nil || !m.capture(t.Context(), "demo", hash, spec) {
			t.Fatal("capture")
		}
		rows, err := m.containers(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if row["project"] == "homelabs-demo" && row["service"] == "idle" && m.intent(row, "/stop", true) {
				return
			}
		}
		t.Fatal("idle intent")
	}
	var p resumePlan
	epoch := engineEpoch(bootID())
	if phase != "resume" || !readJSON(dir+"/resume-demo", &p) || p.Boot == epoch || p.Services["app"].ID != os.Getenv("HL107_CONTAINER") || p.Services["idle"].Enabled {
		t.Fatal("plan or epoch")
	}
	done := make(chan struct{})
	defer close(done)
	go m.recoverBoot(done)
	for deadline := time.Now().Add(90 * time.Second); time.Now().Before(deadline); {
		time.Sleep(time.Second)
		var updated resumePlan
		if readJSON(dir+"/resume-demo", &updated) && updated.Boot == epoch && !updated.Services["idle"].Enabled {
			return
		}
	}
	t.Fatal("recovery timeout")
}

func TestGrantOwner107(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0750); err != nil {
		t.Fatal(err)
	}
	if grantDataUID(dir, uint32(os.Geteuid())) {
		t.Fatal("akses grup tidak ditolak")
	}
}
