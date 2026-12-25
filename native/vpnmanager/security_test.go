package main

import (
	"io/fs"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSecurity(t *testing.T) {
	t.Setenv("WG_ENDPOINT", "wg.domain.com:51820")
	st, _ := openStore(t.TempDir() + "/d.json")
	for _, u := range []string{"andi", "budi"} {
		st.AddPeer(Peer{Key: u + "key", User: u, Salt: "s", Hash: hashPass("kunci-panjang-"+u, "s"), Conf: "Endpoint = 1.2.3.4:51820\n"})
	}
	web, _ := fs.Sub(webFS, "web")
	s := newServer(newMonitor("wg0", "", st, time.UTC), st, web, "admin", "sandi-admin-kuat")
	s.secret = "JBSWY3DPEHPK3PXP"
	h := s.routes()
	do := func(method, url, body, sid string) (int, string, string) {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", "sid="+sid)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		id := ""
		if c := w.Result().Cookies(); len(c) > 0 {
			id = c[0].Value
		}
		return w.Code, w.Body.String(), id
	}
	want := func(name string, got, exp int) {
		if got != exp {
			t.Errorf("%s: %d, harusnya %d", name, got, exp)
		}
	}
	st.AddPeer(Peer{Key: "budi2", Owner: "budi", Name: "hp budi"})
	bin := t.TempDir()
	os.WriteFile(bin+"/wg", []byte("#!/bin/sh\ncase $1 in genkey|genpsk) head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \\n';; pubkey) sha256sum | cut -c1-32;; esac\n"), 0o700)
	os.WriteFile(bin+"/ip", []byte("#!/bin/sh\necho '1: wg0 inet 10.8.0.1/24'\n"), 0o700)
	os.WriteFile(bin+"/nft", []byte("#!/bin/sh\necho '{}'\n"), 0o700)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	s.wg.pub = "SRV"
	code, _, sid := do("POST", "/api/login", `{"user":"andi","pass":"kunci-panjang-andi"}`, "")
	want("login user", code, 200)
	code, body, _ := do("GET", "/api/peers/conf?key=andikey", "", sid)
	want("config sendiri", code, 200)
	if !strings.Contains(body, "wg.domain.com") {
		t.Error("endpoint domain tidak dipakai")
	}
	for _, u := range []string{"conf", "qr"} {
		code, _, _ = do("GET", "/api/peers/"+u+"?key=budikey", "", sid)
		want("IDOR "+u, code, 403)
	}
	for _, u := range []string{"peers", "peers/toggle", "peers/edit", "peers/delete", "settings"} {
		code, _, _ = do("POST", "/api/"+u, `{"key":"budikey"}`, sid)
		want("admin "+u, code, 403)
	}
	for _, a := range []string{"rename", "regen", "delete"} {
		code, _, _ = do("POST", "/api/devices/"+a, `{"key":"budi2","name":"curi"}`, sid)
		want("IDOR device "+a, code, 403)
	}
	code, _, _ = do("GET", "/api/peers/conf?key=budi2", "", sid)
	want("IDOR conf perangkat", code, 403)
	for i, exp := range []int{200, 200, 400} {
		code, body, _ = do("POST", "/api/devices/add", `{"name":"laptop"}`, sid)
		if code != exp {
			t.Errorf("tambah %d: %d %s", i, code, body)
		}
	}
	child := s.wg.children("andi")[0].Key
	code, _, _ = do("POST", "/api/devices/regen", `{"key":"`+child+`"}`, sid)
	want("buat ulang", code, 200)
	child = s.wg.children("andi")[0].Key
	code, _, _ = do("POST", "/api/devices/delete", `{"key":"`+child+`"}`, sid)
	want("cabut", code, 200)
	if err := s.wg.Delete("budikey", "x"); err != nil || len(s.wg.children("budi")) != 0 {
		t.Error("hapus akun harus ikut hapus perangkat", err)
	}
	code, _, _ = do("GET", "/api/history", "", sid)
	want("admin history", code, 403)
	code, _, _ = do("POST", "/api/login", `{"user":"admin","pass":"sandi-admin-kuat"}`, "")
	want("admin tanpa 2FA", code, 401)
	code, _, _ = do("POST", "/api/login", `{"user":"admin","pass":"sandi-admin-kuat","code":"`+totp(s.secret, time.Now().Unix()/30)+`"}`, "")
	want("admin dengan 2FA", code, 200)
	code, _, _ = do("POST", "/api/password", `{"old":"kunci-panjang-andi","new":"frasa-baru-aman-77"}`, sid)
	want("ganti password", code, 200)
	code, _, _ = do("GET", "/api/peers/conf?key=andikey", "", sid)
	want("sesi dicabut", code, 401)
}
