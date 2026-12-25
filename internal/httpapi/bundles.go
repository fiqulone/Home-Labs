package httpapi

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type bundle struct {
	Stack                                   string
	Expanded                                int64
	ID, Source, Kind, Label, Hash, Schedule string
	Copies                                  map[string]string
	At, Size                                int64
	Protected                               bool
}
type inputSet struct {
	kind, label, root string
	items             []string
	bytes             int64
	profile           profile
	database          string
}

func (m *module) extraSources(list []obj) []obj {
	add := func(id, label, kind string) { list = append(list, obj{"id": id, "name": label, "method": kind}) }
	if identity(m.home+"/Files").Ino != 0 {
		add("files:all", "Files · Semua folder", "ZIP")
	}
	add("settings:panel", "Pengaturan panel", "ZIP")
	entries, _ := os.ReadDir(m.dir)
	for _, f := range entries {
		id, ok := strings.CutPrefix(f.Name(), "installed-")
		if ok && m.owned(id) {
			add("app:"+id, "Aplikasi · "+id+" (hentikan dahulu)", "ZIP")
			add("container:"+id, "Container · "+id+" (konfigurasi)", "ZIP")
		}
	}
	all, _ := m.profiles(nil)
	for _, p := range all {
		if p.Manager.Password != "" && permitted(p) {
			add("db:"+p.ID, p.Name+" · "+p.Engine, p.Engine)
		}
	}
	return list
}
func permitted(p profile) bool {
	for _, n := range strings.Split(os.Getenv("HL_DB_ENDPOINTS"), ",") {
		if n == p.Engine+"@"+p.addr() {
			return true
		}
	}
	return false
}
func (m *module) inputs(source string) (inputSet, error) {
	var set inputSet
	if !m.ready() {
		return set, os.ErrInvalid
	}
	kind, id, ok := strings.Cut(source, ":")
	if !ok {
		return set, os.ErrInvalid
	}
	switch kind {
	case "files":
		if id != "all" {
			return set, os.ErrInvalid
		}
		set.kind = "files"
		set.label = "Files"
		set.root = m.home + "/Files"
	case "settings":
		if id != "panel" {
			return set, os.ErrInvalid
		}
		set.kind = "settings"
		set.label = "Pengaturan"
		set.root = m.dir
		for _, f := range []string{"preferences", "schedules", "targets", "display", "notifications"} {
			if st, e := os.Lstat(set.root + "/" + f); e == nil && st.Mode().IsRegular() {
				set.items = append(set.items, f)
				set.bytes += st.Size()
			}
		}
		if len(set.items) == 0 {
			return set, fmt.Errorf("Belum ada pengaturan tersimpan.")
		}
		return set, nil
	case "app", "container":
		if !m.owned(id) {
			return set, os.ErrInvalid
		}
		set.root = m.appDir(id)
		set.label = id
		if kind == "container" {
			set.kind = "containers"
			set.items = []string{"compose.yaml"}
			s, e := os.Stat(set.root + "/compose.yaml")
			if e != nil {
				return set, e
			}
			set.bytes = s.Size()
			return set, nil
		}
		set.kind = "applications"
		rows, e := m.containers(context.Background())
		if e != nil {
			return set, e
		}
		found := false
		for _, c := range rows {
			if c["project"] == "homelabs-"+id {
				found = true
				if c["state"] != "exited" {
					return set, fmt.Errorf("Hentikan seluruh layanan aplikasi sebelum backup.")
				}
			}
		}
		if !found {
			return set, os.ErrInvalid
		}
	case "db":
		key, n, _ := strings.Cut(id, ":")
		all, e := m.profiles(nil)
		if e != nil {
			return set, e
		}
		p, ok := all[key]
		if !ok || !permitted(p) || p.Manager.Password == "" || !p.local() || p.Engine != "redis" && !managedName.MatchString(n) || p.Engine == "redis" && n != "" {
			return set, fmt.Errorf("Periksa profil lokal dan nama database hl_.")
		}
		set.kind = "database"
		set.profile = p
		set.label = p.Name + " " + n
		set.database = n
		return set, checkTool(p.Engine)
	default:
		return set, os.ErrInvalid
	}
	if identity(set.root).Mnt_id != identity(m.home).Mnt_id {
		return set, os.ErrInvalid
	}
	e := filepath.WalkDir(set.root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if identity(path).Mnt_id != identity(m.home).Mnt_id || len(set.items) >= 100000 {
				return os.ErrInvalid
			}
			if path != set.root {
				name, err := filepath.Rel(set.root, path)
				if err != nil || !filepath.IsLocal(name) {
					return os.ErrInvalid
				}
				set.items = append(set.items, name+"/")
			}
			return nil
		}
		if id == layarID && path == m.appDir(layarID)+"/data/app/.files.sock" && d.Type()&os.ModeSocket != 0 {
			return nil
		}
		info, e := d.Info()
		if e != nil || !info.Mode().IsRegular() || len(set.items) >= 100000 {
			return os.ErrInvalid
		}
		name, e := filepath.Rel(set.root, path)
		if e != nil || !filepath.IsLocal(name) {
			return os.ErrInvalid
		}
		set.items = append(set.items, name)
		set.bytes += info.Size()
		return nil
	})
	if e == nil && len(set.items) == 0 {
		e = fmt.Errorf("Sumber kosong.")
	}
	return set, e
}
func encodeEntryName(name string) string {
	if !strings.ContainsAny(name, "\\%") {
		return name
	}
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		switch name[i] {
		case '\\':
			b.WriteString("%5C")
		case '%':
			b.WriteString("%25")
		default:
			b.WriteByte(name[i])
		}
	}
	return b.String()
}
func decodeEntryName(name string) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		if name[i] != '%' {
			b.WriteByte(name[i])
			continue
		}
		if i+2 >= len(name) {
			return "", false
		}
		switch name[i+1 : i+3] {
		case "5C":
			b.WriteByte('\\')
		case "25":
			b.WriteByte('%')
		default:
			return "", false
		}
		i += 2
	}
	decoded := b.String()
	return decoded, decoded != name && encodeEntryName(decoded) == name
}
func entryNameMarked(extra []byte) (bool, bool) {
	marked := false
	for len(extra) > 0 {
		if len(extra) < 4 {
			return false, false
		}
		id := binary.LittleEndian.Uint16(extra)
		size := int(binary.LittleEndian.Uint16(extra[2:]))
		if size > len(extra)-4 {
			return false, false
		}
		if id == 0x6c68 {
			if marked || size != 1 || extra[4] != 1 {
				return false, false
			}
			marked = true
		}
		extra = extra[4+size:]
	}
	return marked, true
}
func filesEntry(w *zip.Writer, name string) (io.Writer, error) {
	encoded := encodeEntryName(name)
	if encoded == name {
		return w.Create(name)
	}
	return w.CreateHeader(&zip.FileHeader{Name: encoded, Method: zip.Deflate, Extra: []byte{0x68, 0x6c, 1, 0, 1}})
}
func (s inputSet) write(w *zip.Writer) error { return s.writeTask(w, nil) }
func (s inputSet) writeTask(w *zip.Writer, job *backupTask) error {
	if s.kind == "database" {
		return s.dump(w)
	}
	dir, e := os.Open(s.root)
	if e != nil {
		return e
	}
	defer dir.Close()
	entry := func(name string, info os.FileInfo) (io.Writer, error) {
		if s.kind == "files" {
			return filesEntry(w, name)
		}
		return archiveEntry(w, name, info, s.kind == "applications")
	}
	for _, name := range s.items {
		fd, e := unix.Openat2(int(dir.Fd()), name, &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_XDEV | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_BENEATH})
		if e != nil {
			return e
		}
		f := os.NewFile(uintptr(fd), name)
		before, e := f.Stat()
		if e == nil && before.IsDir() && strings.HasSuffix(name, "/") {
			f.Close()
			if _, err := entry(name, before); err != nil {
				return err
			}
			continue
		}
		if e != nil || !before.Mode().IsRegular() || strings.HasSuffix(name, "/") {
			f.Close()
			return os.ErrInvalid
		}
		z, e := entry(name, before)
		if e != nil {
			f.Close()
			return e
		}
		n, e := io.Copy(countedWriter{z, job}, f)
		after, bad := f.Stat()
		f.Close()
		if e != nil || bad != nil || n != before.Size() || after.Size() != n || !before.ModTime().Equal(after.ModTime()) {
			return os.ErrInvalid
		}
	}
	return nil
}
func (m *module) bundleCapacity(b bundle, path string) bool {
	st, e := os.Stat(path)
	if e != nil || !st.Mode().IsRegular() || b.Size < 0 || b.Expanded < 0 {
		return false
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		return false
	}
	defer z.Close()
	if len(z.File) == 0 || len(z.File) > 100000 {
		return false
	}
	var expanded int64
	for _, f := range z.File {
		if f.UncompressedSize64 > math.MaxInt64 || expanded > math.MaxInt64-int64(f.UncompressedSize64) {
			return false
		}
		expanded += int64(f.UncompressedSize64)
	}
	return capacityForTotal(m.home, max(b.Size, st.Size()), max(b.Expanded, expanded))
}
func unpack(file, root string) bool {
	return unpackTask(file, root, nil)
}
func unpackTask(file, root string, job *backupTask) bool {
	return unpackEntries(file, root, job, false)
}
func unpackEntries(file, root string, job *backupTask, dataOnly bool) bool {
	z, e := zip.OpenReader(file)
	if e != nil {
		return false
	}
	defer z.Close()
	if len(z.File) == 0 || len(z.File) > 100000 {
		return false
	}
	seen := map[string]bool{}
	required := map[string]bool{}
	for _, f := range z.File {
		raw, directory := strings.CutSuffix(f.Name, "/")
		name := raw
		marked, valid := entryNameMarked(f.Extra)
		if !valid || !job.live() {
			return false
		}
		if marked {
			decoded, ok := decodeEntryName(raw)
			if !ok {
				return false
			}
			name = decoded
		}
		if name == "." || !filepath.IsLocal(name) || filepath.Clean(name) != name || strings.Contains(name, "\x00") || !marked && strings.Contains(name, "\\") {
			return false
		}
		if !directory && required[name] || strings.Count(name, "/") > 256 || len(name) > 4095 || len(raw) > 3*4095 {
			return false
		}
		for parent := filepath.Dir(name); parent != "."; parent = filepath.Dir(parent) {
			if required[parent] {
				break
			}
			required[parent] = true
			if isDir, exists := seen[parent]; exists && !isDir {
				return false
			}
		}
		if _, exists := seen[name]; exists {
			return false
		}
		seen[name] = directory
		full := name
		if directory {
			full += "/"
		}
		if dataOnly && !strings.HasPrefix(full, "data/") && full != "compose.yaml" {
			continue
		}
		if directory {
			if f.Mode().Type() != os.ModeDir || f.UncompressedSize64 != 0 || f.CompressedSize64 != 0 || f.CRC32 != 0 || root != "" && os.MkdirAll(filepath.Join(root, name), 0700) != nil {
				return false
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return false
		}
		r, e := f.Open()
		if e != nil {
			return false
		}
		var to io.Writer = io.Discard
		var out *os.File
		if root != "" {
			path := filepath.Join(root, name)
			if os.MkdirAll(filepath.Dir(path), 0700) != nil {
				r.Close()
				return false
			}
			out, e = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				r.Close()
				return false
			}
			to = out
		}
		if f.UncompressedSize64 >= math.MaxInt64 {
			r.Close()
			if out != nil {
				out.Close()
			}
			return false
		}
		n, e := io.Copy(countedWriter{to, job}, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		if out != nil {
			a := out.Sync()
			b := out.Close()
			if a != nil || b != nil {
				return false
			}
		}
		if e != nil || uint64(n) != f.UncompressedSize64 {
			return false
		}
	}
	return true
}
func (m *module) bundlePath(b bundle, copyID string) string {
	return m.bundlePathMode(b, copyID, false)
}
func (m *module) bundlePathRetry(b bundle, copyID string) string {
	return m.bundlePathMode(b, copyID, true)
}
func (m *module) bundlePathMode(b bundle, copyID string, retry bool) string {
	if !safeName.MatchString(b.ID) || !safeName.MatchString(b.Kind) {
		return ""
	}
	if copyID == "" {
		dir := m.folder("backup/" + b.Kind)
		if dir != "" {
			return dir + "/" + b.ID + ".zip"
		}
		return ""
	}
	rows, _ := m.loadTargets()
	for _, t := range rows {
		if t.ID == copyID && b.Copies[t.ID] != "" {
			dir := m.targetDir(t, false)
			if retry {
				dir = m.targetDirRetry(t, nil)
			}
			if dir != "" {
				return dir + "/" + b.ID + ".zip"
			}
		}
	}
	return ""
}
func (m *module) bundles() []bundle {
	entries, _ := os.ReadDir(m.dir)
	list := []bundle{}
	for _, f := range entries {
		if id, ok := strings.CutPrefix(f.Name(), "bundle-"); ok {
			var b bundle
			if readJSON(m.dir+"/"+f.Name(), &b) && b.ID == id && safeName.MatchString(id) && b.Hash != "" {
				list = append(list, b)
			}
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].At > list[j].At || list[i].At == list[j].At && list[i].ID > list[j].ID
	})
	return list
}
func (m *module) bundleList(rows []obj) []obj {
	for _, b := range m.bundles() {
		add := func(copyID string) {
			id, name := b.ID, b.Label
			if copyID != "" {
				id += "~" + copyID
				name += " · " + b.Copies[copyID]
			}
			if regular(m.bundlePath(b, copyID)) {
				rows = append(rows, obj{"id": id, "name": name, "bytes": b.Size, "at": b.At, "protected": b.Protected || copyID != "", "replica": copyID != "", "kind": b.Kind, "bundle": true, "appRestore": b.Stack != ""})
			}
		}
		add("")
		for k := range b.Copies {
			add(k)
		}
	}
	return rows
}
func (m *module) pack(source, schedule string) (bundle, []string, bool) {
	return m.packJob(source, schedule, nil)
}
func (m *module) packJob(source, schedule string, job *backupTask) (bundle, []string, bool) {
	b := bundle{ID: "zip-" + rand.Text(), Source: source, At: time.Now().Unix(), Schedule: schedule, Copies: map[string]string{}}
	snapshot := ""
	if id, app := strings.CutPrefix(source, "app:"); app && m.owned(id) && dbFolders[id] == "" {
		snapshot = dataStamp(m.appDir(id) + "/data")
	}
	set, e := m.inputs(source)
	failed := []string{}
	targets, ok := m.loadTargets()
	if !ok || e != nil || !capacityFor(m.home, set.bytes) {
		return b, failed, false
	}
	b.Label = set.label
	b.Kind = set.kind
	if b.Kind == "applications" && snapshot != "" {
		if p, ok := m.stoppedStack(context.Background(), set.label); ok {
			b.Stack = stackKey(p)
			b.Expanded = set.bytes
		}
	}
	if b.Expanded == 0 {
		b.Expanded = set.bytes
	}
	path := m.bundlePath(b, "")
	if path == "" {
		return b, failed, false
	}
	ok = m.operation("Backup "+b.Kind, b.ID, func() bool {
		limit, fits := writeLimit(filepath.Dir(path))
		if !fits {
			return false
		}
		f, e := os.CreateTemp(filepath.Dir(path), ".pack-")
		if e != nil {
			return false
		}
		defer os.Remove(f.Name())
		z := zip.NewWriter(&limitedWriter{backupWriter{f, job}, limit})
		if job != nil && set.kind != "database" {
			job.total = set.bytes
			if !job.phase("Menyalin data", false) {
				z.Close()
				f.Close()
				return false
			}
		}
		e = set.writeTask(z, job)
		if job != nil && job.total > 0 && job.processed != job.total {
			e = os.ErrInvalid
		}
		closeErr := z.Close()
		syncErr := f.Sync()
		end := f.Close()
		if e != nil || closeErr != nil || syncErr != nil || end != nil || !job.phase("Memeriksa arsip", false) || !unpackTask(f.Name(), "", job) || !m.ready() || !job.phase("Menyimpan hasil", true) || os.Link(f.Name(), path) != nil || syncDir(filepath.Dir(path)) != nil {
			return false
		}
		st, e := os.Stat(path)
		if e != nil {
			return false
		}
		b.Size = st.Size()
		if b.Stack != "" {
			p, valid := m.stoppedStack(context.Background(), set.label)
			if !valid || stackKey(p) != b.Stack || snapshot != dataStamp(m.appDir(set.label)+"/data") || !stackAttributes(path, "") {
				b.Stack = ""
			}
		}
		b.Hash = digest(path)
		if b.Hash == "" {
			if regular(path) && os.Remove(path) == nil {
				syncDir(filepath.Dir(path))
			}
			return false
		}
		if atomicWrite(m.dir+"/bundle-"+b.ID, b) != nil {
			var saved bundle
			if !readJSON(m.dir+"/bundle-"+b.ID, &saved) || fingerprint(saved) != fingerprint(b) {
				if regular(path) && digest(path) == b.Hash && os.Remove(path) == nil {
					syncDir(filepath.Dir(path))
				}
				return false
			}
		}
		pending := 0
		for _, t := range targets {
			if t.Enabled {
				pending++
			}
		}
		if pending > 0 && !job.replicate("Menyalin salinan ke tujuan", b.Size*int64(pending)) {
			for _, t := range targets {
				if t.Enabled {
					failed = append(failed, t.Name)
					m.record("Salinan gagal", t.Name)
				}
			}
			job.seal()
			return true
		}
		for _, t := range targets {
			if !t.Enabled {
				continue
			}
			if job != nil && job.stop.Load() == 1 {
				failed = append(failed, t.Name)
				m.record("Salinan dibatalkan", t.Name)
				continue
			}
			dir := m.targetDirRetry(t, job)
			dst := dir + "/" + b.ID + ".zip"
			existed := dir != "" && regular(dst)
			clean := func() {
				if !existed && dir != "" && regular(dst) && digest(dst) == b.Hash && os.Remove(dst) == nil {
					syncDir(dir)
				}
			}
			if dir == "" || !existed && !capacityFor(dir, b.Size) || !publishCopyExpected(path, dst, job, b.Hash) || m.targetDir(t, false) != dir {
				clean()
				failed = append(failed, t.Name)
				m.record("Salinan gagal", t.Name)
				continue
			}
			if job != nil && job.stop.Load() == 1 {
				clean()
				failed = append(failed, t.Name)
				m.record("Salinan dibatalkan", t.Name)
				continue
			}
			b.Copies[t.ID] = t.Name
			if atomicWrite(m.dir+"/bundle-"+b.ID, b) != nil {
				delete(b.Copies, t.ID)
				clean()
				failed = append(failed, t.Name)
				m.record("Salinan belum tercatat", t.Name)
			}
		}
		job.seal()
		return true
	})
	if ok {
		m.record("Backup terverifikasi", b.Label)
	}
	return b, failed, ok
}
func (m *module) bundleAction(w http.ResponseWriter, r *http.Request, id string) {
	key, copyID, _ := strings.Cut(id, "~")
	var b bundle
	file := m.dir + "/bundle-" + key
	if !safeName.MatchString(key) || !readJSON(file, &b) || b.ID != key {
		w.WriteHeader(404)
		return
	}
	path := m.bundlePathRetry(b, copyID)
	deferredCheck := strings.HasSuffix(r.URL.Path, "/restore") && r.Header.Get("Prefer") == "respond-async"
	manage := r.Method == "PATCH" || r.Method == "DELETE" || strings.HasSuffix(r.URL.Path, "/removal-plan")
	if path == "" || b.Hash == "" || !manage && !deferredCheck && (digest(path) != b.Hash || !unpack(path, "")) {
		fail(w, 409, "Periksa volume dan integritas arsip.")
		return
	}
	var x struct {
		Name, PlanID, ConfirmName, Mode string
		Protected                       *bool
		Import                          bool
	}
	if r.Method == "PATCH" {
		if copyID != "" || !body(r, &x) || x.Protected == nil {
			w.WriteHeader(422)
			return
		}
		b.Protected = *x.Protected
		saveReply(w, file, b)
		return
	}
	if r.Method == "DELETE" || strings.HasSuffix(r.URL.Path, "/removal-plan") {
		version := digest(path)
		if version == "" {
			version = b.Hash
		}
		if !m.confirm(w, r, id, version, copyID != "" || !regular(path) || !m.canDrop(b)) {
			return
		}
		if !m.dropBundle(b) {
			w.WriteHeader(409)
			return
		}
		w.WriteHeader(204)
		return
	}
	scope := path + b.Hash
	set, can := m.restoreProfile(b)
	if strings.HasSuffix(r.URL.Path, "/restore-plan") && r.ContentLength != 0 && !body(r, &x) {
		w.WriteHeader(422)
		return
	}
	if strings.HasSuffix(r.URL.Path, "/restore") && !body(r, &x) {
		w.WriteHeader(422)
		return
	}
	dest := "/HOME/restore/"
	previous := ""
	parent := uint64(0)
	if x.Mode != "" {
		if x.Import || !safeName.MatchString(x.Name) {
			fail(w, 422, "Periksa nama dan jenis pemulihan.")
			return
		}
		switch x.Mode {
		case "application":
			if b.Kind != "applications" || b.Source != "app:"+b.Label || b.Stack == "" {
				fail(w, 422, "Arsip ini hanya mendukung ekstraksi terpisah.")
				return
			}
			previous, _ = m.appRestoreScope(r.Context(), b, x.Name, true)
			if previous == "" {
				fail(w, 409, "Hentikan seluruh layanan dari panel. Periksa identitas, ruang dan nama salinan.")
				return
			}
			dest = "Data " + b.Label + " · data lama di /HOME/restore/"
		case "files":
			root := m.home + "/Files"
			st := identity(root)
			if b.Kind != "files" || b.Source != "files:all" || st.Ino == 0 || st.Mnt_id != identity(m.home).Mnt_id {
				fail(w, 409, "Folder Files asal tidak tersedia.")
				return
			}
			parent = st.Ino
			if _, e := os.Lstat(root + "/" + x.Name); !os.IsNotExist(e) {
				fail(w, 409, "Gunakan folder baru.")
				return
			}
			dest = "/HOME/Files/"
		case "preferences":
			if b.Kind != "settings" || b.Source != "settings:panel" {
				w.WriteHeader(422)
				return
			}
			if restored, ok := savedPreferences(path); !ok || restored.Timeout != prefs(m.dir).Timeout {
				fail(w, 422, "Periksa preferensi dan samakan batas sesi melalui Pengaturan sebelum memulihkan.")
				return
			}
			previous = digest(m.dir + "/preferences")
			if _, e := os.Lstat(m.dir + "/preferences-before-" + x.Name); !os.IsNotExist(e) {
				fail(w, 409, "Gunakan nama salinan lain.")
				return
			}
			dest = "Preferensi panel · salinan lama "
		default:
			w.WriteHeader(422)
			return
		}
		scope += fingerprint([]any{x.Mode, x.Name, parent, previous, stamp(m.home)})
	}
	if x.Import {
		if !can || !managedName.MatchString(x.Name) || x.Name == set.database {
			fail(w, 409, "Gunakan nama hl_ baru dan aktifkan impor pada profil lokal tepercaya.")
			return
		}
		scope += fingerprint([]string{set.profile.ID, set.profile.Engine, set.profile.addr(), set.profile.Manager.Username, x.Name})
		dest = set.profile.Engine + " · " + set.profile.Name + " · "
	}
	if (strings.HasSuffix(r.URL.Path, "/restore-plan") || strings.HasSuffix(r.URL.Path, "/restore")) && x.Mode != "application" && x.Mode != "preferences" && !m.bundleCapacity(b, path) {
		fail(w, 409, "Ruang penyimpanan tidak cukup untuk salinan arsip dan hasil ekstraksi.")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/restore-plan") {
		tokenID := rand.Text()
		m.plans[tokenID] = plan{token(r), scope, time.Now().Add(2 * time.Minute)}
		send(w, obj{"planId": tokenID, "destination": dest, "bytes": b.Size})
		return
	}
	if strings.HasSuffix(r.URL.Path, "/restore") {
		if !safeName.MatchString(x.Name) || x.ConfirmName != id || !m.consume(x.PlanID, r, scope) {
			w.WriteHeader(409)
			return
		}
		if x.Mode == "application" {
			if !m.fresh(r) {
				fail(w, 403, "Verifikasi ulang administrator diperlukan.")
				return
			}
			if deferredCheck {
				saved := r.Clone(context.WithoutCancel(r.Context()))
				m.startRestore(w, token(r), x.Name, "Data dipulihkan, layanan tetap berhenti. Salinan lama di /HOME/restore", func(j *backupTask) bool {
					ctx, cancel := context.WithTimeout(saved.Context(), 2*time.Hour)
					defer cancel()
					return m.fresh(saved) && path == m.bundlePathRetry(b, copyID) && m.applyApp(saved.WithContext(ctx), b, path, x.Name, previous, j)
				})
				return
			}
			if !m.applyApp(r, b, path, x.Name, previous, nil) {
				fail(w, 409, "Pemulihan belum dapat dikonfirmasi. Periksa jurnal dan folder salinan sebelum mencoba lagi.")
				return
			}
			m.record("Data aplikasi dipulihkan", b.Label)
			send(w, obj{"verified": true, "applied": true, "stopped": true})
			return
		}
		if x.Mode == "preferences" {
			if deferredCheck {
				session := token(r)
				m.startRestore(w, token(r), x.Name, "Preferensi dipulihkan", func(j *backupTask) bool {
					if !j.phase("Memeriksa preferensi", false) || digestJob(path, j) != b.Hash || !unpackTask(path, "", j) {
						return false
					}
					m.mu.Lock()
					valid := time.Now().Before(m.sessions[session])
					m.mu.Unlock()
					return valid && j.phase("Menerapkan preferensi", true) && m.restorePreferences(path, b, x.Name, previous)
				})
				return
			}
			if !m.restorePreferences(path, b, x.Name, previous) {
				fail(w, 409, "Periksa arsip dan salinan preferensi.")
				return
			}
			m.record("Preferensi dipulihkan", b.ID)
			send(w, obj{"verified": true, "applied": true})
			return
		}
		if x.Import {
			session := token(r)
			importData := func(job *backupTask) bool {
				if !m.bundleCapacity(b, path) {
					return false
				}
				dir := m.folder("restore")
				return dir != "" && m.operation("Impor "+set.profile.Engine, x.Name, func() bool {
					tmp, e := os.MkdirTemp(dir, ".import-")
					if e != nil {
						return false
					}
					defer os.RemoveAll(tmp)
					local := tmp + "/copy.zip"
					if job != nil {
						job.total = b.Size
					}
					if !job.phase("Menyalin arsip database", false) || path != m.bundlePathRetry(b, copyID) || !publishCopyJob(path, local, job) || digestJob(local, job) != b.Hash {
						return false
					}
					if job != nil {
						job.total = b.Expanded
					}
					if !job.phase("Memeriksa isi database", false) || !unpackTask(local, tmp, job) || !m.ready() {
						return false
					}
					current, ok := m.restoreProfile(b)
					if !ok || fingerprint(current.profile) != fingerprint(set.profile) {
						return false
					}
					if job != nil {
						m.mu.Lock()
						active := time.Now().Before(m.sessions[session])
						m.mu.Unlock()
						if !active {
							return false
						}
					}
					return job.phase("Mengimpor database baru", true) && current.restoreDB(tmp, x.Name) == nil
				})
			}
			if deferredCheck {
				m.startRestore(w, token(r), x.Name, "Impor selesai", importData)
				return
			}
			if !importData(nil) {
				fail(w, 409, "Impor gagal. Periksa izin, nama yang sudah ada dan kemungkinan data parsial sebelum mencoba lagi.")
				return
			}
			m.record("Impor selesai", x.Name)
			send(w, obj{"imported": true, "name": x.Name})
			return
		}
		extract := func(job *backupTask) bool {
			if !m.bundleCapacity(b, path) {
				return false
			}
			dir := m.folder("restore")
			return dir != "" && m.operation("Ekstraksi terisolasi", id, func() bool {
				tmp, e := os.MkdirTemp(dir, ".restore-")
				if e != nil {
					return false
				}
				original := identity(tmp)
				defer func() {
					if now := identity(tmp); original.Ino != 0 && now.Ino == original.Ino && now.Mnt_id == original.Mnt_id && m.ready() {
						os.RemoveAll(tmp)
					}
				}()
				if job != nil {
					job.total = b.Size
				}
				local := tmp + "/archive"
				payload := tmp + "/payload"
				if !job.phase("Memeriksa salinan arsip", false) || !publishCopyJob(path, local, job) || digestJob(local, job) != b.Hash || os.Mkdir(payload, 0700) != nil {
					return false
				}
				if job != nil {
					job.total = b.Expanded
				}
				if !job.phase("Mengekstrak arsip", false) || !unpackEntries(local, payload, job, false) || !m.ready() || !syncFolders(payload, job) || syncDir(tmp) != nil {
					return false
				}
				target := dir
				if x.Mode == "files" {
					target = m.home + "/Files"
				}
				fd, e := unix.Open(target, unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
				if e != nil {
					return false
				}
				defer unix.Close(fd)
				var st unix.Stat_t
				if unix.Fstat(fd, &st) != nil || parent != 0 && st.Ino != parent || identity(target).Mnt_id != identity(m.home).Mnt_id || !m.ready() {
					return false
				}
				if !job.phase("Menyimpan folder baru", true) || !m.ready() || identity(tmp).Ino != original.Ino {
					return false
				}
				return unix.Renameat2(unix.AT_FDCWD, payload, fd, x.Name, unix.RENAME_NOREPLACE) == nil && unix.Fsync(fd) == nil && syncDir(tmp) == nil && syncDir(dir) == nil
			})
		}
		if r.Header.Get("Prefer") == "respond-async" {
			m.startRestore(w, token(r), x.Name, "Ekstraksi terverifikasi", extract)
			return
		}
		if !extract(nil) {
			fail(w, 409, "Ekstraksi gagal. Gunakan nama baru dan periksa kapasitas.")
			return
		}
		m.record("Ekstraksi terverifikasi", x.Name)
	}
	send(w, obj{"verified": true, "name": b.Label, "bytes": b.Size})
}
func (m *module) canDrop(b bundle) bool {
	if b.Protected || !m.ready() {
		return false
	}
	for _, other := range m.bundles() {
		if other.Source == b.Source && other.ID != b.ID && digest(m.bundlePath(other, "")) == other.Hash && unpack(m.bundlePath(other, ""), "") {
			return true
		}
	}
	return false
}
func (m *module) dropBundle(b bundle) bool {
	path := m.bundlePath(b, "")
	if !m.canDrop(b) || !regular(path) || !m.ready() || os.Remove(path) != nil {
		return false
	}
	if syncDir(filepath.Dir(path)) != nil {
		return false
	}
	if len(b.Copies) == 0 {
		if os.Remove(m.dir+"/bundle-"+b.ID) != nil || syncDir(m.dir) != nil {
			return false
		}
	}
	m.record("Versi lokal dihapus", b.ID)
	return true
}
func (m *module) pruneBundle(b bundle) bool {
	if b.Protected || !m.ready() || !m.canDrop(b) {
		return false
	}
	local := m.bundlePath(b, "")
	if local == "" || regular(local) && digest(local) != b.Hash {
		return false
	}
	rows, ok := m.loadTargets()
	if !ok {
		return false
	}
	paused := map[string]bool{}
	for _, t := range rows {
		if !t.Enabled {
			paused[t.ID] = true
		}
	}
	remaining := map[string]string{}
	for copyID, name := range b.Copies {
		if paused[copyID] {
			remaining[copyID] = name
			continue
		}
		path := m.bundlePathRetry(b, copyID)
		if path == "" || regular(path) && (digest(path) != b.Hash || os.Remove(path) != nil || syncDir(filepath.Dir(path)) != nil) {
			remaining[copyID] = name
		}
	}
	path := m.bundlePath(b, "")
	if path == "" || regular(path) && (digest(path) != b.Hash || os.Remove(path) != nil || syncDir(filepath.Dir(path)) != nil) {
		return false
	}
	if len(remaining) > 0 {
		b.Copies = remaining
		atomicWrite(m.dir+"/bundle-"+b.ID, b)
		return false
	}
	if os.Remove(m.dir+"/bundle-"+b.ID) != nil || syncDir(m.dir) != nil {
		return false
	}
	m.record("Retensi jadwal", b.ID)
	return true
}

func syncFolders(root string, j *backupTask) bool {
	dirs := []string{}
	if filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !j.live() || d.Type()&os.ModeSymlink != 0 {
			return os.ErrInvalid
		}
		if d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	}) != nil {
		return false
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if !j.live() || syncDir(dirs[i]) != nil {
			return false
		}
	}
	return true
}
