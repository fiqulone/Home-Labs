package main

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestCommandError131(t *testing.T) {
	if got := commandError("wg-quick", nil, exec.ErrNotFound).Error(); !strings.Contains(got, "wireguard-tools") || strings.HasSuffix(got, ": ") {
		t.Fatal(got)
	}
	if got := commandError("wg-quick", []byte("[#] ip link add kang type wireguard\nRTNETLINK answers: Operation not permitted\n"), errors.New("exit status 1")).Error(); !strings.Contains(got, "Operation not permitted") || !strings.Contains(got, "root") {
		t.Fatal(got)
	}
}

func TestWgQuickPriv131(t *testing.T) {
	orig := execPriv
	defer func() { execPriv = orig }()
	var got []string
	execPriv = func(stdin string, args ...string) ([]byte, error) {
		got = args
		return nil, nil
	}
	s := &server{dir: t.TempDir(), failed: map[string]string{}}
	if err := s.wgQuick("up", "kang"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "wg-quick up "+s.conf("kang") {
		t.Fatal(got)
	}
}
