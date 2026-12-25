package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestVendor41(t *testing.T) {
	id := os.Getenv("HL_TEST_VENDOR_APP")
	if id == "" || os.Getenv("HL_LAB_DOCKER") != "1" {
		t.Skip()
	}
	spec, ok := templates[id]
	if !ok || socket() == "" {
		t.Fatal("Resep atau socket tidak ditemukan")
	}
	root, e := os.MkdirTemp("", "homelabs-vendor-")
	if e != nil {
		t.Fatal(e)
	}
	home, state := root+"/home", root+"/state"
	if os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil || os.Mkdir(state+"/recipes", 0700) != nil {
		t.Fatal("HOME")
	}
	t.Log("Direktori uji", root)
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	ctx, cancel := context.WithTimeout(t.Context(), 34*time.Minute)
	defer cancel()
	rows, e := m.containers(ctx)
	if e != nil || len(rows) != 0 {
		t.Fatal("Gunakan Docker khusus yang kosong")
	}
	pins := pinSet{Arch: runtime.GOARCH, Images: map[string]string{}, Values: map[string]string{}}
	for service, s := range spec.Services {
		ref := s.Image
		digest := availablePins[ref][runtime.GOARCH]
		if os.Getenv("HL_TEST_MIRROR41") == "1" {
			original := s
			defer func() { spec.Services[service] = original }()
			s.Image = "127.0.0.1/" + ref
			spec.Services[service] = s
			ref = s.Image
		}
		pins.Images[ref] = ref[:strings.LastIndex(ref, ":")] + "@" + digest
		for _, v := range s.Env {
			if strings.HasPrefix(v, "$") {
				pins.Values[v] = os.Getenv(v[1:])
			}
		}
	}
	if atomicWrite(state+"/recipes/"+id+".lock", pins) != nil {
		t.Fatal("lock")
	}
	if _, ok := m.locks(id); !ok {
		t.Fatal("Periksa variabel resep dan izin")
	}
	request := obj{"appId": id, "port": 19241}
	pass := rand.Text() + rand.Text()
	content := os.Getenv("HL_TEST_CONTENT") == "1" || os.Getenv("HL_TEST_VENDOR_RESTORE") == "1"
	if content && id == "paperlessngx" {
		request["initialPassword"] = pass
	}
	call := func(path string) obj {
		b, _ := json.Marshal(request)
		r := httptest.NewRequest("POST", "/_core/deployments"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		m.deploy(w, r)
		var reply obj
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &reply) != nil {
			t.Fatal(path, w.Code)
		}
		return reply
	}
	if os.Getenv("HL_TEST_LIMITS") == "1" {
		request["limits"] = installLimits{1, 512, capacity()["revision"].(string)}
	}
	request["planId"] = call("/validate")["planId"]
	job := call("")["jobId"].(string)
	var row obj
	for {
		if !readJSON(state+"/job-"+job, &row) {
			t.Fatal("Jurnal tidak terbaca")
		}
		if row["state"] != "running" {
			if row["state"] != "ready" || !m.owned(id) {
				t.Fatal("Pemasangan gagal", row["state"], row["events"])
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("Waktu habis")
		case <-time.After(time.Second):
		}
	}
	var plan resumePlan
	if !readJSON(state+"/resume-"+id, &plan) || len(plan.Services) != len(spec.Services) {
		t.Fatal("Layanan")
	}
	cli := func(args ...string) string {
		t.Helper()
		out, e := exec.CommandContext(ctx, "docker", append([]string{"--host", "unix://" + socket()}, args...)...).Output()
		if e != nil {
			t.Fatal(args[0], e)
		}
		return strings.TrimSpace(string(out))
	}
	for _, service := range plan.Services {
		if cli("inspect", "-f", "{{.State.Status}}", service.ID) != "running" {
			t.Fatal("Status")
		}
	}
	verifyConnector48(t, ctx, id, plan.Services["app"].ID, cli)
	if id == "paperlessngx" {
		for name, service := range plan.Services {
			if cli("inspect", "-f", "{{.State.Health.Status}}", service.ID) != "healthy" {
				t.Fatal("Kesehatan", name)
			}
		}
		if !connectorReady(ctx, 19241, connectorPath(id)) {
			t.Fatal("HTTP")
		}
		t.Log("HTTP 200, semua layanan sehat", row["events"])
		if content {
			testContent44(t, ctx, id, pass, m.appDir(id)+"/data/app-1", func() { vendorRestore48(t, ctx, m, id, plan, cli) })
		}
	}
	if id == "pgadmin4" {
		if cli("exec", plan.Services["app"].ID, "sh", "-c", "test -w /var/lib/pgadmin && id -u") != "5050" {
			t.Fatal("Izin pgAdmin")
		}
		t.Log("UID 5050 dapat menulis")
	}
	if id == "redis" {
		instance := plan.Services["app"].ID
		if cli("exec", instance, "redis-cli", "SET", "hl_test41", "persisten") != "OK" {
			t.Fatal("SET")
		}
		cli("restart", instance)
		if cli("exec", instance, "redis-cli", "GET", "hl_test41") != "persisten" {
			t.Fatal("GET")
		}
		t.Log("Redis persisten")
	}
	base := "/_core/installations/" + id
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", base+"/removal-plan", nil)
	r.SetPathValue("id", id)
	m.installations(w, r)
	var confirm obj
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &confirm) != nil || confirm["blocked"] != false {
		t.Fatal("Konfirmasi")
	}
	r = httptest.NewRequest("DELETE", base, nil)
	r.SetPathValue("id", id)
	r.Header.Set("X-Confirm-Name", id)
	r.Header.Set("X-Confirmation-Token", confirm["confirmationToken"].(string))
	w = httptest.NewRecorder()
	m.installations(w, r)
	if w.Code != 204 {
		t.Fatal("Lepas", w.Code)
	}
	if _, e := os.Lstat(m.appDir(id)); !os.IsNotExist(e) {
		t.Fatal("Residu")
	}
	if e := os.RemoveAll(root); e != nil {
		t.Fatal(e)
	}
}
