package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

func newHash(pass, salt string) string {
	return "a2$" + hex.EncodeToString(argon2.IDKey([]byte(pass), []byte(salt), 2, 19*1024, 1, 32))
}

func verify(pass string, p Peer) bool {
	if strings.HasPrefix(p.Hash, "a2$") {
		return same(newHash(pass, p.Salt), p.Hash)
	}
	return same(hashPass(pass, p.Salt), p.Hash)
}

func weak(pass, user string) string {
	l := strings.ToLower(pass)
	if len(pass) < 10 {
		return "password minimal 10 karakter"
	}
	for _, c := range []string{"password", "123456", "qwerty", "admin123", "rahasia", "sayang", "indonesia", "iloveyou", strings.ToLower(user)} {
		if strings.Contains(l, c) {
			return "password terlalu umum atau memuat nama pengguna"
		}
	}
	return ""
}

func totp(secret string, step int64) string {
	k, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(strings.ToUpper(secret), "="))
	if err != nil || len(k) < 10 {
		return ""
	}
	h := hmac.New(sha1.New, k)
	binary.Write(h, binary.BigEndian, step)
	b := h.Sum(nil)
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(b[b[19]&15:])&0x7fffffff)%1000000)
}

func (s *Server) checkCode(code string) bool {
	now := time.Now().Unix() / 30
	for t := now - 1; t <= now+1; t++ {
		if want := totp(s.secret, t); want != "" && t > s.lastStep && same(code, want) {
			s.lastStep = t
			return true
		}
	}
	return false
}

func (s *Server) revoke(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, v := range s.sessions {
		if v.key == key {
			delete(s.sessions, id)
		}
	}
}

func fromProxy(r *http.Request) bool {
	return strings.HasPrefix(r.RemoteAddr, "127.0.0.1:") || strings.HasPrefix(r.RemoteAddr, "[::1]:")
}

func audit(r *http.Request, what, who string) {
	log.Printf("audit %s user=%q ip=%q", what, who, clientIP(r))
}

func (s *Server) password(w http.ResponseWriter, r *http.Request) {
	key, _ := s.who(r)
	var in struct{ Old, New string }
	if key == "" || json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 403, "password admin diatur di server")
		return
	}
	p, err := s.wg.find(key)
	if err != nil {
		fail(w, 404, err.Error())
		return
	}
	s.mu.Lock()
	a := s.fails[key]
	if a.count >= 5 && time.Now().Before(a.until) {
		s.mu.Unlock()
		fail(w, 429, "terlalu banyak percobaan, tunggu 1 menit")
		return
	}
	ok := verify(in.Old, p)
	if !ok {
		s.fails[key] = attempt{a.count + 1, time.Now().Add(time.Minute)}
	}
	s.mu.Unlock()
	if !ok {
		fail(w, 400, "password lama salah")
		return
	}
	if msg := weak(in.New, p.User); msg != "" {
		fail(w, 400, msg)
		return
	}
	salt := random(16)
	if err := s.st.Update(key, func(o *Peer) { o.Salt, o.Hash = salt, newHash(in.New, salt) }); err != nil {
		fail(w, 500, "gagal menyimpan")
		return
	}
	s.revoke(key)
	audit(r, "password_changed", p.User)
	reply(w, 200, map[string]bool{"ok": true})
}

func wgEndpoint() string { return os.Getenv("WG_ENDPOINT") }
