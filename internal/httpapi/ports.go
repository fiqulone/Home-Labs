package httpapi

import (
	"context"
	"encoding/json"
	"net"
	"strconv"
)

func (in *installRequest) portKeys() []string {
	var keys []string
	for _, p := range in.bindings {
		keys = append(keys, strconv.Itoa(p)+"/tcp")
	}
	for _, p := range in.udp {
		keys = append(keys, strconv.Itoa(p)+"/udp")
	}
	return keys
}
func (m *module) portsFree(ctx context.Context, keys []string) bool {
	used := map[string]bool{}
	for _, key := range keys {
		if used[key] || m.reserved[key] {
			return false
		}
		used[key] = true
	}
	b, e := m.engine(ctx, "GET", "/containers/json?all=true")
	var rows []container
	if e != nil || json.Unmarshal(b, &rows) != nil {
		return false
	}
	for _, c := range rows {
		for _, p := range c.Ports {
			ip := net.ParseIP(p.IP)
			if p.IP != "" && ip != nil && !ip.IsUnspecified() && ip.String() != "127.0.0.1" {
				continue
			}
			if p.PublicPort != 0 && used[strconv.Itoa(p.PublicPort)+"/"+p.Type] {
				return false
			}
		}
	}
	return true
}
func (m *module) usesInstallation(id string) bool {
	schedules, e := m.readSchedules()
	if e != nil {
		return true
	}
	for _, s := range schedules {
		if s.Name == "app:"+id || s.Name == "container:"+id {
			return true
		}
	}
	if dbFolders[id] == "" {
		return false
	}
	var installed struct{ Port int }
	all, e := m.profiles(nil)
	if e != nil || !readJSON(m.dir+"/installed-"+id, &installed) || installed.Port == 0 {
		return true
	}
	for _, p := range all {
		if p.Engine == id && p.local() && p.Port == installed.Port && p.Manager.Password != "" {
			return true
		}
	}
	return false
}
