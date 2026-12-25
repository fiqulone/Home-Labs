package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/curve25519"
)

func testServer(t *testing.T) *server {
	t.Helper()
	return &server{dir: t.TempDir(), stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
}

func TestGenKeyPeerServer(t *testing.T) {
	priv, pub, err := genKey()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(priv)
	if err != nil || len(raw) != 32 {
		t.Fatal("private key bukan 32 byte base64")
	}
	if raw[0]&7 != 0 || raw[31]&128 != 0 || raw[31]&64 == 0 {
		t.Fatal("private key tidak ter-clamp seperti wg genkey")
	}
	want, err := curve25519.X25519(raw, curve25519.Basepoint)
	if err != nil || base64.StdEncoding.EncodeToString(want) != pub {
		t.Fatal("public key tidak cocok dengan private key")
	}
	priv2, _, _ := genKey()
	if priv == priv2 {
		t.Fatal("genkey menghasilkan kunci sama")
	}
}

func TestCreateServerPeerConfigAndRemove(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.createServer(rec, httptest.NewRequest("POST", "/api/server", strings.NewReader(`{"Name":"wgsuji","Address":"10.20.0.1/24","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899","DNS":"1.1.1.1"}`)))
	if rec.Code != 201 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	st, err := s.serverState()
	if err != nil || st.PublicKey == "" || st.PrivateKey == "" {
		t.Fatal("state server tidak tersimpan", err)
	}
	if info, _ := os.Stat(filepath.Join(s.serverDir(), "server.json")); info.Mode().Perm() != 0600 {
		t.Fatal("server.json harus 0600")
	}
	rec = httptest.NewRecorder()
	s.createServer(rec, httptest.NewRequest("POST", "/api/server", strings.NewReader(`{"Name":"lain","Address":"10.21.0.1/24","ListenPort":51898,"Endpoint":"vpn.contoh.id:51898"}`)))
	if rec.Code != 409 {
		t.Fatal("server kedua harus ditolak", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.addPeer(rec, httptest.NewRequest("POST", "/api/server/peers", strings.NewReader(`{"Name":"hp-uji"}`)))
	if rec.Code != 201 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	var created struct {
		Config string `json:"config"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &created) != nil {
		t.Fatal("respons peer bukan JSON")
	}
	for _, want := range []string{"[Interface]", "Address = 10.20.0.2/32", "DNS = 1.1.1.1", "[Peer]", "PublicKey = " + st.PublicKey, "Endpoint = vpn.contoh.id:51899", "AllowedIPs = 10.20.0.0/24", "PersistentKeepalive = 25"} {
		if !strings.Contains(created.Config, want) {
			t.Fatal("config klien kehilangan", want, created.Config)
		}
	}
	conf, _ := os.ReadFile(s.serverConf(st))
	if !strings.Contains(string(conf), "ListenPort = 51899") || !strings.Contains(string(conf), "# hp-uji") || !strings.Contains(string(conf), "AllowedIPs = 10.20.0.2/32") {
		t.Fatal("config server tidak memuat peer", string(conf))
	}
	rec = httptest.NewRecorder()
	s.addPeer(rec, httptest.NewRequest("POST", "/api/server/peers", strings.NewReader(`{"Name":"hp-uji"}`)))
	if rec.Code != 409 {
		t.Fatal("peer duplikat harus ditolak", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.addPeer(rec, httptest.NewRequest("POST", "/api/server/peers", strings.NewReader(`{"Name":"laptop","Address":"10.20.0.2"}`)))
	if rec.Code != 409 {
		t.Fatal("alamat peer duplikat harus ditolak", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.addPeer(rec, httptest.NewRequest("POST", "/api/server/peers", strings.NewReader(`{"Name":"laptop","ClientAllowedIPs":"0.0.0.0/0"}`)))
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), "10.20.0.3") {
		t.Fatal("peer kedua harus dapat alamat bebas berikutnya", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/server/peers/hp-uji/config", nil)
	req.SetPathValue("name", "hp-uji")
	s.peerConfig(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "hp-uji.conf") || rec.Body.String() != created.Config {
		t.Fatal("unduh config klien salah", rec.Code)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/api/server/peers/hp-uji", nil)
	req.SetPathValue("name", "hp-uji")
	s.removePeer(rec, req)
	if rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	st, _ = s.serverState()
	if len(st.Peers) != 1 || st.Peers[0].Name != "laptop" {
		t.Fatal("peer tidak terhapus dari state")
	}
	conf, _ = os.ReadFile(s.serverConf(st))
	if strings.Contains(string(conf), "hp-uji") {
		t.Fatal("peer terhapus masih ada di config server")
	}
	rec = httptest.NewRecorder()
	s.addPeer(rec, httptest.NewRequest("POST", "/api/server/peers", strings.NewReader(`{"Name":"hp-baru"}`)))
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), "10.20.0.2") {
		t.Fatal("alamat peer terhapus harus bisa dipakai lagi", rec.Code, rec.Body.String())
	}
}

func TestCreateServerValidation(t *testing.T) {
	cases := []string{
		`{"Name":"wg0;rm","Address":"10.20.0.1/24","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899"}`,
		`{"Name":"wgsuji","Address":"8.8.8.1/24","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899"}`,
		`{"Name":"wgsuji","Address":"10.20.0.0/24","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899"}`,
		`{"Name":"wgsuji","Address":"10.20.0.1/8","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899"}`,
		`{"Name":"wgsuji","Address":"10.20.0.1/24","ListenPort":80,"Endpoint":"vpn.contoh.id:80"}`,
		`{"Name":"wgsuji","Address":"10.20.0.1/24","ListenPort":51899,"Endpoint":"tanpa-port"}`,
		`{"Name":"wgsuji","Address":"10.20.0.1/24","ListenPort":51899,"Endpoint":"vpn.contoh.id:51899","DNS":"bukan-ip"}`,
	}
	for _, body := range cases {
		s := testServer(t)
		rec := httptest.NewRecorder()
		s.createServer(rec, httptest.NewRequest("POST", "/api/server", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatal("harus ditolak 400", body, rec.Code, rec.Body.String())
		}
		if _, err := s.serverState(); err == nil {
			t.Fatal("server tidak valid ikut tersimpan", body)
		}
	}
}

func TestFirewallCommandsScoped(t *testing.T) {
	orig := execPriv
	defer func() { execPriv = orig }()
	var calls [][]string
	tableExists := false
	execPriv = func(stdin string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{}, args...))
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "list table") && !tableExists {
			return nil, errors.New("tidak ada")
		}
		if strings.Contains(joined, "add table") {
			tableExists = true
		}
		if strings.Contains(joined, "delete table") {
			tableExists = false
		}
		return []byte("table inet wgdash_wgsuji { chain input { udp dport 51899 accept } }"), nil
	}
	status, err := firewallOpen("wgsuji", 51899)
	if err != nil || !strings.Contains(status, "nftables") {
		t.Fatal(status, err)
	}
	status, err = firewallOpen("wgsuji", 51899)
	if err != nil || !strings.Contains(status, "sudah terbuka") {
		t.Fatal("buka kedua harus idempoten", status, err)
	}
	if _, err := firewallClose("wgsuji", 51899); err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		joined := strings.Join(call, " ")
		if strings.Contains(joined, "flush") || strings.Contains(joined, "policy drop") {
			t.Fatal("perintah firewall tidak aman", joined)
		}
		if call[0] == "nft" && !strings.Contains(joined, "wgdash_wgsuji") {
			t.Fatal("nft menyentuh tabel lain", joined)
		}
	}
	if _, err := firewallOpen("wg0;rm", 51899); err == nil {
		t.Fatal("nama interface jahat harus ditolak")
	}
	if _, err := firewallOpen("wgsuji", 80); err == nil {
		t.Fatal("port istimewa harus ditolak")
	}
}

func TestFirewallFallbackIptables(t *testing.T) {
	orig := execPriv
	defer func() { execPriv = orig }()
	ruleExists := false
	execPriv = func(stdin string, args ...string) ([]byte, error) {
		if args[0] == "nft" {
			return nil, errors.New("nft tidak ada")
		}
		if args[1] == "-C" && !ruleExists {
			return nil, errors.New("tidak ada")
		}
		if args[1] == "-I" {
			ruleExists = true
		}
		if args[1] == "-D" {
			ruleExists = false
		}
		return nil, nil
	}
	status, err := firewallOpen("wgsuji", 51899)
	if err != nil || !strings.Contains(status, "iptables") {
		t.Fatal(status, err)
	}
	status, err = firewallOpen("wgsuji", 51899)
	if err != nil || !strings.Contains(status, "sudah terbuka") {
		t.Fatal("iptables kedua harus idempoten", status, err)
	}
	if _, err := firewallClose("wgsuji", 51899); err != nil || ruleExists {
		t.Fatal("aturan iptables milik sendiri harus terhapus", err)
	}
}

func TestRenderNATScoped(t *testing.T) {
	st := &wgServerState{Name: "wgsuji", Address: "10.20.0.1/24", ListenPort: 51899, PrivateKey: "k", NAT: true}
	conf := renderServerConf(st)
	for _, want := range []string{"net.ipv4.ip_forward=1", "wgdash_wgsuji_nat", "ip saddr 10.20.0.0/24 masquerade", "PostDown = nft delete table inet wgdash_wgsuji_nat"} {
		if !strings.Contains(conf, want) {
			t.Fatal("NAT kehilangan", want, conf)
		}
	}
	st.NAT = false
	if strings.Contains(renderServerConf(st), "masquerade") {
		t.Fatal("NAT mati tidak boleh menulis aturan masquerade")
	}
}
