package httpapi

import (
	"strings"
	"testing"
)

func TestLayarPlayer126(t *testing.T) {
	player, err := layarSource.ReadFile("layarrumah/frontend/src/Player.tsx")
	if err != nil {
		t.Fatal(err)
	}
	css, err := layarSource.ReadFile("layarrumah/frontend/src/family.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pmid", "Episode berikutnya", "Film acak untukmu", "Acak lagi", "orientation", "landscape", "Picture-in-picture", "Kunci layar", "Stretch", "Crop 16:9"} {
		if !strings.Contains(string(player), want) {
			t.Fatalf("player tidak memuat %q", want)
		}
	}
	for _, want := range []string{".stage.off .pui", ".pb.xl", "min-width:700px) and (max-width:1100px", "orientation:landscape"} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("css player tidak memuat %q", want)
		}
	}
}
