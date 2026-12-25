package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogPasang131(t *testing.T) {
	t.Setenv("HL_CATALOG", "")
	m := &module{auth: &auth{dir: t.TempDir()}}
	locked := 0
	for id := range templates {
		if _, ok := m.locks(id); ok {
			locked++
		}
	}
	if locked == 0 {
		t.Fatal("tidak ada resep terkunci dari digest bawaan tanpa HL_CATALOG")
	}
	ui, e := os.ReadFile("../../web/src/Modules.vue")
	if e != nil || !strings.Contains(string(ui), "installBadge") || strings.Contains(string(ui), `: "Detail"`) {
		t.Fatal("tombol Pasang katalog", e)
	}
	installer, e := os.ReadFile("../../install.sh")
	if e != nil || !strings.Contains(string(installer), "wireguard-tools openvpn") || !strings.Contains(string(installer), "HL_CATALOG=1") {
		t.Fatal("dependensi installer", e)
	}
}
