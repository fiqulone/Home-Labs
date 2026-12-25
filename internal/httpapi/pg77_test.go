package httpapi

import "testing"

func TestPGDefaultPublicWriteBlocksRead77(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db77")
	create := func(want int) {
		t.Helper()
		pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user77", Password: "password-awal-77", TargetID: "hl_db77", Rights: []string{"CONNECT"}}, want)
	}
	for _, pair := range [][2]string{
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT INSERT ON TABLES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE INSERT ON TABLES FROM PUBLIC"},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 GRANT UPDATE ON TABLES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 REVOKE UPDATE ON TABLES FROM PUBLIC"},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT USAGE ON SEQUENCES TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE USAGE ON SEQUENCES FROM PUBLIC"},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE manager62 GRANT CREATE ON SCHEMAS TO PUBLIC", "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 REVOKE CREATE ON SCHEMAS FROM PUBLIC"},
	} {
		if _, e := inside.ExecContext(ctx, pair[0]); e != nil {
			t.Fatal(pair[0], e)
		}
		create(409)
		var exists bool
		if inside.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname='hl_user77')").Scan(&exists) != nil || exists {
			t.Fatal("user baca tercipta padahal default privilege PUBLIC bisa menulis:", pair[0])
		}
		if _, e := inside.ExecContext(ctx, pair[1]); e != nil {
			t.Fatal(pair[1], e)
		}
	}
	create(200)
	for _, q := range []string{
		"GRANT USAGE ON SCHEMA app76 TO hl_user77",
		"GRANT SELECT ON app76.catatan76 TO hl_user77",
		"CREATE TABLE app76.baru77(v text)",
		"INSERT INTO app76.baru77 VALUES('isi-77')",
		"GRANT SELECT ON app76.baru77 TO hl_user77",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	userProfile := p
	userProfile.Manager.Username = "hl_user77"
	userProfile.Manager.Password = "password-awal-77"
	db, e := userProfile.postgres(ctx, "hl_db77")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM app76.baru77").Scan(&value) != nil || value != "isi-77" {
		t.Fatal("baca tabel baru sesudah hak baca PG", value)
	}
	if _, e := db.ExecContext(ctx, "INSERT INTO app76.baru77 VALUES('tulis')"); e == nil {
		t.Fatal("tulis tabel baru lolos sesudah hak baca PG")
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user77/grants/hl_db77", "hl_user77", "hl_db77", dbInput{Rights: []string{"CREATE"}}, 200)
	if _, e := inside.ExecContext(ctx, "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 GRANT INSERT ON TABLES TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user77/grants/hl_db77", "hl_user77", "hl_db77", dbInput{Rights: []string{"CONNECT"}}, 409)
	var canCreate bool
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user77','hl_db77','CREATE')").Scan(&canCreate) != nil || !canCreate {
		t.Fatal("hak lama berubah padahal PATCH ditolak default privilege PUBLIC")
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg76/users/hl_user77/grants/hl_db77", "hl_user77", "hl_db77", dbInput{ConfirmName: "hl_user77"}, 409)
	if _, e := inside.ExecContext(ctx, "ALTER DEFAULT PRIVILEGES FOR ROLE manager62 IN SCHEMA app76 REVOKE INSERT ON TABLES FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg76/users/hl_user77/grants/hl_db77", "hl_user77", "hl_db77", dbInput{Rights: []string{"CONNECT"}}, 200)
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user77','hl_db77','CREATE')").Scan(&canCreate) != nil || canCreate {
		t.Fatal("CREATE masih ada sesudah PATCH hak baca PG")
	}
	var count int
	if inside.QueryRowContext(ctx, "SELECT COUNT(*) FROM app76.baru77").Scan(&count) != nil || count != 1 {
		t.Fatal("isi berubah sesudah PATCH hak baca PG", count)
	}
}
