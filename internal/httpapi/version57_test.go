package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestVersionConsistency57(t *testing.T) {
	if panelVersion != 119 || Version() != 119 {
		t.Fatal("versi panel", panelVersion)
	}
	installer, e := os.ReadFile("../../tools/install.py")
	if e != nil || !strings.Contains(string(installer), "PANEL_VERSION = "+strconv.Itoa(panelVersion)) {
		t.Fatal("versi installer tidak cocok", e)
	}
	ui, e := os.ReadFile("../../web/src/Modules.vue")
	if e != nil || !strings.Contains(string(ui), "Home Labs v"+strconv.Itoa(panelVersion)+" · Linux") {
		t.Fatal("versi UI tidak cocok", e)
	}
}

func TestPanelUpdateVersion57(t *testing.T) {
	t.Setenv("HL_RELEASE_URL", "")
	dir := t.TempDir()
	m := (&auth{dir: dir}).modules(http.NewServeMux(), "localhost", dir)
	check := func(latest int, available bool, status string) {
		t.Helper()
		if atomicWrite(dir+"/release.json", releaseInfo{latest}) != nil {
			t.Fatal("manifest")
		}
		w := httptest.NewRecorder()
		m.panel(w, httptest.NewRequest("POST", "/_core/updates/check", nil))
		var out obj
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out["current"] != float64(panelVersion) || out["latest"] != float64(latest) || out["available"] != available || out["status"] != status {
			t.Fatal(latest, w.Code, out)
		}
		w = httptest.NewRecorder()
		m.panel(w, httptest.NewRequest("GET", "/_core/updates", nil))
		out = obj{}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out["current"] != float64(panelVersion) || out["available"] != available {
			t.Fatal("tersimpan", latest, w.Code, out)
		}
	}
	check(panelVersion, false, "Diperiksa")
	check(panelVersion+1, true, "Diperiksa")
	check(panelVersion-1, false, "Manifest lebih lama dari panel")
}
