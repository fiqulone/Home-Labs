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
	"strings"
	"testing"
	"time"
)

func panelUser70(t *testing.T, r *redis65, user, password, right string) (string, string, string) {
	t.Helper()
	ctx := context.Background()
	hash := fmt.Sprintf("#%x", sha256.Sum256([]byte(password)))
	args := []any{"ACL", "SETUSER", user, "resetpass", hash, "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get"}
	if right == "readWrite" {
		args = append(args, "+set")
	}
	if e := r.manager.Do(ctx, args...).Err(); e != nil {
		t.Fatal("setup pengguna panel", e)
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan setup panel", e)
	}
	line, sig, e := aclState(ctx, r.manager, user)
	if e != nil || line == "" || strings.Contains(line, "sanitize-payload") {
		t.Fatal("baris panel", line, e)
	}
	file := r.dir + "/panel-" + user + ".json"
	if atomicWrite(file, aclAccount{Signature: sig, Target: "hl_demo", Right: right}) != nil {
		t.Fatal("berkas panel setup")
	}
	return sig, file, line
}

func aclFileLine70(t *testing.T, r *redis65, user string) string {
	t.Helper()
	raw, e := os.ReadFile(r.dir + "/users.acl")
	if e != nil {
		t.Fatal("aclfile", e)
	}
	return aclLine(strings.Split(string(raw), "\n"), user)
}

func tokens70(line string) map[string]bool {
	out := map[string]bool{}
	for _, token := range aclTokenStrings(line) {
		out[token] = true
	}
	return out
}

func TestRedisACLAdminAfterExec70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl", "(~hl_sel +get +ping)").Err(); e != nil {
			t.Fatal("perubahan admin sesudah EXEC", e)
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("perubahan panel diterima di atas perubahan admin sesudah EXEC")
	}
	line, now, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["+ttl"] || !tokens["+get"] || tokens["+set"] || !tokens["~hl_demo"] || !strings.Contains(line, "~hl_sel") {
		t.Fatal("keadaan Redis sesudah balapan", line, e)
	}
	saved := tokens70(aclFileLine70(t, r, "hl_reader"))
	if !saved["+ttl"] || saved["+set"] || !strings.Contains(aclFileLine70(t, r, "hl_reader"), "~hl_sel") {
		t.Fatal("aclfile tidak konsisten", aclFileLine70(t, r, "hl_reader"))
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat balapan")
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now {
		t.Fatal("keadaan balapan berubah sesudah restart", e)
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "-ttl", "clearselectors").Err(); e != nil {
		t.Fatal("admin mencabut perubahan", e)
	}
	if back, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || back != sig {
		t.Fatal("tanda tangan tidak kembali ke keadaan panel", back, sig, e)
	}
	if !persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("percobaan ulang sesudah rekonsiliasi ditolak")
	}
}

func TestRedisACLRevokeAfterExec70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "readWrite")
	panelBefore := digest(file)
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "on", "+ttl").Err(); e != nil {
			t.Fatal("admin menghidupkan lagi", e)
		}
	}
	revokeArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima di atas perubahan admin sesudah EXEC")
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["on"] || !tokens["+ttl"] || !tokens["+get"] || !tokens["+set"] || !tokens["~hl_demo"] {
		t.Fatal("keadaan Redis sesudah balapan pencabutan", line, e)
	}
	if saved := tokens70(aclFileLine70(t, r, "hl_reader")); !saved["on"] || !saved["+ttl"] || !saved["+set"] {
		t.Fatal("aclfile tidak konsisten", aclFileLine70(t, r, "hl_reader"))
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat balapan pencabutan")
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "-ttl").Err(); e != nil {
		t.Fatal(e)
	}
	if back, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || back != sig {
		t.Fatal("tanda tangan tidak kembali", back, sig, e)
	}
	if !persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan ulang ditolak")
	}
}

func TestRedisACLResetAfterExec70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
			t.Fatal(e)
		}
	}
	resetArgs := []any{"ACL", "SETUSER", "hl_reader", "resetpass", fmt.Sprintf("#%x", sha256.Sum256([]byte("reader-baru-70")))}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "read"}, resetArgs, true) {
		t.Fatal("reset diterima di atas perubahan admin sesudah EXEC")
	}
	userProfile := r.profile
	userProfile.Manager.Username = "hl_reader"
	userProfile.Manager.Password = "reader-pass-70"
	if !userProfile.ping(ctx, "") {
		t.Fatal("kata sandi lama tidak pulih sesudah balapan reset")
	}
	userProfile.Manager.Password = "reader-baru-70"
	if userProfile.ping(ctx, "") {
		t.Fatal("kata sandi panel yang ditolak tetap berlaku")
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	if e != nil || !tokens70(line)["+ttl"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah balapan reset", line, e)
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "-ttl").Err(); e != nil {
		t.Fatal(e)
	}
	if back, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || back != sig {
		t.Fatal("tanda tangan tidak kembali", back, sig, e)
	}
	adminHash := fmt.Sprintf("#%x", sha256.Sum256([]byte("admin-pass-70")))
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "resetpass", adminHash).Err(); e != nil {
			t.Fatal(e)
		}
	}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "read"}, resetArgs, true) {
		t.Fatal("reset diterima di atas kata sandi admin sesudah EXEC")
	}
	userProfile.Manager.Password = "admin-pass-70"
	if !userProfile.ping(ctx, "") {
		t.Fatal("kata sandi admin tertimpa")
	}
	for _, pass := range []string{"reader-pass-70", "reader-baru-70"} {
		userProfile.Manager.Password = pass
		if userProfile.ping(ctx, "") {
			t.Fatal("kata sandi lain ikut berlaku", pass)
		}
	}
	if digest(file) != panelBefore {
		t.Fatal("berkas panel berubah saat balapan kata sandi")
	}
	r.restart(t)
	userProfile.Manager.Password = "admin-pass-70"
	if !userProfile.ping(ctx, "") {
		t.Fatal("kata sandi admin hilang sesudah restart")
	}
}

func TestRedisACLCreateDeleteAfterExec70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	createFile := r.dir + "/panel-hl_new.json"
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_new", "+ttl").Err(); e != nil {
			t.Fatal(e)
		}
	}
	createArgs := []any{"ACL", "SETUSER", "hl_new", "resetpass", fmt.Sprintf("#%x", sha256.Sum256([]byte("panel-pass-70"))), "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get"}
	if persistACL(ctx, r.manager, "hl_new", "", createFile, aclAccount{Target: "hl_demo", Right: "read"}, createArgs, false) {
		t.Fatal("pembuatan diterima di atas perubahan admin sesudah EXEC")
	}
	if regular(createFile) {
		t.Fatal("berkas panel tercipta saat balapan pembuatan")
	}
	line, now, e := aclState(ctx, r.manager, "hl_new")
	tokens := tokens70(line)
	if e != nil || !tokens["+ttl"] || tokens["on"] || tokens["~hl_demo"] || tokens["+get"] {
		t.Fatal("sisa pengguna sesudah balapan pembuatan", line, e)
	}
	userProfile := r.profile
	userProfile.Manager.Username = "hl_new"
	userProfile.Manager.Password = "panel-pass-70"
	if userProfile.ping(ctx, "") {
		t.Fatal("kata sandi panel yang ditolak tetap berlaku")
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_new"); e != nil || after != now {
		t.Fatal("sisa pengguna berubah sesudah restart", e)
	}
	sig, file, _ := panelUser70(t, r, "hl_gone", "gone-pass-70", "readWrite")
	panelBefore := digest(file)
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "DELUSER", "hl_gone").Err(); e != nil {
			t.Fatal(e)
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_gone", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get"}
	if persistACL(ctx, r.manager, "hl_gone", sig, file, aclAccount{Target: "hl_demo", Right: "read"}, grantArgs, false) {
		t.Fatal("perubahan diterima sesudah admin menghapus pengguna")
	}
	if now, e := aclSignature(ctx, r.manager, "hl_gone"); e != nil || now != "" || aclFileLine70(t, r, "hl_gone") != "" || digest(file) != panelBefore {
		t.Fatal("pengguna yang dihapus admin hidup lagi", now, e)
	}
	r.restart(t)
	if now, e := aclSignature(ctx, r.manager, "hl_gone"); e != nil || now != "" {
		t.Fatal("pengguna yang dihapus admin hidup lagi sesudah restart", e)
	}
}

func TestRedisACLAfterPanelWrite70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		if calls == 2 {
			aclAfterExec = nil
			if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
				t.Fatal(e)
			}
		}
	}
	revokeArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima di atas perubahan admin sesudah berkas panel ditulis")
	}
	if calls != 2 {
		t.Fatal("hook verifikasi akhir tidak terpanggil", calls)
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["on"] || !tokens["+ttl"] || !tokens["+get"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah balapan berkas panel", line, e)
	}
	if saved := tokens70(aclFileLine70(t, r, "hl_reader")); !saved["on"] || !saved["+ttl"] {
		t.Fatal("aclfile tidak konsisten", aclFileLine70(t, r, "hl_reader"))
	}
}

func mux70(t *testing.T, r *redis65) http.Handler {
	t.Helper()
	t.Setenv("HL_DB_ENDPOINTS", "redis@"+r.profile.addr())
	t.Setenv("HL_REDIS_ACL", "1")
	mux := http.NewServeMux()
	m := (&auth{dir: r.dir, sessions: map[string]time.Time{"lab": time.Now().Add(time.Minute)}}).modules(mux, "localhost", "")
	if _, e := m.profiles(map[string]profile{"test65": r.profile}); e != nil {
		t.Fatal(e)
	}
	m.proof["lab"] = time.Now().Add(time.Minute)
	return mux
}

func call70(t *testing.T, mux http.Handler, method, path string, data obj, code int) {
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

func TestRedisACLConflict40970(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, _, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	mux := mux70(t, r)
	file := (&module{auth: &auth{dir: r.dir}}).aclFile(r.profile, "hl_reader")
	if atomicWrite(file, aclAccount{Signature: sig, Target: "hl_demo", Right: "read"}) != nil {
		t.Fatal("berkas panel")
	}
	panelBefore := digest(file)
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
			t.Fatal(e)
		}
	}
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"readWrite"}}, 409)
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["+ttl"] || tokens["+set"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah 409", line, e)
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "-ttl").Err(); e != nil {
		t.Fatal(e)
	}
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"readWrite"}}, 200)
}

func TestRedisACLLegacyRestart70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	_, _, lineBefore := panelUser70(t, r, "hl_reader", "reader-pass-70", "readWrite")
	_, _, otherLine := panelUser70(t, r, "hl_other", "other-pass-70", "readWrite")
	_, _, passLine := panelUser70(t, r, "hl_pass", "pass-pass-70", "readWrite")
	mux := mux70(t, r)
	mod := &module{auth: &auth{dir: r.dir}}
	legacy := func(user, line, right string) string {
		file := mod.aclFile(r.profile, user)
		if atomicWrite(file, aclAccount{Signature: fingerprint(line), Target: "hl_demo", Right: right}) != nil {
			t.Fatal("berkas panel lama")
		}
		return file
	}
	file := legacy("hl_reader", lineBefore, "readWrite")
	legacy("hl_other", otherLine, "readWrite")
	legacy("hl_pass", passLine, "readWrite")
	r.restart(t)
	lineAfter, _, e := aclState(ctx, r.manager, "hl_reader")
	if e != nil || lineAfter == "" {
		t.Fatal("baris sesudah restart", e)
	}
	if lineAfter == lineBefore {
		t.Log("urutan baris tidak berubah pada Redis ini", lineAfter)
	}
	call70(t, mux, "DELETE", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader"}, 204)
	var a aclAccount
	now, e := aclSignature(ctx, r.manager, "hl_reader")
	if e != nil || !readJSON(file, &a) || a.Signature != now || a.Signature == fingerprint(lineBefore) {
		t.Fatal("tanda tangan lama tidak termigrasi", a, now, e)
	}
	r.restart(t)
	call70(t, mux, "POST", "/hl_reader/grants", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"read"}}, 200)
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_other", "+ttl").Err(); e != nil {
		t.Fatal(e)
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal(e)
	}
	call70(t, mux, "DELETE", "/hl_other/grants/hl_demo", obj{"confirmName": "hl_other"}, 409)
	adminHash := fmt.Sprintf("#%x", sha256.Sum256([]byte("admin-pass-70")))
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_pass", "resetpass", adminHash).Err(); e != nil {
		t.Fatal(e)
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal(e)
	}
	call70(t, mux, "DELETE", "/hl_pass/grants/hl_demo", obj{"confirmName": "hl_pass"}, 409)
	_, _, flagLine := panelUser70(t, r, "hl_flag", "flag-pass-70", "read")
	legacy("hl_flag", flagLine, "read")
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_flag", "sanitize-payload").Err(); e != nil {
		t.Fatal(e)
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal(e)
	}
	call70(t, mux, "DELETE", "/hl_flag/grants/hl_demo", obj{"confirmName": "hl_flag"}, 204)
}

func TestRedisACLSignature70(t *testing.T) {
	plain := "user hl_x on #aa ~hl_demo resetchannels -@all +ping +get"
	flagged := "user hl_x on sanitize-payload #aa ~hl_demo resetchannels -@all +ping +get"
	skipped := "user hl_x on skip-sanitize-payload #aa ~hl_demo resetchannels -@all +ping +get"
	if lineSignature([]string{plain}, "hl_x") != lineSignature([]string{flagged}, "hl_x") {
		t.Fatal("sanitize-payload bawaan dibedakan")
	}
	if lineSignature([]string{plain}, "hl_x") == lineSignature([]string{skipped}, "hl_x") {
		t.Fatal("skip-sanitize-payload disamakan")
	}
}

func TestRedisACLReconcileRace70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		switch calls {
		case 1:
			if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
				t.Fatal(e)
			}
		case 2:
			aclAfterExec = nil
			if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+expire").Err(); e != nil {
				t.Fatal(e)
			}
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("perubahan panel diterima di atas dua perubahan admin")
	}
	line, now, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["+ttl"] || !tokens["+expire"] || tokens["+set"] || !tokens["+get"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah balapan rekonsiliasi", line, e)
	}
	saved := tokens70(aclFileLine70(t, r, "hl_reader"))
	if !saved["+ttl"] || !saved["+expire"] || saved["+set"] {
		t.Fatal("aclfile tidak konsisten", aclFileLine70(t, r, "hl_reader"))
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now {
		t.Fatal("keadaan berubah sesudah restart", e)
	}
}

func TestRedisACLGrantAfterPanelWrite70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		if calls == 2 {
			aclAfterExec = nil
			if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "skip-sanitize-payload").Err(); e != nil {
				t.Fatal(e)
			}
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("izin diterima di atas perubahan admin sesudah berkas panel ditulis")
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["skip-sanitize-payload"] || tokens["+set"] || !tokens["+get"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah balapan izin", line, e)
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "sanitize-payload").Err(); e != nil {
		t.Fatal(e)
	}
	if back, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || back != sig {
		t.Fatal("tanda tangan tidak kembali", back, sig, e)
	}
	if !persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("izin ulang ditolak")
	}
}

func TestRedisACLAfterKill70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		if calls == 3 {
			aclAfterExec = nil
			if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
				t.Fatal(e)
			}
		}
	}
	revokeArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "off"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{}, revokeArgs, true) {
		t.Fatal("pencabutan diterima di atas perubahan admin sesudah KILL")
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["on"] || !tokens["+ttl"] || !tokens["+get"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah balapan KILL", line, e)
	}
}

func TestRedisACLFileFailureAfterExec70(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil; aclBeforeExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-70", "read")
	panelBefore := digest(file)
	aclBeforeExec = func() {
		aclBeforeExec = nil
		if os.Remove(r.dir+"/users.acl") != nil || os.Mkdir(r.dir+"/users.acl", 0700) != nil {
			t.Fatal("merusak aclfile")
		}
	}
	aclAfterExec = func() {
		aclAfterExec = nil
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+ttl").Err(); e != nil {
			t.Fatal(e)
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if persistACL(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false) {
		t.Fatal("izin diterima walau ACL SAVE gagal dan admin berubah")
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["+ttl"] || tokens["+set"] || !tokens["+get"] || digest(file) != panelBefore {
		t.Fatal("keadaan Redis sesudah SAVE gagal", line, e)
	}
	if os.Remove(r.dir+"/users.acl") != nil {
		t.Fatal("memulihkan aclfile")
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan keadaan rekonsiliasi", e)
	}
	now, e := aclSignature(ctx, r.manager, "hl_reader")
	if e != nil {
		t.Fatal(e)
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now {
		t.Fatal("keadaan rekonsiliasi hilang sesudah restart", e)
	}
	if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "-ttl").Err(); e != nil {
		t.Fatal(e)
	}
	if back, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || back != sig {
		t.Fatal("tanda tangan tidak kembali", back, sig, e)
	}
}
