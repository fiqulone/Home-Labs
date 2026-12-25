package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestPGPublicViewSelectBlocksRead94(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db94")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user94", Password: "password-awal-76", TargetID: "hl_db94", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user94",
		"GRANT SELECT ON app76.catatan76 TO hl_user94",
		"CREATE TABLE app76.rahasia94(v text)",
		"INSERT INTO app76.rahasia94 VALUES('rahasia-94')",
		"CREATE VIEW app76.lihat94 AS SELECT v FROM app76.rahasia94",
		"GRANT SELECT ON app76.lihat94 TO PUBLIC",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	r := httptest.NewRequest("PATCH", "/_core/databases/pg76/users/hl_user94/grants/hl_db94", nil)
	r.SetPathValue("userId", "hl_user94")
	r.SetPathValue("grantId", "hl_db94")
	w := httptest.NewRecorder()
	m.pg(ctx, w, r, p, dbInput{Rights: []string{"CONNECT"}})
	if w.Code != 409 {
		user := pg76User(t, ctx, p, "hl_db94", "hl_user94")
		var leaked string
		e := user.QueryRowContext(ctx, "SELECT v FROM app76.lihat94 LIMIT 1").Scan(&leaked)
		t.Fatalf("PATCH hak baca %d != 409; view SELECT PUBLIC membocorkan %q err=%v", w.Code, leaked, e)
	}
	if _, e := inside.ExecContext(ctx, "REVOKE SELECT ON app76.lihat94 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user94/grants/hl_db94", "hl_user94", "hl_db94", dbInput{Rights: []string{"CONNECT"}}, 200)
	user := pg76User(t, ctx, p, "hl_db94", "hl_user94")
	if _, e := user.ExecContext(ctx, "SELECT v FROM app76.lihat94"); e == nil {
		t.Fatal("view tetap terbaca sesudah SELECT PUBLIC dicabut")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca", value)
	}
	if _, e := user.ExecContext(ctx, "SELECT v FROM app76.rahasia94"); e == nil {
		t.Fatal("tabel rahasia terbaca langsung oleh pengguna baca")
	}
}
