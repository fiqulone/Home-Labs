package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"go.mongodb.org/mongo-driver/v2/bson"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRecipes36(t *testing.T) {
	var apps []app
	json.Unmarshal(catalog, &apps)
	if len(templates) != 26 || len(apps) != 30 {
		t.Fatal(len(templates))
	}
	for _, a := range apps {
		if _, native := nativeApps[a.ID]; native || a.ID == layarID {
			continue
		}
		t.Run(a.ID, func(t *testing.T) {
			d := t.TempDir()
			os.Mkdir(d+"/recipes", 0700)
			os.Mkdir(d+"/data", 0700)
			def := templates[a.ID]
			pins := pinSet{Arch: runtime.GOARCH, Images: map[string]string{}, Values: map[string]string{}}
			for _, s := range def.Services {
				for _, arch := range []string{"arm64", "amd64"} {
					if !digestPattern.MatchString(availablePins[s.Image][arch]) {
						t.Fatal(s.Image, arch)
					}
				}
				pins.Images[s.Image] = s.Image[:strings.LastIndex(s.Image, ":")] + "@" + availablePins[s.Image][runtime.GOARCH]
				for _, v := range s.Env {
					if strings.HasPrefix(v, "$") {
						pins.Values[v] = "example"
					}
				}
			}
			atomicWrite(d+"/recipes/"+a.ID+".lock", pins)
			m := (&auth{dir: d}).modules(http.NewServeMux(), "localhost", d)
			if _, ok := m.locks(a.ID); !ok {
				t.Fatal("lock")
			}
			in := installRequest{Port: def.Port}
			if in.Port < 1024 {
				in.Port += 10000
			}
			if _, ok := in.expand(a.ID, pins, true); !ok {
				t.Fatal("recipe")
			}
			if expected := map[string]string{"paperlessngx": "900s"}[a.ID]; expected != "" {
				check := in.services["app"].(obj)["healthcheck"].(obj)
				if check["start_period"] != expected || len(check["test"].([]string)) < 2 {
					t.Fatal("Pemeriksaan kesiapan")
				}
			}
			spec := obj{"services": in.services}
			if !prepareData(d, spec) || atomicWrite(d+"/compose.yaml", spec) != nil {
				t.Fatal("prepare")
			}
			if os.Getenv("HL_LAB_DOCKER") == "1" {
				home := t.TempDir()
				os.WriteFile(d+"/account", []byte("pending"), 0600)
				if Register(d, home) != nil {
					t.Fatal("HOME")
				}
				m.home = home
				r := httptest.NewRequest("POST", "/_core/deployments/validate", strings.NewReader(`{"appId":"`+a.ID+`","port":19388}`))
				w := httptest.NewRecorder()
				m.deploy(w, r)
				if w.Code != 200 || !strings.Contains(w.Body.String(), "planId") {
					t.Fatal(w.Code, w.Body.String())
				}
			}
			if cli := os.Getenv("HL_TEST_COMPOSE"); cli != "" {
				if out, e := exec.Command(cli, "-f", d+"/compose.yaml", "config", "--quiet").CombinedOutput(); e != nil {
					t.Fatal(e, string(out))
				}
			}
		})
	}
}
func TestBundles36(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("register")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: dir}).modules(mux, "localhost", home)
	call := func(method, path string, x obj, code int) obj {
		t.Helper()
		b, _ := json.Marshal(x)
		r := httptest.NewRequest(method, "/_core/backups"+path, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "test"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatal(path, w.Code, w.Body.String())
		}
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	files := m.folder("Files/sub")
	os.WriteFile(files+"/a.txt", []byte("Hello"), 0600)
	call("POST", "/targets", obj{"name": "mirror", "enabled": true}, 200)
	in := obj{"sourceId": "files:all"}
	in["planId"] = call("POST", "/validate", in, 200)["planId"]
	id := call("POST", "", in, 200)["id"].(string)
	call("POST", "", in, 409)
	call("PATCH", "/"+id, obj{"protected": true}, 200)
	rows, _ := m.loadTargets()
	for i, n := range []string{id, id + "~" + rows[0].ID} {
		base := "/" + n
		call("POST", base+"/verify", obj{}, 200)
		dest := []string{"one", "two"}[i]
		key := call("POST", base+"/restore-plan", obj{}, 200)["planId"]
		call("POST", base+"/restore", obj{"name": dest, "planId": key, "confirmName": n}, 200)
		b, _ := os.ReadFile(home + "/restore/" + dest + "/sub/a.txt")
		if string(b) != "Hello" {
			t.Fatal("data")
		}
	}
	atomicWrite(dir+"/preferences", "night")
	if !m.scheduled(schedule{ID: "day", Name: "settings:panel", Retention: 1}) {
		t.Fatal("settings")
	}
	os.Symlink(home+"/backup", files+"/loop")
	if _, e := m.inputs("files:all"); e == nil {
		t.Fatal("recursion")
	}
	os.WriteFile(home+"/backup/files/"+id+".zip", []byte("bad"), 0600)
	call("POST", "/"+id+"/verify", obj{}, 409)
}
func testDump(t *testing.T, p profile, n string) {
	t.Helper()
	dir := t.TempDir()
	f, e := os.Create(filepath.Join(dir, "test.zip"))
	if e != nil {
		t.Fatal(e)
	}
	if p.Engine == "postgresql" && os.Getenv("HL_TEST_RESTORE") == "1" {
		db, e := p.postgres(context.Background(), n)
		if e != nil {
			t.Fatal(e)
		}
		_, e = db.Exec("CREATE TABLE sample(v int); INSERT INTO sample VALUES(37);CREATE SCHEMA detail53;CREATE TABLE detail53.sample(v int);INSERT INTO detail53.sample VALUES(53)")
		db.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	z := zip.NewWriter(f)
	if e = (inputSet{profile: p, database: n, kind: "database"}).dump(z); e != nil {
		t.Fatal(p.Engine, e)
	}
	if z.Close() != nil || f.Close() != nil || !unpack(f.Name(), dir) {
		t.Fatal("extract")
	}
	t.Log("Archive verified", p.Engine)
	if os.Getenv("HL_TEST_RESTORE") == "1" {
		t.Run("Transfer42", func(t *testing.T) { testTransfer42(t, p, n) })
	}
	if os.Getenv("HL_TEST_RESTORE") != "1" {
		return
	}
	ctx := context.Background()
	set := inputSet{profile: p, database: n}
	target := "hl_copy"
	if p.Engine == "mongodb" {
		path := dir + "/" + n + "/zzbroken.bson"
		if os.WriteFile(path, []byte{6, 0, 0, 0, 0}, 0600) != nil || set.restoreDB(dir, target) == nil || os.Remove(path) != nil {
			t.Fatal("BSON terpotong")
		}
	}
	if p.Engine == "postgresql" {
		path := dir + "/" + n + ".dump"
		raw, err := os.ReadFile(path)
		if err != nil || len(raw) < 100 || os.WriteFile(path, raw[:len(raw)/2], 0600) != nil || set.restoreDB(dir, target) == nil || os.WriteFile(path, raw, 0600) != nil {
			t.Fatal("dump terpotong")
		}
	}
	if e = set.restoreDB(dir, target); e != nil {
		t.Fatal("restore", e)
	}
	if p.Engine == "postgresql" {
		db, err := p.postgres(ctx, target)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var value int
		var owner string
		if err = db.QueryRow("SELECT v,pg_get_userbyid(relowner) FROM detail53.sample,pg_class WHERE oid='detail53.sample'::regclass").Scan(&value, &owner); err != nil || value != 53 || owner != p.Manager.Username {
			t.Fatal(value, owner, err)
		}
	}
	if set.restoreDB(dir, target) == nil {
		t.Fatal("duplicate")
	}
	if p.Engine != "redis" {
		var conn catalogs
		if p.Engine != "postgresql" {
			conn, e = p.connect(ctx)
			if e != nil {
				t.Fatal(e)
			}
			defer conn.close()
		}
		row := obj{"name": target}
		w := httptest.NewRecorder()
		catalogObjects(w, httptest.NewRequest("GET", "/?objects=1", nil), p, conn, row)
		expected := "sample"
		if p.Engine == "mongodb" {
			expected = "home_labs"
		}
		if w.Code != 200 || !strings.Contains(w.Body.String(), expected) {
			t.Fatal(p.Engine, w.Code, w.Body.String())
		}
		schema := target
		if p.Engine == "postgresql" {
			schema = "public"
		}
		if p.Engine == "mongodb" {
			schema = ""
		}
		for _, test := range []struct {
			suffix string
			code   int
		}{{"", 200}, {"&start=1", 400}, {"&start=25", 200}} {
			w = httptest.NewRecorder()
			catalogObjects(w, httptest.NewRequest("GET", "/?objects=1&object="+expected+"&schema="+schema+test.suffix, nil), p, conn, row)
			if w.Code != test.code || test.suffix == "" && (!strings.Contains(w.Body.String(), `"rows":[[`) || w.Header().Get("Cache-Control") != "private, no-store") {
				t.Fatal("Pratinjau", p.Engine, w.Code)
			}
		}
		w = httptest.NewRecorder()
		catalogObjects(w, httptest.NewRequest("GET", "/?objects=1&object=tidak_ada&schema="+schema, nil), p, conn, row)
		if w.Code != 404 {
			t.Fatal("Objek asing")
		}
		t.Log("Pratinjau dan daftar objek terverifikasi", p.Engine)
	}
	switch p.Engine {
	case "redis":
		c := p.redis()
		defer c.Close()
		keys, e := c.Keys(ctx, target+"_*").Result()
		if e != nil || len(keys) != 1 || c.Get(ctx, keys[0]).Val() != "test" || c.PTTL(ctx, keys[0]).Val() <= 0 {
			t.Fatal("redis")
		}
	case "postgresql":
		db, e := p.postgres(ctx, target)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
		var v int
		if db.QueryRow("SELECT v FROM sample").Scan(&v) != nil || v != 37 {
			t.Fatal("pg")
		}
	default:
		c, e := p.connect(ctx)
		if e != nil {
			t.Fatal(e)
		}
		defer c.close()
		if p.Engine == "mongodb" {
			if v, e := c.mongoDB.Database(target).Collection("home_labs").CountDocuments(ctx, bson.M{"test": 1}); e != nil || v != 1 {
				t.Fatal("mongo", e)
			}
		} else {
			var v int
			if c.sqlDB.QueryRow("SELECT COUNT(*) FROM "+target+".sample").Scan(&v) != nil || v < 1 {
				t.Fatal("sql")
			}
		}
	}
	t.Log("Restore verified", p.Engine)
}
