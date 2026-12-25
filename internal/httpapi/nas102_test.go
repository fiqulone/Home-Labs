package httpapi

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestNASRealMount102(t *testing.T) {
	dir := os.Getenv("HL102_NAS_NFS3")
	if dir == "" {
		t.Skip("HL102_NAS_NFS3 tidak diset")
	}
	if got := medium(dir); got != "NFS" {
		t.Fatal("medium", got)
	}
	local := t.TempDir()
	src := local + "/input.db"
	data := bytes.Repeat([]byte("nas-nyata-102"), 1<<15)
	if os.WriteFile(src, data, 0600) != nil {
		t.Fatal("sumber")
	}
	dst := dir + "/panel102.db"
	os.Remove(dst)
	if !publishCopy(src, dst) || digest(dst) != digest(src) {
		t.Fatal("publish pertama")
	}
	if !publishCopy(src, dst) || digest(dst) != digest(src) {
		t.Fatal("publish adopsi")
	}
	other := dir + "/panel102-lain.db"
	os.Remove(other)
	if !publishCopy(src, other) || digest(other) != digest(src) {
		t.Fatal("publish kedua")
	}
	parts, _ := filepath.Glob(dir + "/.part-*")
	if len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
	t.Log("publish utuh", digest(dst))
}

func TestNASRealDetach102(t *testing.T) {
	dir := os.Getenv("HL102_DETACH_DIR")
	if dir == "" {
		t.Skip("HL102_DETACH_DIR tidak diset")
	}
	good := dir + "/good.db"
	goodHash := digest(good)
	if goodHash == "" {
		t.Fatal("versi baik absen")
	}
	local := t.TempDir()
	src := local + "/input.db"
	if os.WriteFile(src, bytes.Repeat([]byte("lepas-102"), 8<<20), 0600) != nil {
		t.Fatal("sumber")
	}
	done := make(chan bool, 1)
	go func() { done <- publishCopyJob(src, dir+"/result.db", &backupTask{}) }()
	copied := func() int64 {
		parts, _ := filepath.Glob(dir + "/.part-*")
		var size int64
		for _, part := range parts {
			if info, e := os.Stat(part); e == nil {
				size += info.Size()
			}
		}
		return size
	}
	deadline := time.Now().Add(30 * time.Second)
	for copied() < 1<<20 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if copied() < 1<<20 {
		t.Fatal("salin tidak berjalan", copied())
	}
	select {
	case ok := <-done:
		t.Fatal("salin selesai sebelum mount lepas", ok)
	default:
	}
	if e := unix.Unmount(dir, unix.MNT_DETACH); e != nil {
		t.Fatal("lepas mount", e)
	}
	select {
	case ok := <-done:
		if ok {
			t.Fatal("publikasi diterima sesudah mount lepas")
		}
	case <-time.After(60 * time.Second):
		t.Fatal("publikasi tidak berhenti sesudah mount lepas")
	}
	if _, e := os.Lstat(dir + "/result.db"); !os.IsNotExist(e) {
		t.Fatal("folder bawah dikotori", e)
	}
	t.Log("lepas tengah salin ditolak, hash baik", goodHash)
}
