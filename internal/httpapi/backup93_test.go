package httpapi

import (
	"archive/zip"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var marker93 = []byte{0x68, 0x6c, 1, 0, 1}

type entry93 struct {
	name, body string
	extra      []byte
}

func zip93(t *testing.T, entries []entry93) string {
	t.Helper()
	path := t.TempDir() + "/arsip93.zip"
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	w := zip.NewWriter(f)
	for _, entry := range entries {
		var out interface{ Write([]byte) (int, error) }
		if entry.extra == nil {
			out, e = w.Create(entry.name)
		} else {
			out, e = w.CreateHeader(&zip.FileHeader{Name: entry.name, Method: zip.Deflate, Extra: entry.extra})
		}
		if e != nil {
			t.Fatal(e)
		}
		if _, e = out.Write([]byte(entry.body)); e != nil {
			t.Fatal(e)
		}
	}
	if w.Close() != nil || f.Close() != nil {
		t.Fatal("tutup arsip93")
	}
	return path
}

func TestFilesBackslashBackupRestore93(t *testing.T) {
	dir, home := t.TempDir()+"/state", t.TempDir()
	files := home + "/Files"
	if Init(dir) != nil || Register(dir, home) != nil || os.MkdirAll(files+`/folder\lama`, 0700) != nil || os.MkdirAll(files+`/kosong\`, 0700) != nil || os.MkdirAll(files+"/sub", 0700) != nil {
		t.Fatal("persiapan93")
	}
	want := map[string]string{
		"biasa.txt":                "biasa93",
		`catatan\penting.txt`:      "backslash93",
		`catatan%5Cpenting.txt`:    "literal93",
		"100%.txt":                 "persen93",
		`folder\lama/anak.txt`:     "anak93",
		`folder\lama/sub\lagi.txt`: "lagi93",
		`..\keluar.txt`:            "tetap93",
		`ujung\`:                   "ujung93",
		`\`:                        "satu93",
		"sub/berkas.txt":           "berkas93",
		`sub\berkas.txt`:           "subbackslash93",
	}
	for name, body := range want {
		if os.WriteFile(files+"/"+name, []byte(body), 0600) != nil {
			t.Fatal("tulis93", name)
		}
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	b, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) > 0 {
		t.Fatal("backup nama backslash93", failed)
	}
	path := m.bundlePath(b, "")
	z, e := zip.OpenReader(path)
	if e != nil {
		t.Fatal(e)
	}
	names := map[string][]byte{}
	for _, f := range z.File {
		if strings.Contains(f.Name, `\`) {
			t.Fatal("entri zip ber-backslash mentah93", f.Name)
		}
		names[f.Name] = f.Extra
	}
	z.Close()
	if len(names[`catatan%5Cpenting.txt`]) == 0 || len(names[`catatan%255Cpenting.txt`]) == 0 {
		t.Fatal("encoding entri93", names)
	}
	payload := t.TempDir() + "/payload"
	if os.Mkdir(payload, 0700) != nil || !unpack(path, payload) {
		t.Fatal("restore93")
	}
	for name, body := range want {
		got, e := os.ReadFile(payload + "/" + name)
		if e != nil || string(got) != body {
			t.Fatal("isi restore93", name, e, got)
		}
	}
	if st, e := os.Lstat(payload + `/kosong\`); e != nil || !st.IsDir() {
		t.Fatal("folder kosong backslash93", e)
	}
	if _, e := os.Lstat(filepath.Dir(payload) + "/keluar.txt"); !os.IsNotExist(e) {
		t.Fatal("restore keluar folder93")
	}
	if _, e := os.Lstat(payload + "/keluar.txt"); !os.IsNotExist(e) {
		t.Fatal("nama titik backslash berubah93")
	}
}

func TestForeignBackslashArchive93(t *testing.T) {
	double := append(append([]byte{}, marker93...), marker93...)
	for _, tc := range []struct {
		name  string
		extra []byte
		ok    bool
		file  string
	}{
		{`x\y`, nil, false, ""},
		{`..\x`, nil, false, ""},
		{`a\..\..\x`, nil, false, ""},
		{"../../x", nil, false, ""},
		{`a%5Cb`, nil, true, `a%5Cb`},
		{`a%5Cb`, marker93, true, `a\b`},
		{`..%5Cx`, marker93, true, `..\x`},
		{`a%255Cb`, marker93, true, `a%5Cb`},
		{`a/b%5Cc`, marker93, true, `a/b\c`},
		{`..%2Fx`, marker93, false, ""},
		{`%2E%2E/x`, marker93, false, ""},
		{"../x", marker93, false, ""},
		{`a%5cb`, marker93, false, ""},
		{"biasa.txt", marker93, false, ""},
		{`a%5Cb`, []byte{0x68, 0x6c, 1, 0, 2}, false, ""},
		{`a%5Cb`, double, false, ""},
		{`a%5Cb`, []byte{0x68, 0x6c, 5, 0, 1}, false, ""},
		{`a\`, marker93, false, ""},
	} {
		path := zip93(t, []entry93{{tc.name, "isi93", tc.extra}})
		out := t.TempDir() + "/out"
		if os.Mkdir(out, 0700) != nil {
			t.Fatal("persiapan asing93")
		}
		if got := unpack(path, out); got != tc.ok {
			t.Fatal("arsip asing93", tc.name, tc.extra, got)
		}
		if tc.ok {
			body, e := os.ReadFile(out + "/" + tc.file)
			if e != nil || string(body) != "isi93" {
				t.Fatal("hasil asing93", tc.name, tc.file, e)
			}
			continue
		}
		entries, e := os.ReadDir(out)
		if e != nil || len(entries) != 0 {
			t.Fatal("arsip ditolak meninggalkan berkas93", tc.name, entries, e)
		}
		if _, e := os.Lstat(filepath.Dir(out) + "/x"); !os.IsNotExist(e) {
			t.Fatal("zip-slip93", tc.name)
		}
	}
}

func TestOldBundleRestore93(t *testing.T) {
	path := zip93(t, []entry93{
		{"sub/", "", nil},
		{"sub/anak.txt", "anaklama93", nil},
		{`a%5Cb`, "literalama93", nil},
		{"100%.txt", "persenlama93", nil},
		{"biasa.txt", "biasalama93", nil},
	})
	out := t.TempDir() + "/out"
	if os.Mkdir(out, 0700) != nil || !unpack(path, out) {
		t.Fatal("bundle lama93")
	}
	for name, body := range map[string]string{
		"sub/anak.txt": "anaklama93",
		`a%5Cb`:        "literalama93",
		"100%.txt":     "persenlama93",
		"biasa.txt":    "biasalama93",
	} {
		got, e := os.ReadFile(out + "/" + name)
		if e != nil || string(got) != body {
			t.Fatal("isi bundle lama93", name, e, got)
		}
	}
}
