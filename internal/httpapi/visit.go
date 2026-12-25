package httpapi

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type projectSite struct {
	id, container string
	port          int
}

type projectVisits struct {
	sync.Mutex
	servers map[projectSite]*http.Server
}

func projectLabels(rows []obj) {
	var apps []app
	if json.Unmarshal(catalog, &apps) != nil {
		return
	}
	names := map[string]string{}
	for _, a := range apps {
		names[a.ID] = a.Name
	}
	for _, row := range rows {
		name, _ := row["name"].(string)
		id := strings.TrimPrefix(name, "homelabs-")
		if title := names[id]; title != "" {
			row["displayName"] = title
		} else if strings.HasPrefix(id, "custom-") {
			row["displayName"] = strings.TrimPrefix(id, "custom-")
		}
	}
}

func (m *module) projectSite(c obj) (projectSite, bool) {
	name, _ := c["project"].(string)
	id, ok := strings.CutPrefix(name, "homelabs-")
	if !ok || c["managed"] != true || c["state"] != "running" || dbFolders[id] != "" || id == "cloudflaretunnel" || id == "tailscale" {
		return projectSite{}, false
	}
	var app struct {
		Port           int
		PrimaryService string
	}
	if !readJSON(m.dir+"/installed-"+id, &app) || app.Port < 1024 || app.Port > 65535 {
		return projectSite{}, false
	}
	if app.PrimaryService == "" {
		app.PrimaryService = "app"
	}
	ports, _ := c["ports"].([]int)
	for _, port := range ports {
		if port == app.Port && c["service"] == app.PrimaryService {
			return projectSite{id, c["id"].(string), port}, true
		}
	}
	return projectSite{}, false
}

func (m *module) siteReady(ctx context.Context, site projectSite) bool {
	if site.container == "" {
		var app struct {
			Native bool
			Port   int
			Inode  uint64
			ID     string
		}
		return m.ready() && readJSON(m.dir+"/installed-"+site.id, &app) && app.Native && app.ID == site.id && app.Port == site.port && app.Inode != 0 && identity(m.appDir(site.id)).Ino == app.Inode
	}
	if !m.owned(site.id) {
		return false
	}
	var plan resumePlan
	if !readJSON(m.dir+"/resume-"+site.id, &plan) || plan.Disabled {
		return false
	}
	b, err := m.engine(ctx, "GET", "/containers/"+site.container+"/json")
	var inspect struct {
		ID              string
		State           struct{ Running bool }
		Config          struct{ Labels map[string]string }
		NetworkSettings struct {
			Ports map[string][]struct {
				HostIP   string
				HostPort string
			}
		}
	}
	if err != nil || json.Unmarshal(b, &inspect) != nil || inspect.ID != site.container || !inspect.State.Running || inspect.Config.Labels["com.docker.compose.project"] != "homelabs-"+site.id || plan.Services[inspect.Config.Labels["com.docker.compose.service"]].ID != site.container {
		return false
	}
	for key, binds := range inspect.NetworkSettings.Ports {
		if strings.HasSuffix(key, "/tcp") {
			for _, bind := range binds {
				hostIP := net.ParseIP(bind.HostIP)
				if (bind.HostIP == "" || bind.HostIP == "0.0.0.0" || bind.HostIP == "::" || bind.HostIP == "127.0.0.1" || hostIP.IsPrivate()) && bind.HostPort == strconv.Itoa(site.port) {
					return true
				}
			}
		}
	}
	return false
}

func (m *module) visitHandler(site projectSite, addr string) http.Handler {
	target := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(site.port)}
	prefix := "hlvisit_" + strconv.Itoa(site.port) + "_"
	proxy := &httputil.ReverseProxy{Transport: &http.Transport{IdleConnTimeout: 30 * time.Second, ResponseHeaderTimeout: 60 * time.Second}, Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		p.Out.Host = addr
		p.SetXForwarded()
		p.Out.Header.Del("Cookie")
		for _, c := range p.In.Cookies() {
			if name, ok := strings.CutPrefix(c.Name, prefix); ok {
				c.Name = name
				p.Out.AddCookie(c)
			}
		}
	}, ModifyResponse: func(r *http.Response) error {
		cookies := r.Cookies()
		r.Header.Del("Set-Cookie")
		r.Header.Del("Clear-Site-Data")
		for _, c := range cookies {
			c.Name = prefix + c.Name
			c.Domain = ""
			r.Header.Add("Set-Cookie", c.String())
		}
		return nil
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		origin := r.Header.Get("Origin")
		if !net.ParseIP(remote).IsPrivate() || r.Host != addr || (origin != "" && origin != "http://"+addr && origin != "https://"+addr) || !m.valid(r) {
			http.Error(w, "Masuk ke Home Labs untuk membuka projek.", 403)
			return
		}
		if pending, ok := m.status(); pending || !ok || !m.siteReady(r.Context(), site) {
			http.Error(w, "Projek tidak tersedia.", 503)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

func (m *module) projectURLs(ctx context.Context, out []obj, rows []obj) {
	sites := map[string]projectSite{}
	for _, c := range rows {
		if site, ok := m.projectSite(c); ok {
			sites[c["project"].(string)] = site
		}
	}
	ip := net.ParseIP(os.Getenv("HL_PANEL_LAN_IP"))
	visits := &m.visits
	visits.Lock()
	defer visits.Unlock()
	if visits.servers == nil {
		visits.servers = map[projectSite]*http.Server{}
	}
	for _, row := range out {
		name := row["name"].(string)
		if row["native"] == true {
			var saved struct {
				Port                       int
				Domain, AccessMode, Origin string
			}
			if !readJSON(m.dir+"/installed-"+name, &saved) {
				continue
			}
			if name == "qucloud" {
				if saved.AccessMode == "https" && validDomain(saved.Domain) {
					row["visitUrl"] = "https://" + saved.Domain
				} else if qucloudLAN(saved.Origin, saved.Port) == net.JoinHostPort(ip.String(), strconv.Itoa(saved.Port)) || saved.Origin == "http://127.0.0.1:"+strconv.Itoa(saved.Port) && !ip.IsPrivate() {
					row["visitUrl"] = saved.Origin
				}
				continue
			}
			sites[name] = projectSite{name, "", saved.Port}
		}
	}
	for site, srv := range visits.servers {
		if sites[site.id] != site && sites["homelabs-"+site.id] != site {
			srv.Close()
			delete(visits.servers, site)
		}
	}
	for _, row := range out {
		site, ok := sites[row["name"].(string)]
		if !ok {
			continue
		}
		if !ip.IsPrivate() {
			if strings.HasPrefix(m.host, "127.0.0.1:") || strings.HasPrefix(m.host, "localhost:") {
				row["visitUrl"] = "http://127.0.0.1:" + strconv.Itoa(site.port)
			}
			continue
		}
		if m.cache == nil {
			continue
		}
		addr := net.JoinHostPort(ip.String(), strconv.Itoa(site.port))
		if visits.servers[site] == nil {
			if !m.siteReady(ctx, site) {
				continue
			}
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				if m.siteReady(ctx, site) {
					row["visitUrl"] = "http://" + addr
				}
				continue
			}
			srv := &http.Server{Handler: m.visitHandler(site, addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
			secure := false
			if site.id == "vaultwarden" {
				if cert, ok := m.localCertificate(ip); ok {
					srv.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
					secure = true
				}
			}
			visits.servers[site] = srv
			go func() {
				if secure {
					srv.ServeTLS(ln, "", "")
				} else {
					srv.Serve(ln)
				}
				visits.Lock()
				if visits.servers[site] == srv {
					delete(visits.servers, site)
				}
				visits.Unlock()
			}()
		}
		if site.id == "vaultwarden" {
			row["visitUrl"] = "https://" + addr
		} else {
			row["visitUrl"] = "http://" + addr
		}
	}
}
