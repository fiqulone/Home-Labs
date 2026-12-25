package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type stack99 struct {
	id     string
	ids    map[string]string
	mounts map[string][]volumeBind
	state  string
}

func (s *stack99) engine(_ context.Context, verb, path string) ([]byte, error) {
	if verb == "GET" && path == "/containers/json?all=true" {
		rows := []container{}
		for name, id := range s.ids {
			rows = append(rows, container{ID: id, Names: []string{"/homelabs-" + s.id + "-" + name}, State: s.state, Labels: map[string]string{"com.docker.compose.project": "homelabs-" + s.id, "com.docker.compose.service": name}})
		}
		return json.Marshal(rows)
	}
	if verb == "GET" {
		for name, id := range s.ids {
			if strings.Contains(path, id) {
				return json.Marshal(obj{"Id": id, "Config": obj{"Labels": map[string]string{"com.docker.compose.project": "homelabs-" + s.id, "com.docker.compose.service": name}}, "HostConfig": obj{"RestartPolicy": obj{"Name": "no"}}, "State": obj{"Status": s.state}, "Mounts": s.mounts[name]})
			}
		}
		return nil, &engineError{Status: 404}
	}
	if strings.HasSuffix(path, "/stop") {
		s.state = "exited"
	} else {
		s.state = "running"
	}
	return nil, nil
}

func spec99() obj {
	vol := func(pairs ...string) []obj {
		out := []obj{}
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, bindData(pairs[i], pairs[i+1])[0])
		}
		return out
	}
	return obj{"services": obj{
		"app":      obj{"image": "ghcr.io/paperless-ngx/paperless-ngx@sha256:" + strings.Repeat("a", 64), "restart": "no", "depends_on": obj{"database": obj{"condition": "service_healthy"}, "redis": obj{"condition": "service_healthy"}}, "volumes": vol("./data/app", "/usr/src/paperless/data", "./data/app-1", "/usr/src/paperless/media", "./data/app-2", "/usr/src/paperless/export", "./data/app-3", "/usr/src/paperless/consume"), "environment": map[string]string{"PAPERLESS_DBHOST": "database", "PAPERLESS_DBPASS": "rahasia99", "PAPERLESS_REDIS": "redis://:rahasia99@redis:6379"}},
		"database": obj{"image": "postgres@sha256:" + strings.Repeat("b", 64), "restart": "no", "volumes": vol("./data/database", "/var/lib/postgresql/data"), "environment": map[string]string{"POSTGRES_PASSWORD": "rahasia99"}},
		"redis":    obj{"image": "redis@sha256:" + strings.Repeat("c", 64), "restart": "no", "volumes": vol("./data/redis", "/data"), "command": []string{"redis-server", "--appendonly", "yes", "--requirepass", "rahasia99"}},
	}}
}

func mounts99(home string) map[string][]volumeBind {
	root := home + "/paperlessngx/data"
	return map[string][]volumeBind{
		"app":      {{root + "/app", "/usr/src/paperless/data", "bind", 0}, {root + "/app-1", "/usr/src/paperless/media", "bind", 0}, {root + "/app-2", "/usr/src/paperless/export", "bind", 0}, {root + "/app-3", "/usr/src/paperless/consume", "bind", 0}},
		"database": {{root + "/database", "/var/lib/postgresql/data", "bind", 0}},
		"redis":    {{root + "/redis", "/data", "bind", 0}},
	}
}

func setup99(t *testing.T) (string, string, *module, *stack99, bundle) {
	t.Helper()
	root := t.TempDir()
	home, state := root+"/home-lama", root+"/state"
	if os.Mkdir(home, 0700) != nil || Init(state) != nil || Register(state, home) != nil {
		t.Fatal("register")
	}
	dir := home + "/paperlessngx"
	spec := spec99()
	if os.MkdirAll(dir+"/data", 0700) != nil || os.Mkdir(dir+"/config", 0700) != nil || !prepareData(dir, spec) || atomicWrite(dir+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	files := map[string]string{
		"/data/app/index99":                                   "HOME LABS dokumen99",
		"/data/app-1/documents/originals/0000001.png":         "PNG99",
		"/data/app-1/documents/archive/0000001.pdf":           "PDF99",
		"/data/app-1/documents/thumbnails/0000001.webp":       "WEBP99",
		"/data/database/PG_VERSION":                           "16\n",
		"/data/database/global/pg_control":                    "control99",
		"/data/database/base/16384/1259":                      "akun-admin99",
		"/data/redis/appendonlydir/appendonly.aof.manifest":   "manifest99",
		"/data/redis/appendonlydir/appendonly.aof.1.incr.aof": "hl_restore99 persisten",
	}
	for name, value := range files {
		if os.MkdirAll(dir+name[:strings.LastIndex(name, "/")], 0700) != nil || os.WriteFile(dir+name, []byte(value), 0600) != nil {
			t.Fatal("data", name)
		}
	}
	mounts := mounts99(home)
	ids := map[string]string{"app": strings.Repeat("a", 64), "database": strings.Repeat("b", 64), "redis": strings.Repeat("c", 64)}
	plan := resumePlan{Manifest: digest(dir + "/compose.yaml"), Services: map[string]resumeService{}, Order: []string{"database", "redis", "app"}}
	for name, list := range mounts {
		plan.Services[name] = resumeService{ID: ids[name], Source: list[0].Source, Target: list[0].Destination, Inode: identity(list[0].Source).Ino, Extra: list[1:]}
		for i := range plan.Services[name].Extra {
			s := plan.Services[name]
			s.Extra[i].Inode = identity(s.Extra[i].Source).Ino
			plan.Services[name] = s
		}
	}
	if atomicWrite(state+"/installed-paperlessngx", obj{"id": "paperlessngx", "manifest": plan.Manifest, "inode": identity(dir).Ino}) != nil || atomicWrite(state+"/resume-paperlessngx", plan) != nil {
		t.Fatal("identitas")
	}
	m := (&auth{dir: state, sessions: map[string]time.Time{"lab99": time.Now().Add(time.Hour)}}).modules(http.NewServeMux(), "localhost", home)
	stack := &stack99{id: "paperlessngx", ids: ids, mounts: mounts, state: "exited"}
	m.engine = stack.engine
	if _, ok := m.stoppedStack(context.Background(), "paperlessngx"); !ok {
		t.Fatal("stoppedStack awal")
	}
	b, failed, ok := m.pack("app:paperlessngx", "")
	if !ok || len(failed) != 0 || b.Stack == "" {
		t.Fatal("backup", ok, failed, b.Stack)
	}
	if os.WriteFile(dir+"/data/app/index99", []byte("berubah99"), 0600) != nil || os.WriteFile(dir+"/data/app/penanda99", []byte("baru"), 0600) != nil {
		t.Fatal("mutasi")
	}
	return root, state, m, stack, b
}

func moved99(t *testing.T, root, state string, stack *stack99) (string, *http.ServeMux, *module) {
	t.Helper()
	home := root + "/home-baru"
	if os.Rename(root+"/home-lama", home) != nil {
		t.Fatal("pindah folder")
	}
	stack.ids = map[string]string{"app": strings.Repeat("d", 64), "database": strings.Repeat("e", 64), "redis": strings.Repeat("f", 64)}
	stack.mounts = mounts99(home)
	stack.state = "exited"
	mux := http.NewServeMux()
	m := (&auth{dir: state, sessions: map[string]time.Time{"lab99": time.Now().Add(time.Hour)}}).modules(mux, "localhost", home)
	m.engine = stack.engine
	m.proof["lab99"] = time.Now().Add(time.Hour)
	return home, mux, m
}

func restoreCall99(t *testing.T, mux *http.ServeMux, b bundle, op string, x obj) (int, obj) {
	t.Helper()
	data, _ := json.Marshal(x)
	r := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(data))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab99"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var out obj
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestRestoreMovedFolder99(t *testing.T) {
	root, state, _, stack, b := setup99(t)
	home, mux, m := moved99(t, root, state, stack)
	x := obj{"mode": "application", "name": "pindah99", "confirmName": b.ID}
	code, plan := restoreCall99(t, mux, b, "restore-plan", x)
	if code != 200 {
		t.Fatal("restore-plan sesudah pindah folder", code, plan)
	}
	x["planId"] = plan["planId"]
	code, out := restoreCall99(t, mux, b, "restore", x)
	if code != 200 {
		t.Fatal("restore sesudah pindah folder", code, out)
	}
	dir := home + "/paperlessngx"
	for name, want := range map[string]string{"/data/app/index99": "HOME LABS dokumen99", "/data/app-1/documents/originals/0000001.png": "PNG99", "/data/app-1/documents/archive/0000001.pdf": "PDF99", "/data/database/base/16384/1259": "akun-admin99", "/data/redis/appendonlydir/appendonly.aof.1.incr.aof": "hl_restore99 persisten"} {
		got, e := os.ReadFile(dir + name)
		if e != nil || string(got) != want {
			t.Fatal("isi sesudah restore", name, string(got), e)
		}
	}
	if _, e := os.Lstat(dir + "/data/app/penanda99"); !os.IsNotExist(e) {
		t.Fatal("penanda sesudah backup masih aktif")
	}
	old, e := os.ReadFile(home + "/restore/pindah99/data/app/penanda99")
	if e != nil || string(old) != "baru" {
		t.Fatal("salinan lama", string(old), e)
	}
	var resume resumePlan
	if !readJSON(state+"/resume-paperlessngx", &resume) {
		t.Fatal("resume")
	}
	for name, s := range resume.Services {
		if s.ID != stack.ids[name] || !strings.HasPrefix(s.Source, dir+"/data/") || s.Inode != identity(s.Source).Ino {
			t.Fatal("identitas sesudah pindah", name, s)
		}
	}
	if _, ok := m.stoppedStack(context.Background(), "paperlessngx"); !ok {
		t.Fatal("stack berhenti tidak terverifikasi sesudah restore")
	}
}

func TestRestoreMovedFolderBindMismatch99(t *testing.T) {
	root, state, _, stack, b := setup99(t)
	_, mux, _ := moved99(t, root, state, stack)
	stack.mounts["app"][1].Source = root + "/di-luar"
	before, _ := os.ReadFile(state + "/resume-paperlessngx")
	x := obj{"mode": "application", "name": "pindah99", "confirmName": b.ID}
	code, out := restoreCall99(t, mux, b, "restore-plan", x)
	if code != 409 {
		t.Fatal("bind menyimpang diterima", code, out)
	}
	after, _ := os.ReadFile(state + "/resume-paperlessngx")
	if string(before) != string(after) {
		t.Fatal("resume berubah pada bind menyimpang")
	}
}

func TestRestoreMovedFolderComposeMismatch99(t *testing.T) {
	root, state, _, stack, b := setup99(t)
	home, mux, _ := moved99(t, root, state, stack)
	dir := home + "/paperlessngx"
	spec := spec99()
	spec["services"].(obj)["app"].(obj)["environment"] = map[string]string{"PAPERLESS_DBPASS": "lain99"}
	if atomicWrite(dir+"/compose.yaml", spec) != nil {
		t.Fatal("compose")
	}
	manifest := digest(dir + "/compose.yaml")
	var resume resumePlan
	if !readJSON(state+"/resume-paperlessngx", &resume) {
		t.Fatal("resume")
	}
	resume.Manifest = manifest
	if atomicWrite(state+"/resume-paperlessngx", resume) != nil || atomicWrite(state+"/installed-paperlessngx", obj{"id": "paperlessngx", "manifest": manifest, "inode": identity(dir).Ino}) != nil {
		t.Fatal("identitas")
	}
	x := obj{"mode": "application", "name": "pindah99", "confirmName": b.ID}
	code, out := restoreCall99(t, mux, b, "restore-plan", x)
	if code != 409 {
		t.Fatal("compose berbeda diterima", code, out)
	}
}
