package httpapi

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestOpenUDPFirewallPanelScoped(t *testing.T) {
	orig := panelPrivRunner
	defer func() { panelPrivRunner = orig }()
	var calls [][]string
	tableExists := false
	panelPrivRunner = func(ctx context.Context, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{}, args...))
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "list table") && !tableExists {
			return nil, errors.New("tidak ada")
		}
		if strings.Contains(joined, "add table") {
			tableExists = true
		}
		return []byte("table inet wgdash_wgs0 { chain input { udp dport 51821 accept } }"), nil
	}
	status := openUDPFirewall(context.Background(), "wgs0", 51821)
	if !strings.Contains(status, "dibuka panel") {
		t.Fatal(status)
	}
	status = openUDPFirewall(context.Background(), "wgs0", 51821)
	if !strings.Contains(status, "sudah terbuka") {
		t.Fatal("kedua harus idempoten", status)
	}
	for _, call := range calls {
		joined := strings.Join(call, " ")
		if strings.Contains(joined, "flush") || strings.Contains(joined, "policy drop") {
			t.Fatal("perintah firewall panel tidak aman", joined)
		}
		if call[0] == "nft" && !strings.Contains(joined, "wgdash_wgs0") {
			t.Fatal("panel menyentuh tabel lain", joined)
		}
	}
	calls = nil
	status = openUDPFirewall(context.Background(), "wg0;rm", 51821)
	if !strings.Contains(status, "tidak valid") || len(calls) != 0 {
		t.Fatal("input jahat harus ditolak tanpa eksekusi", status, calls)
	}
	status = openUDPFirewall(context.Background(), "wgs0", 80)
	if !strings.Contains(status, "tidak valid") || len(calls) != 0 {
		t.Fatal("port istimewa harus ditolak tanpa eksekusi", status, calls)
	}
}

func TestOpenUDPFirewallPanelHonestFailure(t *testing.T) {
	orig := panelPrivRunner
	defer func() { panelPrivRunner = orig }()
	panelPrivRunner = func(ctx context.Context, args ...string) ([]byte, error) {
		return nil, errors.New("izin ditolak")
	}
	status := openUDPFirewall(context.Background(), "wgs0", 51821)
	if !strings.Contains(status, "belum bisa dibuka panel") || !strings.Contains(status, "sudoers sempit") {
		t.Fatal("kegagalan harus jujur dan memberi jalan keluar", status)
	}
}
