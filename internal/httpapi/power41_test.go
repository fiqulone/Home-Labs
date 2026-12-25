package httpapi

import (
	"crypto/rand"
	"fmt"
	"golang.org/x/sys/unix"
	"os"
	"testing"
	"time"
)

func TestPower41(t *testing.T) {
	root := os.Getenv("HL_TEST_VM_DIR")
	if root == "" {
		t.Skip()
	}
	dir, home := root+"/panel", root+"/home"
	file := home + "/power.db"
	if os.Getenv("HL_TEST_VM_STAGE") == "write" {
		if os.Mkdir(root, 0700) != nil || os.Mkdir(home, 0700) != nil || Init(dir) != nil || Register(dir, home) != nil {
			t.Fatal("volume")
		}
		a, e := load(dir)
		if e != nil || a.create("operator", rand.Text()) != 303 {
			t.Fatal("setup")
		}
		db, e := sqlite(file, true)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
		if _, e = db.Exec("PRAGMA synchronous=FULL; CREATE TABLE sample(v INTEGER); INSERT INTO sample VALUES(41)"); e != nil {
			t.Fatal(e)
		}
		if atomicWrite(dir+"/job-power", obj{"state": "running", "phase": "Pemulihan", "target": "power", "volume": stamp(home)}) != nil {
			t.Fatal("jurnal")
		}
		if _, e = db.Exec("BEGIN IMMEDIATE; INSERT INTO sample VALUES(77)"); e != nil {
			t.Fatal(e)
		}
		fmt.Println("HL41-POWER-CUT")
		time.Sleep(time.Minute)
		t.Fatal("VM tidak dihentikan")
	}
	if !Registered(dir, home) || !Configured(dir) {
		t.Fatal("volume atau admin")
	}
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	m := module{auth: a, home: home}
	m.reconcile()
	var job obj
	if !readJSON(dir+"/job-power", &job) || job["state"] != "interrupted" {
		t.Fatal("jurnal")
	}
	if !validDB(file) {
		t.Fatal("integritas")
	}
	db, e := sqlite(file, false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var n, v int
	if db.QueryRow("SELECT COUNT(*), SUM(v) FROM sample").Scan(&n, &v) != nil || n != 1 || v != 41 {
		t.Fatal(n, v)
	}
}

func TestFaults41(t *testing.T) {
	if os.Getenv("HL_TEST_FAULT_VM") != "1" {
		t.Skip()
	}
	dir := t.TempDir()
	mount := dir + "/mount"
	if os.Mkdir(mount, 0700) != nil || unix.Mount("tmpfs", mount, "tmpfs", 0, "size=2m") != nil {
		t.Fatal("tmpfs")
	}
	defer unix.Unmount(mount, 0)
	state := dir + "/state"
	if Init(state) != nil || Register(state, mount) != nil {
		t.Fatal("volume")
	}
	m := module{auth: &auth{dir: state}, home: mount}
	if os.WriteFile(mount+"/prior", []byte("v41"), 0600) != nil || os.WriteFile(dir+"/big", make([]byte, 3<<20), 0600) != nil {
		t.Fatal("data")
	}
	if publishCopy(dir+"/big", mount+"/new") || regular(mount+"/new") {
		t.Fatal("kapasitas")
	}
	if b, e := os.ReadFile(mount + "/prior"); e != nil || string(b) != "v41" {
		t.Fatal("versi sebelumnya")
	}
	if unix.Mount("", mount, "", unix.MS_REMOUNT|unix.MS_RDONLY, "") != nil || m.ready() || m.folder("data") != "" {
		t.Fatal("hanya baca")
	}
	if unix.Unmount(mount, 0) != nil || m.storageState() != "Menunggu penyimpanan" || m.folder("data") != "" {
		t.Fatal("drive hilang")
	}
}
