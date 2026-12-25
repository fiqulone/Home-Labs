package main

import (
	"net"
	"strings"
	"testing"
)

func TestSanitizeStripsTableFwMark132(t *testing.T) {
	cfg := "[Interface]\nPrivateKey = abc\nAddress = 10.8.0.2/32\nTable = off\nFwMark = off\nDNS = 1.1.1.1\n[Peer]\nPublicKey = def\nEndpoint = 203.0.113.7:51820\nAllowedIPs = 0.0.0.0/0, ::/0\n"
	out, err := sanitize(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"Table", "FwMark", "DNS"} {
		if strings.Contains(out, banned) {
			t.Fatal(banned, out)
		}
	}
	if !strings.Contains(out, "PersistentKeepalive = 25") {
		t.Fatal(out)
	}
	again, err := sanitize(out)
	if err != nil || strings.Count(again, "PostUp") != strings.Count(out, "PostUp") {
		t.Fatal(err, again)
	}
}

func TestCoveredByAllowed132(t *testing.T) {
	if !coveredByAllowed(net.ParseIP("203.0.113.7"), "0.0.0.0/0, ::/0") {
		t.Fatal("default route harus mencakup endpoint")
	}
	if coveredByAllowed(net.ParseIP("203.0.113.7"), "10.8.0.0/24") {
		t.Fatal("subnet tunnel saja tidak mencakup endpoint")
	}
	if !coveredByAllowed(net.ParseIP("2001:db8::1"), "::/0") {
		t.Fatal("ipv6 default harus mencakup endpoint")
	}
}

func TestLoopSuspect132(t *testing.T) {
	if !loopSuspect(90<<20, 2<<10, 5) {
		t.Fatal("unggah meledak tanpa unduhan harus terdeteksi")
	}
	if loopSuspect(90<<20, 2<<20, 5) {
		t.Fatal("unggah dengan ACK unduhan normal tidak boleh diputus")
	}
	if loopSuspect(1<<20, 0, 5) {
		t.Fatal("trafik kecil tidak boleh diputus")
	}
}
