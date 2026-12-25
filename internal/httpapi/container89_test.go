package httpapi

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPortsFreeBindAddress89(t *testing.T) {
	for _, tc := range []struct {
		ip   string
		free bool
	}{
		{"192.168.1.10", true},
		{"10.8.0.1", true},
		{"127.0.0.2", true},
		{"fd00::10", true},
		{"127.0.0.1", false},
		{"::1", true},
		{"0.0.0.0", false},
		{"::", false},
		{"", false},
	} {
		m := &module{engine: func(_ context.Context, _, _ string) ([]byte, error) {
			return json.Marshal([]obj{{"Id": "asing", "Names": []string{"/asing"}, "Ports": []obj{{"IP": tc.ip, "PublicPort": 8080, "PrivatePort": 80, "Type": "tcp"}}}})
		}}
		if got := m.portsFree(context.Background(), []string{"8080/tcp"}); got != tc.free {
			t.Fatal(tc.ip, got, tc.free)
		}
		if !m.portsFree(context.Background(), []string{"8080/udp", "8081/tcp"}) {
			t.Fatal("port atau protokol lain ikut terblokir", tc.ip)
		}
	}
}
