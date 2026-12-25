package httpapi

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRecipeLifecycle99(t *testing.T) {
	realDocker, _ := exec.LookPath("docker")
	for _, id := range []string{"vaultwarden", "navidrome", "nextcloud"} {
		t.Run(id, func(t *testing.T) {
			state, home := t.TempDir(), t.TempDir()
			if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil || Register(state, home) != nil || os.Mkdir(state+"/recipes", 0700) != nil || os.Mkdir(state+"/bin", 0700) != nil {
				t.Fatal("register")
			}
			spec := templates[id]
			pins := pinSet{Arch: runtime.GOARCH, Images: map[string]string{}, Values: map[string]string{}}
			names := []string{}
			for name, s := range spec.Services {
				names = append(names, name)
				pins.Images[s.Image] = s.Image[:strings.LastIndex(s.Image, ":")] + "@" + availablePins[s.Image][runtime.GOARCH]
			}
			sort.Strings(names)
			if atomicWrite(state+"/recipes/"+id+".lock", pins) != nil {
				t.Fatal("lock")
			}
			marker := state + "/running99"
			script := "#!/bin/sh\necho \"$@\" >> " + state + "/compose99.log\ncase \" $* \" in\n*\" up \"*) /usr/bin/touch " + marker + " ;;\n*\" down \"*) /bin/rm -f " + marker + " ;;\nesac\ntest -f compose.yaml\n"
			if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
				t.Fatal("docker palsu")
			}
			t.Setenv("HL_DOCKER_SOCKET", state+"/docker.sock")
			t.Setenv("PATH", state+"/bin")
			mux := http.NewServeMux()
			m := (&auth{dir: state}).modules(mux, "localhost", home)
			m.engine = func(_ context.Context, verb, path string) ([]byte, error) {
				if path == "/_ping" {
					return []byte("OK"), nil
				}
				rows := []container{}
				if _, e := os.Lstat(marker); e == nil {
					for i, name := range names {
						rows = append(rows, container{ID: strings.Repeat(string(rune('a'+i)), 64), Names: []string{"/homelabs-" + id + "-" + name}, State: "running", Labels: map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": name}})
					}
				}
				return json.Marshal(rows)
			}
			listener, e := net.Listen("tcp", "127.0.0.1:0")
			if e != nil {
				t.Fatal(e)
			}
			port := listener.Addr().(*net.TCPAddr).Port
			listener.Close()
			call := func(path, key string) obj {
				t.Helper()
				req := httptest.NewRequest("POST", "/_core/deployments"+path, strings.NewReader(`{"appId":"`+id+`","port":`+strconv.Itoa(port)+`,"planId":"`+key+`"}`))
				req.AddCookie(&http.Cookie{Name: "hl_session", Value: "testing"})
				if key != "" {
					req.Header.Set("Idempotency-Key", key)
				}
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, req)
				if w.Code != 200 {
					t.Fatal(path, w.Code, w.Body.String())
				}
				var out obj
				if json.Unmarshal(w.Body.Bytes(), &out) != nil {
					t.Fatal(path, w.Body.String())
				}
				return out
			}
			key := call("/validate", "")["planId"].(string)
			job := call("", key)["jobId"].(string)
			var row obj
			for range 200 {
				if readJSON(state+"/job-"+job, &row) && row["state"] != "running" {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			if row["state"] != "ready" || !m.owned(id) {
				t.Fatal("pasang", row)
			}
			dir := m.appDir(id)
			var plan resumePlan
			if !readJSON(state+"/resume-"+id, &plan) || len(plan.Services) != len(spec.Services) {
				t.Fatal("resume", plan)
			}
			for name, s := range plan.Services {
				if identity(s.Source).Ino == 0 || s.Inode != identity(s.Source).Ino {
					t.Fatal("bind", name, s)
				}
				for _, extra := range s.Extra {
					if identity(extra.Source).Ino == 0 {
						t.Fatal("bind tambahan", name, extra)
					}
				}
			}
			if realDocker != "" {
				cmd := exec.Command(realDocker, "compose", "--project-name", "homelabs-"+id, "-f", "compose.yaml", "config", "-q")
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "PATH="+os.Getenv("PATH"))
				if out, e := cmd.CombinedOutput(); e != nil {
					t.Fatal("compose config nyata", e, string(out))
				}
			}
			if os.WriteFile(dir+"/data/app/bukti99", []byte(id), 0600) != nil {
				t.Fatal("data")
			}
			base := "/_core/installations/" + id
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", base+"/removal-plan", nil)
			r.AddCookie(&http.Cookie{Name: "hl_session", Value: "testing"})
			mux.ServeHTTP(w, r)
			var confirm obj
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &confirm) != nil || confirm["blocked"] != false {
				t.Fatal("rencana lepas", w.Code, w.Body.String())
			}
			r = httptest.NewRequest("DELETE", base, nil)
			r.AddCookie(&http.Cookie{Name: "hl_session", Value: "testing"})
			r.Header.Set("X-Confirm-Name", id)
			r.Header.Set("X-Confirmation-Token", confirm["confirmationToken"].(string))
			w = httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != 204 {
				t.Fatal("lepas", w.Code, w.Body.String())
			}
			for _, path := range []string{dir, state + "/installed-" + id, state + "/resume-" + id, state + "/removing-" + id, marker} {
				if _, e := os.Lstat(path); !os.IsNotExist(e) {
					t.Fatal("residu", path)
				}
			}
			log, _ := os.ReadFile(state + "/compose99.log")
			for _, want := range []string{"config -q", "pull", "up -d --wait", "down"} {
				if !strings.Contains(string(log), want) {
					t.Fatal("urutan compose", want, string(log))
				}
			}
			t.Log(id, "pasang siap, lepas 204, residu nol, data ikut terhapus, docker nyata", realDocker != "")
		})
	}
}
