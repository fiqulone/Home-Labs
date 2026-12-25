package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type contentDoc58 struct {
	name, id, search string
	content, expect  []byte
}

func testContent44(t *testing.T, ctx context.Context, app, pass, media string, restore func()) {
	t.Helper()
	client := http.Client{Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	auth := ""
	call := func(method, path, kind string, data []byte) []byte {
		req, e := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:19241"+path, bytes.NewReader(data))
		if e != nil {
			t.Fatal(e)
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if kind != "" {
			req.Header.Set("Content-Type", kind)
		}
		res, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		out, e := io.ReadAll(io.LimitReader(res.Body, 2<<20))
		if e != nil || res.StatusCode < 200 || res.StatusCode >= 300 {
			t.Fatal(method, path, res.StatusCode)
		}
		t.Log(method, path, res.StatusCode)
		return out
	}
	login := func() {
		raw, _ := json.Marshal(obj{"username": "admin", "password": pass})
		out := obj{}
		if json.Unmarshal(call("POST", "/api/token/", "application/json", raw), &out) != nil {
			t.Fatal("Login Paperless")
		}
		value, ok := out["token"].(string)
		if !ok || value == "" {
			t.Fatal("Login Paperless")
		}
		auth = "Token " + value
	}
	login()
	find := func(path string, expect []byte) string {
		var result struct {
			Results []struct {
				ID      json.Number
				Content string
			}
		}
		if json.Unmarshal(call("GET", path, "", nil), &result) != nil {
			t.Fatal("Daftar", path)
		}
		for _, doc := range result.Results {
			if bytes.Contains([]byte(doc.Content), expect) {
				return doc.ID.String()
			}
		}
		return ""
	}
	verify := func(doc contentDoc58, phase string) {
		if find("/api/documents/", doc.expect) != doc.id {
			t.Fatal("Indeks", phase, doc.name)
		}
		if find("/api/documents/?query="+url.QueryEscape(doc.search), doc.expect) != doc.id {
			t.Fatal("Pencarian indeks", phase, doc.name)
		}
		if !bytes.Equal(call("GET", "/api/documents/"+doc.id+"/download/?original=true", "", nil), doc.content) {
			t.Fatal("Isi dokumen asli", phase, doc.name)
		}
		found := false
		filepath.WalkDir(media, func(path string, entry fs.DirEntry, e error) error {
			if e != nil || entry.IsDir() || found {
				return nil
			}
			if info, e := entry.Info(); e == nil && info.Size() == int64(len(doc.content)) {
				if data, e := os.ReadFile(path); e == nil && bytes.Equal(data, doc.content) {
					found = true
				}
			}
			return nil
		})
		if !found {
			t.Fatal("Berkas media asli tidak ditemukan", phase, doc.name)
		}
		t.Log("Indeks, pencarian, unduhan asli dan media cocok", phase, doc.name)
	}
	upload := func(name, search string, content, expect []byte) contentDoc58 {
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		part, e := writer.CreateFormFile("document", name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = part.Write(content); e != nil || writer.Close() != nil {
			t.Fatal("Dokumen")
		}
		call("POST", "/api/documents/post_document/", writer.FormDataContentType(), form.Bytes())
		for range 100 {
			if id := find("/api/documents/", expect); id != "" {
				doc := contentDoc58{name, id, search, content, expect}
				verify(doc, "sebelum pemulihan")
				return doc
			}
			select {
			case <-ctx.Done():
				t.Fatal("Waktu habis")
			case <-time.After(6 * time.Second):
			}
		}
		t.Fatal("Dokumen belum diindeks", name)
		return contentDoc58{}
	}
	text := []byte("Bukti penyimpanan dokumen Home Labs 44.\n")
	docs := []contentDoc58{upload("bukti44.txt", "penyimpanan", text, bytes.TrimSpace(text))}
	if path := os.Getenv("HL_TEST_OCR_PNG"); path != "" {
		img, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		docs = append(docs, upload("pindai45.png", "HOME", img, []byte("HOME LABS")))
	}
	restore()
	auth = ""
	login()
	for _, doc := range docs {
		verify(doc, "setelah pemulihan")
	}
}
