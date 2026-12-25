package httpapi

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestStampSourceUUID99(t *testing.T) {
	dir := t.TempDir()
	dev := t.TempDir() + "/sdb1"
	if os.WriteFile(dev, []byte("x"), 0600) != nil || os.Symlink(dev, dir+"/11111111-2222-3333-4444-555555555555") != nil {
		t.Fatal("setup by-uuid")
	}
	old := diskByUUID
	diskByUUID = dir
	defer func() { diskByUUID = old }()
	if got := stampSource("/dev/sdb1"); got != "uuid:11111111-2222-3333-4444-555555555555" {
		t.Fatal("device path not normalized to uuid", got)
	}
	if got := stampSource("/dev/sdz9"); got != "/dev/sdz9" {
		t.Fatal("unknown device changed", got)
	}
	if got := stampSource("server:/export"); got != "server:/export" {
		t.Fatal("nfs source changed", got)
	}
	if got := stampSource("//server/share"); got != "//server/share" {
		t.Fatal("smb source changed", got)
	}
}

func TestRegisteredDeviceRename99(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if unix.Mount("tmpfs", home, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(home, 0)
	if Init(state) != nil || Register(state, home) != nil || !Registered(state, home) {
		t.Fatal("register")
	}
	current := stamp(home)
	prefix := strings.TrimSuffix(current, "tmpfs")
	if prefix == current {
		t.Fatal("unexpected stamp", current)
	}
	if atomicWrite(state+"/filesystem", prefix+"/dev/sda1") != nil {
		t.Fatal("write legacy stamp")
	}
	if !Registered(state, home) {
		t.Fatal("legacy device-path stamp rejected after device rename")
	}
	var saved string
	if !readJSON(state+"/filesystem", &saved) || saved != current {
		t.Fatal("stamp not migrated to current identity", saved, current)
	}
	if atomicWrite(state+"/filesystem", prefix+"uuid:99999999-8888-7777-6666-555555555555") != nil {
		t.Fatal("write foreign uuid stamp")
	}
	if Registered(state, home) {
		t.Fatal("different filesystem uuid accepted")
	}
}

func TestVolumeStampDeviceRename99(t *testing.T) {
	home, state, root := t.TempDir(), t.TempDir()+"/state", t.TempDir()
	if unix.Mount("tmpfs", root, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(root, 0)
	if Init(state) != nil || Register(state, home) != nil || RegisterVolume(state, home, "nas="+root) != nil {
		t.Fatal("register volume")
	}
	var v volumeSpec
	if !readJSON(state+"/drive-nas", &v) || v.path() == "" {
		t.Fatal("volume path")
	}
	prefix := strings.TrimSuffix(v.Stamp, "tmpfs")
	if prefix == v.Stamp {
		t.Fatal("unexpected stamp", v.Stamp)
	}
	v.Stamp = prefix + "/dev/sda1"
	if v.path() == "" {
		t.Fatal("legacy device-path volume stamp rejected after device rename")
	}
	v.Stamp = prefix + "uuid:99999999-8888-7777-6666-555555555555"
	if v.path() != "" {
		t.Fatal("different filesystem uuid volume accepted")
	}
}
