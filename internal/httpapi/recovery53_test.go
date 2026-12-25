package httpapi

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLimitJournal53(t *testing.T) {
	m := &module{auth: &auth{dir: t.TempDir()}, home: t.TempDir()}
	dir := m.home + "/test"
	if os.WriteFile(m.dir+"/account", []byte("pending"), 0600) != nil || Register(m.dir, m.home) != nil || os.Mkdir(dir, 0700) != nil || atomicWrite(dir+"/compose.yaml", obj{}) != nil {
		t.Fatal("home")
	}
	manifest := digest(dir + "/compose.yaml")
	id := strings.Repeat("a", 64)
	meta := m.dir + "/installed-test"
	prev := resourceState{Manifest: manifest, Limits: &installLimits{CPU: 1, RAM: 256}}
	next := prev
	next.set("worker", "app", installLimits{CPU: .5, RAM: 128})
	pending := meta + ".limits.pending"
	tx := limitTransaction{Container: id, Service: "worker", Prior: prev, After: next}
	if atomicWrite(meta, obj{"id": "test", "manifest": manifest, "inode": identity(dir).Ino}) != nil || atomicWrite(m.dir+"/resume-test", resumePlan{Manifest: manifest, Services: map[string]resumeService{"app": {ID: strings.Repeat("b", 64)}, "worker": {ID: id}}}) != nil || atomicWrite(pending, tx) != nil {
		t.Fatal("prepare")
	}
	actual := containerLimits{NanoCPUs: 250000000, Memory: 128 << 20}
	m.engine = func(ctx context.Context, method, path string) ([]byte, error) {
		if path != "/containers/"+id+"/json" {
			t.Fatal(path)
		}
		return json.Marshal(obj{"HostConfig": actual})
	}
	load := func() (resourceState, bool) { return m.resources(context.Background(), "test", meta, "app") }
	if _, ok := load(); ok {
		t.Fatal("drift")
	}
	actual.NanoCPUs = 500000000
	path := dir + "/compose.override.yaml"
	if atomicWrite(path, obj{"foreign": true}) != nil {
		t.Fatal("file")
	}
	sum := digest(path)
	if _, ok := load(); ok || sum != digest(path) || !regular(pending) {
		t.Fatal("override")
	}
	if os.Remove(path) != nil {
		t.Fatal(path)
	}
	for i := 0; i < 2; i++ {
		s, ok := load()
		if !ok || s.ServiceLimits["worker"].RAM != 128 || s.Limits == nil || s.Limits.CPU != 1 || regular(pending) || !regular(path) || !overrideAllowed(path, "app", next) {
			t.Fatal(s, ok)
		}
	}
	tx.Rollback = true
	if atomicWrite(pending, tx) != nil {
		t.Fatal("pending")
	}
	actual = tx.Before
	if s, ok := load(); !ok || len(s.ServiceLimits) != 0 || !overrideAllowed(path, "app", prev) {
		t.Fatal("rollback")
	}
}
func TestLogTail53(t *testing.T) {
	payload := append(bytes.Repeat([]byte("x"), 5<<20), []byte("akhir")...)
	var b bytes.Buffer
	for _, part := range [][]byte{payload[:17], payload[17:]} {
		b.Write([]byte{1, 0, 0, 0})
		binary.Write(&b, binary.BigEndian, uint32(len(part)))
		b.Write(part)
	}
	for _, raw := range [][]byte{b.Bytes(), payload} {
		out, err := readLogTail(bytes.NewReader(raw))
		if err != nil || !bytes.Equal(out, payload[len(payload)-(4<<20):]) {
			t.Fatal(len(out), err)
		}
	}
	b.Truncate(b.Len() - 1)
	if _, err := readLogTail(&b); err == nil {
		t.Fatal("frame")
	}
}
func TestSQLiteWAL53(t *testing.T) {
	dir := t.TempDir()
	src, dst := dir+"/db", dir+"/backup"
	for _, suffix := range []string{".owned", "-wal", "-shm", "-journal"} {
		if os.WriteFile(dst+suffix, []byte("user"), 0600) != nil || sqliteTargetFree(dst) || os.Remove(dst+suffix) != nil {
			t.Fatal(suffix)
		}
	}
	db, err := sqlite(src, true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var mode string
	if err = db.QueryRow("PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatal(mode, err)
	}
	if _, err = db.Exec("PRAGMA wal_autocheckpoint=0; CREATE TABLE wal53(v BLOB); INSERT INTO wal53 VALUES(zeroblob(16777216)); BEGIN; INSERT INTO wal53 VALUES(zeroblob(1024));"); err != nil {
		t.Fatal(err)
	}
	if !copyDB(src, dst) || !markSQLite(dst) || markSQLite(dst) {
		t.Fatal("copy")
	}
	if _, err = db.Exec("ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	out, err := sqlite(dst, false)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	var n int
	if err = out.QueryRow("SELECT SUM(length(v)) FROM wal53").Scan(&n); err != nil || n != 16<<20 {
		t.Fatal(n, err)
	}
}
func interruptLimits53(t *testing.T, m *module) {
	meta := m.dir + "/installed-custom-lab"
	var plan resumePlan
	if !readJSON(m.dir+"/resume-custom-lab", &plan) {
		t.Fatal("resume")
	}
	id := plan.Services["app"].ID
	before, ok := m.currentLimits(t.Context(), id)
	if !ok {
		t.Fatal("inspect")
	}
	prior, ok := m.resources(t.Context(), "custom-lab", meta, "app")
	if !ok {
		t.Fatal("limits")
	}
	after := prior
	after.set("app", "app", installLimits{CPU: .5, RAM: 128})
	tx := limitTransaction{Container: id, Service: "app", Before: before, Prior: prior, After: after}
	if atomicWrite(meta+".limits.pending", tx) != nil {
		t.Fatal("journal")
	}
	if data, err := exec.Command("docker", "update", "--cpus", "0.5", "--memory", "128m", id).CombinedOutput(); err != nil {
		t.Fatal(err, string(data))
	}
}
func verifyLimits53(t *testing.T, m *module) {
	meta := m.dir + "/installed-custom-lab"
	s, ok := m.resources(t.Context(), "custom-lab", meta, "app")
	path := m.appDir("custom-lab") + "/compose.override.yaml"
	if !ok || s.Limits == nil || s.Limits.CPU != .5 || s.Limits.RAM != 128 || !regular(path) || !overrideAllowed(path, "app", s) || regular(meta+".limits.pending") {
		t.Fatal("limits after boot")
	}
	cmd := exec.Command("docker", "compose", "--project-name", "homelabs-custom-lab", "config", "--format", "json")
	cmd.Dir = m.appDir("custom-lab")
	data, err := cmd.Output()
	var spec struct {
		Services map[string]struct {
			CPUs   any
			Memory any `json:"mem_limit"`
		}
	}
	if err != nil || json.Unmarshal(data, &spec) != nil || fmt.Sprint(spec.Services["app"].CPUs) != "0.5" || fmt.Sprint(spec.Services["app"].Memory) != "134217728" {
		t.Fatal("compose", err, spec)
	}
	t.Log("v53 Docker update dipulihkan dan Compose 0.5 CPU 128 MiB")
}
func TestScheduleCollision53(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/panel"
	if Init(state) != nil || Register(state, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/test", []byte("53"), 0600) != nil {
		t.Fatal("init")
	}
	a, err := load(state)
	if err != nil {
		t.Fatal(err)
	}
	a.admin.Username = "operator"
	m := a.modules(http.NewServeMux(), "localhost", home)
	now := time.Date(2026, 12, 20, 19, 0, 0, 0, time.UTC)
	rows := []schedule{}
	for _, freq := range []string{"Harian", "Mingguan"} {
		rows = append(rows, schedule{ID: freq, Name: "files:all", Clock: "02:00", Frequency: freq, Enabled: true, Next: now.Unix(), Retention: 2})
	}
	if atomicWrite(state+"/schedules", rows) != nil {
		t.Fatal("write")
	}
	done := make(chan bool, 2)
	for _, zone := range []int{-5, 9} {
		go func() { m.tick(now.In(time.FixedZone("local", zone*3600))); done <- true }()
	}
	<-done
	<-done
	rows, err = m.readSchedules()
	if err != nil || len(rows) != 2 || len(m.bundles()) != 2 {
		t.Fatal(err, rows, len(m.bundles()))
	}
	for i, days := range []int{1, 7} {
		if rows[i].Next != now.AddDate(0, 0, days).Unix() || rows[i].Result != "Berhasil" {
			t.Fatal(rows[i])
		}
	}
}
func TestCopyInterrupted53(t *testing.T) {
	dir := t.TempDir()
	src, dst := dir+"/input", dir+"/copy"
	f, err := os.Create(src)
	if err != nil || f.Truncate(64<<20) != nil || f.Close() != nil {
		t.Fatal("source")
	}
	job := &backupTask{file: dir + "/job"}
	done := make(chan bool, 1)
	go func() { done <- publishCopyJob(src, dst, job) }()
	for {
		select {
		case <-done:
			t.Fatal("transfer belum diinterupsi")
		case <-time.After(time.Millisecond):
		}
		parts, _ := filepath.Glob(dir + "/.part-*")
		if len(parts) == 1 {
			if st, e := os.Stat(parts[0]); e == nil && st.Size() > 0 {
				job.stop.Store(1)
				break
			}
		}
	}
	if <-done || regular(dst) {
		t.Fatal("published")
	}
	if parts, _ := filepath.Glob(dir + "/.part-*"); len(parts) > 0 {
		t.Fatal(parts)
	}
}
func watchMetadata53(t *testing.T, m *module) {
	engine := m.engine
	m.engine = func(ctx context.Context, method, path string) ([]byte, error) {
		data, err := engine(ctx, method, path)
		if err == nil && strings.HasSuffix(path, "/json") && regular(m.dir+"/resume-custom-lab") && !regular(m.dir+"/installed-custom-lab") {
			jobs, _ := filepath.Glob(m.dir + "/job-*")
			if len(jobs) == 1 && atomicWrite("/mnt/pre53", obj{"home": m.home, "state": m.dir, "job": jobs[0]}) == nil && atomicWrite(m.home+"/custom-lab/data/probe", 53) == nil {
				unix.Sync()
				t.Log("PREMETA53-CUT")
				for {
					time.Sleep(time.Second)
				}
			}
		}
		return data, err
	}
}
func TestBeforeMetadata53(t *testing.T) {
	if !deployGuest51("inspect53") {
		t.Skip()
	}
	var record struct{ State, Home, Job string }
	if !readJSON("/mnt/pre53", &record) {
		t.Fatal("stage")
	}
	a, err := load(record.State)
	if err != nil {
		t.Fatal(err)
	}
	m := a.modules(http.NewServeMux(), "localhost", record.Home)
	for i := 0; i < 2; i++ {
		m.reconcile()
		var job obj
		var probe int
		var plan resumePlan
		if !readJSON(record.Job, &job) || job["state"] != "interrupted" || job["retry"] != false || m.owned("custom-lab") || !readJSON(record.Home+"/custom-lab/data/probe", &probe) || probe != 53 || !readJSON(record.State+"/resume-custom-lab", &plan) {
			t.Fatal("interruption", job)
		}
		rows, err := m.containers(t.Context())
		if err != nil || len(rows) != 1 || rows[0]["id"] != plan.Services["app"].ID {
			t.Fatal("duplicate", err)
		}
	}
}
func TestQueuedRestore53(t *testing.T) {
	for _, mode := range []string{"cancel", "expired", "commit"} {
		t.Run(mode, func(t *testing.T) { queuedRestore53(t, mode) })
	}
}
func queuedRestore53(t *testing.T, mode string) {
	state, home := t.TempDir()+"/panel", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	m := &module{home: home, auth: &auth{dir: state}}
	called := make(chan bool, 1)
	w := httptest.NewRecorder()
	m.lock.Lock()
	start := time.Now()
	m.sessions = map[string]time.Time{"session": time.Now().Add(time.Minute)}
	m.startRestore(w, "session", "test", "restore", func(j *backupTask) bool {
		if mode == "commit" {
			m.mu.Lock()
			delete(m.sessions, "session")
			m.mu.Unlock()
			if !j.phase("Simpan", true) {
				return false
			}
		}
		called <- true
		return true
	})
	var result struct{ JobID string }
	if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &result) != nil {
		m.lock.Unlock()
		t.Fatal(w.Code)
	}
	t.Log("202", time.Since(start))
	value, ok := m.backupJobs.Load(result.JobID)
	want := "failed"
	if mode == "expired" {
		delete(m.sessions, "session")
	}
	if mode == "cancel" {
		want = "cancelled"
	}
	if !ok || mode == "cancel" && !value.(*backupTask).stop.CompareAndSwap(0, 1) {
		m.lock.Unlock()
		t.Fatal("cancel")
	}
	m.lock.Unlock()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if _, running := m.backupJobs.Load(result.JobID); running {
			continue
		}
		var row obj
		if !readJSON(state+"/job-"+result.JobID, &row) || row["state"] != want || len(called) != 0 {
			t.Fatal(row)
		}
		return
	}
	t.Fatal("timeout")
}
func verifyRecreate53(t *testing.T, m *module, p resumePlan) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "compose", "--project-name", "homelabs-custom-lab", "up", "-d", "--no-deps", "--force-recreate", "--pull", "never", "svc0", "svc7")
	cmd.Dir = m.appDir("custom-lab")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(output))
	}
	rows, err := m.containers(ctx)
	if err != nil || len(rows) != 8 {
		t.Fatal("count", len(rows), err)
	}
	want := map[string]int64{"svc0": 250000000, "svc7": 500000000}
	for _, row := range rows {
		name := row["service"].(string)
		cpu, check := want[name]
		if !check {
			continue
		}
		id := row["id"].(string)
		current, ok := m.currentLimits(ctx, id)
		if !ok || id == p.Services[name].ID || row["managed"] != false || current.Memory != 128<<20 || current.NanoCPUs != cpu {
			t.Fatal(name, current)
		}
		delete(want, name)
	}
	if len(want) != 0 {
		t.Fatal(want)
	}
	t.Log("v53 dua layanan dibuat ulang, batas sesuai dan ID baru tidak diadopsi")
}
func TestReadOnlyNAS53(t *testing.T) {
	line, _ := os.ReadFile("/proc/cmdline")
	if !strings.Contains(string(line), " hlvm50 docker50 cut=client") {
		t.Skip()
	}
	dir := os.Getenv("HL_TEST_EMPTY_NAS")
	if dir != "/mnt/nfs" && dir != "/mnt/smb" || medium(dir) == "Lokal" {
		t.Fatal("NAS")
	}
	tmp, err := os.MkdirTemp(dir, "readonly53-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	src := t.TempDir() + "/data"
	if os.WriteFile(src, []byte("keep"), 0600) != nil || !publishCopy(src, tmp+"/prior") {
		t.Fatal("baseline")
	}
	view := t.TempDir()
	if err = unix.Mount(tmp, view, "", unix.MS_BIND, ""); err != nil {
		t.Fatal(err)
	}
	defer unix.Unmount(view, 0)
	if err = unix.Mount("", view, "", unix.MS_BIND|unix.MS_REMOUNT|unix.MS_RDONLY, ""); err != nil {
		t.Fatal(err)
	}
	if publishCopy(src, view+"/new") || digest(src) != digest(view+"/prior") {
		t.Fatal("read only")
	}
	if entries, err := os.ReadDir(view); err != nil || len(entries) != 1 {
		t.Fatal("partial")
	}
}
