package httpapi

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestNASRealMount101(t *testing.T) {
	for _, spec := range []struct{ env, kind string }{{"HL101_NAS_NFS", "NFS"}, {"HL101_NAS_SMB", "SMB"}} {
		dir := os.Getenv(spec.env)
		if dir == "" {
			continue
		}
		if got := medium(dir); got != spec.kind {
			t.Fatal(spec.env, "medium", got)
		}
		local := t.TempDir()
		src := local + "/input.db"
		data := bytes.Repeat([]byte("nas-nyata-101"), 1<<15)
		if os.WriteFile(src, data, 0600) != nil {
			t.Fatal(spec.env, "sumber")
		}
		dst := dir + "/panel101.db"
		os.Remove(dst)
		if !publishCopy(src, dst) || digest(dst) != digest(src) {
			t.Fatal(spec.env, "publish pertama")
		}
		if !publishCopy(src, dst) || digest(dst) != digest(src) {
			t.Fatal(spec.env, "publish adopsi")
		}
		other := dir + "/panel101-lain.db"
		os.Remove(other)
		if !publishCopy(src, other) || digest(other) != digest(src) {
			t.Fatal(spec.env, "publish kedua")
		}
		parts, _ := filepath.Glob(dir + "/.part-*")
		if len(parts) != 0 {
			t.Fatal(spec.env, "residu part", parts)
		}
		t.Log(spec.env, "publish utuh", digest(dst))
	}
	if os.Getenv("HL101_NAS_NFS") == "" && os.Getenv("HL101_NAS_SMB") == "" {
		t.Skip("HL101_NAS_NFS/HL101_NAS_SMB tidak diset")
	}
}

func TestNASRealDetach101(t *testing.T) {
	dir := os.Getenv("HL101_DETACH_DIR")
	if dir == "" {
		t.Skip("HL101_DETACH_DIR tidak diset")
	}
	good := dir + "/good.db"
	goodHash := digest(good)
	if goodHash == "" {
		t.Fatal("versi baik absen")
	}
	local := t.TempDir()
	src := local + "/input.db"
	if os.WriteFile(src, bytes.Repeat([]byte("lepas-101"), 12<<20), 0600) != nil {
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
