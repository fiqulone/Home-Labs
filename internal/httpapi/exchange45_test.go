package httpapi

import (
	"context"
	"golang.org/x/sys/unix"
	"net/http"
	"os"
	"testing"
	"time"
)

func testExchange45(t *testing.T, m *module, id, backup string) {
	t.Helper()
	ctx := context.Background()
	for _, folder := range []string{"sebelum", "sesudah"} {
		stage := m.home + "/restore/" + folder
		root := m.appDir(id) + "/data"
		p, ok := m.stoppedStack(ctx, id)
		if !ok {
			t.Fatal("Identitas awal")
		}
		before := fingerprint(p)
		for name, s := range p.Services {
			path := stage + "/data/" + name
			if os.MkdirAll(path, 0700) != nil || os.WriteFile(path+"/file", []byte(name), 0640) != nil {
				t.Fatal("Persiapan")
			}
			s.Inode = identity(path).Ino
			p.Services[name] = s
		}
		rec, ok := m.prepareExchange(id, backup, folder, before, p)
		if !ok || m.owned(id) || len(m.exchangeNotices(nil)) != 1 {
			t.Fatal("Penguncian")
		}
		if folder == "sebelum" && os.Getenv("HL_CUT_BEFORE50") == "1" {
			if atomicWrite("/lab/cut45", obj{"home": m.home, "state": m.dir, "app": id, "record": rec}) != nil {
				t.Fatal("Jurnal")
			}
			unix.Sync()
			t.Log("CABUT50")
			time.Sleep(2 * time.Minute)
			t.Fatal("VM tidak diputus")
		}
		if folder == "sebelum" {
			if atomicWrite(m.exchangePath(id), obj{}) != nil {
				t.Fatal("Uji jurnal")
			}
			if _, ok := m.finishExchange(ctx, id); ok || m.owned(id) {
				t.Fatal("Jurnal rusak diterima")
			}
			if atomicWrite(m.exchangePath(id), rec) != nil {
				t.Fatal("Jurnal")
			}
		} else {
			if os.Getenv("HL_CUT45") == "1" {
				if atomicWrite("/lab/cut45", obj{"home": m.home, "state": m.dir, "app": id, "record": rec}) != nil {
					t.Fatal("Catatan uji")
				}
				unix.Sync()
			}
			if unix.Renameat2(unix.AT_FDCWD, stage+"/data", unix.AT_FDCWD, root, unix.RENAME_EXCHANGE) != nil || syncDir(stage) != nil || syncDir(m.appDir(id)) != nil {
				t.Fatal("Pertukaran")
			}
			if os.Getenv("HL_CUT45") == "1" {
				t.Log("CABUT45")
				time.Sleep(2 * time.Minute)
				t.Fatal("VM tidak diputus")
			}
		}
		switched, ok := m.finishExchange(ctx, id)
		if !ok || switched != (folder == "sesudah") || !m.owned(id) {
			t.Fatal("Rekonsiliasi", folder)
		}
		if _, ok := m.finishExchange(ctx, id); ok {
			t.Fatal("Jurnal diulang")
		}
		if _, ok := m.stoppedStack(ctx, id); !ok {
			t.Fatal("Status berubah")
		}
	}
}
func TestBootExchange45(t *testing.T) {
	if os.Getenv("HL_REBOOT45") != "1" {
		t.Skip("Memerlukan VM terisolasi sesudah pemadaman")
	}
	var lab struct {
		Home, State, App string
		Record           exchangeRecord
	}
	if !readJSON("/lab/cut45", &lab) || lab.App != "custom-arsip" {
		t.Fatal("Identitas lab")
	}
	m := (&auth{dir: lab.State}).modules(http.NewServeMux(), "localhost", lab.Home)
	if m.owned(lab.App) || !m.exchangePending(lab.App) {
		t.Fatal("Kunci hilang")
	}
	ok, done := m.finishExchange(context.Background(), lab.App)
	swapped := lab.Record.Folder == "sesudah"
	if !swapped && lab.Record.Folder != "sebelum" {
		t.Fatal("fase")
	}
	if ok != swapped || !done || !m.owned(lab.App) {
		t.Fatal("Pemulihan catatan")
	}
	check, valid := m.stoppedStack(context.Background(), lab.App)
	plan, active, saved := lab.Record.After, lab.Record.Incoming, lab.Record.Original
	if !swapped {
		plan, active, saved = lab.Record.Before, saved, active
	}
	if !valid || fingerprint(check) != plan || treeStamp(m.appDir(lab.App)+"/data", true) != active || treeStamp(lab.Home+"/restore/"+lab.Record.Folder+"/data", true) != saved {
		t.Fatal("Folder atau layanan berubah")
	}
	for name, s := range check.Services {
		raw, e := os.ReadFile(s.Source + "/file")
		if e != nil || string(raw) != name {
			t.Fatal("Isi aktif")
		}
	}
	if _, ok := m.finishExchange(context.Background(), lab.App); ok {
		t.Fatal("Pengulangan")
	}
}
