package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const ovpnPlain96 = "client\nproto udp\nremote vpn-baru.example.com 1194\n"

const ovpnAuth96 = "client\nproto udp\nremote vpn-auth.example.com 1194\nauth-user-pass\n<key>\nENCRYPTED\n</key>\n"

func write96(t *testing.T, path, data string) {
	t.Helper()
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
}

func absent96(t *testing.T, path string) {
	t.Helper()
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatalf("kredensial lama masih ada: %s", path)
	}
}

func TestNativeReplaceStaleCredentials96(t *testing.T) {
	dir := t.TempDir()
	s := &server{dir: dir, stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	write96(t, s.ovpn("vpn96"), ovpnPlain96)
	write96(t, s.file("vpn96", ".auth"), "user-lama\npass-lama\n")
	write96(t, s.file("vpn96", ".pass"), "frasa-lama\n")
	replace := func(raw string) int {
		r := httptest.NewRequest("PUT", "/tunnels/vpn96/config", strings.NewReader(raw))
		r.SetPathValue("name", "vpn96")
		code, _ := s.replace(httptest.NewRecorder(), r)
		return code
	}
	if code := replace(body74(map[string]string{"proto": "openvpn", "config": ovpnPlain96})); code != 0 {
		t.Fatalf("replace config polos ditolak: %d", code)
	}
	absent96(t, s.file("vpn96", ".auth"))
	absent96(t, s.file("vpn96", ".pass"))
	if code := replace(body74(map[string]string{"proto": "openvpn", "config": ovpnAuth96, "username": "user-baru", "password": "pass-baru", "passphrase": "frasa-baru"})); code != 0 {
		t.Fatalf("replace config auth ditolak: %d", code)
	}
	if data, _ := os.ReadFile(s.file("vpn96", ".auth")); string(data) != "user-baru\npass-baru\n" {
		t.Fatalf(".auth baru salah: %q", data)
	}
	if data, _ := os.ReadFile(s.file("vpn96", ".pass")); string(data) != "frasa-baru\n" {
		t.Fatalf(".pass baru salah: %q", data)
	}
	if code := replace(body74(map[string]string{"proto": "openvpn", "config": ovpnPlain96})); code != 0 {
		t.Fatalf("replace kembali ke config polos ditolak: %d", code)
	}
	absent96(t, s.file("vpn96", ".auth"))
	absent96(t, s.file("vpn96", ".pass"))
}

func TestNativeCreateStaleCredentials96(t *testing.T) {
	dir := t.TempDir()
	s := &server{dir: dir, stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	write96(t, s.file("baru96", ".auth"), "user-yatim\npass-yatim\n")
	write96(t, s.file("baru96", ".pass"), "frasa-yatim\n")
	raw := body74(map[string]string{"name": "baru96", "proto": "openvpn", "config": ovpnPlain96})
	if code, _ := s.create(httptest.NewRecorder(), httptest.NewRequest("POST", "/tunnels", strings.NewReader(raw))); code != 0 {
		t.Fatalf("create config polos ditolak: %d", code)
	}
	absent96(t, s.file("baru96", ".auth"))
	absent96(t, s.file("baru96", ".pass"))
}
