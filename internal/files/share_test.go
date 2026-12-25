package files

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShare(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "Files")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("halo"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(home, filepath.Join(dir, "alias")); e != nil {
		t.Fatal(e)
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, tc := range []struct {
		kind, path string
		code       int
		want       string
	}{
		{"", "Files", 200, "note.txt"}, {"/preview", "Files/note.txt", 200, "halo"}, {"/download", "Files/note.txt", 200, "halo"},
		{"", "backup", 403, ""}, {"", "database", 403, ""}, {"", "Files/alias", 403, ""}, {"", "Files/..", 403, ""},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files"+tc.kind+"?volume=home&path="+tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%v %d %s", tc, w.Code, w.Body.String())
		}
	}
	if e := os.Rename(dir, dir+"2"); e != nil || s.valid() {
		t.Fatal("identitas folder")
	}
}
func TestSecondVolume(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(root+"/Files", 0700)
	os.WriteFile(root+"/Files/readme.txt", []byte("drive"), 0600)
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, test := range []struct {
		path string
		code int
	}{{"?volume=usb", 200}, {"/preview?volume=usb&path=Files/readme.txt", 200}, {"?volume=usb&path=HomeLabsBackup", 403}, {"?volume=home", 403}} {
		w := httptest.NewRecorder()
		s.ServeVolume(w, httptest.NewRequest("GET", "/_core/files"+test.path, nil), "usb")
		if w.Code != test.code {
			t.Fatal(test.path, w.Code)
		}
	}
}

func TestTransfer41(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.Mkdir(dir, 0700) != nil || os.WriteFile(dir+"/note", []byte("abcdefgh"), 0600) != nil || os.Link(dir+"/note", dir+"/alias") != nil {
		t.Fatal("data")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files", nil))
	if strings.Contains(w.Body.String(), "note") || strings.Contains(w.Body.String(), "alias") {
		t.Fatal("tautan")
	}
	if os.Remove(dir+"/alias") != nil {
		t.Fatal("alias")
	}
	for _, allow := range []bool{true, false} {
		r := httptest.NewRequest("GET", "/_core/files/download?volume=home&path=Files/note", nil)
		r.Header.Set("Range", "bytes=1-3")
		w := httptest.NewRecorder()
		s.ServeChecked(w, r, "home", func() bool { return allow })
		if allow && (w.Code != 206 || w.Body.String() != "bcd") || !allow && w.Body.Len() != 0 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
