package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMeterBeforeRevoke109(t *testing.T) {
	st, err := openStore(filepath.Join(t.TempDir(), "data.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddPeer(Peer{Key: "k1", Name: "Uji", IP: "10.8.0.2", Quota: 1000}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	st.Record("k1", counter{Rx: 100, Tx: 200, Handshake: now.Unix()}, 200, 100, now)
	m := newMonitor("wguji", t.TempDir(), st, time.UTC)
	m.meterWireGuard([]livePeer{{Key: "k1", IP: "10.8.0.2", Rx: 600, Tx: 900, Handshake: now.Unix()}}, now)
	peer, err := m.find("k1")
	if err != nil {
		t.Fatal(err)
	}
	if peer.Used != 1000 || !peer.Over() {
		t.Fatal("used", peer.Used)
	}
	if peer.TotalDown != 900 || peer.TotalUp != 600 {
		t.Fatal("total delta terakhir hilang", peer.TotalDown, peer.TotalUp)
	}
	down, up := st.Sum("k1", now.Unix()-3600, now.Unix()+3600)
	if down != 900 || up != 600 {
		t.Fatal("usage delta terakhir hilang", down, up)
	}
}

func TestGuardPrefixInstance109(t *testing.T) {
	t.Setenv("GUARD_PREFIX", "rvpn18088_")
	if !ownGuardTable("rvpn18088_10_8_0_2_1_wg") {
		t.Fatal("tabel sendiri ditolak")
	}
	if ownGuardTable("rvpn_10_8_0_2_1_wg") || ownGuardTable("rvpn9999_10_8_0_2_1_wg") {
		t.Fatal("tabel instance lain dianggap sendiri")
	}
	t.Setenv("GUARD_PREFIX", "Tidak Valid!")
	if guardPrefix() != "rvpn_" {
		t.Fatal("prefix tidak valid tidak jatuh ke bawaan")
	}
}

func TestOvpnSubnet109(t *testing.T) {
	t.Setenv("OVPN_SUBNET", "10.20.30.0/24")
	ip, err := ovpnAllocIP(map[string]bool{"10.20.30.2": true})
	if err != nil || ip != "10.20.30.3" || ovpnNetmask() != "255.255.255.0" {
		t.Fatal(ip, err, ovpnNetmask())
	}
	t.Setenv("OVPN_SUBNET", "bukan-cidr")
	if _, err := ovpnAllocIP(map[string]bool{}); err == nil {
		t.Fatal("subnet tidak valid diterima")
	}
}

func TestOpenvpnTemplate109(t *testing.T) {
	body, err := os.ReadFile("openvpn-server.conf.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ccd-exclusive", "ifconfig-pool-persist", "management ", "client-config-dir", "ca ", "tls-crypt"} {
		if !strings.Contains(string(body), want) {
			t.Fatal("template kurang", want)
		}
	}
}
