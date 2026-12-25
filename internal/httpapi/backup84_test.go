package httpapi

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestDisabledTargetBundleRetention84(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc84", []byte("baik84"), 0600) != nil {
		t.Fatal("sumber berkas")
	}
	plan := schedule{ID: "jadwal84", Name: "files:all", Retention: 2}
	ids := []string{}
	run := func(i int) {
		t.Helper()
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
				if atomicWrite(dir+"/bundle-"+b.ID, b) != nil {
					t.Fatal("penanda versi", i)
				}
				ids = append(ids, b.ID)
			}
		}
		if len(ids) != i+1 {
			t.Fatal("versi baru tidak tercatat", ids)
		}
	}
	run(0)
	run(1)
	for _, id := range ids {
		if !regular(targetDir + "/" + id + ".zip") {
			t.Fatal("salinan awal hilang", id)
		}
	}
	paused := x
	paused.Enabled = false
	if atomicWrite(dir+"/targets", []target{paused}) != nil {
		t.Fatal("jeda tujuan")
	}
	run(2)
	run(3)
	for _, id := range ids[:2] {
		var b bundle
		if !readJSON(dir+"/bundle-"+id, &b) || b.Copies[x.ID] == "" {
			t.Fatal("metadata salinan tujuan dijeda terhapus", id)
		}
		if regular(m.bundlePath(b, "")) {
			t.Fatal("versi lokal lama tidak dibersihkan retensi", id)
		}
		if digest(targetDir+"/"+id+".zip") != b.Hash {
			t.Fatal("salinan tujuan dijeda terhapus retensi", id)
		}
	}
	for _, id := range ids[2:] {
		var b bundle
		if !readJSON(dir+"/bundle-"+id, &b) || digest(m.bundlePath(b, "")) != b.Hash || regular(targetDir+"/"+id+".zip") {
			t.Fatal("versi lokal baru atau salinan tujuan dijeda tidak sesuai", id)
		}
	}
	if atomicWrite(dir+"/targets", []target{x}) != nil {
		t.Fatal("aktifkan tujuan")
	}
	run(4)
	for _, id := range ids[:2] {
		if regular(targetDir+"/"+id+".zip") || regular(dir+"/bundle-"+id) {
			t.Fatal("retensi tidak jalan sesudah tujuan aktif lagi", id)
		}
	}
}

func TestDisabledTargetSQLiteRetention84(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	base := m.folder("database/SQLite")
	db, e := sqlite(base+"/catatan84.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(k INTEGER);INSERT INTO sample VALUES(84)"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	plan := schedule{ID: "jadwal84db", Name: "catatan84", Retention: 3}
	names := []string{}
	run := func(i int) {
		t.Helper()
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
					if regular(path) && os.Chtimes(path, stamp, stamp) != nil {
						t.Fatal("penanda versi", path)
					}
				}
			}
		}
		if len(names) != i+1 {
			t.Fatal("versi baru tidak tercatat", names)
		}
	}
	run(0)
	run(1)
	run(2)
	paused := x
	paused.Enabled = false
	if atomicWrite(dir+"/targets", []target{paused}) != nil {
		t.Fatal("jeda tujuan")
	}
	plan.Retention = 1
	run(3)
	for _, name := range names[:3] {
		if regular(home + "/backup/database/" + name + ".db") {
			t.Fatal("versi lokal lama tidak dibersihkan retensi", name)
		}
		if !validDB(targetDir + "/" + name + ".db") {
			t.Fatal("salinan SQLite tujuan dijeda terhapus retensi", name)
		}
	}
	if regular(targetDir + "/" + names[3] + ".db") {
		t.Fatal("salinan baru masuk tujuan dijeda")
	}
	if atomicWrite(dir+"/targets", []target{x}) != nil {
		t.Fatal("aktifkan tujuan")
	}
	run(4)
	for _, name := range names[:4] {
		if regular(targetDir + "/" + name + ".db") {
			t.Fatal("retensi salinan tidak jalan sesudah tujuan aktif lagi", name)
		}
	}
	if !validDB(targetDir + "/" + names[4] + ".db") {
		t.Fatal("salinan terakhir rusak")
	}
}
