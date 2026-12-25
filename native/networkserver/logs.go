package main

import (
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var quoted = regexp.MustCompile("`[^']*'")

func tail(path string, n int) []string {
	data, _ := os.ReadFile(path)
	if len(data) > 65536 {
		data = data[len(data)-65536:]
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return []string{}
	}
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

func (s *server) event(name, text string) {
	lines := tail(s.file(name, ".events"), 150)
	stamp := time.Now().Format("2006-01-02 15:04:05 ")
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if line != "" {
			lines = append(lines, stamp+quoted.ReplaceAllString(line, "(disembunyikan)"))
		}
	}
	os.WriteFile(s.file(name, ".events"), []byte(strings.Join(lines, "\n")+"\n"), 0600)
}

var causes = []struct{ match, hint string }{
	{"AUTH_FAILED", "Username atau password VPN ditolak server. Pakai tombol Ganti login VPN."},
	{"private key password verification failed", "Passphrase private key salah. Pakai tombol Ganti login VPN."},
	{"VERIFY ERROR", "Sertifikat server tidak cocok atau sudah kedaluwarsa. Minta file .ovpn baru."},
	{"certificate has expired", "Sertifikat sudah kedaluwarsa. Minta file .ovpn baru."},
	{"TLS key negotiation failed", "Server tidak membalas. Cek alamat, port, protokol, dan firewall."},
	{"Cannot resolve host", "Nama host server tidak bisa dicari. Cek DNS atau tulisan alamatnya."},
	{"Name or service not known", "Nama host server tidak bisa dicari. Cek DNS atau tulisan alamatnya."},
	{"Temporary failure in name resolution", "DNS di server ini bermasalah."},
	{"Connection refused", "Port di server VPN tertutup atau layanannya mati."},
	{"Cannot open TUN/TAP", "Device /dev/net/tun tidak tersedia. Di Docker, tambahkan ke devices."},
	{"Operation not permitted", "Tidak punya izin jaringan. Jalankan sebagai root, di Docker tambahkan NET_ADMIN."},
	{"Unknown device type", "Kernel server ini tidak mendukung WireGuard."},
	{"Protocol not supported", "Kernel server ini tidak mendukung WireGuard."},
	{"Read-only file system", "Set net.ipv4.conf.all.src_valid_mark=1 di host Docker."},
	{"Key is not the correct length", "Ada kunci di file .conf yang formatnya salah."},
	{"Address already in use", "Alamat atau port sudah dipakai interface lain."},
	{"Options error", "File .ovpn berisi opsi yang tidak dikenali versi OpenVPN di server ini."},
	{"Inactivity timeout", "Koneksi terputus karena server berhenti membalas."},
}

func explain(lines []string) string {
	for i := len(lines) - 1; i >= 0; i-- {
		for _, c := range causes {
			if strings.Contains(lines[i], c.match) {
				return c.hint
			}
		}
	}
	return ""
}

func (s *server) diagnose(t tunnel, lines []string) string {
	if t.State == "up" {
		return ""
	}
	if t.State == "down" {
		if t.Error == "" {
			return ""
		}
		if hint := explain(lines); hint != "" {
			return hint
		}
		return "Koneksi gagal. Lihat baris log terakhir."
	}
	if hint := explain(lines); hint != "" && t.Proto == "openvpn" {
		return hint
	}
	if time.Now().Unix()-t.Since < 10 {
		return "Sedang menghubungi server."
	}
	if t.Proto == "wireguard" {
		host, _, err := net.SplitHostPort(t.Endpoint)
		if err == nil {
			if _, err := net.LookupHost(host); err != nil {
				return "Nama host " + host + " tidak bisa dicari."
			}
		}
		return "Belum ada handshake. Cek port UDP dan firewall server, pastikan public key perangkat ini sudah didaftarkan di server, dan jam kedua mesin benar."
	}
	return "Belum selesai terhubung. Cek alamat, port, dan firewall server."
}

func (s *server) logs(w http.ResponseWriter, r *http.Request) {
	name, err := s.find(r)
	if err != nil {
		fail(w, 404, err.Error())
		return
	}
	lines := tail(s.file(name, ".events"), 60)
	recent := lines
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasSuffix(lines[i], "Menyambungkan") {
			recent = lines[i:]
			break
		}
	}
	if s.isOvpn(name) {
		client := tail(s.file(name, ".log"), 80)
		lines = append(lines, client...)
		recent = append(append([]string{}, recent...), client...)
	}
	for _, t := range s.list() {
		if t.Name == name {
			reply(w, 200, map[string]any{"hint": s.diagnose(t, recent), "lines": lines})
			return
		}
	}
}
