package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"testing"
)

func pgCall65(t *testing.T, m *module, p profile, method, path, userID, grantID string, x dbInput, want int) {
	t.Helper()
	r := httptest.NewRequest(method, path, nil)
	r.SetPathValue("userId", userID)
	r.SetPathValue("grantId", grantID)
	w := httptest.NewRecorder()
	m.pg(context.Background(), w, r, p, x)
	if w.Code != want {
		t.Fatalf("%s %s %d != %d %s", method, path, w.Code, want, w.Body.String())
	}
}

func loCreate65(t *testing.T, db *sql.DB, data string) int64 {
	t.Helper()
	var oid int64
	if e := db.QueryRowContext(context.Background(), "SELECT lo_from_bytea(0,$1)::bigint", []byte(data)).Scan(&oid); e != nil {
		t.Fatal("buat large object", e)
	}
	return oid
}

func loRead65(db *sql.DB, oid int64) (string, error) {
	var value string
	e := db.QueryRowContext(context.Background(), "SELECT convert_from(lo_get($1),'UTF8')", oid).Scan(&value)
	return value, e
}

func loWrite65(db *sql.DB, oid int64, data string) error {
	_, e := db.ExecContext(context.Background(), "SELECT lo_put($1,0,$2)", oid, []byte(data))
	return e
}

func loResidue65(t *testing.T, db *sql.DB, user string) int {
	t.Helper()
	var residue int
	if e := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM pg_largeobject_metadata m, aclexplode(m.lomacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1)", user).Scan(&residue); e != nil {
		t.Fatal("residu large object", e)
	}
	return residue
}

func loPrivilege65(t *testing.T, db *sql.DB, user string, oid int64, privilege string) bool {
	t.Helper()
	var ok bool
	if e := db.QueryRowContext(context.Background(), fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM pg_largeobject_metadata m WHERE m.oid=%d::oid AND (m.lomowner=(SELECT oid FROM pg_roles WHERE rolname=$1) OR EXISTS(SELECT 1 FROM aclexplode(m.lomacl) a WHERE a.grantee=(SELECT oid FROM pg_roles WHERE rolname=$1) AND a.privilege_type=$2)))", oid), user, privilege).Scan(&ok); e != nil {
		t.Fatal("hak large object", e)
	}
	return ok
}

func TestPGLargeObject65(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg65", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	if _, e = manager.ExecContext(ctx, "CREATE DATABASE hl_db65"); e != nil {
		t.Fatal(e)
	}
	if _, e = manager.ExecContext(ctx, "REVOKE ALL ON DATABASE hl_db65 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	inside, e := p.postgres(ctx, "hl_db65")
	if e != nil {
		t.Fatal(e)
	}
	defer inside.Close()
	for _, q := range []string{
		"CREATE SCHEMA app65",
		"CREATE TABLE app65.catatan65(v text)",
		"INSERT INTO app65.catatan65 VALUES('isi-65')",
	} {
		if _, e = inside.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	lo1 := loCreate65(t, inside, "isi-lo-65")
	lo2 := loCreate65(t, inside, "baca-lo-65")
	pgCall65(t, m, p, "POST", "/_core/databases/pg65/users", "", "", dbInput{Username: "hl_user65", Password: "password-awal-65", TargetID: "hl_db65", Rights: []string{"CREATE"}}, 200)
	grantPartial := func() {
		t.Helper()
		for _, q := range []string{
			"GRANT USAGE ON SCHEMA app65 TO hl_user65",
			"GRANT SELECT ON app65.catatan65 TO hl_user65",
			fmt.Sprintf("GRANT SELECT,UPDATE ON LARGE OBJECT %d TO hl_user65 WITH GRANT OPTION", lo1),
			fmt.Sprintf("GRANT SELECT ON LARGE OBJECT %d TO hl_user65", lo2),
		} {
			if _, e = inside.ExecContext(ctx, q); e != nil {
				t.Fatal(q, e)
			}
		}
	}
	grantPartial()
	userProfile := p
	userProfile.Manager.Username = "hl_user65"
	userProfile.Manager.Password = "password-awal-65"
	userDB := func() *sql.DB {
		t.Helper()
		db, e := userProfile.postgres(ctx, "hl_db65")
		if e != nil {
			t.Fatal("koneksi pengguna", e)
		}
		return db
	}
	db := userDB()
	if value, e := loRead65(db, lo1); e != nil || value != "isi-lo-65" {
		t.Fatal("baca large object awal", value, e)
	}
	if e = loWrite65(db, lo1, "isi-lo-65"); e != nil {
		t.Fatal("tulis large object awal", e)
	}
	if value, e := loRead65(db, lo2); e != nil || value != "baca-lo-65" {
		t.Fatal("baca large object SELECT saja", value, e)
	}
	if e = loWrite65(db, lo2, "timpa-65"); e == nil {
		t.Fatal("tulis large object SELECT saja lolos")
	}
	db.Close()
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{Rights: []string{"CONNECT"}}, 200)
	if residue := loResidue65(t, inside, "hl_user65"); residue != 0 {
		t.Fatal("residu grant large object sesudah downgrade", residue)
	}
	for _, oid := range []int64{lo1, lo2} {
		if loPrivilege65(t, inside, "hl_user65", oid, "SELECT") || loPrivilege65(t, inside, "hl_user65", oid, "UPDATE") {
			t.Fatal("hak large object bangkit sesudah downgrade", oid)
		}
	}
	db = userDB()
	if _, e = loRead65(db, lo1); e == nil {
		t.Fatal("baca large object lolos sesudah downgrade")
	}
	if e = loWrite65(db, lo1, "timpa-65"); e == nil {
		t.Fatal("tulis large object lolos sesudah downgrade")
	}
	if _, e = loRead65(db, lo2); e == nil {
		t.Fatal("baca large object SELECT saja lolos sesudah downgrade")
	}
	var value string
	if db.QueryRowContext(ctx, "SELECT v FROM app65.catatan65").Scan(&value) != nil || value != "isi-65" {
		t.Fatal("grant tabel lama ikut hilang saat downgrade", value)
	}
	db.Close()
	if value, e := loRead65(inside, lo1); e != nil || value != "isi-lo-65" {
		t.Fatal("data large object berubah sesudah downgrade", value, e)
	}
	if value, e := loRead65(inside, lo2); e != nil || value != "baca-lo-65" {
		t.Fatal("data large object kedua berubah sesudah downgrade", value, e)
	}
	grantPartial()
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{ConfirmName: "hl_user65"}, 204)
	pgCall65(t, m, p, "POST", "/_core/databases/pg65/users/hl_user65/grants", "hl_user65", "", dbInput{TargetID: "hl_db65", Rights: []string{"CONNECT"}}, 200)
	if residue := loResidue65(t, inside, "hl_user65"); residue != 0 {
		t.Fatal("residu grant large object sesudah revoke penuh", residue)
	}
	db = userDB()
	if _, e = loRead65(db, lo1); e == nil {
		t.Fatal("grant large object bangkit sesudah CONNECT ulang")
	}
	if _, e = loRead65(db, lo2); e == nil {
		t.Fatal("grant SELECT large object bangkit sesudah CONNECT ulang")
	}
	db.Close()
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{Rights: []string{"CREATE"}}, 200)
	db = userDB()
	lo3 := loCreate65(t, db, "milik-user-65")
	db.Close()
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{Rights: []string{"CONNECT"}}, 409)
	var canCreate bool
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user65','hl_db65','CREATE')").Scan(&canCreate) != nil || !canCreate {
		t.Fatal("downgrade gagal tidak mempertahankan hak lama", canCreate)
	}
	db = userDB()
	if value, e := loRead65(db, lo3); e != nil || value != "milik-user-65" {
		t.Fatal("large object milik pengguna berubah sesudah downgrade gagal", value, e)
	}
	db.Close()
	if value, e := loRead65(inside, lo3); e != nil || value != "milik-user-65" {
		t.Fatal("data large object milik pengguna tidak utuh", value, e)
	}
	if _, e = inside.ExecContext(ctx, fmt.Sprintf("ALTER LARGE OBJECT %d OWNER TO manager62", lo3)); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{Rights: []string{"CONNECT"}}, 200)
	db = userDB()
	if _, e = loRead65(db, lo3); e == nil {
		t.Fatal("large object bekas milik pengguna lolos sesudah downgrade")
	}
	db.Close()
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{Rights: []string{"CREATE"}}, 200)
	db = userDB()
	lo4 := loCreate65(t, db, "milik-user-65b")
	db.Close()
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{ConfirmName: "hl_user65"}, 409)
	db = userDB()
	if value, e := loRead65(db, lo4); e != nil || value != "milik-user-65b" {
		t.Fatal("large object milik pengguna berubah sesudah revoke gagal", value, e)
	}
	db.Close()
	if _, e = inside.ExecContext(ctx, fmt.Sprintf("ALTER LARGE OBJECT %d OWNER TO manager62", lo4)); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg65/users/hl_user65/grants/hl_db65", "hl_user65", "hl_db65", dbInput{ConfirmName: "hl_user65"}, 204)
	pgCall65(t, m, p, "POST", "/_core/databases/pg65/users/hl_user65/grants", "hl_user65", "", dbInput{TargetID: "hl_db65", Rights: []string{"CONNECT"}}, 200)
	db = userDB()
	defer db.Close()
	for _, oid := range []int64{lo1, lo3, lo4} {
		if _, e = loRead65(db, oid); e == nil {
			t.Fatal("large object lolos sesudah revoke penuh dan CONNECT ulang", oid)
		}
	}
	if e = loWrite65(db, lo1, "timpa-65"); e == nil {
		t.Fatal("tulis large object lolos sesudah revoke penuh dan CONNECT ulang")
	}
	for oid, want := range map[int64]string{lo1: "isi-lo-65", lo2: "baca-lo-65", lo3: "milik-user-65", lo4: "milik-user-65b"} {
		if value, e := loRead65(inside, oid); e != nil || value != want {
			t.Fatal("data large object tidak utuh", oid, value, e)
		}
	}
}

func TestPGLargeObjectGrantor65(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg65b", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	manager, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer manager.Close()
	for _, q := range []string{
		"CREATE ROLE manager65 LOGIN CREATEROLE PASSWORD 'manager-pass-65'",
		"CREATE ROLE owner65 LOGIN PASSWORD 'owner-pass-65'",
		"CREATE DATABASE hl_db65b OWNER manager65",
		"REVOKE ALL ON DATABASE hl_db65b FROM PUBLIC",
		"GRANT CONNECT ON DATABASE hl_db65b TO owner65",
	} {
		if _, e = manager.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	limited := p
	limited.Manager.Username = "manager65"
	limited.Manager.Password = "manager-pass-65"
	pgCall65(t, m, limited, "POST", "/_core/databases/pg65b/users", "", "", dbInput{Username: "hl_user65b", Password: "password-awal-65", TargetID: "hl_db65b", Rights: []string{"CREATE"}}, 200)
	ownerProfile := p
	ownerProfile.Manager.Username = "owner65"
	ownerProfile.Manager.Password = "owner-pass-65"
	owner, e := ownerProfile.postgres(ctx, "hl_db65b")
	if e != nil {
		t.Fatal(e)
	}
	defer owner.Close()
	lo := loCreate65(t, owner, "grantor-lo-65")
	if _, e = owner.ExecContext(ctx, fmt.Sprintf("GRANT SELECT,UPDATE ON LARGE OBJECT %d TO hl_user65b", lo)); e != nil {
		t.Fatal(e)
	}
	userProfile := p
	userProfile.Manager.Username = "hl_user65b"
	userProfile.Manager.Password = "password-awal-65"
	db, e := userProfile.postgres(ctx, "hl_db65b")
	if e != nil {
		t.Fatal(e)
	}
	if value, e := loRead65(db, lo); e != nil || value != "grantor-lo-65" {
		t.Fatal("baca large object grantor lain awal", value, e)
	}
	db.Close()
	pgCall65(t, m, limited, "PATCH", "/_core/databases/pg65b/users/hl_user65b/grants/hl_db65b", "hl_user65b", "hl_db65b", dbInput{Rights: []string{"CONNECT"}}, 409)
	var canCreate bool
	if owner.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user65b','hl_db65b','CREATE')").Scan(&canCreate) != nil || !canCreate {
		t.Fatal("downgrade gagal tidak mempertahankan hak lama", canCreate)
	}
	db, e = userProfile.postgres(ctx, "hl_db65b")
	if e != nil {
		t.Fatal(e)
	}
	if value, e := loRead65(db, lo); e != nil || value != "grantor-lo-65" {
		t.Fatal("large object berubah sesudah downgrade gagal", value, e)
	}
	db.Close()
	if _, e = owner.ExecContext(ctx, fmt.Sprintf("REVOKE SELECT,UPDATE ON LARGE OBJECT %d FROM hl_user65b", lo)); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, limited, "PATCH", "/_core/databases/pg65b/users/hl_user65b/grants/hl_db65b", "hl_user65b", "hl_db65b", dbInput{Rights: []string{"CONNECT"}}, 200)
	db, e = userProfile.postgres(ctx, "hl_db65b")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = loRead65(db, lo); e == nil {
		t.Fatal("large object grantor lain lolos sesudah downgrade ulang")
	}
	if e = loWrite65(db, lo, "timpa-65"); e == nil {
		t.Fatal("tulis large object grantor lain lolos sesudah downgrade ulang")
	}
	if residue := loResidue65(t, owner, "hl_user65b"); residue != 0 {
		t.Fatal("residu grant large object grantor lain", residue)
	}
	if value, e := loRead65(owner, lo); e != nil || value != "grantor-lo-65" {
		t.Fatal("data large object grantor lain tidak utuh", value, e)
	}
}
