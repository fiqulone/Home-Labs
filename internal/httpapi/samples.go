package httpapi

import (
	"context"
	"database/sql"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func sampleObject(w http.ResponseWriter, r *http.Request, p profile, c catalogs, dbName string, items []obj) {
	q := r.URL.Query()
	name, schema := q.Get("object"), q.Get("schema")
	skip, err := strconv.Atoi(q.Get("start"))
	if q.Get("start") == "" {
		skip, err = 0, nil
	}
	if name == "" || err != nil || skip < 0 || skip > 100000 || skip%25 != 0 {
		fail(w, 400, "Objek atau posisi tidak valid.")
		return
	}
	var allowed bool
	for _, item := range items {
		ns, _ := item["schema"].(string)
		if item["name"] == name && ns == schema && (item["kind"] == "Tabel" && (p.Engine == "postgresql" && schema == "public" || p.Engine != "postgresql" && schema == dbName) || item["kind"] == "Koleksi" && !strings.HasPrefix(name, "system.")) {
			allowed = true
		}
	}
	if !allowed {
		fail(w, 404, "Objek tidak tersedia untuk pratinjau.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	failed := func() { fail(w, 422, "Pratinjau tidak tersedia. Periksa izin, ukuran dan tipe kolom.") }
	cols := []string{}
	rows := [][]any{}
	if c.mongoDB != nil {
		cols = append(cols, "Dokumen")
		cursor, e := c.mongoDB.Database(dbName).Collection(name).Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetSkip(int64(skip)).SetLimit(26).SetBatchSize(2))
		if e != nil {
			failed()
			return
		}
		defer cursor.Close(ctx)
		for cursor.Next(ctx) {
			if len(cursor.Current) > 65536 {
				rows = append(rows, []any{"[Dokumen lebih dari 64 KiB]"})
				continue
			}
			buf, e := bson.MarshalExtJSON(cursor.Current, false, false)
			if e != nil {
				failed()
				return
			}
			txt := []rune(string(buf))
			if len(txt) > 2048 {
				txt = append(txt[:2048], '…')
			}
			rows = append(rows, []any{string(txt)})
		}
		if cursor.Err() != nil {
			failed()
			return
		}
	} else {
		db := c.sqlDB
		pg := p.Engine == "postgresql"
		if pg {
			var e error
			db, e = p.postgres(ctx, dbName)
			if e != nil {
				failed()
				return
			}
			defer db.Close()
		}
		tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if e != nil {
			failed()
			return
		}
		defer tx.Rollback()
		quote := func(s string) string { return "\x60" + strings.ReplaceAll(s, "\x60", "\x60\x60") + "\x60" }
		query := "SELECT COLUMN_NAME,DATA_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=? AND TABLE_NAME=? ORDER BY ORDINAL_POSITION LIMIT 33"
		if pg {
			quote = identifier
			query = "SELECT column_name,data_type FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position LIMIT 33"
		}
		meta, e := tx.QueryContext(ctx, query, schema, name)
		if e != nil {
			failed()
			return
		}
		defer meta.Close()
		expr := []string{}
		for meta.Next() {
			var col, kind string
			if meta.Scan(&col, &kind) != nil {
				failed()
				return
			}
			cols = append(cols, col)
			v := quote(col)
			switch strings.ToLower(kind) {
			case "bytea", "blob", "binary", "varbinary", "longblob", "tinyblob", "mediumblob", "geometry", "bit", "user-defined", "array":
				v = "CASE WHEN " + v + " IS NULL THEN NULL ELSE '[Biner atau kompleks]' END"
			default:
				if pg {
					v = "left(CAST(" + v + " AS text),256)"
				} else {
					v = "LEFT(CAST(" + v + " AS CHAR CHARACTER SET utf8mb4),256)"
				}
			}
			expr = append(expr, v)
		}
		if meta.Err() != nil || len(cols) == 0 || len(cols) > 32 {
			failed()
			return
		}
		result, e := tx.QueryContext(ctx, "SELECT "+strings.Join(expr, ",")+" FROM "+quote(schema)+"."+quote(name)+" LIMIT 26 OFFSET "+strconv.Itoa(skip))
		if e != nil {
			failed()
			return
		}
		defer result.Close()
		for result.Next() {
			values := make([]sql.NullString, len(cols))
			ptr := make([]any, len(cols))
			for i := range values {
				ptr[i] = &values[i]
			}
			if result.Scan(ptr...) != nil {
				failed()
				return
			}
			line := make([]any, len(cols))
			for i, v := range values {
				if v.Valid {
					if !utf8.ValidString(v.String) {
						failed()
						return
					}
					line[i] = v.String
				}
			}
			rows = append(rows, line)
		}
		if result.Err() != nil {
			failed()
			return
		}
	}
	w.Header().Set("Cache-Control", "private, no-store")
	send(w, obj{"columns": cols, "rows": rows[:min(len(rows), 25)], "start": skip, "more": len(rows) > 25 && skip < 100000})
}
