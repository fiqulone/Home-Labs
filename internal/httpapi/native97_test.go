package httpapi

import (
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestStartNativeSystemdReadyFail97(t *testing.T) {
	state, home, dir, binDir := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	if os.MkdirAll(state+"/native-units", 0700) != nil || os.MkdirAll(dir+"/config", 0700) != nil {
		t.Fatal("mkdir")
	}
	if os.WriteFile(state+"/native-units/homelabs-networkserver.service", []byte("[Service]\nExecStart=/bin/true\n"), 0600) != nil {
		t.Fatal("unit")
	}
	log := binDir + "/calls"
	if os.WriteFile(binDir+"/systemctl", []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$HL_FAKE_LOG97\"\nexit 0\n"), 0755) != nil {
		t.Fatal("systemctl")
	}
	marker := dir + "/direct-exec"
	binary := binDir + "/wgdash"
	if os.WriteFile(binary, []byte("#!/bin/sh\nprintf x > \"$HL_MARKER97\"\n"), 0755) != nil {
		t.Fatal("binary")
	}
	t.Setenv("PATH", binDir+":/usr/bin:/bin")
	t.Setenv("HOME", home)
	t.Setenv("HL_FAKE_LOG97", log)
	t.Setenv("HL_MARKER97", marker)
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	m := &module{auth: &auth{dir: state}}
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	if m.startNative(ctx, "networkserver", binary, dir, nil, port) {
		t.Fatal("startNative sukses padahal layanan systemd tidak merespons")
	}
	calls, _ := os.ReadFile(log)
	if !strings.Contains(string(calls), "--user enable --now homelabs-networkserver.service") {
		t.Fatal("systemctl enable --now tidak terpanggil", string(calls))
	}
	if _, e := os.Lstat(dir + "/config/pid"); !os.IsNotExist(e) {
		t.Fatal("instance kedua dieksekusi langsung sesudah systemd enable --now sukses tapi belum ready", e)
	}
	if _, e := os.Lstat(marker); !os.IsNotExist(e) {
		t.Fatal("biner dieksekusi langsung sesudah systemd enable --now sukses tapi belum ready", e)
	}
}
