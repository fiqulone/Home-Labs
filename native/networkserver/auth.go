package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
	"golang.org/x/term"
)

const (
	cookie  = "netserver_session"
	idle    = 30 * time.Minute
	maxAge  = 24 * time.Hour
	memory  = 64 * 1024
	passes  = 3
	threads = 2
)

type session struct {
	created, seen time.Time
	hash          string
}

type attempt struct {
	count int
	until time.Time
}

type auth struct {
	mu       sync.Mutex
	path     string
	sessions map[[32]byte]*session
	fails    map[string]*attempt
}

func newAuth(dir string) *auth {
	return &auth{path: filepath.Join(dir, "password"), sessions: map[[32]byte]*session{}, fails: map[string]*attempt{}}
}

func hashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, passes, memory, threads, 32)
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, passes, threads, enc(salt), enc(key))
}

func verifyPassword(password, hash string) bool {
	p := strings.Split(hash, "$")
	if len(p) != 6 || p[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var n uint8
	if _, err := fmt.Sscanf(p[3], "m=%d,t=%d,p=%d", &m, &t, &n); err != nil || t == 0 || n == 0 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(p[4])
	want, err2 := base64.RawStdEncoding.DecodeString(p[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	return subtle.ConstantTimeCompare(argon2.IDKey([]byte(password), salt, t, m, n, uint32(len(want))), want) == 1
}

func readSecret(label string) (string, error) {
	fmt.Fprint(os.Stderr, label)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	var line []byte
	one := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(one)
		if n == 1 && one[0] != '\n' {
			line = append(line, one[0])
			continue
		}
		if n == 1 || (err == io.EOF && len(line) > 0) {
			return strings.TrimRight(string(line), "\r"), nil
		}
		return "", errors.New("password kosong")
	}
}

func setPassword(dir string) error {
	first, err := readSecret("Password baru: ")
	if err != nil {
		return err
	}
	if len(first) < 8 {
		return errors.New("password minimal 8 karakter")
	}
	second, err := readSecret("Ulangi password: ")
	if err != nil {
		return err
	}
	if first != second {
		return errors.New("password tidak sama")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "password"), []byte(hashPassword(first)+"\n"), 0600)
}

func (a *auth) hash() string {
	data, _ := os.ReadFile(a.path)
	return strings.TrimSpace(string(data))
}

func (a *auth) valid(r *http.Request, touch bool) bool {
	c, err := r.Cookie(cookie)
	if err != nil {
		return false
	}
	key := sha256.Sum256([]byte(c.Value))
	hash := a.hash()
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[key]
	if s == nil {
		return false
	}
	if time.Since(s.seen) > idle || time.Since(s.created) > maxAge || s.hash != hash {
		delete(a.sessions, key)
		return false
	}
	if touch {
		s.seen = time.Now()
	}
	return true
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, age int) {
	secure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: value, Path: "/", MaxAge: age, HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode})
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Password string }
	if !decodeJSON(w, r, 4096, &in) {
		fail(w, 400, "Permintaan tidak valid.")
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.fails[ip]
	if f == nil {
		f = &attempt{}
		a.fails[ip] = f
	}
	if wait := time.Until(f.until); wait > 0 {
		fail(w, 429, fmt.Sprintf("Terlalu banyak percobaan. Coba lagi dalam %d detik.", int(wait.Seconds())+1))
		return
	}
	hash := a.hash()
	if hash == "" {
		fail(w, 503, "Password belum dibuat. Jalankan perintah wgdash passwd di server.")
		return
	}
	if !verifyPassword(in.Password, hash) {
		f.count++
		if f.count >= 5 {
			f.until = time.Now().Add(time.Duration(min(f.count-4, 15)) * time.Minute)
		}
		fail(w, 401, "Password salah.")
		return
	}
	delete(a.fails, ip)
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	a.sessions[sha256.Sum256([]byte(token))] = &session{created: time.Now(), seen: time.Now(), hash: hash}
	setCookie(w, r, token, int(maxAge.Seconds()))
	reply(w, 200, map[string]bool{"ok": true})
}

func (a *auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookie); err == nil {
		a.mu.Lock()
		delete(a.sessions, sha256.Sum256([]byte(c.Value)))
		a.mu.Unlock()
	}
	setCookie(w, r, "", -1)
	reply(w, 200, map[string]bool{"ok": true})
}

func sameSite(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("X-Netserver") != "1" {
		fail(w, 403, "Permintaan ditolak.")
		return false
	}
	return true
}
