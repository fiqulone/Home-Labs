package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"homelabs/internal/files"
	"homelabs/internal/httpapi"
	"homelabs/internal/monitor"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func stateDir(value string) (string, error) {
	if value != "" {
		return value, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "homelabs"), nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "qucloud-proxy" {
		if err := httpapi.RunQucloudProxy(); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir := flag.String("state", "", "Direktori privat akun")
	init := flag.Bool("init", false, "Siapkan instalasi baru satu kali")
	port := flag.Int("port", 8787, "Port lokal")
	verify := flag.Bool("verify-home", false, "Ikat identitas filesystem v33")
	enable := flag.Bool("files", false, "Baca /HOME/Files")
	register := flag.Bool("register-home", false, "Daftarkan volume HOME satu kali")
	vol := flag.String("register-volume", "", "Nama=mount tujuan backup")
	allow := flag.String("share-volumes", "", "Daftar volume Files tambahan, dipisahkan koma")
	nas := flag.String("register-nas", "", "Nama=mount NFS atau SMB")

	cert := flag.String("tls-cert", "", "Sertifikat TLS PEM")
	key := flag.String("tls-key", "", "Kunci privat TLS PEM")
	bind := flag.String("listen-ip", "127.0.0.1", "Alamat IP lokal")
	allowLAN := flag.Bool("allow-lan-http", false, "Izinkan panel HTTP di IP privat jaringan lokal")
	domain := flag.String("hostname", "", "Nama DNS panel HTTPS")
	version := flag.Bool("version", false, "Tampilkan versi panel")
	flag.Parse()
	if *version {
		fmt.Println("Home Labs v" + strconv.Itoa(httpapi.Version()))
		return
	}
	selected, err := stateDir(*dir)
	if err != nil {
		log.Fatal(err)
	}
	state, err := filepath.Abs(selected)
	if err != nil || state == "/HOME" || len(state) >= 6 && state[:6] == "/HOME/" {
		log.Fatal("Pilih direktori privat di luar /HOME")
	}
	if *init {
		if err := os.MkdirAll(filepath.Dir(state), 0700); err != nil {
			log.Fatal(err)
		}
		if err := httpapi.Init(state); err != nil {
			log.Fatal(err)
		}
		log.Print("Izin setup dibuat. Jalankan kembali tanpa -init.")
		return
	}
	if *nas != "" {
		if err := httpapi.RegisterNAS(state, "/HOME", *nas); err != nil {
			log.Fatal(err)
		}
		log.Print("NAS terdaftar")
		return
	}
	if *vol != "" {
		if err := httpapi.RegisterVolume(state, "/HOME", *vol); err != nil {
			log.Fatal(err)
		}
		log.Print("Volume backup terdaftar")
		return
	}
	if *verify {
		if err := httpapi.BindExisting(state, "/HOME"); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *register {
		if err := httpapi.Register(state, "/HOME"); err != nil {
			log.Fatal(err)
		}
		log.Print("HOME terdaftar")
		return
	}
	lock, err := os.OpenFile(filepath.Join(state, "server.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		log.Fatal(err)
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		log.Fatal("State sedang digunakan proses lain.")
	}
	var share http.Handler = (*files.Share)(nil)
	if *enable {
		share = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := r.URL.Query().Get("volume")
			if name == "@root" && r.URL.Path == "/_core/files" && r.URL.Query().Get("path") == "" {
				entries := []map[string]any{}
				seen := map[string]bool{}
				for _, id := range append([]string{"home"}, strings.Split(*allow, ",")...) {
					if seen[id] || id == "@root" {
						continue
					}
					seen[id] = true
					path := httpapi.ShareRoot(state, "/HOME", id, *allow)
					if path == "" {
						continue
					}
					f, err := files.Open(path)
					if err != nil {
						continue
					}
					f.Close()
					label := id
					if id == "home" {
						label = "HOME"
					}
					entries = append(entries, map[string]any{"name": label, "target": id, "folder": true, "base": "/" + label})
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{"base": "/", "entries": entries})
				return
			}
			root := httpapi.ShareRoot(state, "/HOME", name, *allow)
			if root != "" {
				if f, e := files.Open(root); e == nil {
					defer f.Close()
					if httpapi.ShareRoot(state, "/HOME", name, *allow) == root {
						if name == "@root" {
							name = "home"
						}
						f.ServeChecked(w, r, name, func() bool { return httpapi.ShareRoot(state, "/HOME", name, *allow) == root })
						return
					}
				}
			}
			http.Error(w, "Periksa penyimpanan Files", 503)
		})
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ip := net.ParseIP(*bind)
	secure := *cert != "" && *key != ""
	if ip == nil || ip.IsUnspecified() || ip.IsMulticast() || *port < 1 || *port > 65535 || (*cert == "") != (*key == "") || (!secure && *domain != "") || (!secure && *bind != "127.0.0.1" && !*allowLAN) || (*allowLAN && !secure && !ip.IsPrivate() && !ip.IsLoopback()) {
		log.Fatal("Alamat tidak valid atau TLS belum lengkap")
	}
	if !ip.IsLoopback() {
		if !ip.IsPrivate() || (*domain == "" && !*allowLAN) || (!httpapi.Configured(state) && !*allowLAN) {
			log.Fatal("Selesaikan setup lokal dan gunakan IP privat dengan hostname serta TLS")
		}
	}
	os.Unsetenv("HL_PANEL_LAN_IP")
	if *allowLAN && !secure && ip.IsPrivate() {
		os.Setenv("HL_PANEL_LAN_IP", ip.String())
	}
	hostName := *bind
	if *domain != "" {
		if strings.ContainsAny(*domain, " /:@?#[]") || strings.ToLower(*domain) != *domain || !strings.Contains(*domain, ".") && *domain != "localhost" {
			log.Fatal("Gunakan hostname DNS huruf kecil")
		}
		hostName = *domain
	}
	if secure && !validCertificate(*cert, *key, hostName) {
		log.Fatal("Periksa sertifikat, kunci, masa berlaku dan nama host TLS")
	}
	addr := net.JoinHostPort(*bind, strconv.Itoa(*port))
	host := net.JoinHostPort(hostName, strconv.Itoa(*port))
	scheme := "http"
	if secure {
		scheme = "https"
	}
	if secure && *port == 443 || !secure && *port == 80 {
		host = hostName
	}
	origin := url.URL{Scheme: scheme, Host: host}
	handler, err := httpapi.Handler(host, state, monitor.Start(ctx, "/HOME"), share)
	if err != nil {
		log.Fatal(err)
	}
	srv := http.Server{Addr: addr, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Print("Home Labs " + origin.String())
	go func() { <-ctx.Done(); srv.Close() }()
	if secure {
		err = srv.ListenAndServeTLS(*cert, *key)
	} else {
		err = srv.ListenAndServe()
	}
	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func validCertificate(certFile, keyFile, hostName string) bool {
	pair, e := tls.LoadX509KeyPair(certFile, keyFile)
	if e != nil || pair.Leaf == nil || pair.Leaf.VerifyHostname(hostName) != nil {
		return false
	}
	if len(pair.Leaf.ExtKeyUsage) > 0 {
		server := false
		for _, usage := range pair.Leaf.ExtKeyUsage {
			if usage == x509.ExtKeyUsageServerAuth || usage == x509.ExtKeyUsageAny {
				server = true
			}
		}
		if !server {
			return false
		}
	}
	data, e := os.ReadFile(certFile)
	if e != nil {
		return false
	}
	var chain []*x509.Certificate
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		parsed, e := x509.ParseCertificate(block.Bytes)
		if e != nil {
			return false
		}
		chain = append(chain, parsed)
	}
	if len(chain) == 0 || !chain[0].Equal(pair.Leaf) {
		return false
	}
	now := time.Now()
	for i, item := range chain {
		if now.Before(item.NotBefore) || now.After(item.NotAfter) {
			return false
		}
		if i+1 < len(chain) && item.CheckSignatureFrom(chain[i+1]) != nil {
			return false
		}
	}
	return true
}
