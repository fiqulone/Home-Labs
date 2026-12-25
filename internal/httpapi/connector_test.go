package httpapi

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestConnector42(t *testing.T) {
	if connectorPath("redis") != "" {
		t.Fatal("Resep lokal")
	}
	for id, path := range map[string]string{"cloudflaretunnel": "/ready", "tailscale": "/healthz"} {
		for _, status := range []int{200, 302, 503} {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != path || r.Method != "GET" {
					w.WriteHeader(404)
					return
				}
				w.Header().Set("Location", "/other")
				w.WriteHeader(status)
			}))
			ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
			ok := connectorReady(ctx, server.Listener.Addr().(*net.TCPAddr).Port, connectorPath(id))
			cancel()
			server.Close()
			if ok != (status == 200) {
				t.Fatal(id, status)
			}
		}
	}
}
