package httpapi

import (
	"os"
	"testing"
)

func TestStage41(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil {
		t.Fatal("HOME")
	}
	m := module{auth: &auth{dir: dir}, home: home}
	path := home + "/sample"
	for _, d := range []string{path, path + "/data", path + "/config"} {
		if os.Mkdir(d, 0700) != nil {
			t.Fatal(d)
		}
	}
	spec := obj{"services": obj{"app": obj{"volumes": bindData("./data/app", "/data")}}}
	if !prepareData(path, spec) || atomicWrite(path+"/compose.yaml", spec) != nil {
		t.Fatal("prepare")
	}
	stage := m.staged(path, digest(path+"/compose.yaml"), spec)
	file := path + "/data/app/file"
	if os.WriteFile(file, []byte("ok"), 0600) != nil || m.discardStage(stage) || !regular(file) {
		t.Fatal("data")
	}
	if os.Remove(file) != nil || !m.discardStage(stage) {
		t.Fatal("retry")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("residu")
	}
}
func TestMarkers41(t *testing.T) {
	for engine, files := range map[string][]string{"mysql": {"ibdata1", "mysql/"}, "mariadb": {"mysql/", "ibdata1"}, "postgresql": {"PG_VERSION", "global/", "global/pg_control"}, "redis": {"appendonlydir/", "appendonlydir/appendonly.aof.manifest"}, "mongodb": {"WiredTiger", "WiredTiger.wt"}} {
		dir := t.TempDir()
		for _, file := range files {
			if databaseFiles(engine, dir) {
				t.Fatal(engine, file)
			}
			var err error
			if file[len(file)-1] == '/' {
				err = os.Mkdir(dir+"/"+file, 0700)
			} else {
				err = os.WriteFile(dir+"/"+file, []byte("test"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if !databaseFiles(engine, dir) {
			t.Fatal(engine)
		}
	}
}
func TestCorruptProtection41(t *testing.T) {
	file := t.TempDir() + "/test.db"
	if lockedBackup(file) || os.WriteFile(file+".lock", []byte("{"), 0600) != nil || !lockedBackup(file) {
		t.Fatal("metadata")
	}
	if os.Remove(file+".lock") != nil || os.Symlink("missing", file+".lock") != nil || !lockedBackup(file) {
		t.Fatal("tautan")
	}
}
