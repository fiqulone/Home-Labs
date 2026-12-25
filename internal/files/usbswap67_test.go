package files

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func mountTmpfs67(t *testing.T, home string) {
	t.Helper()
	if e := unix.Mount("tmpfs", home, "tmpfs", 0, "size=16m"); e != nil {
		t.Skip("mount tidak diizinkan:", e)
	}
}

func seedUSB67(t *testing.T, home, note string, big []byte) {
	t.Helper()
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/note.txt", []byte(note), 0600) != nil {
		t.Fatal("isi USB")
	}
	if big != nil && os.WriteFile(home+"/Files/big.bin", big, 0600) != nil {
		t.Fatal("isi berkas besar")
	}
}

func swapUSB67(t *testing.T, home, note string, big []byte) {
	t.Helper()
	if e := unix.Unmount(home, unix.MNT_DETACH); e != nil {
		t.Fatal("lepas USB lama", e)
	}
	mountTmpfs67(t, home)
	seedUSB67(t, home, note, big)
}

func TestFilesUSBSwapPreview67(t *testing.T) {
	home := t.TempDir()
	mountTmpfs67(t, home)
	seedUSB67(t, home, "isi-usb-lama", nil)
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/preview?volume=home&path=Files/note.txt", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "isi-usb-lama") {
		t.Fatal("preview sebelum ganti", w.Code, w.Body.String())
	}
	swapUSB67(t, home, "isi-usb-baru", nil)
	defer unix.Unmount(home, 0)
	if s.valid() {
		t.Fatal("identitas USB pengganti diterima")
	}
	for _, path := range []string{"/_core/files/preview?volume=home&path=Files/note.txt", "/_core/files/download?volume=home&path=Files/note.txt", "/_core/files?volume=home&path=Files"} {
		w = httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 403 || strings.Contains(w.Body.String(), "isi-usb") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	fresh, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer fresh.Close()
	w = httptest.NewRecorder()
	fresh.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/preview?volume=home&path=Files/note.txt", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "isi-usb-baru") {
		t.Fatal("preview USB baru lewat sesi baru", w.Code, w.Body.String())
	}
	if fresh.fsid == s.fsid {
		t.Fatal("fsid tmpfs pengganti sama dengan lama")
	}
}

type swapWriter67 struct {
	http.ResponseWriter
	swap func()
	done bool
	body bytes.Buffer
	code int
}

func (w *swapWriter67) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *swapWriter67) Write(data []byte) (int, error) {
	if !w.done {
		w.done = true
		w.swap()
	}
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func TestFilesUSBSwapDownload67(t *testing.T) {
	home := t.TempDir()
	mountTmpfs67(t, home)
	old := bytes.Repeat([]byte("L"), 3<<20)
	seedUSB67(t, home, "lama", old)
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rec := httptest.NewRecorder()
	w := &swapWriter67{ResponseWriter: rec, swap: func() {
		swapUSB67(t, home, "baru", bytes.Repeat([]byte("B"), 3<<20))
	}}
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/download?volume=home&path=Files/big.bin", nil))
	defer unix.Unmount(home, 0)
	if !w.done {
		t.Fatal("pertukaran tidak terjadi saat unduh")
	}
	if w.body.Len() == 0 || w.body.Len() > 1<<20 || w.body.Len() >= len(old) {
		t.Fatal("unduhan tidak berhenti pada batas cek", w.body.Len())
	}
	if !bytes.Equal(w.body.Bytes(), old[:w.body.Len()]) || bytes.Contains(w.body.Bytes(), []byte("B")) {
		t.Fatal("isi unduhan tercampur USB pengganti")
	}
}

func TestFilesRenameSwap67(t *testing.T) {
	home := t.TempDir()
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/note.txt", []byte("lama"), 0600) != nil {
		t.Fatal("siapkan")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if os.Rename(home+"/Files", home+"/Files-lama") != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/note.txt", []byte("baru"), 0600) != nil {
		t.Fatal("rename-swap")
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/preview?volume=home&path=Files/note.txt", nil))
	if w.Code != 403 || strings.Contains(w.Body.String(), "lama") || strings.Contains(w.Body.String(), "baru") {
		t.Fatal("preview rename-swap", w.Code, w.Body.String())
	}
	if os.RemoveAll(home+"/Files") != nil || os.Symlink(home+"/Files-lama", home+"/Files") != nil {
		t.Fatal("symlink-swap")
	}
	if s.valid() {
		t.Fatal("symlink ke folder lama diterima sebagai identitas")
	}
	w = httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/download?volume=home&path=Files/note.txt", nil))
	if w.Code != 403 || w.Body.Len() != 0 {
		t.Fatal("unduh symlink-swap", w.Code, w.Body.String())
	}
	if _, e = Open(home); e == nil {
		t.Fatal("Open menerima Files symlink")
	}
}
