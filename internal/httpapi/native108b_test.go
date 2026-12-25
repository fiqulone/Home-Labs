package httpapi

import (
	"encoding/base32"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestVPNManagerNative108(t *testing.T) {
	var apps []app
	if json.Unmarshal(catalog, &apps) != nil {
		t.Fatal("catalog")
	}
	found := false
	for _, a := range apps {
		if a.ID == "vpnmanager" {
			found = a.Name == "VPN Manager" && a.Category == "Jaringan"
		}
	}
	spec := nativeApps["vpnmanager"]
	if !found || len(nativeApps) != 3 || spec.Port != 8088 || spec.Env != "HL_VPN_MANAGER_BINARY" || len(spec.Names) != 1 || spec.Names[0] != "rumah-vpn" || spec.Unit != "homelabs-vpnmanager" || len(spec.Setup) != 1 || spec.Setup[0] != "adminPassword" || templates["vpnmanager"].Port != 0 || connectorPath("vpnmanager") != "/" {
		t.Fatal("vpnmanager spec", found, spec)
	}
	in := installRequest{AppID: "vpnmanager", Port: 18088, InitialPassword: "admin-vpn-108"}
	if !in.nativeValid("vpnmanager") {
		t.Fatal("valid setup rejected")
	}
	for _, bad := range []string{"pendek", "ada spasi 108", "kutip\"108xx", "dolar$108xx"} {
		b := in
		b.InitialPassword = bad
		if b.nativeValid("vpnmanager") {
			t.Fatal("bad password accepted", bad)
		}
	}
	b := in
	b.MigrationFile = "/tmp/pindah.qcmig"
	if b.nativeValid("vpnmanager") {
		t.Fatal("migration accepted")
	}
	m, home, state := nativeModule(t)
	if os.MkdirAll(state+"/native/vpnmanager", 0700) != nil {
		t.Fatal("native dir")
	}
	bin := fakeNative(t, state+"/native/vpnmanager", "rumah-vpn", "exec python3 -c 'import http.server,os;http.server.HTTPServer((\"127.0.0.1\",int(os.environ[\"LISTEN\"].split(\":\")[1])),http.server.SimpleHTTPRequestHandler).serve_forever()'\n")
	t.Setenv("HL_VPN_MANAGER_BINARY", "")
	if nativeBinary(m, "vpnmanager") != bin {
		t.Fatal("discovery by name", nativeBinary(m, "vpnmanager"))
	}
	t.Setenv("HL_VPN_MANAGER_BINARY", bin)
	t.Setenv("HOME", state)
	nativeDeploy(t, m, in)
	env, e := os.ReadFile(home + "/vpnmanager/config/env")
	if e != nil {
		t.Fatal("env", e)
	}
	secret := ""
	for _, line := range strings.Split(strings.TrimSpace(string(env)), "\n") {
		if strings.HasPrefix(line, "ADMIN_TOTP=") {
			secret = strings.TrimPrefix(line, "ADMIN_TOTP=")
		}
	}
	raw, e := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if e != nil || len(raw) != 20 {
		t.Fatal("totp secret", len(secret), e)
	}
	for _, want := range []string{"ADMIN_USER=admin", "ADMIN_PASS=" + in.InitialPassword, "LISTEN=127.0.0.1:18088", "DB_PATH=" + home + "/vpnmanager/data/data.json", "WG_DIR=" + home + "/vpnmanager/data/wireguard", "OVPN_DIR=" + home + "/vpnmanager/data/openvpn", "ENDPOINT=", "OVPN_ENDPOINT="} {
		if !strings.Contains(string(env), want) {
			t.Fatal("env missing", want)
		}
	}
	totpFile, e := os.ReadFile(home + "/vpnmanager/config/admin-totp.txt")
	if e != nil || strings.TrimSpace(string(totpFile)) != secret {
		t.Fatal("totp file", e)
	}
	if st, e := os.Stat(home + "/vpnmanager/config/admin-totp.txt"); e != nil || st.Mode().Perm() != 0600 {
		t.Fatal("totp mode", e)
	}
	unit, e := os.ReadFile(state + "/native-units/homelabs-vpnmanager.service")
	if e != nil || !strings.Contains(string(unit), "EnvironmentFile="+home+"/vpnmanager/config/env") || !strings.Contains(string(unit), "ExecStart="+bin) || !strings.Contains(string(unit), "WantedBy=default.target") {
		t.Fatal("unit", e, string(unit))
	}
	if !regular(state + "/installed-vpnmanager") {
		t.Fatal("installed marker")
	}
	if _, e := os.Stat(home + "/vpnmanager/data/openvpn/ccd"); e != nil {
		t.Fatal("ccd dir", e)
	}
	if pid, e := os.ReadFile(home + "/vpnmanager/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}
