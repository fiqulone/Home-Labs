package httpapi

import "testing"

func TestQBTWebPort107(t *testing.T) {
	for _, real := range []bool{false, true} {
		in := &installRequest{Port: 19019}
		r, ok := in.expand("qbittorrent", pins103("qbittorrent"), real)
		if !ok || r.Port != 19019 {
			t.Fatal("wrong target port")
		}
		app := in.services["app"].(obj)
		if app["environment"].(map[string]string)["WEBUI_PORT"] != "19019" || app["ports"].([]string)[0] != "127.0.0.1:19019:19019/tcp" || in.configs != nil {
			t.Fatal("wrong WebUI mapping")
		}
	}
}
