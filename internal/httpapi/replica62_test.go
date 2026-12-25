package httpapi

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func fill62(t *testing.T, path string, leave int64) {
	t.Helper()
	var st unix.Statfs_t
	if unix.Statfs(filepath.Dir(path), &st) != nil {
		t.Fatal("statfs")
	}
	avail := int64(st.Bavail) * int64(st.Bsize)
	if avail <= leave || os.WriteFile(path, bytes.Repeat([]byte{62}, int(avail-leave)), 0600) != nil {
		t.Fatal("pengisi volume", avail)
	}
}

func external62(t *testing.T, m *module, state, vol string) (target, string) {
	t.Helper()
	nasRoot := vol + "/HomeLabsBackup"
	if os.Mkdir(nasRoot, 0700) != nil || atomicWrite(nasRoot+"/.volume", "unique62") != nil {
		t.Fatal("akar volume")
	}
	spec := volumeSpec{"disk62", vol, stamp(vol), "unique62", identity(nasRoot).Ino, "Lokal"}
	nasDir := nasRoot + "/ext62"
	x := target{ID: "ext62", Name: "nas62", Enabled: true, Volume: "disk62"}
	if atomicWrite(state+"/drive-disk62", spec) != nil || os.Mkdir(nasDir, 0700) != nil || atomicWrite(state+"/targets", []target{x}) != nil || m.targetDir(x, false) != nasDir {
		t.Fatal("tujuan eksternal")
	}
	return x, nasDir
}

func sqliteBackup62(t *testing.T, m *module, name string) (string, string) {
	t.Helper()
	dir := m.folder("backup/database")
	src := dir + "/" + name + ".db"
	db, e := sqlite(src, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("CREATE TABLE sample(v BLOB);INSERT INTO sample VALUES(randomblob(1048576))"); e != nil {
		t.Fatal(e)
	}
	db.Close()
	sum := digest(src)
	if sum == "" || atomicWrite(src+".json", sum) != nil || atomicWrite(src+".source", "catatan62") != nil {
		t.Fatal("penanda cadangan")
	}
	return src, sum
}

func TestPublishAdoptFull62(t *testing.T) {
	vol := t.TempDir()
	mount61b(t, vol, "3145728")
	src := t.TempDir() + "/src62"
	if os.WriteFile(src, bytes.Repeat([]byte{62}, 2<<20), 0600) != nil || !publishCopy(src, vol+"/dst62") {
		t.Fatal("salinan awal")
	}
	fill62(t, vol+"/filler62", 128<<10)
	if !publishCopy(src, vol+"/dst62") || digest(vol+"/dst62") != digest(src) {
		t.Fatal("adopsi salinan lengkap di volume penuh gagal")
	}
	if parts, _ := filepath.Glob(vol + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
}

func TestPublishExpected62(t *testing.T) {
	dir := t.TempDir()
	src, dst := dir+"/src62", dir+"/dst62"
	if os.WriteFile(src, []byte("baik62"), 0600) != nil {
		t.Fatal("sumber")
	}
	hash := digest(src)
	if os.WriteFile(src, []byte("rusak62"), 0600) != nil {
		t.Fatal("sumber rusak")
	}
	if publishCopyExpected(src, dst, nil, hash) || regular(dst) {
		t.Fatal("sumber rusak diterbitkan sebagai salinan")
	}
	if parts, _ := filepath.Glob(dir + "/.part-*"); len(parts) != 0 {
		t.Fatal("residu part", parts)
	}
	if os.WriteFile(src, []byte("baik62"), 0600) != nil || !publishCopyExpected(src, dst, nil, hash) || os.Remove(src) != nil {
		t.Fatal("salinan awal")
	}
	if !publishCopyExpected(src, dst, nil, hash) || digest(dst) != hash {
		t.Fatal("adopsi sesudah sumber putus gagal")
	}
	if os.WriteFile(dst, []byte("jahat62"), 0600) != nil || publishCopyExpected(src, dst, nil, hash) {
		t.Fatal("salinan rusak diadopsi")
	}
	data, e := os.ReadFile(dst)
	if e != nil || string(data) != "jahat62" {
		t.Fatal("salinan rusak berubah", e)
	}
}

func TestReplicaAdoptFull62(t *testing.T) {
	home, state, vol := t.TempDir(), t.TempDir()+"/state", t.TempDir()
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("penyimpanan")
	}
	mount61b(t, vol, "6291456")
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	x, nasDir := external62(t, m, state, vol)
	src, sum := sqliteBackup62(t, m, "salinan62")
	dst := nasDir + "/salinan62.db"
	if !publishCopy(src, dst) {
		t.Fatal("salinan awal")
	}
	fill62(t, vol+"/filler62", 128<<10)
	st, e := os.Stat(src)
	if e != nil || capacityFor(nasDir, st.Size()) {
		t.Fatal("prasyarat volume penuh", e)
	}
	if !m.copyTarget(x, "salinan62", "catatan62", src) {
		t.Fatal("adopsi replikasi lintas volume penuh gagal")
	}
	var recorded string
	if digest(dst) != sum || !readJSON(dst+".json", &recorded) || recorded != sum || len(m.missingCopies("salinan62")) != 0 {
		t.Fatal("salinan adopsi tidak tercatat lengkap")
	}
}

func TestReplicaAdoptSourceGone62(t *testing.T) {
	m, _, _, x, targetDir := replicaSetup57(t)
	src, sum := sqliteBackup62(t, m, "salinan62")
	dst := targetDir + "/salinan62.db"
	if !publishCopy(src, dst) || os.Remove(src) != nil {
		t.Fatal("persiapan sumber putus")
	}
	if !m.copyTarget(x, "salinan62", "catatan62", src) || digest(dst) != sum || len(m.missingCopies("salinan62")) != 0 {
		t.Fatal("adopsi sesudah sumber putus gagal")
	}
	bad, _ := sqliteBackup62(t, m, "rusak62")
	badDst := targetDir + "/rusak62.db"
	if os.WriteFile(badDst, []byte("bukan salinan62"), 0600) != nil || os.Remove(bad) != nil {
		t.Fatal("persiapan salinan rusak")
	}
	if m.copyTarget(x, "rusak62", "catatan62", bad) {
		t.Fatal("salinan rusak diadopsi")
	}
	data, e := os.ReadFile(badDst)
	if e != nil || string(data) != "bukan salinan62" || len(m.missingCopies("rusak62")) != 1 {
		t.Fatal("salinan rusak berubah atau tercatat", e)
	}
}

func TestReconcileAdoptReplica62(t *testing.T) {
	m, home, dir, x, targetDir := replicaSetup57(t)
	src, sum := sqliteBackup62(t, m, "salinan62")
	dst := targetDir + "/salinan62.db"
	if !publishCopy(src, dst) || os.Remove(src) != nil {
		t.Fatal("persiapan interupsi SQLite")
	}
	if os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc62", []byte("baik62"), 0600) != nil {
		t.Fatal("sumber berkas")
	}
	b, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 || b.Copies[x.ID] != x.Name {
		t.Fatal("cadangan awal", failed)
	}
	local := m.bundlePath(b, "")
	b.Copies = map[string]string{}
	if atomicWrite(dir+"/bundle-"+b.ID, b) != nil || os.Remove(local) != nil {
		t.Fatal("simulasi putus sebelum metadata")
	}
	m.reconcile()
	var recorded string
	if !readJSON(dst+".json", &recorded) || recorded != sum || len(m.missingCopies("salinan62")) != 0 {
		t.Fatal("reconcile tidak mengadopsi salinan SQLite lengkap")
	}
	adopted := false
	for _, row := range m.bundles() {
		if row.ID == b.ID && row.Copies[x.ID] == x.Name && digest(m.bundlePath(row, x.ID)) == row.Hash {
			adopted = true
		}
	}
	if !adopted {
		t.Fatal("reconcile tidak mengadopsi salinan bundle lengkap")
	}
	next, failed, ok := m.pack("files:all", "")
	if !ok || len(failed) != 0 {
		t.Fatal("cadangan berikutnya", failed)
	}
	replica := m.bundlePath(next, x.ID)
	data, e := os.ReadFile(replica)
	if e != nil || len(data) == 0 {
		t.Fatal("salinan berikutnya", e)
	}
	data[len(data)/2] ^= 0xff
	if os.WriteFile(replica, data, 0600) != nil {
		t.Fatal("rusakkan salinan")
	}
	next.Copies = map[string]string{}
	if atomicWrite(dir+"/bundle-"+next.ID, next) != nil {
		t.Fatal("simulasi metadata berikutnya")
	}
	m.reconcile()
	for _, row := range m.bundles() {
		if row.ID == next.ID && len(row.Copies) != 0 {
			t.Fatal("salinan rusak diadopsi reconcile", row.Copies)
		}
	}
	after, e := os.ReadFile(replica)
	if e != nil || !bytes.Equal(after, data) {
		t.Fatal("salinan rusak berubah", e)
	}
}
