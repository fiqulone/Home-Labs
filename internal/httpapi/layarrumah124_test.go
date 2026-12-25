package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLayarStorageTerdeteksi124(t *testing.T) {
	tmp := t.TempDir()
	data := filepath.Join(tmp, "data")
	os.MkdirAll(filepath.Join(data, "Film"), 0755)
	os.WriteFile(filepath.Join(data, "Film", "contoh.mp4"), []byte("video"), 0644)
	mounts := filepath.Join(tmp, "mounts")
	os.WriteFile(mounts, []byte("/dev/sda1 / ext4 rw 0 0\n/dev/sdb1 "+data+" ext4 rw 0 0\n/dev/sdc1 /var/lib/docker ext4 rw 0 0\nproc /proc proc rw 0 0\n"), 0644)
	old := layarMountsFile
	layarMountsFile = mounts
	defer func() { layarMountsFile = old }()
	m := &module{extensions: &extensions{}, auth: &auth{dir: tmp}, home: tmp}
	roots, labels := m.layarVolumes()
	if roots["root"] != "/" || labels["root"] == "" {
		t.Fatalf("root tidak terdeteksi: %v %v", roots, labels)
	}
	var dataID string
	for id, root := range roots {
		if root == data {
			dataID = id
		}
		if root == "/var/lib/docker" || root == "/proc" {
			t.Fatalf("storage sistem ikut: %s", root)
		}
	}
	if dataID == "" {
		t.Fatalf("storage data tidak terdeteksi: %v", roots)
	}
	entries, _ := m.layarRead("", ".", false)
	found := false
	for _, e := range entries {
		if e.Path == "/@files/"+dataID {
			found = true
		}
	}
	if !found {
		t.Fatalf("daftar storage tidak memuat data: %+v", entries)
	}
	entries, _ = m.layarRead(dataID, "Film", false)
	if len(entries) != 1 || entries[0].Name != "contoh.mp4" {
		t.Fatalf("video tidak ditemukan: %+v", entries)
	}
	_, file := m.layarRead(dataID, "Film/contoh.mp4", true)
	if file == nil {
		t.Fatal("video tidak bisa dibuka")
	}
	file.Close()
	if entries, _ := m.layarRead("root", "etc", false); entries != nil {
		t.Fatal("folder sistem root terbuka")
	}
	admin, _ := layarSource.ReadFile("layarrumah/frontend/src/Admin.tsx")
	if !strings.Contains(string(admin), "File Manager") || !strings.Contains(string(admin), "Pilih storage") {
		t.Fatal("tampilan File Manager hilang")
	}
	if _, err := layarSource.ReadFile("layarrumah/backend/source.go.txt"); err != nil {
		t.Fatal("backend File Manager hilang")
	}
	modules, _ := os.ReadFile("../../web/src/Modules.vue")
	if !strings.Contains(string(modules), "x.installed") || !strings.Contains(string(modules), "<VisitProject :project=\"x.id\" />") {
		t.Fatal("Visit kartu aplikasi terpasang hilang")
	}
}
