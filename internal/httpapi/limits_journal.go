package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
)

type limitTransaction struct {
	Container, Service string
	Before             containerLimits
	Prior, After       resourceState
	Rollback           bool
}

func (s resourceState) override(primary string) obj {
	services := obj{}
	add := func(n string, v installLimits) { row := obj{}; applyServiceLimit(row, v); services[n] = row }
	for n, v := range s.ServiceLimits {
		add(n, v)
	}
	if s.Limits != nil {
		add(primary, *s.Limits)
	}
	return obj{"services": services, "x-homelabs-manifest": s.Manifest}
}
func overrideAllowed(path, primary string, states ...resourceState) bool {
	if _, err := os.Lstat(filepath.Join(filepath.Dir(path), "compose.override.yml")); !os.IsNotExist(err) {
		return false
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return true
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, s := range states {
		b, e := json.Marshal(s.override(primary))
		if e == nil && bytes.Equal(data, append(b, '\n')) {
			return true
		}
	}
	return false
}
func (m *module) recoverLimits(ctx context.Context, app, meta, primary, manifest string) bool {
	file := meta + ".limits"
	pending := file + ".pending"
	if _, err := os.Lstat(pending); os.IsNotExist(err) {
		return true
	}
	var tx limitTransaction
	var plan resumePlan
	if !regular(pending) || !readJSON(pending, &tx) || !m.owned(app) || manifest == "" || manifest != tx.After.Manifest || manifest != tx.Prior.Manifest || !dockerID.MatchString(tx.Container) || !readJSON(m.dir+"/resume-"+app, &plan) || plan.Manifest != manifest || plan.Services[primary].ID == "" || plan.Services[tx.Service].ID != tx.Container {
		return false
	}
	target, ok := tx.After.ServiceLimits[tx.Service]
	if tx.Service == primary && tx.After.Limits != nil {
		target = *tx.After.Limits
		ok = true
	}
	if !ok {
		return false
	}
	actual, ok := m.currentLimits(ctx, tx.Container)
	if !ok {
		return false
	}
	state := tx.After
	if tx.Rollback || !actual.matches(target) {
		if actual != tx.Before {
			return false
		}
		state = tx.Prior
	}
	path := m.appDir(app) + "/compose.override.yaml"
	if !m.owned(app) || !overrideAllowed(path, primary, tx.Prior, tx.After) || atomicWrite(path, state.override(primary)) != nil || atomicWrite(file, state) != nil {
		return false
	}
	return os.Remove(pending) == nil && syncDir(m.dir) == nil
}
