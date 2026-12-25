package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	img "image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestLocalRegistry39(t *testing.T) { registryLab(t, false) }
func TestMultiRegistry41(t *testing.T) { registryLab(t, true) }
func registryLab(t *testing.T, multi bool) {
	image := os.Getenv("HL_TEST_LOCAL_IMAGE")
	if image == "" {
		t.Skip()
	}
	state, home := t.TempDir(), t.TempDir()
	os.WriteFile(state+"/account", []byte("pending"), 0600)
	if Register(state, home) != nil {
		t.Fatal("home")
	}
	t.Setenv("HL_CUSTOM", "1")
	a, err := load(state)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", home)
	if deployGuest51("premeta53") {
		watchMetadata53(t, m)
	}
	in := obj{"name": "lab", "appId": "custom", "image": image, "data": "/data", "port": 19239, "containerPort": 8080}
	if os.Getenv("HL_TEST_LIMITS") == "1" {
		in["limits"] = installLimits{1, 256, capacity()["revision"].(string)}
		in["environment"] = map[string]string{"HL_TRIAL": "safe"}
	}
	if multi {
		in["compose"] = "services:\n  worker:\n    image: " + image + "\n    volumes: ['./data/worker:/data']\n  frontend:\n    image: " + image + "\n    depends_on: [worker]\n    volumes: ['./data/frontend:/data']\n    ports: ['19239:8080']\n"
	}
	countExpected := 2
	if multi && os.Getenv("HL_TEST_EIGHT50") == "1" {
		countExpected = 8
		services := obj{}
		for i := 0; i < countExpected; i++ {
			name := fmt.Sprintf("svc%d", i)
			svc := obj{"image": image, "volumes": []string{"./data/" + name + ":/data", "./data/" + name + "-1:/media"}}
			if i == 7 {
				svc["ports"] = []string{"19239:8080", "19239:8080/udp"}
				svc["depends_on"] = []string{"svc0"}
			}
			services[name] = svc
		}
		spec, _ := json.Marshal(obj{"services": services})
		in["compose"] = string(spec)
		in["primaryService"] = "svc7"
	}
	var icon bytes.Buffer
	if png.Encode(&icon, img.NewRGBA(img.Rect(0, 0, 8, 8))) != nil {
		t.Fatal("icon")
	}
	call := func(s string) obj {
		data, _ := json.Marshal(in)
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		if writer.WriteField("config", string(data)) != nil {
			t.Fatal("config")
		}
		part, err := writer.CreateFormFile("icon", "lab.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(icon.Bytes()); err != nil || writer.Close() != nil {
			t.Fatal("icon")
		}
		r := httptest.NewRequest("POST", "/_core/deployments"+s, &form)
		r.Header.Set("Content-Type", writer.FormDataContentType())
		w := httptest.NewRecorder()
		if s == "" {
			r.Header.Set("Idempotency-Key", in["planId"].(string))
		}
		m.deploy(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var reply obj
		json.Unmarshal(w.Body.Bytes(), &reply)
		return reply
	}
	in["planId"] = call("/validate")["planId"]
	job := call("")["jobId"].(string)
	if call("")["jobId"] != job {
		t.Fatal("Pemasangan ganda")
	}
	var row obj
	for i := 0; i < 120; i++ {
		if readJSON(state+"/job-"+job, &row) && row["state"] != "running" {
			break
		}
		time.Sleep(time.Second)
	}
	if row["state"] != "ready" || !m.owned("custom-lab") {
		t.Fatal(row)
	}
	if row["completed"] != float64(5) || row["total"] != float64(5) || row["cancelable"] != false || len(row["events"].([]any)) != 6 {
		t.Fatal("Jurnal instalasi", row)
	}
	t.Log("installed", job)
	verifyIcon52(t, m)
	if deployGuest51("installed51") {
		interruptLimits53(t, m)
		row["state"] = "running"
		row["completed"] = 4
		row["phase"] = "Memeriksa identitas dan batas layanan"
		if atomicWrite(state+"/job-"+job, row) != nil || atomicWrite("/mnt/restart51", obj{"home": home, "state": state, "job": job}) != nil || os.WriteFile(home+"/custom-lab/data/probe", []byte("keep"), 0600) != nil {
			t.Fatal("record")
		}
		cut51(t, "INSTALLED51-CUT")
	}
	ctx := t.Context()
	rows, e := m.containers(ctx)
	if e != nil {
		t.Fatal(e)
	}
	count := 0
	found := false
	for _, c := range rows {
		if c["project"] == "homelabs-custom-lab" && c["managed"] == true && c["state"] == "running" {
			ports := c["ports"].([]int)
			count++
			found = found || len(ports) > 0 && ports[0] == 19239
		}
	}
	if !found || multi && count != countExpected {
		t.Fatal("container", rows)
	}
	if multi && countExpected == 8 {
		var p resumePlan
		var meta obj
		if !readJSON(state+"/resume-custom-lab", &p) || len(p.Services) != 8 || !readJSON(state+"/installed-custom-lab", &meta) || meta["primaryService"] != "svc7" {
			t.Fatal("metadata")
		}
		for _, svc := range p.Services {
			if len(svc.Extra) != 1 || svc.Extra[0].Destination != "/media" {
				t.Fatal("bind")
			}
		}
		base := "/_core/installations/custom-lab"
		patch := func(name string, cpu float64, want int) {
			data, _ := json.Marshal(obj{"containerId": p.Services[name].ID, "cpuMax": cpu, "ramMaxMiB": 128, "revision": capacity()["revision"]})
			r := httptest.NewRequest("PATCH", base+"/resources", bytes.NewReader(data))
			r.SetPathValue("id", "custom-lab")
			w := httptest.NewRecorder()
			m.installations(w, r)
			if w.Code != want {
				t.Fatal(name, w.Code, w.Body.String())
			}
		}
		patch("svc7", 0.5, 200)
		patch("svc0", 0.25, 200)
		patch("svc0", capacity()["allocatableCpu"].(float64), 409)
		verify := func() {
			r := httptest.NewRequest("GET", base, nil)
			r.SetPathValue("id", "custom-lab")
			w := httptest.NewRecorder()
			m.installations(w, r)
			var result resourceState
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Limits == nil || result.Limits.CPU != 0.5 || result.ServiceLimits["svc0"].CPU != 0.25 || len(result.ServiceLimits) != 1 {
				t.Fatal(w.Code, w.Body.String())
			}
			for n, v := range map[string]installLimits{"svc7": *result.Limits, "svc0": result.ServiceLimits["svc0"]} {
				l, ok := m.currentLimits(ctx, p.Services[n].ID)
				if !ok || !l.matches(v) {
					t.Fatal(n, l)
				}
			}
		}
		verify()
		if atomicWrite(state+"/installed-custom-lab.limits", installLimits{0.25, 128, capacity()["revision"].(string)}) != nil {
			t.Fatal("legacy")
		}
		verify()
		patch("svc0", 0.25, 200)
		verify()
		t.Log("v52 per layanan, kapasitas, migrasi v51 dan Docker inspect sesuai")
		t.Log("8 layanan, 16 bind, TCP dan UDP")
		if deployGuest51("registry") {
			verifyRecreate53(t, m, p)
		}
	}
	base := "/_core/installations/custom-lab"
	if os.Getenv("HL_TEST_LIMITS") == "1" && !multi {
		var p resumePlan
		if !readJSON(state+"/resume-custom-lab", &p) {
			t.Fatal("Identitas")
		}
		id := p.Services["app"].ID
		probe := home + "/custom-lab/data/probe"
		if os.WriteFile(probe, []byte("42"), 0600) != nil {
			t.Fatal("Data")
		}
		payload, _ := json.Marshal(obj{"containerId": id, "cpuMax": 0.5, "ramMaxMiB": 128, "revision": capacity()["revision"]})
		req := httptest.NewRequest("PATCH", base+"/resources", bytes.NewReader(payload))
		req.SetPathValue("id", "custom-lab")
		result := httptest.NewRecorder()
		m.installations(result, req)
		if result.Code != 200 {
			t.Fatal("Batas", result.Code, result.Body.String())
		}
		for _, action := range []string{"stop", "start", "restart"} {
			req = httptest.NewRequest("POST", "/_core/containers/"+id+"/"+action, nil)
			req.SetPathValue("id", id)
			result = httptest.NewRecorder()
			m.docker(result, req)
			if result.Code != 200 {
				t.Fatal(action, result.Code)
			}
		}
		l, ok := m.currentLimits(ctx, id)
		data, _ := os.ReadFile(probe)
		if !ok || l.NanoCPUs != 500000000 || l.Memory != 128<<20 || string(data) != "42" {
			t.Fatal("Persistensi")
		}
		t.Log("CPU, RAM, data dan siklus hidup sesuai")
		if os.Getenv("HL_TEST_CONTAINER_PTY") == "1" {
			testContainerPTY42(t, a, m, mux, id)
		}
	}
	removeGuest51(t, m, base, home)
}
func removeGuest51(t *testing.T, m *module, base, home string) {
	r := httptest.NewRequest("GET", base+"/removal-plan", nil)
	r.SetPathValue("id", "custom-lab")
	w := httptest.NewRecorder()
	m.installations(w, r)
	var plan obj
	if json.Unmarshal(w.Body.Bytes(), &plan) != nil || plan["blocked"] != false {
		t.Fatal(w.Code, w.Body.String())
	}
	r = httptest.NewRequest("DELETE", base, nil)
	r.SetPathValue("id", "custom-lab")
	r.Header.Set("X-Confirm-Name", "custom-lab")
	r.Header.Set("X-Confirmation-Token", plan["confirmationToken"].(string))
	w = httptest.NewRecorder()
	if deployGuest51("remove51") {
		go m.installations(w, r)
		for i := 0; i < 200; i++ {
			var plan resumePlan
			if readJSON(m.dir+"/resume-custom-lab", &plan) && plan.Disabled {
				cut51(t, "REMOVE51-CUT")
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("tidak ada penanda")
	}
	m.installations(w, r)
	if w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, e := os.Stat(home + "/custom-lab"); !os.IsNotExist(e) {
		t.Fatal("installation remains")
	}
	t.Log("removed")
}

func verifyIcon52(t *testing.T, m *module) {
	var meta struct{ Icon string }
	if !readJSON(m.dir+"/installed-custom-lab", &meta) || meta.Icon == "" {
		t.Fatal("icon")
	}
	for _, path := range []string{"history", "active"} {
		w := httptest.NewRecorder()
		m.docker(w, httptest.NewRequest("GET", "/_core/deployments/"+path, nil))
		var out []obj
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || len(out) == 0 || out[0]["icon"] != meta.Icon {
			t.Fatal(path, w.Code)
		}
	}
	t.Log("Ikon PNG cocok pada riwayat dan daftar aktif")
}
