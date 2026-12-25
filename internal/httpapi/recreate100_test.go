package httpapi

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func copyTree100(t *testing.T, src, dst string) {
	t.Helper()
	e := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := dst + strings.TrimPrefix(path, src)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.Mkdir(target, info.Mode().Perm())
		}
		if !info.Mode().IsRegular() {
			return os.ErrInvalid
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	if e != nil {
		t.Fatal("salin HOME", e)
	}
}

func copiedHome100(t *testing.T, root, state string, stack *stack99) (string, *http.ServeMux, *module) {
	t.Helper()
	home := root + "/home-baru"
	copyTree100(t, root+"/home-lama", home)
	if identity(home+"/paperlessngx").Ino == identity(root+"/home-lama/paperlessngx").Ino {
		t.Fatal("inode salinan tidak berubah")
	}
	if os.RemoveAll(root+"/home-lama") != nil || atomicWrite(state+"/filesystem", stamp(home)) != nil {
		t.Fatal("ikat HOME baru")
	}
	if os.Mkdir(state+"/bin", 0700) != nil {
		t.Fatal("bin")
	}
	script := "#!/bin/sh\necho \"$@\" >> " + state + "/compose100.log\ncase \" $* \" in\n*\" up \"*) /usr/bin/touch " + state + "/recreated100 ;;\nesac\ntest -f compose.yaml\n"
	if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
		t.Fatal("docker palsu")
	}
	t.Setenv("HL_DOCKER_SOCKET", state+"/docker.sock")
	t.Setenv("PATH", state+"/bin")
	mux := http.NewServeMux()
	m := (&auth{dir: state, sessions: map[string]time.Time{"lab99": time.Now().Add(time.Hour)}}).modules(mux, "localhost", home)
	switched := false
	m.engine = func(ctx context.Context, verb, path string) ([]byte, error) {
		if _, e := os.Lstat(state + "/recreated100"); e == nil && !switched {
			switched = true
			stack.ids = map[string]string{"app": strings.Repeat("d", 64), "database": strings.Repeat("e", 64), "redis": strings.Repeat("f", 64)}
			stack.mounts = mounts99(home)
			stack.state = "running"
		}
		return stack.engine(ctx, verb, path)
	}
	m.proof["lab99"] = time.Now().Add(time.Hour)
	if !m.ready() {
		t.Fatal("HOME baru belum siap")
	}
	return home, mux, m
}

func containerCall100(t *testing.T, mux *http.ServeMux, method, path string) (int, []byte) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader("{}"))
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: "lab99"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

func containerRow100(t *testing.T, mux *http.ServeMux, service string) obj {
	t.Helper()
	code, data := containerCall100(t, mux, "GET", "/_core/containers")
	var rows []obj
	if code != 200 || json.Unmarshal(data, &rows) != nil {
		t.Fatal("daftar container", code, string(data))
	}
	for _, row := range rows {
		if row["service"] == service {
			return row
		}
	}
	t.Fatal("container tidak ada", service, rows)
	return nil
}

func TestRecreateMovedCrossFS100(t *testing.T) {
	root, state, _, stack, b := setup99(t)
	home, mux, m := copiedHome100(t, root, state, stack)
	row := containerRow100(t, mux, "app")
	if row["managed"] != false || row["recoverable"] != true || row["id"] != strings.Repeat("a", 64) {
		t.Fatal("container lama tidak ditandai dapat dipulihkan", row)
	}
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+strings.Repeat("a", 64)+"/start")
	if code != 200 {
		t.Fatal("start container lama sesudah pindah lintas filesystem", code, string(data))
	}
	log, _ := os.ReadFile(state + "/compose100.log")
	if !strings.Contains(string(log), "config -q") || !strings.Contains(string(log), "up -d --force-recreate") {
		t.Fatal("panel tidak recreate lewat compose", string(log))
	}
	dir := home + "/paperlessngx"
	var resume resumePlan
	var installed struct {
		ID, Manifest string
		Inode        uint64
	}
	if !readJSON(state+"/resume-paperlessngx", &resume) || !readJSON(state+"/installed-paperlessngx", &installed) {
		t.Fatal("metadata sesudah recreate")
	}
	if installed.Inode != identity(dir).Ino || !m.owned("paperlessngx") {
		t.Fatal("inode instalasi belum direkonsiliasi", installed, identity(dir).Ino)
	}
	for name, s := range resume.Services {
		if s.ID != stack.ids[name] || !strings.HasPrefix(s.Source, dir+"/data/") || s.Inode != identity(s.Source).Ino || !s.Enabled {
			t.Fatal("resume sesudah recreate", name, s)
		}
		for _, extra := range s.Extra {
			if !strings.HasPrefix(extra.Source, dir+"/data/") || extra.Inode != identity(extra.Source).Ino {
				t.Fatal("bind tambahan sesudah recreate", name, extra)
			}
		}
	}
	row = containerRow100(t, mux, "app")
	if row["managed"] != true || row["id"] != strings.Repeat("d", 64) {
		t.Fatal("container baru tidak terkelola", row)
	}
	for _, name := range []string{"app", "redis", "database"} {
		code, data = containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids[name]+"/stop")
		if code != 200 {
			t.Fatal("stop ID baru", name, code, string(data))
		}
	}
	x := obj{"mode": "application", "name": "lintas100", "confirmName": b.ID}
	code, plan := restoreCall99(t, mux, b, "restore-plan", x)
	if code != 200 {
		t.Fatal("restore-plan sesudah recreate lintas filesystem", code, plan)
	}
	x["planId"] = plan["planId"]
	code, out := restoreCall99(t, mux, b, "restore", x)
	if code != 200 {
		t.Fatal("restore sesudah recreate lintas filesystem", code, out)
	}
	got, e := os.ReadFile(dir + "/data/app/index99")
	if e != nil || string(got) != "HOME LABS dokumen99" {
		t.Fatal("isi sesudah restore", string(got), e)
	}
	if _, e := os.Lstat(dir + "/data/app/penanda99"); !os.IsNotExist(e) {
		t.Fatal("penanda sesudah backup masih aktif")
	}
	for _, name := range []string{"database", "redis", "app"} {
		code, data = containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids[name]+"/start")
		if code != 200 {
			t.Fatal("start ID baru", name, code, string(data))
		}
	}
	log, _ = os.ReadFile(state + "/compose100.log")
	if strings.Count(string(log), "up -d --force-recreate") != 1 {
		t.Fatal("recreate berulang tanpa perubahan bind", string(log))
	}
}

func TestStartStopNewIDReconcile100(t *testing.T) {
	root, state, _, stack, _ := setup99(t)
	var resume resumePlan
	if !readJSON(state+"/resume-paperlessngx", &resume) {
		t.Fatal("resume awal")
	}
	for name, s := range resume.Services {
		s.Enabled = true
		resume.Services[name] = s
	}
	if atomicWrite(state+"/resume-paperlessngx", resume) != nil {
		t.Fatal("intent awal")
	}
	home, mux, m := copiedHome100(t, root, state, stack)
	stack.ids = map[string]string{"app": strings.Repeat("d", 64), "database": strings.Repeat("e", 64), "redis": strings.Repeat("f", 64)}
	stack.mounts = mounts99(home)
	stack.state = "running"
	row := containerRow100(t, mux, "app")
	if row["managed"] != false || row["recoverable"] != true {
		t.Fatal("ID baru tidak ditandai dapat direkonsiliasi", row)
	}
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids["app"]+"/stop")
	if code != 200 {
		t.Fatal("stop ID baru sebelum rekonsiliasi", code, string(data))
	}
	if !readJSON(state+"/resume-paperlessngx", &resume) || resume.Services["app"].ID != stack.ids["app"] || resume.Services["app"].Enabled || !m.owned("paperlessngx") {
		t.Fatal("rekonsiliasi ID baru", resume)
	}
	for _, name := range []string{"database", "app"} {
		code, data = containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids[name]+"/start")
		if code != 200 {
			t.Fatal("start ID baru", name, code, string(data))
		}
	}
	if _, e := os.Lstat(state + "/compose100.log"); !os.IsNotExist(e) {
		t.Fatal("adopsi ID baru memanggil compose")
	}
}

func TestMovedForeignBindRejected100(t *testing.T) {
	root, state, _, stack, _ := setup99(t)
	home, mux, _ := copiedHome100(t, root, state, stack)
	stack.ids = map[string]string{"app": strings.Repeat("d", 64), "database": strings.Repeat("e", 64), "redis": strings.Repeat("f", 64)}
	stack.mounts = mounts99(home)
	stack.mounts["app"][1].Source = root + "/di-luar"
	stack.state = "exited"
	beforeResume, _ := os.ReadFile(state + "/resume-paperlessngx")
	beforeInstalled, _ := os.ReadFile(state + "/installed-paperlessngx")
	row := containerRow100(t, mux, "app")
	if row["recoverable"] == true {
		t.Fatal("bind asing ditandai dapat dipulihkan", row)
	}
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids["app"]+"/start")
	if code != 403 {
		t.Fatal("bind asing diterima", code, string(data))
	}
	afterResume, _ := os.ReadFile(state + "/resume-paperlessngx")
	afterInstalled, _ := os.ReadFile(state + "/installed-paperlessngx")
	if string(beforeResume) != string(afterResume) || string(beforeInstalled) != string(afterInstalled) {
		t.Fatal("metadata berubah pada bind asing")
	}
	if _, e := os.Lstat(state + "/compose100.log"); !os.IsNotExist(e) {
		t.Fatal("bind asing memanggil compose")
	}
}

func TestStopOldThenStartRecreates100(t *testing.T) {
	root, state, _, stack, _ := setup99(t)
	_, mux, m := copiedHome100(t, root, state, stack)
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids["app"]+"/stop")
	if code != 200 {
		t.Fatal("stop container lama", code, string(data))
	}
	if _, e := os.Lstat(state + "/compose100.log"); !os.IsNotExist(e) {
		t.Fatal("stop container lama memanggil compose")
	}
	if !m.owned("paperlessngx") {
		t.Fatal("identitas HOME baru belum diadopsi sesudah stop")
	}
	row := containerRow100(t, mux, "app")
	if row["managed"] != true {
		t.Fatal("container lama belum terkelola sesudah adopsi", row)
	}
	code, data = containerCall100(t, mux, "POST", "/_core/containers/"+stack.ids["app"]+"/start")
	if code != 200 {
		t.Fatal("start container bind lama", code, string(data))
	}
	log, _ := os.ReadFile(state + "/compose100.log")
	if strings.Count(string(log), "up -d --force-recreate") != 1 {
		t.Fatal("start bind lama tidak recreate", string(log))
	}
	row = containerRow100(t, mux, "app")
	if row["id"] != strings.Repeat("d", 64) || row["managed"] != true {
		t.Fatal("container hasil recreate", row)
	}
}

func TestRecreateMissingService100(t *testing.T) {
	root, state, _, stack, _ := setup99(t)
	_, mux, _ := copiedHome100(t, root, state, stack)
	delete(stack.ids, "database")
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+strings.Repeat("a", 64)+"/restart")
	if code != 200 {
		t.Fatal("restart dengan layanan hilang", code, string(data))
	}
	var resume resumePlan
	if !readJSON(state+"/resume-paperlessngx", &resume) || resume.Services["database"].ID != strings.Repeat("e", 64) || !resume.Services["database"].Enabled {
		t.Fatal("layanan hilang tidak dibuat ulang", resume)
	}
}

func TestRecreateComposeFailureKeepsIdentity100(t *testing.T) {
	root, state, _, stack, _ := setup99(t)
	_, mux, _ := copiedHome100(t, root, state, stack)
	script := "#!/bin/sh\necho \"$@\" >> " + state + "/compose100.log\ncase \" $* \" in\n*\" up \"*) exit 1 ;;\nesac\ntest -f compose.yaml\n"
	if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
		t.Fatal("docker gagal")
	}
	beforeResume, _ := os.ReadFile(state + "/resume-paperlessngx")
	beforeInstalled, _ := os.ReadFile(state + "/installed-paperlessngx")
	code, data := containerCall100(t, mux, "POST", "/_core/containers/"+strings.Repeat("a", 64)+"/start")
	if code != 409 {
		t.Fatal("compose gagal diterima", code, string(data))
	}
	afterResume, _ := os.ReadFile(state + "/resume-paperlessngx")
	afterInstalled, _ := os.ReadFile(state + "/installed-paperlessngx")
	if string(beforeResume) != string(afterResume) || string(beforeInstalled) != string(afterInstalled) {
		t.Fatal("metadata berubah saat compose gagal")
	}
}
