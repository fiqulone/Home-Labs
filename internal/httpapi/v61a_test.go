package httpapi

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSweepTemp61(t *testing.T) {
	home, state, vol, outside := t.TempDir(), t.TempDir()+"/state", t.TempDir(), t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("penyimpanan")
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	local := target{ID: "mirror61", Name: "cermin61", Enabled: true}
	localDir := m.targetDir(local, true)
	nasRoot := vol + "/HomeLabsBackup"
	if localDir == "" || os.Mkdir(nasRoot, 0700) != nil || atomicWrite(nasRoot+"/.volume", "unique61") != nil {
		t.Fatal("tujuan awal")
	}
	spec := volumeSpec{"disk61", vol, stamp(vol), "unique61", identity(nasRoot).Ino, "Lokal"}
	nasDir := nasRoot + "/ext61"
	external := target{ID: "ext61", Name: "nas61", Enabled: true, Volume: "disk61"}
	if atomicWrite(state+"/drive-disk61", spec) != nil || os.Mkdir(nasDir, 0700) != nil || atomicWrite(state+"/targets", []target{local, external}) != nil || m.targetDir(external, false) != nasDir {
		t.Fatal("tujuan NAS")
	}
	old := time.Now().Add(-48 * time.Hour)
	mkdir := func(path string) {
		t.Helper()
		if os.MkdirAll(path, 0700) != nil {
			t.Fatal("folder", path)
		}
	}
	write := func(path string, at time.Time) {
		t.Helper()
		mkdir(filepath.Dir(path))
		if os.WriteFile(path, []byte("isi61"), 0600) != nil || os.Chtimes(path, at, at) != nil {
			t.Fatal("berkas", path)
		}
	}
	ageDir := func(path string) {
		t.Helper()
		if os.Chtimes(path, old, old) != nil {
			t.Fatal("umur folder", path)
		}
	}
	gone := []string{
		state + "/.account-old61", state + "/.write-old61",
		home + "/backup/.check-old61",
		home + "/backup/files/.pack-old61", home + "/backup/files/.part-old61", home + "/backup/files/.write-old61",
		home + "/backup/database/.pack-old61", home + "/backup/database/.write-old61",
		home + "/database/SQLite/.import-old61", home + "/database/SQLite/.write-old61",
		localDir + "/.part-old61", localDir + "/.check-old61", localDir + "/.write-old61",
		nasDir + "/.part-old61", nasDir + "/.check-old61", nasRoot + "/.write-old61",
		home + "/myapp61/.write-old61", home + "/database/MariaDB/.write-old61",
		home + "/restore/.restore-old61/payload/file61", home + "/restore/.import-old61/file61",
	}
	for _, path := range gone {
		write(path, old)
	}
	ageDir(home + "/restore/.restore-old61/payload")
	ageDir(home + "/restore/.restore-old61")
	ageDir(home + "/restore/.import-old61")
	write(home+"/myapp61/compose.yaml", old)
	write(home+"/database/MariaDB/compose.yaml", old)
	for _, id := range []string{"myapp61", "mariadb"} {
		dir := m.appDir(id)
		rec := obj{"id": id, "manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino}
		if atomicWrite(state+"/installed-"+id, rec) != nil {
			t.Fatal("catatan aplikasi", id)
		}
	}
	write(home+"/bad61/compose.yaml", old)
	write(home+"/bad61/.write-old61", old)
	if atomicWrite(state+"/installed-bad61", obj{"id": "bad61", "manifest": "salah", "inode": identity(home + "/bad61").Ino}) != nil {
		t.Fatal("catatan aplikasi rusak")
	}
	kept := []string{
		home + "/backup/files/.pack-fresh61",
		home + "/backup/files/keep61.zip",
		home + "/backup/database/keep61.db",
		home + "/database/SQLite/keep61.db",
		home + "/restore/keep61",
		home + "/Files/.part-old61",
		home + "/.part-old61",
		home + "/ghost61/.write-old61",
		home + "/bad61/.write-old61",
		home + "/myapp61/compose.yaml",
		home + "/myapp61/data/.write-old61",
		home + "/backup/targets/ghost61/.part-old61",
		localDir + "/keep61.zip",
		nasDir + "/keep61.zip",
		outside + "/target61",
		outside + "/linked61/.pack-old61",
		home + "/restore/.restore-fresh61/file61",
	}
	for _, path := range kept {
		at := old
		if filepath.Base(path) == ".pack-fresh61" || filepath.Base(path) == "file61" {
			at = time.Now()
		}
		write(path, at)
	}
	ageDir(home + "/restore/.restore-fresh61")
	write(home+"/restore/.import-link61/keep61", old)
	if os.Symlink(outside+"/target61", home+"/restore/.import-link61/link61") != nil || os.Symlink(outside+"/target61", home+"/backup/files/.pack-link61") != nil || os.Symlink(outside+"/linked61", home+"/backup/containers") != nil {
		t.Fatal("tautan")
	}
	ageDir(home + "/restore/.import-link61")
	m.reconcile()
	for _, path := range gone {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("residu tertinggal", path, e)
		}
	}
	for _, path := range []string{home + "/restore/.restore-old61", home + "/restore/.import-old61"} {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("folder residu tertinggal", path, e)
		}
	}
	for _, path := range append(kept, nasRoot+"/.volume", home+"/backup/files/.pack-link61", home+"/backup/containers", home+"/restore/.import-link61/link61") {
		if _, e := os.Lstat(path); e != nil {
			t.Fatal("berkas sah terhapus", path, e)
		}
	}
	if _, e := os.Lstat(home + "/backup/applications"); !os.IsNotExist(e) {
		t.Fatal("folder baru dibuat", e)
	}
}

func TestWriterSessionExpiry61(t *testing.T) {
	active := true
	j := &backupTask{active: func() bool { return active }}
	var counted bytes.Buffer
	w := countedWriter{&counted, j}
	if _, e := w.Write([]byte("awal")); e != nil {
		t.Fatal("tulis awal", e)
	}
	active = false
	if _, e := w.Write([]byte("lanjut")); e == nil || counted.String() != "awal" {
		t.Fatal("countedWriter lanjut sesudah sesi habis", counted.String(), e)
	}
	var packed bytes.Buffer
	b := backupWriter{&packed, j}
	if _, e := b.Write([]byte("x")); e == nil || packed.Len() != 0 {
		t.Fatal("backupWriter lanjut sesudah sesi habis", packed.String(), e)
	}
	scheduled := &backupTask{}
	if _, e := (countedWriter{&counted, scheduled}).Write([]byte("jadwal")); e != nil {
		t.Fatal("job terjadwal terhenti", e)
	}
	if _, e := (backupWriter{&packed, scheduled}).Write([]byte("jadwal")); e != nil {
		t.Fatal("job terjadwal terhenti", e)
	}
	stopped := &backupTask{active: func() bool { return true }}
	stopped.stop.Store(1)
	if _, e := (countedWriter{&counted, stopped}).Write([]byte("x")); e == nil {
		t.Fatal("pembatalan diabaikan")
	}
}

func TestPublishCopySessionExpiry61(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/src61"
	if os.WriteFile(src, bytes.Repeat([]byte("a"), 1<<20), 0600) != nil {
		t.Fatal("sumber")
	}
	calls := 0
	mid := &backupTask{active: func() bool { calls++; return calls <= 3 }}
	dst := dir + "/dst61"
	if publishCopyJob(src, dst, mid) {
		t.Fatal("salin lanjut sesudah sesi habis di tengah")
	}
	if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		t.Fatal("hasil parsial terbit", e)
	}
	if parts, _ := filepath.Glob(dir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part tertinggal", parts)
	}
	if !publishCopyJob(src, dst, &backupTask{}) || digest(dst) != digest(src) {
		t.Fatal("job terjadwal gagal menyalin")
	}
	expired := &backupTask{active: func() bool { return false }}
	if publishCopyJob(src, dst, expired) || digest(dst) != digest(src) {
		t.Fatal("salinan lama berubah sesudah sesi habis")
	}
	small := dir + "/small61"
	if os.WriteFile(small, []byte("kecil61"), 0600) != nil {
		t.Fatal("sumber kecil")
	}
	calls = 0
	late := &backupTask{active: func() bool { calls++; return calls <= 2 }}
	if publishCopyJob(small, dir+"/late61", late) {
		t.Fatal("terbit sesudah sesi habis sebelum penerbitan")
	}
	if _, e := os.Lstat(dir + "/late61"); !os.IsNotExist(e) {
		t.Fatal("hasil akhir terbit", e)
	}
	if parts, _ := filepath.Glob(dir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part tertinggal", parts)
	}
}

func TestReplicationSessionExpiry61(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc61", []byte("baik61"), 0600) != nil {
		t.Fatal("sumber")
	}
	j := &backupTask{file: dir + "/job-backup-replica61", started: time.Now().Unix(), volume: stamp(home)}
	j.active = func() bool { return j.label != "Menyalin salinan ke tujuan" }
	b, failed, ok := m.packJob("files:all", "", j)
	if !ok || len(failed) != 1 || failed[0] != x.Name {
		t.Fatal("hasil replikasi sesi habis", ok, failed)
	}
	if digest(m.bundlePath(b, "")) != b.Hash || !unpack(m.bundlePath(b, ""), "") {
		t.Fatal("cadangan lokal rusak")
	}
	entries, e := os.ReadDir(targetDir)
	if e != nil || len(entries) != 0 {
		t.Fatal("salinan terbit ke tujuan", entries, e)
	}
	for _, row := range m.bundles() {
		if row.ID == b.ID && len(row.Copies) != 0 {
			t.Fatal("salinan sesi habis tercatat", row.Copies)
		}
	}
	next, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 || digest(m.bundlePath(next, x.ID)) != next.Hash {
		t.Fatal("replikasi terjadwal gagal", ok, failed)
	}
}
