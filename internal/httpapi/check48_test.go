package httpapi

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestEpoch48(t *testing.T) {
	line := "123 (dockerd) S " + strings.Repeat("0 ", 18) + "456"
	a := daemonEpoch("boot", 123, line)
	b := daemonEpoch("boot", 123, strings.Replace(line, "456", "457", 1))
	if a != "boot/123/456" || a == b || !sameEpoch(a, "boot", "boot") || sameEpoch(a, b, "boot") || sameEpoch(a, "other", "other") {
		t.Fatal(a, b)
	}
	for _, s := range []string{"", strings.Replace(line, "dockerd", "other", 1), strings.Replace(line, " S ", " Z ", 1)} {
		if daemonEpoch("boot", 123, s) != "boot" {
			t.Fatal(s)
		}
	}
}
func TestCopyGuard48(t *testing.T) {
	dir := t.TempDir()
	src, dst := dir+"/src", dir+"/dst"
	db, e := sqlite(src, true)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec("CREATE TABLE sample(v TEXT)")
	db.Close()
	if e != nil {
		t.Fatal(e)
	}
	job := &backupTask{file: dir + "/job", restoring: true}
	if checkedDBCopy(src, dst, job, func() bool { return false }) || regular(dst) {
		t.Fatal("guard")
	}
	job.stop.Store(1)
	if checkedDBCopy(src, dst, job, func() bool { return true }) || regular(dst) {
		t.Fatal("cancel")
	}
	if os.WriteFile(dst, []byte("prior"), 0600) != nil || copyDB(src, dst) {
		t.Fatal("collision")
	}
	if b, _ := os.ReadFile(dst); string(b) != "prior" {
		t.Fatal("prior")
	}
}
func TestManual48(t *testing.T) {
	image := "example/app@sha256:" + strings.Repeat("a", 64)
	spec := `{"services":{"app":{"image":"` + image + `","volumes":["./data/app:/data"],"ports":["8080:80/tcp","8080:80/udp"],"depends_on":["db"],"environment":{"TITLE":"a$b"}},"db":{"image":"` + image + `","volumes":["./data/db:/store"],"ports":[]}}}`
	in := installRequest{Name: "sample", Compose: spec}
	if _, ok := in.custom(); !ok || len(in.services) != 2 || in.primary != "app" || len(in.udp) != 1 || len(in.bindings) != 1 {
		t.Fatal("layanan")
	}
	if in.services["app"].(obj)["environment"].(map[string]string)["TITLE"] != "a$$b" {
		t.Fatal("env")
	}
	for _, bad := range []string{strings.Replace(spec, "80/udp", "80/tcp", 1), strings.Replace(spec, "./data/db", "./data/app", 1), strings.Replace(spec, `["db"]`, `["app"]`, 1)} {
		in = installRequest{Name: "sample", Compose: bad}
		if _, ok := in.custom(); ok {
			t.Fatal("konflik")
		}
	}
}

func awaitRestore48(t *testing.T, m *module, id string) {
	t.Helper()
	until := time.Now().Add(2 * time.Minute)
	for time.Now().Before(until) {
		if _, active := m.backupJobs.Load(id); !active {
			var row obj
			if !readJSON(m.dir+"/job-"+id, &row) || row["kind"] != "restore" || row["state"] != "ready" {
				t.Fatal("jurnal", row)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("batas pemulihan")
}
