package httpapi

import (
	"context"
	"database/sql"
	"testing"
)

func pg76Setup(t *testing.T, dbName string) (context.Context, *module, profile, *sql.DB) {
	t.Helper()
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg76", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	admin, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	for _, q := range []string{"CREATE DATABASE " + dbName, "REVOKE ALL ON DATABASE " + dbName + " FROM PUBLIC"} {
		if _, e = admin.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	inside, e := p.postgres(ctx, dbName)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { inside.Close() })
	for _, q := range []string{
		"CREATE SCHEMA app76",
		"CREATE TABLE app76.catatan76(v text)",
		"INSERT INTO app76.catatan76 VALUES('isi-76')",
		"CREATE SEQUENCE app76.urut76",
		"CREATE FUNCTION app76.tulis76() RETURNS void LANGUAGE sql AS $$ INSERT INTO app76.catatan76 VALUES('dari-fungsi') $$",
		"REVOKE ALL ON FUNCTION app76.tulis76() FROM PUBLIC",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	return ctx, m, p, inside
}

func pg76User(t *testing.T, ctx context.Context, p profile, dbName, user string) *sql.DB {
	t.Helper()
	userProfile := p
	userProfile.Manager.Username = user
	userProfile.Manager.Password = "password-awal-76"
	db, e := userProfile.postgres(ctx, dbName)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func pg76AssertReadOnly(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca PG", value)
	}
	for _, q := range []string{
		"INSERT INTO app76.catatan76 VALUES('tulis')",
		"UPDATE app76.catatan76 SET v='ubah'",
		"SELECT nextval('app76.urut76')",
		"SELECT setval('app76.urut76',99)",
		"SELECT app76.tulis76()",
	} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis parsial lolos sesudah PATCH hak baca PG:", q)
		}
	}
}

func TestPGReadPatchCleansPartialWrite76(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db76")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user76", Password: "password-awal-76", TargetID: "hl_db76", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user76",
		"GRANT SELECT, INSERT ON app76.catatan76 TO hl_user76",
		"GRANT UPDATE (v) ON app76.catatan76 TO hl_user76",
		"GRANT USAGE, UPDATE ON SEQUENCE app76.urut76 TO hl_user76",
		"GRANT EXECUTE ON FUNCTION app76.tulis76() TO hl_user76",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user76/grants/hl_db76", "hl_user76", "hl_db76", dbInput{Rights: []string{"CONNECT"}}, 200)
	db := pg76User(t, ctx, p, "hl_db76", "hl_user76")
	pg76AssertReadOnly(t, ctx, db)
	if _, e := inside.ExecContext(ctx, "GRANT INSERT ON app76.catatan76 TO hl_user76"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user76/grants/hl_db76", "hl_user76", "hl_db76", dbInput{Rights: []string{"TEMPORARY"}}, 200)
	pg76AssertReadOnly(t, ctx, db)
	if _, e := db.ExecContext(ctx, "CREATE TEMP TABLE sementara76(v int)"); e != nil {
		t.Fatal("TEMPORARY sesudah PATCH", e)
	}
	if _, e := inside.ExecContext(ctx, "GRANT INSERT ON app76.catatan76 TO hl_user76"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user76/grants/hl_db76", "hl_user76", "hl_db76", dbInput{Rights: []string{"TEMPORARY"}}, 200)
	pg76AssertReadOnly(t, ctx, db)
	var count int
	if inside.QueryRowContext(ctx, "SELECT COUNT(*) FROM app76.catatan76").Scan(&count) != nil || count != 1 {
		t.Fatal("isi berubah sesudah PATCH hak baca PG", count)
	}
}

func TestPGPublicWriteBlocksReadPatch76(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db76b")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user76", Password: "password-awal-76", TargetID: "hl_db76b", Rights: []string{"CREATE"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user76",
		"GRANT SELECT ON app76.catatan76 TO hl_user76",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	patch := func(want int) {
		t.Helper()
		pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user76/grants/hl_db76b", "hl_user76", "hl_db76b", dbInput{Rights: []string{"CONNECT"}}, want)
	}
	for _, pair := range [][2]string{
		{"GRANT INSERT (v) ON app76.catatan76 TO PUBLIC", "REVOKE INSERT (v) ON app76.catatan76 FROM PUBLIC"},
		{"GRANT USAGE ON SEQUENCE app76.urut76 TO PUBLIC", "REVOKE USAGE ON SEQUENCE app76.urut76 FROM PUBLIC"},
		{"GRANT EXECUTE ON FUNCTION app76.tulis76() TO PUBLIC", "REVOKE EXECUTE ON FUNCTION app76.tulis76() FROM PUBLIC"},
	} {
		if _, e := inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		patch(409)
		var canCreate bool
		if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user76','hl_db76b','CREATE')").Scan(&canCreate) != nil || !canCreate {
			t.Fatal("hak lama berubah padahal PATCH ditolak PUBLIC:", pair[0])
		}
		if _, e := inside.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	if _, e := inside.ExecContext(ctx, "CREATE FUNCTION app76.tulis76b() RETURNS void LANGUAGE sql AS $$ INSERT INTO app76.catatan76 VALUES('dari-fungsi-bawaan') $$"); e != nil {
		t.Fatal(e)
	}
	patch(409)
	if _, e := inside.ExecContext(ctx, "REVOKE EXECUTE ON FUNCTION app76.tulis76b() FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	patch(200)
	var canCreate bool
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user76','hl_db76b','CREATE')").Scan(&canCreate) != nil || canCreate {
		t.Fatal("CREATE masih ada sesudah PATCH hak baca PG")
	}
	db := pg76User(t, ctx, p, "hl_db76b", "hl_user76")
	pg76AssertReadOnly(t, ctx, db)
	if _, e := db.ExecContext(ctx, "SELECT app76.tulis76b()"); e == nil {
		t.Fatal("fungsi PUBLIC bawaan lolos sesudah PATCH hak baca PG")
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg76/users/hl_user76/grants/hl_db76b", "hl_user76", "hl_db76b", dbInput{ConfirmName: "hl_user76"}, 204)
	for _, q := range []string{
		"GRANT INSERT ON app76.catatan76 TO hl_user76",
		"GRANT EXECUTE ON FUNCTION app76.tulis76() TO PUBLIC",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users/hl_user76/grants", "hl_user76", "", dbInput{TargetID: "hl_db76b", Rights: []string{"CONNECT"}}, 409)
	if _, e := inside.ExecContext(ctx, "REVOKE EXECUTE ON FUNCTION app76.tulis76() FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users/hl_user76/grants", "hl_user76", "", dbInput{TargetID: "hl_db76b", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user76",
		"GRANT SELECT ON app76.catatan76 TO hl_user76",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	db.Close()
	db = pg76User(t, ctx, p, "hl_db76b", "hl_user76")
	pg76AssertReadOnly(t, ctx, db)
	if _, e := inside.ExecContext(ctx, "GRANT INSERT (v) ON app76.catatan76 TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user76c", Password: "password-awal-76", TargetID: "hl_db76b", Rights: []string{"CONNECT"}}, 409)
	var exists bool
	if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user76c')").Scan(&exists) != nil || exists {
		t.Fatal("user baca tercipta padahal PUBLIC bisa menulis")
	}
	if _, e := inside.ExecContext(ctx, "REVOKE INSERT (v) ON app76.catatan76 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	var count int
	if inside.QueryRowContext(ctx, "SELECT COUNT(*) FROM app76.catatan76").Scan(&count) != nil || count != 1 {
		t.Fatal("isi berubah sesudah PATCH hak baca PG", count)
	}
}
