package httpapi

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

//go:embed recipes.json
var templateBytes []byte

//go:embed digests.json
var digestBytes []byte
var availablePins = func() map[string]map[string]string {
	var data map[string]map[string]string
	if json.Unmarshal(digestBytes, &data) != nil {
		panic("digests")
	}
	return data
}()

type component struct {
	Image                  string
	Data, Command, Depends []string
	Env                    map[string]string
}
type templateApp struct {
	Port          int
	Note          string
	Database, UDP bool
	Ports         []string
	Services      map[string]component
}
type pinSet struct {
	Arch           string
	Images, Values map[string]string
}

var templates = func() map[string]templateApp {
	var x map[string]templateApp
	if json.Unmarshal(templateBytes, &x) != nil {
		panic("recipes")
	}
	return x
}()
var dbFolders = map[string]string{"mariadb": "MariaDB", "mysql": "MySQL", "postgresql": "PostgreSQL", "mongodb": "MongoDB", "redis": "Redis"}

func (m *module) appDir(id string) string {
	if n, ok := dbFolders[id]; ok {
		return m.home + "/database/" + n
	}
	return m.home + "/" + id
}

var envValue = regexp.MustCompile("^[a-zA-Z0-9_+=@./:-]+$")

func (m *module) locks(id string) (pinSet, bool) {
	var pins pinSet
	t, ok := templates[id]
	if !ok {
		return pins, false
	}
	file := m.dir + "/recipes/" + id + ".lock"
	if _, err := os.Lstat(file); os.IsNotExist(err) && os.Getenv("HL_CATALOG") != "0" {
		pins = pinSet{Arch: runtime.GOARCH, Images: map[string]string{}}
		for _, s := range t.Services {
			pins.Images[s.Image] = s.Image[:strings.LastIndex(s.Image, ":")] + "@" + availablePins[s.Image][runtime.GOARCH]
		}
	} else if !readJSON(file, &pins) {
		return pins, false
	}
	if pins.Arch != runtime.GOARCH {
		return pins, false
	}
	for _, s := range t.Services {
		ref := s.Image
		image := pins.Images[ref]
		if image == "" && strings.HasPrefix(ref, "ghcr.io/linuxserver/") {
			old := strings.Replace(ref, "ghcr.io/", "lscr.io/", 1)
			if pins.Images[old] != "" {
				image = pins.Images[old]
				pins.Images[ref] = image
				ref = old
			}
		}
		if !pinned.MatchString(image) || !strings.HasPrefix(image, ref[:strings.LastIndex(ref, ":")]+"@") {
			return pins, false
		}
		for _, v := range s.Env {
			if strings.HasPrefix(v, "$") && (!envValue.MatchString(pins.Values[v]) || len(pins.Values[v]) > 8192) {
				return pins, false
			}
		}
	}
	return pins, true
}

var installPassword = regexp.MustCompile("^[!-~]{12,128}$")
var secretToken = regexp.MustCompile(`@\{([a-z]+)\}`)

const dbInitScript = "#!/bin/sh\nset -eu\npsql -v ON_ERROR_STOP=1 --username postgres --dbname postgres <<'EOSQL'\n\\getenv app_password APP_DB_PASSWORD\nCREATE ROLE app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD :'app_password';\nCREATE DATABASE app OWNER app;\nREVOKE CONNECT, TEMPORARY ON DATABASE app FROM PUBLIC;\nREVOKE CONNECT, TEMPORARY ON DATABASE postgres FROM PUBLIC;\nREVOKE CONNECT, TEMPORARY ON DATABASE template1 FROM PUBLIC;\nGRANT CONNECT, TEMPORARY ON DATABASE app TO app;\nEOSQL\n"

func initialPasswordApp(id string) bool {
	return id == "paperlessngx" || id == "filebrowserquantum" || id == "vaultwarden"
}

func (in *installRequest) expand(id string, pins pinSet, real bool) (recipe, bool) {
	t := templates[id]
	if in.InitialPassword != "" && (!initialPasswordApp(id) || !installPassword.MatchString(in.InitialPassword) || strings.Contains(in.InitialPassword, "$")) {
		return recipe{}, false
	}
	main := t.Services["app"]
	secrets := map[string]string{}
	resolve := func(v string) string {
		if initialPasswordApp(id) && v == "@admin" && in.InitialPassword != "" {
			return in.InitialPassword
		}
		if strings.HasPrefix(v, "$") {
			return pins.Values[v]
		}
		if !real {
			return v
		}
		secret := func(name string) string {
			if secrets[name] == "" {
				secrets[name] = rand.Text() + rand.Text()
			}
			return secrets[name]
		}
		if strings.HasPrefix(v, "@") && !strings.Contains(v, "{") {
			return secret(v)
		}
		return secretToken.ReplaceAllStringFunc(v, func(token string) string {
			return secret("@" + secretToken.FindStringSubmatch(token)[1])
		})
	}
	in.services = obj{}
	in.configs = nil
	in.details = nil
	in.bindings = []int{in.Port}
	in.udp = nil
	if t.UDP {
		in.bindings = nil
		in.udp = []int{in.Port}
	}
	for n, s := range t.Services {
		row := obj{"image": pins.Images[s.Image], "restart": "no", "security_opt": []string{"no-new-privileges=true"}}
		env := map[string]string{}
		for k, v := range s.Env {
			env[k] = resolve(v)
		}
		probe := ""
		switch {
		case n == "database":
			probe = "pg_isready -h 127.0.0.1 -U app -d app"
			row["configs"] = []obj{{"source": "db-init", "target": "/docker-entrypoint-initdb.d/10-app.sh", "mode": 292}}
			in.configs = obj{"db-init": obj{"content": dbInitScript}}
		case id == "postgresql":
			probe = "pg_isready -h 127.0.0.1 -U postgres"
		case id == "mysql":
			probe = "mysqladmin ping -h 127.0.0.1 -uroot -p\"$$MYSQL_ROOT_PASSWORD\" --silent"
		case id == "mariadb":
			probe = "healthcheck.sh --connect --innodb_initialized"
		case id == "mongodb":
			probe = "mongosh --quiet \"mongodb://admin:$$MONGO_INITDB_ROOT_PASSWORD@127.0.0.1:27017/?authSource=admin&serverSelectionTimeoutMS=15000\" --eval 'db.adminCommand({ping:1}).ok' | grep -q 1"
		case id == "qbittorrent":
			t.Port = in.Port
			env["WEBUI_PORT"] = strconv.Itoa(in.Port)
		case id == "redis":
			env["REDISCLI_AUTH"] = resolve("@root")
			probe = "redis-cli ping | grep -q PONG"
		case n == "redis":
			env["REDISCLI_AUTH"] = resolve("@redis")
			probe = "redis-cli ping | grep -q PONG"
		}
		if probe != "" {
			row["healthcheck"] = obj{"test": []string{"CMD-SHELL", probe}, "interval": "5s", "timeout": "4s", "start_period": "30s", "retries": 24}
		}
		if id == "mongodb" {
			row["healthcheck"] = obj{"test": []string{"CMD-SHELL", probe}, "interval": "15s", "timeout": "45s", "start_period": "90s", "retries": 8}
		}
		if id == "mysql" {
			row["healthcheck"] = obj{"test": []string{"CMD-SHELL", probe}, "interval": "10s", "timeout": "10s", "start_period": "60s", "retries": 30}
		}
		if id == "paperlessngx" && n == "app" {
			row["healthcheck"] = obj{"test": []string{"CMD", "curl", "-fsSL", "--max-time", "30", "http://127.0.0.1:8000/"}, "interval": "20s", "timeout": "35s", "start_period": "900s", "retries": 10}
		}
		if id == "pihole" {
			row["healthcheck"] = obj{"test": []string{"CMD-SHELL", "dig +time=4 +tries=1 +short @127.0.0.1 pi.hole A | grep -q ."}, "interval": "15s", "timeout": "12s", "start_period": "60s", "retries": 12}
		}
		if len(env) > 0 {
			row["environment"] = env
		}
		if len(s.Command) > 0 {
			cmd := []string{}
			for _, v := range s.Command {
				cmd = append(cmd, resolve(v))
			}
			row["command"] = cmd
		}
		if len(s.Depends) > 0 {
			deps := dependencyRules{}
			for _, name := range s.Depends {
				condition := "service_started"
				if name == "database" || name == "redis" {
					condition = "service_healthy"
				}
				deps[name] = map[string]string{"condition": condition}
			}
			row["depends_on"] = deps
		}
		mounts := []obj{}
		for i, path := range s.Data {
			src := "./data/" + n
			if i > 0 {
				src += "-" + strconv.Itoa(i)
			}
			mounts = append(mounts, bindData(src, path)[0])
		}
		row["volumes"] = mounts
		ports := []string{}
		if n == "app" {
			proto := "tcp"
			if t.UDP {
				proto = "udp"
			}
			ports = append(ports, fmt.Sprintf("127.0.0.1:%d:%d/%s", in.Port, t.Port, proto))
		}
		for _, mapping := range t.Ports {
			a := strings.Split(mapping, ":")
			name := "app"
			if len(a) == 3 {
				name = a[2]
			}
			if name != n {
				continue
			}
			p, _ := strconv.Atoi(a[0])
			if p == in.Port {
				return recipe{}, false
			}
			ports = append(ports, "127.0.0.1:"+a[0]+":"+a[1])
			if strings.HasSuffix(a[1], "/udp") {
				in.udp = append(in.udp, p)
			} else if strings.HasSuffix(a[1], "/tcp") {
				in.bindings = append(in.bindings, p)
			}
		}
		if len(ports) > 0 {
			row["ports"] = ports
		}
		in.services[n] = row
		in.details = append(in.details, n+" · "+pins.Images[s.Image]+" · "+strings.Join(s.Data, ", ")+" · "+strings.Join(ports, ", "))
	}
	sort.Strings(in.details)
	_, ok := order(in.services)
	return recipe{pins.Images[main.Image], t.Port, main.Data[0]}, ok
}
func prepareData(dir string, spec obj) bool {
	for _, raw := range spec["services"].(obj) {
		for _, mount := range raw.(obj)["volumes"].([]obj) {
			if filepath.IsAbs(mount["source"].(string)) {
				continue
			}
			path := filepath.Join(dir, mount["source"].(string))
			if path == dir+"/data" {
				continue
			}
			if filepath.Dir(path) != dir+"/data" || os.Mkdir(path, 0700) != nil {
				return false
			}
		}
	}
	return syncDir(dir+"/data") == nil
}

type volumeBind struct {
	Source, Destination, Type string
	Inode                     uint64
}

func validBinds(s resumeService, actual []volumeBind) bool {
	expected := append([]volumeBind{{s.Source, s.Target, "bind", s.Inode}}, s.Extra...)
	if len(expected) != len(actual) {
		return false
	}
	for _, x := range expected {
		found := false
		for _, y := range actual {
			if x.Source == y.Source && x.Destination == y.Destination && y.Type == "bind" {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}
