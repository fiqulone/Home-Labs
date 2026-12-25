package httpapi

import (
	"context"
	"database/sql"
	"strings"
)

func sqlDetails(ctx context.Context, db *sql.DB) (map[string]obj, error) {
	rows, e := db.QueryContext(ctx, "SELECT s.SCHEMA_NAME,s.DEFAULT_CHARACTER_SET_NAME,s.DEFAULT_COLLATION_NAME,COUNT(t.TABLE_NAME),COALESCE(SUM(t.DATA_LENGTH+t.INDEX_LENGTH),0) FROM information_schema.SCHEMATA s LEFT JOIN information_schema.TABLES t ON s.SCHEMA_NAME=t.TABLE_SCHEMA GROUP BY s.SCHEMA_NAME,s.DEFAULT_CHARACTER_SET_NAME,s.DEFAULT_COLLATION_NAME")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	result := map[string]obj{}
	for rows.Next() {
		var n, charset, collation string
		var count, bytes uint64
		if e = rows.Scan(&n, &charset, &collation, &count, &bytes); e != nil {
			return nil, e
		}
		result[n] = obj{"charset": charset, "collation": collation, "tables": count, "bytes": bytes}
	}
	return result, rows.Err()
}

var sqlDBPrivileges = []struct{ column, name string }{
	{"Select_priv", "SELECT"},
	{"Insert_priv", "INSERT"},
	{"Update_priv", "UPDATE"},
	{"Delete_priv", "DELETE"},
	{"Create_priv", "CREATE"},
	{"Drop_priv", "DROP"},
	{"References_priv", "REFERENCES"},
	{"Index_priv", "INDEX"},
	{"Alter_priv", "ALTER"},
	{"Create_tmp_table_priv", "CREATE TEMPORARY TABLES"},
	{"Lock_tables_priv", "LOCK TABLES"},
	{"Create_view_priv", "CREATE VIEW"},
	{"Show_view_priv", "SHOW VIEW"},
	{"Create_routine_priv", "CREATE ROUTINE"},
	{"Alter_routine_priv", "ALTER ROUTINE"},
	{"Execute_priv", "EXECUTE"},
	{"Event_priv", "EVENT"},
	{"Trigger_priv", "TRIGGER"},
	{"Delete_history_priv", "DELETE HISTORY"},
}

func scanSQLRows(rows *sql.Rows) ([]map[string]string, error) {
	columns, e := rows.Columns()
	if e != nil {
		return nil, e
	}
	result := []map[string]string{}
	for rows.Next() {
		values := make([]sql.NullString, len(columns))
		ptr := make([]any, len(columns))
		for i := range values {
			ptr[i] = &values[i]
		}
		if e = rows.Scan(ptr...); e != nil {
			return nil, e
		}
		row := map[string]string{}
		for i, column := range columns {
			row[column] = values[i].String
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func sqlGrantNames(row map[string]string) []string {
	names := []string{}
	for _, privilege := range sqlDBPrivileges {
		if row[privilege.column] == "Y" {
			names = append(names, privilege.name)
		}
	}
	if row["Grant_priv"] == "Y" {
		names = append(names, "GRANT OPTION")
	}
	return names
}

func sqlPermissions(ctx context.Context, db *sql.DB) (map[string][]obj, error) {
	result := map[string][]obj{}
	rows, e := db.QueryContext(ctx, "SELECT * FROM mysql.db ORDER BY User,Host,Db")
	if e != nil {
		return nil, e
	}
	grants, e := scanSQLRows(rows)
	rows.Close()
	if e != nil {
		return nil, e
	}
	for _, grant := range grants {
		n, host := grant["User"], grant["Host"]
		d := strings.ReplaceAll(strings.ReplaceAll(grant["Db"], "\\_", "_"), "\\%", "%")
		if !managedName.MatchString(n) || !managedName.MatchString(d) && d != "%" && !strings.HasPrefix(d, "hl") {
			continue
		}
		rights := sqlGrantNames(grant)
		if len(rights) == 0 {
			continue
		}
		role := strings.Join(rights, ", ")
		if host != "127.0.0.1" {
			role += " @" + host
		}
		result[n] = append(result[n], obj{"db": d, "host": host, "role": role})
	}
	rows, e = db.QueryContext(ctx, "SELECT User,Host,Db,Table_name,Table_priv FROM mysql.tables_priv ORDER BY User,Host,Db,Table_name")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var n, host, d, table, privs string
		if e = rows.Scan(&n, &host, &d, &table, &privs); e != nil {
			return nil, e
		}
		if !managedName.MatchString(n) || !managedName.MatchString(d) {
			continue
		}
		rights := []string{}
		for _, priv := range strings.Split(privs, ",") {
			if priv != "" {
				rights = append(rights, strings.ToUpper(priv))
			}
		}
		if len(rights) > 0 {
			result[n] = append(result[n], obj{"db": d, "host": host, "role": strings.Join(rights, ", ") + " @ " + table + hostSuffix(host), "table": table})
		}
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	rows.Close()
	rows, e = db.QueryContext(ctx, "SELECT User,Host,Db,Table_name,Column_name,Column_priv FROM mysql.columns_priv ORDER BY User,Host,Db,Table_name,Column_name")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var n, host, d, table, column, privs string
		if e = rows.Scan(&n, &host, &d, &table, &column, &privs); e != nil {
			return nil, e
		}
		if !managedName.MatchString(n) || !managedName.MatchString(d) {
			continue
		}
		rights := []string{}
		for _, priv := range strings.Split(privs, ",") {
			if priv != "" {
				rights = append(rights, strings.ToUpper(priv)+" ("+column+")")
			}
		}
		if len(rights) > 0 {
			result[n] = append(result[n], obj{"db": d, "host": host, "role": strings.Join(rights, ", ") + " @ " + table + "." + column + hostSuffix(host), "table": table})
		}
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	rows.Close()
	rows, e = db.QueryContext(ctx, "SELECT User,Host,Db,Routine_name,Routine_type,Proc_priv FROM mysql.procs_priv ORDER BY User,Host,Db,Routine_name")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var n, host, d, name, kind, privs string
		if e = rows.Scan(&n, &host, &d, &name, &kind, &privs); e != nil {
			return nil, e
		}
		if !managedName.MatchString(n) || !managedName.MatchString(d) {
			continue
		}
		rights := []string{}
		for _, priv := range strings.Split(privs, ",") {
			if priv != "" {
				rights = append(rights, strings.ToUpper(priv))
			}
		}
		if len(rights) > 0 {
			result[n] = append(result[n], obj{"db": d, "host": host, "role": strings.Join(rights, ", ") + " @ " + kind + " " + name + hostSuffix(host)})
		}
	}
	return result, rows.Err()
}

func hostSuffix(host string) string {
	if host == "127.0.0.1" {
		return ""
	}
	return " (" + host + ")"
}
