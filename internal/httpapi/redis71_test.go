package httpapi

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

var aclCommands71 = []string{"ttl", "expire", "type", "exists", "strlen", "hget", "llen", "scard", "zcard", "xlen", "pfcount", "bitcount", "hlen", "lindex", "smembers", "zrange", "getrange", "hexists", "sismember", "zscore", "hkeys", "hvals", "lrange", "srandmember", "zrank", "zcount", "hgetall", "keys", "scan", "dbsize", "time", "echo", "info", "object", "memory", "slowlog", "latency", "command", "bgsave", "lastsave"}

func TestRedisACLAdminEightHooks71(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-71", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		if calls > 8 {
			return
		}
		if calls == 8 {
			aclAfterExec = nil
		}
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+"+aclCommands71[calls-1]).Err(); e != nil {
			t.Fatal("perubahan admin", calls, e)
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	status := persistACLStatus(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false)
	if status != 409 {
		t.Fatal("status balapan delapan hook", status, "hook", calls)
	}
	if calls != 8 {
		t.Fatal("jumlah hook admin", calls)
	}
	line, now, e := aclState(ctx, r.manager, "hl_reader")
	tokens := tokens70(line)
	if e != nil || !tokens["on"] || !tokens["+get"] || tokens["+set"] || !tokens["~hl_demo"] || digest(file) != panelBefore {
		t.Fatal("keadaan Redis sesudah delapan hook", line, e)
	}
	for _, command := range aclCommands71[:8] {
		if !tokens["+"+command] {
			t.Fatal("delta admin hilang dari Redis", command, line)
		}
	}
	saved := tokens70(aclFileLine70(t, r, "hl_reader"))
	for _, command := range aclCommands71[:8] {
		if !saved["+"+command] {
			t.Fatal("delta admin hilang dari aclfile", command, aclFileLine70(t, r, "hl_reader"))
		}
	}
	if saved["+set"] {
		t.Fatal("perubahan panel ikut tersimpan", aclFileLine70(t, r, "hl_reader"))
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now {
		t.Fatal("keadaan delapan hook berubah sesudah restart", e)
	}
}

func TestRedisACLCorruptFile71(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	sig, _, _ := panelUser70(t, r, "hl_reader", "reader-pass-71", "read")
	mux := mux70(t, r)
	file := (&module{auth: &auth{dir: r.dir}}).aclFile(r.profile, "hl_reader")
	if atomicWrite(file, aclAccount{Signature: sig, Target: "hl_demo", Right: "read"}) != nil {
		t.Fatal("berkas panel")
	}
	panelBefore := digest(file)
	valid, e := os.ReadFile(r.dir + "/users.acl")
	if e != nil {
		t.Fatal("aclfile awal", e)
	}
	corrupt := append(append([]byte{}, valid...), []byte("# komentar\n\nsampah-bukan-user\n")...)
	if os.WriteFile(r.dir+"/users.acl", corrupt, 0600) != nil {
		t.Fatal("merusak aclfile")
	}
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"readWrite"}}, 503)
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	if status := persistACLStatus(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false); status != 503 {
		t.Fatal("persist langsung melewati aclfile rusak", status)
	}
	raw, e := os.ReadFile(r.dir + "/users.acl")
	line, now, stateErr := aclState(ctx, r.manager, "hl_reader")
	if e != nil || stateErr != nil || now != sig || tokens70(line)["+set"] || !bytes.Equal(raw, corrupt) || digest(file) != panelBefore {
		t.Fatal("keadaan berubah walau aclfile rusak", line, stateErr, e, string(raw))
	}
	repaired := append(append([]byte{}, valid...), []byte("# komentar\n\n")...)
	if os.WriteFile(r.dir+"/users.acl", repaired, 0600) != nil {
		t.Fatal("memperbaiki aclfile")
	}
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"readWrite"}}, 200)
	line, now, e = aclState(ctx, r.manager, "hl_reader")
	if e != nil || !tokens70(line)["+set"] || !tokens70(aclFileLine70(t, r, "hl_reader"))["+set"] {
		t.Fatal("percobaan ulang sesudah aclfile diperbaiki", line, e)
	}
	r.restart(t)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now {
		t.Fatal("percobaan ulang tidak persisten sesudah restart", e)
	}
	if os.Remove(r.dir+"/users.acl") != nil || os.Mkdir(r.dir+"/users.acl", 0700) != nil {
		t.Fatal("aclfile menjadi direktori")
	}
	panelBefore = digest(file)
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"read"}}, 503)
	if after, e := aclSignature(ctx, r.manager, "hl_reader"); e != nil || after != now || digest(file) != panelBefore {
		t.Fatal("keadaan berubah walau aclfile direktori", e)
	}
	if info, e := os.Stat(r.dir + "/users.acl"); e != nil || !info.IsDir() {
		t.Fatal("direktori aclfile berubah", e)
	}
	if os.Remove(r.dir+"/users.acl") != nil {
		t.Fatal("memulihkan aclfile direktori")
	}
	if e := r.manager.Do(ctx, "ACL", "SAVE").Err(); e != nil {
		t.Fatal("simpan aclfile pulih", e)
	}
	call70(t, mux, "PATCH", "/hl_reader/grants/hl_demo", obj{"confirmName": "hl_reader", "targetId": "hl_demo", "rights": []string{"read"}}, 200)
	r.restart(t)
	line, _, e = aclState(ctx, r.manager, "hl_reader")
	if e != nil || tokens70(line)["+set"] || !tokens70(line)["+get"] {
		t.Fatal("keadaan akhir sesudah direktori diperbaiki", line, e)
	}
}

func TestRedisACLAdminNeverStops71(t *testing.T) {
	r := startRedis65(t, "")
	ctx := context.Background()
	defer func() { aclAfterExec = nil }()
	sig, file, _ := panelUser70(t, r, "hl_reader", "reader-pass-71", "read")
	panelBefore := digest(file)
	calls := 0
	aclAfterExec = func() {
		calls++
		if calls > len(aclCommands71) {
			return
		}
		if e := r.manager.Do(ctx, "ACL", "SETUSER", "hl_reader", "+"+aclCommands71[calls-1]).Err(); e != nil {
			t.Fatal("perubahan admin tanpa henti", calls, e)
		}
	}
	grantArgs := []any{"ACL", "SETUSER", "hl_reader", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}
	started := time.Now()
	status := persistACLStatus(ctx, r.manager, "hl_reader", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, grantArgs, false)
	elapsed := time.Since(started)
	aclAfterExec = nil
	if status != 503 {
		t.Fatal("status admin tanpa henti", status, "hook", calls)
	}
	if calls < 9 || calls > 24 || elapsed > 5*time.Second {
		t.Fatal("rekonsiliasi admin tanpa henti tidak terbatas", calls, elapsed)
	}
	line, _, e := aclState(ctx, r.manager, "hl_reader")
	if e != nil || tokens70(line)["+set"] || !tokens70(line)["+ttl"] || digest(file) != panelBefore {
		t.Fatal("keadaan sesudah admin tanpa henti", line, e)
	}
	sig, file, _ = panelUser70(t, r, "hl_other", "other-pass-71", "read")
	calls = 0
	aclAfterExec = func() {
		calls++
		if calls > len(aclCommands71) {
			return
		}
		if e := r.manager.Do(context.Background(), "ACL", "SETUSER", "hl_other", "+"+aclCommands71[calls-1]).Err(); e != nil {
			t.Fatal("perubahan admin konteks", calls, e)
		}
	}
	limited, cancel := context.WithTimeout(ctx, 450*time.Millisecond)
	started = time.Now()
	status = persistACLStatus(limited, r.manager, "hl_other", sig, file, aclAccount{Target: "hl_demo", Right: "readWrite"}, []any{"ACL", "SETUSER", "hl_other", "resetkeys", "-@all", "resetchannels", "clearselectors", "+ping", "on", "~hl_demo", "+get", "+set"}, false)
	elapsed = time.Since(started)
	cancel()
	aclAfterExec = nil
	if status != 503 || calls > 12 || elapsed > 4*time.Second {
		t.Fatal("backoff tidak menghormati konteks", status, calls, elapsed)
	}
}
