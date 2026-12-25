package httpapi

import (
	"database/sql"
	"go.mongodb.org/mongo-driver/v2/bson"
	"net/http"
	"strconv"
)

func catalogObjects(w http.ResponseWriter, r *http.Request, p profile, c catalogs, row obj) {
	name := row["name"].(string)
	if r.URL.Query().Get("objects") != "1" {
		send(w, row)
		return
	}
	if !managedName.MatchString(name) {
		fail(w, 403, "Hanya database mandiri dengan awalan hl_.")
		return
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 100000 || n%50 != 0 {
			fail(w, 400, "Posisi tidak valid.")
			return
		}
		offset = n
	}
	ctx := r.Context()
	items := []obj{}
	failed := func() { fail(w, 502, "Daftar objek tidak dapat dibaca. Periksa izin dan koneksi.") }
	if c.mongoDB != nil {
		cursor, err := c.mongoDB.Database(name).ListCollections(ctx, bson.D{})
		if err != nil {
			failed()
			return
		}
		defer cursor.Close(ctx)
		for i := 0; len(items) < 51 && cursor.Next(ctx); i++ {
			if i < offset {
				continue
			}
			var item struct{ Name, Type string }
			if cursor.Decode(&item) != nil {
				failed()
				return
			}
			kind := "Koleksi"
			if item.Type == "view" {
				kind = "View"
			}
			items = append(items, obj{"name": item.Name, "kind": kind})
		}
		if cursor.Err() != nil {
			failed()
			return
		}
	} else {
		var rows *sql.Rows
		var err error
		if p.Engine == "postgresql" {
			db, e := p.postgres(ctx, name)
			if e != nil {
				failed()
				return
			}
			defer db.Close()
			rows, err = db.QueryContext(ctx, "SELECT table_schema,table_name,table_type FROM information_schema.tables WHERE table_schema NOT IN ('pg_catalog','information_schema') ORDER BY 1,2 LIMIT 51 OFFSET $1", offset)
		} else {
			rows, err = c.sqlDB.QueryContext(ctx, "SELECT TABLE_SCHEMA,TABLE_NAME,TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA=? ORDER BY TABLE_NAME LIMIT 51 OFFSET ?", name, offset)
		}
		if err != nil {
			failed()
			return
		}
		defer rows.Close()
		for rows.Next() {
			var schema, n, typ string
			if rows.Scan(&schema, &n, &typ) != nil {
				failed()
				return
			}
			kind := "Tabel"
			if typ == "VIEW" {
				kind = "View"
			}
			items = append(items, obj{"name": n, "schema": schema, "kind": kind})
		}
		if rows.Err() != nil {
			failed()
			return
		}
	}
	if r.URL.Query().Has("object") {
		sampleObject(w, r, p, c, name, items[:min(50, len(items))])
		return
	}
	row["objects"] = items[:min(50, len(items))]
	row["more"] = len(items) > 50 && offset < 100000
	send(w, row)
}
