package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/curve25519"
)

var peerNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,31}$`)

type wgPeer struct {
	Name             string `json:"name"`
	Address          string `json:"address"`
	PrivateKey       string `json:"privateKey"`
	PublicKey        string `json:"publicKey"`
	PresharedKey     string `json:"presharedKey"`
	ClientAllowedIPs string `json:"clientAllowedIps"`
	Created          int64  `json:"created"`
}

type wgServerState struct {
	Name       string   `json:"name"`
	Address    string   `json:"address"`
	ListenPort int      `json:"listenPort"`
	Endpoint   string   `json:"endpoint"`
	DNS        string   `json:"dns"`
	NAT        bool     `json:"nat"`
	PrivateKey string   `json:"privateKey"`
	PublicKey  string   `json:"publicKey"`
	Peers      []wgPeer `json:"peers"`
	Firewall   string   `json:"firewall"`
}

var execPriv = func(stdin string, args ...string) ([]byte, error) {
	name, rest := args[0], args[1:]
	if os.Geteuid() != 0 {
		name, rest = "sudo", append([]string{"-n"}, args...)
	}
	cmd := exec.Command(name, rest...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	return cmd.CombinedOutput()
}

func genKey() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	raw[0] &= 248
	raw[31] &= 127
	raw[31] |= 64
	pub, err := curve25519.X25519(raw, curve25519.Basepoint)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(pub), nil
}

func genPreshared() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

func (s *server) serverDir() string { return filepath.Join(s.dir, "server") }

func (s *server) serverState() (*wgServerState, error) {
	data, err := os.ReadFile(filepath.Join(s.serverDir(), "server.json"))
	if err != nil {
		return nil, err
	}
	var st wgServerState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	if st.Peers == nil {
		st.Peers = []wgPeer{}
	}
	return &st, nil
}

func (s *server) saveServer(st *wgServerState) error {
	if err := os.MkdirAll(s.serverDir(), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.serverDir(), "server.tmp")
	if err := os.WriteFile(tmp, append(data, '\n'), 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(s.serverDir(), "server.json")); err != nil {
		return err
	}
	return os.WriteFile(s.serverConf(st), []byte(renderServerConf(st)), 0600)
}

func (s *server) serverConf(st *wgServerState) string {
	return filepath.Join(s.serverDir(), st.Name+".conf")
}

func renderServerConf(st *wgServerState) string {
	var b strings.Builder
	b.WriteString("[Interface]\n")
	b.WriteString("PrivateKey = " + st.PrivateKey + "\n")
	b.WriteString("Address = " + st.Address + "\n")
	b.WriteString("ListenPort = " + strconv.Itoa(st.ListenPort) + "\n")
	if st.NAT {
		_, subnet, _ := net.ParseCIDR(st.Address)
		table := "wgdash_" + st.Name + "_nat"
		b.WriteString("PostUp = sysctl -w net.ipv4.ip_forward=1\n")
		b.WriteString("PostUp = nft add table inet " + table + " && nft 'add chain inet " + table + " postrouting { type nat hook postrouting priority 100; policy accept; }' && nft add rule inet " + table + " postrouting ip saddr " + subnet.String() + " masquerade\n")
		b.WriteString("PostDown = nft delete table inet " + table + "\n")
	}
	for _, p := range st.Peers {
		b.WriteString("\n[Peer]\n")
		b.WriteString("# " + p.Name + "\n")
		b.WriteString("PublicKey = " + p.PublicKey + "\n")
		b.WriteString("PresharedKey = " + p.PresharedKey + "\n")
		b.WriteString("AllowedIPs = " + p.Address + "/32\n")
	}
	return b.String()
}

func clientConfig(st *wgServerState, p wgPeer) string {
	var b strings.Builder
	b.WriteString("[Interface]\n")
	b.WriteString("PrivateKey = " + p.PrivateKey + "\n")
	b.WriteString("Address = " + p.Address + "/32\n")
	if st.DNS != "" {
		b.WriteString("DNS = " + st.DNS + "\n")
	}
	b.WriteString("\n[Peer]\n")
	b.WriteString("PublicKey = " + st.PublicKey + "\n")
	b.WriteString("PresharedKey = " + p.PresharedKey + "\n")
	b.WriteString("Endpoint = " + st.Endpoint + "\n")
	b.WriteString("AllowedIPs = " + p.ClientAllowedIPs + "\n")
	b.WriteString("PersistentKeepalive = 25\n")
	return b.String()
}

func validEndpoint(endpoint string) bool {
	host, portText, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil || host == "" || strings.ContainsAny(host, " \t\r\n/") {
		return false
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return false
	}
	if net.ParseIP(host) != nil {
		return true
	}
	if len(host) > 253 || strings.HasPrefix(host, "-") || strings.HasPrefix(host, ".") {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		for _, c := range label {
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
				continue
			}
			return false
		}
	}
	return true
}

func validDNS(dns string) bool {
	if strings.TrimSpace(dns) == "" {
		return true
	}
	for _, item := range strings.Split(dns, ",") {
		if net.ParseIP(strings.TrimSpace(item)) == nil {
			return false
		}
	}
	return true
}

func validAllowedIPs(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, item := range strings.Split(value, ",") {
		if _, _, err := net.ParseCIDR(strings.TrimSpace(item)); err != nil {
			return false
		}
	}
	return true
}

func serverSubnet(address string) (net.IP, *net.IPNet, error) {
	ip, subnet, err := net.ParseCIDR(strings.TrimSpace(address))
	if err != nil || ip.To4() == nil {
		return nil, nil, errors.New("Alamat server harus CIDR IPv4, contoh 10.20.0.1/24.")
	}
	ones, bits := subnet.Mask.Size()
	if bits != 32 || ones < 16 || ones > 30 {
		return nil, nil, errors.New("Subnet server harus /16 sampai /30.")
	}
	if !ip.IsPrivate() {
		return nil, nil, errors.New("Alamat server harus IP privat.")
	}
	ip = ip.To4()
	if ip.Equal(subnet.IP) || ip.Equal(broadcastIP(subnet)) {
		return nil, nil, errors.New("Alamat server tidak boleh alamat network atau broadcast.")
	}
	return ip, subnet, nil
}

func broadcastIP(subnet *net.IPNet) net.IP {
	ip := subnet.IP.To4()
	out := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		out[i] = ip[i] | ^subnet.Mask[i]
	}
	return out
}

func subnetOverlapsHost(subnet *net.IPNet, own string) bool {
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Name == own || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			ip, other, err := net.ParseCIDR(addr.String())
			if err != nil || ip.To4() == nil {
				continue
			}
			if subnet.Contains(other.IP) || other.Contains(subnet.IP) {
				return true
			}
		}
	}
	return false
}

func allocatePeerIP(st *wgServerState) (string, error) {
	serverIP, subnet, err := serverSubnet(st.Address)
	if err != nil {
		return "", err
	}
	used := map[string]bool{serverIP.String(): true}
	for _, p := range st.Peers {
		used[p.Address] = true
	}
	base := subnet.IP.To4()
	start := uint32(base[0])<<24 | uint32(base[1])<<16 | uint32(base[2])<<8 | uint32(base[3])
	ones, _ := subnet.Mask.Size()
	total := uint32(1) << uint(32-ones)
	for i := uint32(1); i < total-1; i++ {
		v := start + i
		candidate := net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v)).String()
		if !used[candidate] {
			return candidate, nil
		}
	}
	return "", errors.New("Subnet server penuh, tidak ada alamat peer tersisa.")
}

func firewallTable(iface string) string { return "wgdash_" + iface }

func firewallOpen(iface string, port int) (string, error) {
	if !nameRe.MatchString(iface) || port < 1024 || port > 65535 {
		return "", errors.New("interface atau port firewall tidak valid")
	}
	table := firewallTable(iface)
	if out, err := execPriv("", "nft", "list", "table", "inet", table); err == nil {
		if strings.Contains(string(out), "udp dport "+strconv.Itoa(port)) {
			return "nftables: UDP " + strconv.Itoa(port) + " sudah terbuka (tabel " + table + ")", nil
		}
		if _, err := execPriv("", "nft", "add", "rule", "inet", table, "input", "udp", "dport", strconv.Itoa(port), "accept", "comment", "wgdash-"+iface); err == nil {
			return "nftables: UDP " + strconv.Itoa(port) + " dibuka (tabel " + table + ")", nil
		}
	} else {
		steps := [][]string{
			{"nft", "add", "table", "inet", table},
			{"nft", "add", "chain", "inet", table, "input", "{ type filter hook input priority 0; policy accept; }"},
			{"nft", "add", "rule", "inet", table, "input", "udp", "dport", strconv.Itoa(port), "accept", "comment", "wgdash-" + iface},
		}
		ok := true
		for _, step := range steps {
			if _, err := execPriv("", step...); err != nil {
				ok = false
				break
			}
		}
		if ok {
			return "nftables: UDP " + strconv.Itoa(port) + " dibuka (tabel " + table + ")", nil
		}
		execPriv("", "nft", "delete", "table", "inet", table)
	}
	rule := []string{"INPUT", "-p", "udp", "--dport", strconv.Itoa(port), "-m", "comment", "--comment", "wgdash-" + iface, "-j", "ACCEPT"}
	if _, err := execPriv("", append([]string{"iptables", "-C"}, rule...)...); err == nil {
		return "iptables: UDP " + strconv.Itoa(port) + " sudah terbuka (komentar wgdash-" + iface + ")", nil
	}
	if _, err := execPriv("", append([]string{"iptables", "-I"}, append([]string{rule[0], "1"}, rule[1:]...)...)...); err == nil {
		return "iptables: UDP " + strconv.Itoa(port) + " dibuka (komentar wgdash-" + iface + ")", nil
	}
	return "", fmt.Errorf("firewall tidak bisa dibuka otomatis; buka UDP %d manual atau beri sudoers sempit untuk nft/iptables/wg/wg-quick", port)
}

func firewallClose(iface string, port int) (string, error) {
	if !nameRe.MatchString(iface) || port < 1024 || port > 65535 {
		return "", errors.New("interface atau port firewall tidak valid")
	}
	table := firewallTable(iface)
	nftGone := false
	if _, err := execPriv("", "nft", "list", "table", "inet", table); err != nil {
		nftGone = true
	} else if _, err := execPriv("", "nft", "delete", "table", "inet", table); err == nil {
		nftGone = true
	}
	rule := []string{"INPUT", "-p", "udp", "--dport", strconv.Itoa(port), "-m", "comment", "--comment", "wgdash-" + iface, "-j", "ACCEPT"}
	iptGone := true
	for i := 0; i < 4; i++ {
		if _, err := execPriv("", append([]string{"iptables", "-C"}, rule...)...); err != nil {
			break
		}
		if _, err := execPriv("", append([]string{"iptables", "-D"}, rule...)...); err != nil {
			iptGone = false
			break
		}
	}
	if !nftGone || !iptGone {
		return "", errors.New("aturan firewall milik wgdash belum bisa dihapus; periksa tabel " + table + " dan komentar wgdash-" + iface)
	}
	return "firewall UDP " + strconv.Itoa(port) + " milik wgdash ditutup", nil
}

func (s *server) serverView(st *wgServerState) map[string]any {
	handshakes := map[string]int64{}
	transfers := map[string][2]int64{}
	if hasLink(st.Name) {
		if out, err := wgOutput("show", st.Name, "latest-handshakes"); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if f := strings.Fields(line); len(f) == 2 {
					handshakes[f[0]], _ = strconv.ParseInt(f[1], 10, 64)
				}
			}
		}
		if out, err := wgOutput("show", st.Name, "transfer"); err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if f := strings.Fields(line); len(f) == 3 {
					rx, _ := strconv.ParseInt(f[1], 10, 64)
					tx, _ := strconv.ParseInt(f[2], 10, 64)
					transfers[f[0]] = [2]int64{rx, tx}
				}
			}
		}
	}
	peers := []map[string]any{}
	for _, p := range st.Peers {
		peers = append(peers, map[string]any{
			"name": p.Name, "address": p.Address, "publicKey": p.PublicKey,
			"clientAllowedIps": p.ClientAllowedIPs, "created": p.Created,
			"handshake": handshakes[p.PublicKey], "rx": transfers[p.PublicKey][0], "tx": transfers[p.PublicKey][1],
		})
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i]["name"].(string) < peers[j]["name"].(string) })
	return map[string]any{
		"name": st.Name, "address": st.Address, "listenPort": st.ListenPort,
		"endpoint": st.Endpoint, "dns": st.DNS, "nat": st.NAT, "publicKey": st.PublicKey,
		"state": map[bool]string{true: "up", false: "down"}[hasLink(st.Name)],
		"firewall": st.Firewall, "peers": peers,
	}
}

func (s *server) getServer(w http.ResponseWriter, r *http.Request) {
	st, err := s.serverState()
	if err != nil {
		reply(w, 200, map[string]any{"server": nil})
		return
	}
	reply(w, 200, map[string]any{"server": s.serverView(st)})
}

func (s *server) createServer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name       string
		Address    string
		ListenPort int
		Endpoint   string
		DNS        string
		NAT        bool
	}
	if !decodeJSON(w, r, 8192, &in) {
		fail(w, 400, "Data server tidak valid.")
		return
	}
	if in.Name == "" {
		in.Name = env("WG_SERVER_IFACE", "wgs0")
	}
	if in.Address == "" {
		in.Address = "10.20.0.1/24"
	}
	if in.ListenPort == 0 {
		in.ListenPort, _ = strconv.Atoi(env("WG_SERVER_PORT", "51821"))
	}
	if in.Endpoint == "" {
		in.Endpoint = os.Getenv("WG_SERVER_ENDPOINT")
	}
	if _, err := s.serverState(); err == nil {
		fail(w, 409, "Server WireGuard sudah dibuat. Hapus dulu bila mau membuat ulang.")
		return
	}
	if !nameRe.MatchString(in.Name) {
		fail(w, 400, "Nama interface tidak valid (maks 15 karakter).")
		return
	}
	if s.exists(in.Name) || hasLink(in.Name) {
		fail(w, 409, "Nama "+in.Name+" sudah dipakai koneksi lain di host ini.")
		return
	}
	if in.ListenPort < 1024 || in.ListenPort > 65535 {
		fail(w, 400, "Port UDP server harus 1024-65535.")
		return
	}
	_, subnet, err := serverSubnet(in.Address)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	if subnetOverlapsHost(subnet, in.Name) {
		fail(w, 409, "Subnet "+subnet.String()+" bertabrakan dengan jaringan host yang sudah ada. Pilih subnet lain.")
		return
	}
	if !validEndpoint(in.Endpoint) {
		fail(w, 400, "Endpoint harus host:port publik, contoh vpn.contoh.id:51821.")
		return
	}
	if !validDNS(in.DNS) {
		fail(w, 400, "DNS harus daftar IP dipisah koma.")
		return
	}
	if conn, err := net.ListenPacket("udp", ":"+strconv.Itoa(in.ListenPort)); err != nil {
		fail(w, 409, "Port UDP "+strconv.Itoa(in.ListenPort)+" sudah dipakai layanan lain.")
		return
	} else {
		conn.Close()
	}
	priv, pub, err := genKey()
	if err != nil {
		fail(w, 500, "Kunci server gagal dibuat.")
		return
	}
	st := &wgServerState{
		Name: in.Name, Address: strings.TrimSpace(in.Address), ListenPort: in.ListenPort,
		Endpoint: strings.TrimSpace(in.Endpoint), DNS: strings.TrimSpace(in.DNS), NAT: in.NAT,
		PrivateKey: priv, PublicKey: pub, Peers: []wgPeer{}, Firewall: "belum dibuka; dibuka saat server dinyalakan",
	}
	if err := s.saveServer(st); err != nil {
		fail(w, 500, "Server gagal disimpan.")
		return
	}
	s.event(st.Name, "Server WireGuard dibuat")
	reply(w, 201, map[string]any{"server": s.serverView(st)})
}

func (s *server) serverUpLocked(st *wgServerState) error {
	if !hasLink(st.Name) {
		out, err := execPriv("", "wg-quick", "up", s.serverConf(st))
		s.event(st.Name, string(out))
		if err != nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			return errors.New("wg-quick gagal: " + quoted.ReplaceAllString(lines[len(lines)-1], "(disembunyikan)"))
		}
	}
	os.WriteFile(filepath.Join(s.serverDir(), "active"), []byte(st.Name), 0600)
	status, err := firewallOpen(st.Name, st.ListenPort)
	if err != nil {
		st.Firewall = err.Error()
	} else {
		st.Firewall = status
	}
	s.saveServer(st)
	return nil
}

func (s *server) serverDownLocked(st *wgServerState) error {
	if hasLink(st.Name) {
		out, err := execPriv("", "wg-quick", "down", s.serverConf(st))
		s.event(st.Name, string(out))
		if err != nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			return errors.New("wg-quick gagal: " + quoted.ReplaceAllString(lines[len(lines)-1], "(disembunyikan)"))
		}
	}
	os.Remove(filepath.Join(s.serverDir(), "active"))
	status, err := firewallClose(st.Name, st.ListenPort)
	if err != nil {
		st.Firewall = err.Error()
	} else {
		st.Firewall = status
	}
	s.saveServer(st)
	return nil
}

func (s *server) serverAction(w http.ResponseWriter, r *http.Request) {
	st, err := s.serverState()
	if err != nil {
		fail(w, 404, "Server WireGuard belum dibuat.")
		return
	}
	switch r.PathValue("action") {
	case "up":
		err = s.serverUpLocked(st)
	case "down":
		err = s.serverDownLocked(st)
	default:
		fail(w, 404, "Aksi tidak dikenal.")
		return
	}
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	reply(w, 200, map[string]any{"server": s.serverView(st)})
}

func (s *server) deleteServer(w http.ResponseWriter, r *http.Request) {
	var in struct{ Confirm string }
	if !decodeJSON(w, r, 4096, &in) {
		fail(w, 400, "Konfirmasi tidak valid.")
		return
	}
	st, err := s.serverState()
	if err != nil {
		fail(w, 404, "Server WireGuard belum dibuat.")
		return
	}
	if in.Confirm != st.Name {
		fail(w, 403, "Kirim konfirmasi eksplisit nama interface untuk menghapus server dan semua peer.")
		return
	}
	if err := s.serverDownLocked(st); err != nil {
		fail(w, 500, err.Error())
		return
	}
	if err := os.RemoveAll(s.serverDir()); err != nil {
		fail(w, 500, "Folder server gagal dihapus.")
		return
	}
	reply(w, 200, map[string]any{"server": nil})
}

func (s *server) addPeer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name             string
		Address          string
		ClientAllowedIPs string
	}
	if !decodeJSON(w, r, 8192, &in) || !peerNameRe.MatchString(in.Name) {
		fail(w, 400, "Nama peer tidak valid (huruf, angka, titik, strip, garis bawah; maks 32).")
		return
	}
	st, err := s.serverState()
	if err != nil {
		fail(w, 404, "Server WireGuard belum dibuat.")
		return
	}
	for _, p := range st.Peers {
		if p.Name == in.Name {
			fail(w, 409, "Peer "+in.Name+" sudah ada.")
			return
		}
	}
	_, subnet, _ := serverSubnet(st.Address)
	address := strings.TrimSpace(in.Address)
	if address == "" {
		address, err = allocatePeerIP(st)
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
	} else {
		ip := net.ParseIP(address)
		serverIP, _, _ := serverSubnet(st.Address)
		if ip == nil || ip.To4() == nil || !subnet.Contains(ip) || ip.Equal(subnet.IP) || ip.Equal(broadcastIP(subnet)) || ip.Equal(serverIP) {
			fail(w, 400, "Alamat peer harus IP bebas di dalam "+subnet.String()+".")
			return
		}
		address = ip.To4().String()
		for _, p := range st.Peers {
			if p.Address == address {
				fail(w, 409, "Alamat "+address+" sudah dipakai peer "+p.Name+".")
				return
			}
		}
	}
	allowed := strings.TrimSpace(in.ClientAllowedIPs)
	if allowed == "" {
		allowed = subnet.String()
	}
	if !validAllowedIPs(allowed) {
		fail(w, 400, "AllowedIPs klien harus daftar CIDR, contoh 0.0.0.0/0 atau "+subnet.String()+".")
		return
	}
	priv, pub, err := genKey()
	if err != nil {
		fail(w, 500, "Kunci peer gagal dibuat.")
		return
	}
	psk, err := genPreshared()
	if err != nil {
		fail(w, 500, "Preshared key gagal dibuat.")
		return
	}
	peer := wgPeer{Name: in.Name, Address: address, PrivateKey: priv, PublicKey: pub, PresharedKey: psk, ClientAllowedIPs: allowed, Created: time.Now().Unix()}
	st.Peers = append(st.Peers, peer)
	if err := s.saveServer(st); err != nil {
		fail(w, 500, "Peer gagal disimpan.")
		return
	}
	if hasLink(st.Name) {
		if out, err := execPriv(psk+"\n", "wg", "set", st.Name, "peer", pub, "preshared-key", "/dev/stdin", "allowed-ips", address+"/32"); err != nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			fail(w, 500, "Peer tersimpan tetapi gagal diterapkan live: "+lines[len(lines)-1])
			return
		}
	}
	s.event(st.Name, "Peer "+in.Name+" ditambah")
	reply(w, 201, map[string]any{"server": s.serverView(st), "peer": in.Name, "config": clientConfig(st, peer)})
}

func (s *server) removePeer(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	st, err := s.serverState()
	if err != nil {
		fail(w, 404, "Server WireGuard belum dibuat.")
		return
	}
	found := -1
	for i, p := range st.Peers {
		if p.Name == name {
			found = i
		}
	}
	if found < 0 {
		fail(w, 404, "Peer tidak ditemukan.")
		return
	}
	peer := st.Peers[found]
	if hasLink(st.Name) {
		if out, err := execPriv("", "wg", "set", st.Name, "peer", peer.PublicKey, "remove"); err != nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			fail(w, 500, "Peer gagal dicabut live: "+lines[len(lines)-1])
			return
		}
	}
	st.Peers = append(st.Peers[:found], st.Peers[found+1:]...)
	if err := s.saveServer(st); err != nil {
		fail(w, 500, "Peer gagal dihapus dari config.")
		return
	}
	s.event(st.Name, "Peer "+name+" dihapus")
	reply(w, 200, map[string]any{"server": s.serverView(st)})
}

func (s *server) peerConfig(w http.ResponseWriter, r *http.Request) {
	st, err := s.serverState()
	if err != nil {
		fail(w, 404, "Server WireGuard belum dibuat.")
		return
	}
	for _, p := range st.Peers {
		if p.Name == r.PathValue("name") {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", "attachment; filename=\""+p.Name+".conf\"")
			w.Header().Set("Cache-Control", "no-store")
			w.Write([]byte(clientConfig(st, p)))
			return
		}
	}
	fail(w, 404, "Peer tidak ditemukan.")
}
