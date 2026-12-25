package httpapi

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
)

func pgPatch97(t *testing.T, m *module, p profile, user, database string) int {
	t.Helper()
	r := httptest.NewRequest("PATCH", "/_core/databases/pg76/users/"+user+"/grants/"+database, nil)
	r.SetPathValue("userId", user)
	r.SetPathValue("grantId", database)
	w := httptest.NewRecorder()
	m.pg(context.Background(), w, r, p, dbInput{Rights: []string{"CONNECT"}})
	return w.Code
}

func pgCreate97(t *testing.T, m *module, p profile, database string) int {
	t.Helper()
	r := httptest.NewRequest("POST", "/_core/databases/pg76/users", nil)
	w := httptest.NewRecorder()
	m.pg(context.Background(), w, r, p, dbInput{Username: "hl_user97c", Password: "password-awal-76", TargetID: database, Rights: []string{"CONNECT"}})
	return w.Code
}

func TestPGPublicLargeObjectSequenceSelectBlocksRead97(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db97")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user97", Password: "password-awal-76", TargetID: "hl_db97", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user97",
		"GRANT SELECT ON app76.catatan76 TO hl_user97",
		"SELECT setval('app76.urut76',970097)",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	var oid int64
	if e := inside.QueryRowContext(ctx, "SELECT lo_from_bytea(0,'rahasia-97'::bytea)::bigint").Scan(&oid); e != nil {
		t.Fatal(e)
	}
	pairs := []struct{ grant, revoke, leak string }{
		{fmt.Sprintf("GRANT SELECT ON LARGE OBJECT %d TO PUBLIC", oid), fmt.Sprintf("REVOKE SELECT ON LARGE OBJECT %d FROM PUBLIC", oid), fmt.Sprintf("SELECT convert_from(lo_get(%d),'UTF8')", oid)},
		{"GRANT SELECT ON SEQUENCE app76.urut76 TO PUBLIC", "REVOKE SELECT ON SEQUENCE app76.urut76 FROM PUBLIC", "SELECT last_value::text FROM app76.urut76"},
	}
	for _, pair := range pairs {
		if _, e := inside.ExecContext(ctx, pair.grant); e != nil {
			t.Fatal(pair.grant, e)
		}
		if code := pgPatch97(t, m, p, "hl_user97", "hl_db97"); code != 409 {
			user := pg76User(t, ctx, p, "hl_db97", "hl_user97")
			var leaked string
			e := user.QueryRowContext(ctx, pair.leak).Scan(&leaked)
			t.Errorf("PATCH hak baca %d != 409 sesudah %q; SELECT PUBLIC membocorkan %q err=%v", code, pair.grant, leaked, e)
			user.Close()
		}
		if code := pgCreate97(t, m, p, "hl_db97"); code != 409 {
			t.Errorf("POST user baca %d != 409 sesudah %q", code, pair.grant)
		}
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user97c')").Scan(&exists) != nil || exists {
			t.Errorf("user baca tercipta padahal SELECT PUBLIC: %s", pair.grant)
			for _, q := range []string{"REVOKE ALL ON DATABASE hl_db97 FROM hl_user97c", "DROP ROLE hl_user97c"} {
				if _, e := inside.ExecContext(ctx, q); e != nil {
					t.Fatal(q, e)
				}
			}
		}
		if _, e := inside.ExecContext(ctx, pair.revoke); e != nil {
			t.Fatal(pair.revoke, e)
		}
	}
	for _, pair := range [][2]string{
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 GRANT SELECT ON SEQUENCES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 REVOKE SELECT ON SEQUENCES FROM PUBLIC"},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT SELECT ON SEQUENCES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE SELECT ON SEQUENCES FROM PUBLIC"},
	} {
		if _, e := inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		for _, q := range []string{"CREATE SEQUENCE app76.urut97", "SELECT setval('app76.urut97',970098)"} {
			if _, e := inside.ExecContext(ctx, q); e != nil {
				t.Fatal(q, e)
			}
		}
		if code := pgPatch97(t, m, p, "hl_user97", "hl_db97"); code != 409 {
			user := pg76User(t, ctx, p, "hl_db97", "hl_user97")
			var leaked string
			e := user.QueryRowContext(ctx, "SELECT last_value::text FROM app76.urut97").Scan(&leaked)
			t.Errorf("PATCH hak baca %d != 409 sesudah %q; sequence baru membocorkan %q err=%v", code, pair[0], leaked, e)
			user.Close()
		}
		if code := pgCreate97(t, m, p, "hl_db97"); code != 409 {
			t.Errorf("POST user baca %d != 409 sesudah %q", code, pair[0])
		}
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user97c')").Scan(&exists) != nil || exists {
			t.Errorf("user baca tercipta padahal default privilege SELECT sequence PUBLIC: %s", pair[0])
			for _, q := range []string{"REVOKE ALL ON DATABASE hl_db97 FROM hl_user97c", "DROP ROLE hl_user97c"} {
				if _, e := inside.ExecContext(ctx, q); e != nil {
					t.Fatal(q, e)
				}
			}
		}
		for _, q := range []string{"DROP SEQUENCE app76.urut97", pair[1]} {
			if _, e := inside.ExecContext(ctx, q); e != nil {
				t.Fatal(q, e)
			}
		}
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user97/grants/hl_db97", "hl_user97", "hl_db97", dbInput{Rights: []string{"CONNECT"}}, 200)
	user := pg76User(t, ctx, p, "hl_db97", "hl_user97")
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca", value)
	}
	for _, pair := range pairs {
		if _, e := user.ExecContext(ctx, pair.leak); e == nil {
			t.Fatal("tetap terbaca sesudah SELECT PUBLIC dicabut:", pair.leak)
		}
	}
	user.Close()
	if _, e := inside.ExecContext(ctx, pairs[0].grant); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg76/users/hl_user97/grants/hl_db97", "hl_user97", "hl_db97", dbInput{ConfirmName: "hl_user97"}, 204)
}
