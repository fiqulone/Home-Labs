package httpapi

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type tailBuffer struct {
	limit int
	data  []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	if len(b.data) > b.limit {
		b.data = append([]byte{}, b.data[len(b.data)-b.limit:]...)
	}
	return len(p), nil
}

func (b *tailBuffer) String() string { return string(b.data) }

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

func dockerCapture(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", append([]string{"--host", "unix://" + socket()}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DOCKER_BUILDKIT=1", "BUILDKIT_PROGRESS=plain", "COMPOSE_PROGRESS=plain")
	out := &tailBuffer{limit: 128 << 10}
	cmd.Stdout = out
	cmd.Stderr = out
	err := cmd.Run()
	return out.String(), err
}

func layarBuildTransient(output string) bool {
	lower := strings.ToLower(output)
	for _, marker := range []string{
		"connection reset", "connection refused", "i/o timeout", "tls handshake",
		"temporary failure", "network is unreachable", "no such host",
		"server misbehaving", "unexpected eof", "econnreset", "etimedout",
		"429 too many", "502 bad gateway", "503 service", "504 gateway",
		"failed to resolve", "dial tcp", "context deadline exceeded",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func buildLayarImage(ctx context.Context, dir string) (string, error) {
	var output string
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return output, ctx.Err()
			case <-time.After(time.Duration(attempt*10) * time.Second):
			}
		}
		output, err = dockerCapture(ctx, dir, "build", "--progress=plain", "-t", layarImage, dir+"/source")
		if err == nil || ctx.Err() != nil || !layarBuildTransient(output) {
			return output, err
		}
	}
	return output, err
}

func layarBuildProblem(output string, err error) string {
	clean := ansiPattern.ReplaceAllString(output, "")
	lower := strings.ToLower(clean)
	detail := ""
	switch {
	case strings.Contains(lower, "no space left"):
		detail = "disk penuh saat membangun image (no space left on device)"
	case strings.Contains(lower, "out of memory") || strings.Contains(lower, "oomkilled") || strings.Contains(lower, "exit code: 137") || strings.Contains(lower, "signal: killed"):
		detail = "memori build habis (proses build terbunuh/OOM), bukan batas RAM container"
	case strings.Contains(lower, "permission denied"):
		detail = "izin ditolak saat membangun image (permission denied)"
	}
	if detail == "" {
		lines := []string{}
		for _, line := range strings.Split(clean, "\n") {
			line = strings.TrimSpace(line)
			low := strings.ToLower(line)
			if line == "" || strings.Contains(low, "password") || strings.Contains(low, "token=") || strings.Contains(low, "secret") {
				continue
			}
			for _, marker := range []string{"error", "failed", "npm err", "exit code", "cannot", "not found", "denied", "timeout", "refused", "unreachable", "no such"} {
				if strings.Contains(low, marker) {
					lines = append(lines, line)
					break
				}
			}
		}
		if len(lines) > 0 {
			detail = lines[len(lines)-1]
		}
	}
	if detail == "" && err != nil {
		detail = err.Error()
	}
	if len(detail) > 420 {
		detail = detail[:420]
	}
	if detail == "" {
		return "Membangun image Layar Rumah gagal tanpa pesan dari Docker."
	}
	return "Membangun image Layar Rumah gagal: " + detail
}
