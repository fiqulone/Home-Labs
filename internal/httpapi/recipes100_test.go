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

func TestRecipeLifecycleAll100(t *testing.T) {
	realDocker, _ := exec.LookPath("docker")
	if realDocker == "" {
		t.Skip("docker CLI tidak ada untuk compose config nyata")
	}
	ids := make([]string, 0, len(templates))
	for id := range templates {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) != 25 {
		t.Fatal("jumlah resep", len(ids), ids)
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			spec := templates[id]
			for _, mapping := range spec.Ports {
				parts := strings.Split(mapping, ":")
				fixed, _ := strconv.Atoi(parts[0])
				if strings.HasSuffix(parts[1], "/udp") {
					c, e := net.ListenPacket("udp4", "127.0.0.1:"+parts[0])
					if e != nil {
						t.Skipf("port tetap UDP %d dipakai proses lain", fixed)
					}
					c.Close()
				}
				if strings.HasSuffix(parts[1], "/tcp") {
					l, e := net.Listen("tcp", "127.0.0.1:"+parts[0])
					if e != nil {
						t.Skipf("port tetap TCP %d dipakai proses lain", fixed)
					}
					l.Close()
				}
			}
			state, home := t.TempDir(), t.TempDir()
			if os.WriteFile(state+"/account", []byte("pending"), 0600) != nil || Register(state, home) != nil || os.Mkdir(state+"/recipes", 0700) != nil || os.Mkdir(state+"/bin", 0700) != nil {
				t.Fatal("register")
			}
			pins := pinSet{Arch: runtime.GOARCH, Images: map[string]string{}, Values: map[string]string{}}
			names := []string{}
			for name, s := range spec.Services {
				names = append(names, name)
				pins.Images[s.Image] = s.Image[:strings.LastIndex(s.Image, ":")] + "@" + availablePins[s.Image][runtime.GOARCH]
				for key, value := range s.Env {
					if !strings.HasPrefix(value, "$") {
						continue
					}
					pins.Values[value] = "nilai100"
					if strings.Contains(key, "EMAIL") {
						pins.Values[value] = "admin@example.id"
					}
					if strings.Contains(key, "HOST") {
						pins.Values[value] = "127.0.0.1"
					}
				}
			}
			sort.Strings(names)
			if atomicWrite(state+"/recipes/"+id+".lock", pins) != nil {
				t.Fatal("lock")
			}
			port := 0
			for port == 0 {
				listener, e := net.Listen("tcp", "127.0.0.1:0")
				if e != nil {
					t.Fatal(e)
				}
				port = listener.Addr().(*net.TCPAddr).Port
				listener.Close()
				for _, mapping := range spec.Ports {
					if strconv.Itoa(port) == strings.Split(mapping, ":")[0] {
						port = 0
					}
				}
			}
			marker := state + "/running100"
			listen := ""
			if connectorPath(id) != "" {
				listen = "/usr/bin/python3 -c 'from http.server import BaseHTTPRequestHandler,HTTPServer\nclass H(BaseHTTPRequestHandler):\n def do_GET(self): self.send_response(200); self.end_headers(); self.wfile.write(b\"ok\")\n def log_message(self,*a): pass\nHTTPServer((\"127.0.0.1\"," + strconv.Itoa(port) + "),H).serve_forever()' & echo $! > " + state + "/listener100.pid\n"
			}
			script := "#!/bin/sh\necho \"$@\" >> " + state + "/compose100.log\ncase \" $* \" in\n*\" up \"*) /usr/bin/touch " + marker + "\n" + listen + " ;;\n*\" down \"*) /bin/rm -f " + marker + "; test ! -f " + state + "/listener100.pid || kill $(cat " + state + "/listener100.pid) 2>/dev/null; /bin/rm -f " + state + "/listener100.pid ;;\nesac\ntest -f compose.yaml\n"
			if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
				t.Fatal("docker palsu")
			}
			t.Cleanup(func() {
				if data, e := os.ReadFile(state + "/listener100.pid"); e == nil {
					if pid, e := strconv.Atoi(strings.TrimSpace(string(data))); e == nil {
						if process, e := os.FindProcess(pid); e == nil {
							process.Kill()
						}
					}
				}
			})
			t.Setenv("HL_DOCKER_SOCKET", state+"/docker.sock")
			t.Setenv("PATH", state+"/bin")
			mux := http.NewServeMux()
			m := (&auth{dir: state}).modules(mux, "localhost", home)
			dir := m.appDir(id)
			containerIDs := map[string]string{}
			states := map[string]string{}
			for i, name := range names {
				containerIDs[name] = strings.Repeat(string(rune('a'+i)), 64)
				states[name] = "running"
			}
			m.engine = func(_ context.Context, verb, path string) ([]byte, error) {
				if path == "/_ping" {
					return []byte("OK"), nil
				}
				if _, e := os.Lstat(marker); e != nil {
					return json.Marshal([]container{})
				}
				if verb == "POST" {
					for name, cid := range containerIDs {
						if strings.Contains(path, cid) {
							if strings.HasSuffix(path, "/stop") {
								states[name] = "exited"
							} else {
								states[name] = "running"
							}
						}
					}
					return nil, nil
				}
				if path != "/containers/json?all=true" {
					for name, cid := range containerIDs {
						if strings.Contains(path, cid) {
							mounts := []volumeBind{}
							for i, target := range spec.Services[name].Data {
								source := dir + "/data/" + name
								if i > 0 {
									source += "-" + strconv.Itoa(i)
								}
								mounts = append(mounts, volumeBind{source, target, "bind", 0})
							}
							return json.Marshal(obj{"Id": cid, "Config": obj{"Labels": map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": name}}, "HostConfig": obj{"RestartPolicy": obj{"Name": "no"}}, "State": obj{"Status": states[name], "Health": obj{"Status": "healthy"}}, "Mounts": mounts})
						}
					}
					return nil, &engineError{Status: 404}
				}
				rows := []container{}
				for _, name := range names {
					rows = append(rows, container{ID: containerIDs[name], Names: []string{"/homelabs-" + id + "-" + name + "-1"}, State: states[name], Labels: map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": name}})
				}
				return json.Marshal(rows)
			}
			extra := ""
			if id == "paperlessngx" {
				extra = `,"initialPassword":"kata-sandi-awal-100"`
			}
			call := func(path, key string) obj {
				t.Helper()
				req := httptest.NewRequest("POST", "/_core/deployments"+path, strings.NewReader(`{"appId":"`+id+`","port":`+strconv.Itoa(port)+`,"planId":"`+key+`"`+extra+`}`))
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
			deadline := time.Now().Add(60 * time.Second)
			for time.Now().Before(deadline) {
				if readJSON(state+"/job-"+job, &row) && row["state"] != "running" {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			if row["state"] != "ready" || !m.owned(id) {
				t.Fatal("pasang", row)
			}
			var plan resumePlan
			if !readJSON(state+"/resume-"+id, &plan) || len(plan.Services) != len(spec.Services) || len(plan.Order) != len(spec.Services) {
				t.Fatal("resume", plan)
			}
			for name, s := range plan.Services {
				if s.ID != containerIDs[name] || !s.Enabled || identity(s.Source).Ino == 0 || s.Inode != identity(s.Source).Ino {
					t.Fatal("bind", name, s)
				}
				for _, extraBind := range s.Extra {
					if identity(extraBind.Source).Ino == 0 || extraBind.Inode != identity(extraBind.Source).Ino {
						t.Fatal("bind tambahan", name, extraBind)
					}
				}
				if os.WriteFile(s.Source+"/bukti100", []byte(id+"/"+name), 0600) != nil {
					t.Fatal("data", name)
				}
			}
			cmd := exec.Command(realDocker, "compose", "--project-name", "homelabs-"+id, "-f", "compose.yaml", "config", "--format", "json")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+os.Getenv("PATH"))
			out, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatal("compose config nyata", e, string(out))
			}
			var rendered struct {
				Services map[string]struct {
					Image   string
					Volumes []struct {
						Source, Target, Type string
					}
					Ports []struct {
						Published string
						Target    int
					}
				}
			}
			if json.Unmarshal(out, &rendered) != nil || len(rendered.Services) != len(spec.Services) {
				t.Fatal("compose ter-render", string(out))
			}
			for name, service := range rendered.Services {
				if !pinned.MatchString(service.Image) || len(service.Volumes) != len(spec.Services[name].Data) {
					t.Fatal("layanan ter-render", name, service)
				}
				for i, volume := range service.Volumes {
					if volume.Type != "bind" || volume.Target != spec.Services[name].Data[i] || !strings.HasPrefix(volume.Source, dir+"/data/") {
						t.Fatal("bind ter-render", name, volume)
					}
				}
			}
			published := map[string]bool{}
			for _, service := range rendered.Services {
				for _, p := range service.Ports {
					published[p.Published] = true
				}
			}
			if !published[strconv.Itoa(port)] {
				t.Fatal("port utama tidak ter-render", published)
			}
			for _, mapping := range spec.Ports {
				if !published[strings.Split(mapping, ":")[0]] {
					t.Fatal("port tetap tidak ter-render", mapping, published)
				}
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
			log, _ := os.ReadFile(state + "/compose100.log")
			for _, want := range []string{"config -q", "pull", "up -d --wait", "down"} {
				if !strings.Contains(string(log), want) {
					t.Fatal("urutan compose", want, string(log))
				}
			}
			t.Log(id, "pasang siap, compose config nyata, lepas 204, residu nol")
		})
	}
}
