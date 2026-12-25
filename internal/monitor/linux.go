package monitor

import (
	"context"
	"fmt"
	"golang.org/x/sys/unix"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Object = map[string]any
type Cache struct {
	Done    <-chan struct{}
	mu      sync.Mutex
	seq     uint64
	values  Object
	changed chan struct{}
}

func (c *Cache) publish(group string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if value == nil {
		return
	}
	if c.values == nil {
		c.values = Object{}
	}
	if next, ok := value.(Object); ok {
		if prev, ok := c.values[group].(Object); ok {
			for k, v := range prev {
				if next[k] == nil && v != nil {
					next[k] = v
				}
			}
		}
	}
	c.seq++
	c.values[group] = value
	if c.changed != nil {
		close(c.changed)
	}
	c.changed = make(chan struct{})
}
func (c *Cache) Read() (Object, <-chan struct{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.changed == nil {
		c.changed = make(chan struct{})
	}
	data := Object{"seq": c.seq, "deploy": nil}
	for k, v := range c.values {
		if metrics, ok := v.(Object); k == "metrics" && ok {
			for name, x := range metrics {
				data[name] = x
			}
		} else {
			data[k] = v
		}
	}
	return data, c.changed
}
func read(file string) string { b, _ := os.ReadFile(file); return strings.TrimSpace(string(b)) }

type cpu struct{ total, idle uint64 }

func cpuSample() cpu {
	var u, n, s, i, w, q, h, t uint64
	if _, e := fmt.Sscanf(read("/proc/stat"), "cpu %d %d %d %d %d %d %d %d", &u, &n, &s, &i, &w, &q, &h, &t); e != nil {
		return cpu{}
	}
	return cpu{u + n + s + i + w + q + h + t, i + w}
}
func memory() any {
	var total, free uint64
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		fmt.Sscanf(l, "MemTotal: %d", &total)
		fmt.Sscanf(l, "MemAvailable: %d", &free)
	}
	if total == 0 || free == 0 || free > total {
		return nil
	}
	return Object{"usedBytes": (total - free) * 1024, "totalBytes": total * 1024}
}
func temp() any {
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, z := range zones {
		name := strings.ToLower(read(z + "/type"))
		if !strings.Contains(name, "cpu") && !strings.Contains(name, "soc") && !strings.Contains(name, "pkg_temp") {
			continue
		}
		if n, e := strconv.Atoi(read(z + "/temp")); e == nil && n >= -40000 && n <= 150000 {
			return Object{"celsius": float64(n) / 1000}
		}
	}
	return nil
}

type counters struct {
	rx, tx uint64
	when   time.Time
}
type sampler struct {
	last      cpu
	prev      map[string]counters
	sensor    any
	next      time.Time
	rows      []Object
	netRow    any
	energy    uint64
	energyAt  time.Time
	energyMax uint64
}

func (s *sampler) power(now time.Time) any {
	cur, e := strconv.ParseUint(read("/sys/class/powercap/intel-rapl:0/energy_uj"), 10, 64)
	if e != nil {
		return nil
	}
	if s.energyMax == 0 {
		s.energyMax, _ = strconv.ParseUint(read("/sys/class/powercap/intel-rapl:0/max_energy_range_uj"), 10, 64)
	}
	if s.energyAt.IsZero() || !now.After(s.energyAt) {
		s.energy, s.energyAt = cur, now
		return nil
	}
	dt := now.Sub(s.energyAt).Seconds()
	var delta uint64
	if cur >= s.energy {
		delta = cur - s.energy
	} else if s.energyMax > s.energy {
		delta = cur + (s.energyMax - s.energy)
	} else {
		s.energy, s.energyAt = cur, now
		return nil
	}
	s.energy, s.energyAt = cur, now
	watts := float64(delta) / 1e6 / dt
	if watts < 0 || watts > 100000 {
		return nil
	}
	return watts
}

func (s *sampler) keepNetwork(rows []Object, next map[string]counters, first any) ([]Object, any) {
	if len(rows) == 0 && len(s.rows) > 0 {
		return s.rows, s.netRow
	}
	s.rows, s.netRow, s.prev = rows, first, next
	return rows, first
}

func (s *sampler) metrics() Object {
	now := time.Now()
	m := Object{"at": now.Unix(), "memory": memory(), "cpu": nil, "uptimeSec": nil, "network": nil}
	if now.After(s.next) {
		s.sensor = temp()
		s.next = now.Add(3 * time.Second)
	}
	m["temperature"] = s.sensor
	m["powerW"] = s.power(now)
	var uptime float64
	if _, e := fmt.Sscan(read("/proc/uptime"), &uptime); e == nil {
		m["uptimeSec"] = int64(uptime)
	}
	cur := cpuSample()
	if s.last.total > 0 && cur.total > s.last.total {
		dt, di := cur.total-s.last.total, cur.idle-s.last.idle
		if di <= dt {
			m["cpu"] = Object{"percent": 100 * float64(dt-di) / float64(dt)}
		}
	}
	if cur.total > 0 {
		s.last = cur
	}
	next := map[string]counters{}
	rows := []Object{}
	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		id := iface.Name
		dir := "/sys/class/net/" + id + "/statistics/"
		rx, e := strconv.ParseUint(read(dir+"rx_bytes"), 10, 64)
		tx, f := strconv.ParseUint(read(dir+"tx_bytes"), 10, 64)
		if e != nil || f != nil {
			continue
		}
		state := "down"
		if iface.Flags&net.FlagRunning != 0 {
			state = "up"
		}
		row := Object{"id": id, "name": id, "state": state, "bytesRecv": rx, "bytesSent": tx, "time": float64(now.UnixMilli()) / 1000}
		if old, ok := s.prev[id]; ok && rx >= old.rx && tx >= old.tx && now.After(old.when) {
			dt := now.Sub(old.when).Seconds()
			row["rxBps"] = float64(rx-old.rx) / dt
			row["txBps"] = float64(tx-old.tx) / dt
		}
		next[id] = counters{rx, tx, now}
		rows = append(rows, row)
		if m["network"] == nil {
			m["network"] = row
		}
	}
	rows, m["network"] = s.keepNetwork(rows, next, m["network"])
	m["interfaces"] = rows
	return m
}
func volume(home string) any {
	var st unix.Statfs_t
	var info unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, home, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BASIC_STATS|unix.STATX_MNT_ID, &info) != nil || info.Mode&unix.S_IFMT != unix.S_IFDIR || unix.Statfs(home, &st) != nil || st.Blocks == 0 || st.Bsize == 0 {
		return nil
	}
	unit := uint64(st.Bsize)
	used, available := uint64(0), st.Bavail
	if st.Bfree < st.Blocks {
		used = st.Blocks - st.Bfree
	}
	if available > st.Blocks {
		available = st.Blocks
	}
	var dev any
	if found := drives(); found != nil {
		dev = found
	}
	return Object{"drives": dev, "volumes": []Object{{"id": "home", "name": "HOME", "mountId": info.Mnt_id, "usedBytes": used * unit, "totalBytes": st.Blocks * unit, "availableBytes": available * unit}}}
}
func Start(ctx context.Context, home string) *Cache {
	s := sampler{}
	c := &Cache{Done: ctx.Done(), values: Object{"metrics": s.metrics(), "storage": nil}, changed: make(chan struct{})}
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				c.publish("metrics", s.metrics())
			}
		}
	}()
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			snapshot := volume(home)
			if snapshot == nil {
				if dev := drives(); dev != nil {
					snapshot = Object{"drives": dev, "volumes": nil}
				}
			}
			c.publish("storage", snapshot)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	return c
}
