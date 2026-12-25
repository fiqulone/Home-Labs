package httpapi

import (
	"context"
	"crypto/rand"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestMongoLab(t *testing.T) {
	if os.Getenv("HL_TEST_FRESH_MONGO") != "1" {
		t.Skip()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	p := profile{ID: "test", Engine: "mongodb", Host: "127.0.0.1", Port: 59433}
	p.Manager.Username = "tester"
	p.Manager.Password = rand.Text()
	c, e := mongo.Connect(options.Client().SetHosts([]string{p.addr()}).SetDirect(true))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Disconnect(ctx)
	if e = c.Database("admin").RunCommand(ctx, bson.D{{Key: "createUser", Value: p.Manager.Username}, {Key: "pwd", Value: p.Manager.Password}, {Key: "roles", Value: bson.A{"root"}}}).Err(); e != nil {
		t.Fatal(e)
	}
	conn, e := p.connect(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.close()
	if e = conn.create("hl_demo"); e != nil {
		t.Fatal(e)
	}
	m := (&auth{dir: t.TempDir()}).modules(http.NewServeMux(), "localhost", t.TempDir())
	testEmptyCatalog(t, ctx, m, p, conn)
	x := dbInput{Username: "hl_app", Password: rand.Text(), TargetID: "hl_demo", Rights: []string{"read"}, ConfirmName: "hl_app", NewPassword: rand.Text()}
	call := func(method, path string, status int) {
		r := httptest.NewRequest(method, "/_core/databases/test/users"+path, nil)
		if path != "" {
			r.SetPathValue("userId", x.Username)
		}
		w := httptest.NewRecorder()
		m.catalogs(ctx, w, r, p, x)
		if w.Code != status {
			t.Fatal(method, path, w.Code, w.Body.String())
		}
	}
	call("POST", "", 200)
	call("GET", "", 200)
	check := func(read, write bool) {
		app := p
		app.Manager.Username = x.Username
		app.Manager.Password = x.Password
		a, e := app.connect(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer a.close()
		col := a.mongoDB.Database("hl_demo").Collection("home_labs")
		_, e = col.CountDocuments(ctx, bson.M{})
		if (e == nil) != read {
			t.Fatal("read", e)
		}
		_, e = col.InsertOne(ctx, bson.M{"test": 1})
		if (e == nil) != write {
			t.Fatal("write", e)
		}
	}
	check(true, false)
	x.Rights = []string{"readWrite"}
	call("PATCH", "/hl_app/grants/hl_demo", 200)
	check(true, true)
	docs := make([]bson.M, 2048)
	for i := range docs {
		docs[i] = bson.M{"seq": i}
	}
	if _, e := conn.mongoDB.Database("hl_demo").Collection("home_labs").InsertMany(ctx, docs); e != nil {
		t.Fatal(e)
	}
	testDump(t, p, "hl_demo")
	if os.Getenv("HL_TEST_RESTORE") == "1" {
		count, e := conn.mongoDB.Database("hl_copy").Collection("home_labs").CountDocuments(ctx, bson.M{})
		if e != nil || count != 2049 {
			t.Fatal(count, e)
		}
	}
	call("POST", "/hl_app/password-reset", 204)
	x.Password = x.NewPassword
	check(true, true)
	call("DELETE", "/hl_app/grants/hl_demo", 204)
	check(false, false)
}
