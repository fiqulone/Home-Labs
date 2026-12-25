package httpapi

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

var nativeTools = map[string]string{"postgresql": "pg_dump", "mysql": "mysqldump", "mariadb": "mariadb-dump"}

func checkTool(engine string) error {
	if engine == "redis" || engine == "mongodb" {
		return nil
	}
	if _, e := exec.LookPath(nativeTools[engine]); e != nil {
		return fmt.Errorf("Pasang utilitas %s di host panel.", nativeTools[engine])
	}
	return nil
}
func (s inputSet) dump(z *zip.Writer) error {
	p := s.profile
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	n := s.database
	if p.Engine == "redis" {
		c := p.redis()
		defer c.Close()
		w, e := z.Create("redis.jsonl")
		if e != nil {
			return e
		}
		enc := json.NewEncoder(w)
		seen := map[string]bool{}
		written := 0
		var cursor uint64
		for {
			names, next, e := c.Scan(ctx, cursor, "hl_*", 100).Result()
			if e != nil {
				return e
			}
			for _, key := range names {
				if seen[key] || !managedName.MatchString(key) {
					continue
				}
				seen[key] = true
				values, e := c.Eval(ctx, "return {redis.call('DUMP',KEYS[1]),redis.call('PTTL',KEYS[1])}", []string{key}).Slice()
				if e != nil || len(values) != 2 {
					return os.ErrInvalid
				}
				data, ok := values[0].(string)
				if !ok {
					continue
				}
				if enc.Encode(obj{"key": key, "dump": []byte(data), "ttlMs": values[1], "at": time.Now().UnixMilli()}) != nil {
					return os.ErrInvalid
				}
				written++
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		if written == 0 {
			return os.ErrInvalid
		}
		return nil
	}
	if !managedName.MatchString(n) {
		return os.ErrInvalid
	}
	if p.Engine == "mongodb" {
		c, e := p.connect(ctx)
		if e != nil {
			return e
		}
		defer c.close()
		db := c.mongoDB.Database(n)
		names, e := db.ListCollectionNames(ctx, bson.D{})
		if e != nil {
			return os.ErrInvalid
		}
		kept := names[:0]
		for _, name := range names {
			if name == "system.views" || strings.HasPrefix(name, "system.buckets.") {
				continue
			}
			kept = append(kept, name)
		}
		names = kept
		if len(names) == 0 {
			return os.ErrInvalid
		}
		sort.Strings(names)
		type dumped struct {
			meta bson.Raw
			view bool
		}
		metas := map[string]dumped{}
		for _, name := range names {
			if !safeName.MatchString(name) {
				return os.ErrInvalid
			}
			meta, view, e := mongoMeta(ctx, db, name)
			if e != nil {
				return e
			}
			metas[name] = dumped{meta, view}
		}
		for _, name := range names {
			if metas[name].view {
				parsed, e := parseMongoMeta(metas[name].meta)
				if e != nil {
					return e
				}
				if _, ok := metas[parsed.viewOn]; !ok {
					return os.ErrInvalid
				}
			}
		}
		for _, name := range names {
			if !metas[name].view {
				col := db.Collection(name)
				cur, e := col.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
				if e != nil {
					return e
				}
				w, e := z.Create(n + "/" + name + ".bson")
				if e != nil {
					cur.Close(ctx)
					return e
				}
				for cur.Next(ctx) {
					if _, e = w.Write(cur.Current); e != nil {
						cur.Close(ctx)
						return e
					}
				}
				cur.Close(ctx)
				if cur.Err() != nil {
					return cur.Err()
				}
			}
			mw, e := z.Create(n + "/" + name + ".meta.bson")
			if e != nil {
				return e
			}
			if _, e = mw.Write(metas[name].meta); e != nil {
				return e
			}
		}
		return nil
	}
	var cmd *exec.Cmd
	ext := ".sql"
	if p.Engine == "postgresql" {
		ext = ".dump"
		cmd = exec.CommandContext(ctx, "pg_dump", "-Fc", "--no-owner", "--no-acl", "-w", "-h", p.Host, "-p", strconv.Itoa(p.Port), "-U", p.Manager.Username, n)
		cmd.Env = []string{"PGPASSWORD=" + p.Manager.Password, "PGCONNECT_TIMEOUT=8", "PGSSLMODE=disable"}
	} else {
		file, e := os.CreateTemp("", ".hl-db-")
		if e != nil {
			return e
		}
		defer os.Remove(file.Name())
		if strings.ContainsAny(p.Manager.Password, "\x00\r\n") {
			file.Close()
			return os.ErrInvalid
		}
		_, e = fmt.Fprintf(file, "[client]\npassword=%s\n", strconv.Quote(p.Manager.Password))
		ce := file.Close()
		if e != nil || ce != nil {
			return os.ErrInvalid
		}
		cmd = exec.CommandContext(ctx, nativeTools[p.Engine], "--defaults-file="+file.Name(), "--protocol=tcp", "--host="+p.Host, "--user="+p.Manager.Username, "--port="+strconv.Itoa(p.Port), "--single-transaction", "--quick", "--skip-lock-tables", "--hex-blob", n)
		cmd.Env = []string{"LANG=C"}
	}
	w, e := z.Create(n + ext)
	if e != nil {
		return e
	}
	r, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	if e = cmd.Start(); e != nil {
		return e
	}
	size, e := io.Copy(w, r)
	r.Close()
	err := cmd.Wait()
	if e != nil || err != nil || size < 5 {
		return os.ErrInvalid
	}
	return nil
}
