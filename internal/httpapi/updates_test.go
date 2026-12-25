package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestImageMonitor38(t *testing.T) {
	home, d := t.TempDir(), t.TempDir()
	os.WriteFile(d+"/account", []byte("pending"), 0600)
	if Register(d, home) != nil {
		t.Fatal("volume")
	}
	m := (&auth{dir: d}).modules(http.NewServeMux(), "localhost", home)
	id := "jellyfin"
	dir := m.appDir(id)
	os.Mkdir(dir, 0700)
	current := "sha256:" + strings.Repeat("a", 64)
	next := "sha256:" + strings.Repeat("b", 64)
	key := strings.Repeat("c", 64)
	atomicWrite(dir+"/compose.yaml", obj{"services": obj{"app": obj{"image": "jellyfin/jellyfin@" + current}}})
	atomicWrite(d+"/installed-"+id, obj{"manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino, "id": id})
	atomicWrite(d+"/resume-"+id, resumePlan{Services: map[string]resumeService{"app": {ID: key}}})
	m.engine = func(ctx context.Context, verb, path string) ([]byte, error) {
		if verb != "GET" || path != "/containers/json?all=true" {
			t.Fatal(verb, path)
		}
		return json.Marshal([]container{{ID: key, ImageID: current, Names: []string{"sample"}, Labels: map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": "app"}}})
	}
	for want, hash := range map[string]string{"Update": next, "Terkini": current, "Gagal diperiksa": ""} {
		failed := m.scanImages(context.Background(), func(ctx context.Context, ref string) ([]byte, error) {
			if ref == "jellyfin/jellyfin:latest" {
				return json.Marshal(obj{"manifests": []obj{{"digest": next, "platform": obj{"architecture": runtime.GOARCH, "os": "linux"}}}})
			}
			if ref != "jellyfin/jellyfin@"+next {
				t.Fatal(ref)
			}
			return json.Marshal(obj{"config": obj{"digest": hash}})
		})
		rows, rev := m.imageReport()
		if failed != (hash == "") || rows[key].State != want || rev == 0 {
			t.Fatal(rows)
		}
	}
}

func TestVendorRegistry39(t *testing.T) {
	if os.Getenv("HL_TEST_VENDOR") != "1" {
		t.Skip()
	}
	ctx, cancel := context.WithTimeout(t.Context(), 180*time.Second)
	defer cancel()
	ref := templates["cloudflaretunnel"].Services["app"].Image
	got := configDigest(ctx, ref, dockerManifest)
	if !digestPattern.MatchString(got) {
		t.Fatal("registry unavailable")
	}
	t.Log(ref, got)
}

func TestLegacyRepository39(t *testing.T) {
	d := t.TempDir()
	os.Mkdir(d+"/recipes", 0700)
	m := (&auth{dir: d}).modules(http.NewServeMux(), "localhost", t.TempDir())
	ref := "lscr.io/linuxserver/qbittorrent:latest"
	old := "lscr.io/linuxserver/qbittorrent@sha256:" + strings.Repeat("b", 64)
	p := pinSet{Arch: runtime.GOARCH, Images: map[string]string{ref: old}}
	if atomicWrite(d+"/recipes/qbittorrent.lock", p) != nil {
		t.Fatal("write")
	}
	pins, ok := m.locks("qbittorrent")
	if !ok || pins.Images[templates["qbittorrent"].Services["app"].Image] != old {
		t.Fatal("legacy")
	}
	p.Images[ref] = "other/image@sha256:" + strings.Repeat("a", 64)
	atomicWrite(d+"/recipes/qbittorrent.lock", p)
	if _, ok = m.locks("qbittorrent"); ok {
		t.Fatal("repository")
	}
}
