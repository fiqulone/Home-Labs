package httpapi

import (
	"crypto/rand"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLinkLoss47(t *testing.T) {
	mount := os.Getenv("HL_TEST_EMPTY_NAS")
	address := os.Getenv("HL_TEST_NAS47_ADDR")
	if mount == "" || address == "" {
		t.Skip("Memerlukan VM dan NAS uji pada NIC terpisah")
	}
	kind := medium(mount)
	_, port, e := net.SplitHostPort(address)
	if e != nil || !(kind == "SMB" && port == "445" || kind == "NFS" && port == "2049") {
		t.Fatal("mount atau endpoint")
	}
	available := func() bool {
		conn, e := net.DialTimeout("tcp", address, 2*time.Second)
		if e != nil {
			return false
		}
		conn.Close()
		return true
	}
	if !available() {
		t.Fatal("NAS belum aktif")
	}
	dir, e := os.MkdirTemp(mount, "hl47-")
	if e != nil {
		t.Fatal(e)
	}
	initial := identity(dir)
	defer func() {
		if now := identity(dir); now.Ino == initial.Ino && now.Ino != 0 && now.Mnt_id == initial.Mnt_id {
			os.RemoveAll(dir)
		}
	}()
	local := t.TempDir()
	baseline := local + "/baseline"
	prior := dir + "/verified"
	if os.WriteFile(baseline, []byte("prior47"), 0600) != nil || !publishCopy(baseline, prior) {
		t.Fatal("baseline")
	}
	src, dst := local+"/input", dir+"/result"
	f, e := os.Create(src)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = io.CopyN(f, rand.Reader, 128<<20); e != nil || f.Close() != nil {
		t.Fatal("sumber")
	}
	hash := digest(src)
	if hash == "" {
		t.Fatal("hash")
	}
	done := make(chan bool, 1)
	go func() { done <- publishCopy(src, dst) }()
	interrupted := false
	for end := time.Now().Add(90 * time.Second); time.Now().Before(end); {
		select {
		case <-done:
			t.Fatal("transfer selesai sebelum pemutusan")
		case <-time.After(10 * time.Millisecond):
		}
		paths, _ := filepath.Glob(dir + "/.part-*")
		if len(paths) != 1 {
			continue
		}
		st, e := os.Stat(paths[0])
		if e == nil && st.Size() > 0 && st.Size() < 128<<20 {
			t.Log("HL47-LINK-DOWN")
			for attempt := 0; attempt < 10; attempt++ {
				if !available() {
					interrupted = true
					break
				}
				time.Sleep(200 * time.Millisecond)
			}
			t.Log("HL47-LINK-UP")
			break
		}
	}
	if !interrupted {
		t.Fatal("gangguan jaringan tidak teramati")
	}
	for until := time.Now().Add(time.Minute); !available(); {
		if time.Now().After(until) {
			t.Fatal("NAS masih offline")
		}
		time.Sleep(time.Second)
	}
	select {
	case ok := <-done:
		if ok && digest(dst) != hash {
			t.Fatal("hasil tidak cocok")
		}
		if !ok {
			if _, err := os.Lstat(dst); err == nil && digest(dst) != hash || err != nil && !os.IsNotExist(err) {
				t.Fatal("hasil parsial")
			}
		}
		t.Log("hasil transfer awal", ok)
	case <-time.After(3 * time.Minute):
		t.Fatal("transfer masih tertahan")
	}
	if medium(dir) != kind || digest(prior) != digest(baseline) || !publishCopy(src, dir+"/retry") || digest(dir+"/retry") != hash {
		t.Fatal("verifikasi setelah tersambung")
	}
}
