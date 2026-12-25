package httpapi

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDeployment(t *testing.T) {
	state, home := t.TempDir(), t.TempDir()
	os.WriteFile(state+"/account", []byte("pending"), 0600)
	if e := Register(state, home); e != nil {
		t.Fatal(e)
	}
	socket := state + "/docker.sock"
	t.Setenv("HL_DOCKER_SOCKET", socket)
	os.Mkdir(state+"/recipes", 0700)
	atomicWrite(state+"/recipes/jellyfin.json", recipe{Image: "sample@sha256:" + strings.Repeat("a", 64), Port: 8096, Data: "/data"})
	if e := os.WriteFile(state+"/docker", []byte("#!/bin/sh\ntest -f compose.yaml\n"), 0700); e != nil {
		t.Fatal(e)
	}
	t.Setenv("PATH", state)
	mux := http.NewServeMux()
	a := auth{dir: state}
	m := a.modules(mux, "localhost", home)
	m.engine = func(context.Context, string, string) ([]byte, error) {
		return json.Marshal([]container{{ID: strings.Repeat("a", 64), Names: []string{"/app"}, State: "running", Labels: map[string]string{"com.docker.compose.project": "homelabs-jellyfin", "com.docker.compose.service": "app"}}})
	}
	port, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	num := strconv.Itoa(port.Addr().(*net.TCPAddr).Port)
	port.Close()
	repeat := true
	call := func(path, key string, status int) obj {
		req := httptest.NewRequest("POST", "/_core/deployments"+path, strings.NewReader(`{"appId":"jellyfin","port":`+num+`,"planId":"`+key+`"}`))
		req.AddCookie(&http.Cookie{Name: "hl_session", Value: "testing"})
		if key != "" && repeat {
			req.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	key := call("/validate", "", 200)["planId"].(string)
	call("", "wrong", 409)
	job := call("", key, 200)["jobId"].(string)
	if call("", key, 200)["jobId"] != job {
		t.Fatal("Pekerjaan ganda")
	}
	repeat = false
	for i := 0; i < 100; i++ {
		b, _ := os.ReadFile(filepath.Join(state, "job-"+job))
		if strings.Contains(string(b), "ready") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(m.history()) != 1 || !regular(state+"/installed-jellyfin") {
		t.Fatal(m.history())
	}
	call("", key, 409)
}
func TestCustom(t *testing.T) {
	config := "services:\n  media:\n    image: org/media@sha256:" + strings.Repeat("a", 64) + "\n    ports: ['8181:80']\n    volumes: ['./data:/data']\n"
	in := installRequest{Name: "media", Compose: config}
	if x, ok := in.custom(); !ok || x.Port != 80 || in.Port != 8181 {
		t.Fatal(x)
	}
	in.Compose += "    privileged: true\n"
	if _, ok := in.custom(); ok {
		t.Fatal("unsupported option")
	}
}
