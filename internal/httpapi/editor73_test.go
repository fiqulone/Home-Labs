package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBodyTrailingJSON73(t *testing.T) {
	for _, raw := range []string{`{"name":"a"}`, "{\"name\":\"a\"} \n\t"} {
		var in struct{ Name string }
		r := httptest.NewRequest("POST", "/_core/x", strings.NewReader(raw))
		if !body(r, &in) || in.Name != "a" {
			t.Fatal("body sah ditolak", raw)
		}
	}
	for _, raw := range []string{`{"name":"a"}{"name":"b"}`, `{"name":"a"} sampah`, `{"name":"a"} null`} {
		var in struct{ Name string }
		r := httptest.NewRequest("POST", "/_core/x", strings.NewReader(raw))
		if body(r, &in) {
			t.Fatal("body JSON ganda diterima", raw)
		}
	}
}

func TestEventFramesStorage73(t *testing.T) {
	frames := &eventFrames{}
	storage := obj{"volumes": []obj{{"id": "home", "usedBytes": uint64(1)}}}
	name, _, version, ok := frames.frame(obj{"seq": uint64(1), "storage": storage}, storage, 0, 0, true)
	if !ok || name != "snapshot" {
		t.Fatal("frame awal", name, ok)
	}
	name, data, next, ok := frames.frame(obj{"seq": uint64(2), "storage": storage}, storage, 0, version, false)
	if !ok || name != "metrics" || next != version || strings.Contains(string(data), "volumes") {
		t.Fatal("frame metrik storage sama", name, next, version, string(data))
	}
	changed := obj{"volumes": []obj{{"id": "home", "usedBytes": uint64(2)}}}
	name, _, next, ok = frames.frame(obj{"seq": uint64(3), "storage": changed}, changed, 0, version, false)
	if !ok || name != "snapshot" || next == version {
		t.Fatal("frame storage berubah", name, next, version)
	}
}

func TestSQLDowngradePartialWrite73(t *testing.T) {
	port := startMaria62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "my73", Engine: "mariadb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "root"
	manager := sql62(t, port, "root", "", "")
	defer manager.Close()
	for _, q := range []string{
		"CREATE DATABASE hl_db73",
		"CREATE TABLE hl_db73.catatan73(v VARCHAR(50))",
		"INSERT INTO hl_db73.catatan73 VALUES('isi-73')",
		"CREATE PROCEDURE hl_db73.tulis73() INSERT INTO hl_db73.catatan73 VALUES('dari-prosedur')",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	cat := catalogs{list: func() ([]string, error) { return []string{"hl_db73"}, nil }, sqlDB: manager}
	call := func(method, path, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.accounts(ctx, w, r, p, x, cat)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
	}
	call("POST", "/_core/databases/my73/users", "", "", dbInput{Username: "hl_user73", Password: "password-awal-73", TargetID: "hl_db73", Rights: []string{"readWrite"}}, 200)
	for _, q := range []string{
		"GRANT CREATE,DROP,ALTER,INDEX,TRIGGER,EXECUTE,CREATE ROUTINE,EVENT ON hl_db73.* TO 'hl_user73'@'127.0.0.1'",
		"GRANT DROP,ALTER,INDEX,REFERENCES,CREATE VIEW,TRIGGER ON hl_db73.catatan73 TO 'hl_user73'@'127.0.0.1'",
		"GRANT SELECT (v), UPDATE (v), REFERENCES (v) ON hl_db73.catatan73 TO 'hl_user73'@'127.0.0.1'",
		"GRANT EXECUTE ON PROCEDURE hl_db73.tulis73 TO 'hl_user73'@'127.0.0.1'",
	} {
		if _, e := manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	permissions, e := sqlPermissions(ctx, manager)
	if e != nil {
		t.Fatal(e)
	}
	seen := map[string]bool{}
	for _, grant := range permissions["hl_user73"] {
		role, _ := grant["role"].(string)
		if strings.Contains(role, "UPDATE (v)") {
			seen["column"] = true
		}
		if strings.Contains(role, "EXECUTE") && strings.Contains(role, "tulis73") {
			seen["procedure"] = true
		}
		if strings.Contains(role, "CREATE") && grant["table"] == nil {
			seen["database"] = true
		}
	}
	if !seen["column"] || !seen["procedure"] || !seen["database"] {
		t.Fatal("izin parsial tidak tampil lengkap", seen, permissions["hl_user73"])
	}
	call("PATCH", "/_core/databases/my73/users/hl_user73/grants/hl_db73", "hl_user73", "hl_db73", dbInput{Rights: []string{"read"}}, 200)
	db := sql62(t, port, "hl_user73", "password-awal-73", "hl_db73")
	defer db.Close()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM catatan73 LIMIT 1").Scan(&value) != nil || value != "isi-73" {
		t.Fatal("baca sesudah turun hak", value)
	}
	for _, q := range []string{
		"CREATE TABLE baru73(v INT)",
		"DROP TABLE catatan73",
		"ALTER TABLE catatan73 ADD COLUMN x INT",
		"CREATE INDEX idx73 ON catatan73(v)",
		"UPDATE catatan73 SET v='ubah'",
		"CALL tulis73()",
		"CREATE VIEW lihat73 AS SELECT v FROM catatan73",
	} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis parsial lolos sesudah turun hak:", q)
		}
	}
	var count int
	if manager.QueryRowContext(ctx, "SELECT COUNT(*) FROM hl_db73.catatan73").Scan(&count) != nil || count != 1 {
		t.Fatal("isi berubah sesudah turun hak", count)
	}
	if _, e := manager.ExecContext(ctx, "GRANT SELECT ON *.* TO 'hl_user73'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my73/users/hl_user73/grants/hl_db73", "hl_user73", "hl_db73", dbInput{Rights: []string{"read"}}, 409)
	if _, e := manager.ExecContext(ctx, "REVOKE SELECT ON *.* FROM 'hl_user73'@'127.0.0.1'"); e != nil {
		t.Fatal(e)
	}
	call("PATCH", "/_core/databases/my73/users/hl_user73/grants/hl_db73", "hl_user73", "hl_db73", dbInput{Rights: []string{"read"}}, 200)
}

func TestPGDowngradePartialWrite73(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg73", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	for _, q := range []string{"CREATE DATABASE hl_db73", "REVOKE ALL ON DATABASE hl_db73 FROM PUBLIC"} {
		if _, e = manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside, e := p.postgres(ctx, "hl_db73")
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"CREATE SCHEMA app73",
		"CREATE TABLE app73.catatan73(v text)",
		"INSERT INTO app73.catatan73 VALUES('isi-73')",
		"CREATE SEQUENCE app73.urut73",
		"CREATE FUNCTION app73.tulis73() RETURNS void LANGUAGE sql AS $$ INSERT INTO app73.catatan73 VALUES('dari-fungsi') $$",
		"REVOKE ALL ON FUNCTION app73.tulis73() FROM PUBLIC",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside.Close()
	call := func(method, path, userID, grantID string, x dbInput, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.pg(ctx, w, r, p, x)
		if w.Code != want {
			t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	call("POST", "/_core/databases/pg73/users", "", "", dbInput{Username: "hl_user73", Password: "password-awal-73", TargetID: "hl_db73", Rights: []string{"CREATE"}}, 200)
	inside, e = p.postgres(ctx, "hl_db73")
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{
		"GRANT USAGE, CREATE ON SCHEMA app73 TO hl_user73",
		"GRANT SELECT, INSERT ON app73.catatan73 TO hl_user73",
		"GRANT UPDATE (v) ON app73.catatan73 TO hl_user73",
		"GRANT USAGE, UPDATE ON SEQUENCE app73.urut73 TO hl_user73",
		"GRANT EXECUTE ON FUNCTION app73.tulis73() TO hl_user73",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside.Close()
	listed := call("GET", "/_core/databases/pg73/users", "", "", dbInput{}, 200)
	var users []struct {
		Name  string `json:"name"`
		Roles []struct {
			DB   string `json:"db"`
			Role string `json:"role"`
		} `json:"roles"`
	}
	if json.Unmarshal([]byte(listed), &users) != nil {
		t.Fatal("daftar pengguna PG tidak terbaca", listed)
	}
	found := false
	for _, user := range users {
		for _, role := range user.Roles {
			if user.Name == "hl_user73" && role.DB == "hl_db73" && strings.Contains(role.Role, "CREATE") {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("izin editor PG tidak tampil", listed)
	}
	call("PATCH", "/_core/databases/pg73/users/hl_user73/grants/hl_db73", "hl_user73", "hl_db73", dbInput{Rights: []string{"CONNECT"}}, 200)
	userProfile := p
	userProfile.Manager.Username = "hl_user73"
	userProfile.Manager.Password = "password-awal-73"
	db, e := userProfile.postgres(ctx, "hl_db73")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM app73.catatan73 LIMIT 1").Scan(&value) != nil || value != "isi-73" {
		t.Fatal("baca sesudah turun hak PG", value)
	}
	for _, q := range []string{
		"INSERT INTO app73.catatan73 VALUES('tulis')",
		"UPDATE app73.catatan73 SET v='ubah'",
		"CREATE TABLE app73.baru73(v text)",
		"SELECT nextval('app73.urut73')",
		"SELECT app73.tulis73()",
	} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis parsial PG lolos sesudah turun hak:", q)
		}
	}
	call("POST", "/_core/databases/pg73/users", "", "", dbInput{Username: "hl_owner73", Password: "password-owner-73", TargetID: "hl_db73", Rights: []string{"CREATE"}}, 200)
	inside, e = p.postgres(ctx, "hl_db73")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "CREATE TABLE app73.milik73(v text)"); e != nil {
		t.Fatal(e)
	}
	if _, e = inside.ExecContext(ctx, "ALTER TABLE app73.milik73 OWNER TO hl_owner73"); e != nil {
		t.Fatal(e)
	}
	inside.Close()
	call("PATCH", "/_core/databases/pg73/users/hl_owner73/grants/hl_db73", "hl_owner73", "hl_db73", dbInput{Rights: []string{"CONNECT"}}, 409)
	listed = call("GET", "/_core/databases/pg73/users", "", "", dbInput{}, 200)
	if !strings.Contains(listed, "hl_owner73") || !strings.Contains(listed, "CREATE") {
		t.Fatal("hak pemilik berubah sesudah penolakan", listed)
	}
}
