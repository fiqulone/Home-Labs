package main

import (
	"os"
	"strconv"
	"strings"
	"syscall"
)

type SystemStats struct {
	CPU       float64 `json:"cpu"`
	MemUsed   int64   `json:"memUsed"`
	MemTotal  int64   `json:"memTotal"`
	DiskUsed  int64   `json:"diskUsed"`
	DiskTotal int64   `json:"diskTotal"`
	Uptime    int64   `json:"uptime"`
}

type sysReader struct{ idle, total float64 }

func (r *sysReader) read() SystemStats {
	var s SystemStats
	if b, err := os.ReadFile("/proc/stat"); err == nil {
		line, _, _ := strings.Cut(string(b), "\n")
		var idle, total float64
		for i, f := range strings.Fields(line) {
			if i == 0 || i > 8 {
				continue
			}
			v, _ := strconv.ParseFloat(f, 64)
			total += v
			if i == 4 || i == 5 {
				idle += v
			}
		}
		if r.total > 0 && total > r.total {
			s.CPU = 100 * (1 - (idle-r.idle)/(total-r.total))
		}
		r.idle, r.total = idle, total
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		var avail int64
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			v, _ := strconv.ParseInt(f[1], 10, 64)
			switch f[0] {
			case "MemTotal:":
				s.MemTotal = v * 1024
			case "MemAvailable:":
				avail = v * 1024
			}
		}
		s.MemUsed = s.MemTotal - avail
	}
	var d syscall.Statfs_t
	if syscall.Statfs("/", &d) == nil {
		s.DiskTotal = int64(d.Blocks) * int64(d.Bsize)
		s.DiskUsed = s.DiskTotal - int64(d.Bfree)*int64(d.Bsize)
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			v, _ := strconv.ParseFloat(f[0], 64)
			s.Uptime = int64(v)
		}
	}
	return s
}
