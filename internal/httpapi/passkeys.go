package httpapi

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"github.com/go-webauthn/webauthn/protocol"
	wa "github.com/go-webauthn/webauthn/webauthn"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type person struct {
	name  string
	creds []wa.Credential
}

func (p person) WebAuthnID() []byte                   { return []byte(fingerprint(p.name)) }
func (p person) WebAuthnName() string                 { return p.name }
func (p person) WebAuthnDisplayName() string          { return p.name }
func (p person) WebAuthnCredentials() []wa.Credential { return p.creds }

type challenge struct {
	session *wa.SessionData
	until   time.Time
	owner   string
}

func (m *module) keys(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if r.Method == "POST" && (strings.HasSuffix(path, "reauthenticate") || strings.HasSuffix(path, "/verify") || path == "/_core/login" && r.Header.Get("X-Passkey") != "" && r.Header.Get("X-Passkey") != "begin") {
		data, _ := io.ReadAll(io.LimitReader(r.Body, 131073))
		r.Body = io.NopCloser(bytes.NewReader(data))
		r.ContentLength = int64(len(data))
	}
	m.guard.Lock()
	defer m.guard.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	login := path == "/_core/login"
	if m.admin.Username == "" || !login && !now.Before(m.sessions[token(r)]) {
		w.WriteHeader(401)
		return
	}
	if strings.HasSuffix(path, "reauthenticate") {
		var in struct{ CurrentPassword, Code string }
		allowed, gateErr := m.gateReserve(now)
		if gateErr != nil {
			w.WriteHeader(503)
			return
		}
		if !allowed {
			w.WriteHeader(429)
			return
		}
		if !body(r, &in) || subtle.ConstantTimeCompare(hash(in.CurrentPassword, m.admin.Salt), m.admin.Hash) != 1 {
			fail(w, 403, "Verifikasi gagal.")
			return
		}
		counter, codeValid := codeCounter(m.admin.Secret, in.Code, now)
		if m.admin.Secret != "" && (!codeValid || m.admin.Last >= counter) {
			fail(w, 403, "Verifikasi gagal.")
			return
		}
		if m.admin.Secret != "" {
			next := m.admin
			next.Last = counter
			if !m.save(next) {
				w.WriteHeader(503)
				return
			}
		}
		m.gateClear()
		m.proof[token(r)] = now.Add(2 * time.Minute)
		send(w, obj{"verified": true})
		return
	}
	store := m.dir + "/passkeys"
	user := person{name: m.admin.Username}
	if regular(store) && !readJSON(store, &user.creds) {
		w.WriteHeader(503)
		return
	}
	if r.Method == "GET" {
		rows := []obj{}
		for _, c := range user.creds {
			rows = append(rows, obj{"id": fingerprint(c.ID), "name": "Passkey " + fingerprint(c.ID)[:8]})
		}
		send(w, rows)
		return
	}
	if !login && !now.Before(m.proof[token(r)]) {
		fail(w, 403, "Verifikasi ulang diperlukan.")
		return
	}
	if r.Method == "DELETE" {
		for i, c := range user.creds {
			if fingerprint(c.ID) == r.PathValue("id") {
				if atomicWrite(store, append(user.creds[:i], user.creds[i+1:]...)) != nil {
					w.WriteHeader(503)
					return
				}
				w.WriteHeader(204)
				return
			}
		}
		w.WriteHeader(404)
		return
	}
	origin := url.URL{Host: r.Host}
	rpID := origin.Hostname()
	if rpID != "localhost" && (r.TLS == nil || net.ParseIP(rpID) != nil) {
		fail(w, 422, "Gunakan localhost atau hostname HTTPS untuk passkey.")
		return
	}
	rp, e := wa.New(&wa.Config{RPID: rpID, RPDisplayName: "Home Labs", RPOrigins: []string{requestOrigin(r)}, AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: protocol.VerificationRequired}})
	if e != nil {
		w.WriteHeader(503)
		return
	}
	if m.challenges == nil {
		m.challenges = map[string]challenge{}
	}
	for id, c := range m.challenges {
		if now.After(c.until) {
			delete(m.challenges, id)
		}
	}
	id := r.PathValue("id")
	owner := token(r)
	if login {
		id = r.Header.Get("X-Passkey")
		owner = "login"
		if id == "begin" {
			id = ""
		}
	}
	if id == "" {
		registered := 0
		for _, c := range m.challenges {
			if c.owner != "login" {
				registered++
			}
		}
		if !login && registered >= 32 {
			w.WriteHeader(429)
			return
		}
		var options any
		var session *wa.SessionData
		if login {
			options, session, e = rp.BeginLogin(user, wa.WithUserVerification(protocol.VerificationRequired))
		} else {
			options, session, e = rp.BeginRegistration(user)
		}
		if e != nil {
			fail(w, 422, "Passkey tidak tersedia.")
			return
		}
		if login {
			for len(m.challenges)-registered >= 32 {
				oldest := ""
				for key, c := range m.challenges {
					if c.owner == "login" && (oldest == "" || c.until.Before(m.challenges[oldest].until)) {
						oldest = key
					}
				}
				if oldest == "" {
					break
				}
				delete(m.challenges, oldest)
			}
		}
		id = rand.Text()
		m.challenges[id] = challenge{session, now.Add(2 * time.Minute), owner}
		send(w, obj{"id": id, "options": options})
		return
	}
	ch, ok := m.challenges[id]
	delete(m.challenges, id)
	if !ok || owner != ch.owner {
		w.WriteHeader(403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 131072)
	if login {
		c, e := rp.FinishLogin(user, *ch.session, r)
		if e != nil || c.Authenticator.CloneWarning {
			w.WriteHeader(401)
			return
		}
		for i, old := range user.creds {
			if bytes.Equal(old.ID, c.ID) {
				user.creds[i] = *c
			}
		}
		if atomicWrite(store, user.creds) != nil {
			w.WriteHeader(503)
			return
		}
		m.endSession(token(r))
		key := rand.Text()
		m.beginSession(key, now)
		http.SetCookie(w, &http.Cookie{Name: "hl_session", Value: key, Path: "/", HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
		w.WriteHeader(204)
		return
	}
	c, e := rp.FinishRegistration(user, *ch.session, r)
	if e != nil {
		fail(w, 422, "Passkey tidak valid.")
		return
	}
	for _, old := range user.creds {
		if bytes.Equal(old.ID, c.ID) {
			w.WriteHeader(409)
			return
		}
	}
	if atomicWrite(store, append(user.creds, *c)) != nil {
		w.WriteHeader(503)
		return
	}
	send(w, obj{"id": fingerprint(c.ID)})
}
