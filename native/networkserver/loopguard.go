package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func isTunnelDev(device string) bool {
	data, err := os.ReadFile("/sys/class/net/" + device + "/uevent")
	if err != nil {
		return false
	}
	return strings.Contains(string(data), "DEVTYPE=wireguard") || strings.Contains(string(data), "DEVTYPE=tun")
}

func deviceAddr(device string, v6 bool) string {
	link, err := net.InterfaceByName(device)
	if err != nil {
		return ""
	}
	addrs, _ := link.Addrs()
	for _, a := range addrs {
		ip, _, err := net.ParseCIDR(a.String())
		if err != nil || ip.IsLinkLocalUnicast() || ip.IsLoopback() {
			continue
		}
		if (ip.To4() == nil) == v6 {
			return ip.String()
		}
	}
	return ""
}

func lanIP(family string) string {
	_, device, source := defaultRoute(family)
	if device == "" || isTunnelDev(device) {
		return ""
	}
	if addr := deviceAddr(device, family == "-6"); addr != "" {
		return addr
	}
	return source
}

func coveredByAllowed(ip net.IP, allowed string) bool {
	for _, part := range strings.Split(allowed, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			if parsed := net.ParseIP(part); parsed != nil && parsed.Equal(ip) {
				return true
			}
			continue
		}
		_, network, err := net.ParseCIDR(part)
		if err == nil && network.Contains(ip) {
			return true
		}
	}
	return false
}

func (s *server) pinEndpoint(name string, v map[string]string) {
	s.unpinEndpoint(name)
	host, _, err := net.SplitHostPort(v["peer.endpoint"])
	if err != nil {
		return
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return
	}
	if s.pins == nil {
		s.pins = map[string][]pinnedRoute{}
	}
	for _, ip := range ips {
		if !coveredByAllowed(ip, v["peer.allowedips"]) {
			continue
		}
		family, prefix := "-4", ip.String()+"/32"
		if ip.To4() == nil {
			family, prefix = "-6", ip.String()+"/128"
		}
		out, err := exec.Command("ip", family, "route", "get", ip.String()).Output()
		if err != nil {
			continue
		}
		gateway, device := "", ""
		fields := strings.Fields(strings.SplitN(string(out), "\n", 2)[0])
		for i := 0; i+1 < len(fields); i++ {
			switch fields[i] {
			case "via":
				gateway = fields[i+1]
			case "dev":
				device = fields[i+1]
			}
		}
		if device == "" || device == name {
			continue
		}
		args := []string{"ip", family, "route", "replace", prefix}
		if gateway != "" {
			args = append(args, "via", gateway)
		}
		args = append(args, "dev", device)
		if _, err := execPriv("", args...); err == nil {
			s.pins[name] = append(s.pins[name], pinnedRoute{family, prefix})
			s.event(name, "Route endpoint dipin lewat "+device+" supaya trafik tunnel tidak berputar")
		}
	}
}

func (s *server) unpinEndpoint(name string) {
	for _, pin := range s.pins[name] {
		execPriv("", "ip", pin.family, "route", "del", pin.prefix)
	}
	delete(s.pins, name)
}

func loopSuspect(txDelta, rxDelta int64, seconds float64) bool {
	return seconds >= 4 && txDelta > 15<<20 && rxDelta < 100<<10 && rxDelta*200 < txDelta
}

func (s *server) guardLoop(name string) {
	if !hasLink(name) {
		delete(s.watch, name)
		return
	}
	if s.watch == nil {
		s.watch = map[string]*watch{}
	}
	rx, tx := readCount(name, "rx_bytes"), readCount(name, "tx_bytes")
	now := time.Now()
	w := s.watch[name]
	if w == nil || tx < w.tx || rx < w.rx {
		s.watch[name] = &watch{rx: rx, tx: tx, at: now}
		return
	}
	seconds := now.Sub(w.at).Seconds()
	if seconds < 4 {
		return
	}
	if loopSuspect(tx-w.tx, rx-w.rx, seconds) {
		w.strikes++
	} else {
		w.strikes = 0
	}
	w.rx, w.tx, w.at = rx, tx, now
	if w.strikes < 2 {
		return
	}
	msg := "Trafik unggah meledak tanpa unduhan (loop routing tunnel). Tunnel dimatikan otomatis supaya kuota tidak habis. Periksa AllowedIPs dan endpoint, lalu sambungkan lagi."
	os.Remove(filepath.Join(s.dir, "active"))
	s.stop(name)
	if s.failed == nil {
		s.failed = map[string]string{}
	}
	s.failed[name] = msg
	s.event(name, msg)
}
