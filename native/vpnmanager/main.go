package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
)

//go:embed web
var webFS embed.FS

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	pass := os.Getenv("ADMIN_PASS")
	if len(pass) < 10 {
		log.Fatal("ADMIN_PASS wajib diisi, minimal 10 karakter")
	}
	loc, err := time.LoadLocation(env("TZ_NAME", "Asia/Jakarta"))
	if err != nil {
		log.Fatal(err)
	}
	st, err := openStore(env("DB_PATH", "rumah-vpn.json"))
	if err != nil {
		log.Fatal(err)
	}
	wg := newMonitor(env("WG_IFACE", "wg0"), env("WG_DIR", "/etc/wireguard"), st, loc)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		wg.run(ctx)
		close(done)
	}()

	static, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	secret := os.Getenv("ADMIN_TOTP")
	if totp(secret, 1) == "" {
		log.Fatal("ADMIN_TOTP wajib diisi (base32, minimal 16 karakter)")
	}
	app := newServer(wg, st, static, env("ADMIN_USER", "admin"), pass)
	app.secret = secret
	srv := &http.Server{
		Addr:              env("LISTEN", "127.0.0.1:8088"),
		Handler:           app.routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		log.Println("dashboard di http://" + srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-done
	srv.Close()
	if err := st.Flush(); err != nil {
		log.Fatal(err)
	}
}
