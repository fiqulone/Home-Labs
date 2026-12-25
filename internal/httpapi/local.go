package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"fmt"
	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
	"golang.org/x/sys/unix"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type obj = map[string]any
type module struct {
	visits     projectVisits
	images     imageCache
	backupJobs sync.Map
	reserved   map[string]bool
	*extensions
	engine func(context.Context, string, string) ([]byte, error)
	*auth
	home string

	lock     sync.Mutex
	plans    map[string]plan
	terminal terminalSlot
}

func send(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(obj{"error": msg})
}
func atomicWrite(path string, data any) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".write-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(data)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	return syncDir(filepath.Dir(path))
}
func identity(path string) unix.Statx_t {
	var s unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BASIC_STATS|unix.STATX_MNT_ID, &s) != nil || s.Mask&unix.STATX_MNT_ID == 0 || s.Mode&unix.S_IFMT != unix.S_IFDIR {
		return unix.Statx_t{}
	}
	return s
}
func (m *module) ready() bool {
	return Registered(m.dir, m.home)
}
func (m *module) folder(rel string) string {
	if !m.ready() {
		return ""
	}
	p := m.home
	for _, part := range strings.Split(rel, "/") {
		p = filepath.Join(p, part)
		if e := os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
			return ""
		}
		if identity(p).Mnt_id != identity(m.home).Mnt_id {
			return ""
		}
	}
	return p
}

var safeName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,60}$")

func regular(p string) bool {
	s, e := os.Lstat(p)
	return e == nil && s.Mode().IsRegular()
}
func digest(path string) string {
	if !regular(path) {
		return ""
	}
	f, e := os.Open(path)
	if e != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func sqlite(path string, write bool) (*sql.DB, error) {
	mode := "ro"
	if write {
		mode = "rwc"
	}
	query := "mode=" + mode
	if !write && !hotSidecar(path) {
		query += "&immutable=1"
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: query}
	db, e := sql.Open("sqlite3", dsn.String())
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	return db, nil
}
func hotSidecar(path string) bool {
	if st, e := os.Lstat(path + "-wal"); e == nil && st.Size() > 0 {
		return true
	} else if e != nil && !os.IsNotExist(e) {
		return true
	}
	if _, e := os.Lstat(path + "-journal"); e == nil || !os.IsNotExist(e) {
		return true
	}
	return false
}
func sqliteHeaderOK(path string) bool {
	if !regular(path) {
		return false
	}
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	header := make([]byte, 100)
	n, e := io.ReadFull(f, header)
	f.Close()
	return e == nil && n >= 100 && string(header[:16]) == "SQLite format 3\x00"
}
func validDB(path string) bool { return validDBContext(context.Background(), path) }
func validDBContext(ctx context.Context, path string) bool {
	if !sqliteHeaderOK(path) {
		return false
	}
	db, e := sqlite(path, false)
	if e != nil {
		return false
	}
	defer db.Close()
	return sqliteHealthy(ctx, db)
}
func copyDB(src, dst string) bool { return copyDBJob(src, dst, nil) }
func copyDBJob(src, dst string, job *backupTask) bool {
	return checkedDBCopy(src, dst, job, func() bool { return true })
}
func sqliteTargetFree(path string) bool {
	for _, suffix := range []string{"", ".owned", "-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}
func markOrCleanSQLite(path string) bool {
	if markSQLite(path) {
		return true
	}
	os.Remove(path)
	os.Remove(path + ".owned")
	syncDir(filepath.Dir(path))
	return false
}
func markSQLite(path string) bool {
	tmp := path + ".owned-" + rand.Text()
	defer os.Remove(tmp)
	return regular(path) && atomicWrite(tmp, true) == nil && os.Link(tmp, path+".owned") == nil && syncDir(filepath.Dir(path)) == nil
}
func checkedDBCopy(src, dst string, job *backupTask, check func() bool) bool {
	ctx, cancel := job.context()
	defer cancel()
	if !validDBContext(ctx, src) {
		return false
	}
	db, e := sqlite(src, false)
	if e != nil {
		return false
	}
	defer db.Close()
	tmp := dst + "-" + rand.Text()
	defer os.Remove(tmp)
	if _, e = db.ExecContext(ctx, "VACUUM INTO ?", tmp); e != nil || !validDBContext(ctx, tmp) || os.Chmod(tmp, 0600) != nil {
		return false
	}
	f, e := os.Open(tmp)
	if e != nil {
		return false
	}
	defer f.Close()
	return f.Sync() == nil && check() && job.phase("Menyimpan hasil", true) && os.Link(tmp, dst) == nil && syncDir(filepath.Dir(dst)) == nil
}
func (m *module) data(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	path := r.URL.Path
	if path == "/_core/databases" {
		send(w, m.sources())
		return
	}
	dbdir := m.folder("database/SQLite")
	if dbdir == "" {
		fail(w, 503, "Volume HOME belum siap atau akses ditolak.")
		return
	}
	backup := strings.HasPrefix(path, "/_core/backups")
	dir := dbdir
	if backup {
		dir = m.folder("backup/database")
		if dir == "" {
			fail(w, 503, "Tujuan backup tidak tersedia.")
			return
		}
	}
	id := r.PathValue("id")
	if key, _, _ := strings.Cut(id, "~"); backup && strings.HasPrefix(key, "zip-") && safeName.MatchString(key) && regular(m.dir+"/bundle-"+key) {
		m.bundleAction(w, r, id)
		return
	}
	var in struct{ Name, SourceID, ConfirmName, PlanID string }
	if r.Method != "GET" && r.ContentLength != 0 && !decodeJSON(w, r, 4096, &in) {
		fail(w, 400, "Data tidak valid.")
		return
	}
	if id == "" && r.Method == "GET" {
		entries, e := os.ReadDir(dir)
		if e != nil {
			fail(w, 503, "Gagal membaca folder.")
			return
		}
		list := []obj{}
		for _, entry := range entries {
			name := strings.TrimSuffix(entry.Name(), ".db")
			if !safeName.MatchString(name) || entry.Name() != name+".db" {
				continue
			}
			st, e := entry.Info()
			if e != nil || !st.Mode().IsRegular() {
				continue
			}
			var protected bool
			if backup {
				protected = lockedBackup(dir + "/" + name + ".db")
			}
			list = append(list, obj{"protected": protected, "name": name, "id": name, "bytes": st.Size(), "at": st.ModTime().Unix()})
		}
		if backup {
			list = m.bundleList(m.copies(list))
		}
		send(w, list)
		return
	}
	if id == "" && !backup {
		if safeName.MatchString(in.Name) {
			p := dir + "/" + in.Name + ".db"
			if !sqliteTargetFree(p) {
				fail(w, 409, "Gunakan nama baru.")
				return
			}
			f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e == nil {
				f.Close()
				db, e := sqlite(p, true)
				if e == nil {
					_, e = db.Exec("VACUUM")
					db.Close()
					if e == nil {
						if !markOrCleanSQLite(p) {
							fail(w, 503, "Kepemilikan SQLite belum terkonfirmasi.")
							return
						}
						send(w, obj{"id": in.Name})
						return
					}
				}
				os.Remove(p)
			}
		}
		fail(w, 409, "Gunakan nama baru dengan huruf, angka, - atau _.")
		return
	}
	if id == "" && backup && strings.Contains(in.SourceID, ":") {
		s, e := m.inputs(in.SourceID)
		if e != nil {
			fail(w, 422, e.Error())
			return
		}
		rows, ok := m.loadTargets()
		if !ok || !capacityFor(m.home, s.bytes) {
			fail(w, 409, "Periksa kapasitas dan tujuan.")
			return
		}
		labels := []string{}
		for _, t := range rows {
			if t.Enabled {
				label := t.Name
				if !capacityFor(m.targetDir(t, false), s.bytes) {
					label += " (tidak tersedia)"
				}
				labels = append(labels, label)
			}
		}
		scope := m.bundleScope(in.SourceID)
		if strings.HasSuffix(path, "/validate") {
			key := rand.Text()
			m.plans[key] = plan{token(r), scope, time.Now().Add(2 * time.Minute)}
			send(w, obj{"planId": key, "bytes": s.bytes, "target": m.home + "/backup/" + s.kind, "copies": labels, "label": s.label})
			return
		}
		if !m.consume(in.PlanID, r, scope) {
			w.WriteHeader(409)
			return
		}
		if m.startBackup(w, r, in.SourceID, scope) {
			return
		}
		b, f, ok := m.pack(in.SourceID, "")
		if !ok {
			fail(w, 503, "Arsip gagal. Periksa hak akses, sumber dan utilitas backup.")
			return
		}
		send(w, obj{"id": b.ID, "failedCopies": f})
		return
	}
	if id == "" && backup && safeName.MatchString(in.SourceID) {
		src := dbdir + "/" + in.SourceID + ".db"
		scope, targets := m.backupScope(src)
		if scope == "" {
			fail(w, 409, "Periksa sumber, kapasitas dan profil tujuan.")
			return
		}
		if strings.HasSuffix(path, "/validate") {
			if !validDB(src) {
				fail(w, 422, "Sumber tidak valid.")
				return
			}
			st, err := os.Stat(src)
			if err != nil || !m.ready() {
				fail(w, 409, "Sumber berubah.")
				return
			}
			key := rand.Text()
			m.plans[key] = plan{Owner: token(r), Source: scope, Until: time.Now().Add(2 * time.Minute)}
			send(w, obj{"planId": key, "bytes": st.Size(), "target": dir, "copies": targets})
			return
		}
		if m.consume(in.PlanID, r, scope) {
			if m.startBackup(w, r, in.SourceID, scope) {
				return
			}
			if name := m.archive(in.SourceID); name != "" {
				failed := m.missingCopies(name)
				send(w, obj{"id": name, "failedCopies": failed})
				return
			}
		}
		fail(w, 409, "Rencana kedaluwarsa atau backup gagal.")
		return
	}
	fileID := id
	var replica *target
	if targetID, n, ok := strings.Cut(id, "~"); backup && ok {
		rows, _ := m.loadTargets()
		dir = ""
		for _, t := range rows {
			if t.ID == targetID {
				dir = m.targetDir(t, false)
				replica = &t
				break
			}
		}
		if dir == "" {
			fail(w, 503, "Periksa volume salinan.")
			return
		}
		fileID = n
	}
	p := dir + "/" + fileID + ".db"
	if !safeName.MatchString(fileID) || !regular(p) {
		fail(w, 404, "Berkas tidak ditemukan.")
		return
	}
	if backup {
		var sum string
		b, _ := os.ReadFile(p + ".json")
		asyncRestore := strings.HasSuffix(path, "/restore") && r.Header.Get("Prefer") == "respond-async"
		if json.Unmarshal(b, &sum) != nil || sum == "" || !asyncRestore && (digest(p) != sum || !validDB(p)) {
			fail(w, 422, "Verifikasi integritas gagal.")
			return
		}
		if strings.HasSuffix(path, "/restore-plan") {
			st, e := os.Stat(p)
			if e != nil || !capacityFor(dbdir, st.Size()) {
				fail(w, 409, "Ruang penyimpanan tidak cukup untuk memulihkan SQLite.")
				return
			}
			key := rand.Text()
			m.plans[key] = plan{Owner: token(r), Source: p + sum, Until: time.Now().Add(2 * time.Minute)}
			send(w, obj{"planId": key})
			return
		}
		if strings.HasSuffix(path, "/restore") {
			dst := dbdir + "/" + in.Name + ".db"
			async := r.Header.Get("Prefer") == "respond-async"
			usable := func(job *backupTask, full bool) bool {
				if async && job == nil && !m.valid(r) || !m.ready() || m.folder("database/SQLite") != dbdir || replica != nil && m.targetDir(*replica, false) != dir {
					return false
				}
				if !sqliteTargetFree(dst) {
					return false
				}
				return regular(p) && (!full || digestJob(p, job) == sum)
			}
			if !m.consume(in.PlanID, r, p+sum) || in.ConfirmName != id || !safeName.MatchString(in.Name) || !usable(nil, !async) {
				fail(w, 409, "Pemulihan gagal. Periksa konfirmasi dan gunakan nama baru.")
				return
			}
			restore := func(job *backupTask) bool {
				st, e := os.Stat(p)
				if e != nil || !capacityFor(dbdir, st.Size()) {
					return false
				}
				return job.phase("Memeriksa dan menyalin SQLite", false) && usable(job, true) && checkedDBCopy(p, dst, job, func() bool { return usable(job, true) }) && validDB(dst) && markOrCleanSQLite(dst)
			}
			if async {
				m.startRestore(w, token(r), in.Name, "Pemulihan selesai", restore)
				return
			}
			if !m.operation("Pulihkan SQLite", in.Name, func() bool { return restore(nil) }) {
				fail(w, 409, "Pemulihan gagal. Periksa konfirmasi dan gunakan nama baru.")
				return
			}
			m.record("Salinan dipulihkan", in.Name)
		} else if r.Method == "POST" {
			m.record("Verifikasi berhasil", id)
		}
		send(w, obj{"verified": true})
		return
	}
	if !sqliteHeaderOK(p) {
		fail(w, 422, "Database rusak atau tidak dapat diperiksa.")
		return
	}
	db, e := sqlite(p, false)
	if e == nil {
		defer db.Close()
		if r.URL.Query().Has("table") {
			previewTable(w, r, db)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !sqliteHealthy(ctx, db) {
			fail(w, 422, "Database rusak atau tidak dapat diperiksa.")
			return
		}
		rows, e := db.QueryContext(ctx, "SELECT name FROM pragma_table_list WHERE schema='main' AND type IN ('table','virtual') AND lower(substr(name,1,7))!='sqlite_' ORDER BY name LIMIT 500")
		if e == nil {
			defer rows.Close()
			tables := []string{}
			for rows.Next() {
				var name string
				if rows.Scan(&name) != nil {
					fail(w, 422, "Tabel tidak dapat dibaca.")
					return
				}
				tables = append(tables, name)
			}
			if rows.Err() != nil {
				fail(w, 422, "Tabel tidak dapat dibaca.")
				return
			}
			send(w, obj{"tables": tables})
			return
		}
	}
	fail(w, 422, "SQLite tidak dapat dibuka.")
}
func (m *module) settings(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/password") {
		m.preferences(w, r)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var in struct{ Theme, CurrentPassword, NewPassword, Code string }
	if r.Method == "PATCH" && !decodeJSON(w, r, 4096, &in) {
		fail(w, 400, "Data tidak valid.")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/password") {
		allowed, gateErr := m.gateReserve(time.Now())
		if gateErr != nil {
			fail(w, 503, "Penyimpanan gagal.")
			return
		}
		if !allowed {
			fail(w, 429, "Terlalu banyak percobaan. Tunggu lalu coba lagi.")
			return
		}
		if len([]rune(in.NewPassword)) < 8 || subtle.ConstantTimeCompare(hash(in.CurrentPassword, m.admin.Salt), m.admin.Hash) != 1 {
			fail(w, 403, "Periksa kata sandi lama dan panjang kata sandi baru.")
			return
		}
		a := m.admin
		counter, ok := codeCounter(a.Secret, in.Code, time.Now())
		if a.Secret != "" && (!ok || a.Last >= counter) {
			fail(w, 403, "Gunakan kode autentikator baru.")
			return
		}
		if a.Secret != "" {
			a.Last = counter
		}
		a.Salt = make([]byte, 16)
		rand.Read(a.Salt)
		a.Hash = hash(in.NewPassword, a.Salt)
		if atomicWrite(m.dir+"/account", a) != nil {
			fail(w, 503, "Penyimpanan gagal.")
			return
		}
		m.admin = a
		m.saved, _ = os.ReadFile(m.dir + "/account")
		m.gateClear()
		for k := range m.sessions {
			m.endSession(k)
		}
		send(w, obj{"ok": true})
		return
	}
}
