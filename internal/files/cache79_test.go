package files

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestFilesHardlinkReleased79(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.Mkdir(dir, 0700) != nil || os.WriteFile(dir+"/note79.txt", []byte("halo79"), 0600) != nil || os.Link(dir+"/note79.txt", home+"/outside79") != nil || os.Symlink(home, dir+"/alias79") != nil {
		t.Fatal("siapkan berkas")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	list := func(query string) string {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&order=asc"+query, nil))
		if w.Code != 200 {
			t.Fatal("daftar", w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if body := list(""); strings.Contains(body, "note79") || strings.Contains(body, "alias79") {
		t.Fatal("hardlink atau symlink tampil", body)
	}
	if os.Remove(home+"/outside79") != nil {
		t.Fatal("lepas hardlink luar")
	}
	if body := list(""); !strings.Contains(body, "note79.txt") || strings.Contains(body, "alias79") {
		t.Fatal("berkas yang sudah aman tidak muncul sesudah muat ulang", body)
	}
	if body := list("&q=note79"); !strings.Contains(body, "note79.txt") {
		t.Fatal("pencarian tidak menemukan berkas yang sudah aman", body)
	}
	for i := 0; i < 1002; i++ {
		if os.WriteFile(fmt.Sprintf("%s/f%04d", dir, i), nil, 0600) != nil {
			t.Fatal("berkas halaman")
		}
	}
	if os.WriteFile(dir+"/aaa79.txt", []byte("x"), 0600) != nil || os.Link(dir+"/aaa79.txt", home+"/outside-aaa79") != nil {
		t.Fatal("hardlink halaman")
	}
	var page struct {
		Next  string
		Total int
	}
	if json.Unmarshal([]byte(list("")), &page) != nil || page.Next == "" || page.Total != 1003 {
		t.Fatal("halaman pertama", page)
	}
	if os.Remove(home+"/outside-aaa79") != nil {
		t.Fatal("lepas hardlink halaman")
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&order=asc&cursor="+url.QueryEscape(page.Next), nil))
	if w.Code != 409 {
		t.Fatal("cursor lama sesudah isi berubah tidak konflik", w.Code, w.Body.String())
	}
	if body := list(""); !strings.Contains(body, "aaa79.txt") {
		t.Fatal("muat ulang sesudah konflik tidak memuat berkas aman", body)
	}
}
