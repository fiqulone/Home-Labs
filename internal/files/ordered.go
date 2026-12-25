package files

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

type fileKey struct {
	name   string
	folder bool
}

var index49 struct {
	sync.Mutex
	key      string
	until    time.Time
	rows     []fileKey
	excluded []string
}

func describe(fd int, name string, mount uint64) (entry, bool) {
	var x unix.Statx_t
	if !utf8.ValidString(name) || unix.Statx(fd, name, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BASIC_STATS|unix.STATX_MNT_ID, &x) != nil || x.Mnt_id != mount {
		return entry{}, false
	}
	folder := x.Mode&unix.S_IFMT == unix.S_IFDIR
	if !folder && (x.Mode&unix.S_IFMT != unix.S_IFREG || x.Nlink != 1) {
		return entry{}, false
	}
	return entry{folder, name, int64(x.Size), x.Mtime.Sec*1000 + int64(x.Mtime.Nsec)/1000000}, true
}
func sortedPage(w http.ResponseWriter, r *http.Request, f *os.File, base, rev string, revision func(os.FileInfo) string, valid func() bool, out func(any), conflict func()) {
	q := r.URL.Query()
	order, term := q.Get("order"), strings.ToLower(strings.TrimSpace(q.Get("q")))
	if order == "" {
		order = "asc"
	}
	if order != "asc" && order != "desc" || len(term) > 1024 || !utf8.ValidString(term) {
		w.WriteHeader(400)
		return
	}
	cacheKey := strings.Join([]string{rev, base, f.Name(), order}, "\x00")
	offset := 0
	prefix := ""
	if token := q.Get("cursor"); token != "" {
		var n string
		prefix, n, _ = strings.Cut(token, ":")
		i, e := strconv.Atoi(n)
		if e != nil || prefix == "" || i < 0 || i%1000 != 0 || i >= 100000 {
			w.WriteHeader(400)
			return
		}
		offset = i
	}
	index49.Lock()
	locked := true
	defer func() {
		if locked {
			index49.Unlock()
		}
	}()
	fd := int(f.Fd())
	mount, _, err := identity(f)
	if err != nil {
		w.WriteHeader(403)
		return
	}
	if !valid() {
		w.WriteHeader(403)
		return
	}
	released := false
	if index49.key == cacheKey && !time.Now().After(index49.until) {
		for _, name := range index49.excluded {
			if utf8.ValidString(name) {
				if _, ok := describe(fd, name, mount); ok {
					released = true
					break
				}
			}
		}
	}
	if released && offset > 0 {
		index49.key = ""
		conflict()
		return
	}
	if released || index49.key != cacheKey || time.Now().After(index49.until) {
		rows := make([]fileKey, 0, 256)
		excluded := []string{}
		count := 0
		for {
			names, e := f.Readdirnames(1000)
			if !valid() || e != nil && e != io.EOF {
				w.WriteHeader(403)
				return
			}
			for _, name := range names {
				count++
				if count > 100000 {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(413)
					out(map[string]string{"error": "Folder melebihi batas 100.000 item."})
					return
				}
				if !utf8.ValidString(name) {
					excluded = append(excluded, name)
					continue
				}
				if x, ok := describe(fd, name, mount); ok {
					rows = append(rows, fileKey{name, x.Folder})
				} else {
					excluded = append(excluded, name)
				}
			}
			if e == io.EOF {
				break
			}
		}

		slices.SortFunc(rows, func(a, b fileKey) int {
			if a.folder != b.folder {
				if a.folder {
					return -1
				}
				return 1
			}
			d := compareNatural80(a.name, b.name)
			if d == 0 {
				d = strings.Compare(a.name, b.name)
			}
			if order == "desc" {
				return -d
			}
			return d
		})
		index49.key = cacheKey
		index49.rows = rows
		index49.excluded = excluded
		index49.until = time.Now().Add(time.Minute)
	}
	rows := index49.rows
	index49.Unlock()
	locked = false
	if term != "" {
		found := make([]fileKey, 0, 64)
		for _, row := range rows {
			if strings.Contains(strings.ToLower(row.name), term) {
				found = append(found, row)
			}
		}
		rows = found
	}
	invalidate := func() {
		index49.Lock()
		if index49.key == cacheKey {
			index49.key = ""
		}
		index49.Unlock()
	}
	hash := sha256.New()
	hash.Write([]byte(cacheKey + "\x00" + term + "\x00"))
	for _, row := range rows {
		hash.Write([]byte(row.name))
		if row.folder {
			hash.Write([]byte{0, 1})
		} else {
			hash.Write([]byte{0, 0})
		}
	}
	key := fmt.Sprintf("%x", hash.Sum(nil))
	if prefix != "" && prefix != key {
		conflict()
		return
	}
	if offset > 0 && offset >= len(rows) {
		conflict()
		return
	}
	end := min(offset+1000, len(rows))
	entries := make([]entry, 0, end-offset)
	for _, v := range rows[offset:end] {
		x, ok := describe(fd, v.name, mount)
		if !ok || x.Folder != v.folder {
			invalidate()
			conflict()
			return
		}
		entries = append(entries, x)
	}
	after, e := f.Stat()
	if e != nil || !valid() {
		w.WriteHeader(403)
		return
	}
	if revision(after) != rev {
		invalidate()
		conflict()
		return
	}
	result := map[string]any{"base": base, "entries": entries, "offset": offset, "total": len(rows)}
	if end < len(rows) {
		result["next"] = key + ":" + strconv.Itoa(end)
	}
	if offset >= 1000 {
		result["previous"] = key + ":" + strconv.Itoa(offset-1000)
	}
	out(result)
}

var collator80 = collate.New(language.Indonesian, collate.Loose)

func compareNatural80(a, b string) int {
	ia, ib := 0, 0
	for ia < len(a) && ib < len(b) {
		da := a[ia] >= '0' && a[ia] <= '9'
		db := b[ib] >= '0' && b[ib] <= '9'
		if da && db {
			ja, jb := ia, ib
			for ja < len(a) && a[ja] >= '0' && a[ja] <= '9' {
				ja++
			}
			for jb < len(b) && b[jb] >= '0' && b[jb] <= '9' {
				jb++
			}
			na := strings.TrimLeft(a[ia:ja], "0")
			nb := strings.TrimLeft(b[ib:jb], "0")
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if d := strings.Compare(na, nb); d != 0 {
				return d
			}
			ia, ib = ja, jb
			continue
		}
		ja, jb := ia, ib
		for ja < len(a) && (a[ja] < '0' || a[ja] > '9') {
			ja++
		}
		for jb < len(b) && (b[jb] < '0' || b[jb] > '9') {
			jb++
		}
		if ja == ia {
			ja++
		}
		if jb == ib {
			jb++
		}
		if d := collator80.CompareString(a[ia:ja], b[ib:jb]); d != 0 {
			return d
		}
		ia, ib = ja, jb
	}
	if ia < len(a) {
		return 1
	}
	if ib < len(b) {
		return -1
	}
	return strings.Compare(a, b)
}
