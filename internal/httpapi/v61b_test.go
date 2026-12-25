package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func mount61b(t *testing.T, dir, size string) {
	t.Helper()
	if unix.Mount("tmpfs", dir, "tmpfs", 0, "size="+size+",mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	t.Cleanup(func() { unix.Unmount(dir, 0) })
}

func zip61b(t *testing.T, path string, expanded int) {
	t.Helper()
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create("doc")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(make([]byte, expanded)); e != nil {
		t.Fatal(e)
	}
	if z.Close() != nil || f.Close() != nil {
		t.Fatal("zip")
	}
}

func TestCapacityTotal61b(t *testing.T) {
	dir := t.TempDir()
	if capacityForTotal(dir, math.MaxInt64, 1) || capacityForTotal(dir, math.MaxInt64-10, 11) || capacityForTotal(dir, -1) || capacityForTotal(dir, 1, -1) {
		t.Fatal("overflow atau negatif lolos")
	}
	if !capacityForTotal(dir, 1, 2) {
		t.Fatal("kapasitas cukup ditolak")
	}
	home := t.TempDir()
	mount61b(t, home, "4194304")
	m := &module{home: home}
	big := t.TempDir() + "/big.zip"
	zip61b(t, big, 3<<20)
	if m.bundleCapacity(bundle{Size: 1, Expanded: 1}, big) {
		t.Fatal("expanded aktual diabaikan demi metadata kecil")
	}
	if m.bundleCapacity(bundle{Size: math.MaxInt64, Expanded: math.MaxInt64}, big) || m.bundleCapacity(bundle{Size: -1, Expanded: 1}, big) || m.bundleCapacity(bundle{}, big+"-tidak-ada") {
		t.Fatal("metadata overflow atau arsip hilang lolos")
	}
	small := t.TempDir() + "/small.zip"
	zip61b(t, small, 1<<20)
	if !m.bundleCapacity(bundle{Size: 1, Expanded: 1}, small) {
		t.Fatal("arsip muat ditolak")
	}
}

func TestExtractCapacity61b(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	mount61b(t, home, "8388608")
	if Init(state) != nil || Register(state, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc", make([]byte, 3<<20), 0600) != nil {
		t.Fatal("volume")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	b, _, ok := m.pack("files:all", "")
	if !ok {
		t.Fatal("pack")
	}
	x := obj{"name": "baru", "confirmName": b.ID}
	call := func(op string, status int) obj {
		t.Helper()
		data, _ := json.Marshal(x)
		req := httptest.NewRequest("POST", "/_core/backups/"+b.ID+"/"+op, bytes.NewReader(data))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "tester"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatal(op, w.Code, w.Body.String())
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	filler := home + "/filler"
	if os.WriteFile(filler, make([]byte, 2<<20), 0600) != nil {
		t.Fatal("filler")
	}
	call("restore-plan", 409)
	if _, e := os.Lstat(home + "/restore"); !os.IsNotExist(e) {
		t.Fatal("folder restore tercipta saat kapasitas kurang", e)
	}
	if os.Remove(filler) != nil {
		t.Fatal("hapus filler")
	}
	x["planId"] = call("restore-plan", 200)["planId"]
	if os.WriteFile(filler, make([]byte, 2<<20), 0600) != nil {
		t.Fatal("filler kedua")
	}
	call("restore", 409)
	if _, e := os.Lstat(home + "/restore"); !os.IsNotExist(e) {
		t.Fatal("residu ekstraksi saat kapasitas kurang", e)
	}
	if os.Remove(filler) != nil {
		t.Fatal("hapus filler kedua")
	}
	call("restore", 200)
	st, e := os.Stat(home + "/restore/baru/doc")
	if e != nil || st.Size() != 3<<20 {
		t.Fatal("hasil ekstraksi", st, e)
	}
	entries, e := os.ReadDir(home + "/restore")
	if e != nil || len(entries) != 1 || entries[0].Name() != "baru" {
		t.Fatal("residu staging", entries, e)
	}
}

func TestSQLiteRestoreCapacity61b(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	mount61b(t, home, "8388608")
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	mux := http.NewServeMux()
	m := (&auth{dir: state}).modules(mux, "localhost", home)
	src := state + "/src.db"
	db, e := sqlite(src, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE t(v BLOB);INSERT INTO t VALUES (zeroblob(2097152))"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	dir := m.folder("backup/database")
	p := dir + "/salinan61.db"
	if dir == "" || !copyDB(src, p) || atomicWrite(p+".json", digest(p)) != nil {
		t.Fatal("backup sqlite")
	}
	call := func(op, body string, status int) obj {
		t.Helper()
		req := httptest.NewRequest("POST", "/_core/backups/salinan61/"+op, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "tester"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatal(op, w.Code, w.Body.String())
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	plan := call("restore-plan", "{}", 200)["planId"].(string)
	filler := home + "/filler"
	if os.WriteFile(filler, make([]byte, 4<<20), 0600) != nil {
		t.Fatal("filler")
	}
	call("restore", `{"planId":"`+plan+`","confirmName":"salinan61","name":"pulih61"}`, 409)
	dst := home + "/database/SQLite/pulih61.db"
	if !sqliteTargetFree(dst) {
		t.Fatal("target parsial SQLite")
	}
	entries, e := os.ReadDir(home + "/database/SQLite")
	if e != nil || len(entries) != 0 {
		t.Fatal("residu SQLite", entries, e)
	}
	call("restore-plan", "{}", 409)
	if os.Remove(filler) != nil {
		t.Fatal("hapus filler")
	}
	plan = call("restore-plan", "{}", 200)["planId"].(string)
	call("restore", `{"planId":"`+plan+`","confirmName":"salinan61","name":"pulih61"}`, 200)
	if !validDB(dst) {
		t.Fatal("hasil restore SQLite tidak valid")
	}
}

func TestApplyAppCapacity61b(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	mount61b(t, home, "8388608")
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("volume")
	}
	m := &module{home: home, auth: &auth{dir: state}, plans: map[string]plan{}}
	path := state + "/app.zip"
	zip61b(t, path, 1024)
	req := httptest.NewRequest("POST", "/_core/backups/zip-app/restore", nil)
	for _, b := range []bundle{
		{ID: "zip-app", Source: "app:lab", Size: 1, Expanded: 16 << 20, Hash: digest(path)},
		{ID: "zip-app", Source: "app:lab", Size: math.MaxInt64, Expanded: math.MaxInt64, Hash: digest(path)},
	} {
		if m.applyApp(req, b, path, "stage61", "", nil) {
			t.Fatal("applyApp lolos tanpa kapasitas", b.Expanded)
		}
		if _, e := os.Lstat(home + "/restore"); !os.IsNotExist(e) {
			t.Fatal("stage tercipta saat kapasitas kurang", e)
		}
	}
}
