package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestNativePortReserved90(t *testing.T) {
	m, home, state := nativeModule(t)
	bin := fakeNative(t, state, "wgdash", "if [ \"$1\" = passwd ]; then mkdir -p \"$WG_DIR\"; cat > \"$WG_DIR/password\"; exit 0; fi\nexec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"WG_LISTEN\"].split(\":\")[1])),http.server.SimpleHTTPRequestHandler).serve_forever()'\n")
	t.Setenv("HL_NETWORK_SERVER_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "networkserver", Port: 18788, InitialPassword: "admin-network-1"}
	call := func(path string) (int, obj) {
		b, _ := json.Marshal(in)
		r := httptest.NewRequest("POST", "/_core/deployments"+path, bytes.NewReader(b))
		w := httptest.NewRecorder()
		m.deploy(w, r)
		var reply obj
		json.Unmarshal(w.Body.Bytes(), &reply)
		return w.Code, reply
	}
	m.reserved = map[string]bool{"18788/tcp": true}
	if code, _ := call("/validate"); code != 409 {
		t.Fatal("validate native menerima port yang sedang direservasi job lain", code)
	}
	delete(m.reserved, "18788/tcp")
	code, reply := call("/validate")
	if code != 200 {
		t.Fatal("validate native sah ditolak", code, reply)
	}
	in.PlanID = reply["planId"].(string)
	m.reserved["18788/tcp"] = true
	if code, _ := call(""); code != 409 {
		t.Fatal("deploy native menerima port yang sedang direservasi job lain", code)
	}
	delete(m.reserved, "18788/tcp")
	code, reply = call("")
	if code != 200 {
		t.Fatal("plan native terbakar oleh konflik port atau deploy sah ditolak", code, reply)
	}
	job := reply["jobId"].(string)
	done := false
	for range 200 {
		var row obj
		if readJSON(m.dir+"/job-"+job, &row) && row["state"] != "running" {
			if row["state"] != "ready" {
				t.Fatal("job", row)
			}
			done = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !done {
		t.Fatal("job timeout")
	}
	released := false
	for range 100 {
		m.lock.Lock()
		released = !m.reserved["18788/tcp"]
		m.lock.Unlock()
		if released {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !released {
		t.Fatal("reservasi port native tidak dilepas sesudah job selesai")
	}
	if pid, e := os.ReadFile(home + "/networkserver/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}
