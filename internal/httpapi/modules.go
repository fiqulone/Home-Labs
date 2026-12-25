package httpapi

import (
	"context"
	"github.com/creack/pty"
	"github.com/gorilla/websocket"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func (a *auth) modules(mux *http.ServeMux, host, home string) *module {
	m := &module{engine: engine, auth: a, home: home, plans: map[string]plan{}}
	m.images.wake = make(chan struct{}, 1)
	m.extensions = &extensions{host: host, cancel: map[string]context.CancelFunc{}, proof: map[string]time.Time{}}
	m.importNativeHistory()
	m.register(mux)
	for _, p := range []string{"GET /deployments/options", "GET /apps", "GET /apps/{id}", "GET /containers", "GET /containers/{id}", "POST /containers/{id}/start", "POST /containers/{id}/stop", "POST /containers/{id}/restart", "POST /deployments/validate", "POST /deployments", "GET /deployments/history", "GET /deployments/active", "GET /jobs/{id}"} {
		mux.HandleFunc(strings.Replace(p, " /", " /_core/", 1), m.docker)
	}
	for _, p := range []string{"GET /databases", "GET /databases/sqlite/files", "POST /databases/sqlite/files", "GET /databases/sqlite/files/{id}", "GET /backups", "POST /backups/validate", "POST /backups", "GET /backups/{id}", "POST /backups/{id}/verify", "POST /backups/{id}/restore-plan", "POST /backups/{id}/restore"} {
		mux.HandleFunc(strings.Replace(p, " /", " /_core/", 1), m.data)
	}
	for _, p := range []string{"GET /backups/schedules", "POST /backups/schedules", "PATCH /backups/schedules/{id}", "DELETE /backups/schedules/{id}", "POST /backups/schedules/{id}/run"} {
		mux.HandleFunc(strings.Replace(p, " /", " /_core/", 1), m.schedules)
	}
	for _, p := range []string{"GET /sessions", "DELETE /sessions/{id}", "GET /2fa", "POST /2fa/enrollments", "POST /2fa/enrollments/{id}/verify", "DELETE /2fa"} {
		mux.HandleFunc(strings.Replace(p, " /", " /_core/security/", 1), a.security)
	}
	mux.HandleFunc("GET /_core/settings", m.settings)
	mux.HandleFunc("PATCH /_core/settings", m.settings)
	mux.HandleFunc("PATCH /_core/security/password", m.settings)
	mux.HandleFunc("GET /_core/terminal/ws", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != requestOrigin(r) {
			fail(w, 403, "Origin ditolak.")
			return
		}
		m.shell(w, r)
	})
	return m
}
func (m *module) shell(w http.ResponseWriter, r *http.Request) {
	account := os.Getenv("HL_TERMINAL_USER")
	u, e := user.Lookup(account)
	if e != nil || !safeName.MatchString(account) || u.Uid == "0" || os.Getuid() == 0 || u.Uid == os.Getenv("UID") || u.Username != account {
		fail(w, 403, "Akun PTY belum dipetakan.")
		return
	}
	current, e := user.Current()
	groups, err := u.GroupIds()
	if e != nil || err != nil || u.Uid == current.Uid || len(groups) != 1 {
		fail(w, 403, "Perlu akun terpisah tanpa grup tambahan.")
		return
	}
	g, e := user.LookupGroupId(u.Gid)
	if e != nil || g.Name != account {
		fail(w, 403, "Perlu grup privat.")
		return
	}
	cmd := exec.Command("/usr/bin/sudo", "-n", "-H", "-u", account, "--", "/bin/bash", "--noprofile", "--norc", "-i")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "TERM=xterm-256color", "LANG=C.UTF-8", "HISTFILE=/dev/null"}
	cmd.Dir = "/"
	uid, _ := strconv.Atoi(u.Uid)
	m.bridgeAs(w, r, cmd, uid)
}
func (m *module) bridge(w http.ResponseWriter, r *http.Request, cmd *exec.Cmd) {
	m.bridgeAs(w, r, cmd, -1)
}
func (m *module) bridgeAs(w http.ResponseWriter, r *http.Request, cmd *exec.Cmd, uid int) {
	if !m.valid(r) || r.Header.Get("Origin") != requestOrigin(r) {
		w.WriteHeader(403)
		return
	}
	owner := token(r)
	release, ok := m.terminal.acquire(owner, m.sessionValid, r.Context())
	if !ok {
		if !m.valid(r) {
			w.WriteHeader(403)
			return
		}
		fail(w, 409, "Sesi aktif.")
		return
	}
	defer release()
	up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
	ws, e := up.Upgrade(w, r, nil)
	if e != nil {
		return
	}
	defer ws.Close()
	ws.SetReadLimit(32768)
	probe := func() { ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(time.Second)) }
	if !m.valid(r) || !m.terminal.setHandlers(owner, func() { ws.Close() }, probe) {
		return
	}
	f, e := pty.Start(cmd)
	if e != nil {
		ws.WriteMessage(1, []byte("Gagal memulai PTY."))
		return
	}
	if syscall.SetNonblock(int(f.Fd()), true) != nil {
		ws.WriteMessage(1, []byte("Gagal memulai PTY."))
		f.Close()
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		cmd.Wait()
		return
	}
	kind := "Server"
	if strings.Contains(r.URL.Path, "/containers/") {
		kind = "Container"
	}
	logEvent := func(event string) { m.lock.Lock(); defer m.lock.Unlock(); m.record(event, kind) }
	defer logEvent("Terminal ditutup")
	tree := newProcessTree(cmd, uid)
	ping, pongWait := terminalPing, terminalPongWait
	done := make(chan struct{})
	defer close(done)
	stop := make(chan struct{})
	var stopOnce sync.Once
	stopInput := func() { stopOnce.Do(func() { close(stop) }) }
	input := make(chan string, 16)
	go func() {
		for data := range input {
			if !writePTY(f, data, stop) {
				stopInput()
				ws.Close()
				return
			}
		}
	}()
	ws.SetReadDeadline(time.Now().Add(pongWait))
	ws.SetPongHandler(func(string) error {
		m.terminal.touch(owner)
		return ws.SetReadDeadline(time.Now().Add(pongWait))
	})
	go func() {
		defer func() {
			stopInput()
			ws.Close()
		}()
		buf := make([]byte, 4096)
		for {
			n, e := f.Read(buf)
			if e != nil || !m.valid(r) {
				return
			}
			ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if ws.WriteMessage(2, buf[:n]) != nil {
				return
			}
		}
	}()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		end := time.Now().Add(30 * time.Minute)
		for {
			select {
			case <-r.Context().Done():
				stopInput()
				ws.Close()
				return
			case <-done:
				return
			case <-t.C:
				tree.snapshot()
				if _, ok := m.status(); !ok || !m.valid(r) || time.Now().After(end) {
					stopInput()
					ws.Close()
					return
				}
			}
		}
	}()
	go func() {
		t := time.NewTicker(ping)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
					stopInput()
					ws.Close()
					return
				}
			}
		}
	}()
	logEvent("Terminal dibuka")
loop:
	for {
		var x struct {
			Data       string
			Cols, Rows uint16
		}
		if ws.ReadJSON(&x) != nil || !m.valid(r) {
			break
		}
		m.terminal.touch(owner)
		ws.SetReadDeadline(time.Now().Add(pongWait))
		if x.Cols >= 10 && x.Rows >= 2 && x.Cols <= 500 && x.Rows <= 300 {
			pty.Setsize(f, &pty.Winsize{Cols: x.Cols, Rows: x.Rows})
		}
		if x.Data != "" {
			timer := time.NewTimer(terminalInputWait)
			select {
			case input <- x.Data:
				timer.Stop()
			case <-stop:
				timer.Stop()
				break loop
			case <-r.Context().Done():
				timer.Stop()
				break loop
			case <-timer.C:
				break loop
			}
		}
	}
	stopInput()
	close(input)
	tree.stop(f, cmd)
	ws.Close()
}
