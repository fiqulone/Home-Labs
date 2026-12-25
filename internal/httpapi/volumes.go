package httpapi

import (
	"crypto/rand"
	"fmt"
	"golang.org/x/sys/unix"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type volumeSpec struct {
	Name, Root, Stamp, Marker string
	Inode                     uint64
	Kind                      string
}

func RegisterVolume(state, home, arg string) error {
	name, root, ok := strings.Cut(arg, "=")
	real, e := filepath.EvalSymlinks(root)
	if !ok || !safeName.MatchString(name) || strings.EqualFold(name, "home") || name == "local" || e != nil || root != real || !filepath.IsAbs(root) || root == "/" || !Registered(state, home) {
		return os.ErrInvalid
	}
	for _, dir := range []string{home, state} {
		if strings.HasPrefix(root+"/", dir+"/") || strings.HasPrefix(dir+"/", root+"/") {
			return os.ErrInvalid
		}
	}
	st := identity(root)
	key := stamp(root)
	var one, two unix.Statfs_t
	if key == "" || st.Mnt_id == identity(filepath.Dir(root)).Mnt_id || unix.Statfs(root, &one) != nil || unix.Statfs(home, &two) != nil || one.Fsid == two.Fsid {
		return os.ErrInvalid
	}
	file := state + "/drive-" + name
	if _, e := os.Lstat(file); !os.IsNotExist(e) {
		return os.ErrExist
	}
	folder := root + "/HomeLabsBackup"
	if e := os.Mkdir(folder, 0700); e != nil {
		return e
	}
	created := identity(folder)
	v := volumeSpec{name, root, key, rand.Text(), created.Ino, medium(root)}
	rollback := func(err error) error {
		if st := identity(folder); st.Ino != 0 && st.Ino == created.Ino && st.Mnt_id == created.Mnt_id {
			var marker string
			if readJSON(folder+"/.volume", &marker) && marker == v.Marker {
				os.Remove(folder + "/.volume")
			}
			if os.Remove(folder) == nil {
				syncDir(root)
			}
		}
		return err
	}
	if stamp(root) != key || v.Inode == 0 || atomicWrite(folder+"/.volume", v.Marker) != nil || syncDir(root) != nil || v.path() == "" {
		return rollback(os.ErrInvalid)
	}
	if e := atomicWrite(file, v); e != nil {
		var saved volumeSpec
		if readJSON(file, &saved) && saved == v {
			return e
		}
		return rollback(e)
	}
	return nil
}
func (v volumeSpec) path() string {
	root := v.Root
	dir := root + "/HomeLabsBackup"
	st := identity(dir)
	var marker string
	real, e := filepath.EvalSymlinks(root)
	if e != nil || real != root || v.Stamp == "" || !stampMatches(v.Stamp, root) || st.Ino == 0 || st.Ino != v.Inode || st.Mnt_id != identity(root).Mnt_id || !regular(dir+"/.volume") || !readJSON(dir+"/.volume", &marker) || marker == "" || marker != v.Marker {
		return ""
	}
	return dir
}
func volumeBytes(blocks, size uint64) uint64 {
	if size == 0 {
		return 0
	}
	if blocks > math.MaxUint64/size {
		return math.MaxUint64
	}
	return blocks * size
}
func (m *module) volumes() []obj {
	list := []obj{}
	add := func(id, path, status string) {
		row := obj{"id": id, "name": id, "status": status, "ready": false}
		var st unix.Statfs_t
		if path != "" && unix.Statfs(path, &st) == nil {
			row["ready"] = true
			row["kind"] = medium(path)
			row["mountId"] = identity(path).Mnt_id
			row["totalBytes"] = volumeBytes(st.Blocks, uint64(st.Bsize))
			row["availableBytes"] = volumeBytes(st.Bavail, uint64(st.Bsize))
			row["usedBytes"] = volumeBytes(st.Blocks-min(st.Blocks, st.Bfree), uint64(st.Bsize))
		}
		list = append(list, row)
	}
	home := ""
	if m.ready() {
		home = m.home
	}
	add("home", home, m.storageState())
	entries, _ := os.ReadDir(m.dir)
	for _, entry := range entries {
		n, ok := strings.CutPrefix(entry.Name(), "drive-")
		if !ok || !safeName.MatchString(n) {
			continue
		}
		var v volumeSpec
		path, status := "", "Perlu pemeriksaan"
		if readJSON(m.dir+"/"+entry.Name(), &v) && v.Name == n {
			path = v.path()
			if path != "" {
				status = "Tersedia"
			} else if nasAuthFault(nasAuthProbe(v)) {
				status = nasAuthStatus
			} else if _, e := os.Lstat(v.Root + "/HomeLabsBackup/.volume"); os.IsNotExist(e) {
				status = "Menunggu penyimpanan"
			}
		}
		add(n, path, status)
		if v.Kind != "" {
			list[len(list)-1]["kind"] = v.Kind
		}
	}
	return list
}
func (m *module) targetDir(t target, create bool) string {
	if !safeName.MatchString(t.ID) {
		return ""
	}
	if t.Volume == "" || t.Volume == "home" {
		return m.folder("backup/targets/" + t.ID)
	}
	var v volumeSpec
	if !safeName.MatchString(t.Volume) || !readJSON(m.dir+"/drive-"+t.Volume, &v) || v.Name != t.Volume {
		return ""
	}
	root := v.path()
	if root == "" {
		return ""
	}
	dir := root + "/" + t.ID
	if create && os.Mkdir(dir, 0700) != nil {
		return ""
	}
	if s := identity(dir); s.Ino == 0 || s.Mnt_id != identity(root).Mnt_id || v.path() != root {
		return ""
	}
	return dir
}
func (m *module) loadTargets() ([]target, bool) {
	var rows []target
	if _, e := os.Lstat(m.dir + "/targets"); os.IsNotExist(e) {
		return rows, true
	}
	if !readJSON(m.dir+"/targets", &rows) {
		return nil, false
	}
	return rows, true
}
func availableBytes(path string) (uint64, bool) {
	var stat unix.Statfs_t
	if path == "" || unix.Statfs(path, &stat) != nil || stat.Bsize <= 0 {
		return 0, false
	}
	if stat.Bavail > math.MaxUint64/uint64(stat.Bsize) {
		return math.MaxUint64, true
	}
	return stat.Bavail * uint64(stat.Bsize), true
}
func capacityFor(path string, size int64) bool {
	available, ok := availableBytes(path)
	return ok && size >= 0 && available > uint64(size)+(1<<20)
}
func writeLimit(path string) (int64, bool) {
	available, ok := availableBytes(path)
	if !ok || available <= (1<<20)+1 {
		return 0, false
	}
	limit := available - (1 << 20) - 1
	if limit > math.MaxInt64 {
		limit = math.MaxInt64
	}
	return int64(limit), true
}
func capacityForTotal(path string, sizes ...int64) bool {
	var total int64
	for _, size := range sizes {
		if size < 0 || total > math.MaxInt64-size {
			return false
		}
		total += size
	}
	return capacityFor(path, total)
}
func (m *module) copyTarget(t target, name, source, src string) bool {
	return m.copyTargetJob(t, name, source, src, nil)
}
func (m *module) targetDirRetry(t target, job *backupTask) string {
	dir := m.targetDir(t, false)
	for attempt := 0; dir == "" && attempt < len(nasRetryDelays) && job.live() && m.nasVolumeAuthFault(t.Volume); attempt++ {
		if !nasRetryWait(job, nasRetryDelays[attempt]) {
			break
		}
		dir = m.targetDir(t, false)
	}
	return dir
}
func volumePathRetry(v volumeSpec) string {
	path := v.path()
	for attempt := 0; path == "" && attempt < len(nasRetryDelays) && nasAuthFault(nasAuthProbe(v)); attempt++ {
		if !nasRetryWait(nil, nasRetryDelays[attempt]) {
			break
		}
		path = v.path()
	}
	return path
}
func (m *module) copyTargetJob(t target, name, source, src string, job *backupTask) bool {
	dir := m.targetDirRetry(t, job)
	if dir == "" {
		return false
	}
	dst := dir + "/" + name + ".db"
	existed := regular(dst)
	var sum string
	if !readJSON(src+".json", &sum) || sum == "" {
		sum = digest(src)
	}
	if !existed {
		st, e := os.Stat(src)
		if e != nil || !capacityFor(dir, st.Size()) {
			return false
		}
	}
	return m.operation("Salinan "+t.Name, name, func() bool {
		clean := func() bool {
			if !existed && regular(dst) && sum != "" && digest(dst) == sum {
				os.Remove(dst)
				os.Remove(dst + ".source")
				os.Remove(dst + ".json")
				syncDir(dir)
			}
			return false
		}
		if m.targetDir(t, false) != dir || !publishCopyExpected(src, dst, job, sum) || job != nil && job.stop.Load() == 1 || !validDB(dst) || m.targetDir(t, false) != dir {
			return clean()
		}
		if sum == "" {
			sum = digest(dst)
		}
		if sum == "" || job != nil && job.stop.Load() == 1 || atomicWrite(dst+".source", source) != nil || atomicWrite(dst+".json", sum) != nil || m.targetDir(t, false) != dir {
			return clean()
		}
		return true
	})
}
func (m *module) copies(list []obj) []obj {
	rows, _ := m.loadTargets()
	for _, t := range rows {
		dir := m.targetDir(t, false)
		if dir == "" {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, f := range entries {
			n, ok := strings.CutSuffix(f.Name(), ".db")
			if !ok || !safeName.MatchString(n) || !regular(dir+"/"+f.Name()+".json") {
				continue
			}
			if st, e := f.Info(); e == nil && st.Mode().IsRegular() {
				list = append(list, obj{"name": n + " · " + t.Name, "id": t.ID + "~" + n, "replica": true, "protected": true, "at": st.ModTime().Unix(), "bytes": st.Size()})
			}
		}
	}
	return list
}
func (m *module) backupScope(src string) (string, []string) {
	rows, ok := m.loadTargets()
	if !ok {
		return "", nil
	}
	paths := []string{}
	scope := src + ":" + digest(m.dir+"/targets")
	st, e := os.Stat(src)
	if e != nil || !capacityFor(m.home, st.Size()) {
		return "", nil
	}
	for _, t := range rows {
		if t.Enabled {
			dir := m.targetDir(t, false)
			label := t.Name
			if !capacityFor(dir, st.Size()) {
				label += " (tidak tersedia)"
			}
			paths = append(paths, label)
			scope += fmt.Sprintf("/%s/%d", t.ID, identity(dir).Ino)
		}
	}
	return scope, paths
}
func ShareRoot(state, home, name, allow string) string {
	if name == "home" || name == "@root" {
		if Registered(state, home) {
			return home
		}
		return ""
	}
	if !safeName.MatchString(name) {
		return ""
	}
	for _, n := range strings.Split(allow, ",") {
		if n == name {
			var v volumeSpec
			if readJSON(state+"/drive-"+n, &v) && v.Name == n && v.path() != "" {
				return v.Root
			}
		}
	}
	return ""
}
func (m *module) storage(base any) obj {
	current, _ := base.(obj)
	out := obj{"drives": current["drives"], "volumes": m.volumes()}
	return out
}
func (m *module) monitorVolumes(done <-chan struct{}) {
	prev := map[string]string{}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		for _, row := range m.volumes() {
			id := row["id"].(string)
			status := row["status"].(string)
			if old, known := prev[id]; known && old != status {
				m.lock.Lock()
				m.record(status, id)
				m.lock.Unlock()
			}
			prev[id] = status
		}
		select {
		case <-done:
			return
		case <-tick.C:
		}
	}
}
func (m *module) missingCopies(name string) []string {
	failed := []string{}
	rows, ok := m.loadTargets()
	if !ok {
		return []string{"profil tujuan"}
	}
	for _, t := range rows {
		if !t.Enabled {
			continue
		}
		dir := m.targetDir(t, false)
		dst := dir + "/" + name + ".db"
		var hash string
		if dir == "" || !regular(dst) || !readJSON(dst+".json", &hash) || hash == "" || digest(dst) != hash {
			failed = append(failed, t.Name)
		}
	}
	return failed
}
