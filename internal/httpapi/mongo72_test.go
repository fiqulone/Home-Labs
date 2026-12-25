package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func dumpExtract72(t *testing.T, p profile, src string) (string, map[string]bool) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if e := (inputSet{profile: p, database: src}).dump(zw); e != nil {
		t.Fatal("dump", e)
	}
	if e := zw.Close(); e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	zr, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		t.Fatal(e)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		rc, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(rc)
		rc.Close()
		if e != nil {
			t.Fatal(e)
		}
		target := filepath.Join(dir, filepath.FromSlash(f.Name))
		if e = os.MkdirAll(filepath.Dir(target), 0o700); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(target, data, 0o600); e != nil {
			t.Fatal(e)
		}
	}
	return dir, names
}

func opt72(v any, keys ...string) any {
	for _, key := range keys {
		switch doc := v.(type) {
		case bson.M:
			v = doc[key]
		case bson.D:
			v = nil
			for _, e := range doc {
				if e.Key == key {
					v = e.Value
				}
			}
		default:
			return nil
		}
	}
	return v
}

func mongoInfo72(t *testing.T, ctx context.Context, conn catalogs, dbName, name string) bson.M {
	t.Helper()
	cur, e := conn.mongoDB.Database(dbName).ListCollections(ctx, bson.D{{Key: "name", Value: name}})
	if e != nil {
		t.Fatal(e)
	}
	var infos []bson.M
	if e = cur.All(ctx, &infos); e != nil || len(infos) != 1 {
		t.Fatal("info", name, infos, e)
	}
	return infos[0]
}

func TestMongoViewRestore72(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	db := conn.mongoDB.Database("hl_src72")
	if _, e = db.Collection("zzz_sumber").InsertMany(ctx, []any{
		bson.M{"_id": 1, "grup": "a", "nilai": 10},
		bson.M{"_id": 2, "grup": "a", "nilai": 20},
		bson.M{"_id": 3, "grup": "b", "nilai": 7},
	}); e != nil {
		t.Fatal(e)
	}
	pipeline := bson.A{bson.M{"$group": bson.M{"_id": "$grup", "total": bson.M{"$sum": "$nilai"}}}}
	if e = db.RunCommand(ctx, bson.D{{Key: "create", Value: "aaa_ringkas"}, {Key: "viewOn", Value: "zzz_sumber"}, {Key: "pipeline", Value: pipeline}}).Err(); e != nil {
		t.Fatal(e)
	}
	if e = db.RunCommand(ctx, bson.D{{Key: "create", Value: "mmm_lanjut"}, {Key: "viewOn", Value: "aaa_ringkas"}, {Key: "pipeline", Value: bson.A{bson.M{"$match": bson.M{"total": bson.M{"$gt": 10}}}}}}).Err(); e != nil {
		t.Fatal(e)
	}
	if e = db.CreateCollection(ctx, "kolasi", options.CreateCollection().SetCollation(&options.Collation{Locale: "id"})); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("kolasi").InsertOne(ctx, bson.M{"_id": 1, "nama": "Satu"}); e != nil {
		t.Fatal(e)
	}
	if e = db.RunCommand(ctx, bson.D{{Key: "create", Value: "kolasi_view"}, {Key: "viewOn", Value: "kolasi"}, {Key: "pipeline", Value: bson.A{}}, {Key: "collation", Value: bson.M{"locale": "id"}}}).Err(); e != nil {
		t.Fatal(e)
	}
	dir, names := dumpExtract72(t, p, "hl_src72")
	if !names["hl_src72/aaa_ringkas.meta.bson"] || !names["hl_src72/mmm_lanjut.meta.bson"] {
		t.Fatal("meta view tidak ikut dump", names)
	}
	if names["hl_src72/aaa_ringkas.bson"] || names["hl_src72/mmm_lanjut.bson"] {
		t.Fatal("data view ikut dump, definisi saja yang boleh", names)
	}
	for name := range names {
		if strings.Contains(name, "system.") {
			t.Fatal("koleksi sistem ikut dump", name)
		}
	}
	if e = (inputSet{profile: p, database: "hl_src72"}).restoreDB(dir, "hl_dst72"); e != nil {
		t.Fatal("restore", e)
	}
	info := mongoInfo72(t, ctx, conn, "hl_dst72", "aaa_ringkas")
	if info["type"] != "view" {
		t.Fatal("bukan view sesudah restore", info)
	}
	if opt72(info, "options", "viewOn") != "zzz_sumber" || opt72(info, "options", "pipeline") == nil {
		t.Fatal("definisi view hilang", info)
	}
	dst := conn.mongoDB.Database("hl_dst72")
	var rows []bson.M
	cur, e := dst.Collection("mmm_lanjut").Find(ctx, bson.D{})
	if e != nil {
		t.Fatal(e)
	}
	if e = cur.All(ctx, &rows); e != nil || len(rows) != 1 || rows[0]["_id"] != "a" {
		t.Fatal("isi view berantai", rows, e)
	}
	kinfo := mongoInfo72(t, ctx, conn, "hl_dst72", "kolasi_view")
	if kinfo["type"] != "view" || opt72(kinfo, "options", "collation", "locale") != "id" {
		t.Fatal("collation view hilang", kinfo)
	}
	if n, e := dst.Collection("kolasi_view").CountDocuments(ctx, bson.M{}); e != nil || n != 1 {
		t.Fatal("isi view collation", n, e)
	}
	if _, e = dst.Collection("zzz_sumber").InsertOne(ctx, bson.M{"_id": 4, "grup": "b", "nilai": 100}); e != nil {
		t.Fatal(e)
	}
	cur, e = dst.Collection("mmm_lanjut").Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if e != nil {
		t.Fatal(e)
	}
	rows = nil
	if e = cur.All(ctx, &rows); e != nil || len(rows) != 2 {
		t.Fatal("view tidak hidup mengikuti sumber", rows, e)
	}
}

func TestMongoTimeseriesClustered72(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	db := conn.mongoDB.Database("hl_src72")
	ts := options.TimeSeries().SetTimeField("waktu").SetMetaField("sensor").SetGranularity("minutes")
	if e = db.CreateCollection(ctx, "suhu", options.CreateCollection().SetTimeSeriesOptions(ts).SetExpireAfterSeconds(86400)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("suhu").InsertMany(ctx, []any{
		bson.M{"waktu": time.Unix(1700000000, 0).UTC(), "sensor": "s1", "suhu": 30.5},
		bson.M{"waktu": time.Unix(1700000060, 0).UTC(), "sensor": "s1", "suhu": 31.0},
		bson.M{"waktu": time.Unix(1700000120, 0).UTC(), "sensor": "s2", "suhu": 29.0},
	}); e != nil {
		t.Fatal(e)
	}
	ts2 := options.TimeSeries().SetTimeField("waktu").SetBucketMaxSpan(time.Hour).SetBucketRounding(time.Hour)
	if e = db.CreateCollection(ctx, "suhu2", options.CreateCollection().SetTimeSeriesOptions(ts2)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("suhu2").InsertOne(ctx, bson.M{"waktu": time.Unix(1700000000, 0).UTC(), "suhu": 1.0}); e != nil {
		t.Fatal(e)
	}
	if e = db.CreateCollection(ctx, "kluster", options.CreateCollection().SetClusteredIndex(bson.M{"key": bson.M{"_id": 1}, "unique": true, "name": "kluster_idx72"}).SetExpireAfterSeconds(3600)); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("kluster").InsertMany(ctx, []any{bson.M{"_id": 1, "v": "a"}, bson.M{"_id": 2, "v": "b"}}); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("kluster").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "v", Value: 1}}, Options: options.Index().SetName("v72")}); e != nil {
		t.Fatal(e)
	}
	dir, names := dumpExtract72(t, p, "hl_src72")
	for name := range names {
		if strings.Contains(name, "system.") {
			t.Fatal("buckets sistem ikut dump", name)
		}
	}
	if e = (inputSet{profile: p, database: "hl_src72"}).restoreDB(dir, "hl_dst72"); e != nil {
		t.Fatal("restore", e)
	}
	dst := conn.mongoDB.Database("hl_dst72")
	if n, e := dst.Collection("suhu").CountDocuments(ctx, bson.M{}); e != nil || n != 3 {
		t.Fatal("dokumen timeseries", n, e)
	}
	if n, e := dst.Collection("suhu2").CountDocuments(ctx, bson.M{}); e != nil || n != 1 {
		t.Fatal("dokumen timeseries bucket", n, e)
	}
	if n, e := dst.Collection("kluster").CountDocuments(ctx, bson.M{}); e != nil || n != 2 {
		t.Fatal("dokumen clustered", n, e)
	}
	info := mongoInfo72(t, ctx, conn, "hl_dst72", "suhu")
	if info["type"] != "timeseries" || opt72(info, "options", "timeseries", "timeField") != "waktu" || opt72(info, "options", "timeseries", "metaField") != "sensor" || opt72(info, "options", "timeseries", "granularity") != "minutes" {
		t.Fatal("opsi timeseries hilang", info)
	}
	if n, ok := mongoInt64(opt72(info, "options", "expireAfterSeconds")); !ok || n != 86400 {
		t.Fatal("expireAfterSeconds timeseries hilang", info)
	}
	info2 := mongoInfo72(t, ctx, conn, "hl_dst72", "suhu2")
	if info2["type"] != "timeseries" || opt72(info2, "options", "timeseries", "bucketMaxSpanSeconds") == nil || opt72(info2, "options", "timeseries", "bucketRoundingSeconds") == nil {
		t.Fatal("opsi bucket timeseries hilang", info2)
	}
	kinfo := mongoInfo72(t, ctx, conn, "hl_dst72", "kluster")
	if opt72(kinfo, "options", "clusteredIndex", "name") != "kluster_idx72" || opt72(kinfo, "options", "clusteredIndex", "unique") != true {
		t.Fatal("opsi clustered hilang", kinfo)
	}
	if n, ok := mongoInt64(opt72(kinfo, "options", "expireAfterSeconds")); !ok || n != 3600 {
		t.Fatal("expireAfterSeconds clustered hilang", kinfo)
	}
	icur, e := dst.Collection("kluster").Indexes().List(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var specs []bson.M
	if e = icur.All(ctx, &specs); e != nil {
		t.Fatal(e)
	}
	found := map[string]bool{}
	for _, spec := range specs {
		found[spec["name"].(string)] = true
	}
	if !found["kluster_idx72"] || !found["v72"] {
		t.Fatal("indeks clustered/sekunder hilang", specs)
	}
	if _, e = dst.Collection("kluster").InsertOne(ctx, bson.M{"_id": 1, "v": "duplikat"}); e == nil {
		t.Fatal("duplikat _id clustered lolos")
	}
}

func TestMongoViewBundleReject72(t *testing.T) {
	bad := []bson.M{
		{"options": bson.M{"viewOn": "../jahat", "pipeline": bson.A{}}, "indexes": bson.A{}},
		{"options": bson.M{"viewOn": "sumber", "pipeline": bson.A{1}}, "indexes": bson.A{}},
		{"options": bson.M{"viewOn": "sumber", "pipeline": bson.A{}}, "indexes": bson.A{bson.M{"name": "x", "key": bson.M{"a": 1}}}},
		{"options": bson.M{"pipeline": bson.A{}}, "indexes": bson.A{}},
		{"options": bson.M{"expireAfterSeconds": int64(60)}, "indexes": bson.A{}},
		{"options": bson.M{"timeseries": bson.M{"timeField": "waktu", "asing": 1}}, "indexes": bson.A{}},
		{"options": bson.M{"timeseries": bson.M{"metaField": "sensor"}}, "indexes": bson.A{}},
		{"options": bson.M{"clusteredIndex": true}, "indexes": bson.A{}},
		{"options": bson.M{"clusteredIndex": bson.M{"key": bson.M{"lain": 1}, "unique": true}}, "indexes": bson.A{}},
	}
	for i, doc := range bad {
		raw, e := bson.Marshal(doc)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = parseMongoMeta(raw); e == nil {
			t.Fatalf("meta buruk %d lolos: %v", i, doc)
		}
	}
	port := startMongo63(t)
	ctx := context.Background()
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	writeBundle := func(views map[string]string) string {
		dir := t.TempDir()
		sub := filepath.Join(dir, "hl_src72")
		if e = os.MkdirAll(sub, 0o700); e != nil {
			t.Fatal(e)
		}
		raw, e := bson.Marshal(bson.M{"_id": 1})
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(sub, "sumber.bson"), raw, 0o600); e != nil {
			t.Fatal(e)
		}
		for name, on := range views {
			meta, e := bson.Marshal(bson.M{"options": bson.M{"viewOn": on, "pipeline": bson.A{}}, "indexes": bson.A{}})
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(sub, name+".meta.bson"), meta, 0o600); e != nil {
				t.Fatal(e)
			}
		}
		return dir
	}
	for label, views := range map[string]map[string]string{
		"sumber hilang": {"yatim": "tidak_ada"},
		"siklus":        {"satu": "dua", "dua": "satu"},
	} {
		if e = (inputSet{profile: p, database: "hl_src72"}).restoreDB(writeBundle(views), "hl_dst72"); e == nil {
			t.Fatal(label, "lolos")
		}
		names, e := conn.list()
		if e != nil {
			t.Fatal(e)
		}
		for _, n := range names {
			if n == "hl_dst72" {
				t.Fatal(label, "target parsial tertinggal")
			}
		}
	}
}
