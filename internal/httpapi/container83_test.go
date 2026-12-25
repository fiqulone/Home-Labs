package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPausedContainerControl83(t *testing.T) {
	for _, tc := range []struct {
		action  string
		status  string
		enabled bool
		steps   string
	}{
		{"/start", "running", true, "/unpause,/start"},
		{"/stop", "exited", false, "/unpause,/stop"},
		{"/restart", "running", true, "/unpause,/restart"},
	} {
		t.Run(strings.TrimPrefix(tc.action, "/"), func(t *testing.T) {
			f := setup61c(t, true)
			status := "paused"
			actions := []string{}
			f.m.engine = func(_ context.Context, verb, path string) ([]byte, error) {
				if verb == "GET" {
					return json.Marshal([]container{{ID: f.id, Names: []string{"/demo-app"}, State: status, Labels: f.labels}})
				}
				action := path[strings.LastIndex(path, "/"):]
				actions = append(actions, action)
				if status == "paused" && action != "/unpause" {
					return nil, &engineError{Status: 409, Message: "container is paused"}
				}
				switch action {
				case "/unpause", "/start", "/restart":
					status = "running"
				case "/stop":
					status = "exited"
				}
				return nil, nil
			}
			w := httptest.NewRecorder()
			f.mux.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/_core/containers/"+f.id+tc.action, nil))
			if w.Code != 200 || status != tc.status || strings.Join(actions, ",") != tc.steps || f.plan(t).Services["app"].Enabled != tc.enabled {
				t.Fatal(w.Code, w.Body.String(), status, actions, f.plan(t))
			}
		})
	}
}
