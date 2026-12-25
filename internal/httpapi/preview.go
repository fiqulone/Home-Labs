package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func identifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func sqliteHealthy(ctx context.Context, db *sql.DB) bool {
	var result string
	if db.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&result) != nil || result != "ok" {
		return false
	}
	rows, e := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if e != nil {
		return false
	}
	defer rows.Close()
	return !rows.Next() && rows.Err() == nil
}

func previewTable(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	q := r.URL.Query()
	table := q.Get("table")
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 100000 || n%25 != 0 {
			fail(w, 400, "Halaman tidak valid.")
			return
		}
		offset = n
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	if !sqliteHealthy(ctx, db) {
		fail(w, 422, "Database rusak atau tidak dapat diperiksa.")
		return
	}
	var count int
	if table == "" || len(table) > 255 || strings.ContainsRune(table, 0) || strings.HasPrefix(strings.ToLower(table), "sqlite_") || db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_list WHERE schema='main' AND type IN ('table','virtual') AND name=?", table).Scan(&count) != nil || count != 1 {
		fail(w, 404, "Tabel tidak tersedia.")
		return
	}
	cols, e := db.QueryContext(ctx, "SELECT name FROM pragma_table_xinfo(?) WHERE hidden IN (0,2,3) ORDER BY cid LIMIT 33", table)
	if e != nil {
		fail(w, 422, "Kolom tidak dapat dibaca.")
		return
	}
	names, expr := []string{}, []string{}
	for cols.Next() {
		var n string
		if cols.Scan(&n) != nil || len(n) > 255 {
			cols.Close()
			fail(w, 422, "Nama kolom tidak didukung.")
			return
		}
		names = append(names, n)
		col := identifier(n)
		expr = append(expr, "CASE typeof("+col+") WHEN 'null' THEN NULL WHEN 'blob' THEN '[Biner]' ELSE substr(CAST("+col+" AS TEXT),1,256) END")
	}
	cols.Close()
	if cols.Err() != nil || len(names) == 0 || len(names) > 32 {
		fail(w, 422, "Pratinjau mendukung 1 sampai 32 kolom.")
		return
	}
	term, sortBy, direction := q.Get("q"), q.Get("sort"), q.Get("dir")
	if len(term) > 512 || !utf8.ValidString(term) || strings.ContainsRune(term, 0) || sortBy != "" && !slices.Contains(names, sortBy) || direction != "" && (sortBy == "" || direction != "asc" && direction != "desc") {
		fail(w, 400, "Pencarian atau urutan tidak valid.")
		return
	}
	query := "SELECT " + strings.Join(expr, ",") + " FROM main." + identifier(table)
	args := []any{}
	if term != "" {
		filters := []string{}
		for _, name := range names {
			col := identifier(name)
			filters = append(filters, "CASE WHEN typeof("+col+")!='blob' THEN instr(lower(CAST("+col+" AS TEXT)), lower(?)) END")
			args = append(args, term)
		}
		query += " WHERE " + strings.Join(filters, " OR ")
	}
	if sortBy != "" {
		query += " ORDER BY " + identifier(sortBy)
		if direction == "desc" {
			query += " DESC"
		}
	}
	rows, e := db.QueryContext(ctx, query+" LIMIT 26 OFFSET ?", append(args, offset)...)
	if e != nil {
		fail(w, 422, "Tabel tidak dapat dibaca.")
		return
	}
	defer rows.Close()
	values := [][]any{}
	for rows.Next() {
		row := make([]any, len(names))
		ptr := make([]any, len(names))
		for i := range row {
			ptr[i] = &row[i]
		}
		if rows.Scan(ptr...) != nil {
			fail(w, 422, "Baris tidak dapat dibaca.")
			return
		}
		values = append(values, row)
	}
	if rows.Err() != nil {
		fail(w, 422, "Pratinjau terputus.")
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	send(w, obj{"columns": names, "rows": values[:min(len(values), 25)], "offset": offset, "more": len(values) > 25 && offset < 100000})
}
