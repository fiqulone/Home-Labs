package files

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestPages48(t *testing.T) {
	root := t.TempDir()
	dir := root + "/Files"
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("folder")
	}
	for i := 0; i < 5101; i++ {
		if err := os.WriteFile(fmt.Sprintf("%s/f%d", dir, i), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	type page struct {
		Entries []struct{ Name string }
		Next    string
	}
	get := func(cursor string, status int, allow bool) page {
		t.Helper()
		r := httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&cursor="+url.QueryEscape(cursor), nil)
		w := httptest.NewRecorder()
		s.ServeChecked(w, r, "home", func() bool { return allow })
		var p page
		if w.Code != status || status == 200 && json.Unmarshal(w.Body.Bytes(), &p) != nil {
			t.Fatal(w.Code)
		}
		return p
	}
	start := time.Now()
	unique := map[string]bool{}
	cursor := ""
	first := ""
	for n := 0; n < 6; n++ {
		p := get(cursor, 200, true)
		if len(p.Entries) > 1000 || len(p.Entries) == 0 {
			t.Fatal(len(p.Entries))
		}
		for _, x := range p.Entries {
			if unique[x.Name] {
				t.Fatal("duplikat")
			}
			unique[x.Name] = true
		}
		cursor = p.Next
		if n == 0 {
			first = cursor
		}
		if cursor == "" {
			break
		}
	}
	if len(unique) != 5101 || cursor != "" || first == "" {
		t.Fatal(len(unique))
	}
	t.Log("5101 entri", time.Since(start))
	get("salah", 400, true)
	get(first, 403, false)
	if os.WriteFile(dir+"/new", nil, 0600) != nil {
		t.Fatal("baru")
	}
	get(first, 409, true)
}
