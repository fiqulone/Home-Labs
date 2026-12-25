package monitor

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fakeSys(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, []byte(content), 0600) != nil {
			t.Fatal(name)
		}
	}
	old, oldProc := sysRoot, procRoot
	sysRoot, procRoot = root, filepath.Join(root, "proc")
	t.Cleanup(func() { sysRoot, procRoot = old, oldProc })
	return root
}

func TestPowerTotal113(t *testing.T) {
	root := fakeSys(t, map[string]string{
		"class/powercap/intel-rapl:0/name":                  "package-0",
		"class/powercap/intel-rapl:0/energy_uj":             "1000000",
		"class/powercap/intel-rapl:0/max_energy_range_uj":   "100000000",
		"class/powercap/intel-rapl:0:0/name":                "core",
		"class/powercap/intel-rapl:0:0/energy_uj":           "500000",
		"class/powercap/intel-rapl:0:1/name":                "dram",
		"class/powercap/intel-rapl:0:1/energy_uj":           "2000000",
		"class/powercap/intel-rapl:0:1/max_energy_range_uj": "100000000",
	})
	s := sampler{}
	now := time.Now()
	if got, kind, _ := s.power(now); got != nil || kind != "cpu+dram" {
		t.Fatal("sampel pertama", got, kind)
	}
	os.WriteFile(root+"/class/powercap/intel-rapl:0/energy_uj", []byte("11000000"), 0600)
	os.WriteFile(root+"/class/powercap/intel-rapl:0:0/energy_uj", []byte("9500000"), 0600)
	os.WriteFile(root+"/class/powercap/intel-rapl:0:1/energy_uj", []byte("4000000"), 0600)
	got, kind, parts := s.power(now.Add(time.Second))
	if got != 12.0 || kind != "cpu+dram" || parts["package-0"] != 10.0 || parts["dram"] != 2.0 || parts["core"] != nil {
		t.Fatal("total package+dram", got, kind, parts)
	}
}

func TestPowerPsys113(t *testing.T) {
	root := fakeSys(t, map[string]string{
		"class/powercap/intel-rapl:0/name":      "package-0",
		"class/powercap/intel-rapl:0/energy_uj": "0",
		"class/powercap/intel-rapl:1/name":      "psys",
		"class/powercap/intel-rapl:1/energy_uj": "0",
	})
	s := sampler{}
	now := time.Now()
	s.power(now)
	os.WriteFile(root+"/class/powercap/intel-rapl:0/energy_uj", []byte("5000000"), 0600)
	os.WriteFile(root+"/class/powercap/intel-rapl:1/energy_uj", []byte("18000000"), 0600)
	got, kind, parts := s.power(now.Add(time.Second))
	if got != 18.0 || kind != "platform" || len(parts) != 1 {
		t.Fatal("psys total platform", got, kind, parts)
	}
}

func TestPowerSensor113(t *testing.T) {
	fakeSys(t, map[string]string{
		"class/hwmon/hwmon0/name":          "ina219",
		"class/hwmon/hwmon0/power1_input":  "6500000",
		"class/hwmon/hwmon0/power1_label":  "input",
		"class/powercap/intel-rapl:0/name": "core",
	})
	s := sampler{}
	got, kind, parts := s.power(time.Now())
	if got != 6.5 || kind != "sensor" || parts["input"] != 6.5 {
		t.Fatal("sensor board", got, kind, parts)
	}
}

func TestPowerRAPL(t *testing.T) {
	if _, e := os.Stat("/sys/class/powercap/intel-rapl:0/energy_uj"); e != nil {
		t.Skip("RAPL tidak tersedia")
	}
	s := sampler{}
	now := time.Now()
	if got, _, _ := s.power(now); got != nil {
		t.Fatal("sampel pertama harus kosong", got)
	}
	time.Sleep(50 * time.Millisecond)
	got, _, _ := s.power(time.Now())
	watts, ok := got.(float64)
	if !ok || watts < 0 || watts > 100000 {
		t.Fatal("watt tidak valid", got)
	}
}

func TestPowerKeepsLast114(t *testing.T) {
	root := fakeSys(t, map[string]string{
		"class/powercap/intel-rapl:0/name":      "package-0",
		"class/powercap/intel-rapl:0/energy_uj": "0",
	})
	s := sampler{}
	now := time.Now()
	s.power(now)
	os.WriteFile(root+"/class/powercap/intel-rapl:0/energy_uj", []byte("5000000"), 0600)
	if got, _, _ := s.power(now.Add(time.Second)); got != 5.0 {
		t.Fatal("watt awal", got)
	}
	os.Remove(root + "/class/powercap/intel-rapl:0/energy_uj")
	if got, kind, _ := s.power(now.Add(2 * time.Second)); got != 5.0 || kind != "cpu" {
		t.Fatal("watt terakhir harus tetap tampil", got, kind)
	}
}

func TestWallEstimate114(t *testing.T) {
	fakeSys(t, map[string]string{
		"class/dmi/id/product_name": "OptiPlex Micro 7010",
		"class/dmi/id/sys_vendor":   "Dell Inc.",
	})
	if wall, base, efficiency, ok := wallEstimate("cpu+dram", 0.5); !ok || base != 5 || efficiency != 0.87 || wall < 6.32 || wall > 6.33 {
		t.Fatal("estimasi optiplex", wall, base, efficiency, ok)
	}
	if wall, base, _, ok := wallEstimate("platform", 18.4); !ok || base != 0 || wall < 21.14 || wall > 21.15 {
		t.Fatal("psys tanpa base dobel", wall, base, ok)
	}
	if _, _, _, ok := wallEstimate("battery", 10); ok {
		t.Fatal("baterai terukur, bukan estimasi dinding")
	}
}

func TestPowerPreset115(t *testing.T) {
	fakeSys(t, map[string]string{
		"class/dmi/id/product_name": "OptiPlex 7010",
		"class/dmi/id/sys_vendor":   "Dell Inc.",
		"class/dmi/id/chassis_type": "35",
	})
	if base, efficiency := powerPreset(); base != 5 || efficiency != 0.87 {
		t.Fatal("optiplex micro chassis", base, efficiency)
	}
	fakeSys(t, map[string]string{
		"proc/cpuinfo": "model name : Intel(R) Core(TM) i5-10500T CPU @ 2.30GHz",
	})
	if base, efficiency := powerPreset(); base != 5 || efficiency != 0.87 {
		t.Fatal("cpu seri T", base, efficiency)
	}
	fakeSys(t, map[string]string{
		"class/dmi/id/product_name": "Desktop",
		"class/dmi/id/chassis_type": "3",
		"proc/cpuinfo":              "model name : Intel(R) Core(TM) i5-10500 CPU @ 3.10GHz",
	})
	if base, efficiency := powerPreset(); base != 15 || efficiency != 0.80 {
		t.Fatal("preset umum", base, efficiency)
	}
}
