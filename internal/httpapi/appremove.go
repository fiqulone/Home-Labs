package httpapi

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func removalMode(r *http.Request) string {
	mode := r.URL.Query().Get("mode")
	if r.Method == "DELETE" {
		mode = r.Header.Get("X-Removal-Mode")
	}
	if mode == "" {
		return "permanent"
	}
	if mode == "permanent" || mode == "keep-data" {
		return mode
	}
	return ""
}

func (m *module) removalPlanExtra(id, dir, mode string) obj {
	ports := []string{}
	for _, p := range m.installedFirewallPorts(id) {
		ports = append(ports, strconv.Itoa(p.Port)+"/"+p.Proto)
	}
	return obj{"mode": mode, "folder": dir, "ports": ports, "dataDeleted": mode == "permanent"}
}

func keptDataDir(dir string) string {
	base := dir + ".dilepas-" + strconv.FormatInt(time.Now().Unix(), 10)
	candidate := base
	for i := 2; ; i++ {
		if _, e := os.Lstat(candidate); os.IsNotExist(e) {
			return candidate
		}
		candidate = base + "-" + strconv.Itoa(i)
	}
}

func (m *module) finishKeepData(id, dir, meta string) (string, bool) {
	kept := keptDataDir(dir)
	if os.Rename(dir, kept) != nil {
		return "", false
	}
	if !removeIfPresent(meta) || !removeIfPresent(m.dir+"/resume-"+id) || !removeIfPresent(meta+".limits.pending") || !removeIfPresent(meta+".limits") || !removeIfPresent(m.dir+"/removing-"+id) {
		os.Rename(kept, dir)
		return "", false
	}
	return kept, true
}

func (m *module) stopNative(id, dir string) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	unit := nativeApps[id].Unit + ".service"
	exec.CommandContext(ctx, "systemctl", "--user", "disable", "--now", unit).Run()
	if home := os.Getenv("HOME"); home != "" {
		os.Remove(filepath.Join(home, ".config/systemd/user", unit))
	}
	os.Remove(m.dir + "/native-units/" + unit)
	exec.CommandContext(ctx, "systemctl", "--user", "daemon-reload").Run()
	b, e := os.ReadFile(dir + "/config/pid")
	if e != nil {
		return
	}
	pid, e := strconv.Atoi(strings.TrimSpace(string(b)))
	if e != nil || pid <= 1 || pid == os.Getpid() {
		return
	}
	cmdline, e := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if e != nil || !strings.Contains(string(cmdline), dir) && !strings.Contains(string(cmdline), "qucloud-proxy") && !strings.Contains(string(cmdline), nativeApps[id].Names[0]) {
		return
	}
	process, e := os.FindProcess(pid)
	if e != nil {
		return
	}
	process.Signal(syscall.SIGTERM)
	for i := 0; i < 50; i++ {
		if process.Signal(syscall.Signal(0)) != nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	process.Kill()
}

func (m *module) removeNativeApp(w http.ResponseWriter, r *http.Request, id, mode string) bool {
	dir := m.appDir(id)
	meta := m.dir + "/installed-" + id
	var saved struct {
		ID          string
		Native      bool
		Inode       uint64
		Port        int
		StoragePath string
	}
	if !readJSON(meta, &saved) || !saved.Native || saved.ID != id {
		return false
	}
	if _, native := nativeApps[id]; !native || !m.ready() || saved.Inode == 0 || identity(dir).Ino != saved.Inode || identity(dir).Mnt_id != identity(m.home).Mnt_id || !m.cleanTree(dir) {
		fail(w, 409, "Identitas instalasi perlu diperiksa.")
		return true
	}
	blocked := m.usesInstallation(id)
	if !m.confirmExtra(w, r, id, digest(meta)+"|"+mode, blocked, m.removalPlanExtra(id, dir, mode)) {
		return true
	}
	firewall := m.installedFirewallRecord(id)
	m.stopNative(id, dir)
	if mode == "keep-data" {
		kept, ok := m.finishKeepData(id, dir, meta)
		if !ok {
			fail(w, 409, "Pelepasan belum selesai.")
			return true
		}
		if closed := m.closeDeployFirewall(r.Context(), id, firewall); strings.Contains(closed, "belum bisa ditutup") {
			m.record(closed, id)
		}
		m.record("Aplikasi dilepas, data tetap di "+kept, id)
		m.checkSoon()
		send(w, obj{"ok": true, "mode": mode, "keptData": kept})
		return true
	}
	if id == "qucloud" && saved.StoragePath != "" && saved.StoragePath != dir+"/storage" && validStoragePath(saved.StoragePath) {
		if os.RemoveAll(saved.StoragePath) != nil {
			fail(w, 409, "Storage Qucloud di "+saved.StoragePath+" belum bisa dihapus permanen.")
			return true
		}
	}
	if os.RemoveAll(dir) != nil || !removeIfPresent(meta) || !removeIfPresent(m.dir+"/resume-"+id) {
		fail(w, 409, "Pembersihan belum selesai.")
		return true
	}
	if closed := m.closeDeployFirewall(r.Context(), id, firewall); strings.Contains(closed, "belum bisa ditutup") {
		m.record(closed, id)
	}
	m.record("Aplikasi dihapus permanen", id)
	m.checkSoon()
	w.WriteHeader(204)
	return true
}
