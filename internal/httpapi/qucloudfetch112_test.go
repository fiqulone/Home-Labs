package httpapi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
)

func qucloudBundleTar112(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	files := map[string]string{
		"qucloud-0.3.16/qucloud":          "#!/bin/sh\nexit 0\n",
		"qucloud-0.3.16/web/index.html":   "<title>Qucloud</title>",
		"qucloud-0.3.16/migrations/x.sql": "select 1;",
		"qucloud-0.3.16/VERSION":          "0.3.16\n",
	}
	for name, body := range files {
		if tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(body))}) != nil {
			t.Fatal("header tar")
		}
		if _, e := tw.Write([]byte(body)); e != nil {
			t.Fatal(e)
		}
	}
	if tw.Close() != nil || gz.Close() != nil {
		t.Fatal("tutup tar")
	}
	return buf.Bytes()
}

func TestFetchQucloudBundle112(t *testing.T) {
	archive := qucloudBundleTar112(t)
	sum := sha256.Sum256(archive)
	token := "token-uji-panjang-112-abcdefghij"
	var server *httptest.Server
	seenAuth := ""
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/latest":
			name := "qucloud-0.3.16-linux-" + runtime.GOARCH + ".tar.gz"
			json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.3.16",
				"assets": []map[string]string{
					{"name": name, "url": server.URL + "/asset"},
					{"name": name + ".sha256", "url": server.URL + "/sum"},
				},
			})
		case "/asset":
			w.Write(archive)
		case "/sum":
			fmt.Fprintf(w, "%s  qucloud.tar.gz\n", hex.EncodeToString(sum[:]))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	old := qucloudReleaseAPI
	qucloudReleaseAPI = server.URL + "/latest"
	defer func() { qucloudReleaseAPI = old }()
	m := &module{auth: &auth{dir: t.TempDir()}}
	binary, e := fetchQucloudBundle(context.Background(), m, token)
	if e != nil {
		t.Fatal(e)
	}
	if seenAuth != "Bearer "+token {
		t.Fatal("header auth", seenAuth)
	}
	if !regular(binary) || qucloudWebDir(binary) == "" {
		t.Fatal("bundel tidak lengkap", binary)
	}
	if st, e := os.Stat(binary); e != nil || st.Mode()&0100 == 0 {
		t.Fatal("biner tidak executable", st, e)
	}
	if nativeBinary(m, "qucloud") != binary {
		t.Fatal("nativeBinary tidak menemukan bundel unduhan")
	}
	again, e := fetchQucloudBundle(context.Background(), m, "")
	if e != nil || again != binary {
		t.Fatal("bundel tersimpan tidak dipakai ulang", again, e)
	}
}

func TestExtractQucloudBundleRejectsTraversal112(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := "jahat"
	tw.WriteHeader(&tar.Header{Name: "../keluar", Mode: 0644, Size: int64(len(body))})
	tw.Write([]byte(body))
	tw.Close()
	gz.Close()
	dest := t.TempDir()
	if extractQucloudBundle(buf.Bytes(), dest) == nil {
		t.Fatal("traversal diterima")
	}
	if strings.Contains(dest, "..") {
		t.Fatal(dest)
	}
}
