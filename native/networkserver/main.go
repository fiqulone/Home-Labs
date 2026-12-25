package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed index.html
var page []byte

func decodeJSON(w http.ResponseWriter, r *http.Request, limit int64, to any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	if decoder.Decode(to) != nil {
		return false
	}
	var extra any
	return decoder.Decode(&extra) == io.EOF
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_=+.-]{0,14}$`)

type counter struct {
	TotalRx int64 `json:"totalRx"`
	TotalTx int64 `json:"totalTx"`
	LastRx  int64 `json:"lastRx"`
	LastTx  int64 `json:"lastTx"`
	Since   int64 `json:"since"`
}

type tunnel struct {
	Name     string      `json:"name"`
	Proto    string      `json:"proto"`
	Address  string      `json:"address"`
	Endpoint string      `json:"endpoint"`
	Details  [][2]string `json:"details"`
	State    string      `json:"state"`
	Error    string      `json:"error"`
	Since    int64       `json:"since"`
	Rx       int64       `json:"rx"`
	Tx       int64       `json:"tx"`
	TotalRx  int64       `json:"totalRx"`
	TotalTx  int64       `json:"totalTx"`
	External bool        `json:"external"`
}

type pinnedRoute struct {
	family string
	prefix string
}

type watch struct {
	rx, tx  int64
	at      time.Time
	strikes int
}

type server struct {
	mu     sync.Mutex
	dir    string
	auth   *auth
	stats  map[string]*counter
	failed map[string]string
	active map[string]bool
	pins   map[string][]pinnedRoute
	watch  map[string]*watch
}

func (s *server) conf(name string) string { return filepath.Join(s.dir, name+".conf") }

func hasLink(name string) bool {
	_, err := net.InterfaceByName(name)
	return err == nil
}

func commandError(name string, out []byte, err error) error {
	lines := []string{}
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, quoted.ReplaceAllString(line, "(disembunyikan)"))
		}
	}
	detail := ""
	if len(lines) > 0 {
		detail = lines[len(lines)-1]
	}
	if detail == "" && err != nil {
		detail = err.Error()
		if errors.Is(err, exec.ErrNotFound) {
			detail = name + " belum terpasang di server. Update Home Labs lalu pasang ulang Network Server, atau pasang paket wireguard-tools dan openvpn."
		}
	}
	for _, cause := range causes {
		if strings.Contains(detail, cause.match) {
			detail += " " + cause.hint
			break
		}
	}
	return errors.New(name + " gagal: " + detail)
}

func run(name string, args ...string) error {
	out, err := execPriv("", append([]string{name}, args...)...)
	if err != nil {
		return commandError(name, out, err)
	}
	return nil
}

func (s *server) wgQuick(action, name string) error {
	out, err := execPriv("", "wg-quick", action, s.conf(name))
	s.event(name, string(out))
	if err != nil {
		return commandError("wg-quick", out, err)
	}
	return nil
}

func (s *server) names() []string {
	names := []string{}
	for _, ext := range []string{".conf", ".ovpn"} {
		files, _ := filepath.Glob(filepath.Join(s.dir, "*"+ext))
		for _, f := range files {
			names = append(names, strings.TrimSuffix(filepath.Base(f), ext))
		}
	}
	sort.Strings(names)
	return names
}

func (s *server) counter(name string) *counter {
	if s.stats[name] == nil {
		s.stats[name] = &counter{}
	}
	return s.stats[name]
}

func readCount(name, field string) int64 {
	data, _ := os.ReadFile("/sys/class/net/" + name + "/statistics/" + field)
	n, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return n
}

func (s *server) sample(name string) (rx, tx int64) {
	if !hasLink(name) {
		return
	}
	rx, tx = readCount(name, "rx_bytes"), readCount(name, "tx_bytes")
	c := s.counter(name)
	if rx < c.LastRx || tx < c.LastTx {
		c.LastRx, c.LastTx = 0, 0
	}
	c.TotalRx += rx - c.LastRx
	c.TotalTx += tx - c.LastTx
	c.LastRx, c.LastTx = rx, tx
	return
}

func wgOutput(args ...string) ([]byte, error) {
	out, err := exec.Command("wg", args...).Output()
	if err == nil && len(out) > 0 {
		return out, nil
	}
	return exec.Command("sudo", append([]string{"-n", "wg"}, args...)...).Output()
}

func handshake(name string) int64 {
	out, _ := wgOutput("show", name, "latest-handshakes")
	var last int64
	for _, line := range strings.Split(string(out), "\n") {
		if f := strings.Fields(line); len(f) == 2 {
			h, _ := strconv.ParseInt(f[1], 10, 64)
			last = max(last, h)
		}
	}
	return last
}

func address(name string) string {
	link, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	addrs, _ := link.Addrs()
	list := []string{}
	for _, a := range addrs {
		if !strings.HasPrefix(a.String(), "fe80") {
			list = append(list, a.String())
		}
	}
	return strings.Join(list, ", ")
}

func (s *server) save() {
	data, _ := json.Marshal(s.stats)
	tmp := filepath.Join(s.dir, "stats.tmp")
	if os.WriteFile(tmp, data, 0600) == nil {
		os.Rename(tmp, filepath.Join(s.dir, "stats.json"))
	}
}

func (s *server) list() []tunnel {
	out := []tunnel{}
	for _, name := range s.names() {
		t := tunnel{Name: name, State: "down", Address: "-"}
		if s.isOvpn(name) {
			data, err := os.ReadFile(s.ovpn(name))
			if err != nil {
				continue
			}
			t.Proto = "openvpn"
			t.Endpoint, t.Details = describeOvpn(string(data))
			t.State, t.Error = s.ovpnState(name)
		} else {
			data, err := os.ReadFile(s.conf(name))
			if err != nil {
				continue
			}
			v := parse(string(data))
			t.Proto = "wireguard"
			t.Endpoint = v["peer.endpoint"]
			t.Details = [][2]string{{"Allowed IPs", v["peer.allowedips"]}, {"Kunci publik peer", v["peer.publickey"]}}
			if v["interface.address"] != "" {
				t.Address = v["interface.address"]
			}
			t.Error = s.failed[name]
			if hasLink(name) {
				t.State = "connecting"
				if h := handshake(name); h > 0 && time.Now().Unix()-h < 190 {
					t.State = "up"
				}
			}
		}
		c := s.counter(name)
		if t.State != "down" {
			t.Rx, t.Tx = s.sample(name)
			t.Since = c.Since
			if a := address(name); a != "" {
				t.Address = a
			}
		}
		t.TotalRx, t.TotalTx = c.TotalRx, c.TotalTx
		out = append(out, t)
	}
	for _, e := range s.externals() {
		out = append(out, e.tunnel)
	}
	return out
}

func parse(config string) map[string]string {
	values := map[string]string{}
	section := ""
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if strings.HasPrefix(line, "[") {
			section = strings.ToLower(strings.Trim(line, "[]"))
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k := section + "." + strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if values[k] != "" {
			value = values[k] + ", " + value
		}
		values[k] = value
	}
	return values
}

func localIP(network, target string) string {
	c, err := net.Dial(network, target)
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func sanitize(config string) (string, error) {
	v := parse(config)
	if v["interface.privatekey"] == "" || v["peer.publickey"] == "" {
		return "", errors.New("File bukan konfigurasi WireGuard yang lengkap.")
	}
	blocked := map[string]bool{"preup": true, "postup": true, "predown": true, "postdown": true, "saveconfig": true, "dns": true, "table": true, "fwmark": true}
	rules := []string{}
	full := v["peer.allowedips"]
	add := func(flag, ip string) {
		if ip == "" {
			return
		}
		rule := "from " + ip + " table main priority 100"
		rules = append(rules, "PostUp = ip "+flag+" rule add "+rule+" || true", "PostDown = ip "+flag+" rule del "+rule+" || true")
	}
	if strings.Contains(full, "0.0.0.0/0") {
		add("-4", lanIP("-4"))
	}
	if strings.Contains(full, "::/0") {
		add("-6", lanIP("-6"))
	}
	keepalive := v["peer.persistentkeepalive"] != ""
	out := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(config, "\r", ""), "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		if line == "" {
			continue
		}
		key, _, _ := strings.Cut(line, "=")
		if blocked[strings.ToLower(strings.TrimSpace(key))] {
			continue
		}
		out = append(out, line)
		if !keepalive && strings.EqualFold(line, "[Peer]") {
			out = append(out, "PersistentKeepalive = 25")
		}
		if strings.EqualFold(line, "[Interface]") {
			out = append(out, rules...)
		}
	}
	return strings.Join(out, "\n") + "\n", nil
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func (s *server) protect(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		write := r.Method != http.MethodGet
		if !s.auth.valid(r, write) {
			fail(w, 401, "Sesi habis, masuk lagi.")
			return
		}
		if write && !sameSite(w, r) {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		h(w, r)
	}
}

func (s *server) guard(h func(http.ResponseWriter, *http.Request) (int, error)) http.HandlerFunc {
	return s.protect(func(w http.ResponseWriter, r *http.Request) {
		if code, err := h(w, r); err != nil {
			fail(w, code, err.Error())
			return
		}
		reply(w, 200, map[string]any{"tunnels": s.list()})
	})
}

func (s *server) create(w http.ResponseWriter, r *http.Request) (int, error) {
	var in struct{ Name, Proto, Config, Username, Password, Passphrase string }
	if !decodeJSON(w, r, 262144, &in) || !nameRe.MatchString(in.Name) {
		return 400, errors.New("Nama atau file tidak valid.")
	}
	if s.exists(in.Name) || hasLink(in.Name) {
		return 409, errors.New("Nama " + in.Name + " sudah dipakai.")
	}
	var config, auth, path string
	var err error
	switch in.Proto {
	case "wireguard":
		path = s.conf(in.Name)
		config, err = sanitize(in.Config)
	case "openvpn":
		path = s.ovpn(in.Name)
		config, auth, err = sanitizeOvpn(in.Config, in.Username, in.Password)
		if err == nil && strings.Contains(config, "ENCRYPTED") {
			if in.Passphrase == "" {
				err = errors.New("Private key terkunci, isi passphrase.")
			} else if werr := os.WriteFile(s.file(in.Name, ".pass"), []byte(in.Passphrase+"\n"), 0600); werr != nil {
				return 500, werr
			}
		}
	default:
		err = errors.New("Protokol tidak didukung.")
	}
	if err != nil {
		return 400, err
	}
	if auth != "" {
		if err := os.WriteFile(s.file(in.Name, ".auth"), []byte(auth), 0600); err != nil {
			return 500, err
		}
	}
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		return 500, err
	}
	if in.Proto == "openvpn" {
		if err := s.reconcileCredentials(in.Name, config, auth); err != nil {
			return 500, err
		}
	}
	return 0, nil
}

func (s *server) exists(name string) bool {
	_, err := os.Stat(s.conf(name))
	return err == nil || s.isOvpn(name)
}

func (s *server) find(r *http.Request) (string, error) {
	name := r.PathValue("name")
	if !nameRe.MatchString(name) || !s.exists(name) {
		return "", errors.New("Server tidak ditemukan.")
	}
	return name, nil
}

func (s *server) stop(name string) error {
	if s.isOvpn(name) {
		s.sample(name)
		if err := s.stopOvpn(name); err != nil {
			return err
		}
	} else if hasLink(name) {
		s.sample(name)
		if err := s.wgQuick("down", name); err != nil {
			return err
		}
	}
	s.unpinEndpoint(name)
	delete(s.watch, name)
	c := s.counter(name)
	if c.Since != 0 {
		s.event(name, "Diputuskan")
	}
	delete(s.failed, name)
	c.LastRx, c.LastTx, c.Since = 0, 0, 0
	s.save()
	return nil
}

func (s *server) up(w http.ResponseWriter, r *http.Request) (int, error) {
	name, err := s.find(r)
	if err != nil {
		return 404, err
	}
	if err := s.connect(name); err != nil {
		return 500, err
	}
	return 0, nil
}

func (s *server) connect(name string) error {
	for _, other := range s.names() {
		if err := s.stop(other); err != nil {
			return err
		}
	}
	os.WriteFile(filepath.Join(s.dir, "active"), []byte(name), 0600)
	s.event(name, "Menyambungkan")
	var err error
	if s.isOvpn(name) {
		err = s.startOvpn(name)
	} else {
		if data, rerr := os.ReadFile(s.conf(name)); rerr == nil {
			if cfg, serr := sanitize(string(data)); serr == nil {
				os.WriteFile(s.conf(name), []byte(cfg), 0600)
				s.pinEndpoint(name, parse(cfg))
			}
		}
		err = s.wgQuick("up", name)
		if err != nil {
			s.unpinEndpoint(name)
		}
	}
	if err != nil {
		s.failed[name] = err.Error()
		s.event(name, err.Error())
		return err
	}
	s.counter(name).Since = time.Now().Unix()
	s.save()
	return nil
}

func (s *server) down(w http.ResponseWriter, r *http.Request) (int, error) {
	name, err := s.find(r)
	if err != nil {
		return 404, err
	}
	os.Remove(filepath.Join(s.dir, "active"))
	if err := s.stop(name); err != nil {
		return 500, err
	}
	return 0, nil
}

func (s *server) credentials(w http.ResponseWriter, r *http.Request) (int, error) {
	name, err := s.find(r)
	if err != nil {
		return 404, err
	}
	var in struct{ Username, Password, Passphrase string }
	if !decodeJSON(w, r, 4096, &in) || !s.isOvpn(name) || strings.ContainsAny(in.Username+in.Password+in.Passphrase, "\r\n") {
		return 400, errors.New("Data login VPN tidak valid.")
	}
	files := map[string]string{}
	if in.Username != "" && in.Password != "" {
		files[".auth"] = in.Username + "\n" + in.Password + "\n"
	}
	if in.Passphrase != "" {
		files[".pass"] = in.Passphrase + "\n"
	}
	for ext, data := range files {
		if err := os.WriteFile(s.file(name, ext), []byte(data), 0600); err != nil {
			return 500, err
		}
	}
	return 0, nil
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) (int, error) {
	name, err := s.find(r)
	if err != nil {
		return 404, err
	}
	if err := s.stop(name); err != nil {
		return 500, err
	}
	for _, ext := range []string{".conf", ".ovpn", ".auth", ".pass", ".events", ".log", ".pid"} {
		if err := os.Remove(s.file(name, ext)); err != nil && !os.IsNotExist(err) {
			return 500, err
		}
	}
	delete(s.stats, name)
	s.save()
	return 0, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	dir := env("WG_DIR", "/var/lib/wgdash")
	if len(os.Args) > 1 && os.Args[1] == "passwd" {
		if err := setPassword(dir); err != nil {
			log.Fatal(err)
		}
		log.Println("password disimpan")
		return
	}
	s := &server{dir: dir, auth: newAuth(dir), stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}, pins: map[string][]pinnedRoute{}, watch: map[string]*watch{}}
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		log.Fatal(err)
	}
	if s.auth.hash() == "" {
		log.Println("password belum dibuat, jalankan: wgdash passwd")
	}
	if data, err := os.ReadFile(filepath.Join(s.dir, "stats.json")); err == nil {
		json.Unmarshal(data, &s.stats)
	}
	if data, err := os.ReadFile(filepath.Join(s.dir, "active")); err == nil {
		name := strings.TrimSpace(string(data))
		if nameRe.MatchString(name) && s.exists(name) && (s.isOvpn(name) || !hasLink(name)) {
			if err := s.connect(name); err != nil {
				log.Println(err)
			}
		}
	}
	if st, err := s.serverState(); err == nil {
		if _, err := os.Stat(filepath.Join(s.serverDir(), "active")); err == nil && !hasLink(st.Name) {
			if err := s.serverUpLocked(st); err != nil {
				log.Println(err)
			}
		}
	}
	go func() {
		for range time.Tick(5 * time.Second) {
			s.mu.Lock()
			for _, name := range s.names() {
				s.sample(name)
				s.guardLoop(name)
			}
			s.save()
			s.mu.Unlock()
		}
	}()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Write(page)
	})
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		if sameSite(w, r) {
			s.auth.login(w, r)
		}
	})
	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if sameSite(w, r) {
			s.auth.logout(w, r)
		}
	})
	mux.HandleFunc("GET /api/tunnels", s.guard(func(http.ResponseWriter, *http.Request) (int, error) { return 0, nil }))
	mux.HandleFunc("POST /api/touch", s.guard(func(http.ResponseWriter, *http.Request) (int, error) { return 0, nil }))
	mux.HandleFunc("GET /api/tunnels/{name}/log", s.protect(s.logs))
	mux.HandleFunc("POST /api/tunnels", s.guard(s.create))
	mux.HandleFunc("POST /api/tunnels/{name}/up", s.guard(s.up))
	mux.HandleFunc("POST /api/tunnels/{name}/down", s.guard(s.down))
	mux.HandleFunc("POST /api/tunnels/{name}/credentials", s.guard(s.credentials))
	mux.HandleFunc("DELETE /api/tunnels/{name}", s.guard(s.remove))
	mux.HandleFunc("PUT /api/tunnels/{name}/config", s.guard(s.replace))
	mux.HandleFunc("POST /api/tunnels/{name}/external-down", s.guard(s.externalDown))
	mux.HandleFunc("GET /api/server", s.protect(s.getServer))
	mux.HandleFunc("POST /api/server", s.protect(s.createServer))
	mux.HandleFunc("DELETE /api/server", s.protect(s.deleteServer))
	mux.HandleFunc("POST /api/server/{action}", s.protect(s.serverAction))
	mux.HandleFunc("POST /api/server/peers", s.protect(s.addPeer))
	mux.HandleFunc("DELETE /api/server/peers/{name}", s.protect(s.removePeer))
	mux.HandleFunc("GET /api/server/peers/{name}/config", s.protect(s.peerConfig))
	addr := env("WG_LISTEN", "127.0.0.1:8787")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-quit
		s.mu.Lock()
		for _, name := range s.names() {
			s.stop(name)
		}
		os.Exit(0)
	}()
	log.Println("dashboard di http://" + addr)
	log.Fatal((&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
}
