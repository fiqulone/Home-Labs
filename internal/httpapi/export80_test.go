package httpapi

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestExportOrphan80(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("register")
	}
	a := auth{dir: dir}
	m := a.modules(http.NewServeMux(), "localhost", home)
	write := func(name, data string) {
		t.Helper()
		if os.WriteFile(dir+"/"+name, []byte(data), 0600) != nil {
			t.Fatal(name)
		}
	}
	write("export-orphan80", "dump tanpa metadata")
	write("export-corrupt80", "dump metadata rusak")
	write("export-corrupt80.json", "{rusak")
	write("export-metaonly80.json", "{rusak")
	write("export-valid80", "dump masih berlaku")
	if atomicWrite(dir+"/export-valid80.json", obj{"until": time.Now().Add(10 * time.Minute).Unix()}) != nil {
		t.Fatal("metadata valid")
	}
	outside := t.TempDir() + "/outside"
	if os.WriteFile(outside, []byte("di luar"), 0600) != nil || os.Symlink(outside, dir+"/export-link80") != nil {
		t.Fatal("symlink")
	}
	if os.Mkdir(dir+"/export-dir80", 0700) != nil {
		t.Fatal("folder")
	}
	write("export-a.b", "nama tidak aman")
	m.reconcile()
	for _, name := range []string{"export-orphan80", "export-corrupt80", "export-corrupt80.json", "export-metaonly80.json"} {
		if _, e := os.Lstat(dir + "/" + name); !os.IsNotExist(e) {
			t.Fatal("ekspor yatim tidak dibersihkan", name, e)
		}
	}
	for _, name := range []string{"export-valid80", "export-valid80.json", "export-link80", "export-dir80", "export-a.b"} {
		if _, e := os.Lstat(dir + "/" + name); e != nil {
			t.Fatal("berkas sah ikut terhapus", name, e)
		}
	}
	if data, e := os.ReadFile(outside); e != nil || string(data) != "di luar" {
		t.Fatal("target symlink berubah", data, e)
	}
}
