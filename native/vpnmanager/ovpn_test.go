package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestOvpn(t *testing.T) {
	d := t.TempDir()
	t.Setenv("OVPN_DIR", d)
	t.Setenv("OVPN_ENDPOINT", "vpn.domain.com:1194")
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "ca"}, NotAfter: time.Now().AddDate(1, 0, 0), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, _ := x509.CreateCertificate(rand.Reader, ca, ca, &k.PublicKey, k)
	priv, _ := x509.MarshalPKCS8PrivateKey(k)
	os.WriteFile(d+"/ca.crt", []byte(pemText("CERTIFICATE", der)), 0o600)
	os.WriteFile(d+"/ca.key", []byte(pemText("PRIVATE KEY", priv)), 0o600)
	os.WriteFile(d+"/tc.key", []byte("tc\n"), 0o600)
	os.Mkdir(d+"/ccd", 0o755)
	st, _ := openStore(d + "/d.json")
	st.AddPeer(Peer{Key: "a", User: "andi"})
	st.AddPeer(Peer{Key: "b", User: "budi", Quota: 1, OVQuota: 5})
	m := newMonitor("wg0", "", st, time.UTC)
	os.WriteFile(d+"/nft", []byte("#!/bin/sh\necho '{}'\n"), 0o700)
	t.Setenv("PATH", d+":"+os.Getenv("PATH"))
	t.Setenv("OVPN_SOCK", d+"/s")
	if err := m.SetOvpn("b", true); err != nil {
		t.Fatal(err)
	}
	b, _ := m.find("b")
	st.Meter(b.OVPNCN, "b", counter{2, 1, 9}, time.Now())
	m.syncOvpn()
	st.Meter(b.OVPNCN, "b", counter{2, 1, 9}, time.Now())
	if b, _ = m.find("b"); b.OVUsed != 3 || b.Used != 0 {
		t.Fatal("hitung ganda/kuota tercampur", b.OVUsed, b.Used)
	}
	st.Update("b", func(o *Peer) { o.Used = o.Quota })
	m.syncOvpn()
	if _, err := os.Stat(d + "/ccd/" + b.OVPNCN); err != nil {
		t.Fatal("kuota WireGuard habis tidak boleh memutus OpenVPN")
	}
	st.Meter(b.OVPNCN, "b", counter{4, 4, 9}, time.Now())
	m.syncOvpn()
	if _, err := os.Stat(d + "/ccd/" + b.OVPNCN); err == nil {
		t.Fatal("kuota habis harus diputus")
	}
	if r := guardRules("x", 1, "10.8.0.2"); !strings.Contains(r, "10.8.0.2") || strings.Contains(r, "10.9.0.2") {
		t.Fatal("nft WireGuard harus hanya IP WireGuard")
	}
	if r := guardRules("y", 1, "10.9.0.2"); !strings.Contains(r, "10.9.0.2") || strings.Contains(r, "10.8.0.2") {
		t.Fatal("nft OpenVPN harus hanya IP OpenVPN")
	}
	if err := m.SetOvpn("a", true); err != nil {
		t.Fatal(err)
	}
	p, _ := m.find("a")
	_, rest, _ := strings.Cut(p.OVPNConf, "<cert>\n")
	block, _ := pem.Decode([]byte(rest))
	cert, _ := x509.ParseCertificate(block.Bytes)
	root, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(root)
	if _, err := cert.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d + "/ccd/" + p.OVPNCN); err != nil {
		t.Fatal("ccd tidak dibuat")
	}
	s := newServer(m, st, nil, "admin", "x")
	s.sessions["sb"] = session{"b", time.Now().Add(time.Hour)}
	r := httptest.NewRequest("GET", "/api/ovpn?key=a", nil)
	r.Header.Set("Cookie", "sid=sb")
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("IDOR ovpn", w.Code)
	}
	m.SetOvpn("a", false)
	if _, err := os.Stat(d + "/ccd/" + p.OVPNCN); err == nil {
		t.Fatal("akses belum dicabut")
	}
}

func TestQuotaSplitMigration(t *testing.T) {
	d := t.TempDir()
	path := d + "/d.json"
	os.WriteFile(path, []byte(`{"Peers":[{"Key":"a","User":"andi","Quota":100,"Used":40}],"Usage":{},"Counters":{}}`), 0o600)
	st, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	p := st.Peers()[0]
	if p.Quota != 100 || p.Used != 40 || p.OVQuota != 100 || p.OVUsed != 0 || !p.QuotaSplit {
		t.Fatal("migrasi kuota lama salah", p.Quota, p.Used, p.OVQuota, p.OVUsed)
	}
	st2, _ := openStore(path)
	if p2 := st2.Peers()[0]; p2.OVQuota != 100 {
		t.Fatal("migrasi tidak persisten")
	}
}
