package httpapi

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (m *module) restoreProfile(b bundle) (inputSet, bool) {
	if b.Kind != "database" || os.Getenv("HL_DB_RESTORE") != "1" || !strings.HasPrefix(b.Source, "db:") {
		return inputSet{}, false
	}
	key, n, _ := strings.Cut(strings.TrimPrefix(b.Source, "db:"), ":")
	profiles, e := m.profiles(nil)
	p, ok := profiles[key]
	if e != nil || !ok || !permitted(p) || !p.local() || p.Manager.Password == "" || (p.Engine != "redis" && !managedName.MatchString(n)) {
		return inputSet{}, false
	}
	if cmd := map[string]string{"postgresql": "pg_restore", "mysql": "mysql", "mariadb": "mariadb"}[p.Engine]; cmd != "" {
		if _, e := exec.LookPath(cmd); e != nil {
			return inputSet{}, false
		}
	}
	return inputSet{profile: p, database: n}, true
}

func (s inputSet) restoreDB(dir, target string) error {
	p, n := s.profile, s.database
	if !managedName.MatchString(target) || !p.local() || target == n || (p.Engine != "redis" && !managedName.MatchString(n)) {
		return os.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if p.Engine == "redis" {
		return p.restoreKeys(ctx, dir, target)
	}
	host, port, user := p.Host, strconv.Itoa(p.Port), p.Manager.Username
	if p.Engine == "postgresql" {
		db, e := p.postgres(ctx, "postgres")
		if e != nil {
			return e
		}
		defer db.Close()
		f, e := os.Open(dir + "/" + n + ".dump")
		if e != nil {
			return e
		}
		defer f.Close()
		inspect := exec.CommandContext(ctx, "pg_restore", "--exit-on-error", "--no-owner", "--no-acl", "--file", os.DevNull)
		inspect.Stdin = f
		inspect.Env = []string{"LC_ALL=C"}
		if err := inspect.Run(); err != nil {
			return err
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, "pg_restore", "-w", "--no-owner", "--no-acl", "--single-transaction", "-h", host, "-p", port, "-U", user, "-d", target)
		cmd.Env = []string{"PGPASSWORD=" + p.Manager.Password, "PGCONNECT_TIMEOUT=8", "PGSSLMODE=disable"}
		cmd.Stdin = f
		if _, e = db.ExecContext(ctx, "CREATE DATABASE "+target+" TEMPLATE template0"); e != nil {
			return e
		}
		return cmd.Run()
	}
	c, e := p.connect(ctx)
	if e != nil {
		return e
	}
	defer c.close()
	if p.Engine == "mongodb" {
		return restoreMongo(ctx, c, dir, n, target)
	}
	if p.Engine != "mysql" && p.Engine != "mariadb" || strings.ContainsAny(p.Manager.Password, "\x00\r\n") {
		return os.ErrInvalid
	}
	f, e := os.Open(dir + "/" + n + ".sql")
	if e != nil {
		return e
	}
	defer f.Close()
	cfg, e := os.CreateTemp("", "hl-import-")
	if e != nil {
		return e
	}
	defer os.Remove(cfg.Name())
	_, e = fmt.Fprintf(cfg, "[client]\npassword=%s\n", strconv.Quote(p.Manager.Password))
	if cfg.Close() != nil || e != nil {
		return os.ErrInvalid
	}
	cmd := exec.CommandContext(ctx, p.Engine, "--defaults-file="+cfg.Name(), "--protocol=tcp", "--host="+host, "--port="+port, "--user="+user, "--binary-mode", "--local-infile=0", "--database="+target)
	cmd.Stdin = f
	cmd.Env = []string{"LANG=C"}
	if e = c.create(target); e != nil {
		return e
	}
	return cmd.Run()
}

func readDocuments(r io.Reader, put func(bson.Raw) error) error {
	for {
		var size [4]byte
		if _, e := io.ReadFull(r, size[:]); e != nil {
			if e == io.EOF {
				return nil
			}
			return e
		}
		n := binary.LittleEndian.Uint32(size[:])
		if n < 5 || n > 16<<20 {
			return os.ErrInvalid
		}
		doc := make(bson.Raw, n)
		copy(doc, size[:])
		if _, e := io.ReadFull(r, doc[4:]); e != nil || doc.Validate() != nil {
			return os.ErrInvalid
		}
		if e := put(doc); e != nil {
			return e
		}
	}
}

func (p profile) restoreKeys(ctx context.Context, dir, target string) error {
	f, e := os.Open(dir + "/redis.jsonl")
	if e != nil {
		return e
	}
	defer f.Close()
	c := p.redis()
	defer c.Close()
	dec := json.NewDecoder(f)
	seen := map[string]bool{}
	for {
		var row struct {
			Key       string
			Dump      []byte
			TTLms, At int64
		}
		e = dec.Decode(&row)
		if e == io.EOF {
			break
		}
		key := target + "_" + strings.TrimPrefix(row.Key, "hl_")
		if e != nil || !managedName.MatchString(row.Key) || !managedName.MatchString(key) || len(row.Dump) == 0 || seen[key] || row.TTLms < -1 {
			return os.ErrInvalid
		}
		if row.TTLms >= 0 && row.At+row.TTLms <= time.Now().UnixMilli() {
			continue
		}
		seen[key] = true
		if n, e := c.Exists(ctx, key).Result(); e != nil || n != 0 {
			return os.ErrExist
		}
	}
	if len(seen) == 0 {
		return os.ErrInvalid
	}
	if _, e = f.Seek(0, 0); e != nil {
		return e
	}
	dec = json.NewDecoder(f)
	count := 0
	for {
		var row struct {
			Key       string
			Dump      []byte
			TTLms, At int64
		}
		e = dec.Decode(&row)
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		key := target + "_" + strings.TrimPrefix(row.Key, "hl_")
		ttl := int64(0)
		if row.TTLms >= 0 {
			ttl = row.At + row.TTLms - time.Now().UnixMilli()
			if ttl <= 0 {
				continue
			}
		}
		if !seen[key] {
			return os.ErrInvalid
		}
		if e = c.Do(ctx, "RESTORE", key, ttl, row.Dump).Err(); e != nil {
			return e
		}
		count++
	}
	if count == 0 {
		return os.ErrInvalid
	}
	return nil
}

func restoreMongo(ctx context.Context, c catalogs, dir, n, target string) (err error) {
	names, e := c.list()
	if e != nil {
		return e
	}
	for _, name := range names {
		if strings.EqualFold(name, target) {
			return os.ErrExist
		}
	}
	items, e := os.ReadDir(dir + "/" + n)
	if e != nil || len(items) == 0 {
		return os.ErrInvalid
	}
	type coll struct {
		path string
		meta *mongoRestoreMeta
	}
	colls := map[string]*coll{}
	order := []string{}
	for _, item := range items {
		path := dir + "/" + n + "/" + item.Name()
		if !regular(path) {
			return os.ErrInvalid
		}
		if name, ok := strings.CutSuffix(item.Name(), ".meta.bson"); ok {
			if !safeName.MatchString(name) {
				return os.ErrInvalid
			}
			raw, e := os.ReadFile(path)
			if e != nil {
				return e
			}
			meta, e := parseMongoMeta(raw)
			if e != nil {
				return e
			}
			entry := colls[name]
			if entry == nil {
				entry = &coll{}
				colls[name] = entry
			}
			if entry.meta != nil {
				return os.ErrInvalid
			}
			entry.meta = &meta
			continue
		}
		name, ok := strings.CutSuffix(item.Name(), ".bson")
		if !ok || !safeName.MatchString(name) {
			return os.ErrInvalid
		}
		entry := colls[name]
		if entry == nil {
			entry = &coll{}
			colls[name] = entry
		}
		if entry.path != "" {
			return os.ErrInvalid
		}
		entry.path = path
		order = append(order, name)
	}
	if len(order) == 0 {
		return os.ErrInvalid
	}
	views := []string{}
	for name, entry := range colls {
		if entry.meta != nil && entry.meta.view {
			if entry.path != "" {
				return os.ErrInvalid
			}
			views = append(views, name)
			continue
		}
		if entry.path == "" {
			return os.ErrInvalid
		}
		f, err := os.Open(entry.path)
		if err != nil {
			return err
		}
		err = readDocuments(f, func(bson.Raw) error { return ctx.Err() })
		f.Close()
		if err != nil {
			return err
		}
	}
	sort.Strings(views)
	orderedViews := []string{}
	done := map[string]bool{}
	for len(orderedViews) < len(views) {
		progress := false
		for _, name := range views {
			if done[name] {
				continue
			}
			on := colls[name].meta.viewOn
			source, ok := colls[on]
			if !ok {
				return os.ErrInvalid
			}
			if source.meta != nil && source.meta.view && !done[on] {
				continue
			}
			done[name] = true
			orderedViews = append(orderedViews, name)
			progress = true
		}
		if !progress {
			return os.ErrInvalid
		}
	}
	db := c.mongoDB.Database(target)
	defer func() {
		if err != nil {
			dropCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			_ = db.Drop(dropCtx)
		}
	}()
	for _, name := range order {
		entry := colls[name]
		if entry.meta != nil {
			err = db.CreateCollection(ctx, name, entry.meta.create)
		} else {
			err = db.CreateCollection(ctx, name)
		}
		if err != nil {
			return err
		}
		f, e := os.Open(entry.path)
		if e != nil {
			return e
		}
		var batch []bson.Raw
		size := 0
		flush := func() error {
			if len(batch) == 0 {
				return nil
			}
			var err error
			if len(batch) == 1 {
				_, err = db.Collection(name).InsertOne(ctx, batch[0])
			} else {
				_, err = db.Collection(name).InsertMany(ctx, batch)
			}
			batch = nil
			size = 0
			return err
		}
		err = readDocuments(f, func(doc bson.Raw) error {
			if len(doc) > 4<<20 {
				if e := flush(); e != nil {
					return e
				}
				batch = append(batch, doc)
				return flush()
			}
			if len(batch) >= 500 || size+len(doc) > 4<<20 {
				if e := flush(); e != nil {
					return e
				}
			}
			batch = append(batch, doc)
			size += len(doc)
			return ctx.Err()
		})
		if err == nil {
			err = flush()
		}
		f.Close()
		if err != nil {
			return err
		}
		if entry.meta != nil && len(entry.meta.indexes) > 0 {
			if _, err = db.Collection(name).Indexes().CreateMany(ctx, entry.meta.indexes); err != nil {
				return err
			}
		}
	}
	for _, name := range orderedViews {
		cmd := bson.D{{Key: "create", Value: name}}
		cmd = append(cmd, colls[name].meta.viewCmd...)
		if err = db.RunCommand(ctx, cmd).Err(); err != nil {
			return err
		}
	}
	return nil
}
