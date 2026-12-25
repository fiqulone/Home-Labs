package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCustom49(t *testing.T) {
	services := obj{}
	imageID := "org/app@sha256:" + strings.Repeat("b", 64)
	for i := 0; i < 8; i++ {
		name := fmt.Sprintf("svc%d", i)
		services[name] = obj{"image": imageID, "volumes": []string{"./data/" + name + ":/data", "./data/" + name + "-1:/media"}, "ports": []string{fmt.Sprintf("%d:80", 8180+i)}}
	}
	b, e := json.Marshal(obj{"services": services})
	if e != nil {
		t.Fatal(e)
	}
	cap := obj{"revision": "r", "allocatableCpu": 1.0, "allocatableRamMiB": uint64(512)}
	v := installLimits{.5, 256, "r"}
	in := installRequest{Name: "test", Compose: string(b), PrimaryService: "svc7", Limits: &v, ServiceLimits: map[string]installLimits{"svc2": v}}
	if _, ok := in.custom(); !ok || in.primary != "svc7" || in.Port != 8187 || !in.validLimits(cap) {
		t.Fatal("layanan utama")
	}
	dir := t.TempDir()
	spec := obj{"services": in.services}
	in.bound(spec)
	if os.Mkdir(dir+"/data", 0700) != nil || !prepareData(dir, spec) {
		t.Fatal("folder")
	}
	items, err := os.ReadDir(dir + "/data")
	if err != nil || len(items) != 16 || in.services["svc2"].(obj)["mem_limit"] != "256m" || in.services["svc7"].(obj)["cpus"] != "0.5" {
		t.Fatal("batas")
	}
	v.CPU = .75
	if in.validLimits(cap) {
		t.Fatal("kapasitas")
	}
	in.PrimaryService = "unknown"
	if _, ok := in.custom(); ok {
		t.Fatal("layanan tidak ada")
	}
	b, _ = json.Marshal(obj{"services": obj{"svc1": services["svc1"]}})
	in = installRequest{Name: "test", Compose: string(b)}
	if _, ok := in.custom(); !ok {
		t.Fatal("dua bind")
	}
	for _, bad := range []string{strings.Replace(string(b), ":/media", ":/data", 1), strings.Replace(string(b), "./data/svc1-1", "/tmp", 1)} {
		in.Compose = bad
		if _, ok := in.custom(); ok {
			t.Fatal("folder tidak sah")
		}
	}
}

func TestCustomIcon49(t *testing.T) {
	var icon bytes.Buffer
	if png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 16, 24))) != nil {
		t.Fatal("png")
	}
	for _, valid := range []bool{true, false} {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		w.WriteField("config", `{"appId":"custom"}`)
		part, e := w.CreateFormFile("icon", "x.png")
		if e != nil {
			t.Fatal(e)
		}
		if valid {
			part.Write(icon.Bytes())
		} else {
			part.Write([]byte("invalid"))
		}
		if w.Close() != nil {
			t.Fatal("form")
		}
		r := httptest.NewRequest("POST", "/_core/deployments/validate", &b)
		r.Header.Set("Content-Type", w.FormDataContentType())
		var in installRequest
		if decodeDeployment(httptest.NewRecorder(), r, &in) != valid || valid && !strings.HasPrefix(in.icon, "data:image/png;base64,") {
			t.Fatal("validasi ikon")
		}
	}
}
