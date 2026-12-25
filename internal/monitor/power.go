package monitor

import (
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var sysRoot = "/sys"
var procRoot = "/proc"

var cpuTModel = regexp.MustCompile(`\b[0-9]{4,5}T\b`)

type powerCounter struct {
	name, path string
	last, max  uint64
	seen       bool
}
type powerInput struct {
	name, path, statusPath string
}
type powerMeter struct {
	kind     string
	counters []*powerCounter
	inputs   []powerInput
	at       time.Time
	last     float64
	parts    Object
	ready    bool
}

func raplCounters() (string, []*powerCounter) {
	dirs, _ := filepath.Glob(sysRoot + "/class/powercap/intel-rapl:*")
	sort.Strings(dirs)
	var psys, packages, dram []*powerCounter
	for _, dir := range dirs {
		name := read(dir + "/name")
		counter := &powerCounter{name: name, path: dir + "/energy_uj"}
		counter.max, _ = strconv.ParseUint(read(dir+"/max_energy_range_uj"), 10, 64)
		switch {
		case name == "psys":
			psys = append(psys, counter)
		case strings.HasPrefix(name, "package"):
			packages = append(packages, counter)
		case name == "dram":
			dram = append(dram, counter)
		}
	}
	if len(psys) > 0 {
		return "platform", psys
	}
	if len(packages) > 0 && len(dram) > 0 {
		return "cpu+dram", append(packages, dram...)
	}
	if len(packages) > 0 {
		return "cpu", packages
	}
	return "", nil
}

func amdCounters() []*powerCounter {
	dirs, _ := filepath.Glob(sysRoot + "/class/hwmon/hwmon*")
	sort.Strings(dirs)
	var counters []*powerCounter
	for _, dir := range dirs {
		if read(dir+"/name") != "amd_energy" {
			continue
		}
		labels, _ := filepath.Glob(dir + "/energy*_label")
		sort.Strings(labels)
		for _, label := range labels {
			if strings.HasPrefix(read(label), "Esocket") {
				counters = append(counters, &powerCounter{name: read(label), path: strings.TrimSuffix(label, "_label") + "_input"})
			}
		}
	}
	return counters
}

func hwmonInputs() []powerInput {
	dirs, _ := filepath.Glob(sysRoot + "/class/hwmon/hwmon*")
	sort.Strings(dirs)
	var inputs []powerInput
	for _, dir := range dirs {
		device := read(dir + "/name")
		if device == "amd_energy" {
			continue
		}
		files, _ := filepath.Glob(dir + "/power*_input")
		sort.Strings(files)
		for _, file := range files {
			label := read(strings.TrimSuffix(file, "_input") + "_label")
			if label == "" {
				label = device
			}
			inputs = append(inputs, powerInput{name: label, path: file})
		}
	}
	return inputs
}

func batteryInputs() []powerInput {
	dirs, _ := filepath.Glob(sysRoot + "/class/power_supply/*")
	sort.Strings(dirs)
	var inputs []powerInput
	for _, dir := range dirs {
		if read(dir+"/type") == "Battery" && read(dir+"/power_now") != "" {
			inputs = append(inputs, powerInput{name: "baterai", path: dir + "/power_now", statusPath: dir + "/status"})
		}
	}
	return inputs
}

func discoverPower() *powerMeter {
	if kind, counters := raplCounters(); len(counters) > 0 {
		return &powerMeter{kind: kind, counters: counters}
	}
	if counters := amdCounters(); len(counters) > 0 {
		return &powerMeter{kind: "cpu", counters: counters}
	}
	if inputs := hwmonInputs(); len(inputs) > 0 {
		return &powerMeter{kind: "sensor", inputs: inputs}
	}
	if inputs := batteryInputs(); len(inputs) > 0 {
		return &powerMeter{kind: "battery", inputs: inputs}
	}
	return nil
}

func (s *sampler) power(now time.Time) (any, string, Object) {
	if s.meter == nil {
		if now.Before(s.meterRetry) {
			return nil, "", nil
		}
		s.meter = discoverPower()
		s.meterRetry = now.Add(30 * time.Second)
		if s.meter == nil {
			return nil, "", nil
		}
	}
	meter := s.meter
	parts := Object{}
	total := 0.0
	if len(meter.inputs) > 0 {
		for _, input := range meter.inputs {
			if input.statusPath != "" && read(input.statusPath) != "Discharging" {
				continue
			}
			micro, e := strconv.ParseFloat(read(input.path), 64)
			if e != nil || micro < 0 {
				continue
			}
			watts := micro / 1e6
			parts[input.name] = watts
			total += watts
		}
		if len(parts) == 0 || total > 100000 {
			if meter.ready {
				return meter.last, meter.kind, meter.parts
			}
			return nil, meter.kind, nil
		}
		meter.last, meter.parts, meter.ready = total, parts, true
		return total, meter.kind, parts
	}
	ready := !meter.at.IsZero() && now.After(meter.at)
	dt := now.Sub(meter.at).Seconds()
	for _, counter := range meter.counters {
		cur, e := strconv.ParseUint(read(counter.path), 10, 64)
		if e != nil {
			ready = false
			continue
		}
		if ready && counter.seen {
			var delta uint64
			switch {
			case cur >= counter.last:
				delta = cur - counter.last
			case counter.max > counter.last:
				delta = cur + (counter.max - counter.last)
			default:
				ready = false
			}
			if ready {
				watts := float64(delta) / 1e6 / dt
				parts[counter.name] = watts
				total += watts
			}
		}
		counter.last, counter.seen = cur, true
	}
	meter.at = now
	if !ready || len(parts) != len(meter.counters) || total < 0 || total > 100000 {
		if meter.ready {
			return meter.last, meter.kind, meter.parts
		}
		return nil, meter.kind, nil
	}
	meter.last, meter.parts, meter.ready = total, parts, true
	return total, meter.kind, parts
}

func powerPreset() (float64, float64) {
	product := strings.ToLower(read(sysRoot+"/class/dmi/id/product_name") + " " + read(sysRoot+"/class/dmi/id/product_family") + " " + read(sysRoot+"/class/dmi/id/sys_vendor"))
	chassis := read(sysRoot + "/class/dmi/id/chassis_type")
	cpu := read(procRoot + "/cpuinfo")
	if (strings.Contains(product, "optiplex") && strings.Contains(product, "micro")) || chassis == "35" || cpuTModel.MatchString(cpu) {
		return 5, 0.87
	}
	return 15, 0.80
}

func wallEstimate(kind string, measured float64) (float64, float64, float64, bool) {
	base, efficiency := powerPreset()
	switch kind {
	case "platform":
		return measured / efficiency, 0, efficiency, true
	case "cpu+dram", "cpu", "sensor":
		return (measured + base) / efficiency, base, efficiency, true
	}
	return 0, 0, 0, false
}
