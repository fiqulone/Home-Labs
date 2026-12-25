package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"strings"
	"time"
)

func (m *module) stream(w http.ResponseWriter, r *http.Request, kind string, poll func() (any, bool)) {
	w.Header().Set("Content-Type", "text/event-stream")
	ctl := http.NewResponseController(w)
	var previous string
	for {
		if _, ok := m.status(); !ok || !m.valid(r) {
			return
		}
		data, last := poll()
		if r.Context().Err() != nil || !m.valid(r) {
			return
		}
		b, e := json.Marshal(data)
		if e != nil {
			return
		}
		ctl.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if string(b) != previous {
			_, e = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, b)
			previous = string(b)
		} else {
			_, e = fmt.Fprint(w, ": ping\n\n")
		}
		if e != nil || ctl.Flush() != nil || last {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

type logTail struct{ buf bytes.Buffer }

func (t *logTail) Write(b []byte) (int, error) {
	n, err := t.buf.Write(b)
	if extra := t.buf.Len() - (4 << 20); extra > 0 {
		t.buf.Next(extra)
	}
	return n, err
}
func readLogTail(src io.Reader) ([]byte, error) {
	r := bufio.NewReader(src)
	var t logTail
	h, err := r.Peek(8)
	if err != nil || h[0] > 2 || h[1] != 0 || h[2] != 0 || h[3] != 0 {
		_, err = io.Copy(&t, r)
		return t.buf.Bytes(), err
	}
	var header [8]byte
	for {
		_, err = io.ReadFull(r, header[:])
		if err == io.EOF {
			return t.buf.Bytes(), nil
		}
		if err != nil {
			return nil, err
		}
		if header[0] > 2 || header[1] != 0 || header[2] != 0 || header[3] != 0 {
			return nil, os.ErrInvalid
		}
		if _, err = io.CopyN(&t, r, int64(binary.BigEndian.Uint32(header[4:]))); err != nil {
			return nil, err
		}
	}
}

type blkioEntry struct {
	Major uint64  `json:"major"`
	Minor uint64  `json:"minor"`
	Op    string  `json:"op"`
	Value *uint64 `json:"value"`
}

type previousCPU struct {
	Usage struct {
		Total *uint64 `json:"total_usage"`
	} `json:"cpu_usage"`
	System uint64 `json:"system_cpu_usage"`
}

func containerStats(b []byte) (obj, bool) {
	var typed struct {
		CPU *struct {
			Usage *struct {
				TotalUsage        *uint64  `json:"total_usage"`
				PercpuUsage       []uint64 `json:"percpu_usage"`
				UsageInKernelmode uint64   `json:"usage_in_kernelmode"`
				UsageInUsermode   uint64   `json:"usage_in_usermode"`
			} `json:"cpu_usage"`
			SystemCPUUsage uint64 `json:"system_cpu_usage"`
			OnlineCPUs     uint64 `json:"online_cpus"`
			ThrottlingData *struct {
				Periods          uint64 `json:"periods"`
				ThrottledPeriods uint64 `json:"throttled_periods"`
				ThrottledTime    uint64 `json:"throttled_time"`
			} `json:"throttling_data"`
		} `json:"cpu_stats"`
		Memory *struct {
			Usage    *uint64           `json:"usage"`
			MaxUsage uint64            `json:"max_usage"`
			Limit    uint64            `json:"limit"`
			Stats    map[string]uint64 `json:"stats"`
		} `json:"memory_stats"`
		Networks map[string]*struct {
			RxBytes   *uint64 `json:"rx_bytes"`
			RxPackets uint64  `json:"rx_packets"`
			RxErrors  uint64  `json:"rx_errors"`
			RxDropped uint64  `json:"rx_dropped"`
			TxBytes   *uint64 `json:"tx_bytes"`
			TxPackets uint64  `json:"tx_packets"`
			TxErrors  uint64  `json:"tx_errors"`
			TxDropped uint64  `json:"tx_dropped"`
		} `json:"networks"`
		BlockIO *struct {
			IOServiceBytesRecursive []blkioEntry `json:"io_service_bytes_recursive"`
			IOServicedRecursive     []blkioEntry `json:"io_serviced_recursive"`
			IOQueueRecursive        []blkioEntry `json:"io_queue_recursive"`
			IOServiceTimeRecursive  []blkioEntry `json:"io_service_time_recursive"`
			IOWaitTimeRecursive     []blkioEntry `json:"io_wait_time_recursive"`
			IOMergedRecursive       []blkioEntry `json:"io_merged_recursive"`
			IOTimeRecursive         []blkioEntry `json:"io_time_recursive"`
			SectorsRecursive        []blkioEntry `json:"sectors_recursive"`
		} `json:"blkio_stats"`
		Pids *struct {
			Current *uint64 `json:"current"`
		} `json:"pids_stats"`
	}
	var raw struct {
		Previous json.RawMessage `json:"precpu_stats"`
		CPU      json.RawMessage `json:"cpu_stats"`
		Memory   json.RawMessage `json:"memory_stats"`
		Networks json.RawMessage `json:"networks"`
		BlockIO  json.RawMessage `json:"blkio_stats"`
		Pids     json.RawMessage `json:"pids_stats"`
	}
	if json.Unmarshal(b, &typed) != nil || json.Unmarshal(b, &raw) != nil || typed.CPU == nil || typed.CPU.Usage == nil || typed.CPU.Usage.TotalUsage == nil {
		return nil, false
	}
	for _, network := range typed.Networks {
		if network == nil || network.RxBytes == nil || network.TxBytes == nil {
			return nil, false
		}
	}
	if typed.BlockIO != nil {
		for _, entries := range [][]blkioEntry{typed.BlockIO.IOServiceBytesRecursive, typed.BlockIO.IOServicedRecursive, typed.BlockIO.IOQueueRecursive, typed.BlockIO.IOServiceTimeRecursive, typed.BlockIO.IOWaitTimeRecursive, typed.BlockIO.IOMergedRecursive, typed.BlockIO.IOTimeRecursive, typed.BlockIO.SectorsRecursive} {
			for _, entry := range entries {
				if entry.Op == "" || entry.Value == nil {
					return nil, false
				}
			}
		}
	}
	out := obj{"cpu": raw.CPU, "memory": raw.Memory, "networks": raw.Networks, "blockIO": raw.BlockIO, "pids": raw.Pids, "memoryAvailable": typed.Memory != nil && typed.Memory.Usage != nil, "pidsAvailable": typed.Pids != nil && typed.Pids.Current != nil}
	var prev previousCPU
	cur := typed.CPU
	if json.Unmarshal(raw.Previous, &prev) == nil && prev.Usage.Total != nil && prev.System > 0 && cur.SystemCPUUsage > prev.System && *cur.Usage.TotalUsage >= *prev.Usage.Total {
		cores := cur.OnlineCPUs
		if cores == 0 {
			cores = uint64(len(cur.Usage.PercpuUsage))
		}
		if cores > 0 {
			out["cpuPercent"] = 100 * float64(cores) * float64(*cur.Usage.TotalUsage-*prev.Usage.Total) / float64(cur.SystemCPUUsage-prev.System)
		}
	}
	return out, true
}
func (m *module) fleet(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	id := r.PathValue("id")
	if id != "" && !safeName.MatchString(id) && len(id) != 64 {
		w.WriteHeader(404)
		return
	}
	if strings.Contains(path, "/jobs/") {
		if !safeName.MatchString(id) {
			w.WriteHeader(404)
			return
		}
		if r.Method == "POST" {
			if strings.HasPrefix(id, "backup-") {
				if value, ok := m.backupJobs.Load(id); ok && value.(*backupTask).stop.CompareAndSwap(0, 1) {
					w.WriteHeader(202)
				} else {
					fail(w, 409, "Tahap ini tidak dapat dibatalkan.")
				}
				return
			}
			m.lock.Lock()
			defer m.lock.Unlock()
			if stop := m.cancel[id]; stop != nil {
				stop()
				w.WriteHeader(202)
			} else {
				fail(w, 409, "Tahap ini tidak dapat dibatalkan.")
			}
			return
		}
		file := m.dir + "/job-" + id
		if !regular(file) {
			w.WriteHeader(404)
			return
		}
		m.stream(w, r, "job", func() (any, bool) { var x obj; readJSON(file, &x); return x, x["state"] != "running" })
		return
	}
	if strings.HasSuffix(path, "/update") && strings.Contains(path, "/installations/") {
		m.updateLayar(w, r)
		return
	}
	if strings.Contains(path, "/installations") {
		m.installations(w, r)
		return
	}
	rows, e := m.containers(r.Context())
	if e != nil {
		engineUnavailable(w)
		return
	}
	allowed := false
	for _, x := range rows {
		if x["id"] == id && x["managed"] == true {
			allowed = true
		}
	}
	if !allowed {
		fail(w, 403, "Container bukan milik panel.")
		return
	}
	if strings.HasSuffix(path, "/terminal/ws") {
		if r.Header.Get("Origin") != requestOrigin(r) || os.Getenv("HL_CONTAINER_SHELL") != "1" || !m.fresh(r) {
			w.WriteHeader(403)
			return
		}
		cmd := exec.Command("docker", "--host", "unix://"+socket(), "exec", "-it", "--user", "65534:65534", id, "/bin/sh")
		cmd.Env = []string{"PATH=/usr/bin:/bin", "TERM=xterm-256color"}
		m.bridgeAs(w, r, cmd, 65534)
		return
	}
	if strings.HasSuffix(path, "/stats") {
		b, e := m.engine(r.Context(), "GET", "/containers/"+id+"/stats?stream=false")
		if e != nil {
			switch engineStatus(e) {
			case 404:
				fail(w, 404, "Container tidak ditemukan.")
			case 409:
				fail(w, 409, "Container tidak berjalan.")
			case 0, 503:
				engineUnavailable(w)
			default:
				fail(w, 502, "Statistik tidak tersedia.")
			}
			return
		}
		stats, ok := containerStats(b)
		if !ok {
			fail(w, 502, "Statistik tidak tersedia.")
			return
		}
		send(w, stats)
		return
	}
	fetch := func() (any, bool) {
		b, e := m.engine(r.Context(), "GET", "/containers/"+id+"/logs?stdout=1&stderr=1&timestamps=1&tail=150")
		if e != nil {
			return obj{"error": "Docker Engine tidak tersedia. Periksa socket dan izin layanan."}, true
		}
		return obj{"text": string(b)}, false
	}
	if strings.HasSuffix(path, "/stream") {
		m.stream(w, r, "logs", fetch)
		return
	}
	result, bad := fetch()
	if bad {
		engineUnavailable(w)
		return
	}
	send(w, result)
}
func (m *module) owned(id string) bool { return m.identified(id) && !m.exchangePending(id) }
func (m *module) identified(id string) bool {
	if !safeName.MatchString(id) || id == "backup" || id == "database" || id == "Files" || !m.ready() {
		return false
	}
	var x struct {
		ID, Manifest string
		Inode        uint64
	}
	dir := m.appDir(id)
	if dbFolders[id] != "" && identity(m.home+"/database").Mnt_id != identity(m.home).Mnt_id {
		return false
	}
	s := identity(dir)
	return readJSON(m.dir+"/installed-"+id, &x) && x.ID == id && x.Inode == s.Ino && s.Mnt_id == identity(m.home).Mnt_id && x.Manifest != "" && x.Manifest == digest(dir+"/compose.yaml")
}
func (m *module) disableResume(id string) bool {
	var plan resumePlan
	if readJSON(m.dir+"/resume-"+id, &plan) {
		plan.Disabled = true
	} else {
		plan = resumePlan{Disabled: true}
	}
	return atomicWrite(m.dir+"/resume-"+id, plan) == nil
}

type removalJournal struct {
	Inode    uint64
	Manifest string
	Meta     string
	Phase    string
}

func (m *module) removalAllowed(id string) (resumePlan, removalJournal, bool) {
	var plan resumePlan
	var journal removalJournal
	if !safeName.MatchString(id) || id == "backup" || id == "database" || id == "Files" || !m.ready() || m.exchangePending(id) {
		return plan, journal, false
	}
	dir := m.appDir(id)
	meta := m.dir + "/installed-" + id
	if readJSON(m.dir+"/removing-"+id, &journal) {
		if !readJSON(m.dir+"/resume-"+id, &plan) || !plan.Disabled || journal.Manifest == "" || plan.Manifest != journal.Manifest || journal.Inode == 0 {
			return plan, journal, false
		}
		if regular(meta) && digest(meta) != journal.Meta {
			return plan, journal, false
		}
		if _, e := os.Lstat(dir); os.IsNotExist(e) {
			return plan, journal, journal.Phase == "containers-gone"
		} else if e != nil || identity(dir).Ino != journal.Inode || identity(dir).Mnt_id != identity(m.home).Mnt_id || !m.cleanTree(dir) {
			return plan, journal, false
		}
		return plan, journal, journal.Phase == "down" || journal.Phase == "containers-gone"
	}
	if m.owned(id) {
		readJSON(m.dir+"/resume-"+id, &plan)
		return plan, journal, true
	}
	if _, e := os.Lstat(dir); os.IsNotExist(e) {
		var x struct{ ID, Manifest string }
		if readJSON(meta, &x) && x.ID == id && x.Manifest != "" && readJSON(m.dir+"/resume-"+id, &plan) && plan.Disabled && plan.Manifest == x.Manifest {
			journal = removalJournal{Manifest: x.Manifest, Meta: digest(meta), Phase: "containers-gone"}
			return plan, journal, true
		}
		return plan, journal, false
	}
	if regular(meta) || !readJSON(m.dir+"/resume-"+id, &plan) || plan.Manifest == "" || plan.Manifest != digest(dir+"/compose.yaml") || len(plan.Services) == 0 || len(plan.Order) != len(plan.Services) || identity(dir).Mnt_id != identity(m.home).Mnt_id || !m.cleanTree(dir) {
		return plan, journal, false
	}
	for name, service := range plan.Services {
		if !safeName.MatchString(name) || !dockerID.MatchString(service.ID) || !strings.HasPrefix(service.Source, dir+"/data/") || identity(service.Source).Ino != service.Inode || service.Inode == 0 || identity(service.Source).Mnt_id != identity(m.home).Mnt_id {
			return plan, journal, false
		}
	}
	return plan, journal, true
}
func removeIfPresent(path string) bool {
	e := os.Remove(path)
	return e == nil || os.IsNotExist(e)
}
func (m *module) finishRemoval(id, dir, meta string) bool {
	if _, e := os.Lstat(dir); e == nil {
		if _, _, ok := m.removalAllowed(id); !ok || !m.cleanTree(dir) || os.RemoveAll(dir) != nil {
			return false
		}
	} else if !os.IsNotExist(e) {
		return false
	}
	if !removeIfPresent(meta) {
		return false
	}
	return removeIfPresent(m.dir+"/resume-"+id) && removeIfPresent(meta+".limits.pending") && removeIfPresent(meta+".limits") && removeIfPresent(m.dir+"/removing-"+id)
}
func (m *module) cleanTree(dir string) bool {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() && identity(p).Mnt_id != identity(m.home).Mnt_id {
			return fs.ErrPermission
		}
		return nil
	}) == nil
}
func (m *module) installations(w http.ResponseWriter, r *http.Request) {
	m.lock.Lock()
	defer m.lock.Unlock()
	id := r.PathValue("id")
	if id == "" {
		items := []obj{}
		files, _ := os.ReadDir(m.dir)
		for _, f := range files {
			if strings.HasPrefix(f.Name(), "installed-") && !strings.Contains(f.Name(), ".") {
				n := strings.TrimPrefix(f.Name(), "installed-")
				items = append(items, obj{"id": n, "name": n, "verified": m.owned(n)})
			}
		}
		send(w, items)
		return
	}
	removal := strings.HasSuffix(r.URL.Path, "/removal-plan") || r.Method == "DELETE"
	mode := removalMode(r)
	if removal && mode == "" {
		fail(w, 422, "Pilih lepas dengan data tetap atau hapus permanen.")
		return
	}
	if removal && m.removeNativeApp(w, r, id, mode) {
		return
	}
	plan, journal, allowed := m.removalAllowed(id)
	if !m.owned(id) && !(removal && allowed) {
		fail(w, 409, "Identitas instalasi perlu diperiksa.")
		return
	}
	dir := m.appDir(id)
	meta := m.dir + "/installed-" + id
	var saved struct{ Icon, PrimaryService string }
	readJSON(meta, &saved)
	primary := saved.PrimaryService
	if primary == "" {
		primary = "app"
	}
	if strings.HasSuffix(r.URL.Path, "/resources") {
		var x struct {
			installLimits
			ContainerID string
		}
		if !body(r, &x) || !x.valid(capacity()) {
			fail(w, 409, "Periksa revisi dan kapasitas.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		rows, e := m.containers(ctx)
		if e == nil {
			for _, c := range rows {
				if c["project"] == "homelabs-"+id && c["managed"] == true && c["id"] == x.ContainerID {
					name, _ := c["service"].(string)
					var plan resumePlan
					state, ok := m.resources(ctx, id, meta, primary)
					if !ok || name == "" || !readJSON(m.dir+"/resume-"+id, &plan) || plan.Manifest != state.Manifest || plan.Services[name].ID != x.ContainerID || plan.Services[primary].ID == "" {
						fail(w, 409, "Periksa identitas layanan.")
						return
					}
					prior := state
					state.ServiceLimits = maps.Clone(state.ServiceLimits)
					state.set(name, primary, x.installLimits)
					if !state.fits(capacity()) {
						fail(w, 409, "Total batas layanan melampaui kapasitas.")
						return
					}
					if m.changeLimits(ctx, id, primary, name, x.ContainerID, meta, x.installLimits, prior, state) {
						send(w, x.installLimits)
						return
					}
				}
			}
		}
		fail(w, 502, "Batas belum diterapkan.")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/"+id) && r.Method == "GET" {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		state, ok := m.resources(ctx, id, meta, primary)
		if !ok {
			fail(w, 409, "Batas layanan belum dapat diverifikasi.")
			return
		}
		send(w, obj{"name": id, "folder": dir, "limits": state.Limits, "icon": saved.Icon, "primaryService": saved.PrimaryService, "serviceLimits": state.ServiceLimits})
		return
	}
	version := digest(meta)
	if version == "" {
		version = plan.Manifest
	}
	blocked := m.usesInstallation(id) || socket() == ""
	if _, e := os.Lstat(dir); e == nil && !m.cleanTree(dir) {
		blocked = true
	}
	if !m.confirmExtra(w, r, id, version+"|"+mode, blocked, m.removalPlanExtra(id, dir, mode)) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	plan, journal, allowed = m.removalAllowed(id)
	if !allowed {
		fail(w, 409, "Identitas instalasi perlu diperiksa.")
		return
	}
	if journal.Phase == "" {
		journal = removalJournal{Inode: identity(dir).Ino, Manifest: plan.Manifest, Meta: digest(meta), Phase: "down"}
		if journal.Manifest == "" {
			journal.Manifest = digest(dir + "/compose.yaml")
		}
		if journal.Inode == 0 || journal.Manifest == "" || atomicWrite(m.dir+"/removing-"+id, journal) != nil {
			fail(w, 409, "Pelepasan belum selesai.")
			return
		}
	}
	if !m.disableResume(id) {
		fail(w, 409, "Pelepasan belum selesai.")
		return
	}
	rows, e := m.containers(ctx)
	if e != nil {
		engineUnavailable(w)
		return
	}
	known := map[string]bool{}
	for _, service := range plan.Services {
		known[service.ID] = true
	}
	remaining := 0
	for _, c := range rows {
		if c["project"] == "homelabs-"+id {
			remaining++
			if len(known) > 0 && !known[c["id"].(string)] {
				fail(w, 409, "Container proyek tidak cocok dengan catatan instalasi.")
				return
			}
		}
	}
	if journal.Phase == "containers-gone" && remaining > 0 {
		w.WriteHeader(409)
		return
	}
	if journal.Phase != "containers-gone" && remaining > 0 {
		if !regular(dir+"/compose.yaml") || compose(ctx, dir, id, "down") != nil {
			fail(w, 409, "Pelepasan belum selesai.")
			return
		}
		rows, e = m.containers(ctx)
		if e != nil {
			engineUnavailable(w)
			return
		}
		for _, c := range rows {
			if c["project"] == "homelabs-"+id {
				w.WriteHeader(409)
				return
			}
		}
	}
	if journal.Phase != "containers-gone" {
		journal.Phase = "containers-gone"
		if atomicWrite(m.dir+"/removing-"+id, journal) != nil {
			fail(w, 409, "Pembersihan belum selesai.")
			return
		}
	}
	firewall := m.installedFirewallRecord(id)
	kept := ""
	if mode == "keep-data" {
		var ok bool
		if _, e := os.Lstat(dir); e == nil {
			kept, ok = m.finishKeepData(id, dir, meta)
		} else {
			ok = removeIfPresent(meta) && removeIfPresent(m.dir+"/resume-"+id) && removeIfPresent(m.dir+"/removing-"+id)
		}
		if !ok {
			fail(w, 409, "Pelepasan belum selesai.")
			return
		}
	} else if !m.finishRemoval(id, dir, meta) {
		fail(w, 409, "Pembersihan belum selesai.")
		return
	}
	if closed := m.closeDeployFirewall(ctx, id, firewall); strings.Contains(closed, "belum bisa ditutup") {
		m.record(closed, id)
	}
	if mode == "keep-data" {
		m.record("Aplikasi dilepas, data tetap di "+kept, id)
	} else {
		m.record("Aplikasi dihapus permanen", id)
	}
	m.checkSoon()
	if mode == "keep-data" {
		send(w, obj{"ok": true, "mode": mode, "keptData": kept})
		return
	}
	w.WriteHeader(204)
}
