package httpapi

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppBackslashBackupRestore94(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	id := "custom94"
	app := home + "/" + id
	if Init(dir) != nil || Register(dir, home) != nil || os.MkdirAll(app+`/data/folder\lama`, 0700) != nil || os.MkdirAll(app+`/data/kosong\`, 0700) != nil {
		t.Fatal("persiapan94")
	}
	want := map[string]string{
		"compose.yaml":               "services: {}\n",
		"data/biasa.txt":             "biasa94",
		`data/catatan\penting.txt`:   "backslash94",
		`data/catatan%5Cpenting.txt`: "literal94",
		"data/100%.txt":              "persen94",
		`data/folder\lama/anak.txt`:  "anak94",
		`data/..\keluar.txt`:         "tetap94",
		`data/ujung\`:                "ujung94",
		`config\lama.txt`:            "konfig94",
		`data\di-luar.txt`:           "luar94",
	}
	for name, body := range want {
		if os.WriteFile(app+"/"+name, []byte(body), 0600) != nil || os.Chmod(app+"/"+name, 0640) != nil {
			t.Fatal("tulis94", name)
		}
	}
	if atomicWrite(dir+"/installed-"+id, obj{"id": id, "manifest": digest(app + "/compose.yaml"), "inode": identity(app).Ino}) != nil {
		t.Fatal("registrasi94")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	m.engine = func(context.Context, string, string) ([]byte, error) {
		return json.Marshal([]container{{ID: strings.Repeat("a", 64), Names: []string{"/app"}, State: "exited", Labels: map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": "app"}}})
	}
	b, failed, ok := m.pack("app:"+id, "")
	if !ok || len(failed) > 0 {
		t.Fatal("backup app nama backslash94", failed)
	}
	path := m.bundlePath(b, "")
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	marked := map[string]bool{}
	for _, f := range z.File {
		if strings.Contains(f.Name, `\`) {
			t.Fatal("entri zip app ber-backslash mentah94", f.Name)
		}
		isMarked, valid := entryNameMarked(f.Extra)
		if !valid {
			t.Fatal("extra entri app tidak valid94", f.Name)
		}
		marked[f.Name] = isMarked
	}
	z.Close()
	for _, name := range []string{`data/catatan%5Cpenting.txt`, `data/catatan%255Cpenting.txt`, `data/folder%5Clama/`, `data/kosong%5C/`, `config%5Clama.txt`, `data%5Cdi-luar.txt`} {
		if !marked[name] {
			t.Fatal("entri app tidak ter-encode bertanda94", name, marked)
		}
	}
	if marked["data/biasa.txt"] || marked["compose.yaml"] {
		t.Fatal("entri app biasa ikut bertanda94", marked)
	}
	payload := t.TempDir() + "/payload"
	if os.Mkdir(payload, 0700) != nil || !unpack(path, payload) {
		t.Fatal("restore generik94")
	}
	for name, body := range want {
		got, e := os.ReadFile(payload + "/" + name)
		if e != nil || string(got) != body {
			t.Fatal("isi restore generik94", name, e, got)
		}
	}
	if st, e := os.Lstat(payload + `/data/kosong\`); e != nil || !st.IsDir() {
		t.Fatal("folder kosong backslash app94", e)
	}
	if _, e := os.Lstat(filepath.Dir(payload) + "/keluar.txt"); !os.IsNotExist(e) {
		t.Fatal("restore app keluar folder94")
	}
	stage := t.TempDir() + "/stage"
	if os.Mkdir(stage, 0700) != nil || !unpackEntries(path, stage, nil, true) || !stackAttributes(path, stage) {
		t.Fatal("restore data app94")
	}
	for name, body := range want {
		if !strings.HasPrefix(name, "data/") && name != "compose.yaml" {
			if _, e := os.Lstat(stage + "/" + name); !os.IsNotExist(e) {
				t.Fatal("restore data app membawa berkas luar94", name, e)
			}
			continue
		}
		got, e := os.ReadFile(stage + "/" + name)
		if e != nil || string(got) != body {
			t.Fatal("isi restore data app94", name, e, got)
		}
	}
	for _, name := range []string{`data/catatan\penting.txt`, `data/catatan%5Cpenting.txt`, `data/folder\lama/anak.txt`} {
		if st, e := os.Stat(stage + "/" + name); e != nil || st.Mode().Perm() != 0640 {
			t.Fatal("mode restore data app94", name, e, st)
		}
	}
	if st, e := os.Lstat(stage + `/data/kosong\`); e != nil || !st.IsDir() {
		t.Fatal("folder kosong restore data app94", e)
	}
	extra := []byte{0x75, 0x78, 11, 0, 1, 4}
	extra = binary.LittleEndian.AppendUint32(extra, uint32(os.Geteuid()))
	extra = binary.LittleEndian.AppendUint32(append(extra, 4), uint32(os.Getegid()))
	oldPath := t.TempDir() + "/lama94.zip"
	oldFile, e := os.Create(oldPath)
	if e != nil {
		t.Fatal(e)
	}
	oldZip := zip.NewWriter(oldFile)
	for _, entry := range []struct {
		name, body string
		mode       os.FileMode
	}{
		{"data/", "", os.ModeDir | 0700},
		{`data/a%5Cb.txt`, "literalama94", 0640},
		{"data/100%.txt", "persenlama94", 0640},
	} {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate, Extra: extra}
		header.SetMode(entry.mode)
		out, e := oldZip.CreateHeader(header)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = out.Write([]byte(entry.body)); e != nil {
			t.Fatal(e)
		}
	}
	if oldZip.Close() != nil || oldFile.Close() != nil {
		t.Fatal("tutup bundle app lama94")
	}
	oldStage := t.TempDir() + "/stage-lama"
	if os.Mkdir(oldStage, 0700) != nil || !unpackEntries(oldPath, oldStage, nil, true) || !stackAttributes(oldPath, oldStage) {
		t.Fatal("restore bundle app lama94")
	}
	for name, body := range map[string]string{`data/a%5Cb.txt`: "literalama94", "data/100%.txt": "persenlama94"} {
		got, e := os.ReadFile(oldStage + "/" + name)
		if e != nil || string(got) != body {
			t.Fatal("isi bundle app lama94", name, e, got)
		}
		if st, e := os.Stat(oldStage + "/" + name); e != nil || st.Mode().Perm() != 0640 {
			t.Fatal("mode bundle app lama94", name, e, st)
		}
	}
}
