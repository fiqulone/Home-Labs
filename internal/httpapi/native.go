package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type nativeSpec struct {
	Port    int
	Note    string
	Env     string
	Names   []string
	Unit    string
	Setup   []string
	Storage string
}

var nativeApps = map[string]nativeSpec{
	"qucloud": {8080, "Native, bukan kontainer. Storage lokal dapat ditentukan path-nya (kosong = bawaan di folder instalasi, terisi = folder beserta subfolder dibuat otomatis). Pilih port, akses HTTP lokal atau HTTPS dengan domain, dan token GitHub untuk auto update. Setup meminta nama, email, dan kata sandi admin sebelum pemasangan, atau impor paket migrasi .qcmig dari berkas di server/link download HTTPS dengan passphrase paket. UI bundle web disajikan di port pilihan oleh proxy panel, API Qucloud di port internal loopback.", "HL_QUCLOUD_BINARY", []string{"qucloud"}, "homelabs-qucloud", []string{"accessMode", "domain", "githubToken", "storagePath", "adminName", "adminEmail", "adminPassword", "migrationFile", "migrationURL", "migrationPassphrase"}, "lokal"},

	"vpnmanager":    {8088, "WireGuard dan OpenVPN native dari proyek rumah-vpn, bukan kontainer. Kuota WireGuard dan OpenVPN terpisah. Setup meminta kata sandi admin sebelum pemasangan; secret 2FA admin dibuat otomatis dan disimpan di config/admin-totp.txt pada folder instalasi. Endpoint UDP WireGuard/OpenVPN dan layanan sistemnya diatur di server, bukan oleh unit user panel.", "HL_VPN_MANAGER_BINARY", []string{"rumah-vpn"}, "homelabs-vpnmanager", []string{"adminPassword"}, "lokal"},
	"networkserver": {8788, "Network Server khusus konek: impor konfigurasi tunnel klien WireGuard/OpenVPN lalu sambungkan dari dashboard, bukan kontainer. Ini bukan VPN Manager: tidak ada manajemen pengguna dan kuota. Plus manajer peer server WireGuard: buat server, genkey, tambah/hapus peer, dan config klien. Setup meminta kata sandi admin sebelum pemasangan; panel mencoba membuka firewall UDP server secara aman dan wgdash mengulanginya saat server dinyalakan.", "HL_NETWORK_SERVER_BINARY", []string{"wgdash", "network-server"}, "homelabs-networkserver", []string{"adminPassword"}, "lokal"},
}

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func nativeBinary(m *module, id string) string {
	if id == "qucloud" {
		if binary := qucloudBundleBinary(m); binary != "" {
			return binary
		}
	}
	spec := nativeApps[id]
	if p := os.Getenv(spec.Env); filepath.IsAbs(p) && regular(p) {
		return p
	}
	for _, name := range spec.Names {
		for _, p := range []string{m.dir + "/native/" + id + "/" + name, filepath.Dir(os.Args[0]) + "/" + name} {
			if regular(p) {
				return p
			}
		}
		if p, e := exec.LookPath(name); e == nil {
			return p
		}
	}
	return ""
}

var githubTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{20,512}$`)

func validDomain(domain string) bool {
	domain = strings.ToLower(strings.TrimSpace(domain))
	if len(domain) < 4 || len(domain) > 253 || strings.ContainsAny(domain, " \t\r\n\x00_/:@?#[]!$\x26'()*+,;=%") {
		return false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for i, label := range labels {
		if len(label) < 1 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' {
				continue
			}
			return false
		}
		if i == len(labels)-1 {
			if len(label) < 2 {
				return false
			}
			for _, c := range label {
				if c < 'a' || c > 'z' {
					return false
				}
			}
		}
	}
	return true
}

func validMigrationURL(raw string) bool {
	if len(raw) > 4096 || strings.ContainsAny(raw, " \t\r\n\x00") {
		return false
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsGlobalUnicast() && !ip.IsPrivate()
	}
	return validDomain(host)
}

var migrationLookupIP = func(ctx context.Context, host string) ([]net.IP, error) {
	addrs, e := net.DefaultResolver.LookupIPAddr(ctx, host)
	if e != nil {
		return nil, e
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips, nil
}

func publicMigrationIP(ip net.IP) bool {
	return ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsLinkLocalMulticast() && !ip.IsMulticast() && !ip.IsUnspecified()
}

func resolveMigrationHost(ctx context.Context, host string) ([]net.IP, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	if ip := net.ParseIP(host); ip != nil {
		if !publicMigrationIP(ip) {
			return nil, fmt.Errorf("alamat migrasi bukan publik")
		}
		return []net.IP{ip}, nil
	}
	if !validDomain(host) {
		return nil, fmt.Errorf("host migrasi tidak valid")
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ips, e := migrationLookupIP(lookupCtx, host)
	if e != nil || len(ips) == 0 {
		return nil, fmt.Errorf("host migrasi tidak teresolusi")
	}
	for _, ip := range ips {
		if !publicMigrationIP(ip) {
			return nil, fmt.Errorf("host migrasi teresolusi ke alamat non-publik")
		}
	}
	return ips, nil
}

func (in installRequest) qucloudAccessValid() bool {
	switch in.AccessMode {
	case "", "http":
		if strings.TrimSpace(in.Domain) != "" {
			return false
		}
	case "https":
		if !validDomain(in.Domain) {
			return false
		}
	default:
		return false
	}
	return in.GithubToken == "" || githubTokenPattern.MatchString(in.GithubToken)
}

func (in installRequest) qucloudOrigin() (string, bool) {
	if in.AccessMode == "https" {
		return "https://" + strings.ToLower(strings.TrimSpace(in.Domain)), true
	}
	return "http://" + net.JoinHostPort(in.nativeHost(), strconv.Itoa(in.Port)), false
}

func (in installRequest) nativeHost() string {
	if in.AppID == "qucloud" && in.AccessMode != "https" {
		if ip := net.ParseIP(os.Getenv("HL_PANEL_LAN_IP")); ip.IsPrivate() {
			return ip.String()
		}
	}
	return "127.0.0.1"
}

func (in installRequest) qucloudStoragePath(dir string) string {
	p := strings.TrimSpace(in.StoragePath)
	if p == "" {
		return dir + "/storage"
	}
	return filepath.Clean(p)
}

func validStoragePath(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" {
		return true
	}
	if len(p) > 512 || !filepath.IsAbs(p) || strings.ContainsAny(p, "\r\n\x00") {
		return false
	}
	clean := filepath.Clean(p)
	if clean == "/" {
		return false
	}
	for _, sys := range []string{"/etc", "/usr", "/bin", "/sbin", "/proc", "/sys", "/dev", "/boot", "/lib", "/lib64"} {
		if clean == sys || strings.HasPrefix(clean, sys+"/") {
			return false
		}
	}
	if st, e := os.Lstat(clean); e == nil && !st.IsDir() {
		return false
	}
	return true
}

func ensureStoragePath(path string) bool {
	for _, sub := range []string{"", "/objects", "/.uploads"} {
		if os.MkdirAll(path+sub, 0700) != nil {
			return false
		}
		if st, e := os.Lstat(path + sub); e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	return true
}

func moveStorageTree(src, dst string) bool {
	if src == dst {
		return true
	}
	if os.MkdirAll(filepath.Dir(dst), 0700) != nil {
		return false
	}
	if _, e := os.Lstat(dst); e == nil {
		entries, e2 := os.ReadDir(dst)
		if e2 != nil || len(entries) != 0 || os.Remove(dst) != nil {
			return false
		}
	}
	if os.Rename(src, dst) == nil {
		return ensureStoragePath(dst)
	}
	ok := true
	filepath.Walk(src, func(path string, info os.FileInfo, e error) error {
		if e != nil {
			ok = false
			return e
		}
		rel, e := filepath.Rel(src, path)
		if e != nil {
			ok = false
			return e
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			if os.MkdirAll(target, 0700) != nil {
				ok = false
			}
			return nil
		}
		if !info.Mode().IsRegular() {
			ok = false
			return nil
		}
		in, e := os.Open(path)
		if e != nil {
			ok = false
			return nil
		}
		defer in.Close()
		out, e := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			ok = false
			return nil
		}
		_, e = io.Copy(out, in)
		if e != nil || out.Close() != nil {
			ok = false
		}
		return nil
	})
	return ok && ensureStoragePath(dst) && os.RemoveAll(src) == nil
}

func (in installRequest) nativeValid(id string) bool {
	if in.Port < 1024 || in.Port > 65535 || strings.ContainsAny(in.AdminName+in.AdminEmail+in.InitialPassword+in.MigrationFile+in.MigrationURL+in.MigrationPassphrase+in.AccessMode+in.Domain+in.GithubToken+in.StoragePath, "\r\n\x00") {
		return false
	}
	if id == "networkserver" {
		return len([]rune(in.InitialPassword)) >= 8 && len(in.InitialPassword) <= 128 && in.MigrationFile == "" && in.MigrationURL == "" && in.MigrationPassphrase == "" && in.AccessMode == "" && in.Domain == "" && in.GithubToken == "" && in.StoragePath == ""
	}
	if id == "vpnmanager" {
		return len([]rune(in.InitialPassword)) >= 10 && len(in.InitialPassword) <= 128 && !strings.ContainsAny(in.InitialPassword, " \t\"'\\$`") && in.MigrationFile == "" && in.MigrationURL == "" && in.MigrationPassphrase == "" && in.AccessMode == "" && in.Domain == "" && in.GithubToken == "" && in.StoragePath == ""
	}
	if !in.qucloudAccessValid() || !validStoragePath(in.StoragePath) || in.MigrationFile != "" && in.MigrationURL != "" {
		return false
	}
	if in.MigrationFile != "" || in.MigrationURL != "" {
		source := in.MigrationURL == "" && strings.HasSuffix(in.MigrationFile, ".qcmig") && filepath.IsAbs(in.MigrationFile) && regular(in.MigrationFile) || in.MigrationFile == "" && validMigrationURL(in.MigrationURL)
		return source && len([]rune(in.MigrationPassphrase)) >= 12 && len(in.MigrationPassphrase) <= 256
	}
	return strings.TrimSpace(in.AdminName) != "" && len([]rune(in.AdminName)) <= 80 && emailPattern.MatchString(in.AdminEmail) && len([]rune(in.InitialPassword)) >= 15 && len(in.InitialPassword) <= 128
}

var vpnToolsRunner = func(ctx context.Context, args ...string) ([]byte, error) {
	return panelPrivRunner(ctx, args...)
}

func ensureVPNTools() string {
	missing := []string{}
	for tool, pkg := range map[string]string{"wg-quick": "wireguard-tools", "openvpn": "openvpn"} {
		if _, e := exec.LookPath(tool); e != nil {
			missing = append(missing, pkg)
		}
	}
	if len(missing) == 0 {
		return "wireguard-tools dan openvpn sudah terpasang"
	}
	if _, e := exec.LookPath("apt-get"); e != nil {
		return "Paket " + strings.Join(missing, " dan ") + " belum terpasang dan apt-get tidak ditemukan. Pasang manual lalu ulangi."
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, e := vpnToolsRunner(ctx, append([]string{"apt-get", "install", "-y", "-qq"}, missing...)...)
	if e != nil {
		vpnToolsRunner(ctx, "apt-get", "update", "-qq")
		out, e = vpnToolsRunner(ctx, append([]string{"apt-get", "install", "-y", "-qq"}, missing...)...)
	}
	if e != nil {
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		return "Gagal memasang " + strings.Join(missing, " dan ") + ": " + lines[len(lines)-1]
	}
	return "Paket " + strings.Join(missing, " dan ") + " terpasang otomatis"
}

func (m *module) deployNative(w http.ResponseWriter, r *http.Request, in installRequest) {
	id := in.AppID
	spec := nativeApps[id]
	if !in.nativeValid(id) || !m.ready() {
		fail(w, 422, "Periksa konfigurasi setup, volume HOME, dan port.")
		return
	}
	binary := nativeBinary(m, id)
	if id == "qucloud" && (binary == "" || qucloudWebDir(binary) == "") {
		if !githubTokenPattern.MatchString(in.GithubToken) {
			fail(w, 422, "Isi token GitHub yang punya akses repo Qucloud. Panel mengunduh rilis resmi Qucloud otomatis saat pemasangan, token yang sama dipakai untuk auto update.")
			return
		}
		binary = "unduh-otomatis"
	} else if binary == "" {
		fail(w, 503, "Biner native belum tersedia di server. Pasang biner resmi lalu ulangi.")
		return
	}
	dir := m.appDir(id)
	if id == "qucloud" && (in.MigrationFile != "" || in.MigrationURL != "") && in.qucloudStoragePath(dir) != dir+"/storage" {
		if entries, e := os.ReadDir(in.qucloudStoragePath(dir)); e == nil && len(entries) != 0 {
			fail(w, 422, "Folder storage lokal tujuan migrasi sudah berisi. Kosongkan folder itu atau pilih path lain.")
			return
		}
	}
	if !m.reclaimLeftover(id, dir, false) {
		fail(w, 409, "Folder instalasi sudah ada dan masih dipakai instalasi aktif. Lepas aplikasi dulu bila ingin memasang ulang.")
		return
	}
	key := strconv.Itoa(in.Port) + "/tcp"
	if m.reserved[key] {
		fail(w, 409, "Port sudah digunakan.")
		return
	}
	l, e := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(in.Port))
	if e != nil {
		fail(w, 409, "Port sudah digunakan.")
		return
	}
	l.Close()
	bind := net.JoinHostPort(in.nativeHost(), strconv.Itoa(in.Port))
	if in.nativeHost() != "127.0.0.1" {
		lan, err := net.Listen("tcp", bind)
		if err != nil {
			fail(w, 409, "Port LAN tidak tersedia.")
			return
		}
		lan.Close()
	}
	source := fingerprint([]string{bind, id, binary, dir, strconv.Itoa(in.Port), in.AccessMode, strings.ToLower(strings.TrimSpace(in.Domain)), fingerprint([]string{in.GithubToken}), in.AdminName, in.AdminEmail, fingerprint([]string{in.InitialPassword}), in.MigrationFile, digest(in.MigrationFile), fingerprint([]string{in.MigrationURL}), fingerprint([]string{in.MigrationPassphrase}), in.qucloudStoragePath(dir)})
	if strings.HasSuffix(r.URL.Path, "/validate") {
		key := rand.Text()
		m.plans[key] = plan{token(r), source, time.Now().Add(2 * time.Minute)}
		setup := []string{"Storage: lokal (" + in.qucloudStoragePath(dir) + ")"}
		if binary == "unduh-otomatis" {
			setup = append(setup, "Rilis resmi Qucloud diunduh otomatis dari GitHub dengan token yang diisi, checksum diverifikasi")
		}
		if id == "qucloud" {
			origin, secure := in.qucloudOrigin()
			access := "Akses HTTP lokal: " + origin
			if secure {
				access = "Akses HTTPS: " + origin + " (port lokal " + strconv.Itoa(in.Port) + ")"
			}
			setup = append([]string{access}, setup...)
			if in.GithubToken != "" {
				setup = append(setup, "Token GitHub auto update tersimpan aman di server")
			}
		}
		if id == "qucloud" && in.MigrationURL != "" {
			setup = append([]string{"Migrasi .qcmig diunduh dari link HTTPS, diverifikasi, lalu direstore; data/user/file/share dipertahankan"}, setup...)
		} else if id == "qucloud" && in.MigrationFile != "" {
			setup = append([]string{"Migrasi .qcmig terverifikasi, data/user/file/share dipertahankan"}, setup...)
		} else if id == "qucloud" {
			setup = append([]string{"Admin: " + in.AdminName + " <" + in.AdminEmail + ">"}, setup...)
		} else if id == "vpnmanager" {
			setup = append([]string{"Kata sandi admin VPN Manager diatur sebelum pemasangan", "Secret 2FA admin dibuat otomatis di " + dir + "/config/admin-totp.txt", "Kuota WireGuard dan OpenVPN terpisah; endpoint UDP diatur di config/env"}, setup...)
		} else {
			setup = append([]string{"Kata sandi admin Network Server diatur sebelum pemasangan", "Peer server WireGuard dibuat dari dashboard wgdash (interface wgs0, UDP 51821 bawaan)", "Panel mencoba membuka firewall UDP 51821 secara aman; bila izin host kurang, wgdash mencoba lagi saat server dinyalakan dan statusnya tampil di dashboard"}, setup...)
		}
		send(w, obj{"planId": key, "image": "native:" + filepath.Base(binary), "folder": dir, "bind": bind, "data": dir + "/data", "containerPort": spec.Port, "services": setup, "native": true})
		return
	}
	if !m.consume(in.PlanID, r, source) {
		fail(w, 409, "Validasi ulang instalasi.")
		return
	}
	if m.reserved == nil {
		m.reserved = map[string]bool{}
	}
	m.reserved[key] = true
	job := rand.Text()
	file := m.dir + "/job-" + job
	firewallPorts := []firewallPort{{in.Port, "tcp"}}
	if id == "networkserver" {
		firewallPorts = append(firewallPorts, firewallPort{51821, "udp"})
	}
	firewall := m.openDeployFirewall(context.Background(), id, firewallPorts)
	events := []obj{{"text": "Menyiapkan layanan native", "elapsed": 0}}
	if firewall.Backend != "none" && firewall.Backend != "off" {
		events = append(events, obj{"text": firewall.Status, "elapsed": 0})
	}
	atomicWrite(file, obj{"kind": "deployment", "state": "running", "app": id, "phase": "Menyiapkan layanan native", "events": events, "completed": 1, "total": 3, "firewall": firewall})
	go func() {
		defer func() {
			m.lock.Lock()
			delete(m.reserved, key)
			m.lock.Unlock()
		}()
		m.installNative(job, in, binary, dir, firewall)
	}()
	send(w, obj{"jobId": job})
}

func totpSecret() string {
	b := make([]byte, 20)
	rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

func secretKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func qucloudBundleRoots(binary string) []string {
	roots := []string{}
	if b := os.Getenv("HL_QUCLOUD_BUNDLE"); filepath.IsAbs(b) {
		roots = append(roots, b)
	}
	return append(roots, filepath.Dir(binary), filepath.Join(filepath.Dir(binary), "app"))
}

func qucloudBundleEnv(binary string) []string {
	env := []string{}
	for _, root := range qucloudBundleRoots(binary) {
		if st, e := os.Stat(filepath.Join(root, "migrations", "sqlite")); e == nil && st.IsDir() {
			env = append(env, "MIGRATIONS_DIR="+filepath.Join(root, "migrations", "sqlite"))
			if st, e := os.Stat(filepath.Join(root, "web")); e == nil && st.IsDir() {
				env = append(env, "WEB_DIR="+filepath.Join(root, "web"))
			}
			return env
		}
	}
	return env
}

func qucloudWebDir(binary string) string {
	for _, root := range qucloudBundleRoots(binary) {
		web := filepath.Join(root, "web")
		if regular(filepath.Join(web, "index.html")) {
			return web
		}
	}
	return ""
}

func qucloudInternalPort(port int) int {
	for offset := 0; offset < 200; offset++ {
		candidate := port + 10000 + offset
		if candidate > 65535 {
			candidate = port - 10000 + offset
		}
		if candidate < 1024 || candidate == port {
			continue
		}
		l, e := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(candidate))
		if e == nil {
			l.Close()
			return candidate
		}
	}
	return 0
}

func qucloudTargetEnv(binary, dir, storage string, in installRequest) []string {
	return qucloudTargetEnvInternal(binary, dir, storage, in, qucloudInternalPort(in.Port))
}

func qucloudTargetEnvInternal(binary, dir, storage string, in installRequest, internalPort int) []string {
	origin, secure := in.qucloudOrigin()
	env := []string{
		"DB_DRIVER=sqlite",
		"DATABASE_URL=sqlite://" + dir + "/data/qucloud.db",
		"STORAGE_LOCAL_DIR=" + storage,
		"APP_ORIGIN=" + origin,
		"LISTEN_ADDR=127.0.0.1:" + strconv.Itoa(internalPort),
		"COOKIE_SECURE=" + strconv.FormatBool(secure),
		"WORKER_EMBEDDED=true",
		"HL_QC_BINARY=" + binary,
		"HL_QC_DIR=" + dir,
		"HL_QC_PORT=" + strconv.Itoa(in.Port),
		"HL_QC_INTERNAL_PORT=" + strconv.Itoa(internalPort),
	}
	if web := qucloudWebDir(binary); web != "" {
		env = append(env, "HL_QC_WEB="+web, "WEB_DIR="+web)
	}
	if in.GithubToken != "" {
		env = append(env, "QC_GITHUB_TOKEN="+in.GithubToken)
	}
	return append(env, qucloudBundleEnv(binary)...)
}

func rewriteEnvKeys(raw []byte, updates []string) []byte {
	keys := map[string]bool{}
	lines := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		k, _, ok := strings.Cut(line, "=")
		if ok {
			keys[k] = true
		}
		lines = append(lines, line)
	}
	for _, update := range updates {
		k, _, _ := strings.Cut(update, "=")
		if keys[k] {
			for i, line := range lines {
				if strings.HasPrefix(line, k+"=") {
					lines[i] = update
				}
			}
		} else {
			lines = append(lines, update)
		}
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

func panelBinary() string {
	if p := os.Getenv("HL_PANEL_BINARY"); filepath.IsAbs(p) && regular(p) {
		return p
	}
	if exe, e := os.Executable(); e == nil {
		if resolved, e2 := filepath.EvalSymlinks(exe); e2 == nil {
			return resolved
		}
		return exe
	}
	return "homelabs"
}

func openvpnServerTemplate(dir string) string {
	return "port 1194\nproto udp\ndev tun\nca " + dir + "/data/openvpn/ca.crt\ncert " + dir + "/data/openvpn/server.crt\nkey " + dir + "/data/openvpn/server.key\ndh none\ntls-crypt " + dir + "/data/openvpn/tc.key\nserver 10.9.0.0 255.255.255.0\nifconfig-pool-persist " + dir + "/data/openvpn/ipp.txt\nclient-config-dir " + dir + "/data/openvpn/ccd\nccd-exclusive\nmanagement " + dir + "/data/openvpn/management.sock unix\nkeepalive 10 120\ndata-ciphers AES-256-GCM:AES-128-GCM\nauth SHA256\ntls-version-min 1.2\npersist-key\npersist-tun\nstatus " + dir + "/data/openvpn/status.log\nverb 3\n"
}

var panelPrivRunner = func(ctx context.Context, args ...string) ([]byte, error) {
	if os.Geteuid() == 0 {
		return exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
	}
	return exec.CommandContext(ctx, "sudo", append([]string{"-n"}, args...)...).CombinedOutput()
}

var udpIfacePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_=+.-]{0,14}$`)

func openUDPFirewall(ctx context.Context, iface string, port int) string {
	if !udpIfacePattern.MatchString(iface) || port < 1024 || port > 65535 {
		return "firewall UDP tidak dibuka: interface atau port tidak valid"
	}
	table := "wgdash_" + iface
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if out, e := panelPrivRunner(ctx, "nft", "list", "table", "inet", table); e == nil {
		if strings.Contains(string(out), "udp dport "+strconv.Itoa(port)) {
			return "nftables: UDP " + strconv.Itoa(port) + " sudah terbuka (tabel " + table + ")"
		}
		if _, e := panelPrivRunner(ctx, "nft", "add", "rule", "inet", table, "input", "udp", "dport", strconv.Itoa(port), "accept", "comment", "wgdash-"+iface); e == nil {
			return "nftables: UDP " + strconv.Itoa(port) + " dibuka panel (tabel " + table + ")"
		}
	} else {
		steps := [][]string{
			{"nft", "add", "table", "inet", table},
			{"nft", "add", "chain", "inet", table, "input", "{ type filter hook input priority 0; policy accept; }"},
			{"nft", "add", "rule", "inet", table, "input", "udp", "dport", strconv.Itoa(port), "accept", "comment", "wgdash-" + iface},
		}
		ok := true
		for _, step := range steps {
			if _, e := panelPrivRunner(ctx, step...); e != nil {
				ok = false
				break
			}
		}
		if ok {
			return "nftables: UDP " + strconv.Itoa(port) + " dibuka panel (tabel " + table + ")"
		}
		panelPrivRunner(ctx, "nft", "delete", "table", "inet", table)
	}
	rule := []string{"INPUT", "-p", "udp", "--dport", strconv.Itoa(port), "-m", "comment", "--comment", "wgdash-" + iface, "-j", "ACCEPT"}
	if _, e := panelPrivRunner(ctx, append([]string{"iptables", "-C"}, rule...)...); e == nil {
		return "iptables: UDP " + strconv.Itoa(port) + " sudah terbuka (komentar wgdash-" + iface + ")"
	}
	if _, e := panelPrivRunner(ctx, append([]string{"iptables", "-I"}, append([]string{rule[0], "1"}, rule[1:]...)...)...); e == nil {
		return "iptables: UDP " + strconv.Itoa(port) + " dibuka panel (komentar wgdash-" + iface + ")"
	}
	return "firewall UDP " + strconv.Itoa(port) + " belum bisa dibuka panel; wgdash mencoba lagi saat server dinyalakan, atau buka manual/beri sudoers sempit untuk nft/iptables/wg/wg-quick"
}

func qucloudReady(ctx context.Context, port int) bool {
	deadline := time.Now().Add(2 * time.Minute)
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 10 * time.Second}
	for {
		ui, health := false, false
		if res, e := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/"); e == nil {
			body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			ui = res.StatusCode == http.StatusOK && strings.Contains(string(body), "Qucloud")
		}
		if res, e := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/healthz"); e == nil {
			io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			health = res.StatusCode == http.StatusOK
		}
		if ui && health {
			return true
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(2 * time.Second):
		}
	}
}

func (m *module) installNative(job string, in installRequest, binary, dir string, firewall firewallRecord) {
	id := in.AppID
	file := m.dir + "/job-" + job
	done := func(ok bool, phase string) {
		state := "failed"
		completed := 2
		events := []obj{}
		if firewall.Backend != "none" && firewall.Backend != "off" {
			events = append(events, obj{"text": firewall.Status, "elapsed": 0})
		}
		if ok {
			state, completed = "ready", 3
		} else if closed := m.closeDeployFirewall(context.Background(), id, firewall); closed != "" {
			events = append(events, obj{"text": closed, "elapsed": 0})
		}
		events = append(events, obj{"text": phase, "elapsed": 0})
		m.lock.Lock()
		defer m.lock.Unlock()
		m.addDeployment(obj{"name": id, "ok": ok, "at": time.Now().Unix()})
		atomicWrite(file, obj{"kind": "deployment", "state": state, "app": id, "phase": phase, "events": events, "completed": completed, "total": 3, "retry": !ok, "firewall": firewall})
	}
	if id == "qucloud" && (binary == "unduh-otomatis" || qucloudWebDir(binary) == "") {
		fetched, e := fetchQucloudBundle(context.Background(), m, in.GithubToken)
		if e != nil {
			done(false, "Rilis resmi Qucloud gagal diunduh dari GitHub. Periksa token GitHub dan jaringan server, lalu ulangi.")
			return
		}
		binary = fetched
	}
	if id == "networkserver" || id == "vpnmanager" {
		ensureVPNTools()
	}
	storagePath := in.qucloudStoragePath(dir)
	for _, p := range []string{dir, dir + "/data", dir + "/storage", dir + "/config"} {
		if os.Mkdir(p, 0700) != nil {
			done(false, "Persiapan folder native gagal.")
			return
		}
	}
	if id == "qucloud" && in.MigrationURL != "" {
		downloadCtx, downloadCancel := context.WithTimeout(context.Background(), 2*time.Hour)
		downloaded, e := downloadQcmig(downloadCtx, in.MigrationURL, dir+"/config")
		downloadCancel()
		if e != nil {
			done(false, "Paket .qcmig gagal diunduh dari link HTTPS. Periksa link download lalu ulangi.")
			return
		}
		defer os.Remove(downloaded)
		in.MigrationFile = downloaded
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	env := []string{}
	started := false
	udpFirewall := ""
	writeUnit := func() bool {
		execStart := binary
		if id == "qucloud" {
			execStart = panelBinary() + " qucloud-proxy"
		}
		unit := fmt.Sprintf("[Unit]\nDescription=Home Labs %s\nAfter=network.target\n\n[Service]\nType=simple\nWorkingDirectory=%s\nEnvironmentFile=%s/config/env\nExecStart=%s\nRestart=on-failure\nRestartSec=15s\nUMask=0077\nTimeoutStopSec=30s\n\n[Install]\nWantedBy=default.target\n", id, dir, dir, execStart)
		return os.MkdirAll(m.dir+"/native-units", 0700) == nil && os.WriteFile(m.dir+"/native-units/"+nativeApps[id].Unit+".service", []byte(unit), 0600) == nil
	}
	if id == "qucloud" && in.MigrationFile != "" {
		if !m.restoreQcmig(ctx, in, binary, dir) {
			done(false, "Restore .qcmig gagal atau tidak terverifikasi. Periksa passphrase paket; paket asal tidak diubah, data tujuan dipertahankan untuk pemeriksaan.")
			return
		}
		b, e := os.ReadFile(dir + "/config/env")
		if e != nil {
			done(false, "Konfigurasi hasil restore .qcmig tidak ditemukan.")
			return
		}
		env = strings.Split(strings.TrimSpace(string(b)), "\n")
	} else if id == "qucloud" {
		if !ensureStoragePath(storagePath) {
			done(false, "Folder storage lokal "+storagePath+" gagal dibuat. Periksa izin folder induknya, lalu ulangi.")
			return
		}
		env = append(qucloudTargetEnv(binary, dir, storagePath, in),
			"ENCRYPTION_KEYS=v1="+secretKey(),
			"ENCRYPTION_KEY_ACTIVE=v1",
			"CSRF_HMAC_KEY="+secretKey(),
		)
		envBytes := []byte(strings.Join(env, "\n") + "\n")
		if os.WriteFile(dir+"/config/env", envBytes, 0600) != nil || os.WriteFile(dir+"/.env", envBytes, 0600) != nil || !writeUnit() {
			done(false, "Konfigurasi Qucloud gagal disimpan.")
			return
		}
		if !m.startNative(ctx, id, binary, dir, env, in.Port) {
			done(false, "UI Qucloud belum merespons 200 di port pilihan atau /healthz gagal. Periksa bundel biner, migrations, dan web.")
			return
		}
		started = true
		cmd := exec.CommandContext(ctx, binary, "admin", "bootstrap", "--email", in.AdminEmail, "--name", in.AdminName)
		cmd.Env = append(os.Environ(), env...)
		cmd.Stdin = strings.NewReader(in.InitialPassword + "\n")
		if cmd.Run() != nil {
			done(false, "Admin Qucloud gagal dibuat. Periksa biner dan kata sandi minimal 15 karakter.")
			return
		}
	} else if id == "vpnmanager" {
		secret := totpSecret()
		env = []string{
			"ADMIN_USER=admin",
			"ADMIN_PASS=" + in.InitialPassword,
			"ADMIN_TOTP=" + secret,
			"LISTEN=127.0.0.1:" + strconv.Itoa(in.Port),
			"DB_PATH=" + dir + "/data/data.json",
			"WG_IFACE=wg0",
			"WG_DIR=" + dir + "/data/wireguard",
			"OVPN_DIR=" + dir + "/data/openvpn",
			"ENDPOINT=",
			"OVPN_ENDPOINT=",
			"OVPN_SUBNET=10.9.0.0/24",
			"OVPN_SOCK=" + dir + "/data/openvpn/management.sock",
			"GUARD_PREFIX=rvpn" + strconv.Itoa(in.Port) + "_",
		}
		if os.MkdirAll(dir+"/data/wireguard", 0700) != nil || os.MkdirAll(dir+"/data/openvpn/ccd", 0700) != nil || os.WriteFile(dir+"/config/env", []byte(strings.Join(env, "\n")+"\n"), 0600) != nil || os.WriteFile(dir+"/config/admin-totp.txt", []byte(secret+"\n"), 0600) != nil || os.WriteFile(dir+"/data/openvpn/server.conf.example", []byte(openvpnServerTemplate(dir)), 0600) != nil {
			done(false, "Konfigurasi VPN Manager gagal disimpan.")
			return
		}
	} else {
		env = []string{"WG_DIR=" + dir + "/data", "WG_LISTEN=127.0.0.1:" + strconv.Itoa(in.Port), "WG_EXTERNAL_ALLOW=", "WG_SERVER_IFACE=wgs0", "WG_SERVER_PORT=51821", "WG_SERVER_ENDPOINT="}
		if os.WriteFile(dir+"/config/env", []byte(strings.Join(env, "\n")+"\n"), 0600) != nil {
			done(false, "Konfigurasi Network Server gagal disimpan.")
			return
		}
		cmd := exec.CommandContext(ctx, binary, "passwd")
		cmd.Env = append(os.Environ(), env...)
		cmd.Stdin = strings.NewReader(in.InitialPassword + "\n" + in.InitialPassword + "\n")
		if cmd.Run() != nil || !regular(dir+"/data/password") {
			done(false, "Kata sandi admin Network Server gagal disimpan.")
			return
		}
		udpFirewall = openUDPFirewall(ctx, "wgs0", 51821)
	}
	if !writeUnit() {
		done(false, "Unit layanan native gagal disimpan.")
		return
	}
	if !started && !m.startNative(ctx, id, binary, dir, env, in.Port) {
		done(false, "Layanan native belum merespons pada port lokal.")
		return
	}
	installed := obj{"job": job, "port": in.Port, "id": id, "native": true, "binary": binary, "storage": "lokal", "storagePath": storagePath, "inode": identity(dir).Ino, "firewall": firewall}
	if udpFirewall != "" {
		installed["udpFirewall"] = udpFirewall
		installed["udpPort"] = 51821
	}
	if id == "qucloud" {
		origin, secure := in.qucloudOrigin()
		installed["accessMode"] = "http"
		installed["origin"] = origin
		if secure {
			installed["accessMode"] = "https"
			installed["domain"] = strings.ToLower(strings.TrimSpace(in.Domain))
		}
	}
	if atomicWrite(m.dir+"/installed-"+id, installed) != nil {
		done(false, "Identitas instalasi native gagal dicatat.")
		return
	}
	done(true, "Terpasang")
}

var migrationClient = &http.Client{}

const maxMigrationBytes = 32 << 30

func downloadQcmig(ctx context.Context, rawURL, destDir string) (string, error) {
	if !validMigrationURL(rawURL) {
		return "", fmt.Errorf("link migrasi tidak valid")
	}
	parsed, _ := url.Parse(rawURL)
	if _, e := resolveMigrationHost(ctx, parsed.Hostname()); e != nil {
		return "", e
	}
	client := *migrationClient
	if transport, ok := client.Transport.(*http.Transport); ok && transport != nil {
		cloned := transport.Clone()
		underlying := cloned.DialContext
		cloned.DialContext = func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			host, port, e := net.SplitHostPort(addr)
			if e != nil {
				return nil, e
			}
			ips, e := resolveMigrationHost(dialCtx, host)
			if e != nil {
				return nil, e
			}
			if underlying != nil {
				return underlying(dialCtx, network, addr)
			}
			dialer := net.Dialer{Timeout: 30 * time.Second}
			var last error
			for _, ip := range ips {
				conn, e := dialer.DialContext(dialCtx, network, net.JoinHostPort(ip.String(), port))
				if e == nil {
					return conn, nil
				}
				last = e
			}
			return nil, last
		}
		client.Transport = cloned
	} else if client.Transport == nil {
		client.Transport = &http.Transport{
			Proxy: nil,
			DialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
				host, port, e := net.SplitHostPort(addr)
				if e != nil {
					return nil, e
				}
				ips, e := resolveMigrationHost(dialCtx, host)
				if e != nil {
					return nil, e
				}
				dialer := net.Dialer{Timeout: 30 * time.Second}
				var last error
				for _, ip := range ips {
					conn, e := dialer.DialContext(dialCtx, network, net.JoinHostPort(ip.String(), port))
					if e == nil {
						return conn, nil
					}
					last = e
				}
				return nil, last
			},
			TLSHandshakeTimeout:   30 * time.Second,
			ResponseHeaderTimeout: 60 * time.Second,
		}
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.Scheme != "https" || req.URL.User != nil || !validMigrationURL(req.URL.String()) {
			return fmt.Errorf("pengalihan link migrasi ditolak")
		}
		if _, e := resolveMigrationHost(req.Context(), req.URL.Hostname()); e != nil {
			return fmt.Errorf("pengalihan link migrasi ditolak")
		}
		return nil
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if e != nil {
		return "", e
	}
	res, e := client.Do(req)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || res.ContentLength > maxMigrationBytes {
		return "", fmt.Errorf("unduhan migrasi ditolak: %s", res.Status)
	}
	f, e := os.CreateTemp(destDir, ".download-*.qcmig")
	if e != nil {
		return "", e
	}
	name := f.Name()
	fail := func(err error) (string, error) {
		f.Close()
		os.Remove(name)
		return "", err
	}
	if e = f.Chmod(0600); e != nil {
		return fail(e)
	}
	n, e := io.Copy(f, io.LimitReader(res.Body, maxMigrationBytes+1))
	if e != nil {
		return fail(e)
	}
	if n < 1 || n > maxMigrationBytes {
		return fail(fmt.Errorf("ukuran paket migrasi tidak valid"))
	}
	if e = f.Sync(); e != nil {
		return fail(e)
	}
	if e = f.Close(); e != nil {
		os.Remove(name)
		return "", e
	}
	return name, nil
}

func (m *module) restoreQcmig(ctx context.Context, in installRequest, binary, dir string) bool {
	if !regular(binary) || !regular(in.MigrationFile) {
		return false
	}
	before := digest(in.MigrationFile)
	passEnv := append(os.Environ(), "QUCLOUD_MIGRATION_PASSPHRASE="+in.MigrationPassphrase)
	verify := exec.CommandContext(ctx, binary, "migration", "verify", "--file", in.MigrationFile)
	verify.Env = passEnv
	if verify.Run() != nil {
		return false
	}
	storagePath := in.qucloudStoragePath(dir)
	target := qucloudTargetEnv(binary, dir, storagePath, in)
	if os.WriteFile(dir+"/.env", []byte(strings.Join(target, "\n")+"\n"), 0600) != nil {
		return false
	}
	restore := exec.CommandContext(ctx, binary, "migration", "import", "--file", in.MigrationFile, "--dir", dir)
	restore.Env = passEnv
	if restore.Run() != nil || digest(in.MigrationFile) != before || !regular(dir+"/data/qucloud.db") {
		return false
	}
	if !moveStorageTree(dir+"/storage", storagePath) {
		return false
	}
	raw, e := os.ReadFile(dir + "/.env")
	if e != nil {
		return false
	}
	merged := rewriteEnvKeys(raw, target)
	return os.WriteFile(dir+"/.env", merged, 0600) == nil && os.WriteFile(dir+"/config/env", merged, 0600) == nil
}

func (m *module) startNative(ctx context.Context, id, binary, dir string, env []string, port int) bool {
	ready := func() bool {
		if id == "qucloud" {
			return qucloudReady(ctx, port)
		}
		return connectorReady(ctx, port, connectorPath(id))
	}
	if exec.CommandContext(ctx, "systemctl", "--user", "daemon-reload").Run() == nil {
		unit := nativeApps[id].Unit + ".service"
		src := m.dir + "/native-units/" + unit
		dstDir := filepath.Join(os.Getenv("HOME"), ".config/systemd/user")
		if os.MkdirAll(dstDir, 0700) == nil {
			b, e := os.ReadFile(src)
			if e == nil && os.WriteFile(dstDir+"/"+unit, b, 0600) == nil && exec.CommandContext(ctx, "systemctl", "--user", "enable", "--now", unit).Run() == nil {
				if ready() {
					return true
				}
				exec.CommandContext(ctx, "systemctl", "--user", "stop", unit).Run()
				return false
			}
		}
	}
	execBinary, args := binary, []string{}
	if id == "qucloud" {
		panel := panelBinary()
		if strings.HasSuffix(panel, ".test") && os.Getenv("HL_PANEL_BINARY") == "" {
			child := exec.Command(binary)
			child.Dir = dir
			child.Env = append(os.Environ(), env...)
			log, e := os.OpenFile(dir+"/config/service.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if e != nil {
				return false
			}
			child.Stdout, child.Stderr = log, log
			if child.Start() != nil {
				log.Close()
				return false
			}
			os.WriteFile(dir+"/config/pid", []byte(strconv.Itoa(child.Process.Pid)), 0600)
			go child.Wait()
			webDir, internalPort := "", 0
			for _, line := range env {
				if v, ok := strings.CutPrefix(line, "HL_QC_WEB="); ok {
					webDir = v
				}
				if v, ok := strings.CutPrefix(line, "HL_QC_INTERNAL_PORT="); ok {
					internalPort, _ = strconv.Atoi(v)
				}
			}
			if webDir == "" || internalPort == 0 {
				child.Process.Kill()
				return false
			}
			srv := &http.Server{Addr: "127.0.0.1:" + strconv.Itoa(port), Handler: qucloudProxyHandler(webDir, internalPort), ReadHeaderTimeout: 15 * time.Second}
			go srv.ListenAndServe()
			if !ready() {
				srv.Close()
				child.Process.Kill()
				return false
			}
			return true
		}
		execBinary, args = panel, []string{"qucloud-proxy"}
	}
	cmd := exec.Command(execBinary, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	log, e := os.OpenFile(dir+"/config/service.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return false
	}
	cmd.Stdout, cmd.Stderr = log, log
	if cmd.Start() != nil {
		log.Close()
		return false
	}
	os.WriteFile(dir+"/config/pid", []byte(strconv.Itoa(cmd.Process.Pid)), 0600)
	go cmd.Wait()
	if !ready() {
		cmd.Process.Kill()
		return false
	}
	return true
}
