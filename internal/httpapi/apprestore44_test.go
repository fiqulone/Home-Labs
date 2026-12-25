package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestDataStamp44(t *testing.T) {
	dir := t.TempDir()
	file := dir + "/awal"
	if os.WriteFile(file, []byte("44"), 0600) != nil || dataStamp(dir) == "" {
		t.Fatal("Data")
	}
	for _, link := range []func(string, string) error{os.Link, os.Symlink} {
		if link(file, dir+"/lain") != nil || dataStamp(dir) != "" {
			t.Fatal("Tautan diterima")
		}
		if os.Remove(dir+"/lain") != nil {
			t.Fatal("Tautan")
		}
	}
}
func TestStackRestore44(t *testing.T) {
	if os.Getenv("HL_LAB_RESTORE44") != "1" {
		t.Skip("Memerlukan Docker laboratorium kosong")
	}
	runStack48(t, false)
	t.Run("Asinkron", func(t *testing.T) { runStack48(t, true) })
}
func runStack48(t *testing.T, async bool) {
	ctx := context.Background()
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("Volume")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: state, sessions: map[string]time.Time{"lab": time.Now().Add(time.Hour)}}).modules(mux, "localhost", home)
	if rows, e := m.containers(ctx); e != nil || len(rows) != 0 {
		t.Fatal("Laboratorium belum kosong")
	}
	id := "custom-arsip"
	dir := home + "/" + id
	services := obj{}
	for _, name := range []string{"first", "second"} {
		services[name] = obj{"image": "homelabs-test:local", "restart": "no", "command": []string{"/bin/busybox", "sleep", "3600"}, "volumes": bindData("./data/"+name, "/data")}
	}
	spec := obj{"services": services}
	if os.MkdirAll(dir+"/data", 0700) != nil || !prepareData(dir, spec) || atomicWrite(dir+"/compose.yaml", spec) != nil {
		t.Fatal("Compose")
	}
	write := func(name, val string) {
		t.Helper()
		if err := os.WriteFile(dir+"/data/"+name+"/file", []byte(val), 0640); err != nil {
			t.Fatal(err)
		}
	}
	for name := range services {
		write(name, name)
	}
	if err := compose(ctx, dir, id, "up", "-d", "--pull", "never", "--no-build"); err != nil {
		t.Fatal(err)
	}
	defer compose(ctx, dir, id, "down")
	manifest := digest(dir + "/compose.yaml")
	if !m.capture(ctx, id, manifest, spec) || atomicWrite(state+"/installed-"+id, obj{"id": id, "manifest": manifest, "inode": identity(dir).Ino}) != nil {
		t.Fatal("Registrasi")
	}
	if _, _, ok := m.pack("app:"+id, ""); ok {
		t.Fatal("Backup aktif diterima")
	}
	rows, _ := m.containers(ctx)
	for _, c := range rows {
		if !m.intent(c, "/stop", true) {
			t.Fatal("Status")
		}
	}
	if err := compose(ctx, dir, id, "stop", "-t", "1"); err != nil {
		t.Fatal(err)
	}
	b, _, ok := m.pack("app:"+id, "")
	if !ok || b.Stack == "" {
		t.Fatal("Arsip", ok, b.Kind, b.Expanded)
	}
	for name := range services {
		write(name, "baru")
	}
	x := obj{"mode": "application", "name": "lama", "confirmName": b.ID}
	call := func(op string, status int) obj {
		t.Helper()
		data, _ := json.Marshal(x)
		r := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(data))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab"})
		if async {
			r.Header.Set("Prefer", "respond-async")
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(op, w.Code, w.Body.String())
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	plan := func() { t.Helper(); x["planId"] = call("restore-plan", 200)["planId"] }
	plan()
	call("restore", 403)
	m.proof["lab"] = time.Now().Add(time.Minute)
	plan()
	write("first", "terbaru")
	call("restore", 409)
	plan()
	x["confirmName"] = "salah"
	call("restore", 409)
	x["confirmName"] = b.ID
	plan()
	if async {
		awaitRestore48(t, m, call("restore", 202)["jobId"].(string))
	} else {
		call("restore", 200)
	}
	call("restore", 409)
	call("restore-plan", 409)
	if files, e := os.ReadDir(home + "/restore/lama"); e != nil || len(files) != 1 || files[0].Name() != "data" {
		t.Fatal("Salinan berlebih")
	}
	if _, ok := m.stoppedStack(ctx, id); !ok {
		t.Fatal("Identitas hilang")
	}
	testExchange45(t, m, id, b.ID)
	for _, c := range rows {
		n := c["service"].(string)
		if info, e := os.Stat(dir + "/data/" + n + "/file"); e != nil || info.Mode().Perm() != 0640 {
			t.Fatal("Izin")
		}
		old, err := os.ReadFile(home + "/restore/lama/data/" + n + "/file")
		want := "baru"
		if n == "first" {
			want = "terbaru"
		}
		if err != nil || string(old) != want || !m.intent(c, "/start", true) {
			t.Fatal("Data lama atau identitas", n, err)
		}
		if err := exec.Command("docker", "--host", "unix://"+socket(), "start", c["id"].(string)).Run(); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("docker", "--host", "unix://"+socket(), "exec", c["id"].(string), "/bin/busybox", "cat", "/data/file").Output()
		if err != nil || string(out) != n {
			t.Fatal("Isi berbeda", n, err)
		}
	}
}
