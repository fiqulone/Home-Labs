package httpapi

import (
	"context"
	"os"
	"sort"
	"time"
)

func (m *module) addDeployment(row obj) {
	rows := append([]obj{row}, m.history()...)
	if atomicWrite(m.dir+"/history", rows[:min(20, len(rows))]) != nil {
		m.record("Riwayat deploy gagal disimpan", row["name"].(string))
	}
}

func (m *module) importNativeHistory() {
	marker := m.dir + "/native-history-imported"
	if regular(marker) {
		return
	}
	rows := m.history()
	n := len(rows)
	for id := range nativeApps {
		var app struct {
			ID, Job string
			Native  bool
		}
		if !readJSON(m.dir+"/installed-"+id, &app) || !app.Native || app.ID != id || !safeName.MatchString(app.Job) {
			continue
		}
		path := m.dir + "/job-" + app.Job
		var job struct{ Kind, App, State string }
		info, err := os.Stat(path)
		if err != nil || !readJSON(path, &job) || job.Kind != "deployment" || job.App != id || job.State != "ready" {
			continue
		}
		seen := false
		for _, row := range rows {
			if row["name"] == id && row["ok"] == true {
				seen = true
				break
			}
		}
		if !seen {
			rows = append(rows, obj{"name": id, "ok": true, "at": float64(info.ModTime().Unix())})
		}
	}
	if len(rows) > n {
		sort.SliceStable(rows, func(i, j int) bool {
			a, _ := rows[i]["at"].(float64)
			b, _ := rows[j]["at"].(float64)
			return a > b
		})
		if atomicWrite(m.dir+"/history", rows[:min(20, len(rows))]) != nil {
			return
		}
	}
	atomicWrite(marker, obj{"done": true})
}

func (m *module) activeNative(ctx context.Context) []obj {
	var rows []obj
	if !m.ready() {
		return rows
	}
	for _, id := range []string{"qucloud", "networkserver", "vpnmanager"} {
		var app struct {
			ID     string
			Native bool
			Port   int
			Inode  uint64
		}
		if !readJSON(m.dir+"/installed-"+id, &app) || !app.Native || app.ID != id || app.Port < 1024 || app.Port > 65535 || app.Inode == 0 {
			continue
		}
		dir := identity(m.appDir(id))
		if dir.Ino != app.Inode || dir.Mnt_id != identity(m.home).Mnt_id {
			continue
		}
		probe, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
		ok := connectorReady(probe, app.Port, connectorPath(id))
		cancel()
		if ok {
			rows = append(rows, obj{"name": id, "native": true, "count": 1, "containers": 0})
		}
	}
	return rows
}
