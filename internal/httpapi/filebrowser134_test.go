package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestFilebrowserConfig134(t *testing.T) {
	dir := t.TempDir()
	if os.MkdirAll(dir+"/data/app", 0700) != nil || os.MkdirAll(dir+"/data/app-1", 0700) != nil {
		t.Fatal("folder data")
	}
	if !prepareFilebrowser("filebrowserquantum", dir) {
		t.Fatal("config dibuat")
	}
	raw, err := os.ReadFile(dir + "/data/app/config.yaml")
	if err != nil || !strings.Contains(string(raw), "sources:") || !strings.Contains(string(raw), "path: /folder") || !strings.Contains(string(raw), "port: 80") {
		t.Fatal("server.sources /folder")
	}
	if os.WriteFile(dir+"/data/app/config.yaml", []byte("milik pengguna\n"), 0644) != nil || !prepareFilebrowser("filebrowserquantum", dir) {
		t.Fatal("config lama dipertahankan")
	}
	raw, _ = os.ReadFile(dir + "/data/app/config.yaml")
	if string(raw) != "milik pengguna\n" {
		t.Fatal("config pengguna tertimpa")
	}
	if connectorPath("filebrowserquantum") != "/health" {
		t.Fatal("readiness /health")
	}
	if !prepareFilebrowser("vaultwarden", dir) {
		t.Fatal("aplikasi lain tidak disentuh")
	}
}
