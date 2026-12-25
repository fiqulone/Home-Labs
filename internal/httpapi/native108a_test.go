package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQucloudAccessValid108(t *testing.T) {
	base := installRequest{AppID: "qucloud", Port: 18082, AdminName: "Admin Uji", AdminEmail: "admin@example.org", InitialPassword: "kata-sandi-admin-15"}
	cases := []struct {
		mutate func(*installRequest)
		want   bool
	}{
		{func(in *installRequest) {}, true},
		{func(in *installRequest) { in.AccessMode = "http" }, true},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "cloud.example.org" }, true},
		{func(in *installRequest) { in.AccessMode = "https" }, false},
		{func(in *installRequest) { in.AccessMode = "http"; in.Domain = "cloud.example.org" }, false},
		{func(in *installRequest) { in.AccessMode = "ftp"; in.Domain = "cloud.example.org" }, false},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "https://cloud.example.org" }, false},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "cloud" }, false},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "-cloud.example.org" }, false},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "cloud_.example.org" }, false},
		{func(in *installRequest) { in.AccessMode = "https"; in.Domain = "cloud.example.org:8443" }, false},
		{func(in *installRequest) { in.GithubToken = "github_pat_uji108tokenautoupdate" }, true},
		{func(in *installRequest) { in.GithubToken = "pendek" }, false},
		{func(in *installRequest) { in.GithubToken = "token dengan spasi panjang sekali" }, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://example.org/paket.qcmig?sig=abc"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, true},
		{func(in *installRequest) {
			in.MigrationURL = "http://example.org/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://user:pass@example.org/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://127.0.0.1/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://192.168.1.10/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://localhost/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://example.org/paket.qcmig"
			in.MigrationFile = "/tmp/paket.qcmig"
			in.MigrationPassphrase = "passphrase-paket-12"
		}, false},
		{func(in *installRequest) {
			in.MigrationURL = "https://example.org/paket.qcmig"
			in.MigrationPassphrase = "pendek"
		}, false},
	}
	for i, c := range cases {
		in := base
		c.mutate(&in)
		if got := in.nativeValid("qucloud"); got != c.want {
			t.Fatal(i, in.AccessMode, in.Domain, in.MigrationURL, got, c.want)
		}
	}
	network := installRequest{AppID: "networkserver", Port: 18787, InitialPassword: "admin-network-1", GithubToken: "github_pat_uji108tokenautoupdate"}
	if network.nativeValid("networkserver") {
		t.Fatal("token GitHub diterima untuk networkserver")
	}
}

func TestQucloudTargetEnv108(t *testing.T) {
	httpEnv := strings.Join(qucloudTargetEnv("/tidak/ada/qucloud", "/srv/qucloud", "/srv/qucloud/data/storage", installRequest{Port: 18082}), "\n")
	if !strings.Contains(httpEnv, "APP_ORIGIN=http://127.0.0.1:18082") || !strings.Contains(httpEnv, "COOKIE_SECURE=false") || strings.Contains(httpEnv, "QC_GITHUB_TOKEN") {
		t.Fatal(httpEnv)
	}
	httpsEnv := strings.Join(qucloudTargetEnv("/tidak/ada/qucloud", "/srv/qucloud", "/srv/qucloud/data/storage", installRequest{Port: 18082, AccessMode: "https", Domain: "Cloud.Example.org", GithubToken: "github_pat_uji108tokenautoupdate"}), "\n")
	if !strings.Contains(httpsEnv, "APP_ORIGIN=https://cloud.example.org") || !strings.Contains(httpsEnv, "COOKIE_SECURE=true") || !strings.Contains(httpsEnv, "LISTEN_ADDR=127.0.0.1:28082") || !strings.Contains(httpsEnv, "QC_GITHUB_TOKEN=github_pat_uji108tokenautoupdate") {
		t.Fatal(httpsEnv)
	}
	first, second := secretKey(), secretKey()
	raw, e := base64.StdEncoding.DecodeString(first)
	if e != nil || len(raw) != 32 || first == second {
		t.Fatal("secretKey", len(raw), e)
	}
}

func qucloudFake108(t *testing.T, state string) string {
	t.Helper()
	return fakeNative(t, state, "qucloud", "if [ \"$1\" = admin ]; then cat > \"$HOME/admin-input\"; exit 0; fi\nif [ \"$1\" = migration ] && [ \"$2\" = verify ]; then test -n \"$QUCLOUD_MIGRATION_PASSPHRASE\" || exit 1; stat -c %a \"$4\" > \"$HOME/verify-mode\"; cat \"$4\" > \"$HOME/verify-content\"; exit 0; fi\nif [ \"$1\" = migration ] && [ \"$2\" = import ]; then mkdir -p \"$6/data\" \"$6/storage\"; printf 'db' > \"$6/data/qucloud.db\"; printf 'ENCRYPTION_KEYS=v1=tetap\\nCSRF_HMAC_KEY=tetap\\nAPP_ORIGIN=http://lama:1\\nCOOKIE_SECURE=false\\nSTORAGE_LOCAL_DIR=/lama/storage\\n' > \"$6/.env\"; exit 0; fi\nexec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"LISTEN_ADDR\"].split(\":\")[1])),type(\"H\",(http.server.BaseHTTPRequestHandler,),{\"do_GET\":lambda s:(s.send_response(200),s.end_headers(),s.wfile.write(b\"ok\")),\"log_message\":lambda *a:None})).serve_forever()'\n")
}

func killNative108(t *testing.T, home string) {
	t.Helper()
	if pid, e := os.ReadFile(home + "/qucloud/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}

func TestQucloudHTTPSFresh108(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := qucloudFake108(t, state)
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	token := "github_pat_uji108tokenautoupdate"
	in := installRequest{AppID: "qucloud", Port: 18082, AccessMode: "https", Domain: "Cloud.Example.org", GithubToken: token, AdminName: "Bang Fiqul", AdminEmail: "admin@example.org", InitialPassword: "kata-sandi-admin-15"}
	b, _ := json.Marshal(in)
	r := httptest.NewRequest("POST", "/_core/deployments/validate", bytes.NewReader(b))
	w := httptest.NewRecorder()
	m.deploy(w, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), token) || !strings.Contains(w.Body.String(), "https://cloud.example.org") {
		t.Fatal("validate", w.Code, w.Body.String())
	}
	nativeDeploy(t, m, in)
	defer killNative108(t, home)
	envPath := home + "/qucloud/config/env"
	env, e := os.ReadFile(envPath)
	if e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"APP_ORIGIN=https://cloud.example.org", "COOKIE_SECURE=true", "LISTEN_ADDR=127.0.0.1:28082", "QC_GITHUB_TOKEN=" + token, "ENCRYPTION_KEYS=v1=", "CSRF_HMAC_KEY="} {
		if !strings.Contains(string(env), want) {
			t.Fatal("env", want, string(env))
		}
	}
	if st, e := os.Stat(envPath); e != nil || st.Mode().Perm() != 0600 {
		t.Fatal("env mode", st, e)
	}
	installed, _ := os.ReadFile(state + "/installed-qucloud")
	if strings.Contains(string(installed), token) || !strings.Contains(string(installed), `"accessMode":"https"`) || !strings.Contains(string(installed), "cloud.example.org") {
		t.Fatal("installed", string(installed))
	}
	jobs, _ := filepath.Glob(state + "/job-*")
	for _, job := range jobs {
		raw, _ := os.ReadFile(job)
		if strings.Contains(string(raw), token) {
			t.Fatal("token di job", job)
		}
	}
	log, _ := os.ReadFile(home + "/qucloud/config/service.log")
	if strings.Contains(string(log), token) {
		t.Fatal("token di log layanan")
	}
}

func TestQucloudMigrationURL108(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := qucloudFake108(t, state)
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("paket-dari-link"))
	}))
	defer srv.Close()
	transport := srv.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, srv.Listener.Addr().String())
	}
	previous := migrationClient
	migrationClient = &http.Client{Transport: transport}
	previousLookup := migrationLookupIP
	migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	defer func() { migrationClient = previous; migrationLookupIP = previousLookup }()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	token := "github_pat_uji108tokenautoupdate"
	in := installRequest{AppID: "qucloud", Port: 18083, AccessMode: "https", Domain: "cloud.example.org", GithubToken: token, MigrationURL: "https://example.com:" + port + "/paket.qcmig?sig=rahasia-link-108", MigrationPassphrase: "passphrase-paket-12"}
	if !in.nativeValid("qucloud") {
		t.Fatal("migrationURL valid ditolak")
	}
	nativeDeploy(t, m, in)
	defer killNative108(t, home)
	mode, _ := os.ReadFile(state + "/verify-mode")
	content, _ := os.ReadFile(state + "/verify-content")
	if strings.TrimSpace(string(mode)) != "600" || string(content) != "paket-dari-link" {
		t.Fatal("unduhan sementara", string(mode), string(content))
	}
	left, _ := filepath.Glob(home + "/qucloud/config/.download-*.qcmig")
	if len(left) != 0 {
		t.Fatal("file sementara tertinggal", left)
	}
	envPath := home + "/qucloud/config/env"
	env, e := os.ReadFile(envPath)
	if e != nil || !regular(home+"/qucloud/data/qucloud.db") {
		t.Fatal("restore", e)
	}
	for _, want := range []string{"ENCRYPTION_KEYS=v1=tetap", "APP_ORIGIN=https://cloud.example.org", "COOKIE_SECURE=true", "LISTEN_ADDR=127.0.0.1:28083", "QC_GITHUB_TOKEN=" + token, "STORAGE_LOCAL_DIR=" + home + "/qucloud/storage"} {
		if !strings.Contains(string(env), want) {
			t.Fatal("env", want, string(env))
		}
	}
	if st, e := os.Stat(envPath); e != nil || st.Mode().Perm() != 0600 {
		t.Fatal("env mode", st, e)
	}
	for _, path := range []string{state + "/installed-qucloud", home + "/qucloud/config/service.log"} {
		raw, _ := os.ReadFile(path)
		if strings.Contains(string(raw), token) || strings.Contains(string(raw), "rahasia-link-108") {
			t.Fatal("rahasia bocor", path)
		}
	}
	jobs, _ := filepath.Glob(state + "/job-*")
	for _, job := range jobs {
		raw, _ := os.ReadFile(job)
		if strings.Contains(string(raw), token) || strings.Contains(string(raw), "rahasia-link-108") {
			t.Fatal("rahasia di job", job)
		}
	}
}

func TestDownloadQcmigReject108(t *testing.T) {
	dest := t.TempDir()
	if _, e := downloadQcmig(context.Background(), "http://example.org/paket.qcmig", dest); e == nil {
		t.Fatal("http diterima")
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/alih" {
			http.Redirect(w, r, "http://example.com/paket.qcmig", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	transport := srv.Client().Transport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, srv.Listener.Addr().String())
	}
	previous := migrationClient
	migrationClient = &http.Client{Transport: transport}
	previousLookup := migrationLookupIP
	migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("93.184.216.34")}, nil
	}
	defer func() { migrationClient = previous; migrationLookupIP = previousLookup }()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	for _, path := range []string{"/alih", "/tidak-ada.qcmig"} {
		if _, e := downloadQcmig(context.Background(), "https://example.com:"+port+path, dest); e == nil {
			t.Fatal("unduhan diterima", path)
		}
	}
	entries, _ := os.ReadDir(dest)
	if len(entries) != 0 {
		t.Fatal("file tertinggal", entries)
	}
}
