package httpapi

import (
	"context"
	"golang.org/x/sys/unix"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type staging struct {
	dir, hash  string
	dirs       []string
	identities map[string]uint64
}

func (m *module) staged(dir, hash string, spec obj) staging {
	s := staging{dir: dir, hash: hash, dirs: []string{dir, dir + "/config", dir + "/data"}, identities: map[string]uint64{}}
	for _, raw := range spec["services"].(obj) {
		for _, v := range raw.(obj)["volumes"].([]obj) {
			path := filepath.Join(dir, v["source"].(string))
			if filepath.Dir(path) == dir+"/data" && !slices.Contains(s.dirs, path) {
				s.dirs = append(s.dirs, path)
			}
		}
	}
	if info, e := os.Lstat(dir + "/source"); e == nil && info.IsDir() {
		s.dirs = append(s.dirs, dir+"/source")
	}
	for _, path := range s.dirs {
		s.identities[path] = identity(path).Ino
	}
	return s
}

func (m *module) sameStage(s staging) bool {
	file := s.dir + "/compose.yaml"
	if !m.ready() || s.hash == "" || digest(file) != s.hash {
		return false
	}
	mount := identity(m.home).Mnt_id
	for _, path := range s.dirs {
		st := identity(path)
		if st.Ino == 0 || st.Ino != s.identities[path] || st.Mnt_id != mount {
			return false
		}
	}
	return true
}
func (m *module) discardStage(s staging) bool {
	if !m.sameStage(s) {
		return false
	}
	file := s.dir + "/compose.yaml"
	for _, path := range s.dirs {
		if path == s.dir+"/source" {
			continue
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return false
		}
		for _, entry := range entries {
			item := filepath.Join(path, entry.Name())
			if item != file && !slices.Contains(s.dirs, item) {
				return false
			}
		}
	}
	for i := len(s.dirs) - 1; i > 0; i-- {
		path := s.dirs[i]
		if !m.ready() || identity(path).Ino != s.identities[path] {
			return false
		}
		if path == s.dir+"/source" {
			if !removeSourceTree(path) {
				return false
			}
			continue
		}
		if unix.Rmdir(path) != nil {
			return false
		}
	}
	return m.ready() && identity(s.dir).Ino == s.identities[s.dir] && digest(file) == s.hash && os.Remove(file) == nil && unix.Rmdir(s.dir) == nil && syncDir(filepath.Dir(s.dir)) == nil
}

func removeSourceTree(root string) bool {
	ok := true
	filepath.WalkDir(root, func(path string, entry fs.DirEntry, e error) error {
		if e != nil || !entry.IsDir() && !entry.Type().IsRegular() {
			ok = false
			return os.ErrInvalid
		}
		return nil
	})
	return ok && os.RemoveAll(root) == nil
}

func failedDir(dir string) string {
	base := dir + ".gagal-" + strconv.FormatInt(time.Now().Unix(), 10)
	candidate := base
	for i := 2; ; i++ {
		if _, e := os.Lstat(candidate); os.IsNotExist(e) {
			return candidate
		}
		candidate = base + "-" + strconv.Itoa(i)
	}
}

func (m *module) moveStageAside(s staging) bool {
	if !m.sameStage(s) {
		return false
	}
	return os.Rename(s.dir, failedDir(s.dir)) == nil && syncDir(filepath.Dir(s.dir)) == nil
}

func (m *module) reclaimLeftover(id, dir string, dockerApp bool) bool {
	info, e := os.Lstat(dir)
	if os.IsNotExist(e) {
		return true
	}
	if e != nil || !info.IsDir() || dir != m.appDir(id) || regular(m.dir+"/installed-"+id) {
		return false
	}
	if identity(dir).Mnt_id != identity(m.home).Mnt_id {
		return false
	}
	entries, e := os.ReadDir(m.dir)
	if e != nil {
		return false
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "job-") {
			continue
		}
		var job struct{ App, State string }
		if readJSON(m.dir+"/"+entry.Name(), &job) && job.App == id && job.State == "running" {
			return false
		}
	}
	if dockerApp {
		if regular(dir + "/compose.yaml") {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			compose(ctx, dir, id, "down")
			cancel()
		}
	} else if _, native := nativeApps[id]; native {
		m.stopNative(id, dir)
	}
	kept := failedDir(dir)
	if os.Rename(dir, kept) != nil {
		return false
	}
	m.record("Folder sisa pemasangan gagal dipindah ke "+kept+" supaya bisa memasang ulang, data lama tidak dihapus", id)
	return syncDir(filepath.Dir(dir)) == nil
}
