package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var base = "http://127.0.0.1:8787"
var client *http.Client
var panelPass = rand.Text()
var appPass = rand.Text()
var paperPass = rand.Text()
var stateDir = "/state"
var homeDir = "/HOME"

func logf(format string, args ...any) {
	fmt.Printf("HL102 "+format+"\n", args...)
}

func req(method, path string, body any, headers map[string]string) (int, []byte, http.Header) {
	code, data, header := reqOnce(method, path, body, headers)
	if code == 401 && path != "/_core/login" && path != "/_core/setup" {
		reqOnce("POST", "/_core/login", map[string]string{"Username": "hl102", "Password": panelPass}, nil)
		return reqOnce(method, path, body, headers)
	}
	return code, data, header
}

func reqOnce(method, path string, body any, headers map[string]string) (int, []byte, http.Header) {
	var reader io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			reader = strings.NewReader(b)
		case []byte:
			reader = bytes.NewReader(b)
		default:
			data, _ := json.Marshal(b)
			reader = bytes.NewReader(data)
		}
	}
	r, e := http.NewRequest(method, base+path, reader)
	if e != nil {
		return 0, []byte(e.Error()), nil
	}
	r.Header.Set("Origin", base)
	if body != nil {
		if _, ok := body.(string); !ok {
			r.Header.Set("Content-Type", "application/json")
		}
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	res, e := client.Do(r)
	if e != nil {
		return 0, []byte(e.Error()), nil
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	return res.StatusCode, data, res.Header
}

func appReq(method, rawurl string, body io.Reader, headers map[string]string, jar *cookiejar.Jar) (int, []byte, http.Header) {
	return appReqTimeout(method, rawurl, body, headers, jar, 30*time.Second)
}

func appReqTimeout(method, rawurl string, body io.Reader, headers map[string]string, jar *cookiejar.Jar, timeout time.Duration) (int, []byte, http.Header) {
	c := &http.Client{Timeout: timeout, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	if jar != nil {
		c.Jar = jar
	}
	r, e := http.NewRequest(method, rawurl, body)
	if e != nil {
		return 0, []byte(e.Error()), nil
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	res, e := c.Do(r)
	if e != nil {
		return 0, []byte(e.Error()), nil
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	return res.StatusCode, data, res.Header
}

func jsonBody(v any) io.Reader {
	data, _ := json.Marshal(v)
	return bytes.NewReader(data)
}

var jsonHeader = map[string]string{"Content-Type": "application/json"}

func waitHTTP(rawurl string, seconds int) (int, []byte) {
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	code, body := 0, []byte{}
	for time.Now().Before(deadline) {
		code, body, _ = appReq("GET", rawurl, nil, nil, nil)
		if code >= 200 && code < 500 {
			return code, body
		}
		time.Sleep(3 * time.Second)
	}
	return code, body
}

func composeValue(id, key string) string {
	for _, dir := range []string{homeDir + "/" + id, homeDir + "/database/" + dbName(id)} {
		data, e := os.ReadFile(dir + "/compose.yaml")
		if e != nil {
			continue
		}
		var spec struct {
			Services map[string]struct {
				Environment map[string]string
				Command     []string
			}
		}
		if json.Unmarshal(data, &spec) != nil {
			continue
		}
		for _, name := range []string{"app", "database", "redis", "aria2"} {
			svc := spec.Services[name]
			if value := svc.Environment[key]; value != "" {
				return value
			}
			for i, arg := range svc.Command {
				if arg == "--"+key && i+1 < len(svc.Command) {
					return svc.Command[i+1]
				}
			}
		}
	}
	return ""
}

func dbName(id string) string {
	return map[string]string{"mariadb": "MariaDB", "mysql": "MySQL", "postgresql": "PostgreSQL", "mongodb": "MongoDB", "redis": "Redis"}[id]
}

func appDir(id string) string {
	if n := dbName(id); n != "" {
		return homeDir + "/database/" + n
	}
	return homeDir + "/" + id
}

func execOut(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
	out, e := cmd.CombinedOutput()
	return string(out), e
}

func containers() []map[string]any {
	code, body, _ := req("GET", "/_core/containers", nil, nil)
	if code != 200 {
		return nil
	}
	var rows []map[string]any
	if json.Unmarshal(body, &rows) != nil {
		return nil
	}
	return rows
}

func projectRows(id string) []map[string]any {
	rows := containers()
	if rows == nil {
		return nil
	}
	out := []map[string]any{}
	for _, row := range rows {
		if row["project"] == "homelabs-"+id {
			out = append(out, row)
		}
	}
	return out
}

func projectRemoved(id string) bool {
	rows := projectRows(id)
	if rows == nil || len(rows) != 0 {
		return false
	}
	for _, path := range []string{appDir(id), stateDir + "/installed-" + id, stateDir + "/resume-" + id, stateDir + "/removing-" + id} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return false
		}
	}
	return true
}

func waitState(id, service, state string, seconds int) bool {
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	for time.Now().Before(deadline) {
		for _, row := range projectRows(id) {
			if row["service"] == service && row["state"] == state {
				return true
			}
		}
		time.Sleep(2 * time.Second)
	}
	return false
}

func install(id string, port int) (string, string) {
	extra := map[string]any{}
	if id == "paperlessngx" {
		extra["initialPassword"] = paperPass
	}
	payload := map[string]any{"appId": id, "port": port, "planId": ""}
	for k, v := range extra {
		payload[k] = v
	}
	code, body, _ := req("POST", "/_core/deployments/validate", payload, nil)
	if code != 200 {
		return "", fmt.Sprintf("validate code=%d body=%s", code, trim(body))
	}
	var plan map[string]any
	json.Unmarshal(body, &plan)
	key, _ := plan["planId"].(string)
	if key == "" {
		return "", "validate tanpa planId " + trim(body)
	}
	payload["planId"] = key
	code, body, _ = req("POST", "/_core/deployments", payload, map[string]string{"Idempotency-Key": key})
	if code != 200 {
		return "", fmt.Sprintf("deploy code=%d body=%s", code, trim(body))
	}
	var created map[string]any
	json.Unmarshal(body, &created)
	job, _ := created["jobId"].(string)
	if job == "" {
		return "", "deploy tanpa jobId " + trim(body)
	}
	limit := 18 * time.Minute
	if id == "paperlessngx" || id == "homeassistant" {
		limit = 40 * time.Minute
	}
	deadline := time.Now().Add(limit)
	last := ""
	for time.Now().Before(deadline) {
		code, body, _ = req("GET", "/_core/jobs/"+job, nil, nil)
		if code == 200 {
			var row map[string]any
			json.Unmarshal(body, &row)
			phase := fmt.Sprint(row["state"], "/", row["phase"])
			if phase != last {
				logf("JOB id=%s %s", id, phase)
				last = phase
			}
			if row["state"] == "ready" {
				return job, ""
			}
			if row["state"] == "failed" || row["state"] == "cancelled" {
				return job, "job " + phase + " " + trim(body)
			}
		}
		time.Sleep(5 * time.Second)
	}
	return job, "job timeout"
}

func uninstall(id string) string {
	code, body, _ := req("GET", "/_core/installations/"+id+"/removal-plan", nil, nil)
	if code != 200 {
		return fmt.Sprintf("removal-plan code=%d %s", code, trim(body))
	}
	var plan map[string]any
	json.Unmarshal(body, &plan)
	if plan["blocked"] != false {
		return "removal blocked " + trim(body)
	}
	token, _ := plan["confirmationToken"].(string)
	code, body, _ = req("DELETE", "/_core/installations/"+id, nil, map[string]string{"X-Confirm-Name": id, "X-Confirmation-Token": token})
	if code != 204 {
		return fmt.Sprintf("delete code=%d %s", code, trim(body))
	}
	return ""
}

func trim(b []byte) string {
	return fmt.Sprintf("bytes=%d", len(b))
}

func dnsQuery(port int, name string) (int, error) {
	packet := []byte{0x12, 0x34, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	for _, part := range strings.Split(name, ".") {
		packet = append(packet, byte(len(part)))
		packet = append(packet, part...)
	}
	packet = append(packet, 0, 0, 1, 0, 1)
	conn, e := net.DialTimeout("udp", "127.0.0.1:"+strconv.Itoa(port), 5*time.Second)
	if e != nil {
		return 0, e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(8 * time.Second))
	if _, e = conn.Write(packet); e != nil {
		return 0, e
	}
	buf := make([]byte, 2048)
	n, e := conn.Read(buf)
	if e != nil || n < 8 {
		return 0, fmt.Errorf("dns read n=%d e=%v", n, e)
	}
	return int(buf[6])<<8 | int(buf[7]), nil
}

func redisCmd(port int, password string, cmds ...string) (string, error) {
	conn, e := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), 5*time.Second)
	if e != nil {
		return "", e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	send := func(parts ...string) (string, error) {
		var b strings.Builder
		fmt.Fprintf(&b, "*%d\r\n", len(parts))
		for _, p := range parts {
			fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(p), p)
		}
		if _, e := conn.Write([]byte(b.String())); e != nil {
			return "", e
		}
		buf := make([]byte, 4096)
		n, e := conn.Read(buf)
		return string(buf[:n]), e
	}
	out, e := send("AUTH", password)
	if e != nil || !strings.Contains(out, "+OK") {
		return out, fmt.Errorf("auth %v", e)
	}
	var all strings.Builder
	for _, c := range cmds {
		out, e = send(strings.Fields(c)...)
		all.WriteString(out)
		if e != nil {
			return all.String(), e
		}
	}
	return all.String(), nil
}

func mongoRetry(pass string) (string, error) {
	var out string
	var e error
	for attempt := 0; attempt < 12; attempt++ {
		out, e = execOut("docker", "exec", "homelabs-mongodb-app-1", "mongosh", "--quiet", "mongodb://admin:"+pass+"@127.0.0.1:27017/?authSource=admin&serverSelectionTimeoutMS=15000", "--eval", "db.getSiblingDB('hl102').t.insertOne({v:'nilai102'}); print(db.getSiblingDB('hl102').t.findOne().v)")
		if e == nil && strings.Contains(out, "nilai102") {
			return out, nil
		}
		time.Sleep(10 * time.Second)
	}
	return out, e
}

func qbtLogRetry() string {
	for attempt := 0; attempt < 12; attempt++ {
		if out, e := execOut("docker", "logs", "homelabs-qbittorrent-app-1"); e == nil {
			if m := regexp.MustCompile(`temporary password is provided for this session: (\S+)`).FindStringSubmatch(out); m != nil {
				return m[1]
			}
		}
		time.Sleep(5 * time.Second)
	}
	return ""
}

//go:embed testdata/ocr107.png
var ocrSource []byte

type paperDocs struct {
	Results []struct {
		ID      int
		Content string
	}
}

func (docs paperDocs) matchingID() int {
	for _, doc := range docs.Results {
		text := strings.Join(strings.Fields(strings.ToUpper(doc.Content)), " ")
		if strings.Contains(text, "HOME LABS") {
			return doc.ID
		}
	}
	return 0
}

func registrationDisabled(body []byte) bool {
	var cfg struct {
		SignupsAllowed *bool
		Settings       struct{ DisableUserRegistration *bool }
	}
	if json.Unmarshal(body, &cfg) != nil {
		return false
	}
	if disabled := cfg.Settings.DisableUserRegistration; disabled != nil {
		return *disabled && (cfg.SignupsAllowed == nil || !*cfg.SignupsAllowed)
	}
	return cfg.SignupsAllowed != nil && !*cfg.SignupsAllowed
}

func signupRejected(code int, body []byte) bool {
	var reply struct{ Message string }
	return code == 400 && json.Unmarshal(body, &reply) == nil && strings.HasPrefix(strings.ToLower(reply.Message), "registration not allowed")
}

var paperDocumentID int

func paperAfterStart(root string) (string, bool) {
	if paperDocumentID <= 0 {
		return "no original document ID", false
	}
	code, _ := waitHTTP(root+"/", 900)
	if code != 200 {
		return fmt.Sprintf("root=%d", code), false
	}
	tcode, body, _ := appReqTimeout("POST", root+"/api/token/", jsonBody(map[string]string{"username": "admin", "password": paperPass}), jsonHeader, nil, 120*time.Second)
	var tok struct{ Token string }
	if tcode != 200 || json.Unmarshal(body, &tok) != nil || tok.Token == "" {
		return fmt.Sprintf("token=%d", tcode), false
	}
	h := map[string]string{"Authorization": "Token " + tok.Token}
	scode, results, _ := appReqTimeout("GET", root+"/api/documents/?query=HOME", nil, h, nil, 120*time.Second)
	var indexed paperDocs
	if scode != 200 || json.Unmarshal(results, &indexed) != nil || indexed.matchingID() != paperDocumentID {
		return fmt.Sprintf("search=%d persisted=false", scode), false
	}
	path := fmt.Sprintf("%s/api/documents/%d/download/?original=true", root, paperDocumentID)
	dcode, original, _ := appReqTimeout("GET", path, nil, h, nil, 120*time.Second)
	same := bytes.Equal(original, ocrSource)
	return fmt.Sprintf("root=%d persisted=true download=%d original=%v", code, dcode, same), dcode == 200 && same
}

func functionProbe(id string, port int) (string, bool) {
	root := "http://127.0.0.1:" + strconv.Itoa(port)
	switch id {
	case "vaultwarden":
		code, body := waitHTTP(root+"/alive", 120)
		if code != 200 {
			return fmt.Sprintf("alive code=%d %s", code, trim(body)), false
		}
		code, body, _ = appReq("GET", root+"/api/config", nil, nil, nil)
		jar, _ := cookiejar.New(nil)
		token := composeValue(id, "ADMIN_TOKEN")
		form := url.Values{"token": {token}}
		acode, _, _ := appReq("POST", root+"/admin", strings.NewReader(form.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, jar)
		ucode, ubody, _ := appReq("GET", root+"/admin/users", nil, nil, jar)
		var users []json.RawMessage
		hidden := registrationDisabled(body)
		email := strings.ToLower(rand.Text()) + "@example.invalid"
		rcode, response, _ := appReq("POST", root+"/identity/accounts/register/send-verification-email", jsonBody(map[string]string{"email": email, "name": "Guest"}), jsonHeader, nil)
		disabled := composeValue(id, "SIGNUPS_ALLOWED") == "false" && signupRejected(rcode, response)
		verified := json.Unmarshal(ubody, &users) == nil && users != nil
		return fmt.Sprintf("alive=200 config=%d registrationHidden=%v signup=%d denied=%v adminPost=%d adminUsers=%d list=%v", code, hidden, rcode, disabled, acode, ucode, verified), code == 200 && disabled && token != "" && acode == 200 && ucode == 200 && verified
	case "navidrome":
		code, _ := waitHTTP(root+"/", 120)
		if code != 200 {
			return fmt.Sprintf("root code=%d", code), false
		}
		acode, abody, _ := appReq("POST", root+"/auth/createAdmin", jsonBody(map[string]string{"username": "hl102", "password": appPass}), jsonHeader, nil)
		lcode, lbody, _ := appReq("POST", root+"/auth/login", jsonBody(map[string]string{"username": "hl102", "password": appPass}), jsonHeader, nil)
		pcode, pbody, _ := appReq("GET", root+"/rest/ping.view?u=hl102&p="+url.QueryEscape(appPass)+"&v=1.16.1&c=hl102&f=json", nil, nil, nil)
		return fmt.Sprintf("createAdmin=%d %s login=%d token=%v ping=%d ok=%v", acode, trim(abody), lcode, strings.Contains(string(lbody), "token"), pcode, strings.Contains(string(pbody), `"status":"ok"`)), lcode == 200 && strings.Contains(string(pbody), `"status":"ok"`)
	case "uptimekuma":
		code, body := waitHTTP(root+"/", 180)
		ecode, ebody, _ := appReq("GET", root+"/api/entry-page", nil, nil, nil)
		return fmt.Sprintf("root=%d kuma=%v entry=%d %s", code, strings.Contains(string(body), "Uptime Kuma"), ecode, trim(ebody)), code == 200 && strings.Contains(string(body), "Uptime Kuma")
	case "adguardhome":
		code, _ := waitHTTP(root+"/", 120)
		jar, _ := cookiejar.New(nil)
		conf := map[string]any{"web": map[string]any{"ip": "0.0.0.0", "port": 3000}, "dns": map[string]any{"ip": "0.0.0.0", "port": 53}, "username": "hl102", "password": appPass}
		ccode, cbody, _ := appReq("POST", root+"/control/install/configure", jsonBody(conf), jsonHeader, jar)
		lcode, _, _ := appReq("POST", root+"/control/login", jsonBody(map[string]string{"name": "hl102", "password": appPass}), jsonHeader, jar)
		scode, sbody, _ := appReq("GET", root+"/control/status", nil, nil, jar)
		rcode, _, _ := appReq("POST", root+"/control/rewrite/add", jsonBody(map[string]string{"domain": "hl102.local", "answer": "1.2.3.4"}), jsonHeader, jar)
		answers, derr := dnsQuery(1053, "hl102.local")
		return fmt.Sprintf("root=%d configure=%d %s login=%d status=%d running=%v rewrite=%d dnsAnswers=%d dnsErr=%v", code, ccode, trim(cbody), lcode, scode, strings.Contains(string(sbody), `"running":true`), rcode, answers, derr), scode == 200 && answers >= 1
	case "syncthing":
		code, _ := waitHTTP(root+"/", 120)
		var data []byte
		var e error
		filepath.Walk(appDir(id)+"/data", func(path string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() && info.Name() == "config.xml" && data == nil {
				data, e = os.ReadFile(path)
			}
			return nil
		})
		if data == nil {
			return fmt.Sprintf("root=%d config tidak ditemukan err=%v", code, e), false
		}
		m := regexp.MustCompile(`<apikey>([^<]+)</apikey>`).FindSubmatch(data)
		if m == nil {
			return "apikey tidak ditemukan", false
		}
		h := map[string]string{"X-API-Key": string(m[1]), "Content-Type": "application/json"}
		scode, sbody, _ := appReq("GET", root+"/rest/system/status", nil, h, nil)
		folder := map[string]any{"id": "hl102", "label": "hl102", "path": "/var/syncthing/hl102", "type": "sendreceive"}
		fcode, fbody, _ := appReq("POST", root+"/rest/config/folders", jsonBody(folder), h, nil)
		gcode, gbody, _ := appReq("GET", root+"/rest/config/folders/hl102", nil, h, nil)
		var status struct{ MyID string }
		var saved struct{ ID string }
		hasID := json.Unmarshal(sbody, &status) == nil && status.MyID != ""
		matches := json.Unmarshal(gbody, &saved) == nil && saved.ID == "hl102"
		return fmt.Sprintf("root=%d status=%d myID=%v folderPost=%d %s folderGet=%d id=%v", code, scode, hasID, fcode, trim(fbody), gcode, matches), scode == 200 && hasID && fcode >= 200 && fcode < 300 && gcode == 200 && matches
	case "redis":
		password := composeValue(id, "requirepass")
		out, e := redisCmd(port, password, "PING", "SET hl102 nilai102", "GET hl102")
		return fmt.Sprintf("redis=%s err=%v", trim([]byte(out)), e), e == nil && strings.Contains(out, "PONG") && strings.Contains(out, "nilai102")
	case "postgresql":
		pass := composeValue(id, "POSTGRES_PASSWORD")
		out, e := execOut("docker", "exec", "-e", "PGPASSWORD="+pass, "homelabs-postgresql-app-1", "psql", "-U", "postgres", "-v", "ON_ERROR_STOP=1", "-tAc", "create table hl102(v text); insert into hl102 values('nilai102'); select v from hl102;")
		return fmt.Sprintf("psql=%s err=%v", trim([]byte(out)), e), e == nil && strings.Contains(out, "nilai102")
	case "adminer":
		code, body := waitHTTP(root+"/", 120)
		return fmt.Sprintf("root=%d adminer=%v loginForm=%v", code, strings.Contains(string(body), "Adminer"), strings.Contains(string(body), "auth[driver]")), code == 200 && strings.Contains(string(body), "Adminer")
	case "gitea":
		code, body := waitHTTP(root+"/api/v1/version", 300)
		out, e := execOut("docker", "exec", "-u", "git", "homelabs-gitea-app-1", "gitea", "admin", "user", "create", "--username", "hl102", "--password", appPass, "--email", "hl102@example.id", "--admin")
		jar, _ := cookiejar.New(nil)
		_ = jar
		h := map[string]string{"Authorization": "Basic " + basicAuth("hl102", appPass), "Content-Type": "application/json"}
		ucode, ubody, _ := appReq("GET", root+"/api/v1/user", nil, h, nil)
		rcode, rbody, _ := appReq("POST", root+"/api/v1/user/repos", jsonBody(map[string]any{"name": "hl102", "private": true}), h, nil)
		return fmt.Sprintf("version=%d %s createAdmin err=%v %s user=%d %s repo=%d %s", code, trim(body), e, trim([]byte(out)), ucode, trim(ubody), rcode, trim(rbody)), ucode == 200 && rcode == 201
	case "jellyfin":
		code, body := waitHTTP(root+"/System/Info/Public", 240)
		if code != 200 {
			return fmt.Sprintf("info code=%d %s", code, trim(body)), false
		}
		ucode, ubody := waitHTTP(root+"/Startup/User", 300)
		appReq("POST", root+"/Startup/Configuration", jsonBody(map[string]any{"UICulture": "id", "MetadataCountryCode": "ID", "PreferredMetadataLanguage": "id"}), jsonHeader, nil)
		pcode, pbody, _ := appReq("POST", root+"/Startup/User", jsonBody(map[string]string{"Name": "hl102", "Password": appPass}), jsonHeader, nil)
		appReq("POST", root+"/Startup/RemoteAccess", jsonBody(map[string]any{"EnableRemoteAccess": true, "EnableAutomaticPortMapping": false}), jsonHeader, nil)
		ccode, _, _ := appReq("POST", root+"/Startup/Complete", nil, nil, nil)
		authHeader := `MediaBrowser Client="HomeLabs", Device="QEMU", DeviceId="homelabs-guest-107", Version="1.0.0"`
		h := map[string]string{"Content-Type": "application/json", "Authorization": authHeader}
		acode, abody, _ := appReqTimeout("POST", root+"/Users/AuthenticateByName", jsonBody(map[string]string{"Username": "hl102", "Pw": appPass}), h, nil, 120*time.Second)
		var session struct{ AccessToken string }
		json.Unmarshal(abody, &session)
		me := 0
		if acode == 200 && session.AccessToken != "" {
			h["Authorization"] = authHeader + `, Token="` + session.AccessToken + `"`
			me, _, _ = appReq("GET", root+"/Users/Me", nil, h, nil)
		}
		var hints []string
		if acode != 200 {
			hints = regexp.MustCompile(`(?i)invalid|missing|required|authorization|deviceid|version|username|password|client|bad request`).FindAllString(string(abody), 8)
		}
		return fmt.Sprintf("info=%s startupUser=%d %s setUser=%d %s complete=%d auth=%d me=%d hints=%v", trim(body), ucode, trim(ubody), pcode, trim(pbody), ccode, acode, me, hints), pcode == 204 && ccode == 204 && acode == 200 && me == 200
	case "nextcloud":
		code, body := waitHTTP(root+"/status.php", 240)
		jar, _ := cookiejar.New(nil)
		if !strings.Contains(string(body), `"installed":true`) {
			dbpass := composeValue(id, "POSTGRES_PASSWORD")
			form := url.Values{"adminlogin": {"hl102"}, "adminpass": {appPass}, "directory": {"/var/www/html/data"}, "dbtype": {"pgsql"}, "dbuser": {"app"}, "dbpass": {dbpass}, "dbname": {"app"}, "dbhost": {"database"}}
			_, page, _ := appReq("GET", root+"/", nil, nil, jar)
			if m := regexp.MustCompile(`data-requesttoken="([^"]+)"`).FindSubmatch(page); m != nil {
				form.Set("requesttoken", string(m[1]))
			}
			form.Set("install", "true")
			scode, sbody, _ := appReqTimeout("POST", root+"/index.php", strings.NewReader(form.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, jar, 600*time.Second)
			logf("NEXTCLOUD setup code=%d %s", scode, trim(sbody))
			deadline := time.Now().Add(300 * time.Second)
			for time.Now().Before(deadline) {
				code, body = waitHTTP(root+"/status.php", 30)
				if strings.Contains(string(body), `"installed":true`) {
					break
				}
				time.Sleep(5 * time.Second)
			}
		}
		h := map[string]string{"Authorization": "Basic " + basicAuth("hl102", appPass)}
		pcode, pbody, _ := appReq("PUT", root+"/remote.php/dav/files/hl102/hl102.txt", strings.NewReader("nilai102"), h, nil)
		gcode, gbody, _ := appReq("GET", root+"/remote.php/dav/files/hl102/hl102.txt", nil, h, nil)
		return fmt.Sprintf("status=%d %s davPut=%d %s davGet=%d isi=%s", code, trim(body), pcode, trim(pbody), gcode, trim(gbody)), strings.Contains(string(body), `"installed":true`) && (pcode == 201 || pcode == 204) && string(gbody) == "nilai102"
	case "paperlessngx":
		paperDocumentID = 0
		code, _ := waitHTTP(root+"/", 300)
		tcode, tbody, _ := appReq("POST", root+"/api/token/", jsonBody(map[string]string{"username": "admin", "password": paperPass}), jsonHeader, nil)
		var tok struct{ Token string }
		json.Unmarshal(tbody, &tok)
		h := map[string]string{"Authorization": "Token " + tok.Token}
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		source := ocrSource
		if len(source) == 0 || tok.Token == "" {
			return fmt.Sprintf("token=%d fixtureBytes=%d", tcode, len(source)), false
		}
		part, err := mw.CreateFormFile("document", "hl102.png")
		if err != nil {
			return "multipart", false
		}
		part.Write(source)
		mw.WriteField("title", "hl102")
		mw.Close()
		h["Content-Type"] = mw.FormDataContentType()
		ucode, upload, _ := appReqTimeout("POST", root+"/api/documents/post_document/", &buf, h, nil, 120*time.Second)
		delete(h, "Content-Type")
		var taskID string
		json.Unmarshal(upload, &taskID)
		listCode, docCount, docID, searchCode := 0, 0, 0, 0
		taskState := "unknown"
		for deadline := time.Now().Add(15 * time.Minute); ucode == 200 && time.Now().Before(deadline); {
			if docID == 0 {
				var listBody []byte
				listCode, listBody, _ = appReq("GET", root+"/api/documents/", nil, h, nil)
				var docs paperDocs
				if listCode == 200 && json.Unmarshal(listBody, &docs) == nil {
					docCount = len(docs.Results)
					docID = docs.matchingID()
				}
				if docID == 0 && taskID != "" {
					_, raw, _ := appReq("GET", root+"/api/tasks/?task_id="+url.QueryEscape(taskID), nil, h, nil)
					var tasks []struct {
						Status string
						TaskID string `json:"task_id"`
					}
					if json.Unmarshal(raw, &tasks) == nil {
						for _, task := range tasks {
							if task.TaskID == taskID {
								switch task.Status {
								case "PENDING", "STARTED", "SUCCESS", "FAILURE", "RETRY", "REVOKED":
									taskState = task.Status
								}
							}
						}
					}
					if taskState == "FAILURE" || taskState == "REVOKED" {
						break
					}
				}
			}
			if docID > 0 {
				var indexed paperDocs
				var searchBody []byte
				searchCode, searchBody, _ = appReq("GET", root+"/api/documents/?query=HOME", nil, h, nil)
				if searchCode == 200 && json.Unmarshal(searchBody, &indexed) == nil && indexed.matchingID() == docID {
					gcode, original, _ := appReq("GET", fmt.Sprintf("%s/api/documents/%d/download/?original=true", root, docID), nil, h, nil)
					same := bytes.Equal(original, source)
					if tcode == 200 && gcode == 200 && same {
						paperDocumentID = docID
					}
					return fmt.Sprintf("token=%d upload=%d OCR=true search=true download=%d original=%v", tcode, ucode, gcode, same), tcode == 200 && gcode == 200 && same
				}
			}
			time.Sleep(10 * time.Second)
		}
		return fmt.Sprintf("root=%d token=%d upload=%d task=%s list=%d documents=%d OCR=%v search=%d", code, tcode, ucode, taskState, listCode, docCount, docID > 0, searchCode), false
	case "aria2ariang":
		code, body := waitHTTP(root+"/", 120)
		secret := composeValue(id, "RPC_SECRET")
		if secret == "" {
			return "missing RPC setting", false
		}
		rpc := map[string]any{"jsonrpc": "2.0", "id": "hl102", "method": "aria2.getVersion", "params": []string{"token:" + secret}}
		var rcode int
		for deadline := time.Now().Add(180 * time.Second); time.Now().Before(deadline); {
			var rbody []byte
			rcode, rbody, _ = appReq("POST", "http://127.0.0.1:6800/jsonrpc", jsonBody(rpc), jsonHeader, nil)
			var reply struct{ Result struct{ Version string } }
			if rcode == 200 && json.Unmarshal(rbody, &reply) == nil && reply.Result.Version != "" {
				return fmt.Sprintf("ui=%d rpc=200 version=true", code), code == 200 && bytes.Contains(body, []byte("AriaNg"))
			}
			time.Sleep(4 * time.Second)
		}
		return fmt.Sprintf("ui=%d rpc=%d", code, rcode), false
	case "pihole":
		code, _ := waitHTTP(root+"/admin/", 300)
		pass := composeValue(id, "FTLCONF_webserver_api_password")
		acode, abody, _ := appReq("POST", root+"/api/auth", jsonBody(map[string]string{"password": pass}), jsonHeader, nil)
		var auth struct {
			Session struct{ SID string }
		}
		json.Unmarshal(abody, &auth)
		scode, sbody, _ := appReq("GET", root+"/api/stats/summary", nil, map[string]string{"X-FTL-SID": auth.Session.SID}, nil)
		answers, derr := dnsQuery(1053, "pi.hole")
		return fmt.Sprintf("admin=%d auth=%d sid=%v stats=%d %s dnsAnswers=%d dnsErr=%v", code, acode, auth.Session.SID != "", scode, trim(sbody), answers, derr), acode == 200 && scode == 200 && answers >= 1
	case "nginxproxymanager":
		code, _ := waitHTTP(root+"/", 180)
		var status int
		var info struct{ Setup *bool }
		for deadline := time.Now().Add(420 * time.Second); time.Now().Before(deadline); {
			var body []byte
			status, body, _ = appReq("GET", root+"/api/", nil, nil, nil)
			if status == 200 && json.Unmarshal(body, &info) == nil {
				break
			}
			time.Sleep(5 * time.Second)
		}
		email := "admin@example.id"
		if status != 200 || info.Setup == nil || *info.Setup {
			return fmt.Sprintf("api=%d setupKnown=%v", status, info.Setup != nil), false
		}
		create := map[string]any{"name": "Home Labs", "nickname": "hl", "email": email, "auth": map[string]string{"type": "password", "secret": appPass}}
		created, _, _ := appReqTimeout("POST", root+"/api/users", jsonBody(create), jsonHeader, nil, 120*time.Second)
		tcode, tbody, _ := appReqTimeout("POST", root+"/api/tokens", jsonBody(map[string]string{"identity": email, "secret": appPass}), jsonHeader, nil, 120*time.Second)
		var tok struct{ Token string }
		json.Unmarshal(tbody, &tok)
		ucode, ubody, _ := appReq("GET", root+"/api/users/me", nil, map[string]string{"Authorization": "Bearer " + tok.Token}, nil)
		var me struct{ Email string }
		return fmt.Sprintf("root=%d create=%d token=%d me=%d", code, created, tcode, ucode), code == 200 && created == 201 && (tcode == 200 || tcode == 201) && tok.Token != "" && ucode == 200 && json.Unmarshal(ubody, &me) == nil && me.Email == email
	case "qbittorrent":
		code, body := waitHTTP(root+"/", 180)
		password := qbtLogRetry()
		if password == "" {
			return "temporary password unavailable", false
		}
		jar, _ := cookiejar.New(nil)
		form := url.Values{"username": {"admin"}, "password": {password}}
		lcode, lbody, _ := appReq("POST", root+"/api/v2/auth/login", strings.NewReader(form.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Referer": root}, jar)
		vcode, vbody, _ := appReq("GET", root+"/api/v2/app/version", nil, nil, jar)
		return fmt.Sprintf("root=%d qbt=%v login=%d %s version=%d %s", code, strings.Contains(string(body), "qBittorrent"), lcode, trim(lbody), vcode, trim(vbody)), vcode == 200 && strings.HasPrefix(string(vbody), "v")
	case "mariadb", "mysql":
		pass := composeValue(id, "MARIADB_ROOT_PASSWORD")
		if pass == "" {
			pass = composeValue(id, "MYSQL_ROOT_PASSWORD")
		}
		cli := "mariadb"
		if id == "mysql" {
			cli = "mysql"
		}
		out, e := execOut("docker", "exec", "-e", "MYSQL_PWD="+pass, "homelabs-"+id+"-app-1", cli, "-uroot", "-N", "-e", "create database hl102; create table hl102.t(v varchar(20)); insert into hl102.t values('nilai102'); select v from hl102.t;")
		return fmt.Sprintf("sql=%s err=%v", trim([]byte(out)), e), e == nil && strings.Contains(out, "nilai102")
	case "mongodb":
		pass := composeValue(id, "MONGO_INITDB_ROOT_PASSWORD")
		out, e := mongoRetry(pass)
		return fmt.Sprintf("mongo=%s err=%v", trim([]byte(out)), e), e == nil && strings.Contains(out, "nilai102")
	case "pgadmin4":
		jar, _ := cookiejar.New(nil)
		var code int
		var body []byte
		for deadline := time.Now().Add(600 * time.Second); time.Now().Before(deadline); {
			code, body, _ = appReqTimeout("GET", root+"/login", nil, nil, jar, 120*time.Second)
			if code == 200 {
				break
			}
			time.Sleep(5 * time.Second)
		}
		if code != 200 {
			out, _ := execOut("docker", "logs", "--tail", "80", "homelabs-pgadmin4-app-1")
			state, _ := execOut("docker", "inspect", "--format", "{{.State.Status}}:{{.State.ExitCode}}:{{.State.OOMKilled}}", "homelabs-pgadmin4-app-1")
			_, writeErr := execOut("docker", "exec", "homelabs-pgadmin4-app-1", "test", "-w", "/var/lib/pgadmin")
			return fmt.Sprintf("login=%d state=%s writable=%v logBytes=%d hints=%v", code, strings.TrimSpace(state), writeErr == nil, len(out), regexp.MustCompile(`(?i)permission denied|worker timeout|cannot allocate memory|address already in use|invalid email|no such file|operation not permitted|traceback|out of memory|failed to start|gunicorn|listening at|error|fatal|exception|invalid|database is locked|timeout`).FindAllString(out, 8)), false
		}
		csrf := ""
		if m := regexp.MustCompile(`name="csrf_token"[^>]*value="([^"]+)"`).FindSubmatch(body); m != nil {
			csrf = string(m[1])
		} else if m := regexp.MustCompile(`"csrfToken"\s*:\s*"([^"]+)"`).FindSubmatch(body); m != nil {
			csrf = string(m[1])
		}
		pass := composeValue(id, "PGADMIN_DEFAULT_PASSWORD")
		form := url.Values{"csrf_token": {csrf}, "email": {"admin@example.id"}, "password": {pass}, "internal_button": {"Login"}}
		if csrf == "" || pass == "" {
			return "missing login fields", false
		}
		lcode, _, _ := appReqTimeout("POST", root+"/authenticate/login", strings.NewReader(form.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Referer": root + "/login"}, jar, 120*time.Second)
		c := &http.Client{Jar: jar, Timeout: 120 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, err := c.Get(root + "/browser/")
		if err != nil {
			return "dashboard request failed", false
		}
		defer res.Body.Close()
		page, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))
		return fmt.Sprintf("loginPage=%d loginPost=%d dashboard=%d", code, lcode, res.StatusCode), lcode == 200 && res.StatusCode == 200 && bytes.Contains(page, []byte("pgAdmin"))
	case "phpmyadmin":
		code, body := waitHTTP(root+"/", 120)
		return fmt.Sprintf("root=%d pma=%v", code, strings.Contains(string(body), "phpMyAdmin")), code == 200 && strings.Contains(string(body), "phpMyAdmin")
	case "homeassistant":
		code, body := waitHTTP(root+"/", 300)
		ocode, obody, _ := appReq("GET", root+"/api/onboarding", nil, nil, nil)
		var steps []struct{ Step string }
		valid := json.Unmarshal(obody, &steps) == nil && len(steps) > 0 && steps[0].Step != ""
		return fmt.Sprintf("root=%d ha=%v onboarding=%d steps=%d", code, strings.Contains(string(body), "Home Assistant"), ocode, len(steps)), code == 200 && ocode == 200 && valid
	case "jdownloader2":
		code, body := waitHTTP(root+"/", 180)
		return fmt.Sprintf("root=%d bytes=%d %s", code, len(body), trim(body)), code == 200 && len(body) > 100
	}
	return "no functional probe for this recipe", false
}

func basicAuth(user, pass string) string {
	const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	data := []byte(user + ":" + pass)
	var out strings.Builder
	for i := 0; i < len(data); i += 3 {
		var v uint32
		n := min(3, len(data)-i)
		for j := 0; j < n; j++ {
			v = v<<8 | uint32(data[i+j])
		}
		v <<= uint(8 * (3 - n))
		for j := 0; j < 4; j++ {
			if j <= n {
				out.WriteByte(table[(v>>uint(18-6*j))&63])
			} else {
				out.WriteByte('=')
			}
		}
	}
	return out.String()
}

func runRecipe(id string, port int) bool {
	start := time.Now()
	fail := func(stage, detail string) bool {
		logf("RESULT id=%s FAIL stage=%s secs=%.1f detail=%s", id, stage, time.Since(start).Seconds(), detail)
		if _, e := os.Lstat("/probe-keep"); e == nil {
			return false
		}
		if _, e := os.Lstat(stateDir + "/installed-" + id); e == nil {
			if msg := uninstall(id); msg != "" {
				logf("CLEANUP id=%s uninstall=%s", id, msg)
			} else {
				logf("CLEANUP id=%s uninstall=ok", id)
			}
		}
		return false
	}
	_, problem := install(id, port)
	if problem != "" {
		return fail("install", problem)
	}
	rows := projectRows(id)
	running := 0
	for _, row := range rows {
		if row["state"] == "running" && row["managed"] == true {
			running++
		}
	}
	logf("INSTALLED id=%s containers=%d runningManaged=%d secs=%.1f", id, len(rows), running, time.Since(start).Seconds())
	if len(rows) == 0 || running != len(rows) {
		return fail("containers", fmt.Sprintf("rows=%v", rows))
	}
	out, e := execOut("docker", "compose", "--project-name", "homelabs-"+id, "-f", appDir(id)+"/compose.yaml", "config", "-q")
	if e != nil {
		return fail("compose-config", trim([]byte(out)))
	}
	logf("COMPOSE-CONFIG id=%s ok", id)
	detail, ok := functionProbe(id, port)
	logf("FUNCTION id=%s ok=%v %s", id, ok, detail)
	if !ok {
		return fail("function", detail)
	}
	var appID string
	for _, row := range rows {
		if row["service"] == "app" {
			appID, _ = row["id"].(string)
		}
	}
	code, body, _ := req("POST", "/_core/containers/"+appID+"/stop", nil, nil)
	if code != 200 || !waitState(id, "app", "exited", 90) {
		return fail("panel-stop", fmt.Sprintf("code=%d %s", code, trim(body)))
	}
	logf("PANEL-STOP id=%s ok", id)
	code, body, _ = req("POST", "/_core/containers/"+appID+"/start", nil, nil)
	if code != 200 || !waitState(id, "app", "running", 180) {
		return fail("panel-start", fmt.Sprintf("code=%d %s", code, trim(body)))
	}
	logf("PANEL-START id=%s ok", id)
	if id == "paperlessngx" {
		detail, ok := paperAfterStart("http://127.0.0.1:" + strconv.Itoa(port))
		logf("AFTER-START id=%s ok=%v %s", id, ok, detail)
		if !ok {
			return fail("after-start", detail)
		}
	} else if id == "pgadmin4" {
		detail, ok := functionProbe(id, port)
		logf("AFTER-START id=%s ok=%v %s", id, ok, detail)
		if !ok {
			return fail("after-start", detail)
		}
	} else if id != "redis" && id != "postgresql" && id != "mariadb" && id != "mysql" && id != "mongodb" {
		code2, _ := waitHTTP("http://127.0.0.1:"+strconv.Itoa(port)+"/", 180)
		logf("AFTER-START id=%s http=%d", id, code2)
		if code2 == 0 || code2 >= 500 {
			return fail("after-start", strconv.Itoa(code2))
		}
	}
	if msg := uninstall(id); msg != "" {
		return fail("uninstall", msg)
	}
	if !projectRemoved(id) {
		return fail("residue", "removal not confirmed")
	}
	logf("RESULT id=%s PASS secs=%.1f", id, time.Since(start).Seconds())
	return true
}

func guestLinkUp(want bool) bool {
	link, err := net.InterfaceByName("eth0")
	return err == nil && (link.Flags&net.FlagUp != 0) == want
}

func main() {
	mode := flag.String("mode", "batch", "")
	idsFlag := flag.String("ids", "", "")
	portBase := flag.Int("port-base", 18080, "")
	flag.Parse()
	cmdline, err := os.ReadFile("/proc/cmdline")
	if err != nil || !strings.Contains(" "+strings.TrimSpace(string(cmdline))+" ", " hl102.mode="+*mode+" ") {
		logf("DONE FAIL guest marker")
		os.Exit(1)
	}
	jar, _ := cookiejar.New(nil)
	client = &http.Client{Timeout: 60 * time.Second, Jar: jar, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	code, body, _ := req("POST", "/_core/setup", map[string]string{"Username": "hl102", "Password": panelPass}, nil)
	logf("SETUP code=%d %s", code, trim(body))
	code, body, _ = req("POST", "/_core/login", map[string]string{"Username": "hl102", "Password": panelPass}, nil)
	logf("LOGIN code=%d %s", code, trim(body))
	if code != 204 {
		logf("DONE FAIL login")
		os.Exit(1)
	}
	code, body, _ = req("GET", "/_core/apps", nil, nil)
	var apps []map[string]any
	json.Unmarshal(body, &apps)
	ready, locked := 0, 0
	names := []string{}
	for _, app := range apps {
		if app["ready"] == true {
			ready++
		}
		if app["locked"] == true {
			locked++
		}
		names = append(names, fmt.Sprint(app["id"], ":", app["ready"], "/", app["locked"]))
	}
	sort.Strings(names)
	logf("APPS code=%d total=%d ready=%d locked=%d %s", code, len(apps), ready, locked, strings.Join(names, " "))
	if *mode == "all25" {
		recipes := []string{}
		for _, app := range apps {
			if app["native"] != true {
				recipes = append(recipes, app["id"].(string))
			}
		}
		sort.Strings(recipes)
		pass := 0
		for i, id := range recipes {
			payload := map[string]any{"appId": id, "port": 19000 + i, "planId": ""}
			if id == "paperlessngx" {
				payload["initialPassword"] = paperPass
			}
			code, body, _ := req("POST", "/_core/deployments/validate", payload, nil)
			var plan map[string]any
			json.Unmarshal(body, &plan)
			ok := code == 200 && plan["planId"] != nil && plan["planId"] != ""
			if ok {
				pass++
			}
			logf("VALIDATE id=%s ok=%v code=%d services=%v", id, ok, code, plan["services"])
		}
		logf("ALL25 recipes=%d validatePass=%d ready=%d locked=%d", len(recipes), pass, ready, locked)
		if pass == len(recipes) && len(recipes) == 25 && ready == 25 && locked == 25 {
			logf("DONE PASS")
			return
		}
		logf("DONE FAIL")
		os.Exit(1)
	}
	if *mode == "reinstall" {
		id := *idsFlag
		port := *portBase
		if _, problem := install(id, port); problem != "" {
			logf("REINSTALL first-install FAIL %s", problem)
			logf("DONE FAIL")
			os.Exit(1)
		}
		detail, ok := functionProbe(id, port)
		logf("REINSTALL first-function ok=%v %s", ok, detail)
		if msg := uninstall(id); msg != "" {
			logf("REINSTALL first-uninstall FAIL %s", msg)
			logf("DONE FAIL")
			os.Exit(1)
		}
		if !ok || !guestLinkUp(true) || !projectRemoved(id) {
			logf("DONE FAIL initial function, link or residue")
			os.Exit(1)
		}
		if _, err := execOut("ip", "link", "set", "eth0", "down"); err != nil || !guestLinkUp(false) {
			logf("DONE FAIL guest eth0 down")
			os.Exit(1)
		}
		logf("REINSTALL net-down verified")
		_, problem := install(id, port)
		if problem != "" {
			logf("REINSTALL offline-install FAIL %s", problem)
			execOut("ip", "link", "set", "eth0", "up")
			logf("DONE FAIL")
			os.Exit(1)
		}
		detail, ok = functionProbe(id, port)
		logf("REINSTALL offline-function ok=%v %s", ok, detail)
		msg := uninstall(id)
		offline := guestLinkUp(false)
		_, err := execOut("ip", "link", "set", "eth0", "up")
		if !ok || msg != "" || !offline || err != nil || !guestLinkUp(true) || !projectRemoved(id) {
			logf("REINSTALL offline-uninstall msg=%s", msg)
			logf("DONE FAIL")
			os.Exit(1)
		}
		logf("REINSTALL PASS id=%s", id)
		logf("DONE PASS")
		return
	}
	ids := strings.Split(*idsFlag, ",")
	pass, failCount := 0, 0
	for i, id := range ids {
		if runRecipe(id, *portBase+i) {
			pass++
		} else {
			failCount++
		}
	}
	logf("BATCH pass=%d fail=%d ids=%s", pass, failCount, *idsFlag)
	if failCount != 0 {
		logf("DONE FAIL")
		os.Exit(1)
	}
	logf("DONE PASS")
}
