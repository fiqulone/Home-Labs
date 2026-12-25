package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"homelabs/internal/files"
	"homelabs/internal/monitor"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowseFiles(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("HOME")
	}
	if os.MkdirAll(home+"/Files/inbox", 0755) != nil || os.Mkdir(home+"/database", 0755) != nil {
		t.Fatal("folder")
	}
	if os.WriteFile(home+"/database/rahasia.txt", []byte("rahasia"), 0600) != nil {
		t.Fatal("rahasia")
	}
	share, e := files.Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer share.Close()
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	addr := listener.Addr().String()
	h, e := handlerHome(addr, dir, monitor.Start(ctx, home), share, http.NewServeMux(), home)
	if e != nil {
		t.Fatal(e)
	}
	srv := &http.Server{Handler: h}
	go srv.Serve(listener)
	defer srv.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	origin := "http://" + addr
	var cookie string
	call := func(method, path string, body io.Reader, contentType string) (int, []byte) {
		t.Helper()
		req, e := http.NewRequest(method, origin+path, body)
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Origin", origin)
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		if set := resp.Header.Get("Set-Cookie"); strings.HasPrefix(set, "hl_session=") {
			cookie = strings.SplitN(set, ";", 2)[0]
		}
		return resp.StatusCode, data
	}
	credentials, _ := json.Marshal(obj{"Username": "check", "Password": "CheckPass123"})
	if code, _ := call("POST", "/_core/setup", bytes.NewReader(credentials), "application/json"); code != http.StatusSeeOther {
		t.Fatal("setup", code)
	}
	if code, _ := call("POST", "/_core/login", bytes.NewReader(credentials), "application/json"); code != http.StatusNoContent || cookie == "" {
		t.Fatal("login", code, cookie)
	}
	if code, body := call("GET", "/_core/files?browse=1&volume=home&path=", nil, ""); code != 200 || !strings.Contains(string(body), `"locked":true`) {
		t.Fatal("root locked", code, string(body))
	}
	if code, _ := call("GET", "/_core/files?browse=1&volume=home&path=database", nil, ""); code != http.StatusForbidden {
		t.Fatal("database harus ditolak", code)
	}
	upload := func(dest, name, content string) (int, []byte) {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		writer.WriteField("volume", "home")
		writer.WriteField("path", dest)
		part, e := writer.CreateFormFile("file", name)
		if e != nil {
			t.Fatal(e)
		}
		part.Write([]byte(content))
		writer.Close()
		return call("POST", "/_core/files/upload", &buf, writer.FormDataContentType())
	}
	if code, body := upload("Files/inbox", "halo.txt", "halo123"); code != http.StatusCreated {
		t.Fatal("upload", code, string(body))
	}
	if code, _ := upload("Files/inbox", "halo.txt", "lagi"); code != http.StatusConflict {
		t.Fatal("upload duplikat", code)
	}
	if code, _ := upload("database", "jahat.txt", "x"); code != http.StatusForbidden {
		t.Fatal("upload ke database", code)
	}
	if data, e := os.ReadFile(filepath.Join(home, "Files/inbox/halo.txt")); e != nil || string(data) != "halo123" {
		t.Fatal("isi unggahan", e, string(data))
	}
	transfer := func(path string, payload obj, want int) {
		t.Helper()
		raw, _ := json.Marshal(payload)
		if code, body := call("POST", path, bytes.NewReader(raw), "application/json"); code != want {
			t.Fatalf("%s: %d %s", path, code, string(body))
		}
	}
	transfer("/_core/files/copy", obj{"volume": "home", "path": "Files/inbox/halo.txt", "destVolume": "home", "destPath": "Files"}, 200)
	if data, e := os.ReadFile(filepath.Join(home, "Files/halo.txt")); e != nil || string(data) != "halo123" {
		t.Fatal("isi salinan", e, string(data))
	}
	transfer("/_core/files/copy", obj{"volume": "home", "path": "Files/inbox/halo.txt", "destVolume": "home", "destPath": "Files"}, 409)
	transfer("/_core/files/copy", obj{"volume": "home", "path": "database/rahasia.txt", "destVolume": "home", "destPath": "Files"}, 403)
	transfer("/_core/files/move", obj{"volume": "home", "path": "Files/halo.txt", "destVolume": "home", "destPath": "Files/inbox"}, 409)
	transfer("/_core/files/move", obj{"volume": "home", "path": "Files/halo.txt", "destVolume": "home", "destPath": "."}, 200)
	if _, e := os.Stat(filepath.Join(home, "halo.txt")); e != nil {
		t.Fatal("pindahan hilang", e)
	}
	if _, e := os.Stat(filepath.Join(home, "Files/halo.txt")); !os.IsNotExist(e) {
		t.Fatal("sumber pindahan masih ada", e)
	}
	if code, body := call("GET", "/_core/files/download?browse=1&volume=home&path=halo.txt", nil, ""); code != 200 || string(body) != "halo123" {
		t.Fatal("unduh", code, string(body))
	}
	if code, body := call("GET", "/_core/files/preview?browse=1&volume=home&path=halo.txt", nil, ""); code != 200 || !strings.Contains(string(body), "halo123") {
		t.Fatal("pratinjau", code, string(body))
	}
	other := t.TempDir()
	if RegisterVolume(dir, home, "arsip="+other) == nil {
		transfer("/_core/files/copy", obj{"volume": "home", "path": "halo.txt", "destVolume": "arsip", "destPath": "."}, 200)
		if data, e := os.ReadFile(filepath.Join(other, "halo.txt")); e != nil || string(data) != "halo123" {
			t.Fatal("salinan antar volume", e, string(data))
		}
	} else {
		t.Log("volume kedua satu filesystem, salin antar volume dilewati")
	}
}
