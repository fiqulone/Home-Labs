package httpapi

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"io/fs"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
	"time"
)

type real99 struct {
	t      *testing.T
	root   string
	crun   string
	ids    []string
	home   string
	pass   string
	client http.Client
	auth   string
}

func (r *real99) run(name, rootfs, cwd string, args, env []string, binds [][2]string) {
	r.t.Helper()
	bundle := r.root + "/bundle-" + name
	if os.MkdirAll(bundle, 0700) != nil {
		r.t.Fatal("bundle")
	}
	mounts := []obj{
		{"destination": "/proc", "type": "proc", "source": "proc"},
		{"destination": "/dev", "type": "tmpfs", "source": "tmpfs", "options": []string{"nosuid", "strictatime", "mode=755", "size=65536k"}},
		{"destination": "/dev/pts", "type": "devpts", "source": "devpts", "options": []string{"nosuid", "noexec", "newinstance", "ptmxmode=0666", "mode=0620"}},
		{"destination": "/dev/shm", "type": "tmpfs", "source": "shm", "options": []string{"nosuid", "noexec", "nodev", "mode=1777", "size=65536k"}},
		{"destination": "/tmp", "type": "tmpfs", "source": "tmpfs", "options": []string{"nosuid", "nodev", "mode=1777"}},
		{"destination": "/run", "type": "tmpfs", "source": "tmpfs", "options": []string{"nosuid", "nodev", "mode=755"}},
	}
	for _, bind := range binds {
		mounts = append(mounts, obj{"destination": bind[1], "type": "bind", "source": bind[0], "options": []string{"rbind", "rw"}})
	}
	caps := []string{"CAP_AUDIT_WRITE", "CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_MKNOD", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"}
	spec := obj{
		"ociVersion": "1.0.0",
		"hostname":   name,
		"root":       obj{"path": rootfs, "readonly": true},
		"mounts":     mounts,
		"process": obj{
			"terminal": false,
			"user":     obj{"uid": 0, "gid": 0},
			"args":     args,
			"env":      env,
			"cwd":      cwd,
			"capabilities": obj{
				"bounding": caps, "effective": caps, "permitted": caps, "inheritable": caps, "ambient": []string{},
			},
			"rlimits":         []obj{{"type": "RLIMIT_NOFILE", "hard": 4096, "soft": 4096}},
			"noNewPrivileges": false,
		},
		"linux": obj{"namespaces": []obj{{"type": "pid"}, {"type": "mount"}, {"type": "uts"}, {"type": "ipc"}}},
	}
	if atomicWrite(bundle+"/config.json", spec) != nil {
		r.t.Fatal("spec")
	}
	log, e := os.Create(r.root + "/log-" + name + ".txt")
	if e != nil {
		r.t.Fatal("log")
	}
	defer log.Close()
	id := "hl99-" + name
	flags := []string{"--root", r.root + "/crun"}
	if strings.Contains(filepath.Base(r.crun), "crun") {
		flags = append(flags, "--cgroup-manager=disabled", "run", "-d", "--no-new-keyring")
	} else {
		flags = append(flags, "run", "-d")
	}
	cmd := exec.Command(r.crun, append(flags, "--bundle", bundle, id)...)
	cmd.Stdout, cmd.Stderr = log, log
	if e := cmd.Run(); e != nil {
		out, _ := os.ReadFile(r.root + "/log-" + name + ".txt")
		r.t.Fatal("crun run", name, e, string(out))
	}
	r.ids = append(r.ids, id)
}

func (r *real99) redis(args ...string) string {
	r.t.Helper()
	conn, e := net.DialTimeout("tcp", "127.0.0.1:16399", 5*time.Second)
	if e != nil {
		r.t.Fatal("redis dial", e)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	send := func(parts ...string) string {
		var b strings.Builder
		b.WriteString("*" + strconv.Itoa(len(parts)) + "\r\n")
		for _, part := range parts {
			b.WriteString("$" + strconv.Itoa(len(part)) + "\r\n" + part + "\r\n")
		}
		if _, e := conn.Write([]byte(b.String())); e != nil {
			r.t.Fatal("redis tulis", e)
		}
		line, e := reader.ReadString('\n')
		if e != nil {
			r.t.Fatal("redis baca", e)
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "$") {
			n, _ := strconv.Atoi(line[1:])
			if n < 0 {
				return ""
			}
			buf := make([]byte, n+2)
			if _, e := io.ReadFull(reader, buf); e != nil {
				r.t.Fatal("redis isi", e)
			}
			return string(buf[:n])
		}
		return strings.TrimPrefix(line, "+")
	}
	if send("AUTH", r.pass) != "OK" {
		r.t.Fatal("redis auth")
	}
	return send(args...)
}

func (r *real99) stopAll() {
	for i := len(r.ids) - 1; i >= 0; i-- {
		exec.Command(r.crun, "--root", r.root+"/crun", "kill", r.ids[i], "SIGTERM").Run()
	}
	deadline := time.Now().Add(90 * time.Second)
	for _, id := range r.ids {
		for time.Now().Before(deadline) {
			out, e := exec.Command(r.crun, "--root", r.root+"/crun", "state", id).Output()
			if e != nil || strings.Contains(string(out), `"stopped"`) {
				break
			}
			time.Sleep(time.Second)
		}
		exec.Command(r.crun, "--root", r.root+"/crun", "delete", "--force", id).Run()
	}
	r.ids = nil
}

func timeout99(limit time.Duration) time.Duration {
	if os.Getenv("HL99_TCG") == "1" {
		return limit * 5
	}
	return limit
}

func (r *real99) start(home string) {
	r.t.Helper()
	dir := home + "/paperlessngx/data"
	for path, uid := range map[string]int{dir + "/app": 1000, dir + "/app-1": 1000, dir + "/app-2": 1000, dir + "/app-3": 1000, dir + "/database": 70, dir + "/redis": 999} {
		if os.Chown(path, uid, uid) != nil {
			r.t.Fatal("chown", path)
		}
	}
	path := "PATH=/command:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	r.run("database", os.Getenv("HL99_ROOTFS_DATABASE"), "/", []string{"docker-entrypoint.sh", "postgres", "-p", "15499", "-h", "127.0.0.1"}, []string{path, "PGDATA=/var/lib/postgresql/data", "POSTGRES_USER=app", "POSTGRES_DB=app", "POSTGRES_PASSWORD=" + r.pass}, [][2]string{{dir + "/database", "/var/lib/postgresql/data"}})
	r.run("redis", os.Getenv("HL99_ROOTFS_REDIS"), "/data", []string{"docker-entrypoint.sh", "redis-server", "--port", "16399", "--bind", "127.0.0.1", "--appendonly", "yes", "--requirepass", r.pass}, []string{path}, [][2]string{{dir + "/redis", "/data"}})
	for until := time.Now().Add(timeout99(time.Minute)); time.Now().Before(until); {
		conn, e := net.DialTimeout("tcp", "127.0.0.1:15499", time.Second)
		if e == nil {
			conn.Close()
			break
		}
		time.Sleep(time.Second)
	}
	if r.redis("PING") != "PONG" {
		r.t.Fatal("redis ping")
	}
	env := []string{path, "LANG=C.UTF-8", "S6_BEHAVIOUR_IF_STAGE2_FAILS=2", "S6_CMD_WAIT_FOR_SERVICES_MAXTIME=0", "S6_VERBOSITY=1", "PYTHONDONTWRITEBYTECODE=1", "PYTHONUNBUFFERED=1", "PNGX_CONTAINERIZED=1", "USERMAP_UID=1000", "USERMAP_GID=1000", "PAPERLESS_TIME_ZONE=Asia/Jakarta", "PAPERLESS_OCR_LANGUAGE=eng", "PAPERLESS_SECRET_KEY=" + r.pass, "PAPERLESS_ADMIN_USER=admin", "PAPERLESS_ADMIN_PASSWORD=" + r.pass, "PAPERLESS_DBHOST=127.0.0.1", "PAPERLESS_DBPORT=15499", "PAPERLESS_DBNAME=app", "PAPERLESS_DBUSER=app", "PAPERLESS_DBPASS=" + r.pass, "PAPERLESS_REDIS=redis://:" + r.pass + "@127.0.0.1:16399", "PAPERLESS_BIND_ADDR=127.0.0.1", "PAPERLESS_PORT=18099"}
	r.run("app", os.Getenv("HL99_ROOTFS_APP"), "/usr/src/paperless/src/", []string{"/init"}, env, [][2]string{{dir + "/app", "/usr/src/paperless/data"}, {dir + "/app-1", "/usr/src/paperless/media"}, {dir + "/app-2", "/usr/src/paperless/export"}, {dir + "/app-3", "/usr/src/paperless/consume"}})
	deadline := time.Now().Add(timeout99(5 * time.Minute))
	for time.Now().Before(deadline) {
		res, e := r.client.Get("http://127.0.0.1:18099/")
		if e == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				r.login()
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	out, _ := os.ReadFile(r.root + "/log-app.txt")
	r.t.Fatal("paperless tidak siap", string(out))
}

func (r *real99) call(method, path, kind string, data []byte) []byte {
	r.t.Helper()
	req, e := http.NewRequest(method, "http://127.0.0.1:18099"+path, bytes.NewReader(data))
	if e != nil {
		r.t.Fatal(e)
	}
	if r.auth != "" {
		req.Header.Set("Authorization", r.auth)
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	res, e := r.client.Do(req)
	if e != nil {
		r.t.Fatal(method, path, e)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		r.t.Fatal(method, path, res.StatusCode, string(out))
	}
	return out
}

func (r *real99) login() {
	r.t.Helper()
	r.auth = ""
	raw, _ := json.Marshal(obj{"username": "admin", "password": r.pass})
	var out obj
	if json.Unmarshal(r.call("POST", "/api/token/", "application/json", raw), &out) != nil || out["token"] == "" {
		r.t.Fatal("login")
	}
	r.auth = "Token " + out["token"].(string)
}

func (r *real99) find(query string, expect []byte) string {
	r.t.Helper()
	var result struct {
		Results []struct {
			ID      json.Number
			Content string
		}
	}
	for _, path := range []string{"/api/documents/?query=" + url.QueryEscape(query), "/api/documents/"} {
		result.Results = nil
		if json.Unmarshal(r.call("GET", path, "", nil), &result) != nil {
			r.t.Fatal("cari")
		}
		for _, doc := range result.Results {
			if bytes.Contains([]byte(doc.Content), expect) {
				return doc.ID.String()
			}
		}
	}
	return ""
}

func (r *real99) upload(name, query string, content, expect []byte) string {
	r.t.Helper()
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	part, e := writer.CreateFormFile("document", name)
	if e != nil || func() bool { _, e = part.Write(content); return e != nil }() || writer.Close() != nil {
		r.t.Fatal("unggah")
	}
	r.call("POST", "/api/documents/post_document/", writer.FormDataContentType(), form.Bytes())
	deadline := time.Now().Add(timeout99(6 * time.Minute))
	for time.Now().Before(deadline) {
		if id := r.find(query, expect); id != "" {
			return id
		}
		time.Sleep(3 * time.Second)
	}
	r.t.Fatal("dokumen belum terindeks", name)
	return ""
}

func clearSetgid99(t *testing.T, root string) {
	t.Helper()
	filepath.WalkDir(root, func(path string, entry fs.DirEntry, e error) error {
		if e == nil {
			for _, name := range []string{"user.hatch_tainted", "user.hatch_tainted.n", "user.hatch_tainted.u"} {
				unix.Lremovexattr(path, name)
			}
			if entry.IsDir() {
				if info, e := entry.Info(); e == nil {
					os.Chmod(path, info.Mode().Perm())
				}
			}
		}
		return nil
	})
}

func TestPaperlessMovedReal99(t *testing.T) {
	if os.Getenv("HL_TEST_MOVED99") != "1" {
		t.Skip()
	}
	root, e := os.MkdirTemp(os.Getenv("HL99_WORK"), "moved99-")
	if e != nil {
		t.Fatal(e)
	}
	home, state := root+"/home-lama", root+"/state"
	if os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	dir := home + "/paperlessngx"
	spec := spec99()
	if os.MkdirAll(dir+"/data", 0700) != nil || os.Mkdir(dir+"/config", 0700) != nil || !prepareData(dir, spec) || atomicWrite(dir+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	mounts := mounts99(home)
	ids := map[string]string{"app": strings.Repeat("a", 64), "database": strings.Repeat("b", 64), "redis": strings.Repeat("c", 64)}
	plan := resumePlan{Manifest: digest(dir + "/compose.yaml"), Services: map[string]resumeService{}, Order: []string{"database", "redis", "app"}}
	for name, list := range mounts {
		extra := append([]volumeBind{}, list[1:]...)
		for i := range extra {
			extra[i].Inode = identity(extra[i].Source).Ino
		}
		plan.Services[name] = resumeService{ID: ids[name], Source: list[0].Source, Target: list[0].Destination, Inode: identity(list[0].Source).Ino, Extra: extra}
	}
	if atomicWrite(state+"/installed-paperlessngx", obj{"id": "paperlessngx", "manifest": plan.Manifest, "inode": identity(dir).Ino}) != nil || atomicWrite(state+"/resume-paperlessngx", plan) != nil {
		t.Fatal("identitas")
	}
	r := &real99{t: t, root: root, crun: os.Getenv("HL99_CRUN"), pass: rand.Text() + rand.Text(), client: http.Client{Timeout: timeout99(30 * time.Second)}}
	defer r.stopAll()
	r.start(home)
	text := []byte("Bukti pindah folder Home Labs 99.\n")
	textID := r.upload("pindah99.txt", "pindah", text, []byte("Bukti pindah folder"))
	docs := []struct {
		id, query string
		content   []byte
		expect    []byte
	}{{textID, "pindah", text, []byte("Bukti pindah folder")}}
	if png := os.Getenv("HL99_OCR_PNG"); png != "" {
		img, e := os.ReadFile(png)
		if e != nil {
			t.Fatal(e)
		}
		docs = append(docs, struct {
			id, query string
			content   []byte
			expect    []byte
		}{r.upload("pindai99.png", "Paperless", img, []byte("HomeLabs OCR")), "Paperless", img, []byte("HomeLabs OCR")})
	}
	if r.redis("SET", "hl_restore99", "persisten") != "OK" {
		t.Fatal("redis set")
	}
	status := r.call("GET", "/api/status/", "", nil)
	t.Log("status sebelum backup", string(status))
	r.stopAll()
	clearSetgid99(t, home)
	stack := &stack99{id: "paperlessngx", ids: ids, mounts: mounts, state: "exited"}
	m := (&auth{dir: state, sessions: map[string]time.Time{"lab99": time.Now().Add(time.Hour)}}).modules(http.NewServeMux(), "localhost", home)
	m.engine = stack.engine
	b, failed, ok := m.pack("app:paperlessngx", "")
	if !ok || len(failed) != 0 || b.Stack == "" {
		t.Fatal("backup panel", ok, failed, b.Stack)
	}
	t.Log("backup panel", b.ID, b.Size, b.Expanded)
	if os.WriteFile(dir+"/data/app/penanda99", []byte("baru"), 0600) != nil {
		t.Fatal("penanda")
	}
	homeBaru, mux, m2 := moved99(t, root, state, stack)
	_ = m2
	r.start(homeBaru)
	if r.find("pindah", []byte("Bukti pindah folder")) != textID {
		t.Fatal("dokumen hilang sesudah pindah sebelum restore")
	}
	r.stopAll()
	clearSetgid99(t, homeBaru)
	x := obj{"mode": "application", "name": "pindah99", "confirmName": b.ID}
	code, restorePlan := restoreCall99(t, mux, b, "restore-plan", x)
	if code != 200 {
		t.Fatal("restore-plan panel", code, restorePlan)
	}
	x["planId"] = restorePlan["planId"]
	code, out := restoreCall99(t, mux, b, "restore", x)
	if code != 200 {
		t.Fatal("restore panel", code, out)
	}
	if _, e := os.Lstat(homeBaru + "/paperlessngx/data/app/penanda99"); !os.IsNotExist(e) {
		t.Fatal("penanda masih aktif sesudah restore")
	}
	r.start(homeBaru)
	for _, doc := range docs {
		if r.find(doc.query, doc.expect) != doc.id {
			t.Fatal("indeks sesudah restore", doc.id)
		}
		if !bytes.Equal(r.call("GET", "/api/documents/"+doc.id+"/download/?original=true", "", nil), doc.content) {
			t.Fatal("unduhan asli sesudah restore", doc.id)
		}
	}
	if r.redis("GET", "hl_restore99") != "persisten" {
		t.Fatal("redis sesudah restore")
	}
	t.Log("login, indeks, unduhan asli dan Redis cocok sesudah pindah folder dan restore panel")
	if len(docs) > 1 {
		t.Log("OCR PNG terverifikasi sesudah restore")
	}
	r.stopAll()
	out2, _ := exec.Command(r.crun, "--root", r.root+"/crun", "list").CombinedOutput()
	t.Log("crun list sesudah berhenti", string(out2))
}
