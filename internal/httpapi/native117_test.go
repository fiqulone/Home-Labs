package httpapi

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestQucloudLAN117(t *testing.T) {
	in := installRequest{AppID: "qucloud", Port: 8080}
	for _, host := range []string{"", "0.0.0.0", "203.0.113.3", "127.0.0.1", "192.168.1.8"} {
		t.Setenv("HL_PANEL_LAN_IP", host)
		origin, _ := in.qucloudOrigin()
		addr := qucloudLAN(origin, 8080)
		if host == "192.168.1.8" {
			if addr != "192.168.1.8:8080" {
				t.Fatal(addr)
			}
		} else if addr != "" {
			t.Fatal(addr)
		}
	}
	in.AccessMode = "https"
	in.Domain = "cloud.example.org"
	origin, _ := in.qucloudOrigin()
	if qucloudLAN(origin, 8080) != "" || in.nativeHost() != "127.0.0.1" {
		t.Fatal(origin)
	}
}

func TestNativeActivity117(t *testing.T) {
	m, home, state := nativeModule(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	if err := os.Mkdir(home+"/qucloud", 0700); err != nil {
		t.Fatal(err)
	}
	atomicWrite(state+"/installed-qucloud", obj{"id": "qucloud", "job": "old", "native": true, "port": srv.Listener.Addr().(*net.TCPAddr).Port, "inode": identity(home + "/qucloud").Ino})
	atomicWrite(state+"/job-old", obj{"app": "qucloud", "kind": "deployment", "state": "ready"})
	m.addDeployment(obj{"name": "jellyfin", "ok": true, "at": 1})
	m.importNativeHistory()
	m.importNativeHistory()
	if rows := m.history(); len(rows) != 2 || rows[0]["name"] != "qucloud" || rows[1]["name"] != "jellyfin" {
		t.Fatal(rows)
	}
	if rows := m.activeNative(context.Background()); len(rows) != 1 || rows[0]["native"] != true {
		t.Fatal(rows)
	}
	srv.Close()
	if len(m.activeNative(context.Background())) != 0 || len(m.history()) != 2 {
		t.Fatal("status setelah berhenti")
	}
	for i := 0; i < 25; i++ {
		m.addDeployment(obj{"name": "vpnmanager", "ok": false, "at": i})
	}
	if rows := m.history(); len(rows) != 20 || rows[0]["ok"] != false {
		t.Fatal(rows)
	}
}
