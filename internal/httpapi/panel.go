package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"homelabs/internal/monitor"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type extensions struct {
	challenges map[string]challenge
	host       string
	cache      *monitor.Cache
	guard      sync.Mutex
	cancel     map[string]context.CancelFunc
	proof      map[string]time.Time
}

func readJSON(path string, to any) bool {
	b, e := os.ReadFile(path)
	return e == nil && json.Unmarshal(b, to) == nil
}
func body(r *http.Request, to any) bool {
	return decodeJSON(nil, r, 131072, to)
}
func decodeJSON(w http.ResponseWriter, r *http.Request, limit int64, to any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	if decoder.Decode(to) != nil {
		return false
	}
	var extra any
	return decoder.Decode(&extra) == io.EOF
}
func saveReply(w http.ResponseWriter, path string, value any) {
	if atomicWrite(path, value) != nil {
		fail(w, 503, "Penyimpanan gagal.")
		return
	}
	send(w, value)
}
func validDisplayName(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed != "" && utf8.RuneCountInString(trimmed) <= 32 && !strings.ContainsFunc(trimmed, func(r rune) bool { return r < 32 || r == 127 })
}
func (m *module) fresh(r *http.Request) bool {
	m.guard.Lock()
	defer m.guard.Unlock()
	return time.Now().Before(m.proof[token(r)]) && m.valid(r)
}
func (m *module) confirm(w http.ResponseWriter, r *http.Request, name, version string, blocked bool) bool {
	return m.confirmExtra(w, r, name, version, blocked, nil)
}
func (m *module) confirmExtra(w http.ResponseWriter, r *http.Request, name, version string, blocked bool, extra obj) bool {
	scope := fmt.Sprint(r.URL.Path)
	scope = strings.TrimSuffix(scope, "/removal-plan") + "|" + name + "|" + version
	if r.Method == "GET" {
		key := ""
		until := time.Now().Add(90 * time.Second)
		if !blocked {
			key = rand.Text()
			m.plans[key] = plan{token(r), scope, until}
		}
		reply := obj{"name": name, "blocked": blocked, "confirmationToken": key, "expiresAt": until.Unix()}
		for k, v := range extra {
			reply[k] = v
		}
		send(w, reply)
		return false
	}
	if blocked || r.Header.Get("X-Confirm-Name") != name || !m.consume(r.Header.Get("X-Confirmation-Token"), r, scope) {
		fail(w, 409, "Operasi diblokir. Periksa nama, proteksi dan versi.")
		return false
	}
	return true
}

type hostCommandError struct {
	denied  bool
	timeout bool
	err     error
}

func (e *hostCommandError) Error() string { return e.err.Error() }
func (e *hostCommandError) Unwrap() error { return e.err }

type cappedBuffer struct{ bytes.Buffer }

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if room := 4096 - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}
func hostBinary(name string) (string, error) {
	path, e := exec.LookPath(name)
	if e != nil || !filepath.IsAbs(path) {
		return "", errors.New("perintah host tidak tersedia")
	}
	for _, item := range []string{path, filepath.Dir(path)} {
		info, e := os.Stat(item)
		if e != nil || info.Mode().Perm()&0002 != 0 || item == path && info.IsDir() {
			return "", errors.New("perintah host tidak aman")
		}
	}
	return path, nil
}
func runHostCommand(ctx context.Context, name string, args ...string) error {
	path, e := hostBinary(name)
	if e != nil {
		return &hostCommandError{err: e}
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = 2 * time.Second
	stderr := &cappedBuffer{}
	cmd.Stderr = stderr
	if e := cmd.Run(); e != nil {
		text := strings.ToLower(stderr.String())
		denied := false
		for _, marker := range []string{"interactive authentication", "authentication required", "permission denied", "not authorized", "access denied", "polkit"} {
			denied = denied || strings.Contains(text, marker)
		}
		return &hostCommandError{denied: denied, timeout: errors.Is(ctx.Err(), context.DeadlineExceeded), err: e}
	}
	return nil
}
func hostDenied(e error) bool {
	var target *hostCommandError
	return errors.As(e, &target) && target.denied
}
func hostTimeout(e error) bool {
	var target *hostCommandError
	return errors.As(e, &target) && target.timeout
}
func (m *module) powerRecord(action, host string, run func() error) error {
	label := "Permintaan mulai ulang server"
	if action == "poweroff" {
		label = "Permintaan matikan server"
	}
	if e := run(); e != nil {
		m.record("Permintaan daya ditolak host", host)
		return e
	}
	m.record(label, host)
	return nil
}
func (m *module) record(kind, name string) {
	rows := []obj{}
	readJSON(m.dir+"/activities", &rows)
	rows = append([]obj{{"action": kind, "name": name, "at": time.Now().Unix()}}, rows...)
	atomicWrite(m.dir+"/activities", rows[:min(len(rows), 200)])
}
func capacity() obj {
	var info unix.Sysinfo_t
	if unix.Sysinfo(&info) != nil {
		return nil
	}
	ram := info.Totalram * uint64(info.Unit) >> 20
	cpu := float64(runtime.GOMAXPROCS(0))
	var max uint64
	b, _ := os.ReadFile("/sys/fs/cgroup/memory.max")
	if _, e := fmt.Sscan(string(b), &max); e == nil {
		ram = min(ram, max>>20)
	}
	var q, p int
	b, _ = os.ReadFile("/sys/fs/cgroup/cpu.max")
	if _, e := fmt.Sscan(string(b), &q, &p); e == nil && p > 0 {
		cpu = min(cpu, float64(4*q/p)/4)
	}
	return obj{"totalCpu": cpu, "totalRamMiB": ram, "allocatableCpu": cpu, "allocatableRamMiB": ram / 128 * 128, "allowUnlimited": false, "revision": fmt.Sprintf("%.2f-%d", cpu, ram)}
}
func (m *module) panel(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/_core/")
	var info obj
	if m.cache != nil {
		info, _ = m.cache.Read()
	}
	switch path {
	case "me":
		m.mu.Lock()
		name := m.admin.Username
		m.mu.Unlock()
		display := name
		file := m.dir + "/display"
		var stored string
		if readJSON(file, &stored) && validDisplayName(stored) {
			display = strings.TrimSpace(stored)
		}
		if r.Method == "PATCH" {
			var x struct{ DisplayName string }
			if !body(r, &x) || !validDisplayName(x.DisplayName) {
				fail(w, 422, "Nama tidak valid.")
				return
			}
			display = strings.TrimSpace(x.DisplayName)
			if atomicWrite(file, display) != nil {
				w.WriteHeader(503)
				return
			}
		}
		send(w, obj{"username": name, "displayName": display, "role": "admin"})
	case "resources":
		send(w, capacity())
	case "settings/network":
		send(w, info["interfaces"])
	case "storage/volumes":
		send(w, m.volumes())
	case "storage/drives":
		s, ok := info["storage"].(obj)
		if !ok {
			fail(w, 503, "Volume belum siap.")
			return
		}
		send(w, s[strings.TrimPrefix(path, "storage/")])
	case "notifications", "backups/activities":
		rows := []obj{}
		readJSON(m.dir+"/activities", &rows)
		rows = m.exchangeNotices(rows)
		if path == "notifications" {
			rows = m.notices(rows)
		}
		send(w, rows)
	case "updates", "updates/check":
		file := m.dir + "/version-check"
		x := obj{"current": panelVersion, "status": "Belum diperiksa"}
		if path == "updates" {
			readJSON(file, &x)
			x["current"] = panelVersion
			if latest, ok := x["latest"].(float64); ok {
				x["available"] = latest > panelVersion
			}
			x["images"], x["imageRevision"] = m.imageReport()
			send(w, x)
			return
		}
		latest, ok := latestRelease(r.Context(), m.dir, nil)
		if !ok {
			fail(w, 503, "Manifest rilis tidak dapat diverifikasi.")
			return
		}
		x["latest"] = latest
		x["available"] = latest > panelVersion
		x["checkedAt"] = time.Now().Unix()
		x["status"] = "Diperiksa"
		if latest < panelVersion {
			x["status"] = "Manifest lebih lama dari panel"
		}
		saveReply(w, file, x)
	case "system/restart", "system/shutdown":
		var x struct{ Hostname string }
		host, _ := os.Hostname()
		if os.Getenv("HL_POWER") != "1" || !m.fresh(r) || !body(r, &x) || host == "" || x.Hostname != host {
			fail(w, 403, "Periksa izin, verifikasi ulang dan hostname.")
			return
		}
		action := "reboot"
		if path == "system/shutdown" {
			action = "poweroff"
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if e := m.powerRecord(action, host, func() error {
			return runHostCommand(ctx, "systemctl", "--no-block", "--no-ask-password", action)
		}); e != nil {
			switch {
			case hostDenied(e):
				fail(w, 503, "Permintaan daya ditolak izin sistem (polkit). Unit pengguna biasa belum diizinkan; server tetap berjalan dan tidak ada perubahan. Minta operator memeriksa izin daya di host.")
			case hostTimeout(e):
				fail(w, 503, "Host tidak menjawab permintaan daya. Status daya tidak dapat dipastikan dan permintaan tidak tercatat sebagai berhasil; periksa server sebelum mencoba lagi.")
			default:
				fail(w, 503, "Permintaan daya gagal dijalankan host. Server tetap berjalan dan tidak ada perubahan; periksa layanan sistem di host lalu coba lagi.")
			}
			return
		}
		m.guard.Lock()
		delete(m.proof, token(r))
		m.guard.Unlock()
		w.WriteHeader(202)
	}
}
func fingerprint(value any) string {
	b, _ := json.Marshal(value)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
