package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const wg74 = "[Interface]\nPrivateKey = kunci74\nAddress = 10.9.0.2/32\n[Peer]\nPublicKey = publik74\nEndpoint = 1.2.3.4:51820\nAllowedIPs = 10.9.0.0/24\n"

func body74(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestNativeLoginTrailingJSON74(t *testing.T) {
	dir := t.TempDir()
	a := newAuth(dir)
	if e := os.WriteFile(filepath.Join(dir, "password"), []byte(hashPassword("password-74")+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	valid := `{"password":"password-74"}`
	for _, raw := range []string{valid + `{}`, valid + " sampah"} {
		w := httptest.NewRecorder()
		a.login(w, httptest.NewRequest("POST", "/login", strings.NewReader(raw)))
		if w.Code != 400 {
			t.Fatalf("login ekor diterima: %q -> %d", raw, w.Code)
		}
	}
	w := httptest.NewRecorder()
	a.login(w, httptest.NewRequest("POST", "/login", strings.NewReader(valid)))
	if w.Code != 200 {
		t.Fatalf("login sah ditolak: %d %s", w.Code, w.Body.String())
	}
}

func TestNativeCreateTrailingJSON74(t *testing.T) {
	dir := t.TempDir()
	s := &server{dir: dir, stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	create := func(name, raw string) int {
		w := httptest.NewRecorder()
		code, _ := s.create(w, httptest.NewRequest("POST", "/tunnels", strings.NewReader(raw)))
		_ = name
		return code
	}
	valid := body74(map[string]string{"name": "sah74", "proto": "wireguard", "config": wg74})
	if code := create("ekor74", body74(map[string]string{"name": "ekor74", "proto": "wireguard", "config": wg74})+`{}`); code != 400 {
		t.Fatalf("create ekor diterima: %d", code)
	}
	if code := create("sampah74", body74(map[string]string{"name": "sampah74", "proto": "wireguard", "config": wg74})+" sampah"); code != 400 {
		t.Fatalf("create sampah diterima: %d", code)
	}
	for _, name := range []string{"ekor74", "sampah74"} {
		if _, e := os.Stat(s.conf(name)); !os.IsNotExist(e) {
			t.Fatalf("config %s tercipta dari request berekor", name)
		}
	}
	if code := create("sah74", valid); code != 0 {
		t.Fatalf("create sah ditolak: %d", code)
	}
}

func TestNativeReplaceTrailingJSON74(t *testing.T) {
	dir := t.TempDir()
	s := &server{dir: dir, stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	if e := os.WriteFile(s.conf("sah74"), []byte(wg74), 0600); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(s.conf("sah74"))
	replace := func(raw string) int {
		r := httptest.NewRequest("PUT", "/tunnels/sah74", strings.NewReader(raw))
		r.SetPathValue("name", "sah74")
		code, _ := s.replace(httptest.NewRecorder(), r)
		return code
	}
	changed := body74(map[string]string{"proto": "wireguard", "config": strings.Replace(wg74, "publik74", "publik-baru74", 1)})
	if code := replace(changed + `{"proto":"openvpn"}`); code != 400 {
		t.Fatalf("replace ekor diterima: %d", code)
	}
	if code := replace(changed + " sampah"); code != 400 {
		t.Fatalf("replace sampah diterima: %d", code)
	}
	if after, _ := os.ReadFile(s.conf("sah74")); string(after) != string(before) {
		t.Fatal("config berubah oleh replace berekor")
	}
	if code := replace(changed); code != 0 {
		t.Fatalf("replace sah ditolak: %d", code)
	}

}

func TestNativeCredentialsTrailingJSON74(t *testing.T) {
	dir := t.TempDir()
	s := &server{dir: dir, stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	if e := os.WriteFile(s.ovpn("vpn74"), []byte("client\n"), 0600); e != nil {
		t.Fatal(e)
	}
	credentials := func(raw string) int {
		r := httptest.NewRequest("PUT", "/tunnels/vpn74/credentials", strings.NewReader(raw))
		r.SetPathValue("name", "vpn74")
		code, _ := s.credentials(httptest.NewRecorder(), r)
		return code
	}
	cred := `{"username":"user74","password":"pass74"}`
	if code := credentials(cred + `{}`); code != 400 {
		t.Fatalf("credentials ekor diterima: %d", code)
	}
	if code := credentials(cred + " sampah"); code != 400 {
		t.Fatalf("credentials sampah diterima: %d", code)
	}
	if _, e := os.Stat(s.file("vpn74", ".auth")); !os.IsNotExist(e) {
		t.Fatal(".auth tercipta dari request berekor")
	}
	if code := credentials(cred); code != 0 {
		t.Fatalf("credentials sah ditolak: %d", code)
	}
}
