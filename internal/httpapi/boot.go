package httpapi

import (
	"context"
	"encoding/json"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type resumeService struct {
	ID, Source, Target string
	Attempt            string
	Missing            string
	Inode              uint64
	Enabled            bool
	Stateless          bool
	Depends            []string
	Extra              []volumeBind
}
type resumePlan struct {
	Manifest, Boot string
	Disabled       bool
	Services       map[string]resumeService
	Order          []string
}

func bindData(src, dest string) []obj {
	return []obj{{"type": "bind", "source": src, "target": dest, "bind": obj{"create_host_path": false}}}
}

type dependencyRules map[string]map[string]string

func dependencies(service obj) ([]string, bool) {
	switch v := service["depends_on"].(type) {
	case nil:
		return nil, true
	case []string:
		return v, true
	case dependencyRules:
		names := make([]string, 0, len(v))
		for name := range v {
			names = append(names, name)
		}
		sort.Strings(names)
		return names, true
	}
	return nil, false
}
func order(spec obj) ([]string, bool) {
	result := []string{}
	seen := map[string]bool{}
	var visit func(string) bool
	visit = func(n string) bool {
		if ok, exists := seen[n]; exists {
			return ok
		}
		seen[n] = false
		s, ok := spec[n].(obj)
		if !ok {
			return false
		}
		deps, ok := dependencies(s)
		if !ok {
			return false
		}
		for _, dep := range deps {
			if !visit(dep) {
				return false
			}
		}
		seen[n] = true
		result = append(result, n)
		return true
	}
	for n := range spec {
		if !visit(n) {
			return nil, false
		}
	}
	return result, true
}
func bootID() string {
	b, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(b))
}

var dockerID = regexp.MustCompile("^[a-f0-9]{64}$")

func (m *module) capture(ctx context.Context, id, manifest string, spec obj) bool {
	services := spec["services"].(obj)
	names, ok := order(services)
	if !ok {
		return false
	}
	p := resumePlan{Manifest: manifest, Boot: engineEpoch(bootID()), Services: map[string]resumeService{}, Order: names}
	rows, e := m.containers(ctx)
	if e != nil {
		return false
	}
	for _, c := range rows {
		if c["project"] != "homelabs-"+id {
			continue
		}
		n := c["service"].(string)
		s, ok := services[n].(obj)
		if !ok || p.Services[n].ID != "" || c["state"] != "running" || !dockerID.MatchString(c["id"].(string)) {
			return false
		}
		v := s["volumes"].([]obj)[0]
		source := filepath.Join(m.appDir(id), v["source"].(string))
		st := identity(source)
		if st.Ino == 0 || st.Mnt_id != identity(m.home).Mnt_id {
			return false
		}
		deps, ok := dependencies(s)
		if !ok {
			return false
		}
		item := resumeService{ID: c["id"].(string), Source: source, Target: v["target"].(string), Inode: st.Ino, Enabled: true, Depends: deps}
		item.Stateless = n == "app" && (id == "adminer" || id == "phpmyadmin" || id == "cloudflaretunnel" || id == "aria2ariang") && source == m.appDir(id)+"/data/app"
		for _, bind := range s["volumes"].([]obj)[1:] {
			path := filepath.Join(m.appDir(id), bind["source"].(string))
			stat := identity(path)
			if stat.Mnt_id != st.Mnt_id {
				return false
			}
			item.Extra = append(item.Extra, volumeBind{path, bind["target"].(string), "bind", stat.Ino})
		}
		p.Services[n] = item
	}
	return len(p.Services) == len(names) && m.ready() && atomicWrite(m.dir+"/resume-"+id, p) == nil
}
func databaseFiles(id, path string) bool {
	nonempty := func(name string) bool {
		info, err := os.Lstat(filepath.Join(path, name))
		return err == nil && info.Mode().IsRegular() && info.Size() > 0
	}
	switch id {
	case "postgresql":
		return nonempty("PG_VERSION") && identity(path+"/global").Mnt_id == identity(path).Mnt_id && nonempty("global/pg_control")
	case "mysql", "mariadb":
		return nonempty("ibdata1") && identity(path+"/mysql").Mnt_id == identity(path).Mnt_id && identity(path+"/mysql").Ino != 0
	case "mongodb":
		return nonempty("WiredTiger") && nonempty("WiredTiger.wt")
	case "redis":
		return identity(path+"/appendonlydir").Ino != 0 && identity(path+"/appendonlydir").Mnt_id == identity(path).Mnt_id && nonempty("appendonlydir/appendonly.aof.manifest")
	}
	return true
}
func engineKind(id, target string) string {
	if _, ok := templates[id]; !ok {
		return ""
	}
	switch target {
	case "/var/lib/postgresql/data":
		return "postgresql"
	case "/var/lib/mysql":
		return id
	case "/data/db":
		return "mongodb"
	case "/data":
		if id == "redis" {
			return id
		}
	}
	return ""
}
func (m *module) intact(id string, s resumeService) bool {
	st := identity(s.Source)
	root := m.appDir(id) + "/data"
	for _, v := range s.Extra {
		st := identity(v.Source)
		if st.Ino == 0 || st.Ino != v.Inode || st.Mnt_id != identity(m.home).Mnt_id {
			return false
		}
	}
	if !m.owned(id) || identity(root).Mnt_id != identity(m.home).Mnt_id || st.Ino != s.Inode || st.Mnt_id != identity(m.home).Mnt_id || st.Ino == 0 {
		return false
	}
	kind := engineKind(id, s.Target)
	if s.Source == root+"/redis" && templates[id].Services["redis"].Image != "" {
		kind = "redis"
	}
	if !databaseFiles(kind, s.Source) {
		return false
	}
	if s.Stateless && s.Source == root+"/app" {
		return true
	}
	f, e := os.Open(s.Source)
	if e != nil {
		return false
	}
	defer f.Close()
	names, e := f.Readdirnames(1)
	return e == nil && len(names) > 0
}
func (m *module) intent(c obj, action string, commit bool) bool {
	id := strings.TrimPrefix(c["project"].(string), "homelabs-")
	n := c["service"].(string)
	file := m.dir + "/resume-" + id
	var p resumePlan
	if _, e := os.Lstat(file); os.IsNotExist(e) {
		return action == "/stop" || m.legacyData(id, n)
	}
	if !readJSON(file, &p) || p.Disabled {
		return action == "/stop"
	}
	s := p.Services[n]
	if s.ID != c["id"] || !m.owned(id) {
		return false
	}
	s.Enabled = action != "/stop"
	if s.Enabled && !m.intact(id, s) {
		return false
	}
	if !commit {
		return true
	}
	s.Attempt = ""
	p.Services[n] = s
	return atomicWrite(file, p) == nil
}

type intentSnapshot struct {
	Enabled bool
	Attempt string
	Found   bool
}

func (m *module) snapshotIntent(c obj) intentSnapshot {
	id := strings.TrimPrefix(c["project"].(string), "homelabs-")
	n := c["service"].(string)
	var p resumePlan
	if !readJSON(m.dir+"/resume-"+id, &p) || p.Disabled {
		return intentSnapshot{}
	}
	s, ok := p.Services[n]
	if !ok || s.ID != c["id"] || !m.owned(id) {
		return intentSnapshot{}
	}
	return intentSnapshot{Enabled: s.Enabled, Attempt: s.Attempt, Found: true}
}
func (m *module) restoreIntent(c obj, snapshot intentSnapshot) bool {
	if !snapshot.Found {
		return true
	}
	id := strings.TrimPrefix(c["project"].(string), "homelabs-")
	n := c["service"].(string)
	file := m.dir + "/resume-" + id
	var p resumePlan
	if !readJSON(file, &p) || p.Disabled {
		return false
	}
	s, ok := p.Services[n]
	if !ok || s.ID != c["id"] || !m.owned(id) {
		return false
	}
	s.Enabled = snapshot.Enabled
	s.Attempt = snapshot.Attempt
	p.Services[n] = s
	return atomicWrite(file, p) == nil
}
func (m *module) dependencyGate(ctx context.Context, c obj, rows []obj, action string) (string, bool) {
	id := strings.TrimPrefix(c["project"].(string), "homelabs-")
	name := c["service"].(string)
	var p resumePlan
	if !readJSON(m.dir+"/resume-"+id, &p) || p.Disabled {
		return "", false
	}
	state := map[string]string{}
	ids := map[string]string{}
	for _, row := range rows {
		if row["project"] == c["project"] {
			state[row["service"].(string)] = row["state"].(string)
			ids[row["service"].(string)] = row["id"].(string)
		}
	}
	if action == "/stop" {
		for other, s := range p.Services {
			if other == name {
				continue
			}
			for _, dep := range s.Depends {
				if dep == name && (state[other] == "running" || state[other] == "paused" || state[other] == "restarting") {
					return "Hentikan layanan pemakai dahulu.", false
				}
			}
		}
		return "", false
	}
	for _, dep := range p.Services[name].Depends {
		if state[dep] != "running" {
			return "Mulai dependensi dahulu dan tunggu sehat.", false
		}
		b, e := m.engine(ctx, "GET", "/containers/"+ids[dep]+"/json")
		if engineStatus(e) == 0 && e != nil || engineStatus(e) == 503 {
			return "", true
		}
		var detail struct {
			State struct {
				Health *struct{ Status string }
			}
		}
		if e != nil || json.Unmarshal(b, &detail) != nil || detail.State.Health != nil && detail.State.Health.Status != "healthy" {
			return "Mulai dependensi dahulu dan tunggu sehat.", false
		}
	}
	return "", false
}
func writableBind(dir string) bool {
	var fs unix.Statfs_t
	return unix.Statfs(dir, &fs) == nil && fs.Flags&unix.ST_RDONLY == 0 && fs.Bavail > 0 && (fs.Files == 0 || fs.Ffree > 0)
}
func (m *module) canResume(id string, s resumeService) bool {
	if !m.ready() || !m.intact(id, s) || !writableBind(s.Source) {
		return false
	}
	for _, v := range s.Extra {
		if !writableBind(v.Source) {
			return false
		}
	}
	return true
}
func (m *module) resume(ctx context.Context, id, boot string) bool {
	file := m.dir + "/resume-" + id
	var p resumePlan
	if !m.owned(id) {
		m.reconcileMoved(ctx, id, "", "adopt")
	}
	if !readJSON(file, &p) || p.Disabled || !m.owned(id) || digest(m.appDir(id)+"/compose.yaml") != p.Manifest || len(p.Services) == 0 || len(p.Order) != len(p.Services) {
		return false
	}
	settled := p.Boot == boot
	seen := map[string]bool{}
	for _, name := range p.Order {
		service, found := p.Services[name]
		if !found || seen[name] || !safeName.MatchString(name) {
			return false
		}
		for _, dep := range service.Depends {
			if !seen[dep] {
				return false
			}
		}
		seen[name] = true
	}
	stale := false
	for _, s := range p.Services {
		root := m.appDir(id) + "/data"
		if s.Source != root && filepath.Dir(s.Source) != root || identity(s.Source).Ino != s.Inode {
			stale = true
		}
	}
	if stale {
		if q, ok := m.movedStack(ctx, id, p, false); ok {
			p = q
		}
	}
	ready := map[string]bool{}
	complete := true
	markMissing := func(n string, s resumeService, label string) bool {
		if s.Missing == boot {
			return true
		}
		s.Missing = boot
		p.Services[n] = s
		if atomicWrite(file, p) != nil {
			return false
		}
		m.record(label, id+"/"+n)
		return true
	}
	clearMissing := func(n string, s resumeService) bool {
		if s.Missing == "" {
			return true
		}
		s.Missing = ""
		p.Services[n] = s
		return atomicWrite(file, p) == nil
	}
	for _, n := range p.Order {
		s, ok := p.Services[n]
		if !ok {
			return false
		}
		if !s.Enabled {
			if dockerID.MatchString(s.ID) {
				b, e := m.engine(ctx, "GET", "/containers/"+s.ID+"/json")
				if engineStatus(e) == 404 {
					if !markMissing(n, s, "Container layanan nonaktif tidak ditemukan") {
						complete = false
					}
					continue
				}
				var c struct {
					ID     string
					State  struct{ Status string }
					Config struct{ Labels map[string]string }
				}
				if e != nil || json.Unmarshal(b, &c) != nil || c.ID != s.ID || c.Config.Labels["com.docker.compose.project"] != "homelabs-"+id || c.Config.Labels["com.docker.compose.service"] != n || !clearMissing(n, s) {
					complete = false
					continue
				}
				switch c.State.Status {
				case "running", "restarting":
					m.engine(ctx, "POST", "/containers/"+s.ID+"/stop")
					complete = false
				case "paused":
					if _, e := m.engine(ctx, "POST", "/containers/"+s.ID+"/unpause"); engineStatus(e) != 404 {
						m.engine(ctx, "POST", "/containers/"+s.ID+"/stop")
					}
					complete = false
				case "created", "exited", "dead", "removing":
				default:
					complete = false
				}
			}
			continue
		}
		allowed := true
		for _, d := range s.Depends {
			allowed = allowed && ready[d]
		}
		if !allowed || !dockerID.MatchString(s.ID) || !m.intact(id, s) {
			complete = false
			continue
		}
		path := "/containers/" + s.ID
		var c struct {
			ID    string
			State struct {
				Status string
				Health *struct{ Status string }
			}
			Mounts     []volumeBind
			Config     struct{ Labels map[string]string }
			HostConfig struct{ RestartPolicy struct{ Name string } }
		}
		b, e := m.engine(ctx, "GET", path+"/json")
		if engineStatus(e) == 404 {
			markMissing(n, s, "Container tidak ditemukan setelah boot")
			complete = false
			continue
		}
		if e != nil || json.Unmarshal(b, &c) != nil || c.ID != s.ID || c.Config.Labels["com.docker.compose.project"] != "homelabs-"+id || c.Config.Labels["com.docker.compose.service"] != n || !validBinds(s, c.Mounts) || c.HostConfig.RestartPolicy.Name != "no" || !clearMissing(n, s) {
			complete = false
			continue
		}
		s.Missing = ""
		if !m.canResume(id, s) {
			complete = false
			continue
		}
		action := map[string]string{"exited": "/start", "created": "/start", "paused": "/unpause"}[c.State.Status]
		if action != "" && s.Attempt != boot {
			s.Attempt = boot
			p.Services[n] = s
			if atomicWrite(file, p) != nil {
				return false
			}
			if !m.canResume(id, s) {
				s.Attempt = ""
				p.Services[n] = s
				if atomicWrite(file, p) != nil {
					return false
				}
				return false
			}
			if _, e = m.engine(ctx, "POST", path+action); e == nil || engineStatus(e) == 304 {
				label := "Mulai setelah boot"
				if action == "/unpause" {
					label = "Lanjutkan setelah boot"
				}
				m.record(label, id+"/"+n)
			} else if engineStatus(e) == 404 {
				markMissing(n, s, "Container tidak ditemukan setelah boot")
			} else {
				s.Attempt = ""
				p.Services[n] = s
				atomicWrite(file, p)
			}
		}
		if c.State.Status == "running" && s.Attempt != "" {
			s.Attempt = ""
			p.Services[n] = s
			if atomicWrite(file, p) != nil {
				complete = false
			}
		}
		needsHealth := engineKind(id, s.Target) != "" || (n == "redis" && templates[id].Services[n].Image != "")
		ready[n] = c.State.Status == "running" && ((c.State.Health == nil && !needsHealth) || (c.State.Health != nil && c.State.Health.Status == "healthy"))
		if !ready[n] {
			complete = false
		}
	}
	if !complete {
		return false
	}
	if settled {
		return true
	}
	if connectorPath(id) != "" && p.Services["app"].Enabled {
		var installation struct{ Port int }
		if !readJSON(m.dir+"/installed-"+id, &installation) || installation.Port < 1 || installation.Port > 65535 {
			return false
		}
		probe, cancel := context.WithTimeout(ctx, 2*time.Second)
		ok := connectorReady(probe, installation.Port, connectorPath(id))
		cancel()
		if !ok {
			return false
		}
	}
	p.Boot = boot
	if atomicWrite(file, p) != nil {
		return false
	}
	m.record("Pemeriksaan boot selesai", id)
	return true
}
func (m *module) recoverBoot(done <-chan struct{}) {
	boot := bootID()
	if boot == "" || socket() == "" {
		return
	}
	delay := time.Second
	failed := map[string]int{}
	for {
		select {
		case <-done:
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, 30*time.Second)
		if pending, ok := m.status(); !ok || pending || !m.ready() {
			continue
		}
		entries, e := os.ReadDir(m.dir)
		if e != nil {
			continue
		}
		epoch := engineEpoch(boot)
		for _, f := range entries {
			if app, ok := strings.CutPrefix(f.Name(), "exchange-"); ok && safeName.MatchString(app) {
				m.lock.Lock()
				if m.exchangePending(app) {
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					swapped, done := m.finishExchange(ctx, app)
					cancel()
					if done {
						action := "Pertukaran belum terjadi · data aktif dipertahankan"
						if swapped {
							action = "Identitas data dipulihkan · layanan tetap berhenti"
						}
						m.record(action, app)
					}
				}
				m.lock.Unlock()
				continue
			}
			id, match := strings.CutPrefix(f.Name(), "resume-")
			if !match || !safeName.MatchString(id) {
				continue
			}
			m.lock.Lock()
			var plan resumePlan
			file := m.dir + "/" + f.Name()
			meta := m.dir + "/installed-" + id
			if _, err := os.Lstat(meta + ".limits.pending"); !os.IsNotExist(err) {
				var saved struct{ Manifest, PrimaryService string }
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				loaded := readJSON(meta, &saved)
				if saved.PrimaryService == "" {
					saved.PrimaryService = "app"
				}
				ok := loaded && m.recoverLimits(ctx, id, meta, saved.PrimaryService, saved.Manifest)
				cancel()
				if !ok {
					m.lock.Unlock()
					continue
				}
			}
			if readJSON(file, &plan) && (plan.Disabled || epoch == boot && strings.HasPrefix(plan.Boot, boot+"/")) {
				m.lock.Unlock()
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if !m.resume(ctx, id, epoch) {
				failed[id]++
				if failed[id] == 16 {
					m.record("Perlu pemeriksaan setelah boot", id)
				}
			} else {
				delete(failed, id)
			}
			cancel()
			m.lock.Unlock()
		}
	}
}
func (m *module) legacyData(id, n string) bool {
	if !m.owned(id) || !safeName.MatchString(n) {
		return false
	}
	var old struct {
		Services map[string]struct{ Volumes []string }
	}
	dir := m.appDir(id)
	if !readJSON(dir+"/compose.yaml", &old) {
		return false
	}
	source := "./data"
	if len(old.Services) > 1 {
		source += "/" + n
	}
	v := old.Services[n].Volumes
	if len(v) != 1 || !strings.HasPrefix(v[0], source+":") {
		return false
	}
	data := filepath.Join(dir, source)
	return m.intact(id, resumeService{Source: data, Inode: identity(data).Ino})
}
