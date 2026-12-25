package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var unitRe = regexp.MustCompile(`openvpn[^/\s]*\.service`)

type foreign struct {
	tunnel
	pid    int
	device string
}

func tunDevice(pid int) string {
	files, _ := filepath.Glob("/proc/" + strconv.Itoa(pid) + "/fdinfo/*")
	for _, f := range files {
		data, _ := os.ReadFile(f)
		for _, line := range strings.Split(string(data), "\n") {
			if name, ok := strings.CutPrefix(line, "iff:"); ok {
				return strings.TrimSpace(name)
			}
		}
	}
	return ""
}

func (s *server) externals() []foreign {
	own := map[string]bool{}
	for _, name := range s.names() {
		own[name] = true
	}
	if st, err := s.serverState(); err == nil {
		own[st.Name] = true
	}
	found := []foreign{}
	add := func(name, proto, device, source string, pid int) {
		t := tunnel{Name: name, Proto: proto, Address: "-", Endpoint: source, Details: [][2]string{{"Interface", device}, {"Sumber", source}}, State: "up", External: true}
		if device != "" && hasLink(device) {
			if a := address(device); a != "" {
				t.Address = a
			}
			t.Rx, t.Tx = readCount(device, "rx_bytes"), readCount(device, "tx_bytes")
			t.TotalRx, t.TotalTx = t.Rx, t.Tx
		}
		found = append(found, foreign{t, pid, device})
	}
	out, _ := wgOutput("show", "interfaces")
	for _, name := range strings.Fields(string(out)) {
		if !own[name] && hasLink(name) {
			add(name, "wireguard", name, "Di luar dashboard", 0)
		}
	}
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	self, _ := os.Readlink("/proc/self/ns/net")
	for _, dir := range dirs {
		data, err := os.ReadFile(dir + "/cmdline")
		if err != nil {
			continue
		}
		args := strings.Split(strings.TrimRight(string(data), "\x00"), "\x00")
		if filepath.Base(args[0]) != "openvpn" || strings.Contains(string(data), s.dir+"/") {
			continue
		}
		if ns, _ := os.Readlink(dir + "/ns/net"); ns != self {
			continue
		}
		pid, _ := strconv.Atoi(filepath.Base(dir))
		config := ""
		for i, a := range args {
			if a == "--config" && i+1 < len(args) {
				config = args[i+1]
			}
		}
		if config == "" && len(args) == 2 {
			config = args[1]
		}
		label := strings.TrimSuffix(filepath.Base(config), filepath.Ext(config))
		if config == "" {
			label = "openvpn"
		}
		add(label+"@"+strconv.Itoa(pid), "openvpn", tunDevice(pid), "Di luar dashboard", pid)
	}
	return found
}

func systemd(unit string) bool {
	return exec.Command("systemctl", "is-active", "--quiet", unit).Run() == nil
}

func externalAllowed(name string) bool {
	for _, item := range strings.Split(os.Getenv("WG_EXTERNAL_ALLOW"), ",") {
		if strings.TrimSpace(item) == name && name != "" {
			return true
		}
	}
	return false
}

func (s *server) externalDown(w http.ResponseWriter, r *http.Request) (int, error) {
	var in struct{ Confirm string }
	if r.Body != nil {
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in)
	}
	name := r.PathValue("name")
	if in.Confirm != name && !externalAllowed(name) {
		return 403, errors.New("Koneksi eksternal bawaan host dilindungi. Kirim konfirmasi eksplisit nama interface atau isi WG_EXTERNAL_ALLOW di config/env.")
	}
	for _, e := range s.externals() {
		if e.Name != r.PathValue("name") {
			continue
		}
		var err error
		if e.Proto == "wireguard" {
			_, missing := os.Stat("/etc/wireguard/" + e.Name + ".conf")
			switch {
			case systemd("wg-quick@" + e.Name):
				err = run("systemctl", "stop", "wg-quick@"+e.Name)
			case missing == nil:
				err = run("wg-quick", "down", e.Name)
			default:
				err = run("ip", "link", "delete", "dev", e.Name)
			}
		} else {
			cgroup, _ := os.ReadFile("/proc/" + strconv.Itoa(e.pid) + "/cgroup")
			if unit := unitRe.FindString(string(cgroup)); unit != "" && systemd(unit) {
				err = run("systemctl", "stop", unit)
			} else {
				err = syscall.Kill(e.pid, syscall.SIGTERM)
			}
			for i := 0; i < 60 && err == nil; i++ {
				if data, _ := os.ReadFile("/proc/" + strconv.Itoa(e.pid) + "/cmdline"); len(data) == 0 {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
		}
		if err != nil {
			return 500, err
		}
		return 0, nil
	}
	return 404, errors.New("Koneksi itu sudah tidak aktif.")
}

func (s *server) reconcileCredentials(name, config, auth string) error {
	if auth == "" {
		if err := os.Remove(s.file(name, ".auth")); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if !strings.Contains(config, "ENCRYPTED") {
		if err := os.Remove(s.file(name, ".pass")); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (s *server) replace(w http.ResponseWriter, r *http.Request) (int, error) {
	name, err := s.find(r)
	if err != nil {
		return 404, err
	}
	var in struct{ Proto, Config, Username, Password, Passphrase string }
	if !decodeJSON(w, r, 262144, &in) {
		return 400, errors.New("File tidak valid.")
	}
	if (in.Proto == "openvpn") != s.isOvpn(name) {
		return 400, errors.New("Jenis file harus sama dengan server ini. Untuk protokol lain, impor sebagai server baru.")
	}
	var config, auth, path string
	if s.isOvpn(name) {
		path = s.ovpn(name)
		if in.Username == "" {
			saved, _ := os.ReadFile(s.file(name, ".auth"))
			if lines := strings.Split(string(saved), "\n"); len(lines) > 1 {
				in.Username, in.Password = lines[0], lines[1]
			}
		}
		config, auth, err = sanitizeOvpn(in.Config, in.Username, in.Password)
		if err == nil && strings.Contains(config, "ENCRYPTED") {
			if in.Passphrase != "" {
				err = os.WriteFile(s.file(name, ".pass"), []byte(in.Passphrase+"\n"), 0600)
			} else if _, missing := os.Stat(s.file(name, ".pass")); missing != nil {
				err = errors.New("Private key terkunci, isi passphrase.")
			}
		}
	} else {
		path = s.conf(name)
		config, err = sanitize(in.Config)
	}
	if err != nil {
		return 400, err
	}
	active := s.active[name] || (!s.isOvpn(name) && hasLink(name))
	if err := s.stop(name); err != nil {
		return 500, err
	}
	if auth != "" {
		if err := os.WriteFile(s.file(name, ".auth"), []byte(auth), 0600); err != nil {
			return 500, err
		}
	}
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		return 500, err
	}
	if s.isOvpn(name) {
		if err := s.reconcileCredentials(name, config, auth); err != nil {
			return 500, err
		}
	}
	s.event(name, "Config diganti")
	if active {
		if err := s.connect(name); err != nil {
			return 500, err
		}
	}
	return 0, nil
}
