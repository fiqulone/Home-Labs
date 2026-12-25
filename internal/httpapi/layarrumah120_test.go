package httpapi

import (
	"os"
	"strings"
	"testing"
)

func TestLayarRumahUsername120(t *testing.T) {
	home := t.TempDir()
	if os.MkdirAll(home+"/Files", 0700) != nil {
		t.Fatal("folder media")
	}
	m := &module{home: home}
	for _, tc := range []struct{ in, want string }{{"", "keluarga"}, {"keluarga", "keluarga"}, {"Taufiqul", "Taufiqul"}, {" keluarga.1 ", "keluarga.1"}} {
		got, ok := layarUsername(tc.in)
		if !ok || got != tc.want {
			t.Fatal("username", tc.in, got, ok)
		}
	}
	for _, bad := range []string{"ab", "ada spasi", "-awal", "nama$", strings.Repeat("a", 33)} {
		if _, ok := layarUsername(bad); ok {
			t.Fatal("username seharusnya ditolak", bad)
		}
	}
	in := installRequest{AppID: layarID, Port: 18081, InitialUsername: "Taufiqul", InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "Files"}
	media, ok := in.layarValid(m)
	if !ok {
		t.Fatal("valid username pilihan")
	}
	in.layarExpand(media)
	env := in.services["app"].(obj)["environment"].(map[string]string)
	if env["APP_USER"] != "Taufiqul" || !strings.Contains(in.details[0], "login keluarga: nama pengguna Taufiqul") {
		t.Fatal("env/details username", env, in.details)
	}
	legacy := installRequest{AppID: layarID, Port: 18082, InitialPassword: "keluarga123", AdminPassword: "admin12345", MediaFolder: "Files"}
	media, ok = legacy.layarValid(m)
	if !ok {
		t.Fatal("valid bawaan")
	}
	legacy.layarExpand(media)
	if legacy.services["app"].(obj)["environment"].(map[string]string)["APP_USER"] != "keluarga" {
		t.Fatal("bawaan bukan keluarga")
	}
	if !strings.Contains(layarNote, "bawaan keluarga") {
		t.Fatal("catatan katalog username")
	}
}
