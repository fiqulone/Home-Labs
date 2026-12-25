package httpapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (m *module) movedCandidate(id string) (resumePlan, obj, bool) {
	var p resumePlan
	var installed obj
	if !safeName.MatchString(id) || id == "backup" || id == "database" || id == "Files" || !m.ready() || m.exchangePending(id) {
		return p, installed, false
	}
	dir := m.appDir(id)
	if dbFolders[id] != "" && identity(m.home+"/database").Mnt_id != identity(m.home).Mnt_id {
		return p, installed, false
	}
	manifest := digest(dir + "/compose.yaml")
	if manifest == "" || identity(dir).Ino == 0 || identity(dir).Mnt_id != identity(m.home).Mnt_id || !readJSON(m.dir+"/installed-"+id, &installed) || installed["id"] != id || installed["manifest"] != manifest {
		return p, installed, false
	}
	if !readJSON(m.dir+"/resume-"+id, &p) || p.Disabled || p.Manifest != manifest || len(p.Services) == 0 || len(p.Services) != len(p.Order) {
		return p, installed, false
	}
	var spec struct {
		Services map[string]struct {
			DependsOn any `json:"depends_on"`
			Volumes   []struct {
				Source, Target, Type string
			}
		}
	}
	root := dir + "/data"
	if !readJSON(dir+"/compose.yaml", &spec) || len(spec.Services) != len(p.Services) {
		return p, installed, false
	}
	seen := map[string]bool{}
	for _, name := range p.Order {
		if !safeName.MatchString(name) || seen[name] {
			return p, installed, false
		}
		seen[name] = true
		if _, ok := p.Services[name]; !ok {
			return p, installed, false
		}
	}
	for name, service := range spec.Services {
		old, ok := p.Services[name]
		if !ok || len(service.Volumes) == 0 || len(service.Volumes) != len(old.Extra)+1 {
			return p, installed, false
		}
		deps := []string{}
		switch value := service.DependsOn.(type) {
		case nil:
		case []any:
			for _, dep := range value {
				name, ok := dep.(string)
				if !ok {
					return p, installed, false
				}
				deps = append(deps, name)
			}
		case map[string]any:
			for dep := range value {
				deps = append(deps, dep)
			}
		default:
			return p, installed, false
		}
		sort.Strings(deps)
		for _, dep := range deps {
			if _, ok := p.Services[dep]; !ok {
				return p, installed, false
			}
		}
		old.Depends = deps
		binds := []volumeBind{}
		for _, v := range service.Volumes {
			source := filepath.Join(dir, v.Source)
			st := identity(source)
			if v.Type != "bind" || source != root && filepath.Dir(source) != root || st.Ino == 0 || st.Mnt_id != identity(m.home).Mnt_id {
				return p, installed, false
			}
			binds = append(binds, volumeBind{source, v.Target, "bind", st.Ino})
		}
		if binds[0].Destination != old.Target {
			return p, installed, false
		}
		for i, extra := range old.Extra {
			if binds[i+1].Destination != extra.Destination {
				return p, installed, false
			}
		}
		old.Source, old.Inode, old.Extra = binds[0].Source, binds[0].Inode, binds[1:]
		kind := engineKind(id, old.Target)
		if name == "redis" && templates[id].Services[name].Image != "" {
			kind = "redis"
		}
		if !databaseFiles(kind, old.Source) {
			return p, installed, false
		}
		if !old.Stateless || old.Source != root+"/app" {
			f, e := os.Open(old.Source)
			if e != nil {
				return p, installed, false
			}
			names, e := f.Readdirnames(1)
			f.Close()
			if e != nil || len(names) == 0 {
				return p, installed, false
			}
		}
		p.Services[name] = old
	}
	return p, installed, true
}

func (m *module) inspectContainer(ctx context.Context, id, service, containerID string) (startupState, bool) {
	var c startupState
	if !dockerID.MatchString(containerID) {
		return c, false
	}
	data, e := m.engine(ctx, "GET", "/containers/"+containerID+"/json")
	if e != nil || json.Unmarshal(data, &c) != nil || c.ID != containerID || c.Config.Labels["com.docker.compose.project"] != "homelabs-"+id || c.Config.Labels["com.docker.compose.service"] != service {
		return c, false
	}
	return c, true
}

func (m *module) recoverableContainer(ctx context.Context, id, service, containerID string, candidate resumePlan) bool {
	s, ok := candidate.Services[service]
	if !ok {
		return false
	}
	if s.ID == containerID {
		return true
	}
	c, ok := m.inspectContainer(ctx, id, service, containerID)
	return ok && validBinds(s, c.Mounts)
}

func (m *module) writeMovedIdentity(id string, p resumePlan, installed obj) bool {
	installed["inode"] = identity(m.appDir(id)).Ino
	if installed["inode"] == uint64(0) || atomicWrite(m.dir+"/installed-"+id, installed) != nil {
		return false
	}
	return atomicWrite(m.dir+"/resume-"+id, p) == nil
}

func staleBindShape(s resumeService, actual []volumeBind) bool {
	expected := append([]volumeBind{{s.Source, s.Target, "bind", s.Inode}}, s.Extra...)
	if len(expected) != len(actual) {
		return false
	}
	for _, x := range expected {
		found := false
		for _, y := range actual {
			if x.Destination == y.Destination && y.Type == "bind" && filepath.IsAbs(y.Source) {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (m *module) reconcileMoved(ctx context.Context, id, target, action string) (bool, bool) {
	p, installed, ok := m.movedCandidate(id)
	if !ok {
		return false, false
	}
	rows, e := m.containers(ctx)
	if e != nil {
		return false, false
	}
	present := map[string]obj{}
	for _, row := range rows {
		if row["project"] != "homelabs-"+id {
			continue
		}
		name, _ := row["service"].(string)
		if _, ok := p.Services[name]; !ok || present[name] != nil {
			return false, false
		}
		present[name] = row
	}
	if target != "" && present[target] == nil {
		return false, false
	}
	stale := len(present) != len(p.Services)
	for name, row := range present {
		s := p.Services[name]
		containerID, _ := row["id"].(string)
		state, _ := row["state"].(string)
		c, ok := m.inspectContainer(ctx, id, name, containerID)
		if !ok || c.State.Status != state || state != "exited" && state != "created" && state != "running" && state != "paused" && state != "restarting" {
			return false, false
		}
		if validBinds(s, c.Mounts) {
			s.ID = containerID
		} else if s.ID == containerID && staleBindShape(s, c.Mounts) {
			stale = true
		} else {
			return false, false
		}
		p.Services[name] = s
	}
	if !stale || action == "/stop" || action == "adopt" {
		return m.writeMovedIdentity(id, p, installed), false
	}
	if socket() == "" {
		return false, false
	}
	duration := 15 * time.Minute
	if id == "paperlessngx" {
		duration = 32 * time.Minute
	}
	composeCtx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	dir := m.appDir(id)
	if compose(composeCtx, dir, id, "config", "-q") != nil || compose(composeCtx, dir, id, "up", "-d", "--force-recreate") != nil {
		return false, false
	}
	rows, e = m.containers(ctx)
	if e != nil {
		return false, true
	}
	present = map[string]obj{}
	for _, row := range rows {
		if row["project"] != "homelabs-"+id {
			continue
		}
		name, _ := row["service"].(string)
		if _, ok := p.Services[name]; !ok || present[name] != nil {
			return false, true
		}
		present[name] = row
	}
	if len(present) != len(p.Services) {
		return false, true
	}
	keep := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if keep[name] {
			return
		}
		keep[name] = true
		for _, dep := range p.Services[name].Depends {
			visit(dep)
		}
	}
	visit(target)
	for name, row := range present {
		s := p.Services[name]
		containerID, _ := row["id"].(string)
		c, ok := m.inspectContainer(ctx, id, name, containerID)
		if !ok || c.State.Status != "running" || row["state"] != "running" || !validBinds(s, c.Mounts) {
			return false, true
		}
		s.ID = containerID
		s.Missing = ""
		s.Attempt = ""
		if keep[name] {
			s.Enabled = true
		}
		p.Services[name] = s
	}
	stopped := true
	for _, s := range p.Services {
		if !s.Enabled {
			if _, e := m.engine(ctx, "POST", "/containers/"+s.ID+"/stop"); e != nil && engineStatus(e) != 304 {
				stopped = false
			}
		}
	}
	if !m.writeMovedIdentity(id, p, installed) {
		return false, true
	}
	m.record("Container dibuat ulang di lokasi HOME saat ini", id)
	return stopped, true
}

func (m *module) staleContainerBinds(ctx context.Context, c obj) bool {
	project, _ := c["project"].(string)
	if !strings.HasPrefix(project, "homelabs-") {
		return false
	}
	id := strings.TrimPrefix(project, "homelabs-")
	service, _ := c["service"].(string)
	containerID, _ := c["id"].(string)
	p, _, ok := m.movedCandidate(id)
	if !ok {
		return false
	}
	s, ok := p.Services[service]
	if !ok {
		return false
	}
	inspect, ok := m.inspectContainer(ctx, id, service, containerID)
	return ok && !validBinds(s, inspect.Mounts)
}
