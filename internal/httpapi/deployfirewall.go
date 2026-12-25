package httpapi

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type firewallPort struct {
	Port  int    `json:"port"`
	Proto string `json:"proto"`
}

type firewallRecord struct {
	Backend string         `json:"backend"`
	Dest    string         `json:"dest,omitempty"`
	Ports   []firewallPort `json:"ports,omitempty"`
	Status  string         `json:"status,omitempty"`
}

var deployFirewallRunner = func(ctx context.Context, args ...string) ([]byte, error) {
	return panelPrivRunner(ctx, args...)
}

func firewallDest() string {
	if ip := net.ParseIP(os.Getenv("HL_PANEL_LAN_IP")); ip.IsPrivate() {
		return ip.String()
	}
	return ""
}

func normalizeFirewallPorts(ports []firewallPort) []firewallPort {
	seen := map[firewallPort]bool{}
	out := []firewallPort{}
	for _, p := range ports {
		p.Proto = strings.ToLower(p.Proto)
		if p.Proto == "" {
			p.Proto = "tcp"
		}
		if p.Port < 1 || p.Port > 65535 || p.Proto != "tcp" && p.Proto != "udp" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].Proto < out[j].Proto
	})
	return out
}

func firewallComment(id string, p firewallPort) string {
	return "homelabs-" + id + "-" + strconv.Itoa(p.Port) + "-" + p.Proto
}

func deployFirewallBackend(ctx context.Context) string {
	switch strings.ToLower(os.Getenv("HL_DEPLOY_FIREWALL")) {
	case "off":
		return "off"
	case "ufw", "firewalld", "nftables", "iptables":
		return strings.ToLower(os.Getenv("HL_DEPLOY_FIREWALL"))
	}
	if out, e := deployFirewallRunner(ctx, "ufw", "status"); e == nil && strings.Contains(string(out), "Status: active") {
		return "ufw"
	}
	if out, e := deployFirewallRunner(ctx, "firewall-cmd", "--state"); e == nil && strings.TrimSpace(string(out)) == "running" {
		return "firewalld"
	}
	if _, e := deployFirewallRunner(ctx, "nft", "list", "ruleset"); e == nil {
		return "nftables"
	}
	if _, e := deployFirewallRunner(ctx, "iptables", "-S", "INPUT"); e == nil {
		return "iptables"
	}
	return "none"
}

func firewallRichRule(dest string, p firewallPort) string {
	rule := "rule family=ipv4"
	if dest != "" {
		rule += " destination address=" + dest + "/32"
	}
	return rule + " port protocol=" + p.Proto + " port=" + strconv.Itoa(p.Port) + " accept"
}

func firewallIPTablesRule(id, dest string, p firewallPort) []string {
	rule := []string{"INPUT"}
	if dest != "" {
		rule = append(rule, "-d", dest+"/32")
	}
	return append(rule, "-p", p.Proto, "--dport", strconv.Itoa(p.Port), "-m", "comment", "--comment", firewallComment(id, p), "-j", "ACCEPT")
}

func (m *module) openDeployFirewall(ctx context.Context, id string, ports []firewallPort) firewallRecord {
	ports = normalizeFirewallPorts(ports)
	record := firewallRecord{Dest: firewallDest()}
	if !safeName.MatchString(id) || len(ports) == 0 {
		record.Backend = "none"
		record.Status = "Firewall tidak diubah: port deploy tidak valid."
		return record
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	record.Backend = deployFirewallBackend(ctx)
	if record.Backend == "off" {
		record.Status = "Firewall deploy dimatikan (HL_DEPLOY_FIREWALL=off)."
		return record
	}
	if record.Backend == "none" {
		record.Status = "Tidak ada firewall aktif yang terdeteksi, aturan port tidak diubah."
		return record
	}
	opened := []string{}
	failed := []string{}
	for _, p := range ports {
		label := strconv.Itoa(p.Port) + "/" + p.Proto
		owned := true
		var e error
		switch record.Backend {
		case "ufw":
			dest := record.Dest
			if dest == "" {
				dest = "any"
			}
			if !m.firewallRuleExists(ctx, id, record, p) {
				_, e = deployFirewallRunner(ctx, "ufw", "allow", "proto", p.Proto, "from", "any", "to", dest, "port", strconv.Itoa(p.Port), "comment", firewallComment(id, p))
			}
		case "firewalld":
			rich := firewallRichRule(record.Dest, p)
			if _, queryErr := deployFirewallRunner(ctx, "firewall-cmd", "--permanent", "--query-rich-rule="+rich); queryErr == nil {
				owned = false
			} else if _, e = deployFirewallRunner(ctx, "firewall-cmd", "--permanent", "--add-rich-rule="+rich); e == nil {
				_, e = deployFirewallRunner(ctx, "firewall-cmd", "--reload")
			}
		case "nftables":
			e = m.openNFTables(ctx, id, record.Dest, p)
		case "iptables":
			rule := firewallIPTablesRule(id, record.Dest, p)
			if _, checkErr := deployFirewallRunner(ctx, append([]string{"iptables", "-C"}, rule...)...); checkErr != nil {
				_, e = deployFirewallRunner(ctx, append([]string{"iptables", "-I", rule[0], "1"}, rule[1:]...)...)
			}
		}
		if e != nil {
			failed = append(failed, label)
			continue
		}
		opened = append(opened, label)
		if owned {
			record.Ports = append(record.Ports, p)
		}
	}
	if len(opened) > 0 {
		record.Status = "Firewall " + record.Backend + " dibuka: " + strings.Join(opened, ", ") + "."
	}
	if len(failed) > 0 {
		if record.Status != "" {
			record.Status += " "
		}
		record.Status += "Firewall " + record.Backend + " belum bisa dibuka panel untuk " + strings.Join(failed, ", ") + "; buka manual bila aplikasi tidak terjangkau dari jaringan lokal."
	}
	return record
}

func (m *module) openNFTables(ctx context.Context, id, dest string, p firewallPort) error {
	table := "homelabs_deploy"
	comment := firewallComment(id, p)
	if out, e := deployFirewallRunner(ctx, "nft", "list", "table", "inet", table); e == nil {
		if strings.Contains(string(out), comment) {
			return nil
		}
	} else {
		if _, e := deployFirewallRunner(ctx, "nft", "add", "table", "inet", table); e != nil {
			return e
		}
		if _, e := deployFirewallRunner(ctx, "nft", "add", "chain", "inet", table, "input", "{ type filter hook input priority 0; policy accept; }"); e != nil {
			return e
		}
	}
	rule := []string{"nft", "add", "rule", "inet", table, "input"}
	if dest != "" {
		rule = append(rule, "ip", "daddr", dest)
	}
	rule = append(rule, p.Proto, "dport", strconv.Itoa(p.Port), "accept", "comment", comment)
	_, e := deployFirewallRunner(ctx, rule...)
	return e
}

func (m *module) firewallPortShared(id string, p firewallPort) bool {
	entries, _ := os.ReadDir(m.dir)
	for _, entry := range entries {
		other, ok := strings.CutPrefix(entry.Name(), "installed-")
		if !ok || other == id || strings.Contains(other, ".") || !safeName.MatchString(other) {
			continue
		}
		for _, candidate := range m.installedFirewallPorts(other) {
			if candidate == p {
				return true
			}
		}
	}
	return false
}

func (m *module) firewallRuleExists(ctx context.Context, id string, record firewallRecord, p firewallPort) bool {
	switch record.Backend {
	case "ufw":
		out, e := deployFirewallRunner(ctx, "ufw", "status")
		return e == nil && strings.Contains(string(out), firewallComment(id, p))
	case "firewalld":
		_, e := deployFirewallRunner(ctx, "firewall-cmd", "--permanent", "--query-rich-rule="+firewallRichRule(record.Dest, p))
		return e == nil
	case "nftables":
		out, e := deployFirewallRunner(ctx, "nft", "list", "table", "inet", "homelabs_deploy")
		return e == nil && strings.Contains(string(out), firewallComment(id, p))
	case "iptables":
		_, e := deployFirewallRunner(ctx, append([]string{"iptables", "-C"}, firewallIPTablesRule(id, record.Dest, p)...)...)
		return e == nil
	}
	return false
}

func (m *module) closeDeployFirewall(ctx context.Context, id string, record firewallRecord) string {
	ports := normalizeFirewallPorts(record.Ports)
	if !safeName.MatchString(id) || len(ports) == 0 || record.Backend == "" || record.Backend == "off" || record.Backend == "none" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	closed := []string{}
	failed := []string{}
	for _, p := range ports {
		label := strconv.Itoa(p.Port) + "/" + p.Proto
		if m.firewallPortShared(id, p) || !m.firewallRuleExists(ctx, id, record, p) {
			continue
		}
		var e error
		switch record.Backend {
		case "ufw":
			dest := record.Dest
			if dest == "" {
				dest = "any"
			}
			_, e = deployFirewallRunner(ctx, "ufw", "delete", "allow", "proto", p.Proto, "from", "any", "to", dest, "port", strconv.Itoa(p.Port), "comment", firewallComment(id, p))
		case "firewalld":
			rich := firewallRichRule(record.Dest, p)
			if _, e = deployFirewallRunner(ctx, "firewall-cmd", "--permanent", "--remove-rich-rule="+rich); e == nil {
				_, e = deployFirewallRunner(ctx, "firewall-cmd", "--reload")
			}
		case "nftables":
			e = m.closeNFTables(ctx, id, p)
		case "iptables":
			rule := firewallIPTablesRule(id, record.Dest, p)
			_, e = deployFirewallRunner(ctx, append([]string{"iptables", "-D"}, rule...)...)
		default:
			e = nil
		}
		if e != nil {
			failed = append(failed, label)
		} else {
			closed = append(closed, label)
		}
	}
	status := ""
	if len(closed) > 0 {
		status = "Firewall " + record.Backend + " ditutup: " + strings.Join(closed, ", ") + "."
	}
	if len(failed) > 0 {
		if status != "" {
			status += " "
		}
		status += "Aturan firewall " + record.Backend + " milik Home Labs belum bisa ditutup panel untuk " + strings.Join(failed, ", ") + "; periksa manual."
	}
	return status
}

func (m *module) closeNFTables(ctx context.Context, id string, p firewallPort) error {
	table := "homelabs_deploy"
	comment := firewallComment(id, p)
	out, e := deployFirewallRunner(ctx, "nft", "-a", "list", "table", "inet", table)
	if e != nil {
		return nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, comment) {
			continue
		}
		fields := strings.Fields(line)
		for i, field := range fields {
			if field == "handle" && i+1 < len(fields) {
				_, e := deployFirewallRunner(ctx, "nft", "delete", "rule", "inet", table, "input", "handle", fields[i+1])
				return e
			}
		}
	}
	return nil
}

var composePortPattern = regexp.MustCompile(`(?:127\.0\.0\.1:)?(\d{1,5}):\d{1,5}/(tcp|udp)`)

func (m *module) installedFirewallPorts(id string) []firewallPort {
	var saved struct {
		Port     int
		UDPPort  int
		Firewall firewallRecord
	}
	ports := []firewallPort{}
	if readJSON(m.dir+"/installed-"+id, &saved) {
		if len(saved.Firewall.Ports) > 0 {
			return normalizeFirewallPorts(saved.Firewall.Ports)
		}
		if saved.Port > 0 {
			ports = append(ports, firewallPort{saved.Port, "tcp"})
		}
		if saved.UDPPort > 0 {
			ports = append(ports, firewallPort{saved.UDPPort, "udp"})
		}
	}
	if b, e := os.ReadFile(m.appDir(id) + "/compose.yaml"); e == nil {
		for _, match := range composePortPattern.FindAllStringSubmatch(string(b), -1) {
			port, _ := strconv.Atoi(match[1])
			ports = append(ports, firewallPort{port, match[2]})
		}
	}
	return normalizeFirewallPorts(ports)
}

func (m *module) installedFirewallRecord(id string) firewallRecord {
	var saved struct {
		Firewall firewallRecord
	}
	readJSON(m.dir+"/installed-"+id, &saved)
	if saved.Firewall.Backend != "" {
		return saved.Firewall
	}
	return firewallRecord{Backend: deployFirewallBackend(context.Background()), Dest: firewallDest(), Ports: m.installedFirewallPorts(id)}
}

func (m *module) reconcileDeployFirewall() {
	if firewallDest() == "" || !m.ready() {
		return
	}
	entries, _ := os.ReadDir(m.dir)
	for _, entry := range entries {
		id, ok := strings.CutPrefix(entry.Name(), "installed-")
		if !ok || strings.Contains(id, ".") || !safeName.MatchString(id) || id == "backup" || id == "database" || id == "Files" {
			continue
		}
		ports := m.installedFirewallPorts(id)
		if len(ports) == 0 {
			continue
		}
		record := m.openDeployFirewall(context.Background(), id, ports)
		var saved obj
		if !readJSON(m.dir+"/installed-"+id, &saved) {
			continue
		}
		if old, found := saved["firewall"]; found {
			var previous firewallRecord
			if b, e := json.Marshal(old); e == nil && json.Unmarshal(b, &previous) == nil && previous.Backend == record.Backend {
				record.Ports = normalizeFirewallPorts(append(record.Ports, previous.Ports...))
			}
		}
		saved["firewall"] = record
		atomicWrite(m.dir+"/installed-"+id, saved)
	}
}
