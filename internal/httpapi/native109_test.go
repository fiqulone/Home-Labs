package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestQucloudProxy109(t *testing.T) {
	web := t.TempDir()
	if os.MkdirAll(web+"/assets", 0700) != nil || os.WriteFile(web+"/index.html", []byte("<title>Qucloud</title>ui"), 0600) != nil || os.WriteFile(web+"/assets/app.js", []byte("js"), 0600) != nil {
		t.Fatal("web")
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Api", r.URL.Path)
		w.Write([]byte("api:" + r.URL.Path + ":" + string(body)))
	}))
	defer api.Close()
	_, portText, _ := net.SplitHostPort(api.Listener.Addr().String())
	internal := atoi(portText)
	srv := httptest.NewServer(qucloudProxyHandler(web, internal))
	defer srv.Close()
	for path, want := range map[string]string{
		"/":                "Qucloud",
		"/login":           "Qucloud",
		"/assets/app.js":   "js",
		"/healthz":         "api:/healthz:",
		"/_service/auth/x": "api:/_service/auth/x:",
		"/share/abc":       "api:/share/abc:",
	} {
		res, e := http.Get(srv.URL + path)
		if e != nil {
			t.Fatal(path, e)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(body), want) {
			t.Fatal(path, res.StatusCode, string(body))
		}
	}
	res, e := http.Post(srv.URL+"/_service/uploads", "application/octet-stream", strings.NewReader("isi-unggah"))
	if e != nil {
		t.Fatal(e)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "isi-unggah") {
		t.Fatal(string(body))
	}
	res, e = http.Get(srv.URL + "/assets/hilang.js")
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 404 {
		t.Fatal("asset hilang", res.StatusCode)
	}
}

func TestMigrationSSRF109(t *testing.T) {
	previous := migrationLookupIP
	defer func() { migrationLookupIP = previous }()
	for _, ip := range []string{"127.0.0.1", "10.0.0.5", "192.168.1.10", "169.254.1.1", "::1", "fe80::1", "fd00::1"} {
		migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
			return []net.IP{net.ParseIP(ip)}, nil
		}
		if _, e := resolveMigrationHost(context.Background(), "evil.example.org"); e == nil {
			t.Fatal("diterima", ip)
		}
		if _, e := downloadQcmig(context.Background(), "https://evil.example.org/paket.qcmig", t.TempDir()); e == nil {
			t.Fatal("unduhan diterima", ip)
		}
	}
	migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34"), net.ParseIP("127.0.0.1")}, nil
	}
	if _, e := resolveMigrationHost(context.Background(), "campur.example.org"); e == nil {
		t.Fatal("campuran publik+privat diterima")
	}
	migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	if _, e := resolveMigrationHost(context.Background(), "example.org"); e != nil {
		t.Fatal("publik ditolak", e)
	}
}

func TestQucloudBundleMissing109(t *testing.T) {
	m, _, state := nativeModule(t)
	bin := state + "/qucloud"
	if os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0700) != nil {
		t.Fatal("bin")
	}
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HL_QUCLOUD_BUNDLE", state+"/tidak-ada")
	in := installRequest{AppID: "qucloud", Port: 18084, AdminName: "Admin Uji", AdminEmail: "admin@example.org", InitialPassword: "kata-sandi-admin-15"}
	b, _ := json.Marshal(in)
	r := httptest.NewRequest("POST", "/_core/deployments/validate", bytes.NewReader(b))
	w := httptest.NewRecorder()
	m.deploy(w, r)
	if w.Code != 422 || !strings.Contains(w.Body.String(), "token GitHub") {
		t.Fatal(w.Code, w.Body.String())
	}
	in.GithubToken = "token-uji-panjang-112-abcdefghij"
	b, _ = json.Marshal(in)
	r = httptest.NewRequest("POST", "/_core/deployments/validate", bytes.NewReader(b))
	w = httptest.NewRecorder()
	m.deploy(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "diunduh otomatis") {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestQucloudFreshDotEnv109(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := qucloudFake108(t, state)
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "qucloud", Port: 18085, AdminName: "Admin Uji", AdminEmail: "admin@example.org", InitialPassword: "kata-sandi-admin-15"}
	nativeDeploy(t, m, in)
	defer killNative108(t, home)
	dotEnv, e1 := os.ReadFile(home + "/qucloud/.env")
	configEnv, e2 := os.ReadFile(home + "/qucloud/config/env")
	if e1 != nil || e2 != nil || string(dotEnv) != string(configEnv) {
		t.Fatal("env tidak selaras", e1, e2)
	}
	for _, path := range []string{home + "/qucloud/.env", home + "/qucloud/config/env"} {
		if st, e := os.Stat(path); e != nil || st.Mode().Perm() != 0600 {
			t.Fatal("mode", path, e)
		}
	}
	if !strings.Contains(string(dotEnv), "STORAGE_LOCAL_DIR="+home+"/qucloud/storage") || !strings.Contains(string(dotEnv), "HL_QC_PORT=18085") {
		t.Fatal(string(dotEnv))
	}
	res, e := http.Get("http://127.0.0.1:18085/")
	if e != nil {
		t.Fatal(e)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || !strings.Contains(string(body), "Qucloud") {
		t.Fatal("UI port pilihan", res.StatusCode, string(body))
	}
	res, e = http.Get("http://127.0.0.1:18085/healthz")
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("healthz", res.StatusCode)
	}
}
