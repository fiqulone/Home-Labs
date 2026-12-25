package httpapi

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func (m *module) profileTransfer(w http.ResponseWriter, r *http.Request, id string) {
	if !safeName.MatchString(id) || !m.ready() {
		fail(w, 409, "Sumber tidak tersedia.")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/imports") {
		var x struct{ BackupID, Name, ConfirmName, PlanID string }
		var b bundle
		if !body(r, &x) || !safeName.MatchString(x.BackupID) || !strings.HasPrefix(x.BackupID, "zip-") || !readJSON(m.dir+"/bundle-"+x.BackupID, &b) || b.ID != x.BackupID {
			fail(w, 422, "Pilih arsip Home Labs yang terdaftar.")
			return
		}
		set, ok := m.restoreProfile(b)
		if !ok || set.profile.ID != id {
			fail(w, 403, "Periksa profil asal dan izin pemulihan.")
			return
		}
		route := "/restore-plan"
		if x.PlanID != "" {
			route = "/restore"
		}
		data, _ := json.Marshal(obj{"name": x.Name, "planId": x.PlanID, "confirmName": x.ConfirmName, "import": true})
		sub := r.Clone(r.Context())
		sub.Body = io.NopCloser(bytes.NewReader(data))
		sub.ContentLength = int64(len(data))
		sub.URL.Path = "/_core/backups/" + b.ID + route
		m.bundleAction(w, sub, b.ID)
		return
	}
	if key := r.PathValue("exportId"); key != "" {
		path := m.dir + "/export-" + key
		if !validExport(path, key, id, r) {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Disposition", "attachment; filename=database.zip")
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeFile(w, r, path)
		return
	}
	var x struct{ TargetID string }
	if !body(r, &x) || x.TargetID != "" && !managedName.MatchString(x.TargetID) {
		fail(w, 422, "Periksa nama database.")
		return
	}
	set, e := m.inputs("db:" + id + ":" + x.TargetID)
	if e != nil || set.profile.ID != id {
		fail(w, 422, "Periksa profil lokal, utilitas ekspor dan nama database.")
		return
	}
	limit, fits := writeLimit(m.dir)
	if !fits {
		fail(w, 503, "Lokasi ekspor tidak tersedia.")
		return
	}
	key := rand.Text()
	path := m.dir + "/export-" + key
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		fail(w, 503, "Lokasi ekspor tidak tersedia.")
		return
	}
	z := zip.NewWriter(&limitedWriter{f, limit})
	err := set.write(z)
	end := z.Close()
	closed := f.Close()
	clear := func() { os.Remove(path); os.Remove(path + ".json") }
	hash := digest(path)
	until := time.Now().Add(10 * time.Minute)
	if err != nil || end != nil || closed != nil || hash == "" || !m.ready() || !unpack(path, "") || !atomicExport(path, id, hash, until, r) {
		clear()
		fail(w, 422, "Ekspor gagal. Periksa izin, ruang dan koneksi.")
		return
	}
	expireExport(path, until.Unix())
	send(w, obj{"exportId": key, "state": "ready", "until": until.Unix()})
}
func atomicExport(path, id, hash string, until time.Time, r *http.Request) bool {
	return atomicWrite(path+".json", obj{"owner": fingerprint(token(r)), "source": id, "hash": hash, "until": until.Unix()}) == nil
}

func validExport(path, key, source string, r *http.Request) bool {
	var meta struct {
		Owner, Source, Hash string
		Until               int64
	}
	return safeName.MatchString(key) && readJSON(path+".json", &meta) && meta.Source == source && meta.Owner == fingerprint(token(r)) && meta.Until > time.Now().Unix() && meta.Hash != "" && regular(path) && digest(path) == meta.Hash
}
func expireExport(path string, until int64) {
	clear := func() {
		var meta struct{ Until int64 }
		if readJSON(path+".json", &meta) && meta.Until == until && meta.Until <= time.Now().Unix() {
			if err := os.Remove(path); err == nil || os.IsNotExist(err) {
				os.Remove(path + ".json")
			}
		}
	}
	if until <= time.Now().Unix() {
		clear()
		return
	}
	time.AfterFunc(time.Until(time.Unix(until, 0)), clear)
}
