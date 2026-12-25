package httpapi

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestRegisterVolumeRetryAfterStateFull75(t *testing.T) {
	home, stateMount, root := t.TempDir(), t.TempDir(), t.TempDir()
	if unix.Mount("tmpfs", stateMount, "tmpfs", 0, "size=1048576,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(stateMount, 0)
	if unix.Mount("tmpfs", root, "tmpfs", 0, "size=8388608,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(root, 0)
	state := stateMount + "/state"
	if Init(state) != nil || Register(state, home) != nil {
		t.Fatal("register home")
	}
	filler, e := os.Create(stateMount + "/filler")
	if e != nil {
		t.Fatal(e)
	}
	chunk := make([]byte, 4096)
	for {
		if _, e = filler.Write(chunk); e != nil {
			break
		}
	}
	filler.Close()
	if e := RegisterVolume(state, home, "nas="+root); e == nil {
		t.Fatal("register volume accepted with full state")
	}
	if _, e := os.Lstat(root + "/HomeLabsBackup"); !os.IsNotExist(e) {
		t.Fatal("failed registration left folder residue", e)
	}
	if os.Remove(stateMount+"/filler") != nil {
		t.Fatal("remove filler")
	}
	if e := RegisterVolume(state, home, "nas="+root); e != nil {
		t.Fatal("retry after state freed", e)
	}
	var v volumeSpec
	if !readJSON(state+"/drive-nas", &v) || v.path() == "" {
		t.Fatal("registered volume not usable")
	}
}
