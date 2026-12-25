package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestFilebrowser135(t *testing.T) {
	dir := t.TempDir()
	if os.MkdirAll(dir+"/data/app", 0700) != nil || os.MkdirAll(dir+"/data/app-1", 0700) != nil {
		t.Fatal("folder data")
	}
	if !prepareFilebrowser("filebrowserquantum", dir) {
		t.Fatal("config dibuat")
	}
	for _, path := range []string{dir + "/data/app", dir + "/data/app-1"} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0777 {
			t.Fatal("folder data terbuka untuk uid container", path, info.Mode())
		}
	}
	info, err := os.Stat(dir + "/data/app/config.yaml")
	if err != nil || info.Mode().Perm() != 0644 {
		t.Fatal("config terbaca container")
	}
	if !grantedData("filebrowserquantum", true, dir) {
		t.Fatal("grant ACL tidak menghalangi folder terbuka")
	}
	output := "app-1  | 2026/12/25 14:46:26 [ERROR] unable to load config, waiting 5 seconds before exiting...\napp-1  | 2026/12/25 14:46:31 [FATAL] error unmarshaling YAML data: unknown field \"port\" secret123456\n"
	problem := composeProblem(output, "secret123456")
	if !strings.Contains(problem, "[FATAL]") || !strings.Contains(problem, "unknown field") || strings.Contains(problem, "secret123456") {
		t.Fatal("sebab asli tampil tanpa rahasia", problem)
	}
	if composeProblem("", "") != "Layanan belum siap. Periksa log dan volume sebelum memasang ulang." {
		t.Fatal("pesan bawaan tanpa log")
	}
}
