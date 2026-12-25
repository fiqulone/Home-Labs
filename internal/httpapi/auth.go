package httpapi

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"golang.org/x/sys/unix"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type account struct {
	Secret     string
	Last       int64
	Username   string
	Salt, Hash []byte
}
type auth struct {
	streams  map[string]chan struct{}
	maximum  map[string]time.Time
	enroll   enrollment
	mu       sync.Mutex
	dir      string
	saved    []byte
	admin    account
	sessions map[string]time.Time
	attempts int
	locked   time.Time
	last     time.Time
}

func Init(dir string) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "account"), []byte("pending"), 0600)
}
func load(dir string) (*auth, error) {
	a := &auth{dir: dir, sessions: map[string]time.Time{}}
	b, e := os.ReadFile(filepath.Join(dir, "account"))
	if e != nil {
		return nil, e
	}
	if string(b) != "pending" && (json.Unmarshal(b, &a.admin) != nil || len(a.admin.Hash) != 32 || len(a.admin.Salt) != 16 || a.admin.Username == "") {
		return nil, errors.New("status akun rusak")
	}
	a.saved = b
	var gate struct {
		Attempts int
		Locked   int64
		Last     int64
	}
	if raw, e := os.ReadFile(filepath.Join(dir, "login-lock")); e == nil {
		now := time.Now()
		if json.Unmarshal(raw, &gate) != nil || gate.Attempts < 0 || gate.Attempts > 1000 || gate.Locked < 0 || gate.Last < 0 {
			a.attempts, a.locked, a.last = 6, now.Add(time.Minute), now
		} else {
			a.attempts = gate.Attempts
			if gate.Locked > 0 {
				a.locked = time.Unix(min(gate.Locked, now.Add(time.Hour).Unix()), 0)
			}
			if gate.Last > 0 {
				a.last = time.Unix(min(gate.Last, now.Unix()), 0)
			}
		}
	}
	return a, nil
}
func (a *auth) gateSave() error {
	gate := struct {
		Attempts int
		Locked   int64
		Last     int64
	}{Attempts: a.attempts}
	if !a.locked.IsZero() {
		gate.Locked = a.locked.Unix()
	}
	if !a.last.IsZero() {
		gate.Last = a.last.Unix()
	}
	return atomicWrite(filepath.Join(a.dir, "login-lock"), gate)
}
func (a *auth) gateReserve(now time.Time) (bool, error) {
	if a.attempts > 0 && !now.Before(a.locked) && now.Sub(a.last) > time.Hour {
		a.attempts, a.locked = 0, time.Time{}
	}
	if now.Before(a.locked) {
		return false, nil
	}
	a.attempts++
	a.last = now
	if a.attempts >= 6 {
		durations := []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}
		a.locked = now.Add(durations[min(a.attempts-6, 3)])
	}
	return true, a.gateSave()
}
func (a *auth) gateClear() {
	a.attempts, a.locked, a.last = 0, time.Time{}, time.Time{}
	a.gateSave()
}
func (a *auth) status() (bool, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, e := os.ReadFile(filepath.Join(a.dir, "account"))
	return a.admin.Username == "", e == nil && bytes.Equal(b, a.saved)
}
func hash(pass string, salt []byte) []byte {
	key, err := pbkdf2.Key(sha256.New, pass, salt, 600000, 32)
	if err != nil {
		panic(err)
	}
	return key
}
func (a *auth) create(user, pass string) int {
	lock, e := os.Open(a.dir)
	if e != nil {
		return 503
	}
	defer lock.Close()
	if unix.Flock(int(lock.Fd()), unix.LOCK_EX) != nil {
		return 503
	}
	file := filepath.Join(a.dir, "account")
	b, e := os.ReadFile(file)
	if e != nil {
		return 503
	}
	if string(b) != "pending" {
		return 404
	}
	if utf8.RuneCountInString(pass) < 8 || user == "" || len(user) > 128 || !utf8.ValidString(user) || strings.TrimSpace(user) != user || strings.ContainsFunc(user, func(r rune) bool { return r < 32 || r == 127 }) {
		return 400
	}
	admin := account{Username: user, Salt: make([]byte, 16)}
	rand.Read(admin.Salt)
	admin.Hash = hash(pass, admin.Salt)
	data, _ := json.Marshal(admin)
	tmp, e := os.CreateTemp(a.dir, ".account-")
	if e != nil {
		return 503
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(data)
	syncErr := tmp.Sync()
	closeErr := tmp.Close()
	if e != nil || syncErr != nil || closeErr != nil || os.Rename(tmp.Name(), file) != nil || lock.Sync() != nil {
		return 503
	}
	a.admin = admin
	a.saved = data
	a.gateClear()
	return 303
}
func token(r *http.Request) string {
	c, e := r.Cookie("hl_session")
	if e != nil {
		return ""
	}
	return c.Value
}
func (a *auth) valid(r *http.Request) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return time.Now().Before(a.sessions[token(r)])
}
func (a *auth) post(w http.ResponseWriter, r *http.Request) {
	cookie := &http.Cookie{Name: "hl_session", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil}
	if r.URL.Path == "/_core/logout" {
		a.mu.Lock()
		a.endSession(token(r))
		a.mu.Unlock()
		cookie.MaxAge = -1
		http.SetCookie(w, cookie)
		http.Redirect(w, r, "/login", 303)
		return
	}
	var data struct{ Username, Password, Code string }
	if !decodeJSON(w, r, 4096, &data) || len(data.Username) == 0 || len(data.Username) > 128 || data.Password == "" {
		w.WriteHeader(400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.URL.Path == "/_core/setup" {
		code := a.create(data.Username, data.Password)
		if code == 303 {
			w.Header().Set("Location", "/login")
		}
		w.WriteHeader(code)
		return
	}
	now := time.Now()
	attempts, locked, last := a.attempts, a.locked, a.last
	allowed, gateErr := a.gateReserve(now)
	if gateErr != nil {
		w.WriteHeader(503)
		return
	}
	if !allowed {
		w.WriteHeader(429)
		return
	}
	if a.admin.Username == "" || subtle.ConstantTimeCompare(hash(data.Password, a.admin.Salt), a.admin.Hash) != 1 || a.admin.Username != data.Username {
		w.WriteHeader(401)
		return
	}
	if a.admin.Secret != "" {
		if data.Code == "" {
			a.attempts, a.locked, a.last = attempts, locked, last
			if a.gateSave() != nil {
				w.WriteHeader(503)
				return
			}
			fail(w, 428, "Masukkan kode autentikator.")
			return
		}
		counter, ok := codeCounter(a.admin.Secret, data.Code, now)
		if !ok || a.admin.Last >= counter {
			fail(w, 403, "Gunakan kode autentikator baru.")
			return
		}
		next := a.admin
		next.Last = counter
		if !a.save(next) {
			w.WriteHeader(503)
			return
		}
	}
	a.gateClear()
	for k, t := range a.sessions {
		if now.After(t) {
			a.endSession(k)
		}
	}
	a.endSession(token(r))
	cookie.Value = rand.Text()
	a.beginSession(cookie.Value, now)
	http.SetCookie(w, cookie)
	w.WriteHeader(204)
}
