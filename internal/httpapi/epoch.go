package httpapi

import (
	"golang.org/x/sys/unix"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func socketPeer(path string) int {
	if path == "" {
		return 0
	}
	conn, err := net.DialTimeout("unix", path, 500*time.Millisecond)
	if err != nil {
		return 0
	}
	defer conn.Close()
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return 0
	}
	raw, err := unixConn.SyscallConn()
	if err != nil {
		return 0
	}
	pid := 0
	if raw.Control(func(fd uintptr) {
		u, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		if e == nil && u.Pid > 1 {
			pid = int(u.Pid)
		}
	}) != nil {
		return 0
	}
	return pid
}
func procStatLine(pid int) (string, error) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	return string(b), err
}
func standardSocket(path string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path == "/run/docker.sock" || path == "/var/run/docker.sock"
	}
	return resolved == "/run/docker.sock" || resolved == "/var/run/docker.sock"
}
func engineEpoch(boot string) string {
	return engineEpochFrom(boot, socket(), "/run/docker.pid", socketPeer, procStatLine)
}
func engineEpochFrom(boot, path, pidFile string, peer func(string) int, stat func(int) (string, error)) string {
	if boot == "" {
		return boot
	}
	if path != "" && peer != nil {
		if pid := peer(path); pid > 1 {
			if line, err := stat(pid); err == nil {
				if epoch := daemonEpoch(boot, pid, line); epoch != boot {
					return epoch
				}
			}
		}
	}
	if path == "" || !standardSocket(path) {
		return boot
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		return boot
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || pid < 2 {
		return boot
	}
	line, err := stat(pid)
	if err != nil {
		return boot
	}
	return daemonEpoch(boot, pid, line)
}

func daemonEpoch(boot string, pid int, stat string) string {
	open := strings.Index(stat, "(")
	close := strings.LastIndex(stat, ")")
	if boot == "" || pid < 2 || open < 0 || close <= open || strings.TrimSpace(stat[:open]) != strconv.Itoa(pid) || stat[open+1:close] != "dockerd" {
		return boot
	}
	parts := strings.Fields(stat[close+1:])
	if len(parts) < 20 || parts[0] == "Z" || parts[0] == "X" || parts[0] == "x" || len(parts[0]) != 1 {
		return boot
	}
	start, err := strconv.ParseUint(parts[19], 10, 64)
	if err != nil || start == 0 {
		return boot
	}
	return boot + "/" + strconv.Itoa(pid) + "/" + parts[19]
}

func sameEpoch(saved, current, boot string) bool {
	return saved == current || (current == boot && strings.HasPrefix(saved, boot+"/"))
}
