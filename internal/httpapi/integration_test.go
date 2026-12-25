package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"homelabs/internal/monitor"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestInventory(t *testing.T) {
	data, e := os.ReadFile("../../docs/PENAMAAN-API.md")
	if e != nil {
		t.Fatal(e)
	}
	routes := regexp.MustCompile("(?m)^\\| (GET|POST|PATCH|DELETE) \\| `(/_core/[^`]+)`").FindAllStringSubmatch(string(data), -1)
	mux := http.NewServeMux()
	dir := t.TempDir() + "/panel"
	if e := Init(dir); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	h, e := handler("localhost", dir, monitor.Start(ctx, t.TempDir()), nil, mux)
	if e != nil {
		t.Fatal(e)
	}
	if len(routes) != 122 {
		t.Fatal(len(routes))
	}
	for _, pair := range routes {
		path := strings.ReplaceAll(pair[2], "databases/{id}/files", "databases/sqlite/files")
		path = regexp.MustCompile("\\{[^}]+\\}").ReplaceAllString(path, "example")
		_, rule := mux.Handler(httptest.NewRequest(pair[1], path, nil))
		if path != "/_core/setup" && path != "/_core/login" {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(pair[1], "http://localhost"+path, nil)
			r.Header.Set("Origin", "http://localhost")
			h.ServeHTTP(w, r)
			if w.Code != 401 {
				t.Error(path, w.Code)
			}
		}
		if rule == "" {
			t.Error(pair)
		}
	}
}
func TestEngines(t *testing.T) {
	pass := os.Getenv("HL_TEST_PASSWORD")
	if pass == "" {
		t.Skip("Memerlukan mesin uji khusus")
	}
	t.Setenv("HL_DB_ENDPOINTS", "postgresql@127.0.0.1:59431,redis@127.0.0.1:59432")
	mux := http.NewServeMux()
	a := auth{dir: t.TempDir(), sessions: map[string]time.Time{"example": time.Now().Add(10 * time.Minute)}}
	home := t.TempDir()
	os.WriteFile(a.dir+"/account", []byte("pending"), 0600)
	if Register(a.dir, home) != nil {
		t.Fatal("register")
	}
	m := a.modules(mux, "localhost", home)
	call := func(method, path string, in obj, status int) obj {
		b, _ := json.Marshal(in)
		if in == nil {
			b = nil
		}
		req := httptest.NewRequest(method, "/_core/databases"+path, bytes.NewReader(b))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "example"})
		if method == "DELETE" {
			req.Header.Set("X-Confirm-Name", fmt.Sprint(in["name"]))
			req.Header.Set("X-Confirmation-Token", fmt.Sprint(in["confirmationToken"]))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status || strings.Contains(w.Body.String(), pass) {
			t.Fatalf("%s %s: %d", method, path, w.Code)
		}
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	name := fmt.Sprint("hl_demo", time.Now().UnixNano())
	for _, engine := range []string{"postgresql", "redis"} {
		port, user := 59431, "tester"
		if engine == "redis" {
			port, user = 59432, "default"
		}
		data := obj{"engine": engine, "name": "test", "manager": obj{"username": user, "password": pass}, "host": "127.0.0.1", "port": port}
		call("POST", "/connection-tests", data, 200)
		id := "/" + call("POST", "", data, 200)["id"].(string)
		call("GET", id, nil, 200)
		call("GET", id+"/endpoints", nil, 200)
		path := id + "/keys"
		if engine == "redis" {
			call("GET", path+"?cursor=salah", nil, 400)
			call("GET", path+"?pageSize=101", nil, 400)
			call("GET", path+"?pageSize=1", nil, 200)
			call("GET", id+"/users?targetId=default", nil, 422)
			rp := profile{Host: "127.0.0.1", Port: port, Engine: engine}
			rp.Manager.Username = user
			rp.Manager.Password = pass
			c := rp.redis()
			defer c.Close()
			role := name + "_reader"
			ctx := t.Context()
			if e := c.ACLSetUser(ctx, role, "reset", "on", ">"+pass, "~"+name, "+get").Err(); e != nil {
				t.Fatal("Pengaturan ACL")
			}
			defer c.ACLDelUser(context.Background(), role)
			for _, k := range []string{name, name + "_lain"} {
				result := call("GET", id+"/users?targetId="+k, nil, 200)
				users := result["items"].([]any)
				if len(users) != 1 || users[0].(map[string]any)["name"] != role {
					t.Fatal("Cakupan akun")
				}
				rights := fmt.Sprint(users[0].(map[string]any)["rights"])
				if (k == name && rights != "[GET]") || (k != name && rights != "[]") {
					t.Fatal("Cakupan ACL", rights)
				}
				if c.Exists(ctx, k).Val() != 0 {
					t.Fatal("Key berubah")
				}
			}
			call("POST", path, obj{"name": name, "value": "test", "type": "lain"}, 422)
			for _, kind := range []string{"list", "set"} {
				key := name + "_" + kind
				args := obj{"name": key, "type": kind, "value": "pertama", "ttlSeconds": 120}
				call("POST", path, args, 200)
				args["value"] = "kedua"
				call("POST", path, args, 409)
				item := call("GET", path+"/"+key, nil, 200)
				if item["type"] != kind || item["count"] != float64(1) || item["ttl"].(float64) <= 0 {
					t.Fatal("Detail Redis", kind)
				}
				plan := call("GET", path+"/"+key+"/removal-plan", nil, 200)
				call("DELETE", path+"/"+key, plan, 204)
				call("GET", path+"/"+key, nil, 404)
			}
			call("POST", path, obj{"name": name, "value": "test", "ttlSeconds": 120}, 200)
		} else {
			path = id + "/catalogs"
			key := call("POST", path+"/validate", obj{"name": name}, 200)["planId"]
			call("POST", path, obj{"name": name, "planId": key}, 200)
			role := name + "_app"
			call("POST", id+"/users", obj{"targetId": name, "username": role, "password": pass}, 200)
			call("PATCH", id+"/users/"+role+"/grants/"+name, obj{"rights": []string{"TEMPORARY"}}, 200)
			call("DELETE", id+"/users/"+role+"/grants/"+name, obj{"name": role}, 204)
		}
		if os.Getenv("HL_TEST_DUMP") == "1" {
			p := profile{Host: "127.0.0.1", Engine: engine, Port: port}
			p.Manager.Username = user
			p.Manager.Password = pass
			testDump(t, p, name)
			target := name
			if engine == "redis" {
				target = ""
			}
			ex := call("POST", id+"/exports", obj{"targetId": target}, 200)
			link := "/exports/" + ex["exportId"].(string) + "/download"
			call("GET", id+link, nil, 200)
			call("GET", "/sqlite"+link, nil, 404)
			call("GET", "/other"+link, nil, 404)
			t.Log("Ekspor privat", engine)
			if os.Getenv("HL_TEST_RESTORE") == "1" && engine == "postgresql" {
				t.Setenv("HL_DB_RESTORE", "1")
				b, _, ok := m.pack("db:"+id[1:]+":"+name, "")
				if !ok {
					t.Fatal("pack")
				}
				invoke := func(endpoint string, x obj, status int) obj {
					data, _ := json.Marshal(x)
					req := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+endpoint, bytes.NewReader(data))
					req.AddCookie(&http.Cookie{Name: "hl_session", Value: "example"})
					if status == 202 {
						req.Header.Set("Prefer", "respond-async")
					}
					w := httptest.NewRecorder()
					mux.ServeHTTP(w, req)
					if w.Code != status {
						t.Fatal(endpoint, w.Code, w.Body.String())
					}
					var out obj
					json.Unmarshal(w.Body.Bytes(), &out)
					return out
				}
				x := obj{"name": "hl_api", "import": true, "confirmName": b.ID}
				x["planId"] = invoke("restore-plan", x, 200)["planId"]
				if invoke("restore", x, 200)["imported"] != true {
					t.Fatal("import")
				}
				invoke("restore", x, 409)
				t.Log("HTTP import verified")
				x["name"] = "hl_async48"
				x["planId"] = invoke("restore-plan", x, 200)["planId"]
				jobID := invoke("restore", x, 202)["jobId"].(string)
				awaitRestore48(t, m, jobID)
				db, err := p.postgres(t.Context(), "hl_async48")
				if err != nil {
					t.Fatal(err)
				}
				var v int
				if db.QueryRow("SELECT v FROM sample").Scan(&v) != nil || v != 37 {
					t.Fatal("isi impor")
				}
				db.Close()
				invoke("restore", x, 409)
				t.Log("Impor asinkron dan pembacaan ulang 37")
				incoming := obj{"name": "hl_copy42", "backupId": b.ID, "confirmName": b.ID}
				incoming["planId"] = call("POST", id+"/imports", incoming, 200)["planId"]
				if call("POST", id+"/imports", incoming, 200)["imported"] != true {
					t.Fatal("Impor profil")
				}
				call("POST", id+"/imports", incoming, 409)
			}
		}
		call("GET", path, nil, 200)
		call("GET", path+"/"+name, nil, 200)
		plan := call("GET", path+"/"+name+"/removal-plan", nil, 200)
		call("DELETE", path+"/"+name, plan, 204)
		call("DELETE", id+"/profile", nil, 204)
	}
}
