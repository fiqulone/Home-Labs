package files

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestFilesNonUTF8Name95(t *testing.T) {
	home := t.TempDir()
	dir := home + "/Files"
	if os.MkdirAll(dir+"/hanya95", 0700) != nil || os.MkdirAll(dir+"/folder\xfe95", 0700) != nil ||
		os.WriteFile(dir+"/biasa95.txt", []byte("biasa95"), 0600) != nil ||
		os.WriteFile(dir+"/rusak\xff95.txt", []byte("rusak95"), 0600) != nil ||
		os.WriteFile(dir+"/hanya95/rusak\xff95.txt", []byte("rusak95"), 0600) != nil {
		t.Fatal("siapkan nama non-UTF8 95")
	}
	s, e := Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	list := func(path, extra string) string {
		t.Helper()
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/_core/files?volume=home&path="+url.QueryEscape(path)+extra, nil))
		if w.Code != 200 {
			t.Fatal("daftar95", path, extra, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	for _, extra := range []string{"", "&order=asc", "&order=desc&q=95"} {
		body := list("Files", extra)
		if !strings.Contains(body, "biasa95.txt") || strings.Contains(body, "rusak") || strings.Contains(body, "�") {
			t.Fatal("nama non-UTF8 tampil rusak95", extra, body)
		}
	}
	body := list("Files/hanya95", "")
	var page struct {
		Entries []entry `json:"entries"`
	}
	if json.Unmarshal([]byte(body), &page) != nil || page.Entries == nil || len(page.Entries) != 0 {
		t.Fatal("entries folder tanpa nama sah95 bukan array kosong", body)
	}
}
