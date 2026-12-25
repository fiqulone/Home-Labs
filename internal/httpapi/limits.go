package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"time"
)

type installLimits struct {
	CPU      float64 `json:"cpuMax"`
	RAM      int     `json:"ramMaxMiB"`
	Revision string  `json:"revision"`
}

func (v installLimits) valid(c obj) bool {
	return c != nil && v.Revision == c["revision"] && v.CPU >= .25 && math.Trunc(v.CPU*4) == v.CPU*4 && v.CPU <= c["allocatableCpu"].(float64) && v.RAM >= 128 && v.RAM%128 == 0 && uint64(v.RAM) <= c["allocatableRamMiB"].(uint64)
}

func (in *installRequest) bound(spec obj) {
	if in.Limits == nil {
		return
	}
	name := in.primary
	if name == "" {
		name = "app"
	}
	applyServiceLimit(spec["services"].(obj)[name].(obj), *in.Limits)
}
func applyServiceLimit(row obj, v installLimits) {
	row["cpus"] = strconv.FormatFloat(v.CPU, 'f', -1, 64)
	row["mem_limit"] = strconv.Itoa(v.RAM) + "m"
}

type containerLimits struct{ NanoCPUs, Memory, MemorySwap int64 }

func (m *module) currentLimits(ctx context.Context, id string) (containerLimits, bool) {
	var res struct{ HostConfig *containerLimits }
	b, e := m.engine(ctx, "GET", "/containers/"+id+"/json")
	if e != nil || json.Unmarshal(b, &res) != nil || res.HostConfig == nil {
		return containerLimits{}, false
	}
	return *res.HostConfig, true
}
func (l containerLimits) matches(v installLimits) bool {
	return l.NanoCPUs == int64(v.CPU*1e9) && l.Memory == int64(v.RAM)<<20
}
func (m *module) installedLimits(ctx context.Context, id string, in installRequest) bool {
	if in.Limits == nil && len(in.ServiceLimits) == 0 {
		return true
	}
	var plan resumePlan
	name := in.primary
	if name == "" {
		name = "app"
	}
	if !readJSON(m.dir+"/resume-"+id, &plan) || plan.Services[name].ID == "" {
		return false
	}
	for key, v := range in.ServiceLimits {
		id := plan.Services[key].ID
		if id == "" {
			return false
		}
		actual, ok := m.currentLimits(ctx, id)
		if !ok || !actual.matches(v) {
			return false
		}
	}
	if in.Limits == nil {
		return true
	}
	l, ok := m.currentLimits(ctx, plan.Services[name].ID)
	return ok && l.matches(*in.Limits)
}
func (m *module) changeLimits(ctx context.Context, app, primary, name, id, meta string, v installLimits, prior, state resourceState) bool {
	old, ok := m.currentLimits(ctx, id)
	if !ok {
		return false
	}
	apply := func(ctx context.Context, n int64, ram int64, swap int64) bool {
		args := []string{"--host", "unix://" + socket(), "update", "--cpus", strconv.FormatFloat(float64(n)/1e9, 'f', -1, 64), "--memory", fmt.Sprint(ram)}
		if swap != 0 {
			args = append(args, "--memory-swap", fmt.Sprint(swap))
		}
		return exec.CommandContext(ctx, "docker", append(args, id)...).Run() == nil
	}
	ram := int64(v.RAM) << 20
	if old.MemorySwap > 0 && old.MemorySwap < ram {
		return false
	}
	pending := meta + ".limits.pending"
	tx := limitTransaction{id, name, old, prior, state, false}
	if !m.owned(app) || !overrideAllowed(m.appDir(app)+"/compose.override.yaml", primary, prior) || atomicWrite(pending, tx) != nil {
		return false
	}
	if !apply(ctx, int64(v.CPU*1e9), ram, 0) {
		return false
	}
	next, ok := m.currentLimits(ctx, id)
	if !ok || !next.matches(v) {
		return false
	}
	if m.recoverLimits(ctx, app, meta, primary, state.Manifest) {
		return true
	}
	rollback, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	tx.Rollback = true
	if !regular(pending) || atomicWrite(pending, tx) != nil || !apply(rollback, old.NanoCPUs, old.Memory, old.MemorySwap) || !m.recoverLimits(rollback, app, meta, primary, state.Manifest) {
		m.record("Periksa pemulihan batas container", id)
	}
	return false
}

type resourceState struct {
	Manifest      string                   `json:"manifest"`
	Limits        *installLimits           `json:"limits"`
	ServiceLimits map[string]installLimits `json:"serviceLimits"`
}

func (m *module) resources(ctx context.Context, id, meta, primary string) (resourceState, bool) {
	var state resourceState
	if !readJSON(meta, &state) || state.Manifest == "" || !m.recoverLimits(ctx, id, meta, primary, state.Manifest) {
		return state, false
	}
	if _, err := os.Lstat(meta + ".limits"); os.IsNotExist(err) {
		return state, true
	}
	var last resourceState
	if !readJSON(meta+".limits", &last) {
		return state, false
	}
	if last.Manifest != "" {
		return last, last.Manifest == state.Manifest
	}
	var legacy installLimits
	var plan resumePlan
	if !readJSON(meta+".limits", &legacy) || legacy.CPU <= 0 || legacy.RAM <= 0 || !readJSON(m.dir+"/resume-"+id, &plan) || plan.Manifest != state.Manifest || plan.Services[primary].ID == "" {
		return state, false
	}
	if len(plan.Services) == 1 {
		state.Limits = &legacy
		return state, true
	}
	state.Limits = nil
	state.ServiceLimits = map[string]installLimits{}
	for name, s := range plan.Services {
		actual, ok := m.currentLimits(ctx, s.ID)
		if !ok {
			return state, false
		}
		if actual.NanoCPUs == 0 && actual.Memory == 0 {
			continue
		}
		v := installLimits{float64(actual.NanoCPUs) / 1e9, int(actual.Memory >> 20), legacy.Revision}
		if !actual.matches(v) || v.CPU <= 0 || v.RAM <= 0 {
			return state, false
		}
		state.set(name, primary, v)
	}
	return state, true
}
func (s *resourceState) set(name, primary string, v installLimits) {
	if name == primary {
		s.Limits = &v
		return
	}
	if s.ServiceLimits == nil {
		s.ServiceLimits = map[string]installLimits{}
	}
	s.ServiceLimits[name] = v
}
func (s resourceState) fits(c obj) bool {
	if c == nil {
		return false
	}
	in := installRequest{ServiceLimits: map[string]installLimits{}}
	if s.Limits != nil {
		v := *s.Limits
		v.Revision = c["revision"].(string)
		in.Limits = &v
	}
	for k, v := range s.ServiceLimits {
		v.Revision = c["revision"].(string)
		in.ServiceLimits[k] = v
	}
	return in.validLimits(c)
}
