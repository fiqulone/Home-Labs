package httpapi

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestVaultwardenHTTPSLokal134(t *testing.T) {
	m := &module{auth: &auth{dir: t.TempDir()}}
	ip := net.ParseIP("192.168.1.8")
	cert, ok := m.localCertificate(ip)
	if !ok || cert.Leaf == nil {
		t.Fatal("sertifikat lokal")
	}
	if cert.Leaf.VerifyHostname("192.168.1.8") != nil {
		t.Fatal("SAN IP LAN")
	}
	pool := x509.NewCertPool()
	caPEM, err := os.ReadFile(m.dir + "/local-ca.crt")
	if err != nil || !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("CA lokal tersimpan")
	}
	if _, err := cert.Leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: "192.168.1.8", KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(m.dir + "/local-ca.key")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("kunci CA privat")
	}
	again, ok := m.localCertificate(ip)
	if !ok || string(again.Certificate[1]) != string(cert.Certificate[1]) {
		t.Fatal("CA dipakai ulang")
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			t.Error("bukan TLS")
		}
		w.Write([]byte("ok"))
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	srv.StartTLS()
	defer srv.Close()
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, ServerName: "192.168.1.8"}}}
	resp, err := client.Get(srv.URL)
	if err != nil || resp.StatusCode != 200 {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !strings.Contains(templates["vaultwarden"].Note, "https://IP-lokal:port") || !strings.Contains(templates["vaultwarden"].Note, "Lanjutan") {
		t.Fatal("panduan HTTPS di form")
	}
}
