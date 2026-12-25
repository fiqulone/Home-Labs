package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestPGSecurityDefinerPublicBlocksRead91(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db91")
	if _, e := inside.ExecContext(ctx, "CREATE FUNCTION app76.baca91() RETURNS text LANGUAGE sql STABLE AS $$ SELECT v FROM app76.catatan76 LIMIT 1 $$"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user91", Password: "password-awal-76", TargetID: "hl_db91", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user91",
		"GRANT SELECT ON app76.catatan76 TO hl_user91",
		"CREATE TABLE app76.rahasia91(v text)",
		"INSERT INTO app76.rahasia91 VALUES('rahasia-91')",
		"CREATE FUNCTION app76.tulis91() RETURNS text LANGUAGE sql STABLE SECURITY DEFINER SET search_path = app76 AS $$ SELECT v FROM app76.rahasia91 LIMIT 1 $$",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	r := httptest.NewRequest("PATCH", "/_core/databases/pg76/users/hl_user91/grants/hl_db91", nil)
	r.SetPathValue("userId", "hl_user91")
	r.SetPathValue("grantId", "hl_db91")
	w := httptest.NewRecorder()
	m.pg(ctx, w, r, p, dbInput{Rights: []string{"CONNECT"}})
	if w.Code != 409 {
		user := pg76User(t, ctx, p, "hl_db91", "hl_user91")
		var leaked string
		e := user.QueryRowContext(ctx, "SELECT app76.tulis91()").Scan(&leaked)
		t.Fatalf("PATCH hak baca %d != 409; fungsi SECURITY DEFINER STABLE membocorkan %q err=%v", w.Code, leaked, e)
	}
	if _, e := inside.ExecContext(ctx, "REVOKE ALL ON FUNCTION app76.tulis91() FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user91/grants/hl_db91", "hl_user91", "hl_db91", dbInput{Rights: []string{"CONNECT"}}, 200)
	user := pg76User(t, ctx, p, "hl_db91", "hl_user91")
	if _, e := user.ExecContext(ctx, "SELECT app76.tulis91()"); e == nil {
		t.Fatal("fungsi SECURITY DEFINER tetap bisa dieksekusi sesudah EXECUTE PUBLIC dicabut")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca", value)
	}
	if _, e := user.ExecContext(ctx, "SELECT v FROM app76.rahasia91"); e == nil {
		t.Fatal("tabel rahasia terbaca langsung oleh pengguna baca")
	}
}
