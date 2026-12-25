package files

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestNestedMount60(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.MkdirAll(dir+"/sub", 0700) != nil || os.WriteFile(dir+"/biasa.txt", []byte("x"), 0600) != nil {
		t.Fatal("siapkan")
	}
	if e := unix.Mount("tmpfs", dir+"/sub", "tmpfs", 0, "size=1m"); e != nil {
		t.Skip("mount tidak diizinkan:", e)
	}
	defer unix.Unmount(dir+"/sub", 0)
	if os.WriteFile(dir+"/sub/rahasia.txt", []byte("y"), 0600) != nil {
		t.Fatal("isi mount")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, query := range []string{"", "&order=asc"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files"+query, nil))
		var page struct{ Entries []entry }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil {
			t.Fatal(query, w.Code, w.Body.String())
		}
		for _, item := range page.Entries {
			if item.Name == "sub" {
				t.Fatal("mount bersarang tampil", query)
			}
		}
		if len(page.Entries) != 1 || page.Entries[0].Name != "biasa.txt" {
			t.Fatal("isi daftar", query, page.Entries)
		}
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path=Files/sub", nil))
	if w.Code != 403 || !strings.Contains(w.Body.String(), "tidak tersedia") {
		t.Fatal("buka mount", w.Code, w.Body.String())
	}
}
