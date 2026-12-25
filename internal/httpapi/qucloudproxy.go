package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var qucloudAPIprefixes = []string{"/_service/", "/rest/", "/access/", "/share/", "/raw/", "/d/", "/v/"}

func qucloudAPIPath(path string) bool {
	if path == "/healthz" {
		return true
	}
	for _, prefix := range qucloudAPIprefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func qucloudProxyHandler(webDir string, internalPort int) http.Handler {
	target := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(internalPort)}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.FlushInterval = -1
	proxy.Transport = &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
		ResponseHeaderTimeout: 0,
		DisableCompression:    true,
	}
	original := proxy.Director
	proxy.Director = func(r *http.Request) {
		host := r.Host
		original(r)
		r.Host = host
		if r.Header.Get("X-Forwarded-Host") == "" {
			r.Header.Set("X-Forwarded-Host", host)
		}
		if r.Header.Get("X-Forwarded-Proto") == "" {
			proto := "http"
			if strings.HasPrefix(os.Getenv("APP_ORIGIN"), "https://") {
				proto = "https"
			}
			r.Header.Set("X-Forwarded-Proto", proto)
		}
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "Qucloud belum siap", http.StatusBadGateway)
	}
	files := http.FileServer(http.Dir(webDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if qucloudAPIPath(r.URL.Path) {
			proxy.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			proxy.ServeHTTP(w, r)
			return
		}
		clean := filepath.Clean("/" + r.URL.Path)
		full := filepath.Join(webDir, clean)
		if st, e := os.Stat(full); e == nil && !st.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") || strings.HasPrefix(r.URL.Path, "/.well-known/") {
			http.NotFound(w, r)
			return
		}
		if ext := filepath.Ext(clean); ext != "" && ext != ".html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})
}

func qucloudLAN(origin string, port int) string {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.Port() != strconv.Itoa(port) || !net.ParseIP(u.Hostname()).IsPrivate() {
		return ""
	}
	return u.Host
}

func RunQucloudProxy() error {
	binary := os.Getenv("HL_QC_BINARY")
	webDir := os.Getenv("HL_QC_WEB")
	dir := os.Getenv("HL_QC_DIR")
	port, _ := strconv.Atoi(os.Getenv("HL_QC_PORT"))
	internalPort, _ := strconv.Atoi(os.Getenv("HL_QC_INTERNAL_PORT"))
	if binary == "" || !regular(binary) {
		return errors.New("HL_QC_BINARY tidak valid")
	}
	if webDir == "" || !regular(filepath.Join(webDir, "index.html")) {
		return errors.New("bundle web Qucloud tidak ditemukan: HL_QC_WEB/index.html")
	}
	if port < 1024 || port > 65535 || internalPort < 1024 || internalPort > 65535 || port == internalPort {
		return errors.New("port proxy Qucloud tidak valid")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	child := exec.Command(binary)
	child.Dir = dir
	child.Env = append(os.Environ(),
		"LISTEN_ADDR=127.0.0.1:"+strconv.Itoa(internalPort),
		"WEB_DIR="+webDir,
	)
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if e := child.Start(); e != nil {
		return e
	}
	childDone := make(chan error, 1)
	go func() { childDone <- child.Wait() }()
	srv := &http.Server{
		Addr:              "127.0.0.1:" + strconv.Itoa(port),
		Handler:           qucloudProxyHandler(webDir, internalPort),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	serveDone := make(chan error, 2)
	if addr := qucloudLAN(os.Getenv("APP_ORIGIN"), port); addr != "" {
		handler := srv.Handler
		srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			ip := net.ParseIP(host)
			if !ip.IsLoopback() {
				if !ip.IsPrivate() || r.Host != addr {
					http.Error(w, "Akses LAN tidak valid", http.StatusForbidden)
					return
				}
				for _, key := range []string{"Forwarded", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Forwarded-For", "X-Real-IP"} {
					r.Header.Del(key)
				}
			}
			handler.ServeHTTP(w, r)
		})
		lan, err := net.Listen("tcp", addr)
		if err != nil {
			child.Process.Kill()
			<-childDone
			return err
		}
		defer lan.Close()
		go func() { serveDone <- srv.Serve(lan) }()
	}
	go func() { serveDone <- srv.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		srv.Shutdown(shutdownCtx)
		cancel()
		if child.Process != nil {
			child.Process.Signal(syscall.SIGTERM)
		}
		select {
		case <-childDone:
		case <-time.After(25 * time.Second):
			child.Process.Kill()
			<-childDone
		}
		return nil
	case e := <-serveDone:
		srv.Close()
		if child.Process != nil {
			child.Process.Signal(syscall.SIGTERM)
		}
		<-childDone
		if errors.Is(e, http.ErrServerClosed) {
			return nil
		}
		return e
	case e := <-childDone:
		srv.Close()
		if e == nil {
			return fmt.Errorf("proses Qucloud berhenti")
		}
		return e
	}
}
