package main

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

type attempt struct {
	count int
	until time.Time
}

type session struct {
	key   string
	until time.Time
}

type Server struct {
	wg         *Monitor
	st         *Store
	static     fs.FS
	user, pass string
	secret     string
	lastStep   int64
	mu         sync.Mutex
	sessions   map[string]session
	fails      map[string]attempt
}

func newServer(wg *Monitor, st *Store, static fs.FS, user, pass string) *Server {
	return &Server{wg: wg, st: st, static: static, user: user, pass: pass, sessions: map[string]session{}, fails: map[string]attempt{}}
}

func (s *Server) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.who(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		http.ServeFileFS(w, r, s.static, "index.html")
	})
	m.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, s.static, "login.html")
	})
	m.Handle("GET /app.css", http.FileServerFS(s.static))
	m.Handle("GET /app.js", http.FileServerFS(s.static))
	m.HandleFunc("POST /api/login", s.login)
	m.HandleFunc("POST /api/password", s.guard(s.password))
	m.HandleFunc("POST /api/logout", s.guard(s.logout))
	for _, a := range []string{"add", "rename", "regen", "delete"} {
		m.HandleFunc("POST /api/devices/"+a, s.device(a))
	}
	m.HandleFunc("GET /api/stream", s.guard(s.stream))
	m.HandleFunc("GET /api/traffic", s.guard(func(w http.ResponseWriter, r *http.Request) {
		key, _ := s.who(r)
		rng, now := r.URL.Query().Get("range"), time.Now().In(s.wg.loc)
		out := traffic(s.st, key, rng, now)
		if me, err := s.wg.find(key); key != "" && err == nil {
			for _, c := range s.wg.children(me.User) {
				for i, b := range traffic(s.st, c.Key, rng, now) {
					out[i].Down += b.Down
					out[i].Up += b.Up
					out[i].WGDown += b.WGDown
					out[i].WGUp += b.WGUp
					out[i].OVDown += b.OVDown
					out[i].OVUp += b.OVUp
					out[i].LegacyDown += b.LegacyDown
					out[i].LegacyUp += b.LegacyUp
				}
			}
		}
		reply(w, 200, out)
	}))
	m.HandleFunc("GET /api/history", s.admin(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, s.st.Events())
	}))
	m.HandleFunc("POST /api/peers", s.admin(s.addPeer))
	m.HandleFunc("POST /api/peers/toggle", s.admin(s.toggle))
	m.HandleFunc("POST /api/peers/edit", s.admin(s.editPeer))
	m.HandleFunc("POST /api/peers/delete", s.admin(s.deletePeer))
	m.HandleFunc("GET /api/peers/conf", s.guard(s.download))
	m.HandleFunc("GET /api/peers/qr", s.guard(s.qr))
	m.HandleFunc("POST /api/peers/ovpn", s.admin(s.setOvpn))
	m.HandleFunc("GET /api/ovpn", s.guard(s.ovpnFile))
	for _, f := range []string{"wireguard", "openvpn"} {
		m.Handle("GET /"+f+".svg", http.FileServerFS(s.static))
	}
	m.HandleFunc("POST /api/settings", s.admin(s.settings))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			fail(w, 415, "permintaan tidak valid")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		m.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func clientIP(r *http.Request) string {
	if v := r.Header.Get(os.Getenv("TRUST_HEADER")); v != "" && fromProxy(r) {
		return v
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (s *Server) who(r *http.Request) (string, bool) {
	c, err := r.Cookie("sid")
	if err != nil {
		return "", false
	}
	s.mu.Lock()
	v, ok := s.sessions[c.Value]
	s.mu.Unlock()
	if !ok || time.Now().After(v.until) {
		return "", false
	}
	if v.key != "" {
		if _, err := s.wg.find(v.key); err != nil {
			return "", false
		}
	}
	return v.key, true
}

func (s *Server) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.who(r); !ok {
			fail(w, 401, "silakan masuk")
			return
		}
		next(w, r)
	}
}

func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return s.guard(func(w http.ResponseWriter, r *http.Request) {
		if key, _ := s.who(r); key != "" {
			fail(w, 403, "khusus admin")
			return
		}
		next(w, r)
	})
}

func hashPass(pass, salt string) string {
	b, err := pbkdf2.Key(sha256.New, pass, []byte(salt), 210000, 32)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func random(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func same(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		User, Pass, Code string
		Keep             bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "permintaan tidak valid")
		return
	}
	ip := clientIP(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.fails[ip]
	if a.count >= 5 && time.Now().Before(a.until) {
		fail(w, 429, "terlalu banyak percobaan, tunggu 1 menit")
		return
	}
	key, ok := "", false
	if same(in.User, s.user) {
		ok = same(in.Pass, s.pass) && s.checkCode(in.Code)
	} else {
		for _, p := range s.st.Peers() {
			if p.User != "" && strings.EqualFold(p.User, in.User) {
				key, ok = p.Key, verify(in.Pass, p)
				if ok && !strings.HasPrefix(p.Hash, "a2$") {
					s.st.Update(p.Key, func(o *Peer) { o.Hash = newHash(in.Pass, o.Salt) })
				}
				break
			}
		}
	}
	if !ok {
		s.fails[ip] = attempt{a.count + 1, time.Now().Add(time.Minute)}
		audit(r, "login_failed", in.User)
		fail(w, 401, "nama pengguna, kata sandi, atau kode salah")
		return
	}
	delete(s.fails, ip)
	audit(r, "login", in.User)
	id := random(32)
	ttl := 12 * time.Hour
	c := &http.Cookie{Name: "sid", Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: fromProxy(r) && r.Header.Get("X-Forwarded-Proto") == "https"}
	if in.Keep {
		ttl = 30 * 24 * time.Hour
		c.MaxAge = int(ttl.Seconds())
	}
	s.sessions[id] = session{key, time.Now().Add(ttl)}
	http.SetCookie(w, c)
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("sid"); err == nil {
		s.mu.Lock()
		delete(s.sessions, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "sid", Path: "/", MaxAge: -1})
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, "streaming tidak didukung")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	ch, done := s.wg.subscribe()
	defer done()
	f.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case snap := <-ch:
			key, ok := s.who(r)
			if !ok {
				return
			}
			snap = scope(snap, key)
			b, err := json.Marshal(snap)
			if err != nil {
				return
			}
			if _, err := w.Write(append(append([]byte("data: "), b...), '\n', '\n')); err != nil {
				return
			}
			f.Flush()
		}
	}
}

func scope(snap Snapshot, key string) Snapshot {
	if key == "" {
		snap.Admin = true
		return snap
	}
	own := Snapshot{Now: snap.Now, Active: snap.Active, Peers: []PeerView{}}
	user := ""
	for _, p := range snap.Peers {
		if p.Key == key {
			user = p.User
		}
	}
	for _, p := range snap.Peers {
		if p.Key == key || (user != "" && strings.EqualFold(p.Owner, user)) {
			own.Peers = append(own.Peers, p)
			own.AllDown += p.TotalDown
			own.AllUp += p.TotalUp
		}
	}
	return own
}

var userPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,15}$`)

var units = map[string]float64{"MB": 1e6, "GB": 1e9, "TB": 1e12}

func quotaBytes(v float64, unit string) (int64, bool) {
	mul, ok := units[unit]
	if !ok || v*mul < 1e6 || v*mul > 1e18 {
		return 0, false
	}
	return int64(v * mul), true
}

func (s *Server) addPeer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		User, Pass, Unit, Type string
		OVUnit, OVType         string
		Quota, OVQuota         float64
		Full                   bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "permintaan tidak valid")
		return
	}
	if !userPattern.MatchString(in.User) || strings.EqualFold(in.User, s.user) || strings.EqualFold(in.User, "server") {
		fail(w, 400, "nama pengguna 3-15 karakter: huruf, angka, _ atau -")
		return
	}
	if msg := weak(in.Pass, in.User); msg != "" {
		fail(w, 400, msg)
		return
	}
	quota, ok := int64(0), in.Type == "unlimited"
	if in.Type == "limited" {
		quota, ok = quotaBytes(in.Quota, in.Unit)
	}
	if !ok {
		fail(w, 400, "isi kuota WireGuard minimal 1 MB, atau pilih Unlimited")
		return
	}
	ovQuota, ok := int64(0), in.OVType == "unlimited" || in.OVType == ""
	if in.OVType == "limited" {
		ovQuota, ok = quotaBytes(in.OVQuota, in.OVUnit)
	}
	if !ok {
		fail(w, 400, "isi kuota OpenVPN minimal 1 MB, atau pilih Unlimited")
		return
	}
	salt := random(16)
	key, err := s.wg.Add(Peer{User: in.User, Salt: salt, Hash: newHash(in.Pass, salt), Quota: quota, OVQuota: ovQuota}, os.Getenv("ENDPOINT"), in.Full)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	reply(w, 200, map[string]string{"key": key})
}

func (s *Server) toggle(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key string }
	json.NewDecoder(r.Body).Decode(&in)
	audit(r, "peer_toggle", in.Key)
	done(w, s.wg.Toggle(in.Key, clientIP(r)))
}

func (s *Server) editPeer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key, Pass, Unit, Mode string
		OVUnit, OVMode        string
		Quota, OVQuota        float64
		Reset, OVReset        bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "permintaan tidak valid")
		return
	}
	quota, ok := int64(0), in.Mode == "keep" || in.Mode == "unlimited" || in.Mode == ""
	if in.Mode == "add" || in.Mode == "set" {
		quota, ok = quotaBytes(in.Quota, in.Unit)
	}
	if !ok {
		fail(w, 400, "isi jumlah kuota WireGuard minimal 1 MB")
		return
	}
	ovQuota, ok := int64(0), in.OVMode == "keep" || in.OVMode == "unlimited" || in.OVMode == ""
	if in.OVMode == "add" || in.OVMode == "set" {
		ovQuota, ok = quotaBytes(in.OVQuota, in.OVUnit)
	}
	if !ok {
		fail(w, 400, "isi jumlah kuota OpenVPN minimal 1 MB")
		return
	}
	salt, hash := "", ""
	if in.Pass != "" {
		if len(in.Pass) < 10 {
			fail(w, 400, "password minimal 10 karakter")
			return
		}
		salt = random(16)
		hash = newHash(in.Pass, salt)
	}
	err := s.wg.Edit(in.Key, clientIP(r), in.Mode, quota, in.Reset, in.OVMode, ovQuota, in.OVReset, salt, hash)
	if err == nil && hash != "" {
		s.revoke(in.Key)
	}
	audit(r, "peer_edit", in.Key)
	done(w, err)
}

func (s *Server) deletePeer(w http.ResponseWriter, r *http.Request) {
	var in struct{ Key string }
	json.NewDecoder(r.Body).Decode(&in)
	audit(r, "peer_delete", in.Key)
	done(w, s.wg.Delete(in.Key, clientIP(r)))
}

func done(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *Server) owned(w http.ResponseWriter, r *http.Request) (Peer, string, bool) {
	key := r.URL.Query().Get("key")
	own, _ := s.who(r)
	me, _ := s.wg.find(own)
	d, _ := s.wg.find(key)
	if own != "" && own != key && (me.User == "" || !strings.EqualFold(d.Owner, me.User)) {
		fail(w, 403, "bukan milik Anda")
		return Peer{}, "", false
	}
	p, err := s.wg.find(key)
	if err != nil {
		fail(w, 404, err.Error())
		return p, "", false
	}
	conf := s.wg.config(p)
	if conf == "" {
		fail(w, 404, "konfigurasi perangkat ini tidak tersimpan di server")
		return p, "", false
	}
	return p, conf, true
}

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	p, conf, ok := s.owned(w, r)
	if !ok {
		return
	}
	name := unsafeName.ReplaceAllString(p.Name, "-")
	if len(name) > 15 {
		name = name[:15]
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.conf"`)
	w.Write([]byte(conf))
}

func (s *Server) qr(w http.ResponseWriter, r *http.Request) {
	_, conf, ok := s.owned(w, r)
	if !ok {
		return
	}
	c := exec.Command("qrencode", "-t", "png", "-s", "6", "-o", "-")
	c.Stdin = strings.NewReader(conf)
	var out bytes.Buffer
	c.Stdout = &out
	if err := c.Run(); err != nil {
		fail(w, 500, "qrencode gagal dijalankan")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(out.Bytes())
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	var in struct{ Quota int }
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Quota < 1 || in.Quota > 1000000 {
		fail(w, 400, "kuota tidak valid")
		return
	}
	defer s.wg.poke()
	if err := s.st.SetQuota(in.Quota); err != nil {
		fail(w, 500, "gagal menyimpan")
		return
	}
	reply(w, 200, map[string]bool{"ok": true})
}
