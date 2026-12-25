package httpapi

import (
	"context"
	"crypto/rand"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed all:layarrumah
var layarSource embed.FS

const layarID = "layarrumah"
const layarImage = "homelabs-layarrumah:local"
const layarNote = "Bioskop keluarga. Pilih video dari File Manager di HOME atau volume data terdaftar. Image dibangun lokal dari source tertanam saat pemasangan. Folder media dipasang hanya-baca. Login keluarga memakai nama pengguna yang diisi di formulir (bawaan keluarga) dan kata sandi keluarga; kata sandi admin wajib berbeda, minimal 8 karakter. VAAPI dipakai otomatis bila /dev/dri tersedia."

var layarDRI = "/dev/dri/renderD128"

func layarUsername(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "keluarga", true
	}
	if len(value) < 3 || len(value) > 32 {
		return "", false
	}
	for i, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || i > 0 && (r == '.' || r == '_' || r == '-') {
			continue
		}
		return "", false
	}
	return value, true
}

func layarPasswordOK(value string) bool {
	if len(value) < 8 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func (m *module) layarMedia(folder string) (string, bool) {
	folder = strings.TrimSpace(folder)
	if folder == "" {
		folder = "Files"
	}
	clean := filepath.Clean(folder)
	if clean == "." || filepath.IsAbs(clean) || strings.Contains(clean, "\\") {
		return "", false
	}
	parts := strings.Split(clean, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", false
		}
	}
	switch parts[0] {
	case "database", "backup", "restore", "Deployments", layarID:
		return "", false
	}
	if m.appFolder(parts[0]) {
		return "", false
	}
	path := m.home + "/" + clean
	info, e := os.Lstat(path)
	if e != nil || !info.IsDir() {
		return "", false
	}
	real, e := filepath.EvalSymlinks(path)
	if e != nil || real != path || identity(path).Mnt_id != identity(m.home).Mnt_id {
		return "", false
	}
	return path, true
}

func (in installRequest) layarValid(m *module) (string, bool) {
	if _, ok := layarUsername(in.InitialUsername); !ok || !layarPasswordOK(in.InitialPassword) || !layarPasswordOK(in.AdminPassword) || in.InitialPassword == in.AdminPassword {
		return "", false
	}
	return m.layarMedia(in.MediaFolder)
}

func (in *installRequest) layarExpand(media string) recipe {
	escape := func(value string) string { return strings.ReplaceAll(value, "$", "$$") }
	username, _ := layarUsername(in.InitialUsername)
	env := map[string]string{
		"APP_USER":       username,
		"APP_PASSWORD":   escape(in.InitialPassword),
		"ADMIN_PASSWORD": escape(in.AdminPassword),
		"COOKIE_SECURE":  "false",
		"MEDIA_DIR":      "/media",
		"DATA_DIR":       "/data",
		"ADDR":           ":8080",
	}
	row := obj{
		"build":        obj{"context": "./source"},
		"image":        layarImage,
		"restart":      "no",
		"security_opt": []string{"no-new-privileges=true"},
		"environment":  env,
		"volumes": []obj{
			bindData("./data/app", "/data")[0],
			{"type": "bind", "source": media, "target": "/media", "read_only": true, "bind": obj{"create_host_path": false}},
		},
		"ports":       []string{fmt.Sprintf("127.0.0.1:%d:8080/tcp", in.Port)},
		"healthcheck": obj{"test": []string{"CMD", "/bin/bash", "-ec", `exec 3<>/dev/tcp/127.0.0.1/8080; printf 'GET / HTTP/1.0\r\nHost: localhost\r\n\r\n' >&3; read -r proto status rest <&3; test "$$status" = 200`}, "interval": "5s", "timeout": "4s", "start_period": "20s", "retries": 24},
	}
	if info, e := os.Stat(layarDRI); e == nil && info.Mode()&os.ModeDevice != 0 {
		env["HWACCEL"] = "vaapi"
		row["devices"] = []string{"/dev/dri:/dev/dri"}
	}
	in.services = obj{"app": row}
	in.configs = nil
	in.bindings = []int{in.Port}
	in.udp = nil
	in.details = []string{"app · " + layarImage + " (dibangun lokal dari ./source) · login keluarga: nama pengguna " + username + " · /data, /media (hanya-baca dari " + media + ") · " + row["ports"].([]string)[0]}
	return recipe{layarImage, 8080, "/data"}
}

func extractLayarSource(dir string) bool {
	return extractLayarSourceTo(dir + "/source")
}

func extractLayarSourceTo(root string) bool {
	if os.Mkdir(root, 0700) != nil {
		return false
	}
	ok := true
	fs.WalkDir(layarSource, "layarrumah", func(path string, entry fs.DirEntry, e error) error {
		if e != nil {
			ok = false
			return e
		}
		rel := strings.TrimPrefix(path, "layarrumah")
		target := root + rel
		if entry.IsDir() {
			if rel != "" && os.Mkdir(target, 0700) != nil {
				ok = false
				return os.ErrInvalid
			}
			return nil
		}
		if strings.HasPrefix(rel, "/backend/") {
			target = strings.TrimSuffix(target, ".txt")
		}
		data, e := layarSource.ReadFile(path)
		if e != nil || os.WriteFile(target, data, 0600) != nil {
			ok = false
			return os.ErrInvalid
		}
		return nil
	})
	return ok && regular(root+"/Dockerfile") && regular(root+"/backend/main.go") && regular(root+"/frontend/package.json")
}

func syncLayarSource(dir string) bool {
	source := dir + "/source"
	info, e := os.Lstat(source)
	if e != nil && !os.IsNotExist(e) || e == nil && !info.IsDir() {
		return false
	}
	next := dir + "/.source-next-" + rand.Text()
	old := dir + "/.source-old-" + rand.Text()
	if !extractLayarSourceTo(next) {
		os.RemoveAll(next)
		return false
	}
	if e == nil && os.Rename(source, old) != nil {
		os.RemoveAll(next)
		return false
	}
	if os.Rename(next, source) != nil {
		if e == nil {
			os.Rename(old, source)
		}
		os.RemoveAll(next)
		return false
	}
	if e == nil {
		os.RemoveAll(old)
	}
	return syncDir(dir) == nil && regular(source+"/frontend/src/Family.tsx")
}

func (m *module) composeLayar(ctx context.Context, dir string, args ...string) error {
	files := []string{"-f", "compose.yaml"}
	if _, e := os.Lstat(dir + "/compose.override.yaml"); e == nil {
		state, ok := m.resources(ctx, layarID, m.dir+"/installed-"+layarID, "app")
		if !ok || !overrideAllowed(dir+"/compose.override.yaml", "app", state) {
			return os.ErrInvalid
		}
		files = append(files, "-f", "compose.override.yaml")
	} else if !os.IsNotExist(e) {
		return e
	}
	cmd := exec.CommandContext(ctx, "docker", append([]string{"--host", "unix://" + socket(), "compose", "--project-name", "homelabs-" + layarID}, append(files, args...)...)...)
	cmd.Dir = dir
	return cmd.Run()
}

func (m *module) updateLayar(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	if r.PathValue("id") != layarID || !m.owned(layarID) || socket() == "" {
		fail(w, 409, "Layar Rumah belum terpasang atau Docker Engine tidak tersedia.")
		return
	}
	if m.reserved == nil {
		m.reserved = map[string]bool{}
	}
	if m.reserved["update-"+layarID] {
		fail(w, 409, "Pembaruan Layar Rumah sedang berjalan.")
		return
	}
	dir := m.appDir(layarID)
	plan, installed, ok := m.movedCandidate(layarID)
	service, exists := plan.Services["app"]
	if !ok || !exists || len(plan.Services) != 1 {
		fail(w, 409, "Identitas instalasi Layar Rumah perlu diperiksa.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	rows, e := m.containers(ctx)
	cancel()
	if e != nil {
		engineUnavailable(w)
		return
	}
	var current obj
	for _, row := range rows {
		if row["project"] == "homelabs-"+layarID {
			if current != nil || row["service"] != "app" || row["id"] != service.ID {
				fail(w, 409, "Container Layar Rumah tidak cocok dengan catatan instalasi.")
				return
			}
			current = row
		}
	}
	if current == nil || current["state"] == "restarting" || current["state"] == "dead" {
		fail(w, 409, "Container Layar Rumah belum dapat diperbarui dari status saat ini.")
		return
	}
	manifest := digest(dir + "/compose.yaml")
	inode := identity(dir).Ino
	enabled := service.Enabled
	firewall := m.openDeployFirewall(context.Background(), layarID, m.installedFirewallPorts(layarID))
	installed["firewall"] = firewall
	job := rand.Text()
	file := m.dir + "/job-" + job
	started := time.Now()
	entries := []obj{}
	progress := func(phase, state string, cancelable, retry bool) bool {
		entries = append(entries, obj{"text": phase, "elapsed": int(time.Since(started).Seconds())})
		done := len(entries) - 1
		if state == "ready" {
			done = 4
		}
		return atomicWrite(file, obj{"kind": "deployment", "state": state, "app": layarID, "phase": phase, "events": entries, "completed": done, "total": 4, "cancelable": cancelable, "retry": retry}) == nil
	}
	if !progress("Menyiapkan source Layar Rumah", "running", true, false) {
		fail(w, 503, "Jurnal pembaruan gagal dibuat.")
		return
	}
	m.reserved["update-"+layarID] = true
	jobCtx, stop := context.WithTimeout(context.Background(), 45*time.Minute)
	m.cancel[job] = stop
	go func() {
		defer stop()
		problem := "Pembaruan Layar Rumah gagal. Periksa internet, Docker Engine, dan log container."
		success := syncLayarSource(dir) && m.owned(layarID) && digest(dir+"/compose.yaml") == manifest && identity(dir).Ino == inode
		if success && progress("Membangun image Layar Rumah", "running", true, false) {
			output, e := dockerCapture(jobCtx, dir, "compose", "--project-name", "homelabs-"+layarID, "-f", "compose.yaml", "config", "-q")
			success = e == nil
			if !success {
				problem = layarBuildProblem(output, e)
			} else {
				output, e = buildLayarImage(jobCtx, dir)
				success = e == nil
				if !success {
					problem = layarBuildProblem(output, e)
				}
			}
		} else {
			success = false
		}
		m.lock.Lock()
		delete(m.cancel, job)
		if success && jobCtx.Err() == nil && m.owned(layarID) && digest(dir+"/compose.yaml") == manifest && identity(dir).Ino == inode {
			success = progress("Membuat ulang container Layar Rumah", "running", false, false)
			if success {
				args := []string{"up", "-d", "--wait", "--force-recreate", "--no-deps", "app"}
				if !enabled {
					args = []string{"up", "--no-start", "--force-recreate", "--no-deps", "app"}
				}
				recreateCtx, recreateCancel := context.WithTimeout(context.Background(), 5*time.Minute)
				success = m.composeLayar(recreateCtx, dir, args...) == nil
				recreateCancel()
			}
			rows, e := m.containers(context.Background())
			var next obj
			if e == nil {
				for _, row := range rows {
					if row["project"] == "homelabs-"+layarID {
						if next != nil || row["service"] != "app" {
							next = nil
							break
						}
						next = row
					}
				}
			}
			identified := false
			if next != nil {
				containerID, _ := next["id"].(string)
				inspect, valid := m.inspectContainer(context.Background(), layarID, "app", containerID)
				state, _ := next["state"].(string)
				if valid && validBinds(service, inspect.Mounts) && (!enabled || state == "running") && (enabled || state == "created" || state == "exited") {
					service.ID = containerID
					service.Missing = ""
					service.Attempt = ""
					plan.Services["app"] = service
					identified = m.writeMovedIdentity(layarID, plan, installed)
				}
			}
			if success && identified {
				var saved struct {
					Limits        *installLimits
					ServiceLimits map[string]installLimits
				}
				readJSON(m.dir+"/installed-"+layarID, &saved)
				success = m.installedLimits(context.Background(), layarID, installRequest{Limits: saved.Limits, ServiceLimits: saved.ServiceLimits})
			} else {
				success = false
			}
		} else {
			success = false
		}
		delete(m.reserved, "update-"+layarID)
		state := "failed"
		phase := problem
		if jobCtx.Err() == context.Canceled {
			state = "cancelled"
			phase = "Pembaruan Layar Rumah dibatalkan"
		} else if success {
			state = "ready"
			phase = "Layar Rumah diperbarui"
			m.record("Layar Rumah diperbarui", layarID)
			m.checkSoon()
		}
		progress(phase, state, false, state != "ready")
		m.lock.Unlock()
	}()
	send(w, obj{"jobId": job})
}

func resolveBind(dir, source string) string {
	if filepath.IsAbs(source) {
		return filepath.Clean(source)
	}
	return filepath.Join(dir, source)
}

func (m *module) bindAllowed(id, dir, source, target string) bool {
	root := dir + "/data"
	if source == root || filepath.Dir(source) == root {
		return true
	}
	if id != layarID || target != "/media" || !strings.HasPrefix(source, m.home+"/") {
		return false
	}
	_, ok := m.layarMedia(strings.TrimPrefix(source, m.home+"/"))
	return ok
}
