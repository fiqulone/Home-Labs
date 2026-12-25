package httpapi

import (
	"strings"
	"testing"
)

func TestLayarPlayer128(t *testing.T) {
	player, err := layarSource.ReadFile("layarrumah/frontend/src/Player.tsx")
	if err != nil {
		t.Fatal(err)
	}
	css, err := layarSource.ReadFile("layarrumah/frontend/src/family.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Putar terus menerus", "loop={loop}", "layar-loop", "pback", "prow2", "pswitch"} {
		if !strings.Contains(string(player), want) {
			t.Fatalf("player tidak memuat %q", want)
		}
	}
	if strings.Contains(string(player), "<select") {
		t.Fatal("player masih memakai select popup")
	}
	for _, want := range []string{".pback{position:absolute", "#player{", "border-radius:0", ".pside{background:#0B1F1C;border-radius:0", "--rail:232px"} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("css player tidak memuat %q", want)
		}
	}
}
