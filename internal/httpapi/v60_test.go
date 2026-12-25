package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSQLiteEmpty60(t *testing.T) {
	dir := t.TempDir()
	for _, size := range []int{0, 99} {
		path := filepath.Join(dir, "kosong.db")
		if os.WriteFile(path, make([]byte, size), 0600) != nil {
			t.Fatal("tulis")
		}
		if validDB(path) {
			t.Fatal("database kosong lolos", size)
		}
		dst := filepath.Join(dir, "salinan.db")
		if copyDB(path, dst) {
			t.Fatal("salin database kosong", size)
		}
		if _, e := os.Lstat(dst); !os.IsNotExist(e) {
			t.Fatal("salinan kosong terbit", e)
		}
	}
	fake := filepath.Join(dir, "palsu.db")
	data := make([]byte, 4096)
	copy(data, "bukan sqlite sama sekali")
	if os.WriteFile(fake, data, 0600) != nil || validDB(fake) {
		t.Fatal("header palsu lolos")
	}
	real := filepath.Join(dir, "asli.db")
	db, e := sqlite(real, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v TEXT)"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	if !validDB(real) {
		t.Fatal("database asli ditolak")
	}
}

func TestPrivateWriteDeadline60(t *testing.T) {
	old := privateWriteTimeout
	privateWriteTimeout = 300 * time.Millisecond
	defer func() { privateWriteTimeout = old }()
	a := &auth{sessions: map[string]time.Time{"sesi": time.Now().Add(time.Hour)}}
	done := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pw := privateWriter{ResponseWriter: w, auth: a, request: r}
		chunk := make([]byte, 1<<20)
		var err error
		for i := 0; i < 64 && err == nil; i++ {
			_, err = pw.Write(chunk)
		}
		done <- err
	}))
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL, nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "sesi"})
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	if _, e = io.ReadFull(res.Body, make([]byte, 1)); e != nil {
		t.Fatal(e)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("tulis macet tanpa error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("handler macet melewati deadline tulis")
	}
}
