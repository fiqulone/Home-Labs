package httpapi

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestNASMountDetachMidCopy99(t *testing.T) {
	backing, root, local := t.TempDir(), t.TempDir(), t.TempDir()
	good := bytes.Repeat([]byte("versi-baik-99"), 4096)
	if os.WriteFile(backing+"/data.db", good, 0600) != nil {
		t.Fatal("versi baik")
	}
	goodHash := digest(backing + "/data.db")
	src := local + "/input.db"
	if os.WriteFile(src, bytes.Repeat([]byte("baru-99"), 4<<20), 0600) != nil {
		t.Fatal("sumber")
	}
	if unix.Mount(backing, root, "", unix.MS_BIND, "") != nil {
		t.Skip("bind mount tidak tersedia")
	}
	mounted := true
	defer func() {
		if mounted {
			unix.Unmount(root, unix.MNT_DETACH)
		}
	}()
	done := make(chan bool, 1)
	go func() { done <- publishCopyJob(src, root+"/result.db", &backupTask{}) }()
	copied := func() int64 {
		parts, _ := filepath.Glob(backing + "/.part-*")
		var size int64
		for _, part := range parts {
			if info, e := os.Stat(part); e == nil {
				size += info.Size()
			}
		}
		return size
	}
	deadline := time.Now().Add(10 * time.Second)
	for copied() < 1<<20 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if copied() < 1<<20 {
		t.Fatal("salin tidak berjalan", copied())
	}
	if unix.Unmount(root, unix.MNT_DETACH) != nil {
		t.Fatal("lepas mount")
	}
	mounted = false
	select {
	case ok := <-done:
		if ok {
			t.Fatal("publikasi diterima sesudah mount lepas")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("publikasi tidak berhenti sesudah mount lepas")
	}
	if _, e := os.Lstat(root + "/result.db"); !os.IsNotExist(e) {
		t.Fatal("folder bawah dikotori", e)
	}
	if digest(backing+"/data.db") != goodHash {
		t.Fatal("versi baik berubah sesudah mount lepas")
	}
	if _, e := os.Lstat(backing + "/result.db"); !os.IsNotExist(e) {
		t.Fatal("hasil parsial terpublikasi", e)
	}
	if unix.Mount(backing, root, "", unix.MS_BIND, "") != nil {
		t.Fatal("pasang ulang")
	}
	mounted = true
	if digest(root+"/data.db") != goodHash {
		t.Fatal("versi baik tidak utuh sesudah pasang ulang")
	}
	if !publishCopyJob(src, root+"/result.db", &backupTask{}) || digest(root+"/result.db") != digest(src) {
		t.Fatal("ulang salin sesudah mount kembali")
	}
	parts, _ := filepath.Glob(backing + "/.part-*")
	t.Log("residu part sesudah lepas mount", parts)
}

func TestNASReadOnlyReauth99(t *testing.T) {
	root, local := t.TempDir(), t.TempDir()
	if unix.Mount("tmpfs", root, "tmpfs", 0, "size=33554432,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(root, unix.MNT_DETACH)
	good := []byte("versi-baik-ro-99")
	if os.WriteFile(root+"/data.db", good, 0600) != nil {
		t.Fatal("versi baik")
	}
	src := local + "/input.db"
	if os.WriteFile(src, []byte("versi-baru-ro-99"), 0600) != nil {
		t.Fatal("sumber")
	}
	if unix.Mount("", root, "", unix.MS_REMOUNT|unix.MS_RDONLY, "") != nil {
		t.Fatal("remount ro")
	}
	if publishCopy(src, root+"/result.db") {
		t.Fatal("publikasi diterima pada NAS hanya baca")
	}
	if data, e := os.ReadFile(root + "/data.db"); e != nil || !bytes.Equal(data, good) {
		t.Fatal("versi baik berubah pada NAS hanya baca", e)
	}
	if unix.Mount("", root, "", unix.MS_REMOUNT, "") != nil {
		t.Fatal("remount rw")
	}
	if !publishCopy(src, root+"/result.db") || digest(root+"/result.db") != digest(src) {
		t.Fatal("ulang salin sesudah akses pulih")
	}
}
