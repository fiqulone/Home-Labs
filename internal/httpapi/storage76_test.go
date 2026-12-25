package httpapi

import (
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func fillTmpfs76(t *testing.T, path string) {
	t.Helper()
	filler, e := os.Create(path)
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
}

func TestRegisterHomeRetryAfterStateFull76(t *testing.T) {
	home, stateMount := t.TempDir(), t.TempDir()
	if unix.Mount("tmpfs", stateMount, "tmpfs", 0, "size=1048576,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(stateMount, 0)
	state := stateMount + "/state"
	if Init(state) != nil {
		t.Fatal("init state")
	}
	fillTmpfs76(t, stateMount+"/filler")
	if e := Register(state, home); e == nil {
		t.Fatal("register accepted with full state")
	}
	if _, e := os.Lstat(home + "/.homelabs-volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left marker residue", e)
	}
	if _, e := os.Lstat(state + "/volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left volume residue", e)
	}
	if os.Remove(stateMount+"/filler") != nil {
		t.Fatal("remove filler")
	}
	if e := Register(state, home); e != nil {
		t.Fatal("retry after state freed", e)
	}
	if !Registered(state, home) {
		t.Fatal("registered home not usable")
	}
}

func TestRegisterHomeRetryAfterFilesystemFull76(t *testing.T) {
	home, stateMount := t.TempDir(), t.TempDir()
	if unix.Mount("tmpfs", stateMount, "tmpfs", 0, "size=1048576,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(stateMount, 0)
	state := stateMount + "/state"
	if Init(state) != nil {
		t.Fatal("init state")
	}
	fillTmpfs76(t, stateMount+"/filler")
	info, e := os.Stat(stateMount + "/filler")
	if e != nil || os.Truncate(stateMount+"/filler", info.Size()-4096) != nil {
		t.Fatal("leave one page free", e)
	}
	if e := Register(state, home); e == nil {
		t.Fatal("register accepted without room for filesystem stamp")
	}
	if _, e := os.Lstat(home + "/.homelabs-volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left marker residue", e)
	}
	if _, e := os.Lstat(state + "/volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left volume residue", e)
	}
	if _, e := os.Lstat(state + "/filesystem"); !os.IsNotExist(e) {
		t.Fatal("failed registration left filesystem residue", e)
	}
	if os.Remove(stateMount+"/filler") != nil {
		t.Fatal("remove filler")
	}
	if e := Register(state, home); e != nil {
		t.Fatal("retry after state freed", e)
	}
	if !Registered(state, home) {
		t.Fatal("registered home not usable")
	}
}

func TestRegisterHomeRetryAfterHomeFull76(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if unix.Mount("tmpfs", home, "tmpfs", 0, "size=1048576,mode=700") != nil {
		t.Skip("mount tmpfs tidak tersedia")
	}
	defer unix.Unmount(home, 0)
	if Init(state) != nil {
		t.Fatal("init state")
	}
	fillTmpfs76(t, home+"/filler")
	if e := Register(state, home); e == nil {
		t.Fatal("register accepted with full home")
	}
	if _, e := os.Lstat(home + "/.homelabs-volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left marker residue", e)
	}
	if _, e := os.Lstat(state + "/volume"); !os.IsNotExist(e) {
		t.Fatal("failed registration left volume residue", e)
	}
	if os.Remove(home+"/filler") != nil {
		t.Fatal("remove filler")
	}
	if e := Register(state, home); e != nil {
		t.Fatal("retry after home freed", e)
	}
	if !Registered(state, home) {
		t.Fatal("registered home not usable")
	}
}

func TestRegisterHomeKeepsForeignFiles76(t *testing.T) {
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil {
		t.Fatal("init state")
	}
	if os.WriteFile(home+"/.homelabs-volume", []byte("milik-asing"), 0600) != nil {
		t.Fatal("foreign marker")
	}
	if e := Register(state, home); e == nil {
		t.Fatal("register accepted over foreign marker")
	}
	if b, e := os.ReadFile(home + "/.homelabs-volume"); e != nil || string(b) != "milik-asing" {
		t.Fatal("foreign marker changed", string(b), e)
	}
	if _, e := os.Lstat(state + "/volume"); !os.IsNotExist(e) {
		t.Fatal("volume created beside foreign marker", e)
	}
	if os.Remove(home+"/.homelabs-volume") != nil {
		t.Fatal("remove foreign marker")
	}
	if os.WriteFile(state+"/volume", []byte("milik-asing"), 0600) != nil {
		t.Fatal("foreign volume")
	}
	if e := Register(state, home); e == nil {
		t.Fatal("register accepted over foreign volume")
	}
	if b, e := os.ReadFile(state + "/volume"); e != nil || string(b) != "milik-asing" {
		t.Fatal("foreign volume changed", string(b), e)
	}
	if _, e := os.Lstat(home + "/.homelabs-volume"); !os.IsNotExist(e) {
		t.Fatal("marker created beside foreign volume", e)
	}
}
