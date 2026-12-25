package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func swapNAS63(t *testing.T, probe func(volumeSpec) error, delays []time.Duration) {
	t.Helper()
	oldProbe, oldDelays := nasAuthProbe, nasRetryDelays
	if probe != nil {
		nasAuthProbe = probe
	}
	if delays != nil {
		nasRetryDelays = delays
	}
	t.Cleanup(func() { nasAuthProbe, nasRetryDelays = oldProbe, oldDelays })
}

func TestNASAuthFault63(t *testing.T) {
	for _, c := range []struct {
		err         error
		auth, retry bool
	}{
		{unix.EACCES, true, true},
		{fmt.Errorf("baca penanda: %w", unix.ESTALE), true, true},
		{unix.EKEYEXPIRED, true, true},
		{unix.EKEYREVOKED, true, true},
		{unix.EPERM, true, false},
		{unix.ENOSPC, false, false},
		{unix.EIO, false, false},
		{unix.ENOENT, false, false},
		{nil, false, false},
	} {
		if nasAuthFault(c.err) != c.auth || nasRetryFault(c.err) != c.retry {
			t.Fatal(c.err, nasAuthFault(c.err), nasRetryFault(c.err))
		}
	}
	if nasAuthProbe(volumeSpec{Kind: "Lokal", Root: "/tidak-ada-63"}) != nil {
		t.Fatal("volume lokal diperiksa sebagai NAS")
	}
	if !errors.Is(nasAuthProbe(volumeSpec{Kind: "NFS", Root: "/tidak-ada-63"}), unix.ENOENT) {
		t.Fatal("probe NFS tidak meneruskan galat penanda")
	}
}

func TestNASRetry63(t *testing.T) {
	swapNAS63(t, nil, []time.Duration{time.Millisecond, time.Millisecond})
	dir := t.TempDir()
	src, dst := dir+"/src63", dir+"/dst63"
	if os.WriteFile(src, []byte("baik63"), 0600) != nil {
		t.Fatal("sumber")
	}
	attempts := 0
	ok := retryNASAuth(nil, func() (bool, error) {
		attempts++
		if attempts < 3 {
			return false, fmt.Errorf("autentikasi: %w", unix.EACCES)
		}
		return publishCopyOnce(src, dst, nil, "")
	})
	data, e := os.ReadFile(dst)
	if !ok || attempts != 3 || e != nil || string(data) != "baik63" {
		t.Fatal("retry sesudah autentikasi pulih", ok, attempts, e)
	}
	attempts = 0
	ok = retryNASAuth(nil, func() (bool, error) {
		attempts++
		return false, unix.ESTALE
	})
	data, e = os.ReadFile(dst)
	if ok || attempts != len(nasRetryDelays)+1 || e != nil || string(data) != "baik63" {
		t.Fatal("retry permanen tidak terbatas atau versi baik berubah", ok, attempts, e)
	}
	if parts, _ := filepath.Glob(dir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
	for _, fault := range []error{unix.ENOSPC, unix.EPERM, nil} {
		attempts = 0
		if retryNASAuth(nil, func() (bool, error) { attempts++; return false, fault }) || attempts != 1 {
			t.Fatal("galat non-autentikasi diulang", fault, attempts)
		}
	}
	job := &backupTask{}
	job.stop.Store(1)
	attempts = 0
	if retryNASAuth(job, func() (bool, error) { attempts++; return false, unix.EACCES }) || attempts != 1 {
		t.Fatal("pekerjaan batal diulang", attempts)
	}
	if os.WriteFile(dst, []byte("rusak63"), 0600) != nil || publishCopyExpected(src, dst, nil, digest(src)) {
		t.Fatal("salinan rusak ditimpa")
	}
	data, _ = os.ReadFile(dst)
	if string(data) != "rusak63" {
		t.Fatal("salinan rusak berubah", data)
	}
}

func nasSetup63(t *testing.T, kind string) (*module, string, string, target, string) {
	t.Helper()
	home, state, vol := t.TempDir(), t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	x, nasDir := external62(t, m, state, vol)
	var spec volumeSpec
	if !readJSON(state+"/drive-disk62", &spec) {
		t.Fatal("spesifikasi volume")
	}
	spec.Kind = kind
	if atomicWrite(state+"/drive-disk62", spec) != nil {
		t.Fatal("jenis volume")
	}
	return m, state, vol, x, nasDir
}

func volumeRow63(t *testing.T, m *module, id string) obj {
	t.Helper()
	for _, row := range m.volumes() {
		if row["id"] == id {
			return row
		}
	}
	t.Fatal("volume tidak ditemukan", id)
	return nil
}

func TestNASVolumeStatus63(t *testing.T) {
	m, _, vol, _, _ := nasSetup63(t, "NFS")
	marker := vol + "/HomeLabsBackup/.volume"
	if atomicWrite(marker, "salah63") != nil {
		t.Fatal("penanda rusak")
	}
	swapNAS63(t, func(volumeSpec) error { return fmt.Errorf("penanda: %w", unix.EACCES) }, nil)
	row := volumeRow63(t, m, "disk62")
	if row["status"] != nasAuthStatus || row["ready"] != false || row["kind"] != "NFS" {
		t.Fatal("status autentikasi NAS tidak jelas", row)
	}
	nasAuthProbe = func(volumeSpec) error { return unix.EIO }
	if row = volumeRow63(t, m, "disk62"); row["status"] != "Perlu pemeriksaan" || row["ready"] != false {
		t.Fatal("galat lain disamakan dengan autentikasi", row)
	}
	nasAuthProbe = func(v volumeSpec) error {
		if v.Kind != "NFS" && v.Kind != "SMB" {
			return nil
		}
		return unix.ENOENT
	}
	if os.Remove(marker) != nil {
		t.Fatal("hapus penanda")
	}
	if row = volumeRow63(t, m, "disk62"); row["status"] != "Menunggu penyimpanan" {
		t.Fatal("penanda hilang bukan menunggu penyimpanan", row)
	}
}

func recoverNASOnProbe(t *testing.T, marker string, probes *atomic.Int32) {
	t.Helper()
	swapNAS63(t, func(volumeSpec) error {
		if probes.Add(1) == 1 {
			if err := atomicWrite(marker, "unique62"); err != nil {
				t.Errorf("pemulihan penanda: %v", err)
			}
		}
		return unix.EACCES
	}, []time.Duration{40 * time.Millisecond, 40 * time.Millisecond})
}

func TestNASCopyTargetReauth63(t *testing.T) {
	m, _, vol, x, nasDir := nasSetup63(t, "SMB")
	src, sum := sqliteBackup62(t, m, "salinan63")
	marker := vol + "/HomeLabsBackup/.volume"
	if atomicWrite(marker, "salah63") != nil {
		t.Fatal("penanda rusak")
	}
	var probes atomic.Int32
	recoverNASOnProbe(t, marker, &probes)
	if !m.copyTarget(x, "salinan63", "catatan62", src) || digest(nasDir+"/salinan63.db") != sum || len(m.missingCopies("salinan63")) != 0 {
		t.Fatal("replikasi sesudah autentikasi pulih gagal", probes.Load())
	}
	if probes.Load() < 1 {
		t.Fatal("probe autentikasi tidak dipakai")
	}
}

func TestNASCopyTargetAuthPermanent63(t *testing.T) {
	m, _, vol, x, nasDir := nasSetup63(t, "NFS")
	src, sum := sqliteBackup62(t, m, "salinan63")
	dst := nasDir + "/salinan63.db"
	if !publishCopy(src, dst) {
		t.Fatal("versi baik awal")
	}
	if atomicWrite(vol+"/HomeLabsBackup/.volume", "salah63") != nil {
		t.Fatal("penanda rusak")
	}
	var probes atomic.Int32
	swapNAS63(t, func(volumeSpec) error { probes.Add(1); return unix.ESTALE }, []time.Duration{time.Millisecond, time.Millisecond})
	if m.copyTarget(x, "salinan63", "catatan62", src) || digest(dst) != sum {
		t.Fatal("autentikasi permanen diterbitkan atau versi baik berubah")
	}
	if probes.Load() != 2 {
		t.Fatal("retry target tidak terbatas", probes.Load())
	}
	if parts, _ := filepath.Glob(nasDir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
	probes.Store(0)
	nasAuthProbe = func(volumeSpec) error { probes.Add(1); return unix.ENOSPC }
	if m.copyTarget(x, "salinan63", "catatan62", src) || probes.Load() != 1 || digest(dst) != sum {
		t.Fatal("galat non-autentikasi diulang", probes.Load())
	}
}

func TestSharedStorageCache63(t *testing.T) {
	now := time.Unix(63, 0)
	calls := 0
	cache := &sharedStorageCache{ttl: 5 * time.Second, now: func() time.Time { return now }, compute: func(base any) obj {
		calls++
		return obj{"calls": calls, "base": base}
	}}
	base := obj{"drives": "awal63"}
	first := cache.get(obj{"seq": uint64(1), "storage": base})
	for seq := uint64(2); seq <= 5; seq++ {
		now = now.Add(time.Second)
		got := cache.get(obj{"seq": seq, "storage": base})
		if calls != 1 || reflect.ValueOf(got).Pointer() != reflect.ValueOf(first).Pointer() {
			t.Fatal("sharedStorage dihitung ulang dalam TTL", seq, calls)
		}
	}
	now = now.Add(time.Second)
	if got := cache.get(obj{"seq": uint64(6), "storage": base}); calls != 2 || got["calls"] != 2 {
		t.Fatal("sharedStorage tidak diperbarui sesudah TTL", calls)
	}
	next := obj{"drives": "baru63"}
	if got := cache.get(obj{"seq": uint64(7), "storage": next}); calls != 3 || reflect.ValueOf(got["base"]).Pointer() != reflect.ValueOf(next).Pointer() {
		t.Fatal("base storage baru tidak menginvalidasi cache", calls)
	}
	if cache.get(obj{"seq": uint64(8), "storage": next}); calls != 3 {
		t.Fatal("base sama dihitung ulang", calls)
	}
	if cache.get(obj{"seq": uint64(9)}); calls != 4 {
		t.Fatal("base hilang tidak menginvalidasi cache", calls)
	}
	if cache.get(obj{"seq": uint64(10)}); calls != 4 {
		t.Fatal("base kosong dihitung ulang dalam TTL", calls)
	}
	var concurrent atomic.Int32
	shared := &sharedStorageCache{ttl: time.Minute, now: time.Now, compute: func(any) obj {
		concurrent.Add(1)
		return obj{"ready": true}
	}}
	results := make([]obj, 50)
	var wait sync.WaitGroup
	for i := range results {
		wait.Add(1)
		go func() {
			defer wait.Done()
			results[i] = shared.get(obj{"seq": uint64(i), "storage": base})
		}()
	}
	wait.Wait()
	if concurrent.Load() != 1 {
		t.Fatal("tab konkuren menghitung sharedStorage berulang", concurrent.Load())
	}
	for _, result := range results {
		if reflect.ValueOf(result).Pointer() != reflect.ValueOf(results[0]).Pointer() {
			t.Fatal("tab konkuren tidak berbagi sharedStorage")
		}
	}
}
