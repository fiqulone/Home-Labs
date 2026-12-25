package httpapi

import (
	"bufio"
	"context"
	"fmt"
	"homelabs/internal/monitor"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if _, e := load(dir); e == nil {
		t.Fatal("missing state")
	}
	if e := Init(dir); e != nil || Init(dir) == nil {
		t.Fatal("init")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cache := monitor.Start(ctx, t.TempDir())
	host := "127.0.0.1:8787"
	h, e := Handler(host, dir, cache, nil)
	if e != nil {
		t.Fatal(e)
	}
	call := func(method, path string, c *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(`{"username":"operator","password":"ExampleTest123"}`))
		r.Header.Set("Origin", "http://"+host)
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, p := range []string{"events", "files", "session", "terminal", "system"} {
		if call("GET", "/_core/"+p, nil).Code != 401 {
			t.Fatal(p)
		}
	}
	results := make(chan int, 2)
	for range 2 {
		go func() {
			w := call("POST", "/_core/setup", nil)
			if w.Header().Get("Set-Cookie") != "" {
				results <- 0
				return
			}
			results <- w.Code
		}()
	}
	if x, y := <-results, <-results; x+y != 707 {
		t.Fatal(x, y)
	}
	h, e = Handler(host, dir, cache, nil)
	if e != nil {
		t.Fatal(e)
	}
	if call("GET", "/setup", nil).Code != 404 || call("GET", "/", nil).Header().Get("Location") != "/login" {
		t.Fatal("lock")
	}
	w := call("POST", "/_core/login", nil)
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || call("GET", "/_core/session", c).Code != 200 {
		t.Fatal("session")
	}
	server := httptest.NewServer(h)
	defer server.Close()
	for range 2 {
		r, _ := http.NewRequest("GET", server.URL+"/_core/events", nil)
		r.Host = host
		r.AddCookie(c)
		res, e := server.Client().Do(r)
		if e != nil {
			t.Fatal(e)
		}
		scan := bufio.NewScanner(res.Body)
		for _, prefix := range []string{"id: ", "event: snapshot", "data: "} {
			if !scan.Scan() || !strings.HasPrefix(scan.Text(), prefix) {
				t.Fatal(fmt.Sprint(scan.Text()))
			}
		}
		res.Body.Close()
	}
	if call("POST", "/_core/logout", c).Code != 303 || call("GET", "/_core/session", c).Code != 401 {
		t.Fatal("logout")
	}
	if e := os.Remove(filepath.Join(dir, "account")); e != nil || call("GET", "/setup", nil).Code != 503 {
		t.Fatal("fail closed")
	}
}
