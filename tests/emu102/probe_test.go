package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestRemovalEvidence107(t *testing.T) {
	oldBase, oldClient, oldState, oldHome := base, client, stateDir, homeDir
	t.Cleanup(func() { base, client, stateDir, homeDir = oldBase, oldClient, oldState, oldHome })
	stateDir, homeDir = t.TempDir(), t.TempDir()
	for _, row := range []struct {
		status int
		body   string
		ok     bool
	}{
		{503, `[]`, false},
		{200, `null`, false},
		{200, `[`, false},
		{200, `[{"project":"homelabs-redis"}]`, false},
		{200, `[{"project":"homelabs-other"}]`, true},
		{200, `[]`, true},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(row.status)
			w.Write([]byte(row.body))
		}))
		base, client = server.URL, server.Client()
		got := projectRemoved("redis")
		server.Close()
		if got != row.ok {
			t.Fatal(row.status, row.body, got)
		}
	}
}

func TestComposeFields107(t *testing.T) {
	old := homeDir
	t.Cleanup(func() { homeDir = old })
	homeDir = t.TempDir()
	dir := appDir("redis")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	spec := `{"configs":{"test":{"content":"FIELD: shadow"}},"services":{"app":{"environment":{"FIELD":"primary"},"command":["redis-server","--requirepass","argument"]},"database":{"environment":{"FIELD":"secondary"}},"aria2":{"environment":{"RPC_SECRET":"fixture"}}}}`
	if err := os.WriteFile(dir+"/compose.yaml", []byte(spec), 0600); err != nil {
		t.Fatal(err)
	}
	if composeValue("redis", "FIELD") != "primary" || composeValue("redis", "requirepass") != "argument" || composeValue("redis", "unknown") != "" || composeValue("redis", "RPC_SECRET") != "fixture" {
		t.Fatal("compose field selection")
	}
}

func TestOCRFixture107(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(ocrSource))
	if err != nil || img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 800 {
		t.Fatal("fixture PNG")
	}
	ink := 0
	for y := 120; y < 210; y++ {
		for x := 100; x < 600; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				ink++
			}
		}
	}
	if ink < 1000 {
		t.Fatal("judul kosong")
	}
}

func TestPaperlessEvidence107(t *testing.T) {
	for body, want := range map[string]int{
		`{"results":[{"id":4,"title":"HOME LABS","content":""}]}`: 0,
		`{"results":[{"id":5,"content":"Home unrelated"}]}`:       0,
		`{"results":[{"id":6,"content":"Home\n  Labs"}]}`:         6,
		`{"results":[{"id":7,"content":"HOME LABS"}]}`:            7,
	} {
		var docs paperDocs
		if err := json.Unmarshal([]byte(body), &docs); err != nil || docs.matchingID() != want {
			t.Fatal(body, err)
		}
	}
}

func TestPaperAfterStart107(t *testing.T) {
	old := paperDocumentID
	t.Cleanup(func() { paperDocumentID = old })
	paperDocumentID = 7
	for _, tc := range []struct {
		id   int
		data []byte
		want bool
	}{{7, ocrSource, true}, {8, ocrSource, false}, {7, []byte("changed"), false}} {
		token := rand.Text()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method + " " + r.URL.RequestURI() {
			case "GET /":
				w.WriteHeader(200)
			case "POST /api/token/":
				json.NewEncoder(w).Encode(map[string]string{"token": token})
			case "GET /api/documents/?query=HOME":
				if r.Header.Get("Authorization") != "Token "+token {
					w.WriteHeader(401)
					return
				}
				json.NewEncoder(w).Encode(map[string]any{"results": []any{map[string]any{"id": tc.id, "content": "HOME LABS"}}})
			case "GET /api/documents/7/download/?original=true":
				w.Write(tc.data)
			default:
				t.Error("unexpected request", r.URL.Path)
				w.WriteHeader(404)
			}
		}))
		detail, ok := paperAfterStart(server.URL)
		server.Close()
		if ok != tc.want {
			t.Fatal(detail)
		}
	}
}

func TestRegistrationEvidence107(t *testing.T) {
	denied := []byte(`{"message":"Registration not allowed or user already exists"}`)
	if !signupRejected(400, denied) || signupRejected(200, denied) || signupRejected(400, []byte(`{"message":"invalid email"}`)) || signupRejected(400, nil) {
		t.Fatal("registration rejection not verified")
	}
	for body, want := range map[string]bool{
		`{"settings":{"disableUserRegistration":true}}`:                       true,
		`{"signupsAllowed":false}`:                                            true,
		`{"settings":{"disableUserRegistration":false}}`:                      false,
		`{"settings":{"disableUserRegistration":true},"signupsAllowed":true}`: false,
		`{}`:                 false,
		`<html>Login</html>`: false,
	} {
		if registrationDisabled([]byte(body)) != want {
			t.Fatal(body)
		}
	}
}

func TestNoExternalProbe107(t *testing.T) {
	for _, id := range []string{"cloudflaretunnel", "tailscale", "unknown"} {
		if _, ok := functionProbe(id, 0); ok {
			t.Fatal(id)
		}
	}
}
