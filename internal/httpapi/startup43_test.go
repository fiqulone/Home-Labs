package httpapi

import (
	"archive/zip"
	"context"
	"database/sql"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPreview43(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE "daftar" ("no" integer, "nama" text); INSERT INTO daftar VALUES(2,'ab%'),(10,'Ab%'),(3,'abc'),(4,NULL),(8,x'6162')`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		filter, sort, dir, want string
		status                  int
	}{
		{"ab%", "no", "desc", `[["10","Ab%"],["2","ab%"]]`, 200},
		{"ab", "no", "asc", `[["2","ab%"],["3","abc"],["10","Ab%"]]`, 200},
		{"' OR 1=1 --", "", "", "[]", 200},
		{"", "no;drop table daftar", "asc", "", 400},
		{"", "no", "desc limit 0", "", 400},
	} {
		q := url.Values{"table": {"daftar"}, "q": {tc.filter}, "sort": {tc.sort}, "dir": {tc.dir}}
		w := httptest.NewRecorder()
		previewTable(w, httptest.NewRequest("GET", "/?"+q.Encode(), nil), db)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
func TestArchive43(t *testing.T) {
	for _, names := range [][]string{{"a", "a"}, {"a/b", "a"}, {"a", "a/b"}, {"../x/"}, {"a//"}, {"a/", "a"}, {"./"}, {"x\\y"}} {
		f, e := os.CreateTemp(t.TempDir(), "arsip")
		if e != nil {
			t.Fatal(e)
		}
		w := zip.NewWriter(f)
		for _, n := range names {
			if _, e = w.Create(n); e != nil {
				t.Fatal(e)
			}
		}
		if w.Close() != nil || f.Close() != nil || unpack(f.Name(), "") {
			t.Fatal(names)
		}
	}
}
func TestProbe43(t *testing.T) {
	for _, item := range []struct {
		id, dest string
		ok       bool
	}{{"paperlessngx", "/accounts/login/", true}, {"paperlessngx", "http://example.invalid/", false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/accounts/login/" {
				w.WriteHeader(200)
				return
			}
			if r.URL.Path != connectorPath(item.id) {
				w.WriteHeader(404)
				return
			}
			if item.dest != "" {
				http.Redirect(w, r, item.dest, 302)
				return
			}
			w.WriteHeader(200)
		}))
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		ok := connectorReady(ctx, srv.Listener.Addr().(*net.TCPAddr).Port, connectorPath(item.id))
		cancel()
		srv.Close()
		if ok != item.ok {
			t.Fatal(item.id, item.dest)
		}
	}
}
func TestInitialPassword43(t *testing.T) {
	pins := pinSet{Images: map[string]string{}}
	for _, svc := range templates["paperlessngx"].Services {
		pins.Images[svc.Image] = svc.Image
	}
	for _, pw := range []string{"singkat", strings.Repeat("a", 129), "tidak boleh spasi", "ekspansi$variabel", "ada\nbarisbaru"} {
		in := installRequest{Port: 19111, InitialPassword: pw}
		if _, ok := in.expand("paperlessngx", pins, true); ok {
			t.Fatal("Karakter tidak valid")
		}
	}
	in := installRequest{Port: 19111, InitialPassword: strings.Repeat("a", 19) + "!@."}
	if _, ok := in.expand("jellyfin", pins, false); ok {
		t.Fatal("Resep berbeda")
	}
	for _, real := range []bool{false, true} {
		if _, ok := in.expand("paperlessngx", pins, real); !ok {
			t.Fatal("Resep")
		}
		env := in.services["app"].(obj)["environment"].(map[string]string)
		if env["PAPERLESS_ADMIN_PASSWORD"] != in.InitialPassword || env["PAPERLESS_DBPASS"] == in.InitialPassword || strings.Contains(strings.Join(in.details, " "), in.InitialPassword) {
			t.Fatal("Pemisahan rahasia")
		}
	}
}

func TestVolume43(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("Registrasi")
	}
	m := module{auth: &auth{dir: dir}, home: home}
	path := m.appDir("paperlessngx")
	for _, folder := range []string{path, path + "/data", path + "/config"} {
		if err := os.Mkdir(folder, 0700); err != nil {
			t.Fatal(err)
		}
	}
	services := obj{}
	for name, service := range templates["paperlessngx"].Services {
		services[name] = obj{"volumes": bindData("./data/"+name, service.Data[0])}
	}
	spec := obj{"services": services}
	if !prepareData(path, spec) || atomicWrite(path+"/compose.yaml", spec) != nil {
		t.Fatal("Persiapan")
	}
	stage := m.staged(path, digest(path+"/compose.yaml"), spec)
	if !m.sameStage(stage) || atomicWrite(dir+"/installed-paperlessngx", obj{"id": "paperlessngx", "manifest": stage.hash, "inode": identity(path).Ino}) != nil {
		t.Fatal("Identitas")
	}
	for name, service := range templates["paperlessngx"].Services {
		src := path + "/data/" + name
		s := resumeService{Source: src, Target: service.Data[0], Inode: identity(src).Ino}
		if m.intact("paperlessngx", s) {
			t.Fatal(name)
		}
	}
	cache := path + "/data/app"
	before := resumeService{Source: cache, Inode: identity(cache).Ino, Target: templates["paperlessngx"].Services["app"].Data[0]}
	if os.Rename(cache, cache+".lama") != nil || os.Mkdir(cache, 0700) != nil {
		t.Fatal("Penggantian")
	}
	if m.intact("paperlessngx", before) || m.sameStage(stage) || m.discardStage(stage) {
		t.Fatal("Folder pengganti harus ditolak")
	}
}
