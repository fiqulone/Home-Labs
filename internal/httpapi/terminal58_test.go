package httpapi

import (
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func nobodySleep58(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("sleep", "60")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
	if e := cmd.Start(); e != nil {
		t.Skip("tidak dapat memulai proses nobody", e)
	}
	return cmd
}

func TestContainerTerminalDescendant58(t *testing.T) {
	if os.Getuid() != 0 {
		t.Skip("perlu root untuk proses nobody")
	}
	prior := nobodySleep58(t)
	defer func() { prior.Process.Kill(); prior.Wait() }()
	leader := exec.Command("sleep", "60")
	leader.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if e := leader.Start(); e != nil {
		t.Fatal(e)
	}
	tree := newProcessTree(leader, 65534)
	tree.grace = 400 * time.Millisecond
	child := nobodySleep58(t)
	defer func() { child.Process.Kill(); child.Wait() }()
	time.Sleep(200 * time.Millisecond)
	tree.snapshot()
	tree.mu.Lock()
	_, tracked := tree.seen[child.Process.Pid]
	_, priorTracked := tree.seen[prior.Process.Pid]
	tree.mu.Unlock()
	if !tracked {
		t.Fatal("turunan nobody sesudah sesi dimulai tidak terlacak")
	}
	if priorTracked {
		t.Fatal("proses nobody yang sudah ada sebelum sesi ikut terlacak")
	}
	pty, e := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	tree.stop(pty, leader)
	wait57(t, 3*time.Second, "turunan nobody masih hidup sesudah sesi ditutup", func() bool {
		_, _, state, ok := procStat(child.Process.Pid)
		return !ok || state == 'Z'
	})
	if _, _, state, ok := procStat(prior.Process.Pid); !ok || state == 'Z' {
		t.Fatal("proses nobody sebelum sesi ikut dimatikan")
	}
}
