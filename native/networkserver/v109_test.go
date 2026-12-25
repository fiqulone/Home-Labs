package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExternalDownGuard109(t *testing.T) {
	s := &server{dir: t.TempDir(), stats: map[string]*counter{}, failed: map[string]string{}, active: map[string]bool{}}
	t.Setenv("WG_EXTERNAL_ALLOW", "")
	r := httptest.NewRequest("POST", "/api/tunnels/wg0/external-down", strings.NewReader(`{}`))
	r.SetPathValue("name", "wg0")
	code, err := s.externalDown(httptest.NewRecorder(), r)
	if code != 403 || err == nil {
		t.Fatal(code, err)
	}
	r = httptest.NewRequest("POST", "/api/tunnels/wg0/external-down", strings.NewReader(`{"Confirm":"lain"}`))
	r.SetPathValue("name", "wg0")
	code, err = s.externalDown(httptest.NewRecorder(), r)
	if code != 403 || err == nil {
		t.Fatal(code, err)
	}
	if externalAllowed("wg0") {
		t.Fatal("allowlist kosong diterima")
	}
	t.Setenv("WG_EXTERNAL_ALLOW", "wg9, wg0")
	if !externalAllowed("wg0") || externalAllowed("wg1") {
		t.Fatal("allowlist salah")
	}
}
