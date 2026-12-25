package main

import "testing"

func TestStateDirExplicitWithoutHome100(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	got, err := stateDir("/root/state")
	if err != nil || got != "/root/state" {
		t.Fatal(got, err)
	}
	if _, err := stateDir(""); err == nil {
		t.Fatal("state kosong tanpa HOME harus gagal")
	}
}
