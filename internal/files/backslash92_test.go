package files

import (
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestFilesBackslashName92(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.MkdirAll(dir+`/folder\lama`, 0700) != nil || os.WriteFile(dir+`/catatan\penting.txt`, []byte("isi92"), 0600) != nil || os.WriteFile(dir+`/folder\lama/anak.txt`, []byte("anak92"), 0600) != nil {
		t.Fatal("siapkan nama backslash")
	}
	if os.WriteFile(home+"/secret.txt", []byte("rahasia92"), 0600) != nil {
		t.Fatal("siapkan berkas luar")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, tc := range []struct{ kind, path, want string }{
		{"", "Files", `catatan\\penting.txt`},
		{"/preview", `Files/catatan\penting.txt`, "isi92"},
		{"/download", `Files/catatan\penting.txt`, "isi92"},
		{"", `Files/folder\lama`, "anak.txt"},
		{"/preview", `Files/folder\lama/anak.txt`, "anak92"},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files"+tc.kind+"?volume=home&path="+url.QueryEscape(tc.path), nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatal(tc.kind, tc.path, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files/preview?volume=home&path="+url.QueryEscape(`Files/..\secret.txt`), nil))
	if w.Code != 403 || strings.Contains(w.Body.String(), "rahasia92") {
		t.Fatal("backslash dipakai keluar Files", w.Code, w.Body.String())
	}
}
