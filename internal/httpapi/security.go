package httpapi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"github.com/pquerna/otp/totp"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type enrollment struct {
	id, secret, owner string
	until             time.Time
}

func codeCounter(secret, code string, now time.Time) (int64, bool) {
	matched := int64(0)
	found := false
	for _, offset := range []int64{-1, 0, 1} {
		generated, e := totp.GenerateCode(secret, now.Add(time.Duration(offset)*30*time.Second))
		if e == nil && subtle.ConstantTimeCompare([]byte(generated), []byte(code)) == 1 {
			matched, found = now.Unix()/30+offset, true
		}
	}
	return matched, found
}
func codeOK(secret, code string, now time.Time) bool {
	_, ok := codeCounter(secret, code, now)
	return ok
}
func (a *auth) save(next account) bool {
	p := a.dir + "/account"
	if atomicWrite(p, next) != nil {
		return false
	}
	a.admin = next
	var err error
	a.saved, err = os.ReadFile(p)
	return err == nil
}
func (a *auth) security(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && !strings.Contains(r.URL.Path, "/sessions") {
		data, _ := io.ReadAll(io.LimitReader(r.Body, 4097))
		r.Body = io.NopCloser(bytes.NewReader(data))
		r.ContentLength = int64(len(data))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	if !now.Before(a.sessions[token(r)]) {
		w.WriteHeader(401)
		return
	}
	if strings.Contains(r.URL.Path, "/sessions") {
		rows := []obj{}
		for key, until := range a.sessions {
			if !now.Before(until) {
				a.endSession(key)
				continue
			}
			id := fmt.Sprintf("%x", sha256.Sum256([]byte(key)))[:24]
			if r.Method == "DELETE" && id == r.PathValue("id") {
				a.endSession(key)
				send(w, obj{"ok": true})
				return
			}
			rows = append(rows, obj{"id": id, "current": key == token(r), "until": until.Unix()})
		}
		if r.Method == "DELETE" {
			w.WriteHeader(404)
			return
		}
		send(w, rows)
		return
	}
	if r.Method == "GET" {
		send(w, obj{"enabled": a.admin.Secret != ""})
		return
	}
	var in struct{ CurrentPassword, Code string }
	allowed, gateErr := a.gateReserve(now)
	if gateErr != nil {
		w.WriteHeader(503)
		return
	}
	if !allowed {
		w.WriteHeader(429)
		return
	}
	if !decodeJSON(w, r, 4096, &in) || subtle.ConstantTimeCompare(hash(in.CurrentPassword, a.admin.Salt), a.admin.Hash) != 1 {
		fail(w, 403, "Verifikasi gagal.")
		return
	}
	next := a.admin
	switch {
	case r.Method == "DELETE":
		if counter, ok := codeCounter(next.Secret, in.Code, now); next.Secret == "" || !ok || next.Last >= counter {
			fail(w, 403, "Gunakan kode baru.")
			return
		}
		next.Secret = ""
		next.Last = 0
	case next.Secret != "":
		w.WriteHeader(409)
		return
	case r.PathValue("id") == "":
		k, e := totp.Generate(totp.GenerateOpts{Issuer: "Home Labs", AccountName: next.Username})
		if e != nil {
			w.WriteHeader(500)
			return
		}
		a.enroll = enrollment{rand.Text(), k.Secret(), token(r), now.Add(5 * time.Minute)}
		a.gateClear()
		send(w, obj{"id": a.enroll.id, "secret": a.enroll.secret})
		return
	default:
		v := a.enroll
		counter, ok := codeCounter(v.secret, in.Code, now)
		if v.owner != token(r) || r.PathValue("id") != v.id || now.After(v.until) || !ok {
			fail(w, 403, "Kode salah atau kedaluwarsa.")
			return
		}
		next.Secret = v.secret
		next.Last = counter
	}
	if !a.save(next) {
		w.WriteHeader(503)
		return
	}
	a.enroll = enrollment{}
	a.gateClear()
	for k := range a.sessions {
		if k != token(r) {
			a.endSession(k)
		}
	}
	send(w, obj{"enabled": next.Secret != ""})
}
