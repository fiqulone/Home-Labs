package httpapi

import (
	"context"
	"net/http/httptest"
	"testing"
)

func pgPatch95(t *testing.T, m *module, p profile, user, database string) int {
	t.Helper()
	r := httptest.NewRequest("PATCH", "/_core/databases/pg76/users/"+user+"/grants/"+database, nil)
	r.SetPathValue("userId", user)
	r.SetPathValue("grantId", database)
	w := httptest.NewRecorder()
	m.pg(context.Background(), w, r, p, dbInput{Rights: []string{"CONNECT"}})
	return w.Code
}

func pgCreate95(t *testing.T, m *module, p profile, database string) int {
	t.Helper()
	r := httptest.NewRequest("POST", "/_core/databases/pg76/users", nil)
	w := httptest.NewRecorder()
	m.pg(context.Background(), w, r, p, dbInput{Username: "hl_user95c", Password: "password-awal-76", TargetID: database, Rights: []string{"CONNECT"}})
	return w.Code
}

func TestPGPublicColumnSelectBlocksRead95(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db95")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user95", Password: "password-awal-76", TargetID: "hl_db95", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user95",
		"GRANT SELECT ON app76.catatan76 TO hl_user95",
		"CREATE TABLE app76.rahasia95(v text)",
		"INSERT INTO app76.rahasia95 VALUES('rahasia-95')",
		"CREATE VIEW app76.lihat95 AS SELECT v FROM app76.rahasia95",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	for _, pair := range [][3]string{
		{"GRANT SELECT (v) ON app76.rahasia95 TO PUBLIC", "REVOKE SELECT (v) ON app76.rahasia95 FROM PUBLIC", "SELECT v FROM app76.rahasia95 LIMIT 1"},
		{"GRANT SELECT (v) ON app76.lihat95 TO PUBLIC", "REVOKE SELECT (v) ON app76.lihat95 FROM PUBLIC", "SELECT v FROM app76.lihat95 LIMIT 1"},
	} {
		if _, e := inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		if code := pgPatch95(t, m, p, "hl_user95", "hl_db95"); code != 409 {
			user := pg76User(t, ctx, p, "hl_db95", "hl_user95")
			var leaked string
			e := user.QueryRowContext(ctx, pair[2]).Scan(&leaked)
			t.Errorf("PATCH hak baca %d != 409 sesudah %q; SELECT kolom PUBLIC membocorkan %q err=%v", code, pair[0], leaked, e)
			user.Close()
		}
		if code := pgCreate95(t, m, p, "hl_db95"); code != 409 {
			t.Errorf("POST user baca %d != 409 sesudah %q", code, pair[0])
		}
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user95c')").Scan(&exists) != nil || exists {
			t.Errorf("user baca tercipta padahal SELECT kolom PUBLIC: %s", pair[0])
			for _, q := range []string{"REVOKE ALL ON DATABASE hl_db95 FROM hl_user95c", "DROP ROLE hl_user95c"} {
				if _, e := inside.ExecContext(ctx, q); e != nil {
					t.Fatal(q, e)
				}
			}
		}
		if _, e := inside.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user95/grants/hl_db95", "hl_user95", "hl_db95", dbInput{Rights: []string{"CONNECT"}}, 200)
	user := pg76User(t, ctx, p, "hl_db95", "hl_user95")
	for _, q := range []string{"SELECT v FROM app76.rahasia95", "SELECT v FROM app76.lihat95"} {
		if _, e := user.ExecContext(ctx, q); e == nil {
			t.Fatal("tetap terbaca sesudah SELECT kolom PUBLIC dicabut:", q)
		}
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca", value)
	}
	user.Close()
	if _, e := inside.ExecContext(ctx, "GRANT SELECT (v) ON app76.rahasia95 TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg76/users/hl_user95/grants/hl_db95", "hl_user95", "hl_db95", dbInput{ConfirmName: "hl_user95"}, 204)
}

func TestPGDefaultPublicSelectBlocksRead95(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db95b")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user95", Password: "password-awal-76", TargetID: "hl_db95b", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user95",
		"GRANT SELECT ON app76.catatan76 TO hl_user95",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	for _, pair := range [][2]string{
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 GRANT SELECT ON TABLES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 REVOKE SELECT ON TABLES FROM PUBLIC"},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT SELECT ON TABLES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE SELECT ON TABLES FROM PUBLIC"},
	} {
		if _, e := inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		if code := pgPatch95(t, m, p, "hl_user95", "hl_db95b"); code != 409 {
			t.Errorf("PATCH hak baca %d != 409 sesudah %q", code, pair[0])
		}
		if code := pgCreate95(t, m, p, "hl_db95b"); code != 409 {
			t.Errorf("POST user baca %d != 409 sesudah %q", code, pair[0])
		}
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user95c')").Scan(&exists) != nil || exists {
			t.Errorf("user baca tercipta padahal default privilege SELECT PUBLIC: %s", pair[0])
			for _, q := range []string{"REVOKE ALL ON DATABASE hl_db95b FROM hl_user95c", "DROP ROLE hl_user95c"} {
				if _, e := inside.ExecContext(ctx, q); e != nil {
					t.Fatal(q, e)
				}
			}
		}
		if _, e := inside.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	if _, e := inside.ExecContext(ctx, "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT SELECT ON TABLES TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	if code := pgPatch95(t, m, p, "hl_user95", "hl_db95b"); code != 409 {
		for _, q := range []string{
			"CREATE TABLE app76.mendatang95(v text)",
			"INSERT INTO app76.mendatang95 VALUES('rahasia-mendatang-95')",
		} {
			if _, e := inside.ExecContext(ctx, q); e != nil {
				t.Fatal(q, e)
			}
		}
		user := pg76User(t, ctx, p, "hl_db95b", "hl_user95")
		var leaked string
		e := user.QueryRowContext(ctx, "SELECT v FROM app76.mendatang95 LIMIT 1").Scan(&leaked)
		t.Fatalf("PATCH hak baca %d != 409; default privilege SELECT PUBLIC membocorkan tabel masa depan %q err=%v", code, leaked, e)
	}
	if _, e := inside.ExecContext(ctx, "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE SELECT ON TABLES FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user95/grants/hl_db95b", "hl_user95", "hl_db95b", dbInput{Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"CREATE TABLE app76.mendatang95(v text)",
		"INSERT INTO app76.mendatang95 VALUES('rahasia-mendatang-95')",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	user := pg76User(t, ctx, p, "hl_db95b", "hl_user95")
	if _, e := user.ExecContext(ctx, "SELECT v FROM app76.mendatang95"); e == nil {
		t.Fatal("tabel masa depan terbaca sesudah default privilege SELECT PUBLIC dicabut")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca", value)
	}
	user.Close()
	if _, e := inside.ExecContext(ctx, "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT SELECT ON TABLES TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg76/users/hl_user95/grants/hl_db95b", "hl_user95", "hl_db95b", dbInput{ConfirmName: "hl_user95"}, 204)
}
