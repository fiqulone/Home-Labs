package httpapi

import (
	"context"
	"net"
	"os"
	"testing"
	"time"
)

func TestPullDelay104(t *testing.T) {
	for attempt, want := range map[int]time.Duration{0: 3 * time.Second, 1: 3 * time.Second, 2: 6 * time.Second, 3: 12 * time.Second, 4: 24 * time.Second} {
		if got := pullDelay(attempt); got != want {
			t.Fatal(attempt, got, want)
		}
	}
	dir := t.TempDir()
	bin := t.TempDir()
	if os.WriteFile(bin+"/docker", []byte("#!/bin/sh\nexit 1\n"), 0700) != nil {
		t.Fatal("docker palsu")
	}
	t.Setenv("PATH", bin)
	t.Setenv("HL_DOCKER_SOCKET", dir+"/docker.sock")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	if pullCompose(ctx, dir, "navidrome", true) == nil {
		t.Fatal("pull gagal harus mengembalikan error")
	}
	if time.Since(start) > 10*time.Second {
		t.Fatal("pull harus menghormati context saat jeda", time.Since(start))
	}
}

func TestStatsRootless104(t *testing.T) {
	noMem := []byte(`{"cpu_stats":{"cpu_usage":{"total_usage":5}},"memory_stats":{},"networks":null}`)
	stats, ok := containerStats(noMem)
	if !ok || stats["memoryAvailable"] != false || stats["pidsAvailable"] != false {
		t.Fatal("rootless tanpa memori harus tetap terbaca sebagai tak tersedia", ok, stats)
	}
	withPids := []byte(`{"cpu_stats":{"cpu_usage":{"total_usage":5}},"memory_stats":{"usage":10},"networks":null,"pids_stats":{"current":7}}`)
	stats, ok = containerStats(withPids)
	if !ok || stats["memoryAvailable"] != true || stats["pidsAvailable"] != true {
		t.Fatal("memori dan pids tersedia harus ditandai", ok, stats)
	}
	if _, ok := containerStats([]byte(`{"cpu_stats":{"cpu_usage":{}}}`)); ok {
		t.Fatal("cpu tanpa total_usage tetap ditolak")
	}
}

func TestSocketXDG104(t *testing.T) {
	dir := t.TempDir()
	listener, e := net.Listen("unix", dir+"/docker.sock")
	if e != nil {
		t.Skip(e)
	}
	defer listener.Close()
	t.Setenv("HL_DOCKER_SOCKET", "")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	wantSystem := ""
	if st, e := os.Stat("/run/docker.sock"); e == nil && st.Mode()&os.ModeSocket != 0 {
		wantSystem = "/run/docker.sock"
	}
	if got := socket(); got != wantSystem {
		t.Fatal("XDG tanpa socket nyata jatuh ke socket sistem", got, wantSystem)
	}
	t.Setenv("XDG_RUNTIME_DIR", dir)
	if got := socket(); got != dir+"/docker.sock" {
		t.Fatal("fallback XDG", got)
	}
	t.Setenv("HL_DOCKER_SOCKET", "/custom.sock")
	if got := socket(); got != "/custom.sock" {
		t.Fatal("env harus didahulukan", got)
	}
	t.Setenv("HL_DOCKER_SOCKET", "relatif.sock")
	if got := socket(); got != dir+"/docker.sock" {
		t.Fatal("env relatif jatuh ke XDG", got)
	}
	t.Setenv("HL_DOCKER_SOCKET", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	want := ""
	if st, e := os.Stat("/run/docker.sock"); e == nil && st.Mode()&os.ModeSocket != 0 {
		want = "/run/docker.sock"
	}
	if got := socket(); got != want {
		t.Fatal("tanpa env dan XDG hanya socket sistem yang sah", got, want)
	}
}
