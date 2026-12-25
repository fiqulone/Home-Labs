package httpapi

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

var qucloudReleaseAPI = "https://api.github.com/repos/fiqulone/qucloud/releases/latest"

type qucloudAsset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func qucloudBundleBinary(m *module) string {
	binary := m.dir + "/native/qucloud-bundle/qucloud"
	if regular(binary) && qucloudWebDir(binary) != "" {
		return binary
	}
	return ""
}

func qucloudDownload(ctx context.Context, token, url, accept string, limit int64) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "HomeLabs")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return nil, fmt.Errorf("github %d", res.StatusCode)
	}
	body, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("unduhan terlalu besar")
	}
	return body, nil
}

func extractQucloudBundle(archive []byte, dest string) error {
	gz, e := gzip.NewReader(strings.NewReader(string(archive)))
	if e != nil {
		return e
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	var total int64
	count := 0
	for {
		header, e := reader.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		count++
		if count > 20000 {
			return fmt.Errorf("arsip terlalu banyak berkas")
		}
		name := filepath.Clean(header.Name)
		parts := strings.Split(name, string(filepath.Separator))
		if len(parts) > 1 && strings.HasPrefix(parts[0], "qucloud-") {
			parts = parts[1:]
			name = filepath.Join(parts...)
		}
		if name == "." || name == "" {
			continue
		}
		if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
			return fmt.Errorf("jalur arsip tidak aman")
		}
		target := filepath.Join(dest, name)
		switch header.Typeflag {
		case tar.TypeDir:
			if os.MkdirAll(target, 0700) != nil {
				return fmt.Errorf("folder bundel gagal dibuat")
			}
		case tar.TypeReg:
			if header.Size < 0 || header.Size > 256<<20 {
				return fmt.Errorf("berkas arsip terlalu besar")
			}
			total += header.Size
			if total > 768<<20 {
				return fmt.Errorf("arsip terlalu besar")
			}
			if os.MkdirAll(filepath.Dir(target), 0700) != nil {
				return fmt.Errorf("folder bundel gagal dibuat")
			}
			mode := os.FileMode(0600)
			if name == "qucloud" || name == "qucloud-worker" {
				mode = 0755
			}
			file, e := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if e != nil {
				return e
			}
			_, copyErr := io.Copy(file, io.LimitReader(reader, header.Size))
			closeErr := file.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			os.Chmod(target, mode)
		default:
			return fmt.Errorf("jenis entri arsip tidak didukung")
		}
	}
	if !regular(filepath.Join(dest, "qucloud")) || !regular(filepath.Join(dest, "web", "index.html")) {
		return fmt.Errorf("bundel Qucloud tidak lengkap")
	}
	return nil
}

func fetchQucloudBundle(ctx context.Context, m *module, token string) (string, error) {
	if binary := qucloudBundleBinary(m); binary != "" {
		return binary, nil
	}
	if !githubTokenPattern.MatchString(token) {
		return "", fmt.Errorf("token github tidak valid")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	raw, e := qucloudDownload(ctx, token, qucloudReleaseAPI, "application/vnd.github+json", 4<<20)
	if e != nil {
		return "", e
	}
	var release struct {
		TagName string         `json:"tag_name"`
		Assets  []qucloudAsset `json:"assets"`
	}
	if json.Unmarshal(raw, &release) != nil {
		return "", fmt.Errorf("respons rilis tidak valid")
	}
	suffix := "-linux-" + runtime.GOARCH + ".tar.gz"
	var archive, checksum *qucloudAsset
	for i := range release.Assets {
		asset := &release.Assets[i]
		if strings.HasPrefix(asset.Name, "qucloud-") && strings.HasSuffix(asset.Name, suffix) {
			archive = asset
		}
		if strings.HasPrefix(asset.Name, "qucloud-") && strings.HasSuffix(asset.Name, suffix+".sha256") {
			checksum = asset
		}
	}
	if archive == nil || checksum == nil {
		return "", fmt.Errorf("aset Qucloud %s tidak ada di rilis %s", runtime.GOARCH, release.TagName)
	}
	sumRaw, e := qucloudDownload(ctx, token, checksum.URL, "application/octet-stream", 64<<10)
	if e != nil {
		return "", e
	}
	fields := strings.Fields(string(sumRaw))
	if len(fields) == 0 || len(fields[0]) != 64 {
		return "", fmt.Errorf("checksum rilis tidak valid")
	}
	body, e := qucloudDownload(ctx, token, archive.URL, "application/octet-stream", 256<<20)
	if e != nil {
		return "", e
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != strings.ToLower(fields[0]) {
		return "", fmt.Errorf("checksum bundel Qucloud tidak cocok")
	}
	base := m.dir + "/native"
	if os.MkdirAll(base, 0700) != nil {
		return "", fmt.Errorf("folder native gagal dibuat")
	}
	stage, e := os.MkdirTemp(base, ".qucloud-bundle-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(stage)
	if e := extractQucloudBundle(body, stage); e != nil {
		return "", e
	}
	dest := base + "/qucloud-bundle"
	previous := base + "/.qucloud-bundle-previous"
	os.RemoveAll(previous)
	if _, e := os.Lstat(dest); e == nil {
		if os.Rename(dest, previous) != nil {
			return "", fmt.Errorf("bundel lama gagal digeser")
		}
	}
	if os.Rename(stage, dest) != nil {
		os.Rename(previous, dest)
		return "", fmt.Errorf("bundel Qucloud gagal disimpan")
	}
	os.RemoveAll(previous)
	if release.TagName != "" {
		os.WriteFile(dest+"/RELEASE", []byte(release.TagName+"\n"), 0600)
	}
	binary := qucloudBundleBinary(m)
	if binary == "" {
		return "", fmt.Errorf("bundel Qucloud tidak lengkap")
	}
	return binary, nil
}
