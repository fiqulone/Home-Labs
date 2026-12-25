package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

func connectorPath(id string) string {
	switch id {
	case "cloudflaretunnel":
		return "/ready"
	case "qucloud":
		return "/healthz"
	case "networkserver", "vpnmanager":
		return "/"
	case "filebrowserquantum":
		return "/health"
	case "paperlessngx", "layarrumah":
		return "/"
	case "tailscale":
		return "/healthz"
	}
	return ""
}

func connectorReady(parent context.Context, port int, path string) bool {
	ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
	defer cancel()
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if path == "/" && len(via) > 0 && len(via) < 5 && req.URL.Scheme == "http" && req.URL.Host == via[0].URL.Host && req.URL.User == nil {
			return nil
		}
		return http.ErrUseLastResponse
	}}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+strconv.Itoa(port)+path, nil)
		if err != nil {
			return false
		}
		res, err := client.Do(req)
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return true
			}
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
}
