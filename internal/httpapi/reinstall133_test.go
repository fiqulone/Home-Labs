package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVaultwardenPassword133(t *testing.T) {
	m := &module{auth: &auth{dir: t.TempDir()}}
	pins, ok := m.locks("vaultwarden")
	if !ok {
		t.Fatal("lock vaultwarden")
	}
	in := installRequest{AppID: "vaultwarden", Port: 19033, InitialPassword: "kata-sandi-admin-133"}
	if _, ok := in.expand("vaultwarden", pins, true); !ok {
		t.Fatal("expand vaultwarden dengan kata sandi awal")
	}
	env := in.services["app"].(obj)["environment"].(map[string]string)
	if env["ADMIN_TOKEN"] != "kata-sandi-admin-133" {
		t.Fatal("ADMIN_TOKEN harus kata sandi yang diisi pengguna, bukan acak", env["ADMIN_TOKEN"])
	}
	for _, id := range []string{"paperlessngx", "filebrowserquantum", "vaultwarden"} {
		if !initialPasswordApp(id) {
			t.Fatal("aplikasi kata sandi awal", id)
		}
	}
}

func TestReinstallAfterFailed133(t *testing.T) {
	home := t.TempDir()
	state := t.TempDir()
	m := &module{auth: &auth{dir: state}, home: home}
	dir := m.appDir("vaultwarden")
	if os.MkdirAll(dir+"/data", 0700) != nil || os.WriteFile(dir+"/compose.yaml", []byte("services: {}\n"), 0600) != nil || os.WriteFile(dir+"/data/db.sqlite3", []byte("data-lama"), 0600) != nil {
		t.Fatal("siapkan folder sisa gagal")
	}
	if !m.reclaimLeftover("vaultwarden", dir, true) {
		t.Fatal("folder sisa gagal harus bisa dipakai memasang ulang")
	}
	if _, e := os.Lstat(dir); !os.IsNotExist(e) {
		t.Fatal("folder instalasi harus bebas sesudah sisa dipindah")
	}
	entries, _ := os.ReadDir(home)
	kept := ""
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "vaultwarden.gagal-") {
			kept = filepath.Join(home, entry.Name())
		}
	}
	b, e := os.ReadFile(kept + "/data/db.sqlite3")
	if kept == "" || e != nil || string(b) != "data-lama" {
		t.Fatal("data sisa gagal harus tetap utuh di folder .gagal", kept, e)
	}
	if os.MkdirAll(dir, 0700) != nil || atomicWrite(state+"/installed-vaultwarden", obj{"id": "vaultwarden"}) != nil {
		t.Fatal("siapkan instalasi aktif")
	}
	if m.reclaimLeftover("vaultwarden", dir, true) {
		t.Fatal("instalasi aktif tidak boleh dipindah")
	}
	os.Remove(state + "/installed-vaultwarden")
	if atomicWrite(state+"/job-uji133", obj{"app": "vaultwarden", "state": "running"}) != nil {
		t.Fatal("siapkan job berjalan")
	}
	if m.reclaimLeftover("vaultwarden", dir, true) {
		t.Fatal("pemasangan yang sedang berjalan tidak boleh dipindah")
	}
}
