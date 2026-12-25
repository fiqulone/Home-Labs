package httpapi

import "testing"

func TestPGCreateExistingUserNoStrip78(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db78")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user78", Password: "password-awal-78", TargetID: "hl_db78", Rights: []string{"CONNECT"}}, 200)
	for _, q := range []string{
		"GRANT USAGE, CREATE ON SCHEMA app76 TO hl_user78",
		"GRANT SELECT, INSERT ON app76.catatan76 TO hl_user78",
		"GRANT USAGE, UPDATE ON SEQUENCE app76.urut76 TO hl_user78",
		"GRANT EXECUTE ON FUNCTION app76.tulis76() TO hl_user78",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	assertWrite := func(stage string) {
		t.Helper()
		var insert, create, execute bool
		if inside.QueryRowContext(ctx, "SELECT has_table_privilege('hl_user78','app76.catatan76','INSERT'), has_schema_privilege('hl_user78','app76','CREATE'), has_function_privilege('hl_user78','app76.tulis76()','EXECUTE')").Scan(&insert, &create, &execute) != nil || !insert || !create || !execute {
			t.Fatal("hak tulis pengguna lama terlucuti oleh POST buat pengguna yang ditolak:", stage, insert, create, execute)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user78", Password: "password-baru-78", TargetID: "hl_db78", Rights: []string{"CONNECT"}}, 409)
	assertWrite("nama sudah ada")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user78", Password: "pendek", TargetID: "hl_db78", Rights: []string{"CONNECT"}}, 422)
	assertWrite("kata sandi pendek")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baru78", Password: "pendek", TargetID: "hl_db78", Rights: []string{"CONNECT"}}, 422)
	var exists bool
	if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_baru78')").Scan(&exists) != nil || exists {
		t.Fatal("pengguna kata sandi pendek tercipta")
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baru78", Password: "password-awal-78", TargetID: "hl_db78", Rights: []string{"CONNECT"}}, 200)
}

func TestPGDowngradeOwnedObjects78(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db78b")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_owner78", Password: "password-awal-76", TargetID: "hl_db78b", Rights: []string{"CREATE"}}, 200)
	if _, e := inside.ExecContext(ctx, "GRANT USAGE, CREATE ON SCHEMA app76 TO hl_owner78"); e != nil {
		t.Fatal(e)
	}
	if _, e := inside.ExecContext(ctx, "GRANT SELECT ON app76.catatan76 TO hl_owner78"); e != nil {
		t.Fatal(e)
	}
	user := pg76User(t, ctx, p, "hl_db78b", "hl_owner78")
	for _, q := range []string{
		"CREATE EXTENSION pg_trgm WITH SCHEMA app76",
		"CREATE COLLATION app76.urut78 (locale='C')",
		"CREATE TEXT SEARCH CONFIGURATION app76.ts78 (COPY=pg_catalog.english)",
	} {
		if _, e := user.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	if _, e := inside.ExecContext(ctx, "REVOKE ALL ON FUNCTION app76.set_limit(real) FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_owner78/grants/hl_db78b", "hl_owner78", "hl_db78b", dbInput{Rights: []string{"CONNECT"}}, 409)
	var canCreate bool
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_owner78','hl_db78b','CREATE')").Scan(&canCreate) != nil || !canCreate {
		t.Fatal("hak lama berubah padahal PATCH ditolak objek milik pengguna")
	}
	for _, q := range []string{
		"DROP EXTENSION pg_trgm",
		"DROP COLLATION app76.urut78",
		"DROP TEXT SEARCH CONFIGURATION app76.ts78",
		"CREATE EXTENSION pg_trgm WITH SCHEMA app76",
		"REVOKE ALL ON FUNCTION app76.set_limit(real) FROM PUBLIC",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_owner78/grants/hl_db78b", "hl_owner78", "hl_db78b", dbInput{Rights: []string{"CONNECT"}}, 200)
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_owner78','hl_db78b','CREATE')").Scan(&canCreate) != nil || canCreate {
		t.Fatal("CREATE masih ada sesudah PATCH hak baca PG")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca PG", value)
	}
	if _, e := user.ExecContext(ctx, "DROP EXTENSION pg_trgm"); e == nil {
		t.Fatal("pengguna hak baca bisa menghapus extension milik pengelola")
	}
}

func TestPGParameterGrant78(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db78c")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_param78", Password: "password-awal-76", TargetID: "hl_db78c", Rights: []string{"CREATE"}}, 200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_param78",
		"GRANT SELECT ON app76.catatan76 TO hl_param78",
		"GRANT ALTER SYSTEM ON PARAMETER work_mem TO hl_param78",
		"GRANT SET ON PARAMETER log_statement TO hl_param78",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_param78/grants/hl_db78c", "hl_param78", "hl_db78c", dbInput{Rights: []string{"CONNECT"}}, 200)
	user := pg76User(t, ctx, p, "hl_db78c", "hl_param78")
	if _, e := user.ExecContext(ctx, "ALTER SYSTEM SET work_mem='8MB'"); e == nil {
		t.Fatal("ALTER SYSTEM lolos sesudah PATCH hak baca PG")
	}
	if _, e := user.ExecContext(ctx, "SET log_statement='all'"); e == nil {
		t.Fatal("SET parameter khusus lolos sesudah PATCH hak baca PG")
	}
	var value string
	if user.QueryRowContext(ctx, "SELECT v FROM app76.catatan76 LIMIT 1").Scan(&value) != nil || value != "isi-76" {
		t.Fatal("baca sesudah PATCH hak baca PG", value)
	}
	if _, e := inside.ExecContext(ctx, "GRANT ALTER SYSTEM ON PARAMETER work_mem TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baca78", Password: "password-awal-78", TargetID: "hl_db78c", Rights: []string{"CONNECT"}}, 409)
	var exists bool
	if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_baca78')").Scan(&exists) != nil || exists {
		t.Fatal("pengguna baca tercipta padahal PUBLIC bisa ALTER SYSTEM")
	}
	if _, e := inside.ExecContext(ctx, "REVOKE ALTER SYSTEM ON PARAMETER work_mem FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_baca78", Password: "password-awal-78", TargetID: "hl_db78c", Rights: []string{"CONNECT"}}, 200)
}
