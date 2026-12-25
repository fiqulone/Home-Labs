package httpapi

import (
	"strings"
	"testing"
)

func TestLayarPlayer127(t *testing.T) {
	player, err := layarSource.ReadFile("layarrumah/frontend/src/Player.tsx")
	if err != nil {
		t.Fatal(err)
	}
	css, err := layarSource.ReadFile("layarrumah/frontend/src/family.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"setPseudo(true)", "pwrap${pseudo", "Film acak untukmu"} {
		if !strings.Contains(string(player), want) {
			t.Fatalf("player tidak memuat %q", want)
		}
	}
	for _, gone := range []string{"Acak lagi", "Layar penuh tidak didukung"} {
		if strings.Contains(string(player), gone) {
			t.Fatalf("player masih memuat %q", gone)
		}
	}
	for _, want := range []string{".pwrap.pseudo", "rotate(90deg)", "100dvh", "100dvw"} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("css player tidak memuat %q", want)
		}
	}
}
