package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type block struct {
	Name, Model, Type, Tran, Fstype, Mountpoint, Serial string
	Mountpoints                                         []string
	Rota                                                any
	Size                                                uint64
	Children                                            []block
}

type cappedWriter struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	if room := w.limit - w.buf.Len(); room < len(p) {
		w.overflow = true
		if room > 0 {
			w.buf.Write(p[:room])
		}
		return len(p), nil
	}
	return w.buf.Write(p)
}

func drives() []Object {
	for _, column := range []string{"MOUNTPOINTS", "MOUNTPOINT"} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		out := &cappedWriter{limit: 8 << 20}
		problem := &cappedWriter{limit: 4096}
		cmd := exec.CommandContext(ctx, "lsblk", "-J", "-b", "-o", "NAME,TYPE,TRAN,SIZE,MODEL,SERIAL,ROTA,FSTYPE,"+column)
		cmd.Stdout = out
		cmd.Stderr = problem
		err := cmd.Run()
		cancel()
		if err == nil && !out.overflow {
			rows := parseDrives(out.buf.Bytes())
			temps := driveTemps()
			for _, row := range rows {
				if name, ok := row["name"].(string); ok {
					if temp, ok := temps[name]; ok {
						row["temperature"] = temp
					}
				}
			}
			attachSmart(rows)
			return rows
		}
		if out.overflow || column == "MOUNTPOINT" || !strings.Contains(problem.buf.String(), "MOUNTPOINTS") {
			return nil
		}
	}
	return nil
}

var hwmonDir = "/sys/class/hwmon"
var blockDir = "/sys/class/block"

func hwmonDisk(hwmon string) string {
	dev, e := filepath.EvalSymlinks(hwmon + "/device")
	if e != nil {
		return ""
	}
	parts := strings.Split(dev, "/")
	for i, part := range parts {
		if part == "block" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	if blocks, _ := filepath.Glob(blockDir + "/*"); blocks != nil {
		for _, block := range blocks {
			target, e := filepath.EvalSymlinks(block + "/device")
			if e == nil && (target == dev || strings.HasPrefix(dev, target+"/")) {
				return filepath.Base(block)
			}
		}
	}
	if base := filepath.Base(dev); strings.HasPrefix(base, "nvme") {
		if _, e := os.Stat(blockDir + "/" + base + "n1"); e == nil {
			return base + "n1"
		}
	}
	return ""
}
func driveTemps() map[string]float64 {
	temps := map[string]float64{}
	entries, _ := filepath.Glob(hwmonDir + "/hwmon*")
	for _, entry := range entries {
		name := read(entry + "/name")
		if name != "drivetemp" && name != "nvme" {
			continue
		}
		disk := hwmonDisk(entry)
		if disk == "" {
			continue
		}
		best, found := 0.0, false
		sensors, _ := filepath.Glob(entry + "/temp*_input")
		for _, file := range sensors {
			n, e := strconv.Atoi(read(file))
			if e != nil || n < -40000 || n > 150000 {
				continue
			}
			if value := float64(n) / 1000; !found || value > best {
				best, found = value, true
			}
		}
		if found {
			temps[disk] = best
		}
	}
	return temps
}
func smartHealth(out string) (bool, bool) {
	if strings.Contains(out, "SMART overall-health self-assessment test result: PASSED") || strings.Contains(out, "SMART Health Status: OK") {
		return true, true
	}
	if strings.Contains(out, "overall-health") && strings.Contains(out, "FAILED") {
		return false, true
	}
	if strings.Contains(out, "SMART Health Status: FAILED") {
		return false, true
	}
	return false, false
}
func smartTemp(out string) (float64, bool) {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 10 && fields[0] == "194" {
			if value, e := strconv.ParseFloat(fields[9], 64); e == nil {
				return value, true
			}
			for i := len(fields) - 1; i >= 0; i-- {
				if value, e := strconv.ParseFloat(fields[i], 64); e == nil {
					return value, true
				}
			}
		}
		if strings.HasPrefix(line, "Temperature:") && len(fields) >= 2 {
			if value, e := strconv.ParseFloat(fields[1], 64); e == nil {
				return value, true
			}
		}
	}
	return 0, false
}

type smartEntry struct {
	health    bool
	hasHealth bool
	temp      float64
	hasTemp   bool
	at        time.Time
}

var smartCacheMu sync.Mutex
var smartCache = map[string]smartEntry{}
var smartBusy = map[string]bool{}

func smartOutput(tool, name, typ string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	args := []string{"-H", "-A"}
	if typ != "" {
		args = append(args, "-d", typ)
	}
	args = append(args, "/dev/"+name)
	out := &cappedWriter{limit: 1 << 20}
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Stdout = out
	_ = cmd.Run()
	return out.buf.String()
}
func probeSmart(tool, name, tran string) smartEntry {
	types := []string{""}
	if tran == "USB" {
		types = []string{"sat"}
	} else {
		types = []string{"", "sat"}
	}
	var health bool
	var hasHealth bool
	var temp float64
	var hasTemp bool
	for _, typ := range types {
		out := smartOutput(tool, name, typ)
		health, hasHealth = smartHealth(out)
		temp, hasTemp = smartTemp(out)
		if hasHealth || hasTemp {
			break
		}
	}
	return smartEntry{health: health, hasHealth: hasHealth, temp: temp, hasTemp: hasTemp, at: time.Now()}
}
func attachSmart(rows []Object) {
	tool, e := exec.LookPath("smartctl")
	if e != nil {
		return
	}
	for _, row := range rows {
		name, ok := row["name"].(string)
		if !ok || name == "" {
			continue
		}
		smartCacheMu.Lock()
		entry, cached := smartCache[name]
		if smartBusy[name] {
			smartCacheMu.Unlock()
			continue
		}
		smartCacheMu.Unlock()
		if cached && time.Since(entry.at) < 5*time.Minute {
			if entry.hasHealth {
				row["health"] = entry.health
			}
			if entry.hasTemp {
				if _, exists := row["temperature"]; !exists {
					row["temperature"] = entry.temp
				}
			}
			continue
		}
		tran, _ := row["type"].(string)
		smartCacheMu.Lock()
		if smartBusy[name] {
			smartCacheMu.Unlock()
			continue
		}
		smartBusy[name] = true
		smartCacheMu.Unlock()
		go func(name, tran string) {
			defer func() {
				smartCacheMu.Lock()
				delete(smartBusy, name)
				smartCacheMu.Unlock()
			}()
			probed := probeSmart(tool, name, tran)
			smartCacheMu.Lock()
			smartCache[name] = probed
			smartCacheMu.Unlock()
		}(name, tran)
	}
}
func parseDrives(b []byte) []Object {
	var tree struct{ Blockdevices []block }
	if json.Unmarshal(b, &tree) != nil {
		return nil
	}
	rows := []Object{}
	for _, d := range tree.Blockdevices {
		if d.Type != "disk" || d.Size == 0 || strings.HasPrefix(d.Name, "zram") {
			continue
		}
		kind := strings.ToUpper(d.Tran)
		if kind == "" {
			kind = "Disk"
		}
		parts := []Object{}
		seen := map[string]bool{}
		pending := []block{d}
		for i := 0; i < len(pending); i++ {
			x := pending[i]
			pending = append(pending, x.Children...)
			paths := x.Mountpoints
			if len(paths) == 0 && x.Mountpoint != "" {
				paths = []string{x.Mountpoint}
			}
			for _, path := range paths {
				if path == "" || path == "[SWAP]" || seen[path] {
					continue
				}
				seen[path] = true
				parts = append(parts, Object{"device": x.Name, "path": path, "fs": x.Fstype, "name": x.Name})
			}
		}
		medium := ""
		switch d.Rota {
		case true, "1", float64(1):
			medium = "HDD"
		case false, "0", float64(0):
			if kind == "SATA" || kind == "NVME" || strings.HasPrefix(d.Name, "nvme") {
				medium = "SSD"
			} else {
				medium = "Nonrotasi"
			}
		}
		rows = append(rows, Object{"name": d.Name, "serial": strings.TrimSpace(d.Serial), "medium": medium, "type": kind, "size": d.Size, "model": d.Model, "volumes": []Object{}, "partitions": parts, "hardware": true})
	}
	return rows
}
