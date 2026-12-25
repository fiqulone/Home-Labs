//go:build ignore

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	dir := os.Getenv("ROOTLESSKIT_STATE_DIR")
	if os.Getenv("_DOCKERD_ROOTLESS_CHILD") != "1" || dir == "" {
		os.Exit(1)
	}
	client := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", dir+"/api.sock")
		},
	}}
	const endpoint = "http://localhost/v1/ports"
	r, err := client.Get(endpoint)
	if err != nil {
		panic(err)
	}
	defer r.Body.Close()
	var ports []struct {
		ID   int
		Spec struct {
			ParentPort int
			Proto      string
		}
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&ports) != nil || len(ports) != 2 ||
		ports[0].ID == ports[1].ID || ports[0].Spec.Proto == ports[1].Spec.Proto {
		panic(fmt.Sprintf("guest port mismatch: status=%d ports=%v", r.StatusCode, ports))
	}
	for _, p := range ports {
		if p.Spec.ParentPort != 18080 || (p.Spec.Proto != "tcp4" && p.Spec.Proto != "tcp6") || p.ID <= 0 {
			panic("unexpected guest port")
		}
	}
	for _, p := range ports {
		req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/%d", endpoint, p.ID), nil)
		if err != nil {
			panic(err)
		}
		res, err := client.Do(req)
		if err != nil {
			panic(err)
		}
		defer res.Body.Close()
		if res.StatusCode/100 != 2 {
			panic(res.Status)
		}
	}
}
