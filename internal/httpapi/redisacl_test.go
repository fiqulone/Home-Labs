package httpapi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestRedisACL46(t *testing.T) {
	bin := os.Getenv("HL_TEST_REDIS_BIN")
	if bin == "" {
		t.Skip("Perlu HL_TEST_REDIS_BIN")
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	dir := t.TempDir()
	p := profile{ID: "test", Host: "127.0.0.1", Port: port, Engine: "redis", Name: "lab"}
	p.Manager.Username = "default"
	p.Manager.Password = rand.Text()
	if os.WriteFile(dir+"/users.acl", []byte(fmt.Sprintf("user default on #%x ~* &* +@all\n", sha256.Sum256([]byte(p.Manager.Password)))), 0600) != nil {
		t.Fatal("aclfile")
	}
	ctx := t.Context()
	start := func() func() {
		cmd := exec.Command(bin, "--bind", p.Host, "--port", fmt.Sprint(port), "--dir", dir, "--save", "", "--aclfile", dir+"/users.acl")
		if e := cmd.Start(); e != nil {
			t.Fatal(e)
		}
		stop := func() { cmd.Process.Kill(); cmd.Wait() }
		for until := time.Now().Add(15 * time.Second); time.Now().Before(until); {
			if p.ping(ctx, "") {
				return stop
			}
			time.Sleep(30 * time.Millisecond)
		}
		stop()
		t.Fatal("Redis belum siap")
		return nil
	}
	stop := start()
	defer func() { stop() }()
	t.Setenv("HL_DB_ENDPOINTS", "redis@"+p.addr())
	t.Setenv("HL_REDIS_ACL", "1")
	mux := http.NewServeMux()
	m := (&auth{dir: dir, sessions: map[string]time.Time{"lab": time.Now().Add(time.Minute)}}).modules(mux, "localhost", "")
	if _, e := m.profiles(map[string]profile{"test": p}); e != nil {
		t.Fatal(e)
	}
	t.Run("Profile49", func(t *testing.T) {
		invoke := func(method, endpoint, secret string, status int) {
			t.Helper()
			raw, _ := json.Marshal(obj{"endpointId": endpoint, "manager": obj{"username": "default", "password": secret}})
			req := httptest.NewRequest(method, "/_core/databases/test/profile", bytes.NewReader(raw))
			req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != status || bytes.Contains(w.Body.Bytes(), []byte(p.Manager.Password)) {
				t.Fatal(method, w.Code)
			}
		}
		invoke("POST", "test", p.Manager.Password, 409)
		invoke("DELETE", "test", "", 204)
		invoke("PATCH", "test", p.Manager.Password, 409)
		invoke("POST", "other", p.Manager.Password, 422)
		invoke("POST", "test", p.Manager.Password, 200)
		invoke("PATCH", "test", rand.Text(), 422)
		invoke("PATCH", "test", p.Manager.Password, 200)
		fresh := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", "")
		profiles, err := fresh.profiles(nil)
		if err != nil || profiles["test"] != p {
			t.Fatal("profil")
		}
	})
	pass := rand.Text()
	data := obj{"username": "hl_reader", "targetId": "hl_demo", "rights": []string{"read"}, "password": pass, "confirmName": "hl_reader"}
	call := func(method, path string, code int) {
		t.Helper()
		b, _ := json.Marshal(data)
		req := httptest.NewRequest(method, "/_core/databases/test/users"+path, bytes.NewReader(b))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != code || bytes.Contains(w.Body.Bytes(), []byte(pass)) {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	call("POST", "", 403)
	m.proof["lab"] = time.Now().Add(time.Minute)
	if os.Geteuid() != 0 {
		if os.Chmod(dir, 0500) != nil {
			t.Fatal("chmod")
		}
		call("POST", "", 503)
		if os.Chmod(dir, 0700) != nil {
			t.Fatal("chmod")
		}
	}
	call("POST", "", 200)
	call("POST", "", 409)
	u := p
	u.Manager.Username = "hl_reader"
	u.Manager.Password = pass
	client := u.redis()
	defer client.Close()
	manager := p.redis()
	defer manager.Close()
	if manager.Set(ctx, "hl_demo", "awal", 0).Err() != nil || client.Get(ctx, "hl_demo").Val() != "awal" || client.Set(ctx, "hl_demo", "salah", 0).Err() == nil || client.Set(ctx, "hl_other", "salah", 0).Err() == nil {
		t.Fatal("baca")
	}
	call("GET", "?targetId=hl_demo", 200)
	grant := "/hl_reader/grants"
	data["rights"] = []string{"readWrite"}
	call("PATCH", grant+"/hl_other", 409)
	call("PATCH", grant+"/hl_demo", 200)
	if client.Set(ctx, "hl_demo", "baru", 0).Err() != nil || client.Set(ctx, "hl_other", "salah", 0).Err() == nil {
		t.Fatal("tulis")
	}
	call("DELETE", grant+"/hl_demo", 204)
	if client.Get(ctx, "hl_demo").Err() == nil || u.ping(ctx, "") {
		t.Fatal("cabut")
	}
	call("POST", grant, 200)
	if client.Get(ctx, "hl_demo").Val() != "baru" {
		t.Fatal("izin baru")
	}
	sig53, err53 := aclSignature(ctx, manager, "hl_reader")
	if err53 != nil || persistACL(ctx, manager, "hl_reader", "stale", dir+"/unused", aclAccount{}, []any{"ACL", "SETUSER", "hl_reader", "-get"}, false) {
		t.Fatal("stale")
	}
	if now, err := aclSignature(ctx, manager, "hl_reader"); err != nil || now != sig53 {
		t.Fatal("ACL berubah")
	}
	data["newPassword"] = rand.Text()
	if manager.Do(ctx, "ACL", "SETUSER", "default", "-client|kill").Err() != nil {
		t.Fatal("deny")
	}
	call("POST", "/hl_reader/password-reset", 503)
	if now, err := aclSignature(ctx, manager, "hl_reader"); err != nil || now != sig53 {
		t.Fatal("ACL setelah penolakan")
	}
	if manager.Do(ctx, "ACL", "SETUSER", "default", "+client|kill").Err() != nil {
		t.Fatal("allow")
	}
	call("POST", "/hl_reader/password-reset", 204)
	if client.Get(ctx, "hl_demo").Err() == nil || u.ping(ctx, "") {
		t.Fatal("sandi lama")
	}
	u.Manager.Password = data["newPassword"].(string)
	stop()
	stop = start()
	if !u.ping(ctx, "") {
		t.Fatal("persistensi")
	}
	c := p.redis()
	defer c.Close()
	if c.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err() != nil {
		t.Fatal("ubah eksternal")
	}
	call("DELETE", grant+"/hl_demo", 409)

	old := m.aclFile(p, "hl_reader")
	previous := digest(old)
	if persistACL(ctx, c, "hl_reader", "stale", old, aclAccount{}, []any{"ACL", "SETUSER", "hl_reader", "off"}, true) || digest(old) != previous {
		t.Fatal("tanda tangan lama")
	}
	if os.Geteuid() != 0 {
		sig, e := aclSignature(ctx, c, "hl_reader")
		if e != nil || c.Do(ctx, "ACL", "SAVE").Err() != nil || os.Chmod(dir, 0500) != nil {
			t.Fatal("persiapan")
		}
		ok := persistACL(ctx, c, "hl_reader", sig, old, aclAccount{}, []any{"ACL", "SETUSER", "hl_reader", "-ttl"}, false)
		if os.Chmod(dir, 0700) != nil {
			t.Fatal("izin")
		}
		now, err := aclSignature(ctx, c, "hl_reader")
		if ok || err != nil || now != sig || digest(old) != previous {
			t.Fatal("gagal SAVE setelah perubahan")
		}
	}
}
