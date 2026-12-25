package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type redis65 struct {
	dir     string
	profile profile
	manager *redis.Client
	stop    func()
	start   func()
}

func startRedis65(t *testing.T, managerRules string) *redis65 {
	t.Helper()
	bin := os.Getenv("HL_TEST_REDIS_BIN")
	if bin == "" {
		var e error
		bin, e = exec.LookPath("redis-server")
		if e != nil {
			t.Skip("Redis tidak tersedia")
		}
	}
	dir := t.TempDir()
	p := profile{ID: "test65", Host: "127.0.0.1", Port: freePort62(t), Engine: "redis", Name: "lab65"}
	p.Manager.Username = "default"
	p.Manager.Password = "manager-pass-65"
	line := fmt.Sprintf("user default on #%x ~* &* +@all %s\n", sha256.Sum256([]byte(p.Manager.Password)), managerRules)
	if os.WriteFile(dir+"/users.acl", []byte(line), 0600) != nil {
		t.Fatal("aclfile")
	}
	r := &redis65{dir: dir, profile: p}
	r.start = func() {
		cmd := exec.Command(bin, "--bind", p.Host, "--port", fmt.Sprint(p.Port), "--dir", dir, "--save", "", "--aclfile", dir+"/users.acl")
		if e := cmd.Start(); e != nil {
			t.Fatal(e)
		}
		r.stop = func() { cmd.Process.Kill(); cmd.Wait() }
		for until := time.Now().Add(15 * time.Second); time.Now().Before(until); {
			if p.ping(context.Background(), "") {
				return
			}
			time.Sleep(30 * time.Millisecond)
		}
		r.stop()
		t.Fatal("Redis belum siap")
	}
	r.start()
	r.manager = p.redis()
	t.Cleanup(func() {
		aclBeforeExec = nil
		r.manager.Close()
		r.stop()
	})
	return r
}

func (r *redis65) restart(t *testing.T) {
	t.Helper()
	r.manager.Close()
	r.stop()
	r.start()
	r.manager = r.profile.redis()
}

func (r *redis65) setupUser65(t *testing.T, user, password string) (string, string) {
	t.Helper()
	ctx := context.Background()
	hash := fmt.Sprintf("#%x", sha256.Sum256([]byte(password)))
	if e := r.manager.Do(ctx, "ACL", "SETUSER", user, "reset", "on", hash, "~hl_demo", "resetchannels", "-@all", "+ping", "+get").Err(); e != nil {
		t.Fatal("setup pengguna", e)
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan setup", e)
	}
	sig, e := aclSignature(ctx, r.manager, user)
	if e != nil || sig == "" {
		t.Fatal("tanda tangan setup", e)
	}
	file := r.dir + "/panel-" + user + ".json"
	if atomicWrite(file, aclAccount{Signature: sig, Target: "hl_demo", Right: "read"}) != nil {
		t.Fatal("berkas panel setup")
	}
	return sig, file
}

func TestRedisACLAdminBeforeExec65(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	sig, file := r.setupUser65(t, "hl_reader", "reader-pass-65")
	panelBefore := digest(file)
	adminSig := ""
	aclBeforeExec = func() {
		aclBeforeExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl", "(~hl_sel +get +ping)").Err(); e != nil {
			t.Fatal("perubahan admin", e)
		}
		var e error
		adminSig, e = aclSignature(ctx, r.manager, "hl_reader")
		if e != nil || adminSig == "" || adminSig == sig {
			t.Fatal("tanda tangan admin", e)
		}
	}
	args := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, args, false) {
		t.Fatal("perubahan panel diterima di atas perubahan admin")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != adminSig {
		t.Fatal("perubahan admin tertimpa", e)
	}
	raw, e := os.ReadFile(r.dir + "/users.acl")
	if e != nil || !strings.Contains(string(raw), "+ttl") || !strings.Contains(string(raw), "~hl_sel") || strings.Contains(string(raw), "+set") {
		t.Fatal("aclfile tidak memuat keadaan admin", e, string(raw))
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat gagal")
	}
	r.restart(t)
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != adminSig {
		t.Fatal("perubahan admin hilang sesudah restart", e)
	}

	createFile := r.dir + "/panel-hl_new.json"
	adminSig = ""
	aclBeforeExec = func() {
		aclBeforeExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_new", "reset", "on", "nopass", "~hl_admin", "resetchannels", "-@all", "+ping", "+get").Err(); e != nil {
			t.Fatal("admin membuat pengguna", e)
		}
		var e error
		adminSig, e = aclSignature(ctx, r.manager, "hl_new")
		if e != nil || adminSig == "" {
			t.Fatal("tanda tangan pengguna admin", e)
		}
	}
	createArgs := []any{"ACL", "SETUSER", "hl_new", "resetpass", fmt.Sprintf("#%x", sha256.Sum256([]byte("panel-pass-65"))), "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get"}
	if persistACL(ctx, r.manager, "hl_new", "", createFile, aclAccount{Target: "hl_demo", Right: "read"}, createArgs, false) {
		t.Fatal("pembuatan panel diterima di atas pengguna admin")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_new"); e != nil || now != adminSig {
		t.Fatal("pengguna admin tertimpa pembuatan panel", e)
	}
	if regular(createFile) {
		t.Fatal("berkas panel tercipta saat gagal")
	}

	sig, file = r.setupUser65(t, "hl_gone", "gone-pass-65")
	panelBefore = digest(file)
	aclBeforeExec = func() {
		aclBeforeExec = nil
		if e := r.manager.Do(ctx, "ACL", "DELUSER", "hl_gone").Err(); e != nil {
			t.Fatal("admin menghapus pengguna", e)
		}
	}
	revokeArgs := []any{"ACL", "SETUSER", "hl_gone", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_gone", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan panel diterima sesudah admin menghapus")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_gone"); e != nil || now != "" {
		t.Fatal("pengguna yang dihapus admin hidup lagi", e)
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat pengguna hilang")
	}
	r.restart(t)
	if now, e := aclSignature(ctx, r.manager, "hl_gone"); e != nil || now != "" {
		t.Fatal("pengguna yang dihapus admin hidup lagi sesudah restart", e)
	}
	if now, e := aclSignature(ctx, r.manager, "hl_new"); e != nil || now != adminSig {
		t.Fatal("pengguna admin berubah sesudah restart", e)
	}
}

func TestRedisACLFileFailure65(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	sig, file := r.setupUser65(t, "hl_reader", "reader-pass-65")
	panelBefore := digest(file)
	if e := r.manager.Set(ctx, "hl_demo", "isi-65", 0).Err(); e != nil {
		t.Fatal(e)
	}
	userProfile := r.profile
	userProfile.Manager.Username = "hl_reader"
	userProfile.Manager.Password = "reader-pass-65"
	reader := userProfile.redis()
	defer reader.Close()
	if reader.Get(ctx, "hl_demo").Val() != "isi-65" {
		t.Fatal("baca awal")
	}
	breakFile := func() {
		aclBeforeExec = nil
		if os.Remove(r.dir+"/users.acl") != nil || os.Mkdir(r.dir+"/users.acl", 0700) != nil {
			t.Fatal("merusak aclfile")
		}
	}
	aclBeforeExec = breakFile
	resetArgs := []any{"ACL", "SETUSER", "hl_reader", "resetpass", fmt.Sprintf("#%x", sha256.Sum256([]byte("reader-baru-65")))}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "read"}, resetArgs, true) {
		t.Fatal("reset diterima walau ACL SAVE gagal")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("kata sandi berubah walau ACL SAVE gagal", e)
	}
	if reader.Get(ctx, "hl_demo").Val() != "isi-65" {
		t.Fatal("koneksi lama terputus walau reset gagal")
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat SAVE gagal")
	}
	if os.Remove(r.dir+"/users.acl") != nil {
		t.Fatal("memulihkan aclfile")
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan keadaan lama", e)
	}
	r.restart(t)
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("keadaan lama tidak utuh sesudah restart", e)
	}
	if e := r.manager.Set(ctx, "hl_demo", "isi-65", 0).Err(); e != nil {
		t.Fatal(e)
	}
	reader.Close()
	reader = userProfile.redis()
	defer reader.Close()
	if reader.Get(ctx, "hl_demo").Val() != "isi-65" {
		t.Fatal("kata sandi lama ditolak sesudah restart")
	}
	newProfile := userProfile
	newProfile.Manager.Password = "reader-baru-65"
	if newProfile.ping(ctx, "") {
		t.Fatal("kata sandi baru yang gagal disimpan diterima sesudah restart")
	}

	aclBeforeExec = breakFile
	revokeArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima walau ACL SAVE gagal")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("pengguna mati walau pencabutan gagal disimpan", e)
	}
	if reader.Get(ctx, "hl_demo").Val() != "isi-65" {
		t.Fatal("koneksi lama terputus walau pencabutan gagal")
	}
	if os.Remove(r.dir+"/users.acl") != nil {
		t.Fatal("memulihkan aclfile kedua")
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan keadaan lama kedua", e)
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, r.dir+"/hilang/panel.json", aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("perubahan diterima walau berkas panel gagal ditulis")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("ACL tidak pulih sesudah berkas panel gagal ditulis", e)
	}
	if reader.Get(ctx, "hl_demo").Val() != "isi-65" {
		t.Fatal("koneksi lama terputus walau berkas panel gagal ditulis")
	}
	if !persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan sah sesudah aclfile pulih ditolak")
	}
	offSig, e := aclSignature(ctx, r.manager, "hl_reader")
	if e != nil || offSig == "" || offSig == sig {
		t.Fatal("tanda tangan pencabutan", e)
	}
	if reader.Get(ctx, "hl_demo").Err() == nil || userProfile.ping(ctx, "") {
		t.Fatal("pengguna masih aktif sesudah pencabutan sah")
	}
	r.restart(t)
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != offSig {
		t.Fatal("pencabutan sah tidak persisten sesudah restart", e)
	}
	if userProfile.ping(ctx, "") {
		t.Fatal("pengguna hidup lagi sesudah restart")
	}
}

func TestRedisACLKILLDenied65(t *testing.T) {
	r := startRedis65(t, "-client|kill")
	ctx := context.Background()
	sig, file := r.setupUser65(t, "hl_reader", "reader-pass-65")
	panelBefore := digest(file)
	aclBefore := digest(r.dir + "/users.acl")
	revokeArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima walau CLIENT KILL ditolak")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("ACL berubah walau CLIENT KILL ditolak", e)
	}
	if digest(file) != panelBefore || digest(r.dir+"/users.acl") != aclBefore {
		t.Fatal("berkas berubah walau CLIENT KILL ditolak")
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "default", "+client|kill").Err(); e != nil {
		t.Fatal(e)
	}
	aclBeforeExec = func() {
		aclBeforeExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "default", "-client|kill").Err(); e != nil {
			t.Fatal(e)
		}
	}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima walau CLIENT KILL dicabut sebelum EXEC")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != sig {
		t.Fatal("ACL tidak pulih sesudah CLIENT KILL gagal", e)
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel tidak pulih sesudah CLIENT KILL gagal")
	}
	raw, e := os.ReadFile(r.dir + "/users.acl")
	if e != nil || !strings.Contains(string(raw), "user hl_reader on ") {
		t.Fatal("aclfile tidak pulih sesudah CLIENT KILL gagal", e, string(raw))
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "default", "+client|kill").Err(); e != nil {
		t.Fatal(e)
	}
	if !persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan sah sesudah CLIENT KILL diizinkan ditolak")
	}
}

func TestRedisACLSignature65(t *testing.T) {
	same := [][2]string{
		{"user hl_x on sanitize-payload #aa ~hl_b ~hl_a resetchannels -@all +set +get +ping", "user hl_x on sanitize-payload #aa ~hl_a ~hl_b resetchannels -@all +ping +set +get"},
		{"user hl_x on nopass ~* &b &a +@all -set -get", "user hl_x on nopass ~* &a &b +@all -get -set"},
		{"user hl_x on nopass ~hl_a resetchannels -@all +get (~hl_b resetchannels -@all +ping +get) (~hl_c resetchannels -@all +ttl)", "user hl_x on nopass ~hl_a resetchannels -@all +get (~hl_c resetchannels -@all +ttl) (~hl_b resetchannels -@all +get +ping)"},
	}
	for _, pair := range same {
		if lineSignature([]string{pair[0]}, "hl_x") != lineSignature([]string{pair[1]}, "hl_x") {
			t.Fatal("urutan setara dibedakan", pair)
		}
	}
	different := [][2]string{
		{"user hl_x on nopass ~* resetchannels -@all +@read -get", "user hl_x on nopass ~* resetchannels -@all -get +@read"},
		{"user hl_x on nopass ~* resetchannels +@all -get", "user hl_x on nopass ~* resetchannels -get +@all"},
		{"user hl_x on nopass ~* resetchannels -@all +get -get", "user hl_x on nopass ~* resetchannels -@all -get +get"},
		{"user hl_x on nopass ~hl_a resetchannels -@all +get", "user hl_x on nopass ~hl_a resetchannels -@all +get +ttl"},
	}
	for _, pair := range different {
		if lineSignature([]string{pair[0]}, "hl_x") == lineSignature([]string{pair[1]}, "hl_x") {
			t.Fatal("perbedaan hak disamakan", pair)
		}
	}
}

func TestRedisACLLegacyPanel65(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	r.setupUser65(t, "hl_reader", "reader-pass-65")
	t.Setenv("HL_DB_ENDPOINTS", "redis@"+r.profile.addr())
	t.Setenv("HL_REDIS_ACL", "1")
	mux := http.NewServeMux()
	m := (&auth{dir: r.dir, sessions: map[string]time.Time{"lab": time.Now().Add(time.Minute)}}).modules(mux, "localhost", "")
	if _, e := m.profiles(map[string]profile{"test65": r.profile}); e != nil {
		t.Fatal(e)
	}
	m.proof["lab"] = time.Now().Add(time.Minute)
	line, canonical, e := aclState(ctx, r.manager, "hl_reader")
	if e != nil || line == "" {
		t.Fatal(e)
	}
	file := m.aclFile(r.profile, "hl_reader")
	if atomicWrite(file, aclAccount{Signature: fingerprint(line), Target: "hl_demo", Right: "read"}) != nil {
		t.Fatal("berkas panel lama")
	}
	call := func(method, path string, data obj, code int) {
		t.Helper()
		raw, _ := json.Marshal(data)
		req := httptest.NewRequest(method, "/_core/databases/test65/users"+path, bytes.NewReader(raw))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
	}
	call("DELETE", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader"}, 204)
	var a aclAccount
	if !readJSON(file, &a) || a.Signature == fingerprint(line) || a.Signature == canonical {
		t.Fatal("tanda tangan panel tidak diperbarui", a)
	}
	if now, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || now != a.Signature {
		t.Fatal("tanda tangan panel bukan kanonik", e)
	}
	r.restart(t)
	call("POST", "/hl_reader/grants", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"readWrite"}}, 200)
	userProfile := r.profile
	userProfile.Manager.Username = "hl_reader"
	userProfile.Manager.Password = "reader-pass-65"
	reader := userProfile.redis()
	defer reader.Close()
	if reader.Set(ctx, "hl_demo", "sesudah-restart-65", 0).Err() != nil || reader.Get(ctx, "hl_demo").Val() != "sesudah-restart-65" {
		t.Fatal("izin sesudah restart tidak bekerja")
	}
}
