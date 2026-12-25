package httpapi

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed apps.json
var catalog []byte

type plan struct {
	Owner, Source string
	Until         time.Time
}

func (m *module) consume(id string, r *http.Request, src string) bool {
	p := m.plans[id]
	if p.Owner != token(r) || p.Source != src || p.Until.Before(time.Now()) {
		return false
	}
	delete(m.plans, id)
	return true
}

type recipe struct {
	Image string
	Port  int
	Data  string
}
type app struct {
	Note         string   `json:"note"`
	Images       []string `json:"images"`
	Port         int      `json:"port"`
	Locked       bool     `json:"locked"`
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Ready        bool     `json:"ready"`
	Installed    bool     `json:"installed"`
	Native       bool     `json:"native"`
	NativeBinary bool     `json:"nativeBinary"`
	Setup        []string `json:"setup,omitempty"`
	Blocked      string   `json:"blocked,omitempty"`
}

var pinned = regexp.MustCompile("^[a-z0-9][a-z0-9._/-]*@sha256:[a-f0-9]{64}$")
var dataPath = regexp.MustCompile("^(/[A-Za-z0-9_-]+)+$")

func (m *module) recipe(id string) (recipe, bool) {
	var x recipe
	if !safeName.MatchString(id) {
		return x, false
	}
	b, e := os.ReadFile(m.dir + "/recipes/" + id + ".json")
	ok := e == nil && json.Unmarshal(b, &x) == nil && pinned.MatchString(x.Image) && x.Port > 0 && x.Port <= 65535 && dataPath.MatchString(x.Data)
	return x, ok
}
func engineUnavailable(w http.ResponseWriter) {
	fail(w, 503, "Docker Engine tidak tersedia. Periksa socket dan izin layanan.")
}

type engineError struct {
	Status  int
	Message string
}

func (e *engineError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("Docker Engine %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("Docker Engine menolak operasi (%d)", e.Status)
}
func engineStatus(err error) int {
	var target *engineError
	if errors.As(err, &target) {
		return target.Status
	}
	return 0
}
func socket() string {
	if p := os.Getenv("HL_DOCKER_SOCKET"); strings.HasPrefix(p, "/") {
		return p
	}
	if r := os.Getenv("XDG_RUNTIME_DIR"); strings.HasPrefix(r, "/") {
		if st, e := os.Stat(r + "/docker.sock"); e == nil && st.Mode()&os.ModeSocket != 0 {
			return r + "/docker.sock"
		}
	}
	if st, e := os.Stat("/run/docker.sock"); e == nil && st.Mode()&os.ModeSocket != 0 {
		return "/run/docker.sock"
	}
	return ""
}
func engine(ctx context.Context, method, path string) ([]byte, error) {
	if socket() == "" {
		return nil, &engineError{Status: 503, Message: "Docker belum diaktifkan"}
	}
	timeout := 20 * time.Second
	if method == http.MethodPost && strings.HasPrefix(path, "/containers/") && (strings.HasSuffix(path, "/start") || strings.HasSuffix(path, "/stop") || strings.HasSuffix(path, "/restart") || strings.HasSuffix(path, "/unpause")) {
		timeout = time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket())
	}}}
	req, e := http.NewRequestWithContext(ctx, method, "http://docker"+path, nil)
	if e != nil {
		return nil, e
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		var body struct{ Message string }
		b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		json.Unmarshal(b, &body)
		message := strings.TrimSpace(body.Message)
		if len(message) > 512 {
			message = message[:512]
		}
		return nil, &engineError{Status: res.StatusCode, Message: message}
	}
	if strings.HasPrefix(path, "/containers/") && strings.Contains(path, "/logs?stdout=1&stderr=1&timestamps=1&") {
		return readLogTail(res.Body)
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20))
}

type container struct {
	Created int64
	Ports   []struct {
		IP                      string
		PublicPort, PrivatePort int
		Type                    string
	}
	ImageID              string
	ID                   string
	Names                []string
	Image, State, Status string
	Labels               map[string]string
}

func (m *module) containers(ctx context.Context) ([]obj, error) {
	b, e := m.engine(ctx, "GET", "/containers/json?all=true")
	if e != nil {
		return nil, e
	}
	var rows []container
	if e = json.Unmarshal(b, &rows); e != nil {
		return nil, e
	}
	out := []obj{}
	candidates := map[string]resumePlan{}
	candidateOK := map[string]bool{}
	for _, c := range rows {
		if len(c.Names) == 0 {
			continue
		}
		project := c.Labels["com.docker.compose.project"]
		id := strings.TrimPrefix(project, "homelabs-")
		managed := strings.HasPrefix(project, "homelabs-") && m.owned(id)
		ports := []int{}
		for _, p := range c.Ports {
			if p.PublicPort > 0 {
				ports = append(ports, p.PublicPort)
			}
		}
		sort.Ints(ports)
		service := c.Labels["com.docker.compose.service"]
		if managed {
			var plan resumePlan
			managed = readJSON(m.dir+"/resume-"+id, &plan) && !plan.Disabled && plan.Services[service].ID == c.ID
		}
		recoverable := false
		if !managed && strings.HasPrefix(project, "homelabs-") {
			candidate, seen := candidates[id]
			if !seen {
				var ok bool
				candidate, _, ok = m.movedCandidate(id)
				candidates[id] = candidate
				candidateOK[id] = ok
			}
			recoverable = candidateOK[id] && m.recoverableContainer(ctx, id, service, c.ID, candidate)
		}
		out = append(out, obj{"created": c.Created, "ports": ports, "id": c.ID, "imageID": c.ImageID, "name": strings.TrimPrefix(c.Names[0], "/"), "image": c.Image, "state": c.State, "status": c.Status, "managed": managed, "recoverable": recoverable, "project": project, "service": c.Labels["com.docker.compose.service"]})
	}
	return out, nil
}
func (m *module) docker(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	id := r.PathValue("id")
	switch {
	case path == "/_core/deployments/options":
		w.Header().Set("Cache-Control", "no-store")
		send(w, obj{"bindAddresses": []string{"127.0.0.1"}, "networkDrivers": []string{"bridge"}, "devices": []obj{}, "revision": m.customRevision(), "enabled": m.ready() && socket() != "" && os.Getenv("HL_CUSTOM") == "1", "bind": "127.0.0.1", "maxServices": 8})
		return
	case strings.HasPrefix(path, "/_core/apps"):
		var apps []app
		json.Unmarshal(catalog, &apps)
		ready, hasSocket := m.ready(), socket() != ""
		describe := func(a app) app {
			if spec, native := nativeApps[a.ID]; native {
				a.Native = true
				a.Port = spec.Port
				a.Note = spec.Note
				a.Setup = spec.Setup
				a.NativeBinary = nativeBinary(m, a.ID) != "" && (a.ID != "qucloud" || qucloudWebDir(nativeBinary(m, a.ID)) != "")
				a.Ready = ready && (a.NativeBinary || a.ID == "qucloud")
			} else if a.ID == layarID {
				a.Port = 8080
				a.Note = layarNote
				a.Images = []string{layarImage}
				a.Locked = true
				a.Setup = []string{"familyPassword", "adminPassword", "mediaFolder"}
				a.Ready = hasSocket && ready
			} else {
				_, ok := m.recipe(a.ID)
				t := templates[a.ID]
				_, locked := m.locks(a.ID)
				a.Port = t.Port
				a.Note = t.Note
				a.Locked = locked
				for _, s := range t.Services {
					a.Images = append(a.Images, s.Image)
				}
				sort.Strings(a.Images)
				a.Ready = (locked || ok && a.Category != "Database") && hasSocket && ready
			}
			a.Installed = regular(m.dir + "/installed-" + a.ID)
			if !a.Ready && !a.Installed {
				switch {
				case !ready:
					a.Blocked = "Volume HOME belum aktif. Selesaikan pendaftaran HOME di Pengaturan, lalu buka katalog lagi."
				case a.Native && !a.NativeBinary && a.ID != "qucloud":
					a.Blocked = "Biner native belum tersedia di server. Update Home Labs dari rilis resmi, lalu ulangi."
				case !a.Native && !hasSocket:
					a.Blocked = "Docker belum terdeteksi panel. Pastikan Docker Engine berjalan (systemctl status docker), lalu muat ulang katalog."
				default:
					a.Blocked = "Resep aplikasi ini belum terverifikasi untuk arsitektur server ini."
				}
			}
			return a
		}
		if id != "" {
			for _, a := range apps {
				if a.ID == id {
					send(w, describe(a))
					return
				}
			}
		} else {
			for i, a := range apps {
				apps[i] = describe(a)
			}
			send(w, apps)
			return
		}
	case strings.HasPrefix(path, "/_core/containers") || strings.HasSuffix(path, "/active"):
		rows, e := m.containers(r.Context())
		var native []obj
		if strings.HasSuffix(path, "/active") {
			native = m.activeNative(r.Context())
		}
		if e != nil && len(native) == 0 {
			engineUnavailable(w)
			return
		}
		if strings.HasSuffix(path, "/active") {
			counts := map[string]int{}
			icons := map[string]string{}
			out := append([]obj{}, native...)
			for _, c := range rows {
				if c["state"] == "running" && c["project"] != "" {
					name := c["project"].(string)
					counts[name]++
					if c["managed"] == true && strings.HasPrefix(name, "homelabs-custom-") {
						if _, seen := icons[name]; !seen {
							id := strings.TrimPrefix(name, "homelabs-")
							icons[name] = ""
							var saved struct{ Icon string }
							if m.owned(id) && readJSON(m.dir+"/installed-"+id, &saved) {
								icons[name] = saved.Icon
							}
						}
					}
				}
			}
			for n, k := range counts {
				out = append(out, obj{"name": n, "count": k, "containers": k, "icon": icons[n]})
			}
			projectLabels(out)
			m.projectURLs(r.Context(), out, rows)
			send(w, out)
			return
		}
		if id == "" {
			send(w, rows)
			return
		}
		for _, c := range rows {
			if c["id"] != id {
				continue
			}
			if r.Method == "GET" {
				send(w, c)
				return
			}
			if c["managed"] != true && c["recoverable"] != true || !m.ready() {
				fail(w, 403, "Kontrol tidak diizinkan.")
				return
			}
			m.lock.Lock()
			defer m.lock.Unlock()
			action := path[strings.LastIndex(path, "/"):]
			recreated := false
			if c["managed"] != true || action != "/stop" && m.staleContainerBinds(r.Context(), c) {
				project, _ := c["project"].(string)
				service, _ := c["service"].(string)
				ok, done := m.reconcileMoved(r.Context(), strings.TrimPrefix(project, "homelabs-"), service, action)
				recreated = done
				if !ok {
					fail(w, 409, "Container belum dapat dibuat ulang di lokasi HOME saat ini. Periksa identitas instalasi, data, dan Docker Engine.")
					return
				}
				rows, e = m.containers(r.Context())
				if e != nil {
					engineUnavailable(w)
					return
				}
				c = nil
				for _, row := range rows {
					if row["project"] == project && row["service"] == service {
						c = row
					}
				}
				if c == nil || c["managed"] != true {
					fail(w, 409, "Identitas container hasil rekonsiliasi belum terverifikasi.")
					return
				}
				id = c["id"].(string)
			}
			if blocked, unavailable := m.dependencyGate(r.Context(), c, rows, action); unavailable {
				engineUnavailable(w)
				return
			} else if blocked != "" {
				fail(w, 409, blocked)
				return
			}
			snapshot := m.snapshotIntent(c)
			if !m.intent(c, action, action == "/stop") {
				fail(w, 409, "Periksa identitas instalasi dan data.")
				return
			}
			steps := []string{action}
			if recreated {
				steps = nil
			} else if c["state"] == "paused" {
				steps = []string{"/unpause", action}
			}
			for _, step := range steps {
				if _, e = m.engine(r.Context(), "POST", "/containers/"+id+step); e == nil || engineStatus(e) == 304 || step == "/unpause" {
					continue
				}
				if action == "/stop" && !m.restoreIntent(c, snapshot) {
					m.record("Kebijakan boot belum pulih", strings.TrimPrefix(c["project"].(string), "homelabs-")+"/"+c["service"].(string))
				}
				switch engineStatus(e) {
				case 404:
					fail(w, 404, "Container tidak ditemukan.")
				case 409:
					fail(w, 409, "Container tidak dapat diubah dari status saat ini.")
				case 0, 503:
					engineUnavailable(w)
				default:
					fail(w, 502, "Operasi gagal.")
				}
				return
			}
			if action != "/stop" && !m.intent(c, action, true) {
				fail(w, 503, "Container aktif. Gagal menyimpan kebijakan boot.")
				return
			}
			send(w, obj{"ok": true})
			return
		}
	case strings.HasSuffix(path, "/history"):
		history := m.history()
		projectLabels(history)
		send(w, history)
		return
	case strings.HasPrefix(path, "/_core/jobs/"):
		if safeName.MatchString(id) {
			var job obj
			b, _ := os.ReadFile(m.dir + "/job-" + id)
			if json.Unmarshal(b, &job) == nil {
				send(w, job)
				return
			}
		}
	default:
		m.deploy(w, r)
		return
	}
	fail(w, 404, "Tidak ditemukan.")
}
func (m *module) history() []obj {
	rows := []obj{}
	b, _ := os.ReadFile(m.dir + "/history")
	json.Unmarshal(b, &rows)
	return rows
}
func compose(ctx context.Context, dir, id string, args ...string) error {
	cmd := exec.CommandContext(ctx, "docker", append([]string{"--host", "unix://" + socket(), "compose", "--project-name", "homelabs-" + id, "-f", "compose.yaml"}, args...)...)
	cmd.Dir = dir
	return cmd.Run()
}
func pullDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	return time.Duration(3<<(attempt-1)) * time.Second
}

func pullCompose(ctx context.Context, dir, id string, locked bool) error {
	args := []string{"pull"}
	if locked {
		args = append(args, "--policy", "missing")
	}
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(pullDelay(attempt)):
			}
		}
		if err = compose(ctx, dir, id, args...); err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return err
}

var dataGrants = map[string]uint32{"pgadmin4": 5050, "gitea": 1000, "pihole": 1000, "jellyfin": 1500}

func grantedData(id string, locked bool, dir string) bool {
	if !locked {
		return true
	}
	uid, ok := dataGrants[id]
	if !ok {
		return true
	}
	return grantDataUID(dir+"/data/app", uid)
}

const filebrowserConfig = "http:\n  port: 80\nserver:\n  sources:\n    - path: /folder\nauth:\n  methods:\n    password:\n      enabled: true\n      signup: false\n"

func prepareFilebrowser(id, dir string) bool {
	if id != "filebrowserquantum" {
		return true
	}
	path := dir + "/data/app/config.yaml"
	if _, err := os.Lstat(path); err != nil {
		if !os.IsNotExist(err) || os.WriteFile(path, []byte(filebrowserConfig), 0644) != nil {
			return false
		}
	}
	if os.Chmod(path, 0644) != nil {
		return false
	}
	return os.Chmod(dir+"/data/app", 0777) == nil && os.Chmod(dir+"/data/app-1", 0777) == nil
}

func composeProblem(output, secret string) string {
	clean := ansiPattern.ReplaceAllString(output, "")
	if secret != "" {
		clean = strings.ReplaceAll(clean, secret, "***")
	}
	detail := ""
	for _, line := range strings.Split(clean, "\n") {
		line = strings.TrimSpace(line)
		if i := strings.Index(line, " | "); i >= 0 && i < 40 {
			line = strings.TrimSpace(line[i+3:])
		}
		low := strings.ToLower(line)
		if line == "" || strings.Contains(low, "password") && !strings.Contains(low, "[fatal]") {
			continue
		}
		for _, marker := range []string{"[fatal]", "[error]", "error", "failed", "permission denied", "no such", "cannot", "denied", "exit code"} {
			if strings.Contains(low, marker) {
				detail = line
				break
			}
		}
	}
	if len(detail) > 300 {
		detail = detail[:300]
	}
	if detail == "" {
		return "Layanan belum siap. Periksa log dan volume sebelum memasang ulang."
	}
	return "Layanan belum siap: " + detail + " Periksa log dan volume sebelum memasang ulang."
}

func (m *module) customRevision() string {
	return fingerprint([]any{stamp(m.home), capacity(), os.Getenv("HL_CUSTOM"), socket()})
}
func (m *module) deploy(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	var in installRequest
	if !decodeDeployment(w, r, &in) {
		fail(w, 400, "Input tidak valid.")
		return
	}
	repeat := ""
	if key := r.Header.Get("Idempotency-Key"); key != "" && !strings.HasSuffix(r.URL.Path, "/validate") {
		if key != in.PlanID || !safeName.MatchString(key) {
			fail(w, 422, "Gunakan kunci rencana instalasi.")
			return
		}
		repeat = m.dir + "/deployment-" + fingerprint([]string{token(r), key})
		var previous struct{ Job, Hash string }
		if readJSON(repeat, &previous) {
			if previous.Hash != in.requestHash() || !safeName.MatchString(previous.Job) || !regular(m.dir+"/job-"+previous.Job) {
				fail(w, 409, "Rencana sudah digunakan.")
				return
			}
			send(w, obj{"jobId": previous.Job})
			return
		}
	}
	original := in.requestHash()
	id := in.AppID
	if _, native := nativeApps[id]; native {
		m.deployNative(w, r, in)
		return
	}
	if id != "custom" && (len(in.ServiceLimits) > 0 || in.PrimaryService != "" || in.OptionsRevision != "") {
		fail(w, 422, "Periksa jenis instalasi.")
		return
	}
	if id == "custom" && in.OptionsRevision != "" && in.OptionsRevision != m.customRevision() {
		fail(w, 409, "Pilihan server berubah. Periksa kembali formulir.")
		return
	}
	x, ok := m.recipe(id)
	var apps []app
	json.Unmarshal(catalog, &apps)
	allowed := false
	for _, a := range apps {
		if a.ID == id && a.Category != "Database" {
			allowed = true
		}
	}
	pins, locked := m.locks(id)
	if id != layarID && (in.InitialUsername != "" || in.AdminPassword != "" || in.MediaFolder != "") {
		fail(w, 422, "Periksa formulir pemasangan.")
		return
	}
	if id == layarID {
		media, valid := in.layarValid(m)
		if !valid {
			fail(w, 422, "Isi nama pengguna keluarga (bawaan keluarga), kata sandi keluarga dan admin yang berbeda (minimal 8 karakter), dan folder media yang ada di HOME, contoh Files.")
			return
		}
		x, ok, allowed = in.layarExpand(media), true, true
	}
	if in.InitialPassword != "" && id != layarID && (!locked || !initialPasswordApp(id) || !installPassword.MatchString(in.InitialPassword) || strings.Contains(in.InitialPassword, "$")) {
		fail(w, 422, "Kata sandi awal admin harus berisi 12–128 karakter ASCII tanpa spasi atau tanda dolar.")
		return
	}
	if locked {
		x, ok = in.expand(id, pins, false)
		allowed = true
	}
	if id == "custom" && os.Getenv("HL_CUSTOM") == "1" {
		x, ok = in.custom()
		allowed = true
		id = "custom-" + in.Name
	}
	if !in.validLimits(capacity()) {
		fail(w, 409, "Kapasitas berubah. Periksa kembali batas CPU dan RAM.")
		return
	}
	if !allowed || !ok || !m.ready() || socket() == "" || in.Port < 1024 || in.Port > 65535 {
		fail(w, 422, "Periksa templat, volume dan port.")
		return
	}
	dir := m.appDir(id)
	if dbFolders[id] != "" && m.folder("database") == "" {
		w.WriteHeader(503)
		return
	}
	if !m.reclaimLeftover(id, dir, true) {
		fail(w, 409, "Folder instalasi sudah ada dan masih dipakai instalasi aktif. Lepas aplikasi dulu bila ingin memasang ulang.")
		return
	}
	addr := "127.0.0.1:" + strconv.Itoa(in.Port)
	for _, port := range in.udp {
		c, e := net.ListenPacket("udp4", "127.0.0.1:"+strconv.Itoa(port))
		if e != nil {
			fail(w, 409, "Port UDP sudah digunakan.")
			return
		}
		c.Close()
	}
	if len(in.bindings) == 0 && len(in.udp) == 0 {
		in.bindings = []int{in.Port}
	}
	for _, port := range in.bindings {
		l, e := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if e != nil {
			fail(w, 409, "Port sudah digunakan.")
			return
		}
		l.Close()
	}
	if _, e := m.engine(r.Context(), "GET", "/_ping"); e != nil {
		fail(w, 503, "Docker Engine tidak terhubung.")
		return
	}
	keys := in.portKeys()
	if !m.portsFree(r.Context(), keys) {
		fail(w, 409, "Periksa port Docker dan pemasangan lain yang sedang berjalan.")
		return
	}
	source := fmt.Sprintf("%q/%q/%d/%q/%q", id, x.Image, x.Port, x.Data, addr) + fingerprint(in.services) + fingerprint(in.configs) + fingerprint(in.Limits) + fingerprint([]string{in.primary, in.OptionsRevision, in.icon})
	if strings.HasSuffix(r.URL.Path, "/validate") {
		key := rand.Text()
		m.plans[key] = plan{token(r), source, time.Now().Add(2 * time.Minute)}
		send(w, obj{"planId": key, "image": x.Image, "folder": dir, "bind": addr, "data": x.Data, "containerPort": x.Port, "limits": in.Limits, "services": in.details})
		return
	}
	if !m.consume(in.PlanID, r, source) || !m.ready() || os.Mkdir(dir, 0700) != nil {
		fail(w, 409, "Validasi ulang instalasi.")
		return
	}
	if locked {
		in.expand(id, pins, true)
	}
	spec := obj{"services": obj{"app": obj{"image": x.Image, "restart": "no", "ports": []string{addr + ":" + strconv.Itoa(x.Port)}, "volumes": bindData("./data", x.Data), "security_opt": []string{"no-new-privileges=true"}}}}
	if len(in.services) > 0 {
		spec["services"] = in.services
	}
	if len(in.configs) > 0 {
		spec["configs"] = in.configs
	}
	in.bound(spec)
	job := rand.Text()
	file := m.dir + "/job-" + job
	started := time.Now()
	entries := []obj{}
	phases := 5
	if connectorPath(id) != "" {
		phases++
	}
	draft := ""
	firewall := firewallRecord{}
	progress := func(phase, state string, cancellable, retry bool) bool {
		entries = append(entries, obj{"text": phase, "elapsed": int(time.Since(started).Seconds())})
		done := len(entries) - 1
		if state == "ready" {
			done = phases
		}
		return atomicWrite(file, obj{"kind": "deployment", "draft": draft, "state": state, "app": id, "phase": phase, "events": entries, "completed": done, "total": phases, "cancelable": cancellable, "retry": retry, "limits": in.Limits, "firewall": firewall}) == nil
	}
	if os.Mkdir(dir+"/data", 0700) != nil || os.Mkdir(dir+"/config", 0700) != nil || atomicWrite(dir+"/compose.yaml", spec) != nil || !progress("Menyiapkan penyimpanan", "running", false, false) {
		fail(w, 500, "Persiapan gagal.")
		return
	}
	if id == layarID && !extractLayarSource(dir) {
		retry := m.discardStage(m.staged(dir, digest(dir+"/compose.yaml"), spec))
		atomicWrite(file, obj{"state": "failed", "app": id, "retry": retry})
		fail(w, 500, "Source Layar Rumah gagal disiapkan.")
		return
	}
	if !prepareData(dir, spec) || !prepareFilebrowser(id, dir) || !grantedData(id, locked, dir) {
		retry := m.discardStage(m.staged(dir, digest(dir+"/compose.yaml"), spec))
		atomicWrite(file, obj{"state": "failed", "app": id, "retry": retry})
		fail(w, 503, "Persiapan data gagal. Periksa ruang dan izin ACL volume.")
		return
	}
	manifest := digest(dir + "/compose.yaml")
	stage := m.staged(dir, manifest, spec)
	draft = m.draftProof(job, id, dir)
	if repeat != "" && atomicWrite(repeat, obj{"job": job, "hash": original}) != nil {
		retry := m.discardStage(stage)
		atomicWrite(file, obj{"state": "failed", "app": id, "retry": retry})
		fail(w, 503, "Pencatatan rencana gagal.")
		return
	}
	duration := 15 * time.Minute
	if id == "paperlessngx" || id == "homeassistant" {
		duration = 32 * time.Minute
	}
	if id == layarID {
		duration = 45 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	m.cancel[job] = cancel
	if m.reserved == nil {
		m.reserved = map[string]bool{}
	}
	for _, key := range keys {
		m.reserved[key] = true
	}
	firewallPorts := []firewallPort{}
	for _, port := range in.bindings {
		firewallPorts = append(firewallPorts, firewallPort{port, "tcp"})
	}
	for _, port := range in.udp {
		firewallPorts = append(firewallPorts, firewallPort{port, "udp"})
	}
	if len(firewallPorts) == 0 {
		firewallPorts = append(firewallPorts, firewallPort{in.Port, "tcp"})
	}
	firewall = m.openDeployFirewall(context.Background(), id, firewallPorts)
	if firewall.Backend != "none" && firewall.Backend != "off" {
		phases++
		entries = append(entries, obj{"text": firewall.Status, "elapsed": int(time.Since(started).Seconds())})
	}
	go func() {
		defer cancel()
		fetchPhase := "Mengunduh image"
		if id == layarID {
			fetchPhase = "Membangun image lokal"
		}
		buildProblem := ""
		fetch := func() bool {
			if id == layarID {
				output, e := buildLayarImage(ctx, dir)
				if e != nil {
					buildProblem = layarBuildProblem(output, e)
				}
				return e == nil
			}
			return pullCompose(ctx, dir, id, locked) == nil
		}
		configOK := func() bool {
			if id != layarID {
				return compose(ctx, dir, id, "config", "-q") == nil
			}
			output, e := dockerCapture(ctx, dir, "compose", "--project-name", "homelabs-"+id, "-f", "compose.yaml", "config", "-q")
			if e != nil {
				buildProblem = layarBuildProblem(output, e)
			}
			return e == nil
		}
		checked := manifest != "" && m.ready() && progress("Memeriksa konfigurasi", "running", true, false) && configOK() && ctx.Err() == nil && progress(fetchPhase, "running", true, false) && fetch()
		m.lock.Lock()
		delete(m.cancel, job)
		launch := checked && ctx.Err() == nil && m.sameStage(stage)
		if launch {
			launch = progress("Menjalankan layanan dan memeriksa kesehatan", "running", false, false)
		}
		m.lock.Unlock()
		problem := "Pemasangan gagal. Periksa konfigurasi dan akses registry."
		if id == layarID && buildProblem != "" {
			problem = buildProblem
		}
		if launch {
			problem = "Layanan belum siap. Periksa log dan volume sebelum memasang ulang."
		}
		success := launch && ctx.Err() == nil && m.sameStage(stage) && compose(ctx, dir, id, "up", "-d", "--wait") == nil
		if launch && !success && ctx.Err() == nil {
			logCtx, logCancel := context.WithTimeout(context.Background(), 30*time.Second)
			output, _ := dockerCapture(logCtx, dir, "compose", "--project-name", "homelabs-"+id, "-f", "compose.yaml", "logs", "--no-color", "--tail", "80")
			logCancel()
			problem = composeProblem(output, in.InitialPassword)
		}
		if endpoint := connectorPath(id); success && endpoint != "" {
			problem = "Layanan belum merespons pada port lokal. Periksa jaringan dan log aplikasi."
			success = progress("Memeriksa koneksi layanan", "running", false, false) && connectorReady(ctx, in.Port, endpoint)
		}
		m.lock.Lock()
		defer m.lock.Unlock()
		for _, key := range keys {
			delete(m.reserved, key)
		}
		state := "failed"
		if ctx.Err() == context.Canceled {
			state = "cancelled"
		}
		if success {
			problem = "Identitas atau batas layanan belum dapat dikonfirmasi. Periksa instalasi."
		}
		if success && progress("Memeriksa identitas dan batas layanan", "running", false, false) && m.sameStage(stage) && m.capture(ctx, id, manifest, spec) && m.installedLimits(ctx, id, in) && atomicWrite(m.dir+"/installed-"+id, obj{"job": job, "port": in.Port, "icon": in.icon, "primaryService": in.primary, "serviceLimits": in.ServiceLimits, "limits": in.Limits, "manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino, "id": id, "firewall": firewall}) == nil {
			state = "ready"
			m.checkSoon()
		}
		if state != "ready" {
			if closed := m.closeDeployFirewall(context.Background(), id, firewall); closed != "" {
				entries = append(entries, obj{"text": closed, "elapsed": int(time.Since(started).Seconds())})
			}
		}
		m.addDeployment(obj{"name": id, "icon": in.icon, "limits": in.Limits, "ok": state == "ready", "at": time.Now().Unix()})
		retry := false
		if state != "ready" {
			if launch {
				downCtx, downCancel := context.WithTimeout(context.Background(), 2*time.Minute)
				compose(downCtx, dir, id, "down")
				downCancel()
			}
			retry = m.discardStage(stage) || m.moveStageAside(stage)
		}
		if ctx.Err() == context.DeadlineExceeded {
			problem = "Waktu pemasangan habis. Periksa status layanan dan volume."
		} else if state == "failed" && !retry && !m.sameStage(stage) {
			problem = "Identitas penyimpanan atau konfigurasi berubah. Periksa volume sebelum melanjutkan."
		}
		result := map[string]string{"ready": "Terpasang", "failed": problem, "cancelled": "Pemasangan dibatalkan"}
		if !progress(result[state], state, false, retry) {
			m.record("Periksa jurnal instalasi", id)
		}
	}()
	send(w, obj{"jobId": job})
}
