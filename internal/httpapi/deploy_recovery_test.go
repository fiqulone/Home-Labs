package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRecoverDraft51(t *testing.T) {
	for _, mode := range []string{"normal", "changed", "collision", "launch", "resume", "installed", "wrong-job", "moved"} {
		t.Run(mode, func(t *testing.T) {
			home, state := t.TempDir(), t.TempDir()
			os.WriteFile(state+"/account", []byte("pending"), 0600)
			if Register(state, home) != nil {
				t.Fatal("volume")
			}
			m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
			id := "custom-lab"
			dir := m.appDir(id)
			if os.MkdirAll(dir+"/data", 0700) != nil || atomicWrite(dir+"/compose.yaml", obj{"test": 1}) != nil {
				t.Fatal("stage")
			}
			manifest := digest(dir + "/compose.yaml")
			proof := m.draftProof("run", id, dir)
			if proof == "" {
				t.Fatal("proof")
			}
			file := state + "/job-run"
			if atomicWrite(file, obj{"kind": "deployment", "state": "running", "app": id, "draft": proof, "cancelable": mode != "launch", "total": 5}) != nil {
				t.Fatal("job")
			}
			target := home + "/.interrupted-run"
			switch mode {
			case "changed":
				os.WriteFile(dir+"/data/input", []byte("keep"), 0600)
			case "collision":
				os.Mkdir(target, 0700)
			case "moved":
				if os.Rename(dir, target) != nil {
					t.Fatal("move")
				}
			case "resume":
				atomicWrite(state+"/resume-"+id, obj{})
			case "installed", "wrong-job":
				job := "run"
				if mode == "wrong-job" {
					job = "other"
				}
				atomicWrite(state+"/installed-"+id, obj{"id": id, "manifest": manifest, "inode": identity(dir).Ino, "job": job})
			}
			m.reconcile()
			m.reconcile()
			var row obj
			retry := mode == "normal" || mode == "moved"
			if !readJSON(file, &row) || row["cancelable"] != false || row["retry"] != retry || (row["state"] == "ready") != (mode == "installed") {
				t.Fatal(row)
			}
			if retry {
				if digest(target+"/compose.yaml") != manifest || identity(dir).Ino != 0 {
					t.Fatal("archive")
				}
			} else if digest(dir+"/compose.yaml") != manifest {
				t.Fatal("changed")
			}
			if mode == "changed" && !regular(dir+"/data/input") {
				t.Fatal("data")
			}
		})
	}
}

func TestPullCut51(t *testing.T) {
	line, _ := os.ReadFile("/proc/cmdline")
	if os.Getenv("HL_PULL51") != "1" || !strings.Contains(string(line), " hlvm50 ") {
		t.Skip()
	}
	const home = "/mnt/home51"
	const state = "/mnt/state51"
	if strings.Contains(string(line), "cut=retry51") {
		m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
		m.reconcile()
		m.reconcile()
		var lab struct{ Job, Manifest string }
		var row obj
		if !readJSON("/mnt/lab51", &lab) || !readJSON(state+"/job-"+lab.Job, &row) || row["state"] != "interrupted" || row["retry"] != true || row["cancelable"] != false {
			t.Fatal("job", row)
		}
		if digest(home+"/.interrupted-"+lab.Job+"/compose.yaml") != lab.Manifest || identity(home+"/custom-lab").Ino != 0 {
			t.Fatal("draft")
		}
		t.Log("Draf tersimpan dan tujuan bebas")
		return
	}
	if !strings.Contains(string(line), "cut=pull51") || os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil {
		t.Fatal("setup")
	}
	t.Setenv("HL_CUSTOM", "1")
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	listener, e := net.Listen("tcp4", "127.0.0.1:80")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	in := obj{"appId": "custom", "name": "lab", "image": "127.0.0.1/lab@sha256:" + strings.Repeat("a", 64), "data": "/data", "port": 19239, "containerPort": 8080}
	call := func(path string) obj {
		b, _ := json.Marshal(in)
		r := httptest.NewRequest("POST", "/_core/deployments"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		m.deploy(w, r)
		var row obj
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &row) != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return row
	}
	in["planId"] = call("/validate")["planId"]
	job := call("")["jobId"].(string)
	listener.(*net.TCPListener).SetDeadline(time.Now().Add(90 * time.Second))
	conn, e := listener.Accept()
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	var row obj
	if !readJSON(state+"/job-"+job, &row) || row["phase"] != "Mengunduh image" || row["cancelable"] != true {
		t.Fatal(row)
	}
	if atomicWrite("/mnt/lab51", obj{"job": job, "manifest": digest(home + "/custom-lab/compose.yaml")}) != nil {
		t.Fatal("journal")
	}
	unix.Sync()
	t.Log("PULL51-CUT")
	time.Sleep(time.Minute)
	t.Fatal("daya tidak terputus")
}

func deployGuest51(phase string) bool {
	line, _ := os.ReadFile("/proc/cmdline")
	return os.Getenv("HL_TEST_ENGINE50") == "1" && strings.Contains(string(line), " hlvm50 docker50 cut="+phase)
}
func cut51(t *testing.T, marker string) {
	unix.Sync()
	t.Log(marker)
	time.Sleep(2 * time.Minute)
	t.Fatal("VM tidak diputus")
}
func TestInstalled51(t *testing.T) {
	if !deployGuest51("remove51") && !deployGuest51("finish51") {
		t.Skip()
	}
	var record struct{ State, Home, Job string }
	if !readJSON("/mnt/restart51", &record) {
		t.Fatal("state")
	}
	a, err := load(record.State)
	if err != nil {
		t.Fatal(err)
	}
	m := a.modules(http.NewServeMux(), "localhost", record.Home)
	m.reconcile()
	m.reconcile()
	var row obj
	if !readJSON(record.State+"/job-"+record.Job, &row) || row["state"] != "ready" || !m.owned("custom-lab") {
		t.Fatal("job", row)
	}
	b, e := os.ReadFile(record.Home + "/custom-lab/data/probe")
	if e != nil || string(b) != "keep" {
		t.Fatal("data")
	}
	if deployGuest51("remove51") {
		verifyLimits53(t, m)
		epoch := engineEpoch(bootID())
		m.resume(t.Context(), "custom-lab", epoch)
		if !m.resume(t.Context(), "custom-lab", epoch) {
			t.Fatal("resume")
		}
		rows, e := m.containers(t.Context())
		if e != nil || len(rows) != 1 || rows[0]["state"] != "running" {
			t.Fatal("duplikat atau berhenti")
		}
		verifyIcon52(t, m)
	} else {
		var plan resumePlan
		if !readJSON(record.State+"/resume-custom-lab", &plan) || !plan.Disabled || m.resume(t.Context(), "custom-lab", engineEpoch(bootID())) {
			t.Fatal("disabled")
		}
	}
	removeGuest51(t, m, "/_core/installations/custom-lab", record.Home)
	rows, e := m.containers(t.Context())
	if e != nil || len(rows) != 0 {
		t.Fatal("residu")
	}
}

func TestPortConflict51(t *testing.T) {
	state, home := t.TempDir(), t.TempDir()
	if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	t.Setenv("HL_CUSTOM", "1")
	t.Setenv("HL_DOCKER_SOCKET", state+"/absent")
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	tcp, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer tcp.Close()
	udp, e := net.ListenPacket("udp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer udp.Close()
	for _, tc := range []struct {
		proto   string
		port    int
		message string
	}{{"tcp", tcp.Addr().(*net.TCPAddr).Port, "Port sudah digunakan"}, {"udp", udp.LocalAddr().(*net.UDPAddr).Port, "Port UDP sudah digunakan"}} {
		spec, _ := json.Marshal(obj{"services": obj{"app": obj{"image": "org/test@sha256:" + strings.Repeat("b", 64), "ports": []string{fmt.Sprintf("%d:8080/%s", tc.port, tc.proto)}, "volumes": []string{"./data:/data"}}}})
		b, _ := json.Marshal(obj{"name": "trial", "appId": "custom", "compose": string(spec)})
		for _, path := range []string{"/validate", ""} {
			r := httptest.NewRequest("POST", "/_core/deployments"+path, bytes.NewReader(b))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != 409 || !strings.Contains(w.Body.String(), tc.message) || len(m.plans) != 0 || identity(home+"/custom-trial").Ino != 0 {
				t.Fatal(tc.proto, w.Code, w.Body.String())
			}
		}
	}
}
