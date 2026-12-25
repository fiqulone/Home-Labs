package httpapi

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
)

func savedPreferences(path string) (preferences, bool) {
	p := preferences{BackupRetention: 7}
	reader, e := zip.OpenReader(path)
	if e != nil {
		return p, false
	}
	defer reader.Close()
	found := false
	for _, entry := range reader.File {
		if entry.Name != "preferences" {
			continue
		}
		if found || entry.UncompressedSize64 > 65536 {
			return p, false
		}
		f, e := entry.Open()
		if e != nil {
			return p, false
		}
		data, e := io.ReadAll(io.LimitReader(f, 65537))
		f.Close()
		if e != nil || len(data) > 65536 || json.Unmarshal(data, &p) != nil {
			return p, false
		}
		if p.Theme == "light" {
			p.Theme = "night"
		}
		if !p.valid() {
			return p, false
		}
		found = true
	}
	return p, found
}
func (m *module) restorePreferences(path string, b bundle, name string, previous string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.operation("Pulihkan preferensi", b.ID, func() bool {
		p, ok := savedPreferences(path)
		current := m.dir + "/preferences"
		saved := m.dir + "/preferences-before-" + name
		if !ok || p.Timeout != prefs(m.dir).Timeout || digest(path) != b.Hash || !m.ready() || digest(current) != previous {
			return false
		}
		if previous != "" {
			if !regular(current) || os.Link(current, saved) != nil || syncDir(m.dir) != nil || digest(saved) != previous {
				return false
			}
		} else if _, err := os.Lstat(current); !os.IsNotExist(err) {
			return false
		}
		return digest(current) == previous && m.ready() && atomicWrite(current, p) == nil
	})
}
