package httpapi

import (
	"context"
	"go.mongodb.org/mongo-driver/v2/bson"
	"net/http"
	"os"
)

func (m *module) catalogFile(p profile, n string) string {
	return m.dir + "/catalog-" + fingerprint([]string{p.ID, p.addr(), p.Engine, p.Manager.Username, n})
}
func (m *module) unusedCatalog(ctx context.Context, p profile, c catalogs, n string) bool {
	if !managedName.MatchString(n) || !p.local() || !regular(m.catalogFile(p, n)) {
		return false
	}
	schedules, e := m.readSchedules()
	if e != nil {
		return false
	}
	for _, s := range schedules {
		if s.Name == "db:"+p.ID+":"+n {
			return false
		}
	}
	if c.sqlDB != nil {
		checks := []string{
			"SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA=?",
			"SELECT COUNT(*) FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA=?",
			"SELECT COUNT(*) FROM information_schema.EVENTS WHERE EVENT_SCHEMA=?",
			"SELECT COUNT(*) FROM information_schema.PROCESSLIST WHERE DB=?",
			"SELECT COUNT(*) FROM mysql.db WHERE ? LIKE Db",
			"SELECT COUNT(*) FROM mysql.tables_priv WHERE Db=?",
			"SELECT COUNT(*) FROM mysql.procs_priv WHERE Db=?",
		}
		for _, q := range checks {
			var count int
			if c.sqlDB.QueryRowContext(ctx, q, n).Scan(&count) != nil || count != 0 {
				return false
			}
		}
		return true
	}
	if c.mongoDB == nil {
		return false
	}
	db := c.mongoDB.Database(n)
	names, e := db.ListCollectionNames(ctx, bson.D{})
	if e != nil || len(names) != 1 || names[0] != "home_labs" {
		return false
	}
	count, e := db.Collection("home_labs").CountDocuments(ctx, bson.D{})
	if e != nil || count != 0 {
		return false
	}
	for _, name := range []string{"users", "roles"} {
		count, e = c.mongoDB.Database("admin").Collection("system."+name).CountDocuments(ctx, bson.M{"$or": bson.A{bson.M{"roles.db": n}, bson.M{"db": n}, bson.M{"privileges.resource.db": n}}})
		if e != nil || count != 0 {
			return false
		}
	}
	return true
}
func (m *module) removeEmpty(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, c catalogs, n string) {
	file := m.catalogFile(p, n)
	version := digest(file)
	if !m.confirm(w, r, n, version, version == "" || !m.unusedCatalog(ctx, p, c, n)) {
		return
	}
	if !m.unusedCatalog(ctx, p, c, n) || digest(file) != version {
		w.WriteHeader(409)
		return
	}
	var e error
	if c.sqlDB != nil {
		_, e = c.sqlDB.ExecContext(ctx, "DROP DATABASE "+n)
	} else {
		e = c.mongoDB.Database(n).Drop(ctx)
	}
	if e != nil {
		fail(w, 409, "Penghapusan ditolak server.")
		return
	}
	os.Remove(file)
	m.record("Database kosong dihapus", n)
	w.WriteHeader(204)
}
