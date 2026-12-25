package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployFirewallUFW125(t *testing.T) {
	t.Setenv("HL_PANEL_LAN_IP", "192.168.1.8")
	t.Setenv("HL_DEPLOY_FIREWALL", "")
	orig := deployFirewallRunner
	defer func() { deployFirewallRunner = orig }()
	rules := map[string]bool{"manual-8832": true}
	allows := 0
	deployFirewallRunner = func(ctx context.Context, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		switch {
		case joined == "ufw status":
			out := "Status: active\n"
			for rule := range rules {
				out += "8832/tcp ALLOW Anywhere # " + rule + "\n"
			}
			return []byte(out), nil
		case strings.HasPrefix(joined, "ufw allow"):
			allows++
			rules[args[len(args)-1]] = true
			return []byte("Rule added"), nil
		case strings.HasPrefix(joined, "ufw delete allow"):
			comment := args[len(args)-1]
			if !rules[comment] {
				return nil, errors.New("tidak ada")
			}
			delete(rules, comment)
			return []byte("Rule deleted"), nil
		}
		return nil, errors.New("perintah tidak dikenal: " + joined)
	}
	tmp := t.TempDir()
	m := &module{extensions: &extensions{}, auth: &auth{dir: tmp}, home: tmp}
	ports := []firewallPort{{8832, "tcp"}, {51821, "udp"}}
	record := m.openDeployFirewall(context.Background(), "layarrumah", ports)
	if record.Backend != "ufw" || record.Dest != "192.168.1.8" || len(record.Ports) != 2 || !strings.Contains(record.Status, "8832/tcp") {
		t.Fatalf("record salah: %+v", record)
	}
	again := m.openDeployFirewall(context.Background(), "layarrumah", ports)
	if allows != 2 || len(again.Ports) != 2 {
		t.Fatalf("buka ulang tidak idempoten: allows=%d %+v", allows, again)
	}
	closed := m.closeDeployFirewall(context.Background(), "layarrumah", record)
	if !strings.Contains(closed, "ditutup") || rules["homelabs-layarrumah-8832-tcp"] || !rules["manual-8832"] {
		t.Fatalf("tutup salah: %s %v", closed, rules)
	}
	if status := m.closeDeployFirewall(context.Background(), "layarrumah", record); status != "" {
		t.Fatalf("tutup ulang harus diam: %s", status)
	}
}

func TestDeployFirewallBackends125(t *testing.T) {
	t.Setenv("HL_PANEL_LAN_IP", "192.168.1.8")
	orig := deployFirewallRunner
	defer func() { deployFirewallRunner = orig }()
	for _, backend := range []string{"firewalld", "nftables", "iptables"} {
		t.Run(backend, func(t *testing.T) {
			t.Setenv("HL_DEPLOY_FIREWALL", backend)
			present := false
			deployFirewallRunner = func(ctx context.Context, args ...string) ([]byte, error) {
				joined := strings.Join(args, " ")
				switch {
				case strings.Contains(joined, "--query-rich-rule"):
					if present {
						return nil, nil
					}
					return nil, errors.New("tidak ada")
				case strings.Contains(joined, "--add-rich-rule"):
					present = true
					return nil, nil
				case strings.Contains(joined, "--remove-rich-rule"):
					present = false
					return nil, nil
				case strings.Contains(joined, "--reload"):
					return nil, nil
				case strings.HasPrefix(joined, "nft list table"), strings.HasPrefix(joined, "nft -a list table"):
					if !present {
						return nil, errors.New("tidak ada")
					}
					return []byte("tcp dport 8832 accept comment \"homelabs-demo-8832-tcp\" # handle 7\n"), nil
				case strings.HasPrefix(joined, "nft add table"), strings.HasPrefix(joined, "nft add chain"):
					return nil, nil
				case strings.HasPrefix(joined, "nft add rule"):
					present = true
					return nil, nil
				case strings.HasPrefix(joined, "nft delete rule"):
					present = false
					return nil, nil
				case strings.HasPrefix(joined, "iptables -C"):
					if present {
						return nil, nil
					}
					return nil, errors.New("tidak ada")
				case strings.HasPrefix(joined, "iptables -I"):
					present = true
					return nil, nil
				case strings.HasPrefix(joined, "iptables -D"):
					present = false
					return nil, nil
				}
				return nil, errors.New("perintah tidak dikenal: " + joined)
			}
			tmp := t.TempDir()
			m := &module{extensions: &extensions{}, auth: &auth{dir: tmp}, home: tmp}
			record := m.openDeployFirewall(context.Background(), "demo", []firewallPort{{8832, "tcp"}})
			if record.Backend != backend || !present || len(record.Ports) != 1 {
				t.Fatalf("buka %s gagal: %+v present=%v", backend, record, present)
			}
			closed := m.closeDeployFirewall(context.Background(), "demo", record)
			if present || !strings.Contains(closed, "ditutup") {
				t.Fatalf("tutup %s gagal: %s present=%v", backend, closed, present)
			}
		})
	}
}

func TestRemoveNativeKeepAndPermanent125(t *testing.T) {
	t.Setenv("HL_PANEL_LAN_IP", "192.168.1.8")
	t.Setenv("HL_DEPLOY_FIREWALL", "ufw")
	orig := deployFirewallRunner
	defer func() { deployFirewallRunner = orig }()
	rules := map[string]bool{}
	deployFirewallRunner = func(ctx context.Context, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		if joined == "ufw status" {
			out := "Status: active\n"
			for rule := range rules {
				out += "# " + rule + "\n"
			}
			return []byte(out), nil
		}
		if strings.HasPrefix(joined, "ufw allow") {
			rules[args[len(args)-1]] = true
			return nil, nil
		}
		if strings.HasPrefix(joined, "ufw delete allow") {
			delete(rules, args[len(args)-1])
			return nil, nil
		}
		return nil, errors.New("tidak dikenal: " + joined)
	}
	for _, mode := range []string{"keep-data", "permanent"} {
		t.Run(mode, func(t *testing.T) {
			dir, home := t.TempDir(), t.TempDir()
			os.WriteFile(dir+"/account", []byte("pending"), 0600)
			if Register(dir, home) != nil {
				t.Fatal("register")
			}
			appDir := filepath.Join(home, "vpnmanager")
			os.MkdirAll(filepath.Join(appDir, "data"), 0700)
			os.WriteFile(filepath.Join(appDir, "data", "penting.txt"), []byte("data"), 0600)
			m := &module{extensions: &extensions{}, auth: &auth{dir: dir}, home: home, plans: map[string]plan{}}
			firewall := m.openDeployFirewall(context.Background(), "vpnmanager", []firewallPort{{18088, "tcp"}})
			atomicWrite(dir+"/installed-vpnmanager", obj{"id": "vpnmanager", "native": true, "port": 18088, "inode": identity(appDir).Ino, "firewall": firewall})
			planReq := httptest.NewRequest("GET", "/_core/installations/vpnmanager/removal-plan?mode="+mode, nil)
			planReq.AddCookie(&http.Cookie{Name: "hl_session", Value: "sesi"})
			planRec := httptest.NewRecorder()
			if !m.removeNativeApp(planRec, planReq, "vpnmanager", mode) {
				t.Fatal("native tidak dikenali")
			}
			var planBody obj
			if json.Unmarshal(planRec.Body.Bytes(), &planBody) != nil || planBody["mode"] != mode || planBody["folder"] != appDir {
				t.Fatalf("rencana salah: %s", planRec.Body.String())
			}
			delReq := httptest.NewRequest("DELETE", "/_core/installations/vpnmanager", nil)
			delReq.AddCookie(&http.Cookie{Name: "hl_session", Value: "sesi"})
			delReq.Header.Set("X-Confirmation-Token", planBody["confirmationToken"].(string))
			delReq.Header.Set("X-Confirm-Name", "vpnmanager")
			delReq.Header.Set("X-Removal-Mode", mode)
			delRec := httptest.NewRecorder()
			m.removeNativeApp(delRec, delReq, "vpnmanager", mode)
			wantCode := 204
			if mode == "keep-data" {
				wantCode = 200
			}
			if delRec.Code != wantCode {
				t.Fatalf("hapus %s gagal: %d %s", mode, delRec.Code, delRec.Body.String())
			}
			if rules["homelabs-vpnmanager-18088-tcp"] {
				t.Fatal("firewall belum ditutup")
			}
			if _, e := os.Lstat(appDir); !os.IsNotExist(e) {
				t.Fatal("folder aplikasi masih ada")
			}
			var result obj
			json.Unmarshal(delRec.Body.Bytes(), &result)
			if mode == "keep-data" {
				kept, _ := result["keptData"].(string)
				if kept == "" {
					t.Fatal("keptData kosong")
				}
				if b, e := os.ReadFile(filepath.Join(kept, "data", "penting.txt")); e != nil || string(b) != "data" {
					t.Fatalf("data tetap hilang: %v", e)
				}
			} else {
				matches, _ := filepath.Glob(filepath.Join(home, "vpnmanager.dilepas-*"))
				if len(matches) != 0 {
					t.Fatalf("permanen masih menyisakan data: %v", matches)
				}
			}
		})
	}
	modules, _ := os.ReadFile("../../web/src/Modules.vue")
	if !strings.Contains(string(modules), "Lepas aplikasi (data tetap)") || !strings.Contains(string(modules), "Hapus permanen (data terhapus)") {
		t.Fatal("tombol lepas/hapus permanen katalog hilang")
	}
}
