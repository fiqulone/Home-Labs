package monitor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDriveTemps(t *testing.T) {
	root := t.TempDir()
	hwmon := filepath.Join(root, "hwmon")
	block := filepath.Join(root, "block")
	for _, dir := range []string{hwmon, block} {
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	oldHwmon, oldBlock := hwmonDir, blockDir
	hwmonDir, blockDir = hwmon, block
	t.Cleanup(func() { hwmonDir, blockDir = oldHwmon, oldBlock })
	link := func(target, path string) {
		if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.Symlink(target, path); e != nil {
			t.Fatal(e)
		}
	}
	write := func(path, value string) {
		if e := os.WriteFile(path, []byte(value), 0644); e != nil {
			t.Fatal(e)
		}
	}
	sata := filepath.Join(root, "devices", "0:0:0:0")
	nvme := filepath.Join(root, "devices", "nvme0")
	for _, dir := range []string{sata, nvme, filepath.Join(root, "devices", "9:9")} {
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	link(sata, filepath.Join(block, "sda", "device"))
	link(nvme, filepath.Join(block, "nvme0n1", "device"))
	entry := func(name, device, sensor, value string) {
		dir := filepath.Join(hwmon, name)
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
		link(device, filepath.Join(dir, "device"))
		write(filepath.Join(dir, "name"), sensor+"\n")
		write(filepath.Join(dir, "temp1_input"), value+"\n")
	}
	entry("hwmon0", sata, "drivetemp", "48000")
	entry("hwmon1", nvme, "nvme", "45000")
	write(filepath.Join(hwmon, "hwmon1", "temp2_input"), "52000\n")
	entry("hwmon2", nvme, "coretemp", "99000")
	entry("hwmon3", filepath.Join(root, "devices", "9:9"), "drivetemp", "77000")
	temps := driveTemps()
	if len(temps) != 2 || temps["sda"] != 48 || temps["nvme0n1"] != 52 {
		t.Fatal(temps)
	}
}

func TestParseSmart(t *testing.T) {
	ata := "SMART overall-health self-assessment test result: PASSED\n194 Temperature_Celsius     0x0032   100   100   050    Old_age   Always       -       48\n"
	if health, ok := smartHealth(ata); !ok || !health {
		t.Fatal("ata health", health, ok)
	}
	if temp, ok := smartTemp(ata); !ok || temp != 48 {
		t.Fatal("ata temp", temp, ok)
	}
	nvme := "SMART overall-health self-assessment test result: PASSED\nTemperature:                        52 Celsius\n"
	if temp, ok := smartTemp(nvme); !ok || temp != 52 {
		t.Fatal("nvme temp", temp, ok)
	}
	failed := "SMART overall-health self-assessment test result: FAILED!\n"
	if health, ok := smartHealth(failed); !ok || health {
		t.Fatal("failed health", health, ok)
	}
	if _, ok := smartTemp(failed); ok {
		t.Fatal("failed temp harus kosong")
	}
}
