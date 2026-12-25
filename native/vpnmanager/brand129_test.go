package main

import (
	"strings"
	"testing"
)

func TestBrandVPNManager129(t *testing.T) {
	for _, name := range []string{"web/index.html", "web/login.html"} {
		raw, err := webFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "Rumah VPN") || !strings.Contains(string(raw), "VPN Manager") {
			t.Fatalf("%s nama tampil harus VPN Manager", name)
		}
	}
}
