package httpapi

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

func pins103(id string) pinSet {
	pins := pinSet{Arch: runtime.GOARCH, Images: map[string]string{}, Values: map[string]string{}}
	for _, s := range templates[id].Services {
		pins.Images[s.Image] = s.Image[:strings.LastIndex(s.Image, ":")] + "@" + availablePins[s.Image][runtime.GOARCH]
		for _, v := range s.Env {
			if strings.HasPrefix(v, "$") {
				pins.Values[v] = "nilai103"
			}
		}
	}
	return pins
}

func TestRecipeProbes103(t *testing.T) {
	cases := map[string]string{
		"mysql":   "MYSQL_ROOT_PASSWORD",
		"mongodb": "serverSelectionTimeoutMS=15000",
	}
	for id, want := range cases {
		in := &installRequest{Port: 19000}
		row, ok := in.expand(id, pins103(id), true)
		_ = row
		if !ok {
			t.Fatal("expand", id)
		}
		health, _ := in.services["app"].(obj)["healthcheck"].(obj)
		test, _ := health["test"].([]string)
		joined := strings.Join(test, " ")
		if !strings.Contains(joined, want) {
			t.Fatal("healthcheck", id, joined)
		}
		if id == "mysql" && health["retries"] != 30 {
			t.Fatal("mysql retries", health)
		}
	}
}

func TestDataGrants103(t *testing.T) {
	want := map[string]uint32{"pgadmin4": 5050, "gitea": 1000, "pihole": 1000, "jellyfin": 1500}
	for id, uid := range want {
		if dataGrants[id] != uid {
			t.Fatal("dataGrants", id, dataGrants[id])
		}
	}
	dir := t.TempDir()
	target := dir + "/app"
	if os.Mkdir(target, 0700) != nil || os.Symlink(target, dir+"/link") != nil {
		t.Fatal("fixture")
	}
	if grantDataUID(dir+"/link", 1000) {
		t.Fatal("symlink harus ditolak")
	}
	if !grantDataUID(target, 1000) {
		t.Skip("ACL tidak tersedia pada filesystem uji")
	}
	root := t.TempDir()
	if os.MkdirAll(root+"/data/app", 0700) != nil {
		t.Fatal("fixture root")
	}
	if !grantDataUID(root+"/data/app", 1000) {
		t.Skip("ACL tidak tersedia pada filesystem uji")
	}
	if !grantedData("gitea", true, root) {
		t.Fatal("grant gitea harus lulus")
	}
	if grantedData("gitea", true, dir+"/tidak-ada") {
		t.Fatal("direktori hilang harus gagal")
	}
	if !grantedData("custom-x", true, dir) || !grantedData("gitea", false, dir) {
		t.Fatal("resep tanpa grant dan mode tidak terkunci harus lulus")
	}
}
