package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQucloudStoragePath116(t *testing.T) {
	dir := "/HOME/qucloud"
	if got := (installRequest{}).qucloudStoragePath(dir); got != dir+"/storage" {
		t.Fatal("default", got)
	}
	if got := (installRequest{StoragePath: " /data/qucloud/storage/ "}).qucloudStoragePath(dir); got != "/data/qucloud/storage" {
		t.Fatal("custom", got)
	}
	for _, bad := range []string{"data/qucloud", "/", "/etc/qucloud", "/usr/local/qucloud", "/proc/qucloud"} {
		if validStoragePath(bad) {
			t.Fatal("should reject", bad)
		}
	}
	if !validStoragePath("") || !validStoragePath("/data/qucloud/storage") {
		t.Fatal("should accept empty and /data path")
	}
	root := t.TempDir()
	target := filepath.Join(root, "data", "qucloud", "storage")
	if !ensureStoragePath(target) {
		t.Fatal("ensure")
	}
	for _, sub := range []string{"", "objects", ".uploads"} {
		if st, e := os.Stat(filepath.Join(target, sub)); e != nil || !st.IsDir() {
			t.Fatal("missing", sub, e)
		}
	}
	if !ensureStoragePath(target) {
		t.Fatal("ensure idempotent")
	}
	file := filepath.Join(root, "berkas")
	os.WriteFile(file, []byte("x"), 0600)
	if validStoragePath(file) || ensureStoragePath(file) {
		t.Fatal("file path should fail")
	}
	src := filepath.Join(root, "lama", "storage")
	os.MkdirAll(filepath.Join(src, "objects"), 0700)
	os.WriteFile(filepath.Join(src, "objects", "isi.txt"), []byte("data"), 0600)
	dst := filepath.Join(root, "baru", "qucloud", "storage")
	if !moveStorageTree(src, dst) {
		t.Fatal("move")
	}
	b, e := os.ReadFile(filepath.Join(dst, "objects", "isi.txt"))
	if e != nil || string(b) != "data" {
		t.Fatal("moved content", e)
	}
	env := strings.Join(qucloudTargetEnv("/tidak/ada/qucloud", dir, "/data/qucloud/storage", installRequest{Port: 18082, StoragePath: "/data/qucloud/storage"}), "\n")
	if !strings.Contains(env, "STORAGE_LOCAL_DIR=/data/qucloud/storage") {
		t.Fatal("env storage", env)
	}
}
