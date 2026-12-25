package httpapi

import (
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"os"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

type layarEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
	Size int64  `json:"size"`
}

func layarVideo(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".mp4", ".m4v", ".mov", ".mkv", ".webm", ".avi", ".ts":
		return true
	}
	return false
}
func (m *module) layarPublic(vol, rel string) bool {
	if rel == "." {
		return true
	}
	if !fs.ValidPath(rel) || m.browseLocked(vol, rel) {
		return false
	}
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") || strings.HasPrefix(part, "$") || !utf8.ValidString(part) {
			return false
		}
		switch strings.ToLower(part) {
		case "layarrumah", "qc", "qucloud", "homelabsbackup", "backup", "database", "deployments", "system volume information", "lost.dir", "restore":
			return false
		}
	}
	return true
}
func layarDir(f *os.File) bool {
	for _, marker := range []string{"compose.yaml", "docker-compose.yml", ".qucloud-storage", ".uploads"} {
		var st unix.Stat_t
		if unix.Fstatat(int(f.Fd()), marker, &st, unix.AT_SYMLINK_NOFOLLOW) != unix.ENOENT {
			return false
		}
	}
	for {
		names, e := f.Readdirnames(256)
		for _, name := range names {
			if strings.HasPrefix(strings.ToLower(name), ".qucloud-storage-") {
				return false
			}
		}
		if e != nil {
			return e == io.EOF
		}
	}
}
func (m *module) layarRead(vol, rel string, open bool) ([]layarEntry, *os.File) {
	roots := m.browseVolumes()
	items := []layarEntry{}
	if vol == "" && rel == "." && !open {
		for id := range roots {
			items = append(items, layarEntry{strings.ToUpper(id), "/@files/" + id, true, 0})
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		return items, nil
	}
	root := roots[vol]
	if root == "" || !m.layarPublic(vol, rel) || open && !layarVideo(rel) {
		return nil, nil
	}
	base, err := os.Open(root)
	if err != nil {
		return nil, nil
	}
	defer base.Close()
	valid := func() bool {
		st, e := base.Stat()
		now, e2 := os.Stat(root)
		return e == nil && e2 == nil && os.SameFile(st, now) && m.browseVolumes()[vol] == root
	}
	if !valid() {
		return nil, nil
	}
	sub := func(name string, dir bool) *os.File {
		flags := uint64(unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NONBLOCK)
		if dir {
			flags |= unix.O_DIRECTORY
		}
		fd, e := unix.Openat2(int(base.Fd()), name, &unix.OpenHow{Flags: flags, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_XDEV | unix.RESOLVE_NO_SYMLINKS})
		if e != nil {
			return nil
		}
		return os.NewFile(uintptr(fd), name)
	}
	parent := rel
	if open {
		parent = path.Dir(rel)
	}
	for prefix := parent; prefix != "."; prefix = path.Dir(prefix) {
		d := sub(prefix, true)
		if d == nil {
			return nil, nil
		}
		ok := layarDir(d)
		d.Close()
		if !ok {
			return nil, nil
		}
	}
	f := sub(rel, !open)
	if f == nil {
		return nil, nil
	}
	if open {
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() || !valid() {
			f.Close()
			return nil, nil
		}
		return nil, f
	}
	defer f.Close()
	rows, e := f.ReadDir(-1)
	if e != nil {
		return nil, nil
	}
	for _, row := range rows {
		name := row.Name()
		child := path.Join(rel, name)
		if !row.IsDir() && !row.Type().IsRegular() || !m.layarPublic(vol, child) || !row.IsDir() && !layarVideo(name) || row.Type()&os.ModeSymlink != 0 {
			continue
		}
		file := sub(child, row.IsDir())
		if file == nil {
			continue
		}
		st, err := file.Stat()
		ok := err == nil && (st.IsDir() && layarDir(file) || st.Mode().IsRegular() && layarVideo(name))
		file.Close()
		if !ok {
			continue
		}
		items = append(items, layarEntry{name, path.Join("/@files", vol, child), st.IsDir(), st.Size()})
	}
	if !valid() {
		return nil, nil
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Dir != items[j].Dir {
			return items[i].Dir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items, nil
}
func (m *module) layarRequest(c *net.UnixConn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	var q struct {
		Volume, Path string
		Open         bool
	}
	if json.NewDecoder(io.LimitReader(c, 8192)).Decode(&q) != nil || !m.owned(layarID) {
		return
	}
	entries, file := m.layarRead(q.Volume, q.Path, q.Open)
	if file != nil {
		defer file.Close()
		c.WriteMsgUnix([]byte{1}, unix.UnixRights(int(file.Fd())), nil)
		return
	}
	if !q.Open && entries != nil {
		json.NewEncoder(c).Encode(entries)
	}
}
func (m *module) watchLayarFiles(done <-chan struct{}) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	var ln *net.UnixListener
	var inode uint64
	defer func() {
		if ln != nil {
			ln.Close()
		}
	}()
	for {
		dir := m.appDir(layarID) + "/data/app"
		socket := dir + "/.files.sock"
		id := identity(dir)
		ready := id.Ino != 0 && id.Mnt_id == identity(m.home).Mnt_id && identity(path.Dir(dir)).Mnt_id == id.Mnt_id && m.owned(layarID)
		if ln != nil && (!ready || id.Ino != inode) {
			ln.Close()
			ln = nil
		}
		if ln == nil && ready {
			if st, e := os.Lstat(socket); e == nil && st.Mode()&os.ModeSocket != 0 {
				os.Remove(socket)
			}
			if listener, e := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"}); e == nil {
				if os.Chmod(socket, 0600) != nil {
					listener.Close()
				} else {
					ln = listener
					inode = id.Ino
					go func() {
						for {
							c, e := listener.AcceptUnix()
							if e != nil {
								return
							}
							go m.layarRequest(c)
						}
					}()
				}
			}
		}
		select {
		case <-done:
			return
		case <-tick.C:
		}
	}
}
