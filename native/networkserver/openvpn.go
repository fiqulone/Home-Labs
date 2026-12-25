package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var allowed = words("client proto remote port remote-random resolv-retry nobind persist-key persist-tun remote-cert-tls verify-x509-name ns-cert-type peer-fingerprint cipher data-ciphers data-ciphers-fallback ncp-ciphers auth tls-client tls-version-min tls-cipher tls-ciphersuites tls-groups ecdh-curve key-direction comp-lzo compress allow-compression mute mute-replay-warnings reneg-sec hand-window tran-window tun-mtu mssfix fragment explicit-exit-notify keepalive ping ping-restart inactive float redirect-gateway route route-ipv6 route-nopull pull pull-filter sndbuf rcvbuf fast-io auth-nocache auth-retry http-proxy-option socks-proxy-retry connect-retry connect-retry-max connect-timeout server-poll-timeout")

var blocks = words("ca cert key tls-auth tls-crypt tls-crypt-v2 pkcs12 extra-certs connection auth-user-pass peer-fingerprint")

var external = words("ca cert key tls-auth tls-crypt tls-crypt-v2 pkcs12 extra-certs secret")

func words(list string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(list) {
		m[w] = true
	}
	return m
}

func sanitizeOvpn(config, username, password string) (string, string, error) {
	out := []string{}
	block, auth := "", ""
	inline := []string{}
	needsAuth, hasRemote := false, false
	for _, raw := range strings.Split(strings.ReplaceAll(config, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if block != "" && block != "connection" {
			closing := line == "</"+block+">"
			if block == "auth-user-pass" {
				if !closing {
					inline = append(inline, line)
				}
			} else {
				out = append(out, line)
			}
			if closing {
				block = ""
			}
			continue
		}
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if block == "connection" && line == "</connection>" {
			out = append(out, line)
			block = ""
			continue
		}
		if strings.HasPrefix(line, "<") {
			tag := strings.Trim(line, "<>")
			if block != "" || !blocks[tag] || line != "<"+tag+">" {
				return "", "", errors.New("Blok " + line + " tidak didukung.")
			}
			block = tag
			if tag == "auth-user-pass" {
				needsAuth = true
			} else {
				out = append(out, line)
			}
			continue
		}
		f := strings.Fields(line)
		key := strings.TrimPrefix(f[0], "--")
		switch {
		case key == "http-proxy" || key == "socks-proxy":
			if len(f) < 3 || (len(f) > 3 && f[3] != "auto" && f[3] != "auto-nct") {
				return "", "", errors.New("Proxy dengan file login terpisah tidak didukung.")
			}
			out = append(out, line)
		case key == "auth-user-pass":
			needsAuth = true
		case key == "dev" || key == "dev-type":
			if len(f) > 1 && strings.HasPrefix(f[1], "tap") {
				return "", "", errors.New("Mode tap tidak didukung, pakai tun.")
			}
		case external[key]:
			return "", "", errors.New("File ." + "ovpn harus menyatukan sertifikat di dalamnya (baris \"" + key + "\" menunjuk file terpisah).")
		case allowed[key]:
			hasRemote = hasRemote || key == "remote"
			out = append(out, line)
		}
	}
	if block != "" {
		return "", "", errors.New("Blok <" + block + "> tidak ditutup.")
	}
	if !hasRemote {
		return "", "", errors.New("File OpenVPN tidak lengkap: baris remote tidak ada.")
	}
	if needsAuth {
		if username == "" && len(inline) >= 2 {
			username, password = inline[0], inline[1]
		}
		if username == "" || password == "" || strings.ContainsAny(username+password, "\r\n") {
			return "", "", errors.New("Username dan password VPN wajib diisi.")
		}
		auth = username + "\n" + password + "\n"
	}
	return strings.Join(out, "\n") + "\n", auth, nil
}

func describeOvpn(config string) (string, [][2]string) {
	v := map[string][]string{}
	for _, line := range strings.Split(config, "\n") {
		f := strings.Fields(line)
		if len(f) > 1 && v[f[0]] == nil {
			v[f[0]] = f[1:]
		}
	}
	first := func(key, fallback string) string {
		if len(v[key]) > 0 {
			return v[key][0]
		}
		return fallback
	}
	remote := v["remote"]
	endpoint := "-"
	if len(remote) > 0 {
		port := first("port", "1194")
		if len(remote) > 1 {
			port = remote[1]
		}
		endpoint = remote[0] + ":" + port
	}
	return endpoint, [][2]string{{"Transport", first("proto", "udp")}, {"Cipher", first("data-ciphers", first("cipher", "Otomatis"))}}
}

func (s *server) file(name, ext string) string { return filepath.Join(s.dir, name+ext) }

func (s *server) ovpn(name string) string { return s.file(name, ".ovpn") }

func (s *server) isOvpn(name string) bool {
	_, err := os.Stat(s.ovpn(name))
	return err == nil
}

func (s *server) pid(name string) int {
	data, _ := os.ReadFile(s.file(name, ".pid"))
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return pid
}

func (s *server) alive(name string) bool {
	pid := s.pid(name)
	if pid <= 0 {
		return false
	}
	cmd, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	return err == nil && strings.Contains(string(cmd), s.ovpn(name))
}

func (s *server) ovpnState(name string) (string, string) {
	if !s.active[name] {
		return "down", s.failed[name]
	}
	data, _ := os.ReadFile(s.file(name, ".log"))
	log := string(data)
	if !s.alive(name) {
		lines := strings.Split(strings.TrimSpace(log), "\n")
		reason := lines[len(lines)-1]
		for _, line := range lines {
			if strings.Contains(line, "AUTH_FAILED") || strings.Contains(line, "Options error") || strings.Contains(line, "ERROR") {
				reason = line
			}
		}
		return "down", reason
	}
	if strings.LastIndex(log, "Initialization Sequence Completed") > strings.LastIndex(log, "process restarting") {
		return "up", ""
	}
	return "connecting", ""
}

func defaultRoute(family string) (gateway, device, source string) {
	out, _ := exec.Command("ip", family, "route", "show", "default").Output()
	f := strings.Fields(strings.SplitN(string(out), "\n", 2)[0])
	for i := 0; i+1 < len(f); i++ {
		switch f[i] {
		case "via":
			gateway = f[i+1]
		case "dev":
			device = f[i+1]
		}
	}
	if addr := deviceAddr(device, family == "-6"); addr != "" {
		source = addr
	} else if family == "-4" {
		source = localIP("udp4", "1.1.1.1:53")
	} else {
		source = localIP("udp6", "[2606:4700:4700::1111]:53")
	}
	return
}

const table = "51999"

func unpin() {
	for _, family := range []string{"-4", "-6"} {
		for _, e := execPriv("", "ip", family, "rule", "del", "table", table); e == nil; _, e = execPriv("", "ip", family, "rule", "del", "table", table) {
		}
		execPriv("", "ip", family, "route", "flush", "table", table)
	}
}

func pin() {
	unpin()
	for _, family := range []string{"-4", "-6"} {
		gateway, device, source := defaultRoute(family)
		if device == "" || source == "" || isTunnelDev(device) {
			continue
		}
		route := []string{family, "route", "add", "default", "dev", device, "table", table}
		if gateway != "" {
			route = append(route, "via", gateway, "onlink")
		}
		if _, e := execPriv("", append([]string{"ip"}, route...)...); e == nil {
			execPriv("", "ip", family, "rule", "add", "from", source, "table", table, "priority", "100")
		}
	}
}

func (s *server) startOvpn(name string) error {
	pin()
	args := []string{"--config", s.ovpn(name), "--dev", name, "--dev-type", "tun", "--script-security", "1", "--verb", "3", "--log", s.file(name, ".log"), "--writepid", s.file(name, ".pid"), "--daemon"}
	if _, err := os.Stat(s.file(name, ".auth")); err == nil {
		args = append(args, "--auth-user-pass", s.file(name, ".auth"), "--auth-nocache")
	}
	if _, err := os.Stat(s.file(name, ".pass")); err == nil {
		args = append(args, "--askpass", s.file(name, ".pass"))
	}
	os.Remove(s.file(name, ".log"))
	os.Remove(s.file(name, ".pid"))
	if err := run("openvpn", args...); err != nil {
		data, _ := os.ReadFile(s.file(name, ".log"))
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		unpin()
		return errors.New(err.Error() + " " + lines[len(lines)-1])
	}
	for i := 0; i < 40 && s.pid(name) == 0; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	s.active[name] = true
	return nil
}

func (s *server) stopOvpn(name string) error {
	if !s.active[name] {
		return nil
	}
	delete(s.active, name)
	if s.alive(name) {
		pid := s.pid(name)
		if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
			return err
		}
		for i := 0; i < 100 && s.alive(name); i++ {
			time.Sleep(50 * time.Millisecond)
		}
		if s.alive(name) {
			syscall.Kill(pid, syscall.SIGKILL)
		}
	}
	unpin()
	os.Remove(s.file(name, ".pid"))
	return nil
}
