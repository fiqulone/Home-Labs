package httpapi

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func stripCopies65(t *testing.T, m *module, b bundle) {
	t.Helper()
	b.Copies = map[string]string{}
	if atomicWrite(m.dir+"/bundle-"+b.ID, b) != nil {
		t.Fatal("lepas catatan salinan", b.ID)
	}
}
func readBundle65(t *testing.T, m *module, id string) bundle {
	t.Helper()
	var b bundle
	if !readJSON(m.dir+"/bundle-"+id, &b) || b.ID != id {
		t.Fatal("baca catatan bundle", id)
	}
	return b
}
func noResidue65(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		for _, pattern := range []string{"/.part-*", "/.write-*", "/.check-*"} {
			if left, _ := filepath.Glob(dir + pattern); len(left) != 0 {
				t.Fatal("residu", left)
			}
		}
	}
}
func packFiles65(t *testing.T, m *module, x target, nasDir, name string) bundle {
	t.Helper()
	if os.MkdirAll(m.home+"/Files", 0700) != nil || os.WriteFile(m.home+"/Files/"+name, []byte("baik-"+name), 0600) != nil {
		t.Fatal("sumber", name)
	}
	b, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 || b.Copies[x.ID] != x.Name || digest(nasDir+"/"+b.ID+".zip") != b.Hash {
		t.Fatal("bundle awal", ok, failed, b.Copies)
	}
	return b
}

func TestNASBundlePathRetry65(t *testing.T) {
	m, _, vol, x, nasDir := nasSetup63(t, "SMB")
	b := packFiles65(t, m, x, nasDir, "doc65")
	marker := vol + "/HomeLabsBackup/.volume"
	want := nasDir + "/" + b.ID + ".zip"
	var probes atomic.Int32
	swapNAS63(t, func(volumeSpec) error { probes.Add(1); return unix.EACCES }, []time.Duration{40 * time.Millisecond, 40 * time.Millisecond})
	for _, fault := range []error{unix.EACCES, unix.EPERM, unix.ESTALE, unix.EKEYEXPIRED, unix.EKEYREVOKED} {
		if atomicWrite(marker, "salah65") != nil {
			t.Fatal("penanda rusak", fault)
		}
		probes.Store(0)
		nasAuthProbe = func(volumeSpec) error { probes.Add(1); return fault }
		go func() {
			time.Sleep(10 * time.Millisecond)
			atomicWrite(marker, "unique62")
		}()
		if got := m.bundlePathRetry(b, x.ID); got != want || probes.Load() < 1 || digest(want) != b.Hash {
			t.Fatal("bundlePath sesudah autentikasi pulih", fault, got, probes.Load())
		}
	}
	if atomicWrite(marker, "salah65") != nil {
		t.Fatal("penanda rusak permanen")
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ESTALE }
	nasRetryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	if got := m.bundlePathRetry(b, x.ID); got != "" || probes.Load() != 2 {
		t.Fatal("autentikasi permanen bundlePath tidak terbatas", got, probes.Load())
	}
	if got := m.bundlePath(b, x.ID); got != "" || probes.Load() != 2 {
		t.Fatal("jalur daftar ikut me-retry", got, probes.Load())
	}
	if local := m.bundlePathRetry(b, ""); digest(local) != b.Hash || !unpack(local, "") || probes.Load() != 2 {
		t.Fatal("bundle lokal ikut terganggu", local, probes.Load())
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ENOSPC }
	if got := m.bundlePathRetry(b, x.ID); got != "" || probes.Load() != 1 {
		t.Fatal("galat non-autentikasi bundlePath diulang", got, probes.Load())
	}
	if digest(want) != b.Hash {
		t.Fatal("versi baik salinan berubah")
	}
	noResidue65(t, nasDir, vol+"/HomeLabsBackup")
}

func TestNASReconcileRetry65(t *testing.T) {
	m, _, vol, x, nasDir := nasSetup63(t, "NFS")
	first := packFiles65(t, m, x, nasDir, "satu65")
	marker := vol + "/HomeLabsBackup/.volume"
	stripCopies65(t, m, first)
	if atomicWrite(marker, "salah65") != nil {
		t.Fatal("penanda rusak")
	}
	var probes atomic.Int32
	swapNAS63(t, func(volumeSpec) error { probes.Add(1); return unix.EKEYEXPIRED }, []time.Duration{40 * time.Millisecond, 40 * time.Millisecond})
	go func() {
		time.Sleep(10 * time.Millisecond)
		atomicWrite(marker, "unique62")
	}()
	m.reconcile()
	if got := readBundle65(t, m, first.ID); got.Copies[x.ID] != x.Name || probes.Load() < 1 {
		t.Fatal("adopsi reconcile sesudah autentikasi pulih", got.Copies, probes.Load())
	}
	nasAuthProbe = func(volumeSpec) error { return nil }
	nasRetryDelays = []time.Duration{time.Millisecond, time.Millisecond}
	second := packFiles65(t, m, x, nasDir, "dua65")
	stripCopies65(t, m, first)
	stripCopies65(t, m, second)
	if atomicWrite(marker, "salah65") != nil {
		t.Fatal("penanda rusak permanen")
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ESTALE }
	m.reconcile()
	if readBundle65(t, m, first.ID).Copies[x.ID] != "" || readBundle65(t, m, second.ID).Copies[x.ID] != "" {
		t.Fatal("salinan teradopsi saat autentikasi permanen")
	}
	if probes.Load() != 6 {
		t.Fatal("retry reconcile tidak terbatas atau berlipat per bundle", probes.Load())
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ENOSPC }
	m.reconcile()
	if probes.Load() != 3 || readBundle65(t, m, first.ID).Copies[x.ID] != "" {
		t.Fatal("galat non-autentikasi reconcile diulang", probes.Load())
	}
	if digest(nasDir+"/"+first.ID+".zip") != first.Hash || digest(nasDir+"/"+second.ID+".zip") != second.Hash {
		t.Fatal("versi baik salinan berubah")
	}
	noResidue65(t, nasDir, vol+"/HomeLabsBackup")
	if atomicWrite(marker, "unique62") != nil {
		t.Fatal("penanda pulih")
	}
	nasAuthProbe = func(volumeSpec) error { return nil }
	m.reconcile()
	if readBundle65(t, m, first.ID).Copies[x.ID] != x.Name || readBundle65(t, m, second.ID).Copies[x.ID] != x.Name {
		t.Fatal("adopsi reconcile sesudah pulih penuh")
	}
	if digest(nasDir+"/"+first.ID+".zip") != first.Hash || digest(nasDir+"/"+second.ID+".zip") != second.Hash {
		t.Fatal("versi baik salinan berubah sesudah adopsi")
	}
	noResidue65(t, nasDir, vol+"/HomeLabsBackup")
}
