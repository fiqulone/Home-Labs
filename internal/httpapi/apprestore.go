package httpapi

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

type startupState struct {
	ID     string
	Config struct{ Labels map[string]string }
	Mounts []volumeBind
	State  struct {
		Status   string
		ExitCode int
	}
}

func archiveEntry(w *zip.Writer, name string, info os.FileInfo, app bool) (io.Writer, error) {
	if !app {
		return w.Create(name)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil, os.ErrInvalid
	}
	encoded := encodeEntryName(name)
	h := zip.FileHeader{Name: encoded, Method: zip.Deflate}
	h.SetMode(info.Mode())
	h.SetModTime(info.ModTime())
	h.Extra = []byte{0x75, 0x78, 11, 0, 1, 4}
	h.Extra = binary.LittleEndian.AppendUint32(h.Extra, st.Uid)
	h.Extra = binary.LittleEndian.AppendUint32(append(h.Extra, 4), st.Gid)
	if encoded != name {
		h.Extra = append(h.Extra, 0x68, 0x6c, 1, 0, 1)
	}
	return w.CreateHeader(&h)
}

func stackKey(p resumePlan) string {
	ids := map[string]string{}
	for name, s := range p.Services {
		ids[name] = s.ID
	}
	return fingerprint([]any{p.Manifest, ids})
}
func (m *module) stoppedStack(ctx context.Context, id string) (resumePlan, bool) {
	var p resumePlan
	if dbFolders[id] != "" {
		return p, false
	}
	if !m.owned(id) {
		m.reconcileMoved(ctx, id, "", "adopt")
	}
	if !m.owned(id) || !readJSON(m.dir+"/resume-"+id, &p) || p.Disabled || p.Manifest != digest(m.appDir(id)+"/compose.yaml") || len(p.Services) == 0 || len(p.Services) != len(p.Order) {
		return p, false
	}
	if q, ok := m.verifyStopped(ctx, id, p); ok {
		return q, true
	}
	q, ok := m.movedStack(ctx, id, p, true)
	if !ok {
		return p, false
	}
	return m.verifyStopped(ctx, id, q)
}
func (m *module) movedStack(ctx context.Context, id string, p resumePlan, exitedOnly bool) (resumePlan, bool) {
	var spec struct {
		Services map[string]struct {
			Volumes []struct {
				Source, Target, Type string
			}
		}
	}
	dir := m.appDir(id)
	if !readJSON(dir+"/compose.yaml", &spec) || len(spec.Services) != len(p.Services) {
		return p, false
	}
	q := p
	q.Services = map[string]resumeService{}
	for name, service := range spec.Services {
		old, ok := p.Services[name]
		if !ok || len(service.Volumes) == 0 || len(service.Volumes) != len(old.Extra)+1 {
			return p, false
		}
		binds := []volumeBind{}
		for _, v := range service.Volumes {
			source := resolveBind(dir, v.Source)
			st := identity(source)
			if v.Type != "bind" || !m.bindAllowed(id, dir, source, v.Target) || st.Ino == 0 || st.Mnt_id != identity(m.home).Mnt_id {
				return p, false
			}
			binds = append(binds, volumeBind{source, v.Target, "bind", st.Ino})
		}
		if binds[0].Destination != old.Target {
			return p, false
		}
		for i, extra := range old.Extra {
			if binds[i+1].Destination != extra.Destination {
				return p, false
			}
		}
		old.Source, old.Inode, old.Extra = binds[0].Source, binds[0].Inode, binds[1:]
		q.Services[name] = old
	}
	rows, e := m.containers(ctx)
	if e != nil {
		return p, false
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row["project"] != "homelabs-"+id {
			continue
		}
		n, _ := row["service"].(string)
		s, ok := q.Services[n]
		state, _ := row["state"].(string)
		if !ok || seen[n] || exitedOnly && (s.Enabled || state != "exited") || !exitedOnly && state != "exited" && state != "created" && state != "running" && state != "paused" && state != "restarting" {
			return p, false
		}
		s.ID, _ = row["id"].(string)
		if !dockerID.MatchString(s.ID) {
			return p, false
		}
		data, e := m.engine(ctx, "GET", "/containers/"+s.ID+"/json")
		var c startupState
		if e != nil || json.Unmarshal(data, &c) != nil || c.ID != s.ID || c.State.Status != state || c.Config.Labels["com.docker.compose.project"] != "homelabs-"+id || c.Config.Labels["com.docker.compose.service"] != n || !validBinds(s, c.Mounts) {
			return p, false
		}
		q.Services[n] = s
		seen[n] = true
	}
	if len(seen) != len(q.Services) || fingerprint(q) == fingerprint(p) || atomicWrite(m.dir+"/resume-"+id, q) != nil {
		return p, false
	}
	return q, true
}
func (m *module) bundleCompose(b bundle, manifest string) bool {
	paths := []string{m.bundlePath(b, "")}
	for copyID := range b.Copies {
		paths = append(paths, m.bundlePathRetry(b, copyID))
	}
	for _, path := range paths {
		if path == "" || digest(path) != b.Hash {
			continue
		}
		z, e := zip.OpenReader(path)
		if e != nil {
			continue
		}
		found := false
		for _, f := range z.File {
			if f.Name != "compose.yaml" {
				continue
			}
			if found || f.UncompressedSize64 > 4<<20 {
				found = false
				break
			}
			found = true
			r, e := f.Open()
			if e != nil {
				found = false
				break
			}
			h := sha256.New()
			_, e = io.Copy(h, io.LimitReader(r, 4<<20+1))
			r.Close()
			if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != manifest {
				found = false
			}
		}
		z.Close()
		if found {
			return true
		}
	}
	return false
}
func (m *module) verifyStopped(ctx context.Context, id string, p resumePlan) (resumePlan, bool) {
	rows, e := m.containers(ctx)
	if e != nil {
		return p, false
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row["project"] != "homelabs-"+id {
			continue
		}
		n, _ := row["service"].(string)
		s, ok := p.Services[n]
		if !ok || seen[n] || s.Enabled || row["state"] != "exited" || row["id"] != s.ID || !dockerID.MatchString(s.ID) {
			return p, false
		}
		data, e := m.engine(ctx, "GET", "/containers/"+s.ID+"/json")
		var c startupState
		if e != nil || json.Unmarshal(data, &c) != nil || c.ID != s.ID || c.State.Status != "exited" || c.Config.Labels["com.docker.compose.project"] != "homelabs-"+id || c.Config.Labels["com.docker.compose.service"] != n || !validBinds(s, c.Mounts) {
			return p, false
		}
		for _, v := range append([]volumeBind{{Source: s.Source, Destination: s.Target, Inode: s.Inode}}, s.Extra...) {
			st := identity(v.Source)
			if !m.bindAllowed(id, m.appDir(id), v.Source, v.Destination) || st.Ino == 0 || st.Ino != v.Inode || st.Mnt_id != identity(m.home).Mnt_id {
				return p, false
			}
		}
		seen[n] = true
	}
	return p, len(seen) == len(p.Services)
}

func dataStamp(root string) string { return treeStamp(root, false) }
func treeStamp(root string, portable bool) string {
	h := sha256.New()
	mount := identity(root).Mnt_id
	count := 0
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, e error) error {
		count++
		if e != nil || mount == 0 || count > 100000 {
			return os.ErrInvalid
		}
		if entry.Type()&os.ModeSocket != 0 && strings.HasSuffix(root, "/layarrumah/data") && path == root+"/app/.files.sock" {
			return nil
		}
		var st unix.Statx_t
		if unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BASIC_STATS|unix.STATX_MNT_ID, &st) != nil || st.Mnt_id != mount || st.Mode&unix.S_IFMT != unix.S_IFREG && st.Mode&unix.S_IFMT != unix.S_IFDIR {
			return os.ErrInvalid
		}
		if n, err := unix.Llistxattr(path, nil); err != nil || n != 0 || st.Mode&unix.S_IFMT == unix.S_IFREG && st.Nlink != 1 {
			return os.ErrInvalid
		}
		if portable {
			if path == root {
				st.Ctime = unix.StatxTimestamp{}
			}
			path = strings.TrimPrefix(path, root)
			fmt.Fprintf(h, "%d %d %d ", st.Uid, st.Gid, st.Mode)
		}
		fmt.Fprintf(h, "%q %d %d %d %d\n", path, st.Ino, st.Size, st.Ctime.Sec, st.Ctime.Nsec)
		return nil
	})
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func stackAttributes(archive, root string) bool { return stackAttributesJob(archive, root, nil) }
func stackAttributesJob(archive, root string, job *backupTask) bool {
	z, e := zip.OpenReader(archive)
	if e != nil {
		return false
	}
	defer z.Close()
	sort.Slice(z.File, func(i, j int) bool { return z.File[i].Name > z.File[j].Name })
	top := false
	for _, f := range z.File {
		if !job.live() {
			return false
		}
		raw, directory := strings.CutSuffix(f.Name, "/")
		name := raw
		marked, valid := entryNameMarked(f.Extra)
		if !valid {
			return false
		}
		if marked {
			decoded, ok := decodeEntryName(raw)
			if !ok {
				return false
			}
			name = decoded
		}
		if !marked && strings.Contains(name, "\\") {
			return false
		}
		full := name
		if directory {
			full += "/"
		}
		if !strings.HasPrefix(full, "data/") {
			continue
		}
		if !filepath.IsLocal(full) || filepath.Clean(full) != name {
			return false
		}
		if full == "data/" {
			top = true
		}
		x := f.Extra
		if len(x) < 15 || binary.LittleEndian.Uint16(x) != 0x7875 || binary.LittleEndian.Uint16(x[2:]) != 11 || x[4] != 1 || x[5] != 4 || x[10] != 4 || f.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
			return false
		}
		uid, gid := int(binary.LittleEndian.Uint32(x[6:])), int(binary.LittleEndian.Uint32(x[11:]))
		if uid >= 1<<31 || gid >= 1<<31 || os.Geteuid() != 0 && (uid != os.Geteuid() || gid != os.Getegid()) {
			return false
		}
		if root == "" {
			continue
		}
		path := filepath.Join(root, name)
		fd, e := os.Open(path)
		if e != nil {
			return false
		}
		ok := (os.Geteuid() != 0 || fd.Chown(uid, gid) == nil) && fd.Chmod(f.Mode().Perm()) == nil && os.Chtimes(path, f.Modified, f.Modified) == nil && fd.Sync() == nil
		if fd.Close() != nil || !ok {
			return false
		}
	}
	return top
}

func (m *module) appRestoreScope(ctx context.Context, b bundle, name string, planning bool) (string, resumePlan) {
	id := strings.TrimPrefix(b.Source, "app:")
	p, ok := m.stoppedStack(ctx, id)
	if !ok || b.Stack == "" || b.Stack != stackKey(p) && !m.bundleCompose(b, p.Manifest) || !safeName.MatchString(name) || planning && !capacityForTotal(m.home, b.Expanded, b.Size) || b.Expanded < 1 {
		return "", p
	}
	if _, e := os.Lstat(m.home + "/restore/" + name); planning && !os.IsNotExist(e) {
		return "", p
	}
	if _, e := os.Lstat(m.home + "/restore"); e == nil && identity(m.home+"/restore").Mnt_id != identity(m.home).Mnt_id {
		return "", p
	}
	stamp := dataStamp(m.appDir(id) + "/data")
	if stamp == "" {
		return "", p
	}
	return fingerprint([]any{p, stamp, b.Stack, name, digest(m.dir + "/installed-" + id)}), p
}

func (m *module) applyApp(r *http.Request, b bundle, path, name, expected string, job *backupTask) bool {
	id := strings.TrimPrefix(b.Source, "app:")
	if !m.bundleCapacity(b, path) {
		return false
	}
	return m.operation("Pulihkan data aplikasi "+id, name, func() bool {
		base := m.folder("restore")
		if base == "" {
			return false
		}
		stage := base + "/" + name
		if os.Mkdir(stage, 0700) != nil {
			return false
		}
		original := identity(stage)
		committed := false
		defer func() {
			if now := identity(stage); !committed && original.Ino != 0 && now.Ino == original.Ino && now.Mnt_id == original.Mnt_id && m.ready() {
				os.RemoveAll(stage)
			}
		}()
		local := stage + "/.verified.zip"
		if job != nil {
			job.total = b.Size
		}
		if !job.phase("Menyalin arsip aplikasi", false) || !publishCopyJob(path, local, job) || digestJob(local, job) != b.Hash {
			return false
		}
		if job != nil {
			job.total = b.Expanded
		}
		if !job.phase("Memeriksa data aplikasi", false) || !unpackEntries(local, stage, job, true) || !stackAttributesJob(local, stage, job) || os.Remove(local) != nil || !m.ready() {
			return false
		}
		key, p := m.appRestoreScope(r.Context(), b, name, false)
		if key == "" || identity(stage).Ino != original.Ino || identity(stage).Mnt_id != original.Mnt_id || key != expected || digest(stage+"/compose.yaml") != p.Manifest || os.Remove(stage+"/compose.yaml") != nil {
			return false
		}
		before := fingerprint(p)
		root := m.appDir(id) + "/data"
		moved := func(src string) string { return stage + "/data" + strings.TrimPrefix(src, root) }
		for n, s := range p.Services {
			src := moved(s.Source)
			s.Inode = identity(src).Ino
			kind := engineKind(id, s.Target)
			if n == "redis" && templates[id].Services[n].Image != "" {
				kind = "redis"
			}
			if !s.Stateless {
				d, e := os.Open(src)
				if e != nil {
					return false
				}
				entries, e := d.Readdirnames(1)
				d.Close()
				if e != nil || len(entries) == 0 {
					return false
				}
			}
			if s.Inode == 0 || !databaseFiles(kind, src) {
				return false
			}
			for i, v := range s.Extra {
				s.Extra[i].Inode = identity(moved(v.Source)).Ino
				if s.Extra[i].Inode == 0 {
					return false
				}
			}
			p.Services[n] = s
		}
		if !syncFolders(stage, job) || !m.fresh(r) || r.Context().Err() != nil || !m.ready() || !job.phase("Menukar folder data", true) || syncDir(stage) != nil || syncDir(base) != nil {
			return false
		}
		rec, ok := m.prepareExchange(id, b.ID, name, before, p)
		if !ok {
			committed = m.exchangePending(id)
			return false
		}
		committed = true
		if !m.fresh(r) || r.Context().Err() != nil || !m.ready() || identity(stage).Ino != rec.Stage || identity(base).Ino != rec.Parent || unix.Renameat2(unix.AT_FDCWD, stage+"/data", unix.AT_FDCWD, root, unix.RENAME_EXCHANGE) != nil {
			return false
		}
		switched, complete := m.finishExchange(r.Context(), id)
		return switched && complete
	})
}
