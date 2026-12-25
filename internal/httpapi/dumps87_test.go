package httpapi

import (
	"archive/zip"
	"bufio"
	"bytes"
	"net"
	"strconv"
	"strings"
	"testing"
)

func readRESP87(r *bufio.Reader) ([]string, error) {
	line, e := r.ReadString('\n')
	if e != nil {
		return nil, e
	}
	n, e := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "*")))
	if e != nil {
		return nil, e
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		head, e := r.ReadString('\n')
		if e != nil {
			return nil, e
		}
		size, e := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(head, "$")))
		if e != nil {
			return nil, e
		}
		buf := make([]byte, size+2)
		read := 0
		for read < len(buf) {
			m, e := r.Read(buf[read:])
			if e != nil {
				return nil, e
			}
			read += m
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

func dumpRedis87(t *testing.T, evalReply string) error {
	t.Helper()
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	go func() {
		conn, e := listener.Accept()
		if e != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		for {
			args, e := readRESP87(r)
			if e != nil || len(args) == 0 {
				return
			}
			switch strings.ToUpper(args[0]) {
			case "SCAN":
				conn.Write([]byte("*2\r\n$1\r\n0\r\n*1\r\n$7\r\nhl_demo\r\n"))
			case "EVAL":
				conn.Write([]byte(evalReply))
			case "HELLO":
				conn.Write([]byte("-ERR unknown command\r\n"))
			case "PING":
				conn.Write([]byte("+PONG\r\n"))
			default:
				conn.Write([]byte("+OK\r\n"))
			}
		}
	}()
	p := profile{Engine: "redis", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port}
	var buf bytes.Buffer
	return (inputSet{profile: p}).dump(zip.NewWriter(&buf))
}

func TestRedisDumpExpiredKey87(t *testing.T) {
	if dumpRedis87(t, "*2\r\n$-1\r\n:-2\r\n") == nil {
		t.Fatal("dump kosong dari key kedaluwarsa diterima sebagai sukses")
	}
}

func TestRedisDumpLiveKey87(t *testing.T) {
	if e := dumpRedis87(t, "*2\r\n$3\r\nabc\r\n:-1\r\n"); e != nil {
		t.Fatal("dump key hidup gagal", e)
	}
}
