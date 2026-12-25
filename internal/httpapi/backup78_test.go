package httpapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReplicaRetentionProtected78(t *testing.T) {
	m, home, _, _, targetDir := replicaSetup57(t)
	base := m.folder("database/SQLite")
	db, e := sqlite(base+"/catatan78.db", true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(k INTEGER);INSERT INTO sample VALUES(78)"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	plan := schedule{ID: "jadwal78", Name: "catatan78", Retention: 2}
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
			name, found := strings.CutSuffix(entry.Name(), ".db")
			if found && !known[name] {
				names = append(names, name)
				stamp := time.Unix(int64(3000+i*3600), 0)
				for _, path := range []string{home + "/backup/database/" + entry.Name(), targetDir + "/" + entry.Name()} {
					if os.Chtimes(path, stamp, stamp) != nil {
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
	if atomicWrite(home+"/backup/database/"+names[0]+".db.lock", true) != nil {
		t.Fatal("proteksi versi pertama")
	}
	run(1)
	run(2)
	if !validDB(home+"/backup/database/"+names[0]+".db") || !validDB(targetDir+"/"+names[0]+".db") {
		t.Fatal("salinan versi terlindungi terhapus retensi")
	}
	if !regular(targetDir+"/"+names[1]+".db") || !regular(targetDir+"/"+names[2]+".db") {
		t.Fatal("versi retensi terakhir hilang dari salinan")
	}
	replicas, e := filepath.Glob(targetDir + "/*.db")
	if e != nil || len(replicas) != 3 {
		t.Fatal("jumlah salinan", replicas, e)
	}
	if atomicWrite(home+"/backup/database/"+names[0]+".db.lock", false) != nil {
		t.Fatal("lepas proteksi")
	}
	run(3)
	if regular(home+"/backup/database/"+names[0]+".db") || regular(targetDir+"/"+names[0]+".db") || regular(targetDir+"/"+names[1]+".db") {
		t.Fatal("retensi tidak jalan sesudah proteksi dilepas")
	}
	if !validDB(targetDir+"/"+names[2]+".db") || !validDB(targetDir+"/"+names[3]+".db") {
		t.Fatal("dua versi terakhir salinan rusak")
	}
}
