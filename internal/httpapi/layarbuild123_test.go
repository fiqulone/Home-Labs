package httpapi

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestLayarBuildProblem123(t *testing.T) {
	cases := map[string]string{
		"#12 ERROR: failed to solve: process \"/bin/sh -c npm ci\" did not complete successfully: exit code: 1\nnpm ERR! network request failed": "npm ERR! network request failed",
		"write /var/lib/docker/tmp: no space left on device":          "disk penuh",
		"process killed: signal: killed":                              "memori build habis",
		"APP_PASSWORD=rahasia123\nERROR: failed to fetch oauth token": "ERROR: failed to fetch oauth token",
	}
	for output, want := range cases {
		got := layarBuildProblem(output, errors.New("exit status 1"))
		if !strings.Contains(got, want) || strings.Contains(got, "rahasia123") || strings.Contains(got, "Periksa konfigurasi dan akses internet") {
			t.Fatal(got, want)
		}
	}
	if !layarBuildTransient("dial tcp: i/o timeout") || layarBuildTransient("npm ERR! code ERESOLVE") {
		t.Fatal("klasifikasi retry")
	}
}

func TestLayarBuildHemat123(t *testing.T) {
	data, e := os.ReadFile("layarrumah/Dockerfile")
	if e != nil {
		t.Fatal(e)
	}
	text := string(data)
	for _, want := range []string{
		"NODE_OPTIONS=--max-old-space-size=512",
		"npm ci --no-audit --no-fund",
		"GOFLAGS=-p=1 GOMAXPROCS=1 GOMEMLIMIT=512MiB",
		"go build -p 1",
		"COPY --from=web /src/dist /tmp/web-dist",
		"COPY --from=api /out/layarrumah",
		"type=cache,target=/root/.npm",
		"type=cache,target=/root/.cache/go-build",
	} {
		if !strings.Contains(text, want) {
			t.Fatal("Dockerfile tidak memuat", want)
		}
	}
	if strings.Index(text, "COPY --from=api /out/layarrumah") > strings.Index(text, "apt-get update") {
		t.Fatal("apt final bisa jalan paralel dengan build")
	}
}

func TestLayarBuildTanpaBatasContainer123(t *testing.T) {
	state := t.TempDir()
	if os.Mkdir(state+"/bin", 0700) != nil || os.MkdirAll(state+"/source", 0700) != nil {
		t.Fatal("fixture")
	}
	script := "#!/bin/sh\necho \"$@\" >> " + state + "/docker.log\n"
	if os.WriteFile(state+"/bin/docker", []byte(script), 0700) != nil {
		t.Fatal("docker palsu")
	}
	t.Setenv("HL_DOCKER_SOCKET", state+"/docker.sock")
	t.Setenv("PATH", state+"/bin")
	if _, e := buildLayarImage(context.Background(), state); e != nil {
		t.Fatal(e)
	}
	log, _ := os.ReadFile(state + "/docker.log")
	text := string(log)
	if !strings.Contains(text, "build --progress=plain -t "+layarImage+" "+state+"/source") || strings.Contains(text, "cpus") || strings.Contains(text, "mem_limit") || strings.Contains(text, "compose") {
		t.Fatal("perintah build ikut batas container", text)
	}
}
