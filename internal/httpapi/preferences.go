package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var hostnamePattern = regexp.MustCompile("^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")

type preferences struct {
	BackupRetention int             `json:"backupRetention"`
	Theme           string          `json:"theme"`
	ServerName      string          `json:"serverName"`
	Zone            string          `json:"zone"`
	Unit            string          `json:"unit"`
	Clock           string          `json:"clock"`
	Timeout         int             `json:"timeout"`
	Alerts          map[string]bool `json:"alerts"`
	Revision        int64           `json:"revision"`
}

type preferenceRevision struct {
	Revision int64  `json:"revision"`
	Hash     string `json:"hash"`
}

func preferencesHash(p preferences) string {
	p.Revision = 0
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
func effectiveRevision(dir string, p preferences, embedded int64) int64 {
	revision := embedded
	if revision < 0 {
		revision = 0
	}
	var saved preferenceRevision
	if readJSON(dir+"/preferences-revision", &saved) && saved.Revision >= 0 {
		if saved.Revision > revision {
			revision = saved.Revision
		}
		if saved.Hash != "" && saved.Hash != preferencesHash(p) && saved.Revision+1 > revision {
			revision = saved.Revision + 1
		}
	}
	return revision
}

func prefs(dir string) preferences {
	p := preferences{7, "night", "Home Labs", "Asia/Jakarta", "Celsius", "24 jam", 30, map[string]bool{"access": true, "updates": false, "storage": true, "container": true, "backup": true}, 0}
	path := dir + "/preferences"
	if !readJSON(path, &p) {
		readJSON(path, &p.Theme)
	}
	embedded := p.Revision
	p.Theme = "night"
	if !slices.Contains([]int{15, 30, 60, 240}, p.Timeout) {
		p.Timeout = 30
	}
	if !slices.Contains([]int{3, 5, 7, 14, 30}, p.BackupRetention) {
		p.BackupRetention = 7
	}
	p.ServerName = strings.TrimSpace(p.ServerName)
	if p.ServerName == "" || utf8.RuneCountInString(p.ServerName) > 36 || strings.ContainsFunc(p.ServerName, func(r rune) bool { return r < 32 || r == 127 }) {
		p.ServerName = "Home Labs"
	}
	if !slices.Contains([]string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura", "UTC"}, p.Zone) {
		p.Zone = "Asia/Jakarta"
	}
	if !slices.Contains([]string{"Celsius", "Fahrenheit"}, p.Unit) {
		p.Unit = "Celsius"
	}
	if !slices.Contains([]string{"12 jam", "24 jam"}, p.Clock) {
		p.Clock = "24 jam"
	}
	alerts := map[string]bool{"access": true, "updates": false, "storage": true, "container": true, "backup": true}
	for k := range alerts {
		if v, ok := p.Alerts[k]; ok {
			alerts[k] = v
		}
	}
	p.Alerts = alerts
	p.Revision = effectiveRevision(dir, p, embedded)
	return p
}
func (p preferences) valid() bool {
	if !slices.Contains([]int{3, 5, 7, 14, 30}, p.BackupRetention) || len(p.Alerts) != 5 || utf8.RuneCountInString(p.ServerName) > 36 || strings.TrimSpace(p.ServerName) == "" || strings.ContainsFunc(p.ServerName, func(r rune) bool { return r < 32 || r == 127 }) {
		return false
	}
	for _, k := range []string{"backup", "access", "storage", "updates", "container"} {
		if _, ok := p.Alerts[k]; !ok {
			return false
		}
	}
	return p.Theme == "night" && slices.Contains([]string{"Asia/Jakarta", "Asia/Makassar", "Asia/Jayapura", "UTC"}, p.Zone) && slices.Contains([]string{"Celsius", "Fahrenheit"}, p.Unit) && slices.Contains([]string{"12 jam", "24 jam"}, p.Clock) && slices.Contains([]int{15, 30, 60, 240}, p.Timeout)
}
func (a *auth) beginSession(key string, now time.Time) {
	if a.maximum == nil {
		a.maximum = map[string]time.Time{}
	}
	for k := range a.maximum {
		if !now.Before(a.sessions[k]) {
			delete(a.maximum, k)
			a.endSession(k)
		}
	}
	a.maximum[key] = now.Add(8 * time.Hour)
	a.sessions[key] = now.Add(time.Duration(prefs(a.dir).Timeout) * time.Minute)
}
func (a *auth) touch(r *http.Request) {
	if r.Header.Get("X-Home-Labs-Activity") != "1" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key := token(r)
	now := time.Now()
	if now.Before(a.sessions[key]) && now.Before(a.maximum[key]) {
		until := now.Add(time.Duration(prefs(a.dir).Timeout) * time.Minute)
		if until.After(a.maximum[key]) {
			until = a.maximum[key]
		}
		a.sessions[key] = until
	}
}
func (m *module) preferences(w http.ResponseWriter, r *http.Request) {
	write := r.Method == "PATCH"
	if write {
		m.guard.Lock()
		defer m.guard.Unlock()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p := prefs(m.dir)
	if write {
		old := p.Timeout
		current := p.Revision
		in := struct {
			*preferences
			Hostname *string
			Revision *int64 `json:"revision"`
		}{preferences: &p}
		if !body(r, &in) {
			fail(w, 422, "Periksa nilai pengaturan.")
			return
		}
		if in.Revision != nil && *in.Revision != current {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(409)
			json.NewEncoder(w).Encode(obj{"error": "Pengaturan berubah di tab lain. Muat ulang sebelum menyimpan.", "preferences": prefs(m.dir)})
			return
		}
		if !p.valid() {
			fail(w, 422, "Periksa nilai pengaturan.")
			return
		}
		currentHost, _ := os.Hostname()
		hostnameChange := in.Hostname != nil && *in.Hostname != currentHost
		if (p.Timeout != old || hostnameChange) && (!time.Now().Before(m.proof[token(r)]) || !time.Now().Before(m.sessions[token(r)])) {
			if hostnameChange && p.Timeout == old {
				fail(w, 403, "Verifikasi ulang untuk mengubah hostname.")
			} else {
				fail(w, 403, "Verifikasi ulang untuk mengubah batas sesi.")
			}
			return
		}
		hostnameChanged := false
		if hostnameChange {
			name := *in.Hostname
			if !hostnamePattern.MatchString(name) {
				fail(w, 422, "Hostname tidak valid. Gunakan huruf kecil, angka, dan tanda hubung; hostname dan pengaturan tidak berubah.")
				return
			}
			if os.Getenv("HL_HOSTNAME") != "1" {
				fail(w, 403, "Perubahan hostname belum diizinkan operator. Aktifkan izin hostname pada unit layanan; hostname dan pengaturan tidak berubah.")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()
			if e := runHostCommand(ctx, "hostnamectl", "--no-ask-password", "set-hostname", name); e != nil {
				switch {
				case hostDenied(e):
					fail(w, 503, "Perubahan hostname ditolak izin sistem (polkit). Unit pengguna biasa belum diizinkan; hostname dan pengaturan tidak berubah. Minta operator memeriksa izin hostname di host.")
				case hostTimeout(e):
					fail(w, 503, "Host tidak menjawab perubahan hostname. Status hostname tidak dapat dipastikan dan pengaturan tidak disimpan; muat ulang halaman untuk memeriksa keadaan terbaru.")
				default:
					fail(w, 503, "Perubahan hostname gagal dijalankan host. Hostname dan pengaturan tidak berubah; periksa layanan sistem di host lalu coba lagi.")
				}
				return
			}
			hostnameChanged = true
			delete(m.proof, token(r))
		}
		p.ServerName = strings.TrimSpace(p.ServerName)
		p.Revision = current + 1
		if atomicWrite(m.dir+"/preferences", p) != nil || atomicWrite(m.dir+"/preferences-revision", preferenceRevision{p.Revision, preferencesHash(p)}) != nil {
			if hostnameChanged {
				fail(w, 503, "Hostname sudah berubah, tetapi pengaturan gagal disimpan. Muat ulang halaman untuk memeriksa keadaan terbaru.")
			} else {
				fail(w, 503, "Gagal menyimpan preferensi.")
			}
			return
		}
		if p.Timeout != old {
			delete(m.proof, token(r))
			limit := time.Now().Add(time.Duration(p.Timeout) * time.Minute)
			for key, end := range m.sessions {
				if limit.Before(end) {
					m.sessions[key] = limit
				}
			}
		}
	}
	now := time.Now()
	for key, end := range m.sessions {
		if !now.Before(end) {
			m.endSession(key)
		}
	}
	host, _ := os.Hostname()
	send(w, obj{"username": m.admin.Username, "theme": p.Theme, "hostname": host, "sessions": len(m.sessions), "home": m.ready(), "storageState": m.storageState(), "preferences": p, "secure": r.TLS != nil, "hostnameEditable": os.Getenv("HL_HOSTNAME") == "1"})
}
func (m *module) notices(rows []obj) []obj {
	p := prefs(m.dir)
	result := []obj{}
	if p.Alerts["storage"] {
		for _, v := range m.volumes() {
			if v["ready"] != true {
				result = append(result, obj{"action": v["status"], "name": v["name"]})
			} else if total, ok := v["totalBytes"].(uint64); ok && total > 0 && v["availableBytes"].(uint64) < total/10 {
				result = append(result, obj{"action": "Ruang tersisa kurang dari 10%", "name": v["name"]})
			}
		}
	}
	if p.Alerts["updates"] {
		images, _ := m.imageReport()
		seen := map[string]bool{}
		for _, v := range images {
			if v.State == "Update" && !seen[v.App] {
				result = append(result, obj{"action": "Update tersedia", "name": v.App, "at": v.At})
				seen[v.App] = true
			}
		}
	}
	for _, row := range rows {
		action, _ := row["action"].(string)
		kind := "backup"
		switch {
		case strings.Contains(action, "Terminal"):
			kind = "access"
		case strings.Contains(action, "boot") || strings.Contains(action, "Container"):
			kind = "container"
		case strings.Contains(action, "volume") || strings.Contains(action, "penyimpanan") || strings.HasPrefix(action, "Volume"):
			kind = "storage"
		}
		if p.Alerts[kind] {
			result = append(result, row)
		}
	}
	return result
}
