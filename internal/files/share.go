package files

import (
	"encoding/json"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

type Share struct {
	dir  *os.File
	path string
	id   uint64
	fsid unix.Fsid
}

func identity(f *os.File) (uint64, unix.Fsid, error) {
	var st unix.Statx_t
	var fsx unix.Statfs_t
	e := unix.Statx(int(f.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_MNT_ID, &st)
	if e != nil || st.Mask&unix.STATX_MNT_ID == 0 || unix.Fstatfs(int(f.Fd()), &fsx) != nil {
		return 0, unix.Fsid{}, fs.ErrPermission
	}
	return st.Mnt_id, fsx.Fsid, nil
}
func Open(home string) (*Share, error) {
	path := filepath.Join(home, "Files")
	if real, e := filepath.EvalSymlinks(path); e != nil || real != path {
		return nil, fs.ErrPermission
	}
	root, e := os.OpenFile(home, os.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	fd, e := unix.Openat2(int(root.Fd()), "Files", &unix.OpenHow{Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV})
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(fd), path)
	id, fsid, e := identity(f)
	homeID, homeFSID, homeErr := identity(root)
	st, err := f.Stat()
	if e != nil || homeErr != nil || err != nil || !st.IsDir() || homeID != id || homeFSID != fsid {
		f.Close()
		return nil, fs.ErrPermission
	}
	return &Share{f, path, id, fsid}, nil
}
func (s *Share) Close() { s.dir.Close() }
func (s *Share) valid() bool {
	f, e := os.OpenFile(s.path, os.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if e != nil {
		return false
	}
	defer f.Close()
	a, e := f.Stat()
	b, err := s.dir.Stat()
	id, fsid, problem := identity(f)
	return e == nil && err == nil && problem == nil && s.id == id && s.fsid == fsid && os.SameFile(a, b)
}
func (s *Share) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.ServeVolume(w, r, "home") }

type transfer struct {
	io.ReadSeeker
	check     func() bool
	next      time.Time
	remaining int
}

func (t *transfer) Read(data []byte) (int, error) {
	if t.remaining <= 0 || time.Now().After(t.next) {
		if !t.check() {
			return 0, fs.ErrPermission
		}
		t.remaining = 1 << 20
		t.next = time.Now().Add(time.Second)
	}
	n, err := t.ReadSeeker.Read(data[:min(len(data), t.remaining)])
	t.remaining -= n
	return n, err
}
func (s *Share) ServeVolume(w http.ResponseWriter, r *http.Request, name string) {
	s.ServeChecked(w, r, name, nil)
}
func (s *Share) ServeChecked(w http.ResponseWriter, r *http.Request, name string, allowed func() bool) {
	base := "/HOME"
	if name != "home" {
		base = "/" + name
	}
	deny := func() {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]string{"error": "Lokasi tidak tersedia"})
	}
	valid := func() bool { return s != nil && r.Context().Err() == nil && s.valid() && (allowed == nil || allowed()) }
	if !valid() {
		if r.URL.Path != "/_core/files/download" {
			deny()
		} else {
			w.WriteHeader(403)
		}
		return
	}
	q := r.URL.Query()
	path := q.Get("path")
	list := r.URL.Path == "/_core/files"
	out := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	if list && path == "" && q.Get("volume") == "@root" {
		out(map[string]any{"base": "/", "entries": []any{map[string]any{"name": "HOME", "target": "home", "folder": true, "base": "/HOME"}}})
		return
	}
	if q.Get("volume") != name {
		deny()
		return
	}
	if list && path == "" {
		out(map[string]any{"base": base, "entries": []any{map[string]any{"name": "Files", "folder": true}}})
		return
	}
	if !fs.ValidPath(path) || (path != "Files" && !strings.HasPrefix(path, "Files/")) {
		deny()
		return
	}
	rel := strings.TrimPrefix(strings.TrimPrefix(path, "Files"), "/")
	if rel == "" {
		rel = "."
	}
	fd, e := unix.Openat2(int(s.dir.Fd()), rel, &unix.OpenHow{Flags: unix.O_NONBLOCK | unix.O_CLOEXEC | unix.O_RDONLY, Resolve: unix.RESOLVE_BENEATH | unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_XDEV})
	if e != nil {
		deny()
		return
	}
	f := os.NewFile(uintptr(fd), filepath.Join(s.path, rel))
	defer f.Close()
	st, e := f.Stat()
	mountID, mountFSID, mountErr := identity(f)
	if e != nil || mountErr != nil || mountID != s.id || mountFSID != s.fsid || !s.valid() {
		deny()
		return
	}
	if list && st.IsDir() {
		revision := func(info os.FileInfo) string {
			x := info.Sys().(*syscall.Stat_t)
			return fmt.Sprintf("%x-%x-%x-%x-%x-%x-%x", s.id, s.fsid.Val[0], s.fsid.Val[1], x.Dev, x.Ino, x.Ctim.Sec, x.Ctim.Nsec)
		}
		rev := revision(st)
		conflict := func() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(409)
			out(map[string]string{"error": "Isi folder berubah. Muat ulang folder."})
		}
		if q.Has("order") || q.Has("q") {
			sortedPage(w, r, f, base, rev, revision, valid, out, conflict)
			return
		}
		offset := 0
		if token := q.Get("cursor"); token != "" {
			prefix, num, ok := strings.Cut(token, ":")
			n, err := strconv.Atoi(num)
			if !ok || err != nil || n < 0 || n%1000 != 0 || n > 100000 {
				w.WriteHeader(400)
				return
			}
			if prefix != rev {
				conflict()
				return
			}
			offset = n
			for left := n; left > 0; left -= 1000 {
				names, err := f.Readdirnames(1000)
				if !valid() {
					deny()
					return
				}
				if err != nil || len(names) != 1000 {
					conflict()
					return
				}
			}
		}
		entries := make([]entry, 0, 128)
		names, err := f.Readdirnames(1001)
		if err != nil && err != io.EOF {
			deny()
			return
		}
		result := map[string]any{"base": base, "offset": offset}
		if offset >= 1000 {
			result["previous"] = rev + ":" + strconv.Itoa(offset-1000)
		}
		if len(names) > 1000 {
			result["next"] = rev + ":" + strconv.Itoa(offset+1000)
			names = names[:1000]
		}
		mount, _, err := identity(f)
		if err != nil {
			deny()
			return
		}
		for _, name := range names {
			if item, ok := describe(fd, name, mount); ok {
				entries = append(entries, item)
			}
		}
		after, err := f.Stat()
		if err != nil || !valid() {
			deny()
			return
		}
		if revision(after) != rev {
			conflict()
			return
		}
		result["entries"] = entries
		out(result)
		return
	}
	if list || !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Nlink != 1 {
		deny()
		return
	}
	if r.URL.Path == "/_core/files/preview" {
		b, e := io.ReadAll(io.LimitReader(f, 131073))
		if e != nil || len(b) > 131072 || !utf8.Valid(b) || !valid() {
			deny()
			return
		}
		out(map[string]string{"text": string(b)})
		return
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(path)}))
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, "", st.ModTime(), &transfer{ReadSeeker: f, check: func() bool { return r.Context().Err() == nil && s.valid() && (allowed == nil || allowed()) }})
}

type entry struct {
	Folder bool   `json:"folder"`
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	Date   int64  `json:"date"`
}
