package httpapi

import (
	"context"
	"homelabs/internal/files"
	"homelabs/internal/monitor"
	"net"
	"net/http"
	"os"
	"os/exec"
	"testing"
)

func TestBrowser41(t *testing.T) {
	if os.Getenv("HL_BROWSER41") != "1" {
		t.Skip()
	}
	runBrowser41(t, "volume41.py")
	if os.Getenv("HL_BROWSER80") == "1" {
		runBrowser41(t, "panel80.py")
	}
}
func runBrowser41(t *testing.T, script string) {
	t.Helper()
	for _, key := range []string{"HL_DOCKER_SOCKET", "HL_POWER", "HL_HOSTNAME", "HL_TERMINAL_USER", "HL_DB_ENDPOINTS"} {
		t.Setenv(key, "")
	}
	home, dir := t.TempDir(), t.TempDir()+"/state"
	if Init(dir) != nil || Register(dir, home) != nil || os.Mkdir(home+"/Files", 0700) != nil {
		t.Fatal("HOME")
	}
	if script == "volume41.py" && os.WriteFile(home+"/Files/note.txt", []byte("isi41"), 0600) != nil {
		t.Fatal("note.txt")
	}
	t.Setenv("HL_CATALOG", "1")
	t.Setenv("HL_DOCKER_SOCKET", dir+"/offline.sock")
	share, e := files.Open(home)
	if e != nil {
		t.Fatal(e)
	}
	defer share.Close()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	h, e := handlerHome(l.Addr().String(), dir, monitor.Start(ctx, home), share, http.NewServeMux(), home)
	if e != nil {
		t.Fatal(e)
	}
	srv := &http.Server{Handler: h}
	go srv.Serve(l)
	defer srv.Close()
	cmd := exec.CommandContext(ctx, "python3", "../../tests/e2e/"+script, "http://"+l.Addr().String(), home)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(string(out), e)
	} else if len(out) > 0 {
		t.Log(string(out))
	}
}
