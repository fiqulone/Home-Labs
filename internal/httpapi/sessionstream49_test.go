package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStreams49(t *testing.T) {
	a := auth{sessions: map[string]time.Time{"owner": time.Now().Add(time.Minute), "other": time.Now().Add(200 * time.Millisecond)}}
	open := func(k string) <-chan struct{} {
		r := httptest.NewRequest("GET", "/_core/events", nil)
		r.AddCookie(&http.Cookie{Name: "hl_session", Value: k})
		ctx, stop := a.streamContext(r)
		t.Cleanup(stop)
		return ctx.Done()
	}
	x, y, z := open("owner"), open("owner"), open("other")
	a.mu.Lock()
	a.endSession("owner")
	a.mu.Unlock()
	for _, ch := range []<-chan struct{}{x, y, open("owner"), z} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("stream masih aktif")
		}
	}
}
