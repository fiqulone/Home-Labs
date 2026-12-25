package httpapi

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPackCapacityReserve85(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	mount61b(t, home, "4194304")
	if Init(state) != nil || Register(state, home) != nil || os.Mkdir(home+"/Files", 0700) != nil {
		t.Fatal("volume")
	}
	for i := 0; i < 8000; i++ {
		name := fmt.Sprintf("%s/Files/%04d-%s", home, i, strings.Repeat("a", 180))
		if os.WriteFile(name, nil, 0600) != nil {
			t.Fatal("berkas kosong", i)
		}
	}
	var before unix.Statfs_t
	if unix.Statfs(home, &before) != nil {
		t.Fatal("statfs awal")
	}
	available := before.Bavail * uint64(before.Bsize)
	if available <= 1<<20 {
		t.Skipf("ruang awal sudah di bawah cadangan: %d", available)
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	b, _, ok := m.pack("files:all", "")
	if ok {
		var after unix.Statfs_t
		unix.Statfs(home, &after)
		t.Fatalf("pack lolos melewati cadangan kapasitas: zip=%d tersedia-awal=%d tersedia-akhir=%d", b.Size, available, after.Bavail*uint64(after.Bsize))
	}
	entries, e := os.ReadDir(home + "/backup/files")
	if e == nil && len(entries) != 0 {
		t.Fatal("residu pack gagal", entries)
	}
	if len(m.bundles()) != 0 {
		t.Fatal("metadata bundle residu", m.bundles())
	}
	var after unix.Statfs_t
	if unix.Statfs(home, &after) != nil || after.Bavail*uint64(after.Bsize) <= 1<<20 {
		t.Fatal("cadangan kapasitas tidak utuh sesudah pack gagal")
	}
	for i := 0; i < 4000; i++ {
		name := fmt.Sprintf("%s/Files/%04d-%s", home, i, strings.Repeat("a", 180))
		if os.Remove(name) != nil {
			t.Fatal("kurangi berkas", i)
		}
	}
	b, _, ok = m.pack("files:all", "")
	if !ok || digest(m.bundlePath(b, "")) != b.Hash || !unpack(m.bundlePath(b, ""), "") {
		t.Fatal("pack yang muat ditolak", b)
	}
}
