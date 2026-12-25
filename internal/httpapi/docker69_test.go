package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type fake69 struct {
	fixture   fixture61c
	status    string
	actions   []string
	mount     string
	downList  bool
	downPost  bool
	downCheck bool
}

func (fake *fake69) engine(_ context.Context, verb, path string) ([]byte, error) {
	if verb == "GET" && path == "/containers/json?all=true" {
		if fake.downList {
			return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
		}
		return json.Marshal([]container{{ID: fake.fixture.id, Names: []string{"/demo-app"}, State: fake.status, Labels: fake.fixture.labels}})
	}
	if verb == "GET" {
		if fake.downCheck {
			return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
		}
		mount := fake.mount
		if mount == "" {
			mount = fake.fixture.appDir + "/data"
		}
		return json.Marshal(obj{"Id": fake.fixture.id, "Config": obj{"Labels": fake.fixture.labels}, "HostConfig": obj{"RestartPolicy": obj{"Name": "no"}}, "State": obj{"Status": fake.status}, "Mounts": []obj{{"Source": mount, "Destination": "/data", "Type": "bind"}}})
	}
	action := path[strings.LastIndex(path, "/"):]
	fake.actions = append(fake.actions, action)
	if fake.downPost {
		return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
	}
	if action == "/stop" {
		fake.status = "exited"
	} else {
		fake.status = "running"
	}
	return nil, nil
}
func (fake *fake69) call(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	fake.fixture.mux.ServeHTTP(w, httptest.NewRequest(method, "/_core/containers/"+fake.fixture.id+path, nil))
	return w
}

func TestExternalStopStart69(t *testing.T) {
	ctx := context.Background()
	const epoch = "boot69/111/100"
	t.Run("enabled-dihentikan-eksternal", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "running"}
		f.m.engine = fake.engine
		if !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 0 || f.plan(t).Boot != epoch {
			t.Fatal(fake.actions, f.plan(t))
		}
		fake.status = "exited"
		if f.m.resume(ctx, "demo", epoch) || strings.Join(fake.actions, ",") != "/start" || fake.status != "running" || !f.plan(t).Services["app"].Enabled {
			t.Fatal(fake.actions, fake.status, f.plan(t))
		}
		if !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 1 || f.records("Pemeriksaan boot selesai") != 1 {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("enabled-dihentikan-eksternal-volume-kosong", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "running"}
		f.m.engine = fake.engine
		if !f.m.resume(ctx, "demo", epoch) {
			t.Fatal(f.plan(t))
		}
		fake.status = "exited"
		if os.Remove(f.appDir+"/data/db") != nil {
			t.Fatal("hapus data")
		}
		if f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 0 || !f.plan(t).Services["app"].Enabled {
			t.Fatal(fake.actions, f.plan(t))
		}
		if os.WriteFile(f.appDir+"/data/db", []byte("x"), 0600) != nil {
			t.Fatal("pulihkan data")
		}
		if f.m.resume(ctx, "demo", epoch) || strings.Join(fake.actions, ",") != "/start" || !f.m.resume(ctx, "demo", epoch) {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("disabled-dihidupkan-eksternal", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake69{fixture: f, status: "exited"}
		f.m.engine = fake.engine
		if !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 0 {
			t.Fatal(fake.actions, f.plan(t))
		}
		fake.status = "running"
		if f.m.resume(ctx, "demo", epoch) || strings.Join(fake.actions, ",") != "/stop" || fake.status != "exited" || f.plan(t).Services["app"].Enabled {
			t.Fatal(fake.actions, fake.status, f.plan(t))
		}
		if !f.m.resume(ctx, "demo", epoch) || len(fake.actions) != 1 {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
}

func TestSocketLostMidOperation69(t *testing.T) {
	ctx := context.Background()
	t.Run("stop-gagal-intent-utuh-lalu-berhasil", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "running", downPost: true}
		f.m.engine = fake.engine
		before, e := os.ReadFile(f.state + "/resume-demo")
		if e != nil {
			t.Fatal(e)
		}
		w := fake.call(t, "POST", "/stop")
		after, _ := os.ReadFile(f.state + "/resume-demo")
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || strings.Contains(w.Body.String(), "hilang.sock") || string(before) != string(after) || fake.status != "running" {
			t.Fatal(w.Code, w.Body.String(), string(before), string(after), fake.status)
		}
		fake.downPost = false
		if w := fake.call(t, "POST", "/stop"); w.Code != 200 || f.plan(t).Services["app"].Enabled || fake.status != "exited" {
			t.Fatal(w.Code, w.Body.String(), f.plan(t), fake.status)
		}
	})
	t.Run("start-gagal-intent-utuh-lalu-berhasil", func(t *testing.T) {
		f := setup61c(t, false)
		fake := &fake69{fixture: f, status: "exited", downPost: true}
		f.m.engine = fake.engine
		before, _ := os.ReadFile(f.state + "/resume-demo")
		w := fake.call(t, "POST", "/start")
		after, _ := os.ReadFile(f.state + "/resume-demo")
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || string(before) != string(after) || fake.status != "exited" {
			t.Fatal(w.Code, w.Body.String(), string(before), string(after), fake.status)
		}
		fake.downPost = false
		if w := fake.call(t, "POST", "/start"); w.Code != 200 || !f.plan(t).Services["app"].Enabled || fake.status != "running" {
			t.Fatal(w.Code, w.Body.String(), f.plan(t), fake.status)
		}
	})
	t.Run("daftar-gagal-lalu-berhasil-tanpa-restart-panel", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "running", downList: true}
		f.m.engine = fake.engine
		w := httptest.NewRecorder()
		f.mux.ServeHTTP(w, httptest.NewRequest("GET", "/_core/containers", nil))
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") {
			t.Fatal(w.Code, w.Body.String())
		}
		fake.downList = false
		w = httptest.NewRecorder()
		f.mux.ServeHTTP(w, httptest.NewRequest("GET", "/_core/containers", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), f.id) {
			t.Fatal(w.Code, w.Body.String())
		}
	})
	t.Run("resume-socket-hilang-lalu-kembali", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "exited", downCheck: true}
		f.m.engine = fake.engine
		before, _ := os.ReadFile(f.state + "/resume-demo")
		if f.m.resume(ctx, "demo", "boot69/222/200") {
			t.Fatal("resume socket hilang dianggap sukses")
		}
		after, _ := os.ReadFile(f.state + "/resume-demo")
		if string(before) != string(after) || len(fake.actions) != 0 {
			t.Fatal(string(before), string(after), fake.actions)
		}
		fake.downCheck = false
		fake.downPost = true
		if f.m.resume(ctx, "demo", "boot69/222/200") || f.plan(t).Services["app"].Attempt != "" || f.plan(t).Boot != "old" {
			t.Fatal(f.plan(t), fake.actions)
		}
		fake.downPost = false
		if f.m.resume(ctx, "demo", "boot69/222/200") || !f.m.resume(ctx, "demo", "boot69/222/200") || fake.status != "running" {
			t.Fatal(f.plan(t), fake.actions, fake.status)
		}
	})
	t.Run("gerbang-dependensi-socket-hilang", func(t *testing.T) {
		f := setup61c(t, false)
		plan := f.plan(t)
		databaseID := strings.Repeat("b", 64)
		app := plan.Services["app"]
		app.Depends = []string{"database"}
		plan.Services["app"] = app
		plan.Services["database"] = resumeService{ID: databaseID, Source: f.appDir + "/data", Target: "/data", Inode: identity(f.appDir + "/data").Ino, Enabled: true}
		plan.Order = []string{"database", "app"}
		if atomicWrite(f.state+"/resume-demo", plan) != nil {
			t.Fatal("plan dependensi")
		}
		status := map[string]string{f.id: "exited", databaseID: "running"}
		downCheck := true
		f.m.engine = func(_ context.Context, verb, path string) ([]byte, error) {
			if verb == "GET" && path == "/containers/json?all=true" {
				return json.Marshal([]container{
					{ID: f.id, Names: []string{"/demo-app"}, State: status[f.id], Labels: f.labels},
					{ID: databaseID, Names: []string{"/demo-database"}, State: status[databaseID], Labels: map[string]string{"com.docker.compose.project": "homelabs-demo", "com.docker.compose.service": "database"}},
				})
			}
			if verb == "GET" {
				if downCheck {
					return nil, errors.New("dial unix /hilang.sock: connect: no such file or directory")
				}
				return json.Marshal(obj{"State": obj{"Status": "running", "Health": obj{"Status": "healthy"}}})
			}
			status[f.id] = "running"
			return nil, nil
		}
		before, _ := os.ReadFile(f.state + "/resume-demo")
		w := httptest.NewRecorder()
		f.mux.ServeHTTP(w, httptest.NewRequest("POST", "/_core/containers/"+f.id+"/start", nil))
		after, _ := os.ReadFile(f.state + "/resume-demo")
		if w.Code != 503 || !strings.Contains(w.Body.String(), "Docker Engine tidak tersedia") || string(before) != string(after) || status[f.id] != "exited" {
			t.Fatal(w.Code, w.Body.String(), string(before), string(after), status)
		}
		downCheck = false
		w = httptest.NewRecorder()
		f.mux.ServeHTTP(w, httptest.NewRequest("POST", "/_core/containers/"+f.id+"/start", nil))
		if w.Code != 200 || !f.plan(t).Services["app"].Enabled || status[f.id] != "running" {
			t.Fatal(w.Code, w.Body.String(), f.plan(t), status)
		}
	})
	t.Run("socket-nyata-hilang-lalu-kembali", func(t *testing.T) {
		dir, err := os.MkdirTemp("", "hl69-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		path := dir + "/docker.sock"
		serve := func() net.Listener {
			listener, e := net.Listen("unix", path)
			if e != nil {
				t.Fatal(e)
			}
			go http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("OK"))
			}))
			return listener
		}
		t.Setenv("HL_DOCKER_SOCKET", path)
		listener := serve()
		if _, e := engine(ctx, "GET", "/_ping"); e != nil {
			t.Fatal(e)
		}
		listener.Close()
		if _, e := engine(ctx, "GET", "/_ping"); e == nil {
			t.Fatal("socket hilang dianggap terhubung")
		}
		listener = serve()
		defer listener.Close()
		if _, e := engine(ctx, "GET", "/_ping"); e != nil {
			t.Fatal(e)
		}
	})
}

func TestLiveRestoreEpoch69(t *testing.T) {
	ctx := context.Background()
	t.Run("running-tidak-distart-ulang", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "running"}
		f.m.engine = fake.engine
		if !f.m.resume(ctx, "demo", "boot69/111/100") || !f.m.resume(ctx, "demo", "boot69/333/300") || len(fake.actions) != 0 || f.plan(t).Boot != "boot69/333/300" {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
	t.Run("exited-sesuai-intent", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "exited"}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", "boot69/111/100") || !f.m.resume(ctx, "demo", "boot69/111/100") || strings.Join(fake.actions, ",") != "/start" {
			t.Fatal(fake.actions, f.plan(t))
		}
		g := setup61c(t, false)
		other := &fake69{fixture: g, status: "exited"}
		g.m.engine = other.engine
		if !g.m.resume(ctx, "demo", "boot69/111/100") || len(other.actions) != 0 || g.plan(t).Services["app"].Enabled {
			t.Fatal(other.actions, g.plan(t))
		}
	})
	t.Run("mount-berubah-tidak-distart", func(t *testing.T) {
		f := setup61c(t, true)
		fake := &fake69{fixture: f, status: "exited", mount: f.appDir + "/lain"}
		f.m.engine = fake.engine
		if f.m.resume(ctx, "demo", "boot69/111/100") || len(fake.actions) != 0 || f.plan(t).Boot != "old" || !f.plan(t).Services["app"].Enabled {
			t.Fatal(fake.actions, f.plan(t))
		}
		fake.mount = ""
		if f.m.resume(ctx, "demo", "boot69/111/100") || !f.m.resume(ctx, "demo", "boot69/111/100") || strings.Join(fake.actions, ",") != "/start" {
			t.Fatal(fake.actions, f.plan(t))
		}
	})
}
