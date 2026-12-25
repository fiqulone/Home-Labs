package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

type browseEntry struct {
	Folder bool   `json:"folder"`
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	Date   int64  `json:"date"`
	Locked bool   `json:"locked,omitempty"`
	Target string `json:"target,omitempty"`
	Base   string `json:"base,omitempty"`
}

func (m *module) browseVolumes() map[string]string {
	roots := map[string]string{}
	if Registered(m.dir, m.home) {
		roots["home"] = m.home
	}
	entries, _ := os.ReadDir(m.dir)
	for _, entry := range entries {
		name, ok := strings.CutPrefix(entry.Name(), "drive-")
		if !ok || !safeName.MatchString(name) {
			continue
		}
		var v volumeSpec
		if readJSON(m.dir+"/"+entry.Name(), &v) && v.Name == name && v.path() != "" {
			roots[name] = v.Root
		}
	}
	return roots
}
func browseRel(value string) (string, bool) {
	if strings.ContainsRune(value, 0) {
		return "", false
	}
	cleaned := path.Clean("/" + value)
	rel := strings.TrimPrefix(cleaned, "/")
	if rel == "" {
		return ".", true
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." || part == ".." {
			return "", false
		}
	}
	return rel, true
}
func browseJoin(rel, name string) string {
	if rel == "." {
		return name
	}
	return rel + "/" + name
}
func (m *module) appFolder(name string) bool {
	if _, ok := templates[name]; ok {
		return true
	}
	if _, ok := nativeApps[name]; ok {
		return true
	}
	if _, ok := dbFolders[name]; ok {
		return true
	}
	st, e := os.Stat(m.home + "/" + name)
	if e != nil || !st.IsDir() {
		return false
	}
	_, e = os.Stat(m.home + "/" + name + "/compose.yaml")
	return e == nil
}
func (m *module) browseLocked(volume, rel string) bool {
	if rel == "." {
		return false
	}
	parts := strings.Split(rel, "/")
	for _, part := range parts {
		if part == "HomeLabsBackup" || part == ".volume" || part == ".homelabs-volume" {
			return true
		}
	}
	if volume != "home" {
		return false
	}
	switch parts[0] {
	case "database", "backup", "restore", "Deployments":
		return true
	}
	return m.appFolder(parts[0])
}
func (m *module) browseFiles(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/_core/files":
		m.browseList(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/_core/files/preview":
		m.browseOpen(w, r, true)
	case r.Method == http.MethodGet && r.URL.Path == "/_core/files/download":
		m.browseOpen(w, r, false)
	case r.Method == http.MethodPost && r.URL.Path == "/_core/files/upload":
		m.browseUpload(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/_core/files/copy":
		m.browseTransfer(w, r, false)
	case r.Method == http.MethodPost && r.URL.Path == "/_core/files/move":
		m.browseTransfer(w, r, true)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}
func (m *module) browseList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	volume := q.Get("volume")
	if volume == "" {
		volume = "home"
	}
	rel, ok := browseRel(q.Get("path"))
	if !ok {
		fail(w, http.StatusBadRequest, "Jalur tidak valid.")
		return
	}
	roots := m.browseVolumes()
	if volume == "@root" {
		if rel != "." {
			fail(w, http.StatusForbidden, "Folder tidak diizinkan.")
			return
		}
		entries := []browseEntry{}
		if _, has := roots["home"]; has {
			entries = append(entries, browseEntry{Name: "HOME", Target: "home", Folder: true, Base: "/HOME"})
		}
		ids := []string{}
		for id := range roots {
			if id != "home" {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		for _, id := range ids {
			entries = append(entries, browseEntry{Name: id, Target: id, Folder: true, Base: "/" + id})
		}
		send(w, obj{"base": "/", "entries": entries})
		return
	}
	root, has := roots[volume]
	if !has {
		fail(w, http.StatusForbidden, "Volume tidak tersedia.")
		return
	}
	if m.browseLocked(volume, rel) {
		fail(w, http.StatusForbidden, "Folder tidak diizinkan.")
		return
	}
	rt, e := os.OpenRoot(root)
	if e != nil {
		fail(w, http.StatusServiceUnavailable, "Volume tidak tersedia.")
		return
	}
	defer rt.Close()
	dir, e := rt.Open(rel)
	if e != nil {
		fail(w, http.StatusForbidden, "Folder tidak diizinkan.")
		return
	}
	defer dir.Close()
	if info, e := dir.Stat(); e != nil || !info.IsDir() {
		fail(w, http.StatusForbidden, "Folder tidak diizinkan.")
		return
	}
	names, _ := dir.Readdirnames(5001)
	term := strings.ToLower(q.Get("q"))
	entries := []browseEntry{}
	for _, name := range names {
		if !utf8.ValidString(name) {
			continue
		}
		if term != "" && !strings.Contains(strings.ToLower(name), term) {
			continue
		}
		child := browseJoin(rel, name)
		st, e := rt.Stat(child)
		if e != nil {
			continue
		}
		entries = append(entries, browseEntry{Folder: st.IsDir(), Name: name, Bytes: st.Size(), Date: st.ModTime().UnixMilli(), Locked: m.browseLocked(volume, child)})
	}
	desc := q.Get("order") == "desc"
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Folder != entries[j].Folder {
			return entries[i].Folder
		}
		if desc {
			return entries[i].Name > entries[j].Name
		}
		return entries[i].Name < entries[j].Name
	})
	base := "/" + volume
	if volume == "home" {
		base = "/HOME"
	}
	send(w, obj{"base": base, "entries": entries})
}
func (m *module) browseOpen(w http.ResponseWriter, r *http.Request, preview bool) {
	q := r.URL.Query()
	volume := q.Get("volume")
	if volume == "" {
		volume = "home"
	}
	rel, ok := browseRel(q.Get("path"))
	if !ok || rel == "." || m.browseLocked(volume, rel) {
		fail(w, http.StatusForbidden, "Lokasi tidak tersedia.")
		return
	}
	root, has := m.browseVolumes()[volume]
	if !has {
		fail(w, http.StatusForbidden, "Volume tidak tersedia.")
		return
	}
	rt, e := os.OpenRoot(root)
	if e != nil {
		fail(w, http.StatusServiceUnavailable, "Volume tidak tersedia.")
		return
	}
	defer rt.Close()
	file, e := rt.Open(rel)
	if e != nil {
		fail(w, http.StatusForbidden, "Lokasi tidak tersedia.")
		return
	}
	defer file.Close()
	st, e := file.Stat()
	if e != nil || !st.Mode().IsRegular() {
		fail(w, http.StatusForbidden, "Lokasi tidak tersedia.")
		return
	}
	if preview {
		data, e := io.ReadAll(io.LimitReader(file, 131073))
		if e != nil || len(data) > 131072 || !utf8.Valid(data) {
			fail(w, http.StatusForbidden, "Pratinjau tidak tersedia.")
			return
		}
		send(w, obj{"text": string(data)})
		return
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(rel)}))
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, path.Base(rel), st.ModTime(), file)
}
func browseCopyTree(m *module, volume string, src *os.Root, srcRel string, dst *os.Root, dstRel string, budget *int) error {
	*budget--
	if *budget < 0 {
		return errors.New("terlalu banyak berkas")
	}
	info, e := src.Stat(srcRel)
	if e != nil {
		return e
	}
	if !info.IsDir() {
		if !info.Mode().IsRegular() {
			return errors.New("jenis berkas tidak didukung")
		}
		in, e := src.Open(srcRel)
		if e != nil {
			return e
		}
		defer in.Close()
		out, e := dst.OpenFile(dstRel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			return e
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			dst.Remove(dstRel)
			return copyErr
		}
		return closeErr
	}
	if e := dst.Mkdir(dstRel, 0755); e != nil {
		return e
	}
	dir, e := src.Open(srcRel)
	if e != nil {
		return e
	}
	defer dir.Close()
	for {
		names, readErr := dir.Readdirnames(1000)
		for _, name := range names {
			child := browseJoin(srcRel, name)
			if m.browseLocked(volume, child) {
				return errors.New("folder dilindungi")
			}
			if e := browseCopyTree(m, volume, src, child, dst, browseJoin(dstRel, name), budget); e != nil {
				return e
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}
func browseRemoveTree(root *os.Root, rel string, budget *int) error {
	*budget--
	if *budget < 0 {
		return errors.New("terlalu banyak berkas")
	}
	info, e := root.Lstat(rel)
	if e != nil {
		return e
	}
	if !info.IsDir() {
		return root.Remove(rel)
	}
	dir, e := root.Open(rel)
	if e != nil {
		return e
	}
	defer dir.Close()
	for {
		names, readErr := dir.Readdirnames(1000)
		for _, name := range names {
			if e := browseRemoveTree(root, browseJoin(rel, name), budget); e != nil {
				return e
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	dir.Close()
	return root.Remove(rel)
}
func (m *module) browseUpload(w http.ResponseWriter, r *http.Request) {
	reader, e := r.MultipartReader()
	if e != nil {
		fail(w, http.StatusBadRequest, "Unggahan tidak valid.")
		return
	}
	roots := m.browseVolumes()
	volume, destRel := "", "."
	var rt *os.Root
	results := []obj{}
	for {
		part, e := reader.NextPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			fail(w, http.StatusBadRequest, "Unggahan tidak valid.")
			return
		}
		if part.FormName() != "file" {
			value, _ := io.ReadAll(io.LimitReader(part, 4096))
			part.Close()
			switch part.FormName() {
			case "volume":
				volume = string(value)
			case "path":
				if rel, ok := browseRel(string(value)); ok {
					destRel = rel
				}
			}
			continue
		}
		if volume == "" {
			volume = "home"
		}
		rootPath, has := roots[volume]
		if !has {
			part.Close()
			fail(w, http.StatusForbidden, "Volume tidak tersedia.")
			return
		}
		name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
		if name == "." || name == "/" || name == "" || len(name) > 255 || !utf8.ValidString(name) {
			part.Close()
			fail(w, http.StatusBadRequest, "Nama berkas tidak valid.")
			return
		}
		dest := browseJoin(destRel, name)
		if m.browseLocked(volume, dest) || m.browseLocked(volume, destRel) {
			part.Close()
			fail(w, http.StatusForbidden, "Folder tidak diizinkan.")
			return
		}
		if rt == nil {
			rt, e = os.OpenRoot(rootPath)
			if e != nil {
				part.Close()
				fail(w, http.StatusServiceUnavailable, "Volume tidak tersedia.")
				return
			}
			defer rt.Close()
		}
		out, e := rt.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			part.Close()
			if os.IsExist(e) {
				fail(w, http.StatusConflict, "Berkas sudah ada di folder ini.")
			} else {
				fail(w, http.StatusBadRequest, "Unggahan gagal.")
			}
			return
		}
		written, copyErr := io.Copy(out, part)
		part.Close()
		closeErr := out.Close()
		if copyErr != nil || closeErr != nil {
			rt.Remove(dest)
			fail(w, http.StatusInternalServerError, "Unggahan gagal. Periksa ruang kosong.")
			return
		}
		results = append(results, obj{"name": name, "bytes": written})
	}
	if len(results) == 0 {
		fail(w, http.StatusBadRequest, "Tidak ada berkas.")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	send(w, obj{"files": results})
}
func (m *module) browseTransfer(w http.ResponseWriter, r *http.Request, move bool) {
	var in struct {
		Volume     string
		Path       string
		DestVolume string
		DestPath   string
	}
	if !body(r, &in) {
		return
	}
	if in.Volume == "" {
		in.Volume = "home"
	}
	if in.DestVolume == "" {
		in.DestVolume = "home"
	}
	srcRel, okSrc := browseRel(in.Path)
	dstRel, okDst := browseRel(in.DestPath)
	if !okSrc || !okDst || srcRel == "." {
		fail(w, http.StatusBadRequest, "Jalur tidak valid.")
		return
	}
	roots := m.browseVolumes()
	srcPath, hasSrc := roots[in.Volume]
	dstPath, hasDst := roots[in.DestVolume]
	name := path.Base(srcRel)
	dstName := browseJoin(dstRel, name)
	if !hasSrc || !hasDst || m.browseLocked(in.Volume, srcRel) || m.browseLocked(in.DestVolume, dstName) {
		fail(w, http.StatusForbidden, "Operasi tidak diizinkan.")
		return
	}
	if in.Volume == in.DestVolume && srcRel == dstName {
		fail(w, http.StatusBadRequest, "Sumber dan tujuan sama.")
		return
	}
	srcRoot, e := os.OpenRoot(srcPath)
	if e != nil {
		fail(w, http.StatusServiceUnavailable, "Volume tidak tersedia.")
		return
	}
	defer srcRoot.Close()
	dstRoot, e := os.OpenRoot(dstPath)
	if e != nil {
		fail(w, http.StatusServiceUnavailable, "Volume tidak tersedia.")
		return
	}
	defer dstRoot.Close()
	if info, e := dstRoot.Stat(dstRel); e != nil || !info.IsDir() {
		fail(w, http.StatusBadRequest, "Folder tujuan tidak valid.")
		return
	}
	if info, e := srcRoot.Stat(srcRel); e != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
		fail(w, http.StatusBadRequest, "Sumber tidak valid.")
		return
	}
	if _, e := dstRoot.Stat(dstName); e == nil {
		fail(w, http.StatusConflict, "Nama sudah ada di folder tujuan.")
		return
	}
	budget := 10000
	if e := browseCopyTree(m, in.Volume, srcRoot, srcRel, dstRoot, dstName, &budget); e != nil {
		budget := 10000
		browseRemoveTree(dstRoot, dstName, &budget)
		if os.IsExist(e) {
			fail(w, http.StatusConflict, "Nama sudah ada di folder tujuan.")
		} else {
			fail(w, http.StatusBadRequest, "Operasi gagal. Periksa tujuan, perlindungan, dan ruang kosong.")
		}
		return
	}
	if move {
		budget := 10000
		if e := browseRemoveTree(srcRoot, srcRel, &budget); e != nil {
			fail(w, http.StatusInternalServerError, "Berkas tersalin, tetapi sumber gagal dihapus.")
			return
		}
	}
	send(w, obj{"name": name})
}
