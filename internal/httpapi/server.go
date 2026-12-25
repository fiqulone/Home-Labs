package httpapi

import (
	"context"
	"encoding/json"
	"fmt"

	"homelabs/internal/monitor"
	"homelabs/web"
	"io/fs"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"
)

type privateWriter struct {
	http.ResponseWriter
	auth    *auth
	request *http.Request
}

var privateWriteTimeout = 60 * time.Second

func watchStreamCancel(ctx context.Context, w http.ResponseWriter) func() {
	ctl := http.NewResponseController(w)
	var mu sync.Mutex
	finished := false
	go func() {
		<-ctx.Done()
		mu.Lock()
		defer mu.Unlock()
		if !finished {
			ctl.SetWriteDeadline(time.Now())
		}
	}()
	return func() {
		mu.Lock()
		finished = true
		mu.Unlock()
		ctl.SetWriteDeadline(time.Time{})
	}
}

func (w privateWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w privateWriter) Write(data []byte) (int, error) {
	if !w.auth.valid(w.request) {
		return 0, fs.ErrPermission
	}
	http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(privateWriteTimeout))
	return w.ResponseWriter.Write(data)
}

type eventFrames struct {
	mu       sync.Mutex
	ready    bool
	seq      uint64
	revision int64
	storage  obj
	data     obj
	version  uint64
	snapshot []byte
	metrics  []byte
}

func (c *eventFrames) frame(data, storage obj, revision int64, seen uint64, first bool) (string, []byte, uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	seq, _ := data["seq"].(uint64)
	same := c.ready && seq == c.seq && revision == c.revision && reflect.ValueOf(storage).Pointer() == reflect.ValueOf(c.storage).Pointer()
	if !same {
		if !c.ready || reflect.ValueOf(storage).Pointer() != reflect.ValueOf(c.storage).Pointer() && !reflect.DeepEqual(c.storage, storage) {
			c.version++
		}
		c.ready, c.seq, c.revision, c.storage, c.data, c.snapshot, c.metrics = true, seq, revision, storage, data, nil, nil
	}
	if first || seen != c.version {
		if c.snapshot == nil {
			b, e := json.Marshal(c.data)
			if e != nil {
				return "", nil, c.version, false
			}
			c.snapshot = b
		}
		return "snapshot", c.snapshot, c.version, true
	}
	if c.metrics == nil {
		trimmed := obj{}
		for k, v := range c.data {
			if k != "storage" && k != "deploy" {
				trimmed[k] = v
			}
		}
		b, e := json.Marshal(trimmed)
		if e != nil {
			return "", nil, c.version, false
		}
		c.metrics = b
	}
	return "metrics", c.metrics, c.version, true
}

type sharedStorageCache struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	compute func(any) obj
	baseID  uintptr
	value   obj
	at      time.Time
}

func storageBaseID(base any) uintptr {
	value := reflect.ValueOf(base)
	if value.Kind() == reflect.Map && !value.IsNil() {
		return value.Pointer()
	}
	return 0
}
func (c *sharedStorageCache) get(data obj) obj {
	c.mu.Lock()
	defer c.mu.Unlock()
	base := data["storage"]
	id := storageBaseID(base)
	now := c.now()
	if c.value != nil && id == c.baseID && now.Sub(c.at) < c.ttl {
		return c.value
	}
	c.value = c.compute(base)
	c.baseID = id
	c.at = now
	return c.value
}

func Handler(host, dir string, cache *monitor.Cache, share http.Handler) (http.Handler, error) {
	return handler(host, dir, cache, share, http.NewServeMux())
}
func handler(host, dir string, cache *monitor.Cache, share http.Handler, mux *http.ServeMux) (http.Handler, error) {
	return handlerHome(host, dir, cache, share, mux, "/HOME")
}
func handlerHome(host, dir string, cache *monitor.Cache, share http.Handler, mux *http.ServeMux, home string) (http.Handler, error) {
	a, err := load(dir)
	if err != nil {
		return nil, err
	}
	assets, _ := fs.Sub(web.Assets, "dist")
	page, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, err
	}

	mod := a.modules(mux, host, home)
	mod.cache = cache
	if share != nil {
		go mod.watchLayarFiles(cache.Done)
	}
	go func() {
		<-cache.Done
		mod.visits.Lock()
		defer mod.visits.Unlock()
		for _, srv := range mod.visits.servers {
			srv.Close()
		}
	}()
	mod.reconcile()
	go mod.watch(cache.Done)
	go mod.monitorVolumes(cache.Done)
	go mod.recoverBoot(cache.Done)
	go mod.watchImages(cache.Done)
	mux.Handle("GET /assets/", http.FileServer(http.FS(assets)))
	for _, path := range []string{"/{$}", "/login", "/welcome", "/setup"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
		})
	}
	for _, path := range []string{"login", "logout", "setup"} {
		mux.HandleFunc("POST /_core/"+path, a.post)
	}
	for _, path := range []string{"files", "files/preview", "files/download"} {
		mux.HandleFunc("GET /_core/"+path, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("browse") == "1" {
				if share != nil {
					mod.browseFiles(w, r)
					return
				}
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if share != nil {
				share.ServeHTTP(w, r)
			} else {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		})
	}
	for _, path := range []string{"files/upload", "files/copy", "files/move"} {
		mux.HandleFunc("POST /_core/"+path, func(w http.ResponseWriter, r *http.Request) {
			if share != nil {
				mod.browseFiles(w, r)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
		})
	}
	mux.HandleFunc("GET /_core/session", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		a.touch(r)
		fmt.Fprint(w, `{"authenticated":true}`)
	})
	for _, path := range []string{"storage", "network", "system"} {
		mux.HandleFunc("GET /_core/"+path, func(w http.ResponseWriter, r *http.Request) {
			data, _ := cache.Read()
			if path == "system" {
				data["storage"] = mod.storage(data["storage"])
			}
			var result any = data
			if path == "storage" {
				result = mod.storage(data["storage"])
			} else if path == "network" {
				result = data["interfaces"]
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result)
		})
	}
	shared := &sharedStorageCache{ttl: 5 * time.Second, now: time.Now, compute: mod.storage}
	sharedStorage := shared.get
	frames := &eventFrames{}
	mux.HandleFunc("GET /_core/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Accel-Buffering", "no")
		ctl := http.NewResponseController(w)
		var seen uint64
		first := true
		for {
			data, changed := cache.Read()
			storage := sharedStorage(data)
			data["storage"] = storage
			_, revision := mod.imageReport()
			data["imageRevision"] = revision
			name, b, version, ok := frames.frame(data, storage, revision, seen, first)
			if !ok {
				return
			}
			seen, first = version, false
			ctl.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, e := fmt.Fprintf(w, "id: %v\nevent: %s\ndata: %s\n\n", data["seq"], name, b); e != nil || ctl.Flush() != nil {
				return
			}
		wait:
			for {
				timer := time.NewTimer(eventsPing)
				select {
				case <-r.Context().Done():
					timer.Stop()
					return
				case <-changed:
					timer.Stop()
					break wait
				case <-timer.C:
					if _, ok := a.status(); !ok || !a.valid(r) {
						return
					}
					ctl.SetWriteDeadline(time.Now().Add(5 * time.Second))
					if _, e := fmt.Fprint(w, ": ping\n\n"); e != nil || ctl.Flush() != nil {
						return
					}
				}
			}
			if _, ok := a.status(); !ok || !a.valid(r) {
				return
			}
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; style-src 'self' 'unsafe-inline'; font-src 'self' data:; img-src 'self' data:; object-src 'none'; base-uri 'none'")
		localHost := host
		loopHost := host
		if r.TLS == nil {
			if i := strings.LastIndex(host, ":"); i > 0 {
				localHost = "localhost" + host[i:]
				loopHost = "127.0.0.1" + host[i:]
			}
		}
		if (r.Host != host && r.Host != localHost && r.Host != loopHost) || r.Header.Get("Forwarded") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Cf-Connecting-Ip") != "" {
			w.WriteHeader(403)
			return
		}
		if (r.Method != "GET" && r.Method != "HEAD") && r.Header.Get("Origin") != requestOrigin(r) {
			w.WriteHeader(403)
			return
		}
		path := r.URL.Path
		if r.URL.EscapedPath() != path || strings.Contains(path, "//") || strings.Contains(path, "/.") {
			http.NotFound(w, r)
			return
		}
		pending, ok := a.status()
		if !ok {
			w.WriteHeader(503)
			return
		}
		switch {
		case path == "/welcome" || path == "/setup" || path == "/_core/setup":
			if !pending {
				http.NotFound(w, r)
				return
			}
		case path == "/login" || path == "/_core/login" || strings.HasPrefix(path, "/assets/"):
		case !a.valid(r):
			if strings.HasPrefix(path, "/_core/") {
				w.WriteHeader(401)
				return
			}
			target := "/login"
			if pending {
				target = "/welcome"
			}
			http.Redirect(w, r, target, 303)
			return
		}
		if path == "/_core/login" && r.Method == "POST" && r.Header.Get("X-Passkey") != "" {
			mod.keys(w, r)
			return
		}
		privateFile := strings.HasSuffix(path, "/download") || strings.HasSuffix(path, "/preview")
		if strings.HasPrefix(path, "/_core/") && (privateFile || strings.HasSuffix(path, "/events") || strings.HasSuffix(path, "/stream") || strings.HasSuffix(path, "/ws")) {
			ctx, stop := a.streamContext(r)
			defer stop()
			r = r.WithContext(ctx)
			if !strings.HasSuffix(path, "/ws") {
				defer watchStreamCancel(ctx, w)()
			}
		}
		if strings.HasPrefix(path, "/_core/") && privateFile {
			w = privateWriter{w, a, r}
		}
		mux.ServeHTTP(w, r)
	}), nil
}

func Configured(dir string) bool { a, e := load(dir); return e == nil && a.admin.Username != "" }
func requestOrigin(r *http.Request) string {
	if r.TLS != nil {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}
