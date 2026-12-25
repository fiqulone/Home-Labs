package httpapi

import (
	"context"
	"os"
	"strings"
	"time"
)

type exchangeRecord struct {
	App, Backup, Folder, Volume, Installed, Before, After, Original, Incoming string
	Parent, Stage                                                             uint64
	At                                                                        int64
}

func (m *module) exchangePath(id string) string { return m.dir + "/exchange-" + id }
func (m *module) exchangePending(id string) bool {
	_, e := os.Lstat(m.exchangePath(id))
	return !os.IsNotExist(e)
}
func (m *module) prepareExchange(id, backup, folder, before string, next resumePlan) (exchangeRecord, bool) {
	base := m.home + "/restore"
	stage := base + "/" + folder
	rec := exchangeRecord{App: id, Backup: backup, Folder: folder, Volume: stamp(m.home), Installed: digest(m.dir + "/installed-" + id), Before: before, After: fingerprint(next), Original: treeStamp(m.appDir(id)+"/data", true), Incoming: treeStamp(stage+"/data", true), Parent: identity(base).Ino, Stage: identity(stage).Ino, At: time.Now().Unix()}
	var current resumePlan
	if rec.Volume == "" || rec.Installed == "" || rec.Original == "" || rec.Incoming == "" || rec.Parent == 0 || rec.Stage == 0 || !m.owned(id) || !readJSON(m.dir+"/resume-"+id, &current) || fingerprint(current) != before || stackKey(current) != stackKey(next) {
		return rec, false
	}
	return rec, atomicWrite(m.exchangePath(id), rec) == nil
}

func (m *module) finishExchange(ctx context.Context, id string) (bool, bool) {
	var rec exchangeRecord
	file := m.exchangePath(id)
	if !safeName.MatchString(id) || !regular(file) || !readJSON(file, &rec) || rec.App != id || !safeName.MatchString(rec.Folder) || !safeName.MatchString(rec.Backup) || dbFolders[id] != "" || !m.identified(id) || rec.Volume != stamp(m.home) || rec.Installed != digest(m.dir+"/installed-"+id) {
		return false, false
	}
	base := m.home + "/restore"
	stage := base + "/" + rec.Folder
	root := m.appDir(id) + "/data"
	home := identity(m.home)
	if rec.Stage == 0 || rec.Parent == 0 || identity(base).Ino != rec.Parent || identity(stage).Ino != rec.Stage || identity(base).Mnt_id != home.Mnt_id || identity(stage).Mnt_id != home.Mnt_id || identity(root).Mnt_id != home.Mnt_id || identity(stage+"/data").Mnt_id != home.Mnt_id {
		return false, false
	}
	var current resumePlan
	planFile := m.dir + "/resume-" + id
	if !readJSON(planFile, &current) || current.Disabled || len(current.Services) == 0 || len(current.Order) != len(current.Services) || current.Manifest != digest(m.appDir(id)+"/compose.yaml") {
		return false, false
	}
	prior := fingerprint(current)
	if prior != rec.Before && prior != rec.After {
		return false, false
	}
	for n, s := range current.Services {
		if s.Enabled {
			return false, false
		}
		s.Inode = identity(s.Source).Ino
		for i, v := range s.Extra {
			s.Extra[i].Inode = identity(v.Source).Ino
		}
		current.Services[n] = s
	}
	if _, ok := m.verifyStopped(ctx, id, current); !ok {
		return false, false
	}
	active, saved := treeStamp(root, true), treeStamp(stage+"/data", true)
	if active == "" || saved == "" || active == saved {
		return false, false
	}
	switched := active == rec.Incoming && saved == rec.Original && fingerprint(current) == rec.After
	untouched := active == rec.Original && saved == rec.Incoming && fingerprint(current) == rec.Before && prior == rec.Before
	if (!switched && !untouched) || ctx.Err() != nil || !m.ready() || syncDir(stage) != nil || syncDir(m.appDir(id)) != nil {
		return false, false
	}
	if switched && prior != rec.After && atomicWrite(planFile, current) != nil {
		return false, false
	}
	if !m.ready() || os.Remove(file) != nil || syncDir(m.dir) != nil {
		return false, false
	}
	return switched, true
}

func (m *module) exchangeNotices(rows []obj) []obj {
	entries, _ := os.ReadDir(m.dir)
	for _, f := range entries {
		id, ok := strings.CutPrefix(f.Name(), "exchange-")
		if !ok || !safeName.MatchString(id) {
			continue
		}
		var rec exchangeRecord
		name := id
		if regular(m.exchangePath(id)) && readJSON(m.exchangePath(id), &rec) && rec.App == id && safeName.MatchString(rec.Folder) {
			name += " · /HOME/restore/" + rec.Folder
		}
		rows = append([]obj{{"action": "Pemulihan tertahan · periksa kedua folder data dan Docker", "name": name, "at": rec.At}}, rows...)
	}
	return rows
}
