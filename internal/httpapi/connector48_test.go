package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"
)

func verifyConnector48(t *testing.T, ctx context.Context, id, instance string, cli func(...string) string) {
	t.Helper()
	if id != "cloudflaretunnel" && id != "tailscale" {
		return
	}
	if !connectorReady(ctx, 19241, connectorPath(id)) {
		t.Fatal("konektor belum siap")
	}
	if id == "tailscale" {
		var status struct {
			BackendState string
			Self         *struct {
				Online       bool
				TailscaleIPs []string
			}
		}
		if json.Unmarshal([]byte(cli("exec", instance, "tailscale", "status", "--json")), &status) != nil || status.BackendState != "Running" || status.Self == nil || !status.Self.Online || len(status.Self.TailscaleIPs) == 0 {
			t.Fatal("Periksa autentikasi dan alamat tailnet")
		}
		t.Log("Perangkat terdaftar dan online")
		return
	}
	probe, marker := os.Getenv("HL_TEST_TUNNEL_URL"), os.Getenv("HL_TEST_TUNNEL_MARKER")
	u, err := url.Parse(probe)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(marker) < 16 || len(marker) > 128 {
		t.Fatal("Siapkan URL HTTPS uji dan penanda publik unik")
	}
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, probe, nil)
	if err != nil {
		t.Fatal("URL uji")
	}
	req.Header.Set("Cache-Control", "no-cache")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal("Akses publik gagal")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 129))
	if err != nil || res.StatusCode != 200 || string(body) != marker {
		t.Fatal("Isi dari origin uji tidak cocok")
	}
	t.Log("Isi origin terverifikasi melalui HTTPS")
}
