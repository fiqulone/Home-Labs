package httpapi

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

type imageStatus struct {
	App     string `json:"app"`
	Service string `json:"service"`
	State   string `json:"status"`
	At      int64  `json:"checkedAt"`
}
type imageCache struct {
	sync.RWMutex
	rows     map[string]imageStatus
	revision int64
	wake     chan struct{}
}

func (m *module) imageReport() (map[string]imageStatus, int64) {
	m.images.RLock()
	defer m.images.RUnlock()
	return m.images.rows, m.images.revision
}
func (m *module) checkSoon() {
	select {
	case m.images.wake <- struct{}{}:
	default:
	}
}

var digestPattern = regexp.MustCompile("^sha256:[a-f0-9]{64}$")

type manifestRead func(context.Context, string) ([]byte, error)

func dockerManifest(ctx context.Context, ref string) ([]byte, error) {
	return exec.CommandContext(ctx, "docker", "manifest", "inspect", ref).Output()
}
func configDigest(ctx context.Context, ref string, read manifestRead) string {
	for i := 0; i < 2; i++ {
		var doc struct {
			Config    struct{ Digest string }
			Manifests []struct {
				Digest   string
				Platform struct{ OS, Architecture string }
			}
		}
		b, e := read(ctx, ref)
		if e != nil || json.Unmarshal(b, &doc) != nil {
			return ""
		}
		if len(doc.Manifests) == 0 && digestPattern.MatchString(doc.Config.Digest) {
			return doc.Config.Digest
		}
		var found string
		for _, v := range doc.Manifests {
			if v.Platform.OS == "linux" && v.Platform.Architecture == runtime.GOARCH {
				if found != "" || !digestPattern.MatchString(v.Digest) {
					return ""
				}
				found = v.Digest
			}
		}
		if found == "" || i > 0 {
			return ""
		}
		ref = ref[:strings.LastIndex(ref, ":")] + "@" + found
	}
	return ""
}
func pinnedFor(ref, image string) bool {
	cut := strings.LastIndex(ref, ":")
	repo, digest, ok := strings.Cut(image, "@")
	if cut < 0 || !ok || !digestPattern.MatchString(digest) {
		return false
	}
	ref = ref[:cut]
	if repo == ref {
		return true
	}
	return strings.HasPrefix(ref, "ghcr.io/linuxserver/") && repo == "lscr.io/linuxserver/"+strings.TrimPrefix(ref, "ghcr.io/linuxserver/")
}
func (m *module) scanImages(ctx context.Context, read manifestRead) bool {
	rows, e := m.containers(ctx)
	if e != nil {
		return true
	}
	failed := false
	result := map[string]imageStatus{}
	cache := map[string]string{}
	for _, c := range rows {
		if c["managed"] != true {
			continue
		}
		id := strings.TrimPrefix(c["project"].(string), "homelabs-")
		service := c["service"].(string)
		key := c["id"].(string)
		var plan resumePlan
		if !readJSON(m.dir+"/resume-"+id, &plan) || plan.Services[service].ID != key || !dockerID.MatchString(key) {
			continue
		}
		status := "Terkunci"
		ref := templates[id].Services[service].Image
		var spec struct {
			Services map[string]struct{ Image string }
		}
		if ref != "" && readJSON(m.appDir(id)+"/compose.yaml", &spec) && pinnedFor(ref, spec.Services[service].Image) {
			next, ok := cache[ref]
			if !ok {
				child, cancel := context.WithTimeout(ctx, 180*time.Second)
				next = configDigest(child, ref, read)
				cancel()
				cache[ref] = next
			}
			current, _ := c["imageID"].(string)
			switch {
			case next == "" || !digestPattern.MatchString(current):
				status = "Gagal diperiksa"
				failed = true
			case next != current:
				status = "Update"
			default:
				status = "Terkini"
			}
		}
		result[key] = imageStatus{id, service, status, time.Now().Unix()}
	}
	m.images.Lock()
	m.images.rows = result
	m.images.revision = time.Now().UnixMilli()
	m.images.Unlock()
	return failed
}
func (m *module) watchImages(done <-chan struct{}) {
	if socket() == "" || os.Getenv("HL_IMAGE_CHECK") == "0" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-done:
			cancel()
		case <-ctx.Done():
		}
	}()
	delay := time.Second
	retry := time.Minute
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.images.wake:
		case <-time.After(delay):
		}
		if !m.ready() {
			delay = 30 * time.Second
			continue
		}
		if m.scanImages(ctx, dockerManifest) {
			delay = retry
			retry = min(2*retry, time.Hour)
		} else {
			delay = 6 * time.Hour
			retry = time.Minute
		}
	}
}
