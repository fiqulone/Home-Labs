package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func mongoProfile66(port int) profile {
	p := profile{ID: "mg66", Engine: "mongodb", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager63"
	p.Manager.Password = "manager-pass-63"
	return p
}

func TestMongoIndexRestore66(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	db := conn.mongoDB.Database("hl_src66")
	validator := bson.M{"$jsonSchema": bson.M{"bsonType": "object", "required": []string{"kode"}}}
	if e = db.CreateCollection(ctx, "catatan", options.CreateCollection().SetValidator(validator).SetValidationLevel("strict").SetValidationAction("error")); e != nil {
		t.Fatal(e)
	}
	col := db.Collection("catatan")
	docs := make([]any, 1200)
	for i := range docs {
		docs[i] = bson.M{"_id": i, "kode": "k" + strings.Repeat("x", i%7) + "-" + itoa66(i), "grup": i % 5, "dibuat": time.Unix(int64(1700000000+i), 0).UTC()}
	}
	if _, e = col.InsertMany(ctx, docs); e != nil {
		t.Fatal(e)
	}
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "kode", Value: 1}}, Options: options.Index().SetName("kode_unik66").SetUnique(true)},
		{Keys: bson.D{{Key: "grup", Value: 1}, {Key: "kode", Value: -1}}, Options: options.Index().SetName("grup_kode66").SetPartialFilterExpression(bson.M{"grup": bson.M{"$gte": 2}})},
		{Keys: bson.D{{Key: "dibuat", Value: 1}}, Options: options.Index().SetName("ttl66").SetExpireAfterSeconds(86400)},
		{Keys: bson.D{{Key: "catatan", Value: "text"}}, Options: options.Index().SetName("teks66").SetDefaultLanguage("none")},
	}
	if _, e = col.Indexes().CreateMany(ctx, indexes); e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if e = (inputSet{profile: p, database: "hl_src66"}).dump(zw); e != nil {
		t.Fatal("dump", e)
	}
	if e = zw.Close(); e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	zr, e := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if e != nil {
		t.Fatal(e)
	}
	seenMeta := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".meta.bson") {
			seenMeta = true
		}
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
	if !seenMeta {
		t.Fatal("metadata indeks tidak ikut dump")
	}
	if e = (inputSet{profile: p, database: "hl_src66"}).restoreDB(dir, "hl_dst66"); e != nil {
		t.Fatal("restore", e)
	}
	dst := conn.mongoDB.Database("hl_dst66").Collection("catatan")
	if n, e := dst.CountDocuments(ctx, bson.M{}); e != nil || n != 1200 {
		t.Fatal("jumlah dokumen", n, e)
	}
	cur, e := dst.Indexes().List(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var specs []bson.M
	if e = cur.All(ctx, &specs); e != nil {
		t.Fatal(e)
	}
	byName := map[string]bson.M{}
	for _, s := range specs {
		byName[s["name"].(string)] = s
	}
	for _, name := range []string{"_id_", "kode_unik66", "grup_kode66", "ttl66", "teks66"} {
		if byName[name] == nil {
			t.Fatalf("indeks %s hilang: %v", name, byName)
		}
	}
	if byName["kode_unik66"]["unique"] != true {
		t.Fatal("unique hilang", byName["kode_unik66"])
	}
	if _, e = dst.InsertOne(ctx, bson.M{"_id": 9999, "kode": docs[0].(bson.M)["kode"]}); e == nil {
		t.Fatal("duplikat kode lolos, indeks unik tidak bekerja")
	}
	if _, e = dst.InsertOne(ctx, bson.M{"_id": 9998, "tanpa": "kode"}); e == nil {
		t.Fatal("validator koleksi hilang")
	}
}

func itoa66(i int) string {
	if i == 0 {
		return "0"
	}
	out := ""
	for i > 0 {
		out = string(rune('0'+i%10)) + out
		i /= 10
	}
	return out
}

func TestMongoRestoreInterrupted66(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	dir := t.TempDir()
	sub := filepath.Join(dir, "hl_src66")
	if e = os.MkdirAll(sub, 0o700); e != nil {
		t.Fatal(e)
	}
	writeDocs := func(docs []bson.M) {
		var buf bytes.Buffer
		for _, d := range docs {
			raw, e := bson.Marshal(d)
			if e != nil {
				t.Fatal(e)
			}
			buf.Write(raw)
		}
		if e := os.WriteFile(filepath.Join(sub, "catatan.bson"), buf.Bytes(), 0o600); e != nil {
			t.Fatal(e)
		}
	}
	writeDocs([]bson.M{{"_id": 1, "v": "a"}, {"_id": 1, "v": "duplikat"}, {"_id": 2, "v": "b"}})
	if e = (inputSet{profile: p, database: "hl_src66"}).restoreDB(dir, "hl_dst66"); e == nil {
		t.Fatal("restore duplikat _id lolos")
	}
	names, e := conn.list()
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range names {
		if n == "hl_dst66" {
			t.Fatal("target parsial tertinggal sesudah interupsi insert")
		}
	}
	writeDocs([]bson.M{{"_id": 1, "v": "a"}, {"_id": 2, "v": "b"}})
	if e = (inputSet{profile: p, database: "hl_src66"}).restoreDB(dir, "hl_dst66"); e != nil {
		t.Fatal("retry restore gagal", e)
	}
	if n, e := conn.mongoDB.Database("hl_dst66").Collection("catatan").CountDocuments(ctx, bson.M{}); e != nil || n != 2 {
		t.Fatal("isi retry", n, e)
	}
}

func TestMongoBSONLimit66(t *testing.T) {
	big := bson.M{"_id": 1, "data": strings.Repeat("x", (16<<20)-64)}
	raw, e := bson.Marshal(big)
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) > 16<<20 {
		t.Fatal("dokumen uji melewati batas", len(raw))
	}
	count := 0
	if e = readDocuments(bytes.NewReader(raw), func(bson.Raw) error { count++; return nil }); e != nil || count != 1 {
		t.Fatal("dokumen mendekati 16 MiB ditolak", e, count)
	}
	over := make([]byte, 4)
	binary.LittleEndian.PutUint32(over, (16<<20)+1)
	if e = readDocuments(bytes.NewReader(over), func(bson.Raw) error { return nil }); e == nil {
		t.Fatal("ukuran di atas 16 MiB lolos")
	}
	if e = readDocuments(bytes.NewReader(raw[:len(raw)-1]), func(bson.Raw) error { return nil }); e == nil {
		t.Fatal("BSON terpotong lolos")
	}
	bad := append([]byte{}, raw[:64]...)
	bad[4] = 0xff
	if e = readDocuments(bytes.NewReader(bad), func(bson.Raw) error { return nil }); e == nil {
		t.Fatal("BSON rusak lolos")
	}
	if _, e = parseMongoMeta(bson.Raw{5, 0, 0, 0, 0}); e != nil {
		t.Fatal("meta kosong sah ditolak", e)
	}
	unknown, _ := bson.Marshal(bson.M{"asing": 1})
	if _, e = parseMongoMeta(unknown); e == nil {
		t.Fatal("meta asing lolos")
	}
}

func TestMongoEditorRole66(t *testing.T) {
	port := startMongo63(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := mongoProfile66(port)
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	if e = conn.create("hl_db66"); e != nil {
		t.Fatal(e)
	}
	if _, e = conn.mongoDB.Database("hl_db66").Collection("catatan").InsertOne(ctx, bson.M{"v": "isi-66"}); e != nil {
		t.Fatal(e)
	}
	call := func(method, userID, grantID string, x dbInput, want int) {
		t.Helper()
		r := httptest.NewRequest(method, "/", nil)
		r.SetPathValue("userId", userID)
		r.SetPathValue("grantId", grantID)
		w := httptest.NewRecorder()
		m.accounts(ctx, w, r, p, x, conn)
		if w.Code != want {
			t.Fatalf("%s %d != %d %s", method, w.Code, want, w.Body.String())
		}
	}
	call("POST", "", "", dbInput{Username: "hl_editor66", Password: "password-editor-66", TargetID: "hl_db66", Rights: []string{"read"}}, 200)
	up := p
	up.Manager.Username = "hl_editor66"
	up.Manager.Password = "password-editor-66"
	uc, e := up.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer uc.close()
	col := uc.mongoDB.Database("hl_db66").Collection("catatan")
	if n, e := col.CountDocuments(ctx, bson.M{}); e != nil || n != 1 {
		t.Fatal("read tidak bisa membaca", n, e)
	}
	if _, e = col.InsertOne(ctx, bson.M{"v": "x"}); e == nil {
		t.Fatal("read bisa insert")
	}
	if _, e = col.UpdateOne(ctx, bson.M{}, bson.M{"$set": bson.M{"v": "y"}}); e == nil {
		t.Fatal("read bisa update")
	}
	if _, e = col.DeleteOne(ctx, bson.M{}); e == nil {
		t.Fatal("read bisa delete")
	}
	if _, e = col.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "v", Value: 1}}}); e == nil {
		t.Fatal("read bisa buat indeks")
	}
	if e = uc.mongoDB.Database("hl_db66").CreateCollection(ctx, "baru"); e == nil {
		t.Fatal("read bisa buat koleksi")
	}
	if e = col.Drop(ctx); e == nil {
		t.Fatal("read bisa drop")
	}
	call("PATCH", "hl_editor66", "hl_db66", dbInput{Rights: []string{"readWrite"}}, 200)
	if _, e = col.InsertOne(ctx, bson.M{"v": "tulis-editor"}); e != nil {
		t.Fatal("readWrite tidak bisa insert", e)
	}
	if _, e = col.UpdateOne(ctx, bson.M{"v": "tulis-editor"}, bson.M{"$set": bson.M{"v": "diubah"}}); e != nil {
		t.Fatal("readWrite tidak bisa update", e)
	}
	if _, e = col.DeleteOne(ctx, bson.M{"v": "diubah"}); e != nil {
		t.Fatal("readWrite tidak bisa delete", e)
	}
	call("PATCH", "hl_editor66", "hl_db66", dbInput{Rights: []string{"read"}}, 200)
	if _, e = col.InsertOne(ctx, bson.M{"v": "sesudah-turun"}); e == nil {
		t.Fatal("turun ke read masih bisa insert di koneksi sama")
	}
}

func TestPGPublicExcess66(t *testing.T) {
	port := startPG62(t)
	ctx := context.Background()
	m := &module{auth: &auth{dir: t.TempDir()}, plans: map[string]plan{}}
	p := profile{ID: "pg66", Engine: "postgresql", Host: "127.0.0.1", Port: port}
	p.Manager.Username = "manager62"
	p.Manager.Password = "manager-pass-62"
	admin, e := p.postgres(ctx, "postgres")
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	if _, e = admin.ExecContext(ctx, "CREATE DATABASE hl_db66 TEMPLATE template0"); e != nil {
		t.Fatal(e)
	}
	if _, e = admin.ExecContext(ctx, "REVOKE ALL ON DATABASE hl_db66 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	inside, e := p.postgres(ctx, "hl_db66")
	if e != nil {
		t.Fatal(e)
	}
	defer inside.Close()
	if _, e = inside.ExecContext(ctx, "CREATE TABLE catatan66(v text)"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "POST", "/_core/databases/pg66/users", "", "", dbInput{Username: "hl_user66", Password: "password-awal-66", TargetID: "hl_db66", Rights: []string{"CREATE"}}, 200)
	if _, e = inside.ExecContext(ctx, "GRANT INSERT ON catatan66 TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg66/users/hl_user66/grants/hl_db66", "hl_user66", "hl_db66", dbInput{Rights: []string{"CONNECT"}}, 409)
	var canCreate bool
	if inside.QueryRowContext(ctx, "SELECT has_database_privilege('hl_user66','hl_db66','CREATE')").Scan(&canCreate) != nil || !canCreate {
		t.Fatal("hak lama berubah padahal downgrade ditolak PUBLIC")
	}
	if _, e = inside.ExecContext(ctx, "REVOKE INSERT ON catatan66 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "PATCH", "/_core/databases/pg66/users/hl_user66/grants/hl_db66", "hl_user66", "hl_db66", dbInput{Rights: []string{"CONNECT"}}, 200)
	if _, e = admin.ExecContext(ctx, "GRANT CONNECT ON DATABASE hl_db66 TO PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg66/users/hl_user66/grants/hl_db66", "hl_user66", "hl_db66", dbInput{ConfirmName: "hl_user66"}, 409)
	if _, e = admin.ExecContext(ctx, "REVOKE CONNECT ON DATABASE hl_db66 FROM PUBLIC"); e != nil {
		t.Fatal(e)
	}
	pgCall65(t, m, p, "DELETE", "/_core/databases/pg66/users/hl_user66/grants/hl_db66", "hl_user66", "hl_db66", dbInput{ConfirmName: "hl_user66"}, 204)
}
