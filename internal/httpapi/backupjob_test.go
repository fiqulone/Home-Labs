package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestBackupQueue41(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil || os.WriteFile(home+"/Files/doc", []byte("v41"), 0600) != nil {
		t.Fatal("source")
	}
	mux := http.NewServeMux()
	a, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	a.sessions["operator"] = time.Now().Add(time.Minute)
	m := a.modules(mux, "localhost", home)
	call := func(method, path string, x obj, expected int) obj {
		t.Helper()
		data, _ := json.Marshal(x)
		req := httptest.NewRequest(method, "/_core/"+path, bytes.NewReader(data))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "operator"})
		req.Header.Set("Prefer", "respond-async")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != expected {
			t.Fatal(path, w.Code, w.Body.String())
		}
		var out obj
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	data := obj{"sourceId": "files:all"}
	data["planId"] = call("POST", "backups/validate", data, 200)["planId"]
	id := call("POST", "backups", data, 202)["jobId"].(string)
	var bundleID string
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	for {
		job := call("GET", "jobs/"+id, nil, 200)
		if job["state"] != "running" {
			if job["state"] != "ready" || job["backupId"] == nil {
				t.Fatal(job)
			}
			bundleID = job["backupId"].(string)
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("waktu")
		case <-time.After(time.Millisecond * 10):
		}
	}
	call("POST", "backups", data, 409)
	call("POST", "jobs/"+id+"/cancel", nil, 409)
	call("GET", "jobs/missing/events", nil, 404)
	req := httptest.NewRequest("GET", "/_core/jobs/"+id+"/events", nil)
	req.AddCookie(&http.Cookie{Name: "hl_session", Value: "operator"})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("event: job")) || !bytes.Contains(w.Body.Bytes(), []byte(bundleID)) {
		t.Fatal("event akhir", w.Code)
	}
	base := "backups/" + bundleID
	restore := obj{"name": "salinan", "mode": "files", "confirmName": bundleID}
	restore["planId"] = call("POST", base+"/restore-plan", restore, 200)["planId"]
	restoreID := call("POST", base+"/restore", restore, 202)["jobId"].(string)
	for {
		row := call("GET", "jobs/"+restoreID, nil, 200)
		if row["state"] != "running" {
			if row["kind"] != "restore" || row["state"] != "ready" {
				t.Fatal(row)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("waktu pemulihan")
		case <-time.After(10 * time.Millisecond):
		}
	}
	value, err := os.ReadFile(home + "/Files/salinan/doc")
	if err != nil || string(value) != "v41" {
		t.Fatal(err, string(value))
	}
	call("POST", base+"/restore", restore, 409)
	call("POST", base+"/restore-plan", restore, 409)
	call("POST", "jobs/"+restoreID+"/cancel", nil, 409)
	j := &backupTask{file: dir + "/job-backup-test"}
	m.backupJobs.Store("backup-test", j)
	call("POST", "jobs/backup-test/cancel", nil, 202)
	if _, _, ok := m.packJob("files:all", "", j); ok || len(m.bundles()) != 1 {
		t.Fatal("batal")
	}
	var active backupTask
	active.file = dir + "/job-backup-busy"
	if !active.phase("Menyimpan", true) {
		t.Fatal("jurnal")
	}
	m.backupJobs.Store("backup-busy", &active)
	call("POST", "jobs/backup-busy/cancel", nil, 409)
}
