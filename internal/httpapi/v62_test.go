package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEventFrames62(t *testing.T) {
	frames := &eventFrames{}
	storage := obj{"volumes": []obj{{"id": "home", "usedBytes": uint64(10)}}}
	data := func(seq uint64, store obj, revision int64) obj {
		return obj{"seq": seq, "at": int64(100), "deploy": nil, "storage": store, "imageRevision": revision}
	}
	snapshots := make([][]byte, 50)
	var group sync.WaitGroup
	for tab := 0; tab < 50; tab++ {
		group.Add(1)
		go func(tab int) {
			defer group.Done()
			name, b, version, ok := frames.frame(data(7, storage, 3), storage, 3, 0, true)
			if !ok || name != "snapshot" || version != 1 || !bytes.Contains(b, []byte(`"storage"`)) {
				t.Error("snapshot tab", tab, name, version, ok)
				return
			}
			snapshots[tab] = b
		}(tab)
	}
	group.Wait()
	for tab, b := range snapshots {
		if b == nil || &b[0] != &snapshots[0][0] {
			t.Fatal("snapshot tab", tab, "dikodekan ulang")
		}
	}
	name, metrics, version, ok := frames.frame(data(8, storage, 3), storage, 3, 1, false)
	if !ok || name != "metrics" || version != 1 || bytes.Contains(metrics, []byte(`"storage"`)) || bytes.Contains(metrics, []byte(`"deploy"`)) {
		t.Fatal("metrics", name, version, ok, metrics)
	}
	_, again, _, _ := frames.frame(data(8, storage, 3), storage, 3, 1, false)
	if &again[0] != &metrics[0] {
		t.Fatal("metrics dikodekan ulang")
	}
	changed := obj{"volumes": []obj{{"id": "home", "usedBytes": uint64(11)}}}
	name, b, version, ok := frames.frame(data(9, changed, 3), changed, 3, 1, false)
	if !ok || name != "snapshot" || version != 2 || !bytes.Contains(b, []byte(`"usedBytes":11`)) {
		t.Fatal("storage berubah", name, version, ok, b)
	}
	name, b, version, ok = frames.frame(data(9, changed, 4), changed, 4, 2, false)
	if !ok || name != "metrics" || version != 2 || !bytes.Contains(b, []byte(`"imageRevision":4`)) {
		t.Fatal("revisi gambar", name, version, ok, b)
	}
}

func TestTabsGoroutine62(t *testing.T) {
	a := &auth{sessions: map[string]time.Time{"tab": time.Now().Add(time.Minute)}}
	open := func() func() {
		r := httptest.NewRequest("GET", "/_core/events", nil)
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "tab"})
		_, stop := a.streamContext(r)
		return stop
	}
	open()()
	runtime.GC()
	baseline := runtime.NumGoroutine()
	stops := []func(){}
	for tab := 0; tab < 50; tab++ {
		stops = append(stops, open())
	}
	for _, stop := range stops {
		stop()
	}
	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > baseline+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > baseline+2 {
		t.Fatal("goroutine tab tidak kembali", baseline, got)
	}
}

func TestCatalogRecount62(t *testing.T) {
	t.Setenv("HL_DOCKER_SOCKET", "")
	t.Setenv("HL_CATALOG", "")
	var apps []app
	if json.Unmarshal(catalog, &apps) != nil || len(apps) != 30 || len(templates) != 26 || len(nativeApps) != 3 {
		t.Fatal("hitung ulang", len(apps), len(templates), len(nativeApps))
	}
	seen := map[string]bool{}
	categories := map[string]int{}
	images := map[string]bool{}
	for _, a := range apps {
		if seen[a.ID] || a.ID == "immich" || a.ID == "wireguard" {
			t.Fatal("duplikat atau terlarang", a.ID)
		}
		seen[a.ID] = true
		categories[a.Category]++
		_, native := nativeApps[a.ID]
		tpl, recipe := templates[a.ID]
		if native == recipe && a.ID != layarID {
			t.Fatal("native/resep tidak eksklusif", a.ID, native, recipe)
		}
		for _, s := range tpl.Services {
			images[s.Image] = true
			for _, arch := range []string{"amd64", "arm64"} {
				if !digestPattern.MatchString(availablePins[s.Image][arch]) {
					t.Fatal("pin", s.Image, arch)
				}
			}
		}
	}
	for id := range templates {
		if !seen[id] {
			t.Fatal("resep yatim", id)
		}
	}
	for id := range nativeApps {
		if !seen[id] {
			t.Fatal("native yatim", id)
		}
	}
	if len(images) != 28 || len(availablePins) != len(images) {
		t.Fatal("image/pin", len(images), len(availablePins))
	}
	for ref := range availablePins {
		if !images[ref] {
			t.Fatal("pin yatim", ref)
		}
	}
	want := map[string]int{"Media": 4, "Berkas": 4, "Jaringan": 8, "Unduhan": 3, "Database": 8, "Produktivitas": 1, "Rumah": 1, "Keamanan": 1}
	for name, count := range want {
		if categories[name] != count {
			t.Fatal("kategori", name, categories[name], count)
		}
	}
	dir, home := t.TempDir(), t.TempDir()
	mux := http.NewServeMux()
	(&auth{dir: dir}).modules(mux, "localhost", home)
	call := func(path string, code int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var listed []app
	if json.Unmarshal(call("/_core/apps", 200), &listed) != nil || len(listed) != 30 || listed[0].ID != "jellyfin" || listed[1].ID != "layarrumah" || listed[29].ID != "vaultwarden" {
		t.Fatal("daftar katalog", len(listed))
	}
	var detail app
	if json.Unmarshal(call("/_core/apps/qucloud", 200), &detail) != nil || !detail.Native || detail.Port != 8080 || !slices.Contains(detail.Setup, "adminEmail") || len(detail.Images) != 0 {
		t.Fatal("detail native", detail)
	}
	if json.Unmarshal(call("/_core/apps/jellyfin", 200), &detail) != nil || detail.Native || detail.Ready || !detail.Locked || !slices.IsSorted(detail.Images) || len(detail.Images) == 0 {
		t.Fatal("detail resep", detail)
	}
	call("/_core/apps/tidak-ada", 404)
}

func TestPowerGate62(t *testing.T) {
	dir, home := t.TempDir(), t.TempDir()
	a := &auth{dir: dir, sessions: map[string]time.Time{"tab": time.Now().Add(time.Minute)}}
	mux := http.NewServeMux()
	m := a.modules(mux, "localhost", home)
	host, e := os.Hostname()
	if e != nil || host == "" {
		t.Fatal("hostname")
	}
	call := func(path, body string) int {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: "tab"})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}
	good := fmt.Sprintf(`{"hostname":%q}`, host)
	t.Setenv("HL_POWER", "")
	if call("/_core/system/restart", good) != 403 || call("/_core/system/shutdown", good) != 403 {
		t.Fatal("daya mati harus ditolak")
	}
	t.Setenv("HL_POWER", "1")
	if call("/_core/system/restart", good) != 403 {
		t.Fatal("tanpa verifikasi ulang harus ditolak")
	}
	m.proof["tab"] = time.Now().Add(-time.Minute)
	if call("/_core/system/restart", good) != 403 {
		t.Fatal("verifikasi kedaluwarsa harus ditolak")
	}
	m.proof["tab"] = time.Now().Add(time.Minute)
	if call("/_core/system/restart", `{"hostname":"bukan-host-ini"}`) != 403 || call("/_core/system/shutdown", "{") != 403 {
		t.Fatal("hostname/body salah harus ditolak")
	}
	if _, e := os.Lstat(dir + "/activities"); !os.IsNotExist(e) {
		t.Fatal("penolakan daya tidak boleh mencatat aktivitas", e)
	}
}

func TestCustomIconAspect62(t *testing.T) {
	for _, size := range []image.Rectangle{image.Rect(0, 0, 64, 16), image.Rect(0, 0, 16, 64)} {
		src := image.NewRGBA(size)
		for y := size.Min.Y; y < size.Max.Y; y++ {
			for x := size.Min.X; x < size.Max.X; x++ {
				src.Set(x, y, color.RGBA{255, 0, 0, 255})
			}
		}
		var raw bytes.Buffer
		if png.Encode(&raw, src) != nil {
			t.Fatal("png sumber")
		}
		icon := customIcon(raw.Bytes())
		encoded, ok := strings.CutPrefix(icon, "data:image/png;base64,")
		if !ok || len(icon) >= 8192 {
			t.Fatal("ikon", len(icon))
		}
		decoded, e := base64.StdEncoding.DecodeString(encoded)
		if e != nil {
			t.Fatal(e)
		}
		out, e := png.Decode(bytes.NewReader(decoded))
		if e != nil || out.Bounds() != image.Rect(0, 0, 32, 32) {
			t.Fatal("hasil ikon", e, out.Bounds())
		}
		_, _, _, center := out.At(16, 16).RGBA()
		if center == 0 {
			t.Fatal("tengah ikon kosong", size)
		}
		edge := image.Pt(16, 0)
		if size.Dx() < size.Dy() {
			edge = image.Pt(0, 16)
		}
		if _, _, _, alpha := out.At(edge.X, edge.Y).RGBA(); alpha != 0 {
			t.Fatal("rasio ikon diregangkan", size, alpha)
		}
	}
}
