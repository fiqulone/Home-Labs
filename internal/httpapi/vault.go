package httpapi

import (
	"crypto/rand"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type target struct {
	Volume  string `json:"volumeId,omitempty"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

func probeTarget(dir string) bool {
	f, e := os.CreateTemp(dir, ".check-")
	if e != nil {
		return false
	}
	name := f.Name()
	marker := rand.Text()
	original, statErr := f.Stat()
	_, writeErr := f.WriteString(marker)
	flushErr := f.Sync()
	data := make([]byte, len(marker))
	_, readErr := f.ReadAt(data, 0)
	closeErr := f.Close()
	now, err := os.Lstat(name)
	if statErr != nil || err != nil || !os.SameFile(original, now) {
		return false
	}

	removed := os.Remove(name) == nil
	return writeErr == nil && flushErr == nil && closeErr == nil && readErr == nil && string(data) == marker && removed
}
func (m *module) targets(w http.ResponseWriter, r *http.Request) {
	file := m.dir + "/targets"
	rows, ok := m.loadTargets()
	if !ok {
		w.WriteHeader(503)
		return
	}
	id := r.PathValue("id")
	if r.Method == "GET" {
		send(w, append([]target{{ID: "local", Name: "/HOME/backup", Enabled: true, Volume: "home"}}, rows...))
		return
	}
	if strings.HasSuffix(r.URL.Path, "/test") {
		dir := ""
		if id == "local" {
			dir = m.folder("backup")
		} else {
			for _, t := range rows {
				if t.ID == id {
					dir = m.targetDir(t, false)
				}
			}
		}
		var stat unix.Statfs_t
		if dir != "" && unix.Statfs(dir, &stat) == nil {
			if probeTarget(dir) {
				send(w, obj{"availableBytes": stat.Bavail * uint64(stat.Bsize), "ok": true})
				return
			}
		}
		fail(w, 503, "Tujuan tidak dapat ditulis.")
		return
	}
	var x target
	if r.Method != "DELETE" && (!body(r, &x) || !safeName.MatchString(x.Name)) {
		fail(w, 422, "Nama tujuan tidak valid.")
		return
	}
	if id == "" {
		x.ID = rand.Text()
		for _, t := range rows {
			if strings.EqualFold(t.Name, x.Name) || x.Volume != "" && x.Volume != "home" && x.Volume == t.Volume {
				fail(w, 409, "Nama atau volume sudah dipakai.")
				return
			}
		}
		if m.targetDir(x, true) == "" {
			w.WriteHeader(503)
			return
		}
		saveReply(w, file, append(rows, x))
		return
	}
	for i, t := range rows {
		if t.ID == id {
			if r.Method == "DELETE" {
				rows = append(rows[:i], rows[i+1:]...)
			} else {
				for _, other := range rows {
					if other.ID != id && strings.EqualFold(other.Name, x.Name) {
						fail(w, 409, "Nama tujuan sudah dipakai.")
						return
					}
				}
				x.ID = id
				x.Volume = t.Volume
				rows[i] = x
			}
			saveReply(w, file, rows)
			return
		}
	}
	w.WriteHeader(404)
}
func lockedBackup(file string) bool {
	path := file + ".lock"
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return false
	}
	var locked bool
	return !regular(path) || !readJSON(path, &locked) || locked
}
func (m *module) vault(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	path := r.URL.Path
	id := r.PathValue("id")
	if strings.HasPrefix(path, "/_core/backups/targets") {
		m.targets(w, r)
		return
	}
	if strings.HasPrefix(path, "/_core/backups/") && strings.HasPrefix(id, "zip-") {
		m.bundleAction(w, r, id)
		return
	}
	if strings.HasPrefix(path, "/_core/databases/") && id != "sqlite" && !strings.Contains(path, "/files/") {
		m.profileTransfer(w, r, id)
		return
	}
	db := m.folder("database/SQLite")
	dir := m.folder("backup/database")
	if db == "" || dir == "" {
		fail(w, 503, "Periksa volume HOME.")
		return
	}
	if strings.HasSuffix(path, "/sources") {
		entries, e := os.ReadDir(db)
		if e != nil {
			w.WriteHeader(503)
			return
		}
		rows := []obj{}
		for _, entry := range entries {
			n := strings.TrimSuffix(entry.Name(), ".db")
			if st, e := entry.Info(); e == nil && safeName.MatchString(n) && n != entry.Name() && st.Mode().IsRegular() {
				rows = append(rows, obj{"id": n, "name": n, "bytes": st.Size(), "method": "SQLite"})
			}
		}
		send(w, m.extraSources(rows))
		return
	}
	backup := strings.HasPrefix(path, "/_core/backups/")
	if !backup {
		if id != "sqlite" {
			fail(w, 422, "Hanya SQLite.")
			return
		}
		if !strings.Contains(path, "/files/") {
			m.transfer(w, r, db)
			return
		}
		dir = db
		id = r.PathValue("fileId")
	}
	file := dir + "/" + id + ".db"
	if !safeName.MatchString(id) || !regular(file) {
		w.WriteHeader(404)
		return
	}
	if backup && r.Method == "PATCH" {
		var x struct{ Protected *bool }
		if !body(r, &x) || x.Protected == nil {
			w.WriteHeader(400)
			return
		}
		if atomicWrite(file+".lock", *x.Protected) != nil {
			w.WriteHeader(503)
			return
		}
		m.record("Proteksi diubah", id)
		send(w, x)
		return
	}
	sum := digest(file)
	blocked := sum == ""
	if backup {
		protected := lockedBackup(file)
		var source string
		if protected || !readJSON(file+".source", &source) || source == "" {
			blocked = true
		}
		other := false
		entries, _ := os.ReadDir(dir)
		for _, v := range entries {
			f := dir + "/" + v.Name()
			var owner, hash string
			if f != file && strings.HasSuffix(f, ".db") && readJSON(f+".source", &owner) && owner == source && readJSON(f+".json", &hash) && hash != "" && digest(f) == hash && validDB(f) {
				other = true
				break
			}
		}
		blocked = blocked || !other
	} else {
		rows, e := m.readSchedules()
		blocked = blocked || e != nil || !regular(file+".owned")
		for _, s := range rows {
			if s.Name == id {
				blocked = true
			}
		}
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			if _, e := os.Lstat(file + suffix); !os.IsNotExist(e) {
				blocked = true
			}
		}
	}
	if !m.confirm(w, r, id, sum, blocked) {
		return
	}
	if !m.ready() || os.Remove(file) != nil {
		w.WriteHeader(409)
		return
	}
	for _, suffix := range []string{".json", ".lock", ".source", ".owned", ".schedule"} {
		os.Remove(file + suffix)
	}
	m.record("Dihapus", id)
	w.WriteHeader(204)
}
func (m *module) transfer(w http.ResponseWriter, r *http.Request, db string) {
	job := rand.Text()
	if id := r.PathValue("exportId"); id != "" {
		if !validExport(m.dir+"/export-"+id, id, "", r) {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Content-Disposition", "attachment; filename=export.db")
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeFile(w, r, m.dir+"/export-"+id)
		return
	}
	result := obj{"state": "ready", "jobId": job}
	if strings.HasSuffix(r.URL.Path, "/exports") {
		var x struct{ TargetID string }
		if !body(r, &x) || !safeName.MatchString(x.TargetID) {
			w.WriteHeader(422)
			return
		}
		dst := m.dir + "/export-" + job
		until := time.Now().Add(10 * time.Minute)
		if !copyDB(db+"/"+x.TargetID+".db", dst) {
			fail(w, 422, "Ekspor gagal.")
			return
		}
		if hash := digest(dst); hash == "" || !atomicExport(dst, "", hash, until, r) {
			os.Remove(dst)
			fail(w, 422, "Ekspor gagal.")
			return
		}
		result["exportId"] = job
		expireExport(dst, until.Unix())
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 65<<20)
		if r.ParseMultipartForm(1<<20) != nil {
			fail(w, 422, "Unggah berkas SQLite.")
			return
		}
		defer r.MultipartForm.RemoveAll()
		name := r.FormValue("newName")
		src, _, e := r.FormFile("file")
		if e != nil {
			w.WriteHeader(422)
			return
		}
		defer src.Close()
		if !safeName.MatchString(name) {
			w.WriteHeader(422)
			return
		}
		tmp, e := os.CreateTemp(db, ".import-")
		if e != nil {
			w.WriteHeader(503)
			return
		}
		defer os.Remove(tmp.Name())
		n, e := io.Copy(tmp, io.LimitReader(src, (64<<20)+1))
		tmp.Close()
		dst := db + "/" + name + ".db"
		if e != nil || n < 100 || n > 64<<20 || !m.operation("Impor SQLite", name, func() bool {
			free := func() bool { return sqliteTargetFree(dst) }
			return free() && checkedDBCopy(tmp.Name(), dst, nil, free) && validDB(dst) && markOrCleanSQLite(dst)
		}) {
			fail(w, 422, "Berkas tidak valid atau nama sudah ada.")
			return
		}

		result["name"] = name
	}
	if atomicWrite(m.dir+"/job-"+job, result) != nil {
		w.WriteHeader(503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(202)
	fmt.Fprintf(w, `{"jobId":"%s","state":"ready"}`, job)
}
