package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestLegacyImageUpdateCheck86(t *testing.T) {
	home, d := t.TempDir(), t.TempDir()
	if os.WriteFile(d+"/account", []byte("pending"), 0600) != nil || Register(d, home) != nil {
		t.Fatal("volume")
	}
	m := (&auth{dir: d}).modules(http.NewServeMux(), "localhost", home)
	id := "qbittorrent"
	dir := m.appDir(id)
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("folder aplikasi")
	}
	current := "sha256:" + strings.Repeat("a", 64)
	next := "sha256:" + strings.Repeat("b", 64)
	key := strings.Repeat("c", 64)
	legacy := "lscr.io/linuxserver/qbittorrent@" + current
	if atomicWrite(dir+"/compose.yaml", obj{"services": obj{"app": obj{"image": legacy}}}) != nil ||
		atomicWrite(d+"/installed-"+id, obj{"manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino, "id": id}) != nil ||
		atomicWrite(d+"/resume-"+id, resumePlan{Services: map[string]resumeService{"app": {ID: key}}}) != nil {
		t.Fatal("instalasi legacy")
	}
	m.engine = func(ctx context.Context, verb, path string) ([]byte, error) {
		if verb != "GET" || path != "/containers/json?all=true" {
			t.Fatal(verb, path)
		}
		return json.Marshal([]container{{ID: key, ImageID: current, Names: []string{"qbittorrent-app"}, Labels: map[string]string{"com.docker.compose.project": "homelabs-" + id, "com.docker.compose.service": "app"}}})
	}
	reads := 0
	failed := m.scanImages(context.Background(), func(ctx context.Context, ref string) ([]byte, error) {
		reads++
		if ref == "ghcr.io/linuxserver/qbittorrent:latest" {
			return json.Marshal(obj{"manifests": []obj{{"digest": next, "platform": obj{"architecture": runtime.GOARCH, "os": "linux"}}}})
		}
		if ref != "ghcr.io/linuxserver/qbittorrent@"+next {
			t.Fatal(ref)
		}
		return json.Marshal(obj{"config": obj{"digest": next}})
	})
	rows, _ := m.imageReport()
	if failed || reads == 0 || rows[key].State != "Update" {
		t.Fatal("pin legacy lscr.io tidak diperiksa update-nya", failed, reads, rows)
	}
	foreign := "lscr.io/linuxserver/qbittorrent-lain@" + current
	if atomicWrite(dir+"/compose.yaml", obj{"services": obj{"app": obj{"image": foreign}}}) != nil ||
		atomicWrite(d+"/installed-"+id, obj{"manifest": digest(dir + "/compose.yaml"), "inode": identity(dir).Ino, "id": id}) != nil {
		t.Fatal("instalasi asing")
	}
	reads = 0
	failed = m.scanImages(context.Background(), func(ctx context.Context, ref string) ([]byte, error) {
		reads++
		return nil, nil
	})
	rows, _ = m.imageReport()
	if failed || reads != 0 || rows[key].State != "Terkunci" {
		t.Fatal("image repo lain harus tetap terkunci", failed, reads, rows)
	}
}
