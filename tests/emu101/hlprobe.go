//go:build ignore

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func epoch(path string) int {
	conn, err := net.DialTimeout("unix", path, 5*time.Second)
	if err != nil {
		fmt.Println("epoch-error", err)
		return 1
	}
	defer conn.Close()
	raw, err := conn.(*net.UnixConn).SyscallConn()
	if err != nil {
		fmt.Println("epoch-error", err)
		return 1
	}
	var cred syscall.Ucred
	var credErr error
	raw.Control(func(fd uintptr) {
		var optlen uint32 = 12
		_, _, errno := syscall.Syscall6(syscall.SYS_GETSOCKOPT, fd, syscall.SOL_SOCKET, syscall.SO_PEERCRED, uintptr(unsafe.Pointer(&cred)), uintptr(unsafe.Pointer(&optlen)), 0)
		if errno != 0 {
			credErr = errno
		}
	})
	if credErr != nil {
		fmt.Println("epoch-error", credErr)
		return 1
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", cred.Pid))
	if err != nil {
		fmt.Println("epoch-error", err)
		return 1
	}
	s := string(stat)
	open := strings.Index(s, "(")
	close := strings.LastIndex(s, ")")
	parts := strings.Fields(s[close+1:])
	fmt.Printf("%d %s %s uid=%d gid=%d\n", cred.Pid, s[open+1:close], parts[19], cred.Uid, cred.Gid)
	return 0
}

func stats(sock, id string) int {
	client := http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", sock)
	}}}
	resp, err := client.Get("http://docker/containers/" + id + "/stats?stream=false&one-shot=true")
	if err != nil {
		fmt.Println("stats-error", err)
		return 1
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var value struct {
		CPU struct {
			Usage struct {
				TotalUsage uint64 `json:"total_usage"`
			} `json:"cpu_usage"`
			OnlineCPUs uint64 `json:"online_cpus"`
		} `json:"cpu_stats"`
		Memory struct {
			Usage uint64 `json:"usage"`
			Limit uint64 `json:"limit"`
		} `json:"memory_stats"`
		Networks map[string]struct {
			RxBytes uint64 `json:"rx_bytes"`
			TxBytes uint64 `json:"tx_bytes"`
		} `json:"networks"`
		Pids struct {
			Current uint64 `json:"current"`
		} `json:"pids_stats"`
	}
	if resp.StatusCode != 200 || json.Unmarshal(body, &value) != nil {
		fmt.Println("stats-error", resp.Status, string(body))
		return 1
	}
	names := []string{}
	for name, netStats := range value.Networks {
		names = append(names, fmt.Sprintf("%s:rx=%d,tx=%d", name, netStats.RxBytes, netStats.TxBytes))
	}
	sort.Strings(names)
	fmt.Printf("cpu_total=%d online_cpus=%d mem_usage=%d mem_limit=%d pids=%d networks=%s\n", value.CPU.Usage.TotalUsage, value.CPU.OnlineCPUs, value.Memory.Usage, value.Memory.Limit, value.Pids.Current, strings.Join(names, " "))
	return 0
}

func pty(args []string) int {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		fmt.Println("pty-error", err)
		return 1
	}
	defer master.Close()
	var ptn uint
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(0x80045430), uintptr(unsafe.Pointer(&ptn))); errno != 0 {
		fmt.Println("pty-error", errno)
		return 1
	}
	unlock := 0
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(0x40045431), uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		fmt.Println("pty-error", errno)
		return 1
	}
	winsize := [4]uint16{24, 80, 0, 0}
	syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(syscall.TIOCSWINSZ), uintptr(unsafe.Pointer(&winsize)))
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", ptn), os.O_RDWR, 0)
	if err != nil {
		fmt.Println("pty-error", err)
		return 1
	}
	defer slave.Close()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		fmt.Println("pty-error", err)
		return 1
	}
	slave.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	buf := make([]byte, 4096)
	for {
		select {
		case err := <-done:
			master.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			for {
				n, rerr := master.Read(buf)
				if n > 0 {
					os.Stdout.Write(buf[:n])
				}
				if rerr != nil {
					break
				}
			}
			if err != nil {
				if exit, ok := err.(*exec.ExitError); ok {
					return exit.ExitCode()
				}
				fmt.Println("pty-error", err)
				return 1
			}
			return 0
		default:
			master.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
			n, _ := master.Read(buf)
			if n > 0 {
				os.Stdout.Write(buf[:n])
			}
		}
	}
}

func asuid(args []string) int {
	uid, _ := strconv.Atoi(args[0])
	gid, _ := strconv.Atoi(args[1])
	if err := syscall.Setgroups([]int{gid}); err != nil {
		fmt.Println("asuid-error", err)
		return 1
	}
	if err := syscall.Setgid(gid); err != nil {
		fmt.Println("asuid-error", err)
		return 1
	}
	if err := syscall.Setuid(uid); err != nil {
		fmt.Println("asuid-error", err)
		return 1
	}
	path, err := exec.LookPath(args[2])
	if err != nil {
		fmt.Println("asuid-error", err)
		return 1
	}
	if err := syscall.Exec(path, args[2:], os.Environ()); err != nil {
		fmt.Println("asuid-error", err)
		return 1
	}
	return 0
}

func cgroup(args []string) int {
	uid, _ := strconv.Atoi(args[0])
	gid, _ := strconv.Atoi(args[1])
	if err := os.WriteFile(args[2], []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	if err := syscall.Setgroups([]int{gid}); err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	if err := syscall.Setgid(gid); err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	if err := syscall.Setuid(uid); err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	path, err := exec.LookPath(args[3])
	if err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	if err := syscall.Exec(path, args[3:], os.Environ()); err != nil {
		fmt.Println("cgroup-error", err)
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("usage hlprobe epoch|stats|pty|asuid ...")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "epoch":
		os.Exit(epoch(os.Args[2]))
	case "stats":
		os.Exit(stats(os.Args[2], os.Args[3]))
	case "pty":
		os.Exit(pty(os.Args[2:]))
	case "asuid":
		os.Exit(asuid(os.Args[2:]))
	case "cgroup":
		os.Exit(cgroup(os.Args[2:]))
	}
	os.Exit(2)
}
