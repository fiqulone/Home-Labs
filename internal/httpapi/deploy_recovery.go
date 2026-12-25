package httpapi

import (
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
)

func (m *module) draftProof(job, id, dir string) string {
	if !safeName.MatchString(id) || !safeName.MatchString(job) || !m.ready() || identity(dir).Mnt_id != identity(m.home).Mnt_id {
		return ""
	}
	volume, tree, manifest := stamp(m.home), treeStamp(dir, true), digest(dir+"/compose.yaml")
	if volume == "" || tree == "" || manifest == "" {
		return ""
	}
	return fingerprint([]string{job, id, volume, tree, manifest})
}

func (m *module) reconcileDeployment(name string, row obj) {
	id, _ := row["app"].(string)
	job, ok := strings.CutPrefix(name, "job-")
	if !ok || !safeName.MatchString(job) || !safeName.MatchString(id) || row["kind"] != "deployment" || !m.ready() {
		return
	}
	row["retry"] = false
	meta := m.dir + "/installed-" + id
	var saved struct{ Job string }
	if readJSON(meta, &saved) && saved.Job == job && m.owned(id) {
		row["state"] = "ready"
		row["completed"] = row["total"]
		row["phase"] = "Instalasi tercatat sebelum interupsi. Periksa status layanan."
		return
	}
	row["phase"] = "Pemasangan terputus. Periksa folder dan layanan sebelum mencoba lagi."
	proof, _ := row["draft"].(string)
	if row["cancelable"] != true || proof == "" || dbFolders[id] != "" || id == "backup" || id == "database" || id == "Files" || id == "restore" || m.exchangePending(id) {
		return
	}
	for _, path := range []string{meta, m.dir + "/resume-" + id} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return
		}
	}
	dir := m.appDir(id)
	savedDir := filepath.Join(m.home, ".interrupted-"+job)
	if m.draftProof(job, id, dir) == proof {
		if unix.Renameat2(unix.AT_FDCWD, dir, unix.AT_FDCWD, savedDir, unix.RENAME_NOREPLACE) != nil {
			return
		}
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) || m.draftProof(job, id, savedDir) != proof || syncDir(m.home) != nil {
		return
	}
	row["retry"] = true
	row["phase"] = "Terputus sebelum layanan dimulai. Draf disimpan di " + filepath.Base(savedDir) + ". Validasi ulang untuk memasang."
}
