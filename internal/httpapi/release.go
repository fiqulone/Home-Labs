package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type releaseInfo struct {
	Version int `json:"version"`
}

func latestRelease(ctx context.Context, dir string, transport http.RoundTripper) (int, bool) {
	var release releaseInfo
	src := os.Getenv("HL_RELEASE_URL")
	if src == "" {
		ok := readJSON(dir+"/release.json", &release)
		return release.Version, ok && release.Version > 0
	}
	u, e := url.Parse(src)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" {
		return 0, false
	}
	client := http.Client{Timeout: 8 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return 0, false
	}
	req.Header.Set("Accept", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return 0, false
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return 0, false
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, 65537))
	if e != nil || len(data) > 65536 || json.Unmarshal(data, &release) != nil || release.Version <= 0 {
		return 0, false
	}
	return release.Version, true
}
