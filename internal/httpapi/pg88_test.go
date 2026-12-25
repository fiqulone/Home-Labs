package httpapi

import "testing"

func TestPGPostGrantReadRevokesDatabaseWrite88(t *testing.T) {
	ctx, m, p, inside := pg76Setup(t, "hl_db88")
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users", "", "", dbInput{Username: "hl_user88", Password: "password-awal-76", TargetID: "hl_db88", Rights: []string{"CREATE"}}, 200)
	for _, q := range []string{
		"GRANT TEMPORARY ON DATABASE hl_db88 TO hl_user88",
		"GRANT CREATE ON DATABASE hl_db88 TO hl_user88 WITH GRANT OPTION",
		"GRANT USAGE ON SCHEMA app76 TO hl_user88",
		"GRANT SELECT, INSERT ON app76.catatan76 TO hl_user88",
	} {
		if _, e := inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users/hl_user88/grants", "hl_user88", "", dbInput{TargetID: "hl_db88", Rights: []string{"CONNECT"}}, 200)
	assertRights := func(connect, temporary, create bool) {
		t.Helper()
		for _, item := range []struct {
			name string
			want bool
		}{{"CONNECT", connect}, {"TEMPORARY", temporary}, {"CREATE", create}} {
			var got bool
			if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user88','hl_db88',$1)", item.name).Scan(&got) != nil || got != item.want {
				t.Fatalf("hak database %s=%v, ingin %v sesudah POST grants", item.name, got, item.want)
			}
		}
		var grantable int
		if inside.QueryRowContext(ctx, "SELECT COUNT(*) FROM pg_database d, aclexplode(d.datacl) a WHERE d.datname='hl_db88' AND a.grantee=(SELECT oid FROM pg_roles WHERE rolname='hl_user88') AND a.is_grantable").Scan(&grantable) != nil || grantable != 0 {
			t.Fatal("grant option database tersisa sesudah POST grants", grantable)
		}
	}
	assertRights(true, false, false)
	db := pg76User(t, ctx, p, "hl_db88", "hl_user88")
	pg76AssertReadOnly(t, ctx, db)
	for _, q := range []string{"CREATE SCHEMA baru88", "CREATE TEMP TABLE sementara88(v int)"} {
		if _, e := db.ExecContext(ctx, q); e == nil {
			t.Fatal("tulis database lolos sesudah POST grants hak baca:", q)
		}
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users/hl_user88/grants", "hl_user88", "", dbInput{TargetID: "hl_db88", Rights: []string{"CREATE"}}, 200)
	assertRights(true, false, true)
	pgCall65(t, m, p, "POST", "/_core/databases/pg76/users/hl_user88/grants", "hl_user88", "", dbInput{TargetID: "hl_db88", Rights: []string{"TEMPORARY"}}, 200)
	assertRights(true, true, false)
	if _, e := db.ExecContext(ctx, "CREATE TEMP TABLE sementara88(v int)"); e != nil {
		t.Fatal("TEMPORARY sesudah POST grants", e)
	}
	if _, e := db.ExecContext(ctx, "CREATE SCHEMA baru88"); e == nil {
		t.Fatal("CREATE SCHEMA lolos sesudah POST grants TEMPORARY")
	}
}
