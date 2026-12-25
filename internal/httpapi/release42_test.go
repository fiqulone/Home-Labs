package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRelease42(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HL_RELEASE_URL", "")
	if atomicWrite(dir+"/release.json", releaseInfo{42}) != nil {
		t.Fatal("Manifest")
	}
	if v, ok := latestRelease(t.Context(), dir, nil); !ok || v != 42 {
		t.Fatal("Lokal")
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write([]byte(`{"version":43}`))
		case "/large":
			w.Write([]byte(strings.Repeat(" ", 65536) + `{"version":43}`))
		case "/redirect":
			http.Redirect(w, r, "/ok", 302)
		default:
			w.Write([]byte(`{"version":0}`))
		}
	}))
	defer srv.Close()
	for _, path := range []string{"/ok", "/invalid", "/large", "/redirect", "/ok?secret=1"} {
		t.Setenv("HL_RELEASE_URL", srv.URL+path)
		v, ok := latestRelease(t.Context(), dir, srv.Client().Transport)
		if ok != (path == "/ok") || ok && v != 43 {
			t.Fatal(path)
		}
	}
}
