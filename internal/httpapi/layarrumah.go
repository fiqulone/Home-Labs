package httpapi

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed all:layarrumah
var layarSource embed.FS

const layarID = "layarrumah"
const layarImage = "homelabs-layarrumah:local"
const layarNote = "Bioskop keluarga dari folder media di HOME. Image dibangun lokal dari source tertanam saat pemasangan. Folder media dipasang hanya-baca. Login keluarga memakai nama pengguna yang diisi di formulir (bawaan keluarga) dan kata sandi keluarga; kata sandi admin wajib berbeda, minimal 8 karakter. VAAPI dipakai otomatis bila /dev/dri tersedia."

var layarDRI = "/dev/dri/renderD128"

func layarUsername(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "keluarga", true
	}
	if len(value) < 3 || len(value) > 32 {
		return "", false
	}
	for i, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || i > 0 && (r == '.' || r == '_' || r == '-') {
			continue
		}
		return "", false
	}
	return value, true
}

func layarPasswordOK(value string) bool {
	if len(value) < 8 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func (m *module) layarMedia(folder string) (string, bool) {
	folder = strings.TrimSpace(folder)
	if folder == "" {
		folder = "Files"
	}
	clean := filepath.Clean(folder)
	if clean == "." || filepath.IsAbs(clean) || strings.Contains(clean, "\\") {
		return "", false
	}
	parts := strings.Split(clean, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", false
		}
	}
	switch parts[0] {
	case "database", "backup", "restore", "Deployments", layarID:
		return "", false
	}
	if m.appFolder(parts[0]) {
		return "", false
	}
	path := m.home + "/" + clean
	info, e := os.Lstat(path)
	if e != nil || !info.IsDir() {
		return "", false
	}
	real, e := filepath.EvalSymlinks(path)
	if e != nil || real != path || identity(path).Mnt_id != identity(m.home).Mnt_id {
		return "", false
	}
	return path, true
}

func (in installRequest) layarValid(m *module) (string, bool) {
	if _, ok := layarUsername(in.InitialUsername); !ok || !layarPasswordOK(in.InitialPassword) || !layarPasswordOK(in.AdminPassword) || in.InitialPassword == in.AdminPassword {
		return "", false
	}
	return m.layarMedia(in.MediaFolder)
}

func (in *installRequest) layarExpand(media string) recipe {
	escape := func(value string) string { return strings.ReplaceAll(value, "$", "$$") }
	username, _ := layarUsername(in.InitialUsername)
	env := map[string]string{
		"APP_USER":       username,
		"APP_PASSWORD":   escape(in.InitialPassword),
		"ADMIN_PASSWORD": escape(in.AdminPassword),
		"COOKIE_SECURE":  "false",
		"MEDIA_DIR":      "/media",
		"DATA_DIR":       "/data",
		"ADDR":           ":8080",
	}
	row := obj{
		"build":        obj{"context": "./source"},
		"image":        layarImage,
		"restart":      "no",
		"security_opt": []string{"no-new-privileges=true"},
		"environment":  env,
		"volumes": []obj{
			bindData("./data/app", "/data")[0],
			{"type": "bind", "source": media, "target": "/media", "read_only": true, "bind": obj{"create_host_path": false}},
		},
		"ports":       []string{fmt.Sprintf("127.0.0.1:%d:8080/tcp", in.Port)},
		"healthcheck": obj{"test": []string{"CMD", "/bin/bash", "-ec", `exec 3<>/dev/tcp/127.0.0.1/8080; printf 'GET / HTTP/1.0\r\nHost: localhost\r\n\r\n' >&3; read -r proto status rest <&3; test "$$status" = 200`}, "interval": "5s", "timeout": "4s", "start_period": "20s", "retries": 24},
	}
	if info, e := os.Stat(layarDRI); e == nil && info.Mode()&os.ModeDevice != 0 {
		env["HWACCEL"] = "vaapi"
		row["devices"] = []string{"/dev/dri:/dev/dri"}
	}
	in.services = obj{"app": row}
	in.configs = nil
	in.bindings = []int{in.Port}
	in.udp = nil
	in.details = []string{"app · " + layarImage + " (dibangun lokal dari ./source) · login keluarga: nama pengguna " + username + " · /data, /media (hanya-baca dari " + media + ") · " + row["ports"].([]string)[0]}
	return recipe{layarImage, 8080, "/data"}
}

func extractLayarSource(dir string) bool {
	root := dir + "/source"
	if os.Mkdir(root, 0700) != nil {
		return false
	}
	ok := true
	fs.WalkDir(layarSource, "layarrumah", func(path string, entry fs.DirEntry, e error) error {
		if e != nil {
			ok = false
			return e
		}
		rel := strings.TrimPrefix(path, "layarrumah")
		target := root + rel
		if entry.IsDir() {
			if rel != "" && os.Mkdir(target, 0700) != nil {
				ok = false
				return os.ErrInvalid
			}
			return nil
		}
		if strings.HasPrefix(rel, "/backend/") {
			target = strings.TrimSuffix(target, ".txt")
		}
		data, e := layarSource.ReadFile(path)
		if e != nil || os.WriteFile(target, data, 0600) != nil {
			ok = false
			return os.ErrInvalid
		}
		return nil
	})
	return ok && regular(root+"/Dockerfile") && regular(root+"/backend/main.go") && regular(root+"/frontend/package.json")
}

func resolveBind(dir, source string) string {
	if filepath.IsAbs(source) {
		return filepath.Clean(source)
	}
	return filepath.Join(dir, source)
}

func (m *module) bindAllowed(id, dir, source, target string) bool {
	root := dir + "/data"
	if source == root || filepath.Dir(source) == root {
		return true
	}
	if id != layarID || target != "/media" || !strings.HasPrefix(source, m.home+"/") {
		return false
	}
	_, ok := m.layarMedia(strings.TrimPrefix(source, m.home+"/"))
	return ok
}
