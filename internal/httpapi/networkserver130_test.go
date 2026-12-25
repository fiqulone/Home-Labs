package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestNetworkServerBukanVPNManager130(t *testing.T) {
	ns := nativeApps["networkserver"]
	vm := nativeApps["vpnmanager"]
	if len(ns.Names) == 0 || ns.Names[0] != "wgdash" || ns.Env != "HL_NETWORK_SERVER_BINARY" || ns.Unit != "homelabs-networkserver" {
		t.Fatalf("networkserver salah biner: %+v", ns)
	}
	if len(vm.Names) != 1 || vm.Names[0] != "rumah-vpn" || vm.Env != "HL_VPN_MANAGER_BINARY" || vm.Unit != "homelabs-vpnmanager" {
		t.Fatalf("vpnmanager salah biner: %+v", vm)
	}
	if ns.Port == 8787 || ns.Port == vm.Port {
		t.Fatalf("port bawaan networkserver bentrok: %d", ns.Port)
	}
	if !strings.Contains(ns.Note, "khusus konek") || !strings.Contains(ns.Note, "bukan VPN Manager") {
		t.Fatalf("deskripsi networkserver kurang jelas: %s", ns.Note)
	}
	apps, e := os.ReadFile("apps.json")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(apps), "\"id\": \"networkserver\",\n  \"name\": \"Network Server\"") {
		t.Fatal("nama katalog networkserver bukan Network Server")
	}
	if !strings.Contains(string(apps), "\"id\": \"vpnmanager\",\n  \"name\": \"VPN Manager\"") {
		t.Fatal("nama katalog vpnmanager bukan VPN Manager")
	}
}
