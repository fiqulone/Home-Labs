package httpapi

import (
	"context"
	"net/http"
	"time"
)

var eventsPing = 15 * time.Second

func (a *auth) sessionValid(k string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return time.Now().Before(a.sessions[k])
}

func (a *auth) endSession(k string) {
	delete(a.sessions, k)
	delete(a.maximum, k)
	if ch := a.streams[k]; ch != nil {
		close(ch)
		delete(a.streams, k)
	}
}

func (a *auth) streamContext(r *http.Request) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(r.Context())
	k := token(r)
	a.mu.Lock()
	defer a.mu.Unlock()
	if !time.Now().Before(a.sessions[k]) {
		cancel()
		return ctx, cancel
	}
	if a.streams == nil {
		a.streams = make(map[string]chan struct{})
	}
	if a.streams[k] == nil {
		a.streams[k] = make(chan struct{})
	}
	revoked := a.streams[k]
	until := a.sessions[k]
	go func() {
		defer cancel()
		timer := time.NewTimer(time.Until(until))
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-revoked:
				return
			case <-timer.C:
				a.mu.Lock()
				expires := a.sessions[k]
				if !time.Now().Before(expires) {
					if a.streams[k] == revoked {
						a.endSession(k)
					}
					a.mu.Unlock()
					return
				}
				a.mu.Unlock()
				timer.Reset(time.Until(expires))
			}
		}
	}()
	return ctx, cancel
}
