package httpapi

import (
	"crypto/rand"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func mountOf(path string) uint64 {
	var s unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BASIC_STATS|unix.STATX_MNT_ID, &s) != nil || s.Mask&unix.STATX_MNT_ID == 0 {
		return 0
	}
	return s.Mnt_id
}
func isRandText(s string) bool {
	if len(s) != 26 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 'A' && s[i] <= 'Z' || s[i] >= '2' && s[i] <= '7') {
			return false
		}
	}
	return true
}
func copyTempName(name string) bool {
	i := strings.LastIndex(name, "-")
	if i <= 0 || !isRandText(name[i+1:]) {
		return false
	}
	head := name[:i]
	return strings.HasSuffix(head, ".db") || strings.HasSuffix(head, ".db.owned") ||
		strings.HasPrefix(head, "export-") && isRandText(head[len("export-"):])
}
func sweepTemp(dir string, prefixes []string, copyTemps bool) {
	entries, e := os.ReadDir(dir)
	if e != nil {
		return
	}
	mount := mountOf(dir)
	removed := false
	for _, entry := range entries {
		name := entry.Name()
		matched := copyTemps && copyTempName(name)
		for _, prefix := range prefixes {
			if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
				matched = true
			}
		}
		if !matched {
			continue
		}
		path := dir + "/" + name
		info, e := os.Lstat(path)
		if e != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() && !info.IsDir() || time.Since(info.ModTime()) <= 24*time.Hour {
			continue
		}
		if info.IsDir() {
			if mount == 0 || mountOf(path) != mount {
				continue
			}
			safe := true
			filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
				if err != nil {
					safe = false
					return err
				}
				st, e := os.Lstat(p)
				if e != nil || st.Mode()&os.ModeSymlink != 0 || !st.Mode().IsRegular() && !st.IsDir() || time.Since(st.ModTime()) <= 24*time.Hour || mountOf(p) != mount {
					safe = false
					return os.ErrInvalid
				}
				return nil
			})
			if !safe {
				continue
			}
		}
		now, e := os.Lstat(path)
		if e != nil || now.Mode()&os.ModeSymlink != 0 || time.Since(now.ModTime()) <= 24*time.Hour {
			continue
		}
		if before, ok := info.Sys().(*syscall.Stat_t); ok {
			if after, ok := now.Sys().(*syscall.Stat_t); !ok || after.Ino != before.Ino || after.Dev != before.Dev {
				continue
			}
		}
		if os.RemoveAll(path) == nil {
			removed = true
		}
	}
	if removed {
		syncDir(dir)
	}
}
func (m *module) sweepKnownTemp() {
	type place struct {
		dir       string
		prefixes  []string
		copyTemps bool
	}
	places := []place{}
	seen := map[string]int{}
	add := func(dir string, prefixes []string, copyTemps ...bool) {
		if dir == "" {
			return
		}
		if i, ok := seen[dir]; ok {
			places[i].copyTemps = places[i].copyTemps || len(copyTemps) > 0 && copyTemps[0]
			for _, prefix := range prefixes {
				found := false
				for _, old := range places[i].prefixes {
					found = found || old == prefix
				}
				if !found {
					places[i].prefixes = append(places[i].prefixes, prefix)
				}
			}
			return
		}
		seen[dir] = len(places)
		places = append(places, place{dir, append([]string{}, prefixes...), len(copyTemps) > 0 && copyTemps[0]})
	}
	add(m.dir, []string{".pack-", ".part-", ".restore-", ".import-", ".write-", ".account-"}, true)
	if !m.ready() {
		for _, p := range places {
			sweepTemp(p.dir, p.prefixes, p.copyTemps)
		}
		return
	}
	homeMount := identity(m.home).Mnt_id
	if homeMount == 0 {
		for _, p := range places {
			sweepTemp(p.dir, p.prefixes, p.copyTemps)
		}
		return
	}
	homeSub := func(rel string, prefixes []string, copyTemps ...bool) {
		path := m.home
		for _, part := range strings.Split(rel, "/") {
			path += "/" + part
			if s := identity(path); s.Ino == 0 || s.Mnt_id != homeMount {
				return
			}
		}
		add(path, prefixes, copyTemps...)
	}
	homeSub("backup", []string{".check-", ".write-"})
	for _, kind := range []string{"files", "settings", "containers", "applications", "database"} {
		homeSub("backup/"+kind, []string{".pack-", ".part-", ".write-"}, kind == "database")
	}
	homeSub("restore", []string{".restore-", ".import-"})
	homeSub("database", []string{".write-"})
	homeSub("database/SQLite", []string{".import-", ".write-"}, true)
	if rows, ok := m.loadTargets(); ok {
		for _, t := range rows {
			if !safeName.MatchString(t.ID) {
				continue
			}
			if t.Volume == "" || t.Volume == "home" {
				homeSub("backup/targets/"+t.ID, []string{".part-", ".write-", ".check-"})
			} else {
				add(m.targetDirRetry(t, nil), []string{".part-", ".write-", ".check-"})
			}
		}
	}
	entries, _ := os.ReadDir(m.dir)
	for _, entry := range entries {
		if name, ok := strings.CutPrefix(entry.Name(), "drive-"); ok && safeName.MatchString(name) {
			var v volumeSpec
			if readJSON(m.dir+"/"+entry.Name(), &v) && v.Name == name {
				add(volumePathRetry(v), []string{".write-"})
			}
		}
		if id, ok := strings.CutPrefix(entry.Name(), "installed-"); ok && safeName.MatchString(id) && id != "backup" && id != "database" && id != "Files" && id != "restore" {
			var rec struct {
				ID       string
				Manifest string
				Inode    uint64
				Native   bool
			}
			dir := m.appDir(id)
			s := identity(dir)
			if dbFolders[id] != "" && identity(m.home+"/database").Mnt_id != homeMount {
				continue
			}
			if readJSON(m.dir+"/"+entry.Name(), &rec) && rec.ID == id && rec.Inode != 0 && rec.Inode == s.Ino && s.Mnt_id == homeMount && (rec.Native || rec.Manifest != "" && rec.Manifest == digest(dir+"/compose.yaml")) {
				add(dir, []string{".write-"})
			}
		}
	}
	for _, p := range places {
		sweepTemp(p.dir, p.prefixes, p.copyTemps)
	}
}
func (m *module) adoptReplicas() {
	rows, ok := m.loadTargets()
	if !ok || len(rows) == 0 {
		return
	}
	dirs := map[string]string{}
	resolve := func(t target) string {
		key := t.ID + "~" + t.Volume
		if dir, ok := dirs[key]; ok {
			return dir
		}
		dir := m.targetDirRetry(t, nil)
		dirs[key] = dir
		return dir
	}
	for _, b := range m.bundles() {
		changed := false
		for _, t := range rows {
			if b.Copies[t.ID] != "" {
				continue
			}
			dir := resolve(t)
			if dir == "" {
				continue
			}
			dst := dir + "/" + b.ID + ".zip"
			st, e := os.Stat(dst)
			if e != nil || !st.Mode().IsRegular() || st.Size() != b.Size || digest(dst) != b.Hash || m.targetDirRetry(t, nil) != dir {
				continue
			}
			if b.Copies == nil {
				b.Copies = map[string]string{}
			}
			b.Copies[t.ID] = t.Name
			changed = true
		}
		if changed && atomicWrite(m.dir+"/bundle-"+b.ID, b) == nil {
			m.record("Salinan terverifikasi", b.Label)
		}
	}
	local := m.home + "/backup/database"
	if !m.ready() || identity(local).Mnt_id != identity(m.home).Mnt_id {
		return
	}
	entries, e := os.ReadDir(local)
	if e != nil {
		return
	}
	for _, entry := range entries {
		name, found := strings.CutSuffix(entry.Name(), ".db.json")
		if !found || !safeName.MatchString(name) {
			continue
		}
		var sum, source string
		if !readJSON(local+"/"+entry.Name(), &sum) || sum == "" || !readJSON(local+"/"+name+".db.source", &source) || source == "" {
			continue
		}
		for _, t := range rows {
			dir := resolve(t)
			if dir == "" {
				continue
			}
			dst := dir + "/" + name + ".db"
			var recorded, recordedSource string
			if readJSON(dst+".json", &recorded) && recorded == sum && readJSON(dst+".source", &recordedSource) && recordedSource == source {
				continue
			}
			if !regular(dst) || digest(dst) != sum || !validDB(dst) || m.targetDirRetry(t, nil) != dir {
				continue
			}
			if atomicWrite(dst+".source", source) == nil && atomicWrite(dst+".json", sum) == nil && syncDir(dir) == nil && m.targetDirRetry(t, nil) == dir {
				m.record("Salinan terverifikasi", t.Name)
			}
		}
	}
}
func (m *module) reconcile() {
	m.sweepKnownTemp()
	m.adoptReplicas()
	m.reconcileDeployFirewall()
	if rows, e := m.readSchedules(); e == nil {
		changed := false
		for i, s := range rows {
			if s.Enabled && s.Result == "Perlu pemeriksaan" && s.Next > time.Now().Unix() {
				rows[i].Next = time.Now().Unix()
				changed = true
			}
		}
		if changed && atomicWrite(m.dir+"/schedules", rows) != nil {
			m.record("Jadwal terputus belum tersimpan", "backup")
		}
	}
	entries, _ := os.ReadDir(m.dir)
	for _, f := range entries {
		name := f.Name()
		if strings.HasPrefix(name, "job-") && safeName.MatchString(strings.TrimPrefix(name, "job-")) {
			var row obj
			if readJSON(m.dir+"/"+name, &row) && row["state"] == "running" {
				row["state"] = "interrupted"
				m.reconcileDeployment(name, row)
				row["cancelable"] = false
				if atomicWrite(m.dir+"/"+name, row) != nil {
					m.record("Jurnal interupsi belum tersimpan", name)
				} else if row["state"] == "ready" {
					m.record("Instalasi terkonfirmasi", name)
				} else {
					m.record("Periksa pekerjaan terputus", name)
				}
			}
		}
		if key, ok := strings.CutPrefix(name, "export-"); ok {
			file := m.dir + "/" + name
			if base, metaFile := strings.CutSuffix(key, ".json"); metaFile {
				var meta struct{ Until int64 }
				if safeName.MatchString(base) {
					if readJSON(file, &meta) {
						expireExport(strings.TrimSuffix(file, ".json"), meta.Until)
					} else if regular(file) && !regular(m.dir+"/export-"+base) && os.Remove(file) == nil {
						syncDir(m.dir)
					}
				}
			} else if safeName.MatchString(key) && regular(file) {
				metaPath := file + ".json"
				var meta struct{ Until int64 }
				if _, e := os.Lstat(metaPath); os.IsNotExist(e) || regular(metaPath) && !readJSON(metaPath, &meta) {
					if os.Remove(file) == nil {
						if regular(metaPath) {
							os.Remove(metaPath)
						}
						syncDir(m.dir)
					}
				}
			}
		}
	}
}
func (m *module) operation(phase, target string, run func() bool) bool {
	volume := stamp(m.home)
	if volume == "" || !m.ready() {
		return false
	}
	file := m.dir + "/job-" + rand.Text()
	row := obj{"phase": phase, "target": target, "volume": volume, "state": "running", "at": time.Now().Unix()}
	if atomicWrite(file, row) != nil {
		return false
	}
	ok := run() && m.ready() && stamp(m.home) == volume
	row["state"] = "failed"
	if ok {
		row["state"] = "ready"
	}
	return atomicWrite(file, row) == nil && ok
}
