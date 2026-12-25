package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func fakeHost72(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	log := bin + "/calls"
	script := "#!/bin/sh\n" +
		"printf '%s %s\\n' \"$0\" \"$*\" >> \"$HL_FAKE_LOG\"\n" +
		"case \"$HL_FAKE_MODE\" in\n" +
		"deny) echo 'Interactive authentication required. canary72' >&2; exit 1;;\n" +
		"fail) echo 'Failed to connect to bus canary72' >&2; exit 1;;\n" +
		"sleep) exec /bin/sleep 5;;\n" +
		"esac\n" +
		"exit 0\n"
	for _, name := range []string{"systemctl", "hostnamectl"} {
		if os.WriteFile(bin+"/"+name, []byte(script), 0755) != nil {
			t.Fatal(name)
		}
	}
	t.Setenv("HL_FAKE_LOG", log)
	t.Setenv("HL_FAKE_MODE", "deny")
	t.Setenv("PATH", bin)
	return log
}
func panel72(t *testing.T) (string, *module, *http.ServeMux) {
	t.Helper()
	dir, home := t.TempDir(), t.TempDir()
	a := &auth{dir: dir, sessions: map[string]time.Time{"tab": time.Now().Add(10 * time.Minute)}}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", home)
	m.proof["tab"] = time.Now().Add(2 * time.Minute)
	return dir, m, mux
}
func call72(mux *http.ServeMux, method, path, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "tab"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}
func calls72(t *testing.T, log string) string {
	t.Helper()
	b, e := os.ReadFile(log)
	if e != nil && !os.IsNotExist(e) {
		t.Fatal(e)
	}
	return string(b)
}

func TestPowerDenied72(t *testing.T) {
	log := fakeHost72(t)
	dir, m, mux := panel72(t)
	host, e := os.Hostname()
	if e != nil || host == "" {
		t.Fatal("hostname")
	}
	t.Setenv("HL_POWER", "1")
	good := fmt.Sprintf(`{"hostname":%q}`, host)
	for _, path := range []string{"/_core/system/restart", "/_core/system/shutdown"} {
		code, body := call72(mux, "POST", path, good)
		if code != 503 || !strings.Contains(body, "izin sistem (polkit)") || !strings.Contains(body, "server tetap berjalan") || strings.Contains(body, "canary72") || strings.Contains(body, "Interactive authentication") {
			t.Fatal(path, code, body)
		}
	}
	rows := []obj{}
	if !readJSON(dir+"/activities", &rows) || len(rows) != 2 {
		t.Fatal("aktivitas penolakan", rows)
	}
	for _, row := range rows {
		if row["action"] != "Permintaan daya ditolak host" {
			t.Fatal("penolakan tercatat sebagai sukses", rows)
		}
	}
	if !time.Now().Before(m.proof["tab"]) {
		t.Fatal("verifikasi segar habis padahal daya ditolak")
	}
	if got := calls72(t, log); strings.Count(got, "--no-block --no-ask-password") != 2 || !strings.Contains(got, "reboot") || !strings.Contains(got, "poweroff") {
		t.Fatal("panggilan systemctl", got)
	}
	t.Setenv("HL_FAKE_MODE", "fail")
	if code, body := call72(mux, "POST", "/_core/system/restart", good); code != 503 || !strings.Contains(body, "gagal dijalankan host") || strings.Contains(body, "polkit") || strings.Contains(body, "canary72") {
		t.Fatal("gagal umum", code, body)
	}
	t.Setenv("PATH", t.TempDir())
	if code, body := call72(mux, "POST", "/_core/system/restart", good); code != 503 || !strings.Contains(body, "gagal dijalankan host") {
		t.Fatal("systemctl hilang", code, body)
	}
	rows = []obj{}
	if !readJSON(dir+"/activities", &rows) || len(rows) != 4 {
		t.Fatal("aktivitas gagal umum", rows)
	}
	for _, row := range rows {
		if row["action"] != "Permintaan daya ditolak host" {
			t.Fatal("gagal umum tercatat sebagai sukses", rows)
		}
	}
}

func TestPowerSuccessConsumesProof72(t *testing.T) {
	log := fakeHost72(t)
	dir, m, mux := panel72(t)
	host, _ := os.Hostname()
	t.Setenv("HL_POWER", "1")
	t.Setenv("HL_FAKE_MODE", "ok")
	good := fmt.Sprintf(`{"hostname":%q}`, host)
	if code, body := call72(mux, "POST", "/_core/system/restart", good); code != 202 {
		t.Fatal("restart", code, body)
	}
	rows := []obj{}
	if !readJSON(dir+"/activities", &rows) || len(rows) != 1 || rows[0]["action"] != "Permintaan mulai ulang server" {
		t.Fatal("aktivitas sukses", rows)
	}
	if _, ok := m.proof["tab"]; ok {
		t.Fatal("verifikasi segar tidak habis sesudah sukses")
	}
	before := calls72(t, log)
	if code, _ := call72(mux, "POST", "/_core/system/shutdown", good); code != 403 || calls72(t, log) != before {
		t.Fatal("putar ulang verifikasi", code)
	}
	bin := strings.Split(os.Getenv("PATH"), ":")[0]
	if os.Chmod(bin, 0777) != nil {
		t.Fatal("chmod")
	}
	defer os.Chmod(bin, 0700)
	m.proof["tab"] = time.Now().Add(2 * time.Minute)
	if code, body := call72(mux, "POST", "/_core/system/restart", good); code != 503 || calls72(t, log) != before || strings.Contains(body, "canary72") {
		t.Fatal("PATH world-writable", code, body)
	}
}

func TestHostnameDenied72(t *testing.T) {
	log := fakeHost72(t)
	dir, m, mux := panel72(t)
	host, _ := os.Hostname()
	t.Setenv("HL_HOSTNAME", "1")
	payload := func(name, server string) string {
		return fmt.Sprintf(`{"backupRetention":7,"theme":"night","serverName":%q,"zone":"Asia/Jakarta","unit":"Celsius","clock":"24 jam","timeout":30,"alerts":{"access":true,"updates":false,"storage":true,"container":true,"backup":true},"hostname":%q}`, server, name)
	}
	code, body := call72(mux, "PATCH", "/_core/settings", payload("nama-baru-72", "Belum Tersimpan"))
	if code != 503 || !strings.Contains(body, "izin sistem (polkit)") || !strings.Contains(body, "tidak berubah") || strings.Contains(body, "canary72") {
		t.Fatal("hostname ditolak", code, body)
	}
	if _, e := os.Lstat(dir + "/preferences"); !os.IsNotExist(e) {
		t.Fatal("preferensi berubah padahal hostname ditolak", e)
	}
	if !time.Now().Before(m.proof["tab"]) {
		t.Fatal("verifikasi segar habis padahal hostname ditolak")
	}
	t.Setenv("HL_FAKE_MODE", "ok")
	if code, body := call72(mux, "PATCH", "/_core/settings", payload("nama-baru-72", "Sudah Tersimpan")); code != 200 {
		t.Fatal("hostname sukses", code, body)
	}
	if prefs(dir).ServerName != "Sudah Tersimpan" {
		t.Fatal("preferensi sukses", prefs(dir))
	}
	if _, ok := m.proof["tab"]; ok {
		t.Fatal("verifikasi segar tidak habis sesudah hostname sukses")
	}
	if got := calls72(t, log); strings.Count(got, "set-hostname nama-baru-72") != 2 {
		t.Fatal("panggilan hostnamectl", got)
	}
	t.Setenv("HL_HOSTNAME", "")
	t.Setenv("HL_FAKE_MODE", "deny")
	before := calls72(t, log)
	if code, body := call72(mux, "PATCH", "/_core/settings", payload(host, "Noop Hostname")); code != 200 || calls72(t, log) != before {
		t.Fatal("hostname sama harus no-op tanpa izin host", code, body)
	}
	if code, body := call72(mux, "PATCH", "/_core/settings", payload("nama-lain-72", "Tidak Tersimpan")); code != 403 || !strings.Contains(body, "Verifikasi ulang untuk mengubah hostname") {
		t.Fatal("pesan verifikasi hostname", code, body)
	}
	m.proof["tab"] = time.Now().Add(2 * time.Minute)
	if code, body := call72(mux, "PATCH", "/_core/settings", payload("nama-lain-72", "Tidak Tersimpan")); code != 403 || !strings.Contains(body, "belum diizinkan operator") || prefs(dir).ServerName != "Noop Hostname" {
		t.Fatal("izin operator mati", code, body, prefs(dir))
	}
}

func TestHostCommandTimeout72(t *testing.T) {
	fakeHost72(t)
	t.Setenv("HL_FAKE_MODE", "sleep")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	e := runHostCommand(ctx, "systemctl", "--no-block", "--no-ask-password", "reboot")
	if e == nil || !hostTimeout(e) || hostDenied(e) || time.Since(start) > 3*time.Second {
		t.Fatal("timeout", e, time.Since(start))
	}
}
