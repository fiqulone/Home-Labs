package httpapi

import (
	"crypto/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func replicaSetup57(t *testing.T) (*module, string, string, target, string) {
	t.Helper()
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", home)
	x := target{ID: "mirror57", Name: "cermin57", Enabled: true}
	targetDir := m.targetDir(x, true)
	if targetDir == "" || atomicWrite(dir+"/targets", []target{x}) != nil {
		t.Fatal("tujuan")
	}
	return m, home, dir, x, targetDir
}

func cancelAtReplication57(t *testing.T, j *backupTask) {
	t.Helper()
	for until := time.Now().Add(90 * time.Second); time.Now().Before(until); {
		var row obj
		if readJSON(j.file, &row) && row["phase"] == "Menyalin salinan ke tujuan" {
			if row["cancelable"] != true {
				t.Fatal("replikasi tidak dapat dibatalkan", row)
			}
			if !j.stop.CompareAndSwap(0, 1) {
				t.Fatal("pembatalan ditolak")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("fase replikasi tidak tercapai")
}

func TestReplicaCancelBundle57(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc", []byte("baik57"), 0600) != nil {
		t.Fatal("sumber")
	}
	prior, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) > 0 || digest(m.bundlePath(prior, x.ID)) != prior.Hash {
		t.Fatal("versi baik awal", failed)
	}
	big, e := os.Create(home + "/Files/big")
	if e != nil {
		t.Fatal(e)
	}
	buf := make([]byte, 1<<20)
	for range 128 {
		if _, e = rand.Read(buf); e != nil {
			t.Fatal(e)
		}
		if _, e = big.Write(buf); e != nil {
			t.Fatal(e)
		}
	}
	if big.Close() != nil {
		t.Fatal("berkas besar")
	}
	j := &backupTask{file: dir + "/job-backup-replica57", started: time.Now().Unix(), volume: stamp(home)}
	type result struct {
		b      bundle
		failed []string
		ok     bool
	}
	done := make(chan result, 1)
	go func() {
		b, f, ok := m.packJob("files:all", "", j)
		done <- result{b, f, ok}
	}()
	cancelAtReplication57(t, j)
	out := <-done
	if !out.ok || len(out.failed) != 1 || out.failed[0] != x.Name {
		t.Fatal("hasil batal", out.ok, out.failed)
	}
	if digest(m.bundlePath(out.b, "")) != out.b.Hash || !unpack(m.bundlePath(out.b, ""), "") {
		t.Fatal("cadangan lokal rusak")
	}
	if digest(m.bundlePath(prior, "")) != prior.Hash || digest(m.bundlePath(prior, x.ID)) != prior.Hash {
		t.Fatal("versi baik sebelumnya rusak")
	}
	entries, e := os.ReadDir(targetDir)
	if e != nil || len(entries) != 1 || entries[0].Name() != prior.ID+".zip" {
		t.Fatal("parsial terbit di tujuan", entries, e)
	}
	for _, b := range m.bundles() {
		if b.ID == out.b.ID && len(b.Copies) != 0 {
			t.Fatal("salinan batal tercatat", b.Copies)
		}
	}
}

func TestReplicaCancelSQLite57(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	base := m.folder("database/SQLite")
	db, e := sqlite(base+"/catatan57.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(v BLOB);INSERT INTO sample VALUES(randomblob(67108864))"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	j := &backupTask{file: dir + "/job-backup-sqlite57", started: time.Now().Unix(), volume: stamp(home)}
	done := make(chan string, 1)
	go func() { done <- m.archiveJob("catatan57", j) }()
	cancelAtReplication57(t, j)
	name := <-done
	local := home + "/backup/database/" + name + ".db"
	if name == "" || !validDB(local) {
		t.Fatal("cadangan lokal rusak", name)
	}
	entries, e := os.ReadDir(targetDir)
	if e != nil || len(entries) != 0 {
		t.Fatal("parsial terbit di tujuan", entries, e)
	}
	if missing := m.missingCopies(name); len(missing) != 1 || missing[0] != x.Name {
		t.Fatal("salinan batal tercatat lengkap", missing)
	}
}

func TestReplicaRetentionBundle57(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc", []byte("v57"), 0600) != nil {
		t.Fatal("sumber")
	}
	plan := schedule{ID: "jadwal57", Name: "files:all", Retention: 2}
	ids := []string{}
	for i := range 6 {
		if !m.scheduled(plan) {
			t.Fatal("jadwal", i)
		}
		known := map[string]bool{}
		for _, id := range ids {
			known[id] = true
		}
		for _, b := range m.bundles() {
			if !known[b.ID] {
				b.At = int64(1000 + i)
				if i == 0 {
					b.Protected = true
				}
				if atomicWrite(dir+"/bundle-"+b.ID, b) != nil {
					t.Fatal("penanda versi")
				}
				ids = append(ids, b.ID)
			}
		}
		if len(ids) != i+1 {
			t.Fatal("versi baru tidak tercatat", ids)
		}
		if i == 4 {
			var older bundle
			if !readJSON(dir+"/bundle-"+ids[3], &older) || !m.dropBundle(older) || regular(m.bundlePath(older, "")) || !regular(m.bundlePath(older, x.ID)) {
				t.Fatal("persiapan yatim")
			}
		}
	}
	kept := map[string]bool{}
	for _, b := range m.bundles() {
		kept[b.ID] = true
		if digest(m.bundlePath(b, "")) != b.Hash || digest(m.bundlePath(b, x.ID)) != b.Hash {
			t.Fatal("versi tersimpan rusak", b.ID)
		}
	}
	if len(kept) != 3 || !kept[ids[0]] || !kept[ids[4]] || !kept[ids[5]] {
		t.Fatal("retensi metadata", kept, ids)
	}
	replicas, e := os.ReadDir(targetDir)
	if e != nil || len(replicas) != 3 {
		t.Fatal("retensi salinan", replicas, e)
	}
	for _, entry := range replicas {
		if !kept[strings.TrimSuffix(entry.Name(), ".zip")] {
			t.Fatal("salinan lama tertinggal", entry.Name())
		}
	}
	locals, e := filepath.Glob(home + "/backup/files/*.zip")
	if e != nil || len(locals) != 3 {
		t.Fatal("retensi lokal", locals, e)
	}
}

func TestReplicaRetentionSQLite57(t *testing.T) {
	m, home, _, x, targetDir := replicaSetup57(t)
	base := m.folder("database/SQLite")
	db, e := sqlite(base+"/catatan57.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(k INTEGER);INSERT INTO sample VALUES(57)"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	plan := schedule{ID: "jadwal57db", Name: "catatan57", Retention: 2}
	names := []string{}
	for i := range 4 {
		if !m.scheduled(plan) {
			t.Fatal("jadwal", i)
		}
		known := map[string]bool{}
		for _, name := range names {
			known[name] = true
		}
		entries, e := os.ReadDir(home + "/backup/database")
		if e != nil {
			t.Fatal(e)
		}
		for _, entry := range entries {
			if name, found := strings.CutSuffix(entry.Name(), ".db"); found && !known[name] {
				names = append(names, name)
				stamp := time.Unix(int64(2000+i*3600), 0)
				for _, path := range []string{home + "/backup/database/" + entry.Name(), targetDir + "/" + entry.Name()} {
					if os.Chtimes(path, stamp, stamp) != nil {
						t.Fatal("penanda versi")
					}
				}
			}
		}
		if len(names) != i+1 {
			t.Fatal("versi baru tidak tercatat", names)
		}
	}
	manual := m.archive("catatan57")
	if manual == "" || !m.scheduled(plan) {
		t.Fatal("salinan manual atau jadwal lanjutan")
	}
	locals, e := filepath.Glob(home + "/backup/database/*.db")
	if e != nil || len(locals) != 3 {
		t.Fatal("retensi lokal", locals, e)
	}
	replicas, e := filepath.Glob(targetDir + "/*.db")
	if e != nil || len(replicas) != 3 {
		t.Fatal("retensi salinan", replicas, e)
	}
	for _, path := range append(locals, replicas...) {
		if !validDB(path) {
			t.Fatal("versi tersimpan rusak", path)
		}
	}
	if !regular(targetDir+"/"+manual+".db") || !regular(targetDir+"/"+names[3]+".db") {
		t.Fatal("salinan manual atau terakhir baik terhapus")
	}
	if missing := m.missingCopies(names[3]); len(missing) != 0 {
		t.Fatal("terakhir baik tidak lengkap", missing, x.Name)
	}
	for _, name := range names[:2] {
		if regular(home+"/backup/database/"+name+".db") || regular(targetDir+"/"+name+".db") || regular(targetDir+"/"+name+".db.json") {
			t.Fatal("versi lama tertinggal", name)
		}
	}
}
