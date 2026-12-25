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

func TestFilesCursorAfterCacheEviction90(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.Mkdir(dir, 0700) != nil || os.WriteFile(dir+"/aaa90.txt", []byte("x"), 0600) != nil || os.Link(dir+"/aaa90.txt", home+"/outside90") != nil {
		t.Fatal("siapkan hardlink")
	}
	for i := 0; i < 1002; i++ {
		if os.WriteFile(fmt.Sprintf("%s/f%04d", dir, i), nil, 0600) != nil {
			t.Fatal("berkas halaman")
		}
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	list := func(query string, code int) (string, struct {
		Next  string
		Total int
	}) {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&"+query, nil))
		if w.Code != code {
			t.Fatal("daftar", query, w.Code, w.Body.String())
		}
		var page struct {
			Next  string
			Total int
		}
		json.Unmarshal(w.Body.Bytes(), &page)
		return w.Body.String(), page
	}
	_, page := list("order=asc", 200)
	if page.Next == "" || page.Total != 1002 {
		t.Fatal("halaman pertama", page)
	}
	if _, second := list("order=asc&cursor="+url.QueryEscape(page.Next), 200); second.Total != 1002 {
		t.Fatal("halaman kedua sebelum perubahan", second)
	}
	if os.Remove(home+"/outside90") != nil {
		t.Fatal("lepas hardlink luar")
	}
	list("order=desc", 200)
	list("order=asc&cursor="+url.QueryEscape(page.Next), 409)
	body, fresh := list("order=asc", 200)
	if !strings.Contains(body, "aaa90.txt") || fresh.Total != 1003 {
		t.Fatal("muat ulang sesudah konflik", fresh, body)
	}
}
