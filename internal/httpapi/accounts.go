package httpapi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type mongoRole struct {
	Role string `bson:"role"`
	DB   string `bson:"db"`
}
type mongoUser struct {
	User   string      `bson:"user"`
	Roles  []mongoRole `bson:"roles"`
	Custom bson.M      `bson:"customData"`
}

var errSQLShadow = errors.New("akun host lain")

var sqlPassword = regexp.MustCompile("^[a-zA-Z0-9!@#$%^&*+=._?-]{12,128}$")

func (m *module) accounts(ctx context.Context, w http.ResponseWriter, r *http.Request, p profile, x dbInput, c catalogs) {
	user := r.PathValue("userId")
	create := user == "" && r.Method == "POST"
	reset := strings.HasSuffix(r.URL.Path, "/password-reset")
	revoke := r.Method == "DELETE"
	if create {
		user = x.Username
	}
	target := r.PathValue("grantId")
	if target == "" {
		target = x.TargetID
	}
	if r.Method != "GET" {
		if !managedName.MatchString(user) || user == p.Manager.Username || (!reset && !managedName.MatchString(target)) {
			w.WriteHeader(422)
			return
		}
		if (reset || revoke) && x.ConfirmName != user && r.Header.Get("X-Confirm-Name") != user {
			w.WriteHeader(403)
			return
		}
		if reset {
			x.Password = x.NewPassword
		}
		if (reset || create) && (len(x.Password) < 12 || len(x.Password) > 128 || strings.ContainsRune(x.Password, 0)) {
			w.WriteHeader(422)
			return
		}
		if !reset && !revoke {
			if len(x.Rights) != 1 || (x.Rights[0] != "read" && x.Rights[0] != "readWrite") {
				w.WriteHeader(422)
				return
			}
			names, e := c.list()
			found := false
			for _, n := range names {
				if n == target {
					found = true
				}
			}
			if e != nil || !found {
				w.WriteHeader(404)
				return
			}
		}
	}
	list := []obj{}
	var e error
	if c.mongoDB != nil {
		db := c.mongoDB.Database("admin")
		var result struct {
			Users []mongoUser `bson:"users"`
		}
		if db.RunCommand(ctx, bson.D{{Key: "usersInfo", Value: 1}}).Decode(&result) != nil {
			w.WriteHeader(502)
			return
		}
		var roles []mongoRole
		var custom bson.M
		found := false
		for _, u := range result.Users {
			if !managedName.MatchString(u.User) || u.User == p.Manager.Username || u.Custom["profile"] != p.ID {
				continue
			}
			safe := true
			for _, v := range u.Roles {
				if !managedName.MatchString(v.DB) || (v.Role != "read" && v.Role != "readWrite") {
					safe = false
				}
			}
			if !safe {
				continue
			}
			list = append(list, obj{"name": u.User, "id": u.User, "roles": u.Roles})
			if u.User == user {
				found = true
				roles = u.Roles
				custom = u.Custom
			}
		}
		if r.Method == "GET" {
			send(w, list)
			return
		}
		if found == create {
			w.WriteHeader(409)
			return
		}
		shadow, e := db.Collection("system.users").CountDocuments(ctx, bson.M{"user": user, "db": bson.M{"$ne": "admin"}})
		if e != nil {
			w.WriteHeader(502)
			return
		}
		if shadow > 0 {
			fail(w, 409, "Akun dengan nama sama di database autentikasi lain menghalangi perubahan. Hapus akun bayangan itu dulu.")
			return
		}
		if reset {
			if roles == nil {
				roles = []mongoRole{}
			}
			if e = db.RunCommand(ctx, bson.D{{Key: "dropUser", Value: user}}).Err(); e == nil {
				e = db.RunCommand(ctx, bson.D{{Key: "createUser", Value: user}, {Key: "pwd", Value: x.Password}, {Key: "roles", Value: roles}, {Key: "customData", Value: custom}}).Err()
			}
		} else {
			cmd := bson.D{{Key: "updateUser", Value: user}}
			if create {
				cmd = bson.D{{Key: "createUser", Value: user}, {Key: "customData", Value: bson.M{"profile": p.ID}}, {Key: "pwd", Value: x.Password}}
			}
			next := []mongoRole{}
			exists := false
			for _, v := range roles {
				if v.DB == target {
					exists = true
				} else {
					next = append(next, v)
				}
			}
			if exists != (r.Method == "PATCH" || revoke) {
				w.WriteHeader(409)
				return
			}
			if !revoke {
				next = append(next, mongoRole{x.Rights[0], target})
			}
			if revoke && len(next) == 0 {
				e = recreateMongoUser(ctx, db, user, next)
			} else {
				cmd = append(cmd, bson.E{Key: "roles", Value: next})
				e = db.RunCommand(ctx, cmd).Err()
			}
		}
	} else {
		if p.Host != "127.0.0.1" {
			fail(w, 422, "Akun SQL hanya untuk profil 127.0.0.1.")
			return
		}
		if r.Method == "GET" {
			permissions, err := sqlPermissions(ctx, c.sqlDB)
			if err != nil {
				fail(w, 502, "Tidak bisa membaca izin database.")
				return
			}
			rows, err := c.sqlDB.QueryContext(ctx, "SELECT User FROM mysql.user WHERE Host='127.0.0.1' ORDER BY User")
			if err != nil {
				w.WriteHeader(502)
				return
			}
			defer rows.Close()
			for rows.Next() {
				var n string
				if rows.Scan(&n) == nil && managedName.MatchString(n) && n != p.Manager.Username && regular(m.dir+"/sql-"+p.ID+"-"+n) {
					list = append(list, obj{"name": n, "id": n, "host": "127.0.0.1", "roles": permissions[n]})
				}
			}
			if rows.Err() != nil {
				w.WriteHeader(502)
				return
			}
			send(w, list)
			return
		}
		e = m.sqlAccount(ctx, c.sqlDB, p, x, user, target, create, reset, revoke, r.Method == "PATCH")
	}
	if e != nil {
		if errors.Is(e, errSQLShadow) {
			fail(w, 409, "Akun dengan nama sama di host lain menghalangi perubahan. Hapus akun host lain itu dulu.")
			return
		}
		fail(w, 409, "Perubahan akun ditolak. Periksa hak pengelola dan izin saat ini.")
		return
	}
	if revoke || reset {
		w.WriteHeader(204)
		return
	}
	send(w, obj{"userId": user, "grantId": target})
}
func recreateMongoUser(ctx context.Context, db *mongo.Database, user string, roles []mongoRole) error {
	var raw bson.M
	if e := db.Collection("system.users").FindOne(ctx, bson.M{"user": user, "db": "admin"}).Decode(&raw); e != nil {
		return e
	}
	credentials, ok := raw["credentials"].(bson.D)
	if !ok || len(credentials) == 0 || raw["customData"] == nil {
		return os.ErrInvalid
	}
	id := make([]byte, 16)
	if _, e := rand.Read(id); e != nil {
		return e
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	raw["_id"] = "admin." + user
	raw["userId"] = bson.Binary{Subtype: 4, Data: id}
	raw["roles"] = roles
	if e := db.RunCommand(ctx, bson.D{{Key: "dropUser", Value: user}}).Err(); e != nil {
		return e
	}
	_, e := db.Collection("system.users").InsertOne(ctx, raw)
	return e
}
func (m *module) sqlAccount(ctx context.Context, db *sql.DB, p profile, x dbInput, user, target string, create, reset, revoke, patch bool) error {
	file := m.dir + "/sql-" + p.ID + "-" + user
	if len(user) > 32 || (create || reset) && !sqlPassword.MatchString(x.Password) || !create && !regular(file) {
		return os.ErrInvalid
	}
	role := quoteSQLAccount(user, "127.0.0.1")
	run := func(q string) error { _, e := db.ExecContext(ctx, q); return e }
	hosts, e := sqlHosts(ctx, db, user)
	if e != nil {
		return e
	}
	if create && len(hosts) > 0 {
		return errSQLShadow
	}
	if reset {
		if len(hosts) != 1 || hosts[0] != "127.0.0.1" {
			return errSQLShadow
		}
		if e := run("ALTER USER " + role + " IDENTIFIED BY '" + x.Password + "'"); e != nil {
			return e
		}
		return killSQLSessions(ctx, db, user, "")
	}
	pattern := strings.ReplaceAll(target, "_", "\\_")
	if p.Engine == "mysql" {
		var partial int
		if db.QueryRowContext(ctx, "SELECT @@global.partial_revokes").Scan(&partial) != nil {
			return os.ErrInvalid
		}
		if partial == 1 {
			pattern = target
		}
	}
	scope := " ON " + quoteSQLName(pattern) + ".* "
	type dbGrant struct {
		db          string
		write       []string
		grantOption bool
	}
	granted := func(host string) ([]dbGrant, error) {
		rows, e := db.QueryContext(ctx, "SELECT * FROM mysql.db WHERE User=? AND Host=? AND Db IN (?,?)", user, host, pattern, target)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		scanned, e := scanSQLRows(rows)
		if e != nil {
			return nil, e
		}
		grants := []dbGrant{}
		for _, row := range scanned {
			grant := dbGrant{db: row["Db"], grantOption: row["Grant_priv"] == "Y"}
			for _, name := range sqlGrantNames(row) {
				if name != "SELECT" && name != "SHOW VIEW" && name != "GRANT OPTION" {
					grant.write = append(grant.write, name)
				}
			}
			grants = append(grants, grant)
		}
		return grants, nil
	}
	if create {
		if e := run("CREATE USER " + role + " IDENTIFIED BY '" + x.Password + "'"); e != nil {
			return e
		}
		if atomicWrite(file, obj{"username": user}) != nil {
			run("DROP USER " + role)
			return os.ErrInvalid
		}
	}
	rights := "SELECT"
	if len(x.Rights) == 1 && x.Rights[0] == "readWrite" {
		rights += ",INSERT,UPDATE,DELETE"
	}
	downgrade := (patch || !create) && rights == "SELECT"
	if revoke || downgrade {
		for _, host := range hosts {
			if e := sqlGlobalExcess(ctx, db, user, host); e != nil {
				return e
			}
			if e := sqlWildcardExcess(ctx, db, user, host, target, pattern, revoke); e != nil {
				return e
			}
		}
	}
	if revoke {
		for _, host := range hosts {
			if e := revokePartialSQL(ctx, db, user, host, target, false); e != nil {
				return e
			}
			grants, e := granted(host)
			if e != nil {
				return e
			}
			for _, grant := range grants {
				if e = run("REVOKE ALL PRIVILEGES ON " + quoteSQLName(grant.db) + ".* FROM " + quoteSQLAccount(user, host)); e != nil {
					return e
				}
				if grant.grantOption {
					if e = run("REVOKE GRANT OPTION ON " + quoteSQLName(grant.db) + ".* FROM " + quoteSQLAccount(user, host)); e != nil {
						return e
					}
				}
			}
		}
		return killSQLSessions(ctx, db, user, target)
	}
	if downgrade {
		for _, host := range hosts {
			if e := revokePartialSQL(ctx, db, user, host, target, true); e != nil {
				return e
			}
			grants, e := granted(host)
			if e != nil {
				return e
			}
			for _, grant := range grants {
				if len(grant.write) > 0 {
					if e = run("REVOKE " + strings.Join(grant.write, ",") + " ON " + quoteSQLName(grant.db) + ".* FROM " + quoteSQLAccount(user, host)); e != nil {
						return e
					}
				}
				if grant.grantOption {
					if e = run("REVOKE GRANT OPTION ON " + quoteSQLName(grant.db) + ".* FROM " + quoteSQLAccount(user, host)); e != nil {
						return e
					}
				}
			}
		}
	}
	e = run("GRANT " + rights + scope + "TO " + role)
	if e != nil && create && run("DROP USER "+role) == nil {
		os.Remove(file)
	}
	if e == nil && downgrade {
		e = killSQLSessions(ctx, db, user, target)
	}
	return e
}

func quoteSQLName(n string) string {
	return "`" + strings.ReplaceAll(n, "`", "``") + "`"
}

func quoteSQLAccount(user, host string) string {
	quote := func(v string) string {
		return "'" + strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), "'", `\'`) + "'"
	}
	return quote(user) + "@" + quote(host)
}
func sqlHosts(ctx context.Context, db *sql.DB, user string) ([]string, error) {
	rows, e := db.QueryContext(ctx, "SELECT Host FROM mysql.user WHERE User=? ORDER BY Host", user)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	hosts := []string{}
	for rows.Next() {
		var host string
		if rows.Scan(&host) != nil {
			return nil, os.ErrInvalid
		}
		hosts = append(hosts, host)
	}
	return hosts, rows.Err()
}
func sqlGlobalExcess(ctx context.Context, db *sql.DB, user, host string) error {
	rows, e := db.QueryContext(ctx, "SELECT * FROM mysql.user WHERE User=? AND Host=?", user, host)
	if e != nil {
		return e
	}
	defer rows.Close()
	scanned, e := scanSQLRows(rows)
	if e != nil {
		return e
	}
	rows.Close()
	if len(scanned) != 1 {
		return os.ErrInvalid
	}
	for column, value := range scanned[0] {
		if strings.HasSuffix(column, "_priv") && value == "Y" {
			return os.ErrPermission
		}
	}
	var count int
	e = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.role_edges WHERE TO_USER=? AND TO_HOST=?", user, host).Scan(&count)
	if e != nil {
		e = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.roles_mapping WHERE User=? AND Host=?", user, host).Scan(&count)
	}
	if e != nil {
		return e
	}
	if count > 0 {
		return os.ErrPermission
	}
	if exists, e := sqlTableExists(ctx, db, "proxies_priv"); e != nil {
		return e
	} else if exists {
		if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.proxies_priv WHERE User=? AND Host=?", user, host).Scan(&count) != nil {
			return os.ErrInvalid
		}
		if count > 0 {
			return os.ErrPermission
		}
	}
	if exists, e := sqlTableExists(ctx, db, "global_priv"); e != nil {
		return e
	} else if exists {
		rows, e := db.QueryContext(ctx, "SELECT Priv FROM mysql.global_priv WHERE User=? AND Host=?", user, host)
		if e != nil {
			return e
		}
		for rows.Next() {
			var raw string
			if rows.Scan(&raw) != nil {
				rows.Close()
				return os.ErrInvalid
			}
			var priv struct {
				Access uint64 `json:"access"`
			}
			if json.Unmarshal([]byte(raw), &priv) != nil {
				rows.Close()
				return os.ErrInvalid
			}
			if priv.Access != 0 {
				rows.Close()
				return os.ErrPermission
			}
		}
		if e = rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()
	}
	var dynamic int
	if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA='mysql' AND TABLE_NAME='global_grants'").Scan(&dynamic) != nil {
		return os.ErrInvalid
	}
	if dynamic > 0 {
		if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM mysql.global_grants WHERE USER=? AND HOST=?", user, host).Scan(&count) != nil {
			return os.ErrInvalid
		}
		if count > 0 {
			return os.ErrPermission
		}
	}
	return nil
}
func sqlTableExists(ctx context.Context, db *sql.DB, name string) (bool, error) {
	var count int
	if db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA='mysql' AND TABLE_NAME=?", name).Scan(&count) != nil {
		return false, os.ErrInvalid
	}
	return count > 0, nil
}
func sqlWildcardExcess(ctx context.Context, db *sql.DB, user, host, target, pattern string, full bool) error {
	rows, e := db.QueryContext(ctx, "SELECT * FROM mysql.db WHERE User=? AND Host=? AND ? LIKE Db AND Db NOT IN (?,?)", user, host, target, pattern, target)
	if e != nil {
		return e
	}
	scanned, e := scanSQLRows(rows)
	rows.Close()
	if e != nil {
		return e
	}
	for _, row := range scanned {
		for _, name := range sqlGrantNames(row) {
			if full || name != "SELECT" && name != "SHOW VIEW" {
				return os.ErrPermission
			}
		}
	}
	for _, item := range []struct{ table, column string }{
		{"mysql.tables_priv", "Table_priv"},
		{"mysql.columns_priv", "Column_priv"},
		{"mysql.procs_priv", "Proc_priv"},
	} {
		rows, e = db.QueryContext(ctx, "SELECT "+item.column+" FROM "+item.table+" WHERE User=? AND Host=? AND Db<>? AND ? LIKE Db", user, host, target, target)
		if e != nil {
			return e
		}
		for rows.Next() {
			var privs string
			if rows.Scan(&privs) != nil {
				rows.Close()
				return os.ErrInvalid
			}
			for _, priv := range strings.Split(privs, ",") {
				if priv != "" && (full || priv != "Select" && priv != "Show view") {
					rows.Close()
					return os.ErrPermission
				}
			}
		}
		if e = rows.Err(); e != nil {
			rows.Close()
			return e
		}
		rows.Close()
	}
	return nil
}
func revokePartialSQL(ctx context.Context, db *sql.DB, user, host, target string, writeOnly bool) error {
	role := quoteSQLAccount(user, host)
	run := func(q string) error { _, e := db.ExecContext(ctx, q); return e }
	write := map[string]bool{"Insert": true, "Update": true, "Delete": true, "Create": true, "Drop": true, "References": true, "Index": true, "Alter": true, "Create View": true, "Trigger": true}
	rows, e := db.QueryContext(ctx, "SELECT Table_name,Table_priv FROM mysql.tables_priv WHERE User=? AND Host=? AND Db=?", user, host, target)
	if e != nil {
		return e
	}
	tables := map[string][]string{}
	grantTables := map[string]bool{}
	for rows.Next() {
		var table, privs string
		if rows.Scan(&table, &privs) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		for _, priv := range strings.Split(privs, ",") {
			if priv == "Grant" {
				grantTables[table] = true
			} else if !writeOnly || write[priv] {
				tables[table] = append(tables[table], strings.ToUpper(priv))
			}
		}
		if !writeOnly && len(tables[table]) == 0 {
			tables[table] = []string{}
		}
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	rows, e = db.QueryContext(ctx, "SELECT Table_name,Column_name,Column_priv FROM mysql.columns_priv WHERE User=? AND Host=? AND Db=?", user, host, target)
	if e != nil {
		return e
	}
	type columnGrant struct{ table, column, privs string }
	columns := []columnGrant{}
	for rows.Next() {
		var g columnGrant
		if rows.Scan(&g.table, &g.column, &g.privs) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		columns = append(columns, g)
		if _, ok := tables[g.table]; !ok && !writeOnly {
			tables[g.table] = []string{}
		}
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, g := range columns {
		privs := []string{}
		for _, priv := range strings.Split(g.privs, ",") {
			if writeOnly && write[priv] {
				privs = append(privs, strings.ToUpper(priv)+" ("+quoteSQLName(g.column)+")")
			}
		}
		if len(privs) > 0 {
			if e = run("REVOKE " + strings.Join(privs, ",") + " ON " + quoteSQLName(target) + "." + quoteSQLName(g.table) + " FROM " + role); e != nil {
				return e
			}
		}
	}
	for table, privs := range tables {
		scope := " ON " + quoteSQLName(target) + "." + quoteSQLName(table) + " FROM " + role
		if !writeOnly {
			if e = run("REVOKE ALL PRIVILEGES" + scope); e != nil {
				return e
			}
		} else if len(privs) > 0 {
			if e = run("REVOKE " + strings.Join(privs, ",") + scope); e != nil {
				return e
			}
		}
	}
	for table := range grantTables {
		if e = run("REVOKE GRANT OPTION ON " + quoteSQLName(target) + "." + quoteSQLName(table) + " FROM " + role); e != nil {
			return e
		}
	}
	rows, e = db.QueryContext(ctx, "SELECT Routine_name,Routine_type,Proc_priv FROM mysql.procs_priv WHERE User=? AND Host=? AND Db=?", user, host, target)
	if e != nil {
		return e
	}
	procs := [][3]string{}
	for rows.Next() {
		var name, kind, privs string
		if rows.Scan(&name, &kind, &privs) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		procs = append(procs, [3]string{name, kind, privs})
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, proc := range procs {
		if proc[1] != "PROCEDURE" && proc[1] != "FUNCTION" {
			return os.ErrInvalid
		}
		revoke := func(name string) error {
			if e := run("REVOKE ALL PRIVILEGES ON " + proc[1] + " " + quoteSQLName(target) + "." + quoteSQLName(name) + " FROM " + role); e != nil {
				return e
			}
			for _, priv := range strings.Split(proc[2], ",") {
				if priv == "Grant" {
					return run("REVOKE GRANT OPTION ON " + proc[1] + " " + quoteSQLName(target) + "." + quoteSQLName(name) + " FROM " + role)
				}
			}
			return nil
		}
		if e = revoke(proc[0]); e != nil {
			if repaired := repairSQLName(proc[0]); repaired != proc[0] {
				e = revoke(repaired)
			}
			if e != nil {
				result, deleteErr := db.ExecContext(ctx, "DELETE FROM mysql.procs_priv WHERE User=? AND Host=? AND Db=? AND Routine_name=? AND Routine_type=?", user, host, target, proc[0], proc[1])
				if deleteErr != nil {
					return e
				}
				if n, _ := result.RowsAffected(); n != 1 {
					return e
				}
				if e = run("FLUSH PRIVILEGES"); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
func repairSQLName(name string) string {
	raw := make([]byte, 0, len(name))
	for _, r := range name {
		if r > 255 {
			return name
		}
		raw = append(raw, byte(r))
	}
	if !utf8.Valid(raw) {
		return name
	}
	return string(raw)
}

func killSQLSessions(ctx context.Context, db *sql.DB, user, database string) error {
	rows, e := db.QueryContext(ctx, "SELECT ID FROM information_schema.PROCESSLIST WHERE USER=? AND ID<>CONNECTION_ID() AND (?='' OR DB=?)", user, database, database)
	if e != nil {
		return e
	}
	ids := []int64{}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) != nil {
			rows.Close()
			return os.ErrInvalid
		}
		ids = append(ids, id)
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	for _, id := range ids {
		if _, e = db.ExecContext(ctx, "KILL "+strconv.FormatInt(id, 10)); e != nil {
			return e
		}
	}
	return nil
}
