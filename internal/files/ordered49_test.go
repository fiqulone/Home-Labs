package files

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestOrdered49(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.MkdirAll(dir+"/z", 0700) != nil {
		t.Fatal("folder")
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
	get := func(q, cursor string, status int) page {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files&order="+q+"&cursor="+url.QueryEscape(cursor), nil))
		var p page
		if w.Code != status || status == 200 && json.Unmarshal(w.Body.Bytes(), &p) != nil {
			t.Fatal(q, status, w.Code)
		}
		return p
	}
	n := 0
	add := func(target int) {
		for n < target-1 {
			n++
			if e := os.WriteFile(fmt.Sprintf("%s/f%d", dir, n), nil, 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	add(2002)
	a := get("asc", "", 200)
	if len(a.Entries) != 1000 || a.Total != 2002 || a.Entries[0].Name != "z" || a.Entries[2].Name != "f2" {
		t.Fatal("urutan")
	}
	b := get("asc", a.Next, 200)
	c := get("asc", b.Next, 200)
	if b.Offset != 1000 || c.Previous != a.Next || len(c.Entries) != 2 || c.Entries[1].Name != "f2001" {
		t.Fatal("halaman")
	}
	get("desc", a.Next, 409)
	get("asc&q=F", a.Next, 409)
	get("bad", "", 400)
	if p := get("desc&q=F200", "", 200); p.Total != 3 || p.Entries[0].Name != "f2001" {
		t.Fatal("pencarian")
	}
	add(2003)
	get("asc", a.Next, 409)
	if os.Getenv("HL_LARGE49") == "1" {
		for _, target := range []int{10000, 50000, 99999} {
			add(target)
			runtime.GC()
			now := time.Now()
			p := get("asc", "", 200)
			first := time.Since(now)
			now = time.Now()
			next := get("asc", p.Next, 200)
			second := time.Since(now)
			if p.Total != target || next.Offset != 1000 {
				t.Fatal(target)
			}
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			t.Logf("%d entri pertama %v berikutnya %v heap %.2f MiB", target, first, second, float64(stats.HeapAlloc)/1048576)
		}
	}
}
