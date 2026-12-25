package files

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
)

func TestFilesPagination59(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("folder")
	}
	for i := 0; i < 2002; i++ {
		if os.WriteFile(fmt.Sprintf("%s/f%04d", dir, i), nil, 0600) != nil {
			t.Fatal("berkas")
		}
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	type page struct {
		Entries        []entry
		Next, Previous string
		Total, Offset  int
	}
	get := func(query, cursor string, status int) page {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&"+query+"&cursor="+url.QueryEscape(cursor), nil))
		var p page
		if w.Code != status || status == 200 && json.Unmarshal(w.Body.Bytes(), &p) != nil {
			t.Fatal(query, status, w.Code, w.Body.String())
		}
		return p
	}
	a := get("order=asc", "", 200)
	b := get("order=asc", a.Next, 200)
	if b.Offset != 1000 || b.Previous == "" {
		t.Fatal("previous halaman kedua hilang", b.Offset, b.Previous)
	}
	back := get("order=asc", b.Previous, 200)
	if back.Offset != 0 || len(back.Entries) != 1000 || back.Entries[0].Name != a.Entries[0].Name || back.Next != a.Next {
		t.Fatal("kembali ke halaman pertama", back.Offset)
	}
	c := get("order=asc", b.Next, 200)
	if c.Previous != a.Next || len(c.Entries) != 2 {
		t.Fatal("previous halaman ketiga", c.Previous)
	}
	u := get("", "", 200)
	u2 := get("", u.Next, 200)
	if u2.Offset != 1000 || u2.Previous == "" {
		t.Fatal("previous tanpa urutan", u2.Offset)
	}
	if back = get("", u2.Previous, 200); back.Offset != 0 {
		t.Fatal("kembali tanpa urutan", back.Offset)
	}
	if os.Rename(dir+"/f1500", dir+"/f1500-baru") != nil {
		t.Fatal("rename")
	}
	get("order=asc", a.Next, 409)
	get("", u.Next, 409)
}
