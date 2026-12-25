package httpapi

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPullCompose102(t *testing.T) {
	dir := t.TempDir()
	bin := t.TempDir()
	script := "#!/bin/sh\nPATH=/usr/bin:/bin\necho \"$@\" >> " + dir + "/pull.log\ncount=$(cat " + dir + "/count 2>/dev/null || echo 0)\ncount=$((count+1))\necho $count > " + dir + "/count\ntest $count -ge 3\n"
	if os.WriteFile(bin+"/docker", []byte(script), 0700) != nil {
		t.Fatal("docker palsu")
	}
	t.Setenv("PATH", bin)
	t.Setenv("HL_DOCKER_SOCKET", dir+"/docker.sock")
	start := time.Now()
	if e := pullCompose(context.Background(), dir, "navidrome", true); e != nil {
		t.Fatal("pull resep terkunci", e)
	}
	if time.Since(start) > 30*time.Second {
		t.Fatal("retry pull terlalu lama", time.Since(start))
	}
	log, _ := os.ReadFile(dir + "/pull.log")
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	if len(lines) != 3 {
		t.Fatal("jumlah percobaan pull", lines)
	}
	for _, line := range lines {
		if !strings.Contains(line, "pull --policy missing") {
			t.Fatal("pull resep terkunci harus melewati registry bila image pin sudah ada", line)
		}
	}
	if os.WriteFile(dir+"/count", []byte("2"), 0600) != nil {
		t.Fatal("reset count")
	}
	if e := pullCompose(context.Background(), dir, "custom-x", false); e != nil {
		t.Fatal("pull custom", e)
	}
	log, _ = os.ReadFile(dir + "/pull.log")
	lines = strings.Split(strings.TrimSpace(string(log)), "\n")
	last := lines[len(lines)-1]
	if strings.Contains(last, "--policy") || !strings.HasSuffix(last, "pull") {
		t.Fatal("pull custom harus tetap memeriksa registry", last)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if pullCompose(ctx, dir, "navidrome", true) == nil {
		t.Fatal("pull dengan konteks batal harus gagal")
	}
}
