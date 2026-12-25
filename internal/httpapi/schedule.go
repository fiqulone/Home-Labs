package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"
)

type schedule struct {
	Day       string `json:"day,omitempty"`
	Retention int    `json:"retention"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Clock     string `json:"clock"`
	Frequency string `json:"frequency"`
	Enabled   bool   `json:"enabled"`
	Next      int64  `json:"next"`
	Result    string `json:"result"`
}

func (s schedule) weekday() time.Weekday {
	if s.Frequency != "Mingguan" || s.Day == "" {
		return time.Monday
	}
	for i, name := range []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"} {
		if name == s.Day {
			return time.Weekday(i)
		}
	}
	return -1
}
func (s schedule) nextRun(now time.Time) int64 {
	loc, e := time.LoadLocation("Asia/Jakarta")
	if e != nil {
		return 0
	}
	clock, e := time.Parse("15:04", s.Clock)
	if e != nil {
		return 0
	}
	now = now.In(loc)
	for i := 0; i <= 32; i++ {
		d := time.Date(now.Year(), now.Month(), now.Day()+i, clock.Hour(), clock.Minute(), 0, 0, loc)
		if d.After(now) && (s.Frequency == "Harian" || s.Frequency == "Mingguan" && d.Weekday() == s.weekday() || s.Frequency == "Bulanan" && d.Day() == 1) {
			return d.Unix()
		}
	}
	return 0
}

const scheduleRetryResult = "Gagal · ulang 1 jam"

func (m *module) archive(id string) string { return m.archiveJob(id, nil) }
func (m *module) archiveJob(id string, job *backupTask) string {
	return m.archiveJobSchedule(id, job, "")
}
func (m *module) archiveJobSchedule(id string, job *backupTask, scheduleID string) string {
	dir := m.folder("backup/database")
	src := m.folder("database/SQLite")
	if dir == "" || src == "" || !safeName.MatchString(id) {
		return ""
	}
	if st, e := os.Stat(src + "/" + id + ".db"); e != nil || !capacityFor(dir, st.Size()) {
		return ""
	}
	name := fmt.Sprintf("%.28s-%s-%s", id, time.Now().Format("20060102-150405"), rand.Text()[:6])
	dst := dir + "/" + name + ".db"
	if m.operation("Backup SQLite", name, func() bool {
		if !copyDBJob(src+"/"+id+".db", dst, job) {
			return false
		}
		sum := digest(dst)
		if sum != "" && atomicWrite(dst+".json", sum) == nil && atomicWrite(dst+".source", id) == nil && (scheduleID == "" || atomicWrite(dst+".schedule", scheduleID) == nil) {
			return true
		}
		if sum != "" && regular(dst) && digest(dst) == sum && os.Remove(dst) == nil {
			os.Remove(dst + ".json")
			os.Remove(dst + ".source")
			os.Remove(dst + ".schedule")
			syncDir(dir)
		}
		return false
	}) {
		m.record("Backup berhasil", name)
		targets, ok := m.loadTargets()
		if !ok {
			m.record("Profil tujuan rusak", name)
		}
		pending := 0
		for _, t := range targets {
			if t.Enabled && safeName.MatchString(t.ID) {
				pending++
			}
		}
		size := int64(0)
		if st, e := os.Stat(dst); e == nil {
			size = st.Size()
		}
		if pending > 0 && !job.replicate("Menyalin salinan ke tujuan", size*int64(pending)) {
			for _, t := range targets {
				if t.Enabled && safeName.MatchString(t.ID) {
					m.record("Salinan tambahan gagal", t.Name)
				}
			}
			job.seal()
			return name
		}
		for _, t := range targets {
			if t.Enabled && safeName.MatchString(t.ID) {
				if job != nil && job.stop.Load() == 1 {
					m.record("Salinan dibatalkan", t.Name)
				} else if !m.copyTargetJob(t, name, id, dst, job) {
					m.record("Salinan tambahan gagal", t.Name)
				} else {
					m.record("Salinan terverifikasi", t.Name)
				}
			}
		}
		job.seal()
		return name
	}
	return ""
}
func (m *module) readSchedules() ([]schedule, error) {
	rows := []schedule{}
	b, e := os.ReadFile(m.dir + "/schedules")
	if os.IsNotExist(e) {
		return rows, nil
	}
	if e != nil {
		return nil, e
	}
	e = json.Unmarshal(b, &rows)
	return rows, e
}
func (m *module) schedules(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	rows, e := m.readSchedules()
	if e != nil {
		fail(w, 503, "Jadwal tidak terbaca.")
		return
	}
	if r.Method == "GET" {
		send(w, rows)
		return
	}
	var in schedule
	run := strings.HasSuffix(r.URL.Path, "/run")
	if !run && r.Method != "DELETE" {
		if !decodeJSON(w, r, 4096, &in) || (!safeName.MatchString(in.Name) && !strings.Contains(in.Name, ":")) || in.nextRun(time.Now()) == 0 {
			fail(w, 400, "Periksa waktu dan sumber.")
			return
		}
		if in.Frequency != "Mingguan" {
			in.Day = ""
		}
		clock, _ := time.Parse("15:04", in.Clock)
		in.Clock = clock.Format("15:04")
		if in.Retention == 0 {
			in.Retention = prefs(m.dir).BackupRetention
			if r.Method == "PATCH" {
				for _, old := range rows {
					if old.ID == r.PathValue("id") {
						in.Retention = old.Retention
						break
					}
				}
			}
		}
		if in.Retention < 1 || in.Retention > 365 {
			w.WriteHeader(422)
			return
		}
		in.Next = in.nextRun(time.Now())
		in.Result = ""
	}
	id := r.PathValue("id")
	if id == "" || r.Method == "PATCH" {
		pause := false
		for _, s := range rows {
			oldTime, err := time.Parse("15:04", s.Clock)
			same := err == nil && s.Name == in.Name && oldTime.Format("15:04") == in.Clock && s.Frequency == in.Frequency && s.weekday() == in.weekday()
			if id != "" && s.ID == id && !in.Enabled && s.Name == in.Name {
				pause = true
			}
			if s.ID != id && same {
				fail(w, 409, "Jadwal sudah ada.")
				return
			}
		}
		if !pause {
			if strings.Contains(in.Name, ":") {
				if _, e := m.inputs(in.Name); e != nil {
					fail(w, 422, "Sumber tidak tersedia.")
					return
				}
			} else if !m.ready() || !regular(m.home+"/database/SQLite/"+in.Name+".db") {
				fail(w, 422, "Sumber belum tersedia.")
				return
			}
		}
	}
	if id == "" {
		in.ID = rand.Text()
		rows = append(rows, in)
	} else {
		i := 0
		for i < len(rows) && rows[i].ID != id {
			i++
		}
		if i == len(rows) {
			fail(w, 404, "Jadwal tidak ditemukan.")
			return
		}
		if run {
			if !m.scheduled(rows[i]) {
				fail(w, 503, "Backup gagal.")
				return
			}
			rows[i].Result = "Berhasil"
		} else if r.Method == "DELETE" {
			rows = append(rows[:i], rows[i+1:]...)
		} else {
			in.ID = id
			in.Result = rows[i].Result
			rows[i] = in
		}
	}
	if atomicWrite(m.dir+"/schedules", rows) != nil {
		fail(w, 503, "Gagal menyimpan jadwal.")
		return
	}
	send(w, rows)
}
func (m *module) tick(now time.Time) {
	m.lock.Lock()
	defer m.lock.Unlock()
	for id, p := range m.plans {
		if p.Until.Before(now) {
			delete(m.plans, id)
		}
	}
	if pending, ok := m.status(); !ok || pending || !m.ready() {
		return
	}
	rows, e := m.readSchedules()
	if e != nil {
		return
	}
	for i, s := range rows {
		if !s.Enabled {
			continue
		}
		if s.Result != scheduleRetryResult && s.Result != "Perlu pemeriksaan" && s.Next != s.nextRun(now) && (s.Next <= 0 || s.Next > now.Unix()) {
			healed := s.nextRun(now)
			if healed == 0 {
				continue
			}
			rows[i].Next = healed
			s.Next = healed
			if atomicWrite(m.dir+"/schedules", rows) != nil {
				return
			}
		}
		if s.Next > 0 && s.Next <= now.Unix() || s.Result == "Perlu pemeriksaan" {
			retry := s.Result == scheduleRetryResult
			rows[i].Next = s.nextRun(now)
			rows[i].Result = "Perlu pemeriksaan"
			if atomicWrite(m.dir+"/schedules", rows) != nil {
				return
			}
			if m.scheduled(s) {
				rows[i].Result = "Berhasil"
			} else if !retry && rows[i].Next > now.Unix()+3600 {
				rows[i].Next = now.Unix() + 3600
				rows[i].Result = scheduleRetryResult
			} else {
				rows[i].Result = "Gagal"
			}
			atomicWrite(m.dir+"/schedules", rows)
		}
	}
}
func (m *module) watch(done <-chan struct{}) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case now := <-tick.C:
			m.tick(now)
		case <-done:
			return
		}
	}
}
func (m *module) scheduled(s schedule) bool {
	if strings.Contains(s.Name, ":") {
		b, f, ok := m.pack(s.Name, s.ID)
		if !ok || len(f) > 0 {
			return false
		}
		keep := s.Retention - 1
		if keep < 0 {
			return true
		}
		for _, other := range m.bundles() {
			if other.ID == b.ID || other.Protected || other.Schedule != s.ID || other.Source != s.Name {
				continue
			}
			if local := m.bundlePath(other, ""); regular(local) && digest(local) != other.Hash {
				m.record("Retensi melewati arsip yang berubah", other.ID)
				continue
			}
			if keep > 0 {
				keep--
				continue
			}
			if digest(m.bundlePath(b, "")) != b.Hash {
				return false
			}
			if !m.pruneBundle(other) {
				m.record("Retensi salinan ditunda", other.ID)
			}
		}
		return true
	}
	name := m.archiveJobSchedule(s.Name, nil, s.ID)
	if name == "" {
		return false
	}
	dir := m.folder("backup/database")
	if dir == "" {
		return false
	}
	base := dir + "/" + name + ".db"
	var marker string
	if !validDB(base) || (!readJSON(base+".schedule", &marker) || marker != s.ID) && atomicWrite(base+".schedule", s.ID) != nil {
		return false
	}
	if len(m.missingCopies(name)) > 0 {
		m.record("Retensi ditunda karena salinan belum lengkap", name)
		return false
	}
	if s.Retention < 1 {
		return true
	}
	if targets, ok := m.loadTargets(); ok {
		for _, t := range targets {
			if !t.Enabled {
				continue
			}
			replica := m.targetDir(t, false) + "/" + name + ".db"
			if regular(replica) && atomicWrite(replica+".schedule", s.ID) != nil {
				m.record("Penanda retensi salinan gagal", t.Name)
				return false
			}
		}
	}
	m.pruneReplicas(s, dir, name)
	entries, e := os.ReadDir(dir)
	if e != nil {
		return false
	}
	type version struct {
		name, path string
		at         time.Time
	}
	var versions []version
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".db") || !safeName.MatchString(strings.TrimSuffix(entry.Name(), ".db")) {
			continue
		}
		path := dir + "/" + entry.Name()
		var key, source string
		if path == base || !regular(path+".source") || !regular(path+".schedule") || !readJSON(path+".schedule", &key) || key != s.ID || !readJSON(path+".source", &source) || source != s.Name {
			continue
		}
		if st, e := entry.Info(); e == nil && st.Mode().IsRegular() {
			versions = append(versions, version{entry.Name(), path, st.ModTime()})
		}
	}
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].at.After(versions[j].at) || versions[i].at.Equal(versions[j].at) && versions[i].name > versions[j].name
	})
	keep := s.Retention - 1
	for _, v := range versions {
		if lockedBackup(v.path) {
			continue
		}
		var oldHash string
		if !regular(v.path+".json") || !readJSON(v.path+".json", &oldHash) || oldHash == "" || digest(v.path) != oldHash {
			m.record("Retensi melewati arsip yang berubah", s.Name)
			continue
		}
		if keep > 0 {
			keep--
			continue
		}
		var hash string
		if !m.ready() || !readJSON(base+".json", &hash) || hash == "" || digest(base) != hash {
			return false
		}
		if lockedBackup(v.path) || !m.ready() || os.Remove(v.path) != nil {
			return false
		}
		for _, suffix := range []string{".source", ".lock", ".json", ".schedule"} {
			os.Remove(v.path + suffix)
		}
		if syncDir(dir) != nil {
			return false
		}
		m.record("Retensi jadwal", s.Name)
	}
	return true
}
func (m *module) pruneReplicas(s schedule, localDir, keepName string) {
	targets, ok := m.loadTargets()
	if !ok {
		return
	}
	for _, t := range targets {
		if !t.Enabled {
			continue
		}
		dir := m.targetDir(t, false)
		if dir == "" {
			m.record("Retensi salinan ditunda", t.Name)
			continue
		}
		entries, e := os.ReadDir(dir)
		if e != nil {
			m.record("Retensi salinan ditunda", t.Name)
			continue
		}
		type version struct {
			name, path string
			at         time.Time
		}
		var versions []version
		for _, entry := range entries {
			name, found := strings.CutSuffix(entry.Name(), ".db")
			if !found || !safeName.MatchString(name) {
				continue
			}
			path := dir + "/" + entry.Name()
			var key, source string
			scheduled := regular(path+".schedule") && readJSON(path+".schedule", &key) && key == s.ID
			if !scheduled {
				local := localDir + "/" + entry.Name()
				scheduled = regular(local+".schedule") && readJSON(local+".schedule", &key) && key == s.ID
			}
			if !scheduled || !regular(path+".source") || !readJSON(path+".source", &source) || source != s.Name {
				continue
			}
			if st, e := entry.Info(); e == nil && st.Mode().IsRegular() {
				versions = append(versions, version{name, path, st.ModTime()})
			}
		}
		sort.Slice(versions, func(i, j int) bool {
			if versions[i].name == keepName || versions[j].name == keepName {
				return versions[i].name == keepName
			}
			return versions[i].at.After(versions[j].at) || versions[i].at.Equal(versions[j].at) && versions[i].name > versions[j].name
		})
		keep := s.Retention
		for _, v := range versions {
			if v.name == keepName {
				keep--
				continue
			}
			if lockedBackup(v.path) || lockedBackup(localDir+"/"+v.name+".db") {
				continue
			}
			var hash string
			if !regular(v.path+".json") || !readJSON(v.path+".json", &hash) || hash == "" || digest(v.path) != hash {
				m.record("Retensi melewati salinan yang berubah", t.Name)
				continue
			}
			if keep > 0 {
				keep--
				continue
			}
			if !m.ready() || lockedBackup(v.path) || lockedBackup(localDir+"/"+v.name+".db") || os.Remove(v.path) != nil {
				m.record("Retensi salinan ditunda", t.Name)
				continue
			}
			for _, suffix := range []string{".source", ".lock", ".json", ".schedule"} {
				os.Remove(v.path + suffix)
			}
			if syncDir(dir) != nil {
				m.record("Retensi salinan ditunda", t.Name)
				continue
			}
			m.record("Retensi salinan", t.Name)
		}
	}
}
