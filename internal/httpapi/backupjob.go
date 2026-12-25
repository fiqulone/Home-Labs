package httpapi

import (
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type backupTask struct {
	restoring        bool
	active           func() bool
	file             string
	volume           string
	started          int64
	stop             atomic.Int32
	processed, total int64
	last             time.Time
	label            string
}

type backupWriter struct {
	io.Writer
	task *backupTask
}

func (j *backupTask) live() bool {
	return j == nil || j.stop.Load() != 1 && (j.active == nil || j.active())
}
func (j *backupTask) context() (context.Context, context.CancelFunc) {
	if j == nil {
		return context.Background(), func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(25 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				if !j.live() {
					cancel()
					return
				}
			}
		}
	}()
	var once sync.Once
	return ctx, func() { once.Do(func() { close(done); cancel() }) }
}
func (b backupWriter) Write(data []byte) (int, error) {
	if !b.task.live() {
		return 0, io.ErrClosedPipe
	}
	return b.Writer.Write(data)
}

type limitedWriter struct {
	dst  io.Writer
	left int64
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.left {
		return 0, io.ErrShortWrite
	}
	n, e := w.dst.Write(data)
	w.left -= int64(n)
	return n, e
}
func (j *backupTask) phase(text string, commit bool) bool {
	if j == nil {
		return true
	}
	if !j.live() {
		return false
	}
	if commit && !j.stop.CompareAndSwap(0, 2) || j.stop.Load() == 1 {
		return false
	}
	j.label = text
	j.processed = 0
	if commit {
		j.total = 0
	}
	return j.report(!commit)
}
func (j *backupTask) replicate(text string, total int64) bool {
	if j == nil {
		return true
	}
	if !j.live() {
		return false
	}
	j.stop.CompareAndSwap(2, 0)
	if j.stop.Load() != 0 {
		return false
	}
	j.label = text
	j.processed = 0
	j.total = total
	return j.report(true)
}
func (j *backupTask) seal() {
	if j != nil && j.stop.CompareAndSwap(0, 2) {
		j.label = "Menyelesaikan"
		j.report(false)
	}
}
func (j *backupTask) report(cancelable bool) bool {
	row := obj{"kind": "backup", "state": "running", "at": j.started, "volume": j.volume, "phase": j.label, "cancelable": cancelable}
	if j.restoring {
		row["kind"] = "restore"
	}
	if j.total > 0 {
		row["processedBytes"] = j.processed
		row["totalBytes"] = j.total
	}
	j.last = time.Now()
	return atomicWrite(j.file, row) == nil
}

type countedWriter struct {
	dst  io.Writer
	task *backupTask
}

func (w countedWriter) Write(data []byte) (int, error) {
	j := w.task
	if j == nil {
		return w.dst.Write(data)
	}
	if !j.live() {
		return 0, io.ErrClosedPipe
	}
	n, e := w.dst.Write(data)
	j.processed += int64(n)
	if e == nil && j.total > 0 && time.Since(j.last) >= time.Second && !j.report(true) {
		return n, io.ErrClosedPipe
	}
	return n, e
}
func (m *module) bundleScope(source string) string {
	return fingerprint([]string{source, digest(m.dir + "/targets"), stamp(m.home), digest(m.dir + "/connections")})
}
func (m *module) startBackup(w http.ResponseWriter, r *http.Request, source, scope string) bool {
	if r.Header.Get("Prefer") != "respond-async" {
		return false
	}
	id := "backup-" + rand.Text()
	j := &backupTask{file: m.dir + "/job-" + id, started: time.Now().Unix(), volume: stamp(m.home)}
	session := token(r)
	j.active = func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return session != "" && time.Now().Before(m.sessions[session])
	}
	if j.volume == "" || !j.active() || !j.phase("Menyiapkan cadangan", false) {
		fail(w, 503, "Jurnal tidak tersedia.")
		return true
	}
	m.backupJobs.Store(id, j)
	go func() {
		m.lock.Lock()
		defer m.lock.Unlock()
		defer m.backupJobs.Delete(id)
		row := obj{"kind": "backup", "state": "failed", "volume": j.volume, "at": j.started, "phase": "Periksa sumber, kapasitas dan tujuan."}
		var failed []string
		var result string
		if m.ready() && j.volume == stamp(m.home) && j.active() && j.phase("Menyalin data", false) {
			if strings.Contains(source, ":") {
				if scope == m.bundleScope(source) {
					b, problems, ok := m.packJob(source, "", j)
					if ok {
						result = b.ID
						failed = problems
					}
				}
			} else if check, _ := m.backupScope(m.home + "/database/SQLite/" + source + ".db"); check == scope {
				result = m.archiveJob(source, j)
				if result != "" {
					failed = m.missingCopies(result)
				}
			}
		}
		if result != "" {
			row["state"] = "ready"
			row["backupId"] = result
			row["failedCopies"] = failed
			row["phase"] = "Cadangan tersimpan."
		}
		if j.stop.Load() == 1 {
			row["state"] = "cancelled"
			row["phase"] = "Dibatalkan sebelum penerbitan"
			if result != "" {
				row["phase"] = "Dibatalkan, cadangan lokal tersimpan"
			}
		}
		if atomicWrite(j.file, row) != nil {
			m.record("Jurnal cadangan gagal diperbarui", id)
		}
	}()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(202)
	send(w, obj{"jobId": id})
	return true
}

func (m *module) startRestore(w http.ResponseWriter, session, name, action string, run func(*backupTask) bool) {
	id := "backup-" + rand.Text()
	j := &backupTask{file: m.dir + "/job-" + id, started: time.Now().Unix(), volume: stamp(m.home), restoring: true}
	if j.volume == "" || !j.phase("Menyiapkan pemulihan", false) {
		fail(w, 503, "Jurnal tidak tersedia.")
		return
	}
	j.active = func() bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return session != "" && time.Now().Before(m.sessions[session])
	}
	m.backupJobs.Store(id, j)
	go func() {
		m.lock.Lock()
		defer m.lock.Unlock()
		defer m.backupJobs.Delete(id)
		row := obj{"kind": "restore", "state": "failed", "volume": j.volume, "at": j.started, "phase": "Periksa sesi, arsip, tujuan dan kapasitas sebelum mengulang."}
		if m.ready() && j.volume == stamp(m.home) && j.stop.Load() == 0 && j.active() && run(j) {
			row["state"] = "ready"
			row["phase"] = action + " · " + name
			m.record(action, name)
		} else if j.stop.Load() == 1 {
			row["state"] = "cancelled"
			row["phase"] = "Pemulihan dibatalkan."
		}
		if atomicWrite(j.file, row) != nil {
			m.record("Jurnal pemulihan gagal diperbarui", id)
		}
	}()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(202)
	send(w, obj{"jobId": id})
}
