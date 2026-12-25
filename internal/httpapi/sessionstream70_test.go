package httpapi

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"
)

func streamRequest70(k string) *http.Request {
	r := httptest.NewRequest("GET", "/_core/events", nil)
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: k})
	return r
}

func waitDone70(t *testing.T, done <-chan struct{}, limit time.Duration) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatal("stream tidak berhenti")
	}
}

func TestStreamExpiryCleanup70(t *testing.T) {
	a := &auth{sessions: map[string]time.Time{"tab": time.Now().Add(60 * time.Millisecond)}, maximum: map[string]time.Time{"tab": time.Now().Add(time.Hour)}}
	for i := 0; i < 10; i++ {
		ctx, stop := a.streamContext(streamRequest70("tab"))
		defer stop()
		defer waitDone70(t, ctx.Done(), 2*time.Second)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		left := len(a.streams) + len(a.sessions) + len(a.maximum)
		a.mu.Unlock()
		if left == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	t.Fatal("sesi habis meninggalkan entri", len(a.streams), len(a.sessions), len(a.maximum))
}

func TestStreamExtend70(t *testing.T) {
	a := &auth{sessions: map[string]time.Time{"tab": time.Now().Add(90 * time.Millisecond)}}
	ctx, stop := a.streamContext(streamRequest70("tab"))
	defer stop()
	time.Sleep(40 * time.Millisecond)
	a.mu.Lock()
	a.sessions["tab"] = time.Now().Add(220 * time.Millisecond)
	a.mu.Unlock()
	select {
	case <-ctx.Done():
		t.Fatal("stream berhenti padahal sesi diperpanjang")
	case <-time.After(110 * time.Millisecond):
	}
	waitDone70(t, ctx.Done(), 2*time.Second)
}

func TestStreamChurn70(t *testing.T) {
	sessions := map[string]time.Time{"shared": time.Now().Add(time.Minute)}
	for i := 0; i < 40; i++ {
		sessions[string(rune('a'+i%26))+string(rune('0'+i/26))] = time.Now().Add(time.Minute)
	}
	a := &auth{sessions: sessions}
	_, warm := a.streamContext(streamRequest70("shared"))
	warm()
	runtime.GC()
	baseline := runtime.NumGoroutine()
	stops := []func(){}
	for i := 0; i < 60; i++ {
		_, stop := a.streamContext(streamRequest70("shared"))
		stops = append(stops, stop)
	}
	for k := range sessions {
		_, stop := a.streamContext(streamRequest70(k))
		stops = append(stops, stop)
	}
	for _, stop := range stops {
		stop()
	}
	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > baseline+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > baseline+2 {
		t.Fatal("goroutine tab bocor", baseline, got)
	}
	a.mu.Lock()
	if len(a.streams) != len(sessions) {
		t.Fatal("channel per tab, bukan per sesi", len(a.streams), len(sessions))
	}
	for k := range sessions {
		a.endSession(k)
	}
	left := len(a.streams)
	a.mu.Unlock()
	if left != 0 {
		t.Fatal("streams tidak bersih sesudah endSession", left)
	}
}

func TestStreamConcurrentRevoke70(t *testing.T) {
	a := &auth{sessions: map[string]time.Time{"tab": time.Now().Add(time.Minute)}}
	dones := make([]<-chan struct{}, 50)
	var group sync.WaitGroup
	for i := range dones {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			ctx, stop := a.streamContext(streamRequest70("tab"))
			defer stop()
			dones[i] = ctx.Done()
			for j := 0; j < 50; j++ {
				_ = a.sessionValid("tab")
			}
		}(i)
	}
	group.Wait()
	a.mu.Lock()
	a.endSession("tab")
	a.mu.Unlock()
	for _, done := range dones {
		waitDone70(t, done, 2*time.Second)
	}
	ctx, stop := a.streamContext(streamRequest70("tab"))
	defer stop()
	waitDone70(t, ctx.Done(), time.Second)
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.streams) != 0 {
		t.Fatal("stream sesi dicabut membuat entri baru", len(a.streams))
	}
}

func TestStreamUnknown70(t *testing.T) {
	a := &auth{sessions: map[string]time.Time{"old": time.Now().Add(-time.Minute)}}
	for _, k := range []string{"", "missing", "old"} {
		ctx, stop := a.streamContext(streamRequest70(k))
		waitDone70(t, ctx.Done(), time.Second)
		stop()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.streams) != 0 {
		t.Fatal("token tidak sah membuat channel", len(a.streams))
	}
}
