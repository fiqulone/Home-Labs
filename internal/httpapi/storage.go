package httpapi

import (
	"crypto/rand"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func Register(dir, home string) error {
	if _, e := load(dir); e != nil {
		return e
	}
	stampValue := stamp(home)
	if stampValue == "" {
		return errors.New("HOME belum siap")
	}
	marker := home + "/.homelabs-volume"
	local := dir + "/volume"
	if _, e := os.Lstat(local); !os.IsNotExist(e) {
		return errors.New("volume sudah terdaftar")
	}
	key := rand.Text()
	type createdFile struct {
		path     string
		dev, ino uint64
	}
	var created []createdFile
	rollback := func(err error) error {
		for i := len(created) - 1; i >= 0; i-- {
			info, e := os.Lstat(created[i].path)
			if e != nil || !info.Mode().IsRegular() {
				continue
			}
			st, ok := info.Sys().(*syscall.Stat_t)
			if !ok || uint64(st.Dev) != created[i].dev || st.Ino != created[i].ino {
				continue
			}
			b, e := os.ReadFile(created[i].path)
			if e != nil || !strings.HasPrefix(key, string(b)) {
				continue
			}
			if os.Remove(created[i].path) == nil {
				syncDir(filepath.Dir(created[i].path))
			}
		}
		return err
	}
	for _, path := range []string{marker, local} {
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return rollback(e)
		}
		if info, e := f.Stat(); e == nil {
			if st, ok := info.Sys().(*syscall.Stat_t); ok {
				created = append(created, createdFile{path, uint64(st.Dev), st.Ino})
			}
		}
		_, e = f.WriteString(key)
		if e == nil {
			e = f.Sync()
		}
		f.Close()
		if e != nil {
			return rollback(e)
		}
	}
	if syncDir(home) != nil {
		return rollback(os.ErrInvalid)
	}
	if e := atomicWrite(dir+"/filesystem", stampValue); e != nil {
		var saved string
		if readJSON(dir+"/filesystem", &saved) && saved == stampValue {
			return e
		}
		return rollback(e)
	}
	return nil
}
func Registered(dir, home string) bool {
	file := home + "/.homelabs-volume"
	if !regular(file) || identity(home).Mnt_id == 0 {
		return false
	}
	key := stamp(home)
	if key == "" {
		return false
	}
	var saved string
	if !readJSON(dir+"/filesystem", &saved) || !stampMatches(saved, home) {
		return false
	}
	a, e := os.ReadFile(dir + "/volume")
	b, err := os.ReadFile(file)
	if e != nil || err != nil || len(a) < 26 || string(a) != string(b) {
		return false
	}
	if saved != key {
		atomicWrite(dir+"/filesystem", key)
	}
	return true
}
func syncDir(p string) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}

var diskByUUID = "/dev/disk/by-uuid"

func stampSource(source string) string {
	if !strings.HasPrefix(source, "/dev/") {
		return source
	}
	entries, e := os.ReadDir(diskByUUID)
	if e != nil {
		return source
	}
	for _, entry := range entries {
		target, e := filepath.EvalSymlinks(filepath.Join(diskByUUID, entry.Name()))
		if e == nil && (target == source || filepath.Dir(source) == "/dev" && filepath.Base(target) == filepath.Base(source)) {
			return "uuid:" + strings.ToLower(entry.Name())
		}
	}
	return source
}
func stampRaw(home string) (string, string) {
	var fs unix.Statfs_t
	s := identity(home)
	if s.Mnt_id == 0 || unix.Statfs(home, &fs) != nil || fs.Flags&unix.ST_RDONLY != 0 {
		return "", ""
	}
	b, e := os.ReadFile("/proc/self/mountinfo")
	if e != nil {
		return "", ""
	}
	id := strconv.FormatUint(s.Mnt_id, 10)
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, id+" ") {
			continue
		}
		before, after, ok := strings.Cut(line, " - ")
		a, b := strings.Fields(before), strings.Fields(after)
		if !ok || len(a) < 6 || len(b) < 3 || !strings.Contains(","+a[5]+",", ",rw,") {
			return "", ""
		}
		return fmt.Sprintf("%v/%v/%d/%s/%s/%s", fs.Fsid, fs.Type, s.Ino, a[3], b[0], b[1]), b[1]
	}
	return "", ""
}
func stamp(home string) string {
	raw, source := stampRaw(home)
	if raw == "" {
		return ""
	}
	return strings.TrimSuffix(raw, source) + stampSource(source)
}
func stampMatches(saved, home string) bool {
	raw, source := stampRaw(home)
	if raw == "" || saved == "" {
		return false
	}
	if saved == raw || saved == strings.TrimSuffix(raw, source)+stampSource(source) {
		return true
	}
	prefix := strings.TrimSuffix(raw, source)
	return strings.HasPrefix(saved, prefix) && strings.HasPrefix(strings.TrimPrefix(saved, prefix), "/dev/")
}
func BindExisting(dir, home string) error {
	a, e := os.ReadFile(dir + "/volume")
	b, f := os.ReadFile(home + "/.homelabs-volume")
	if _, err := os.Lstat(dir + "/filesystem"); !os.IsNotExist(err) || e != nil || f != nil || len(a) < 26 || string(a) != string(b) || !regular(home+"/.homelabs-volume") || stamp(home) == "" {
		return os.ErrInvalid
	}
	return atomicWrite(dir+"/filesystem", stamp(home))
}
func (m *module) storageState() string {
	if m.ready() {
		return "Tersedia"
	}
	if !regular(filepath.Join(m.dir, "volume")) {
		return "Belum terdaftar"
	}
	if _, e := os.Lstat(m.home + "/.homelabs-volume"); os.IsNotExist(e) {
		return "Menunggu penyimpanan"
	}
	return "Perlu pemeriksaan"
}
