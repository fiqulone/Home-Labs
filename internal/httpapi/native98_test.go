package httpapi

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
)

func TestQucloudBundleEnv98(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{root + "/migrations/sqlite", root + "/web"} {
		if os.MkdirAll(p, 0700) != nil {
			t.Fatal(p)
		}
	}
	t.Setenv("HL_QUCLOUD_BUNDLE", root)
	env := strings.Join(qucloudBundleEnv("/tidak/ada/qucloud"), "\n")
	if !strings.Contains(env, "MIGRATIONS_DIR="+root+"/migrations/sqlite") || !strings.Contains(env, "WEB_DIR="+root+"/web") {
		t.Fatal(env)
	}
	merged := string(rewriteEnvKeys([]byte("ENCRYPTION_KEYS=v1=tetap\nAPP_ORIGIN=http://lama\n"), []string{"APP_ORIGIN=http://baru", "LISTEN_ADDR=127.0.0.1:9"}))
	if !strings.Contains(merged, "ENCRYPTION_KEYS=v1=tetap") || !strings.Contains(merged, "APP_ORIGIN=http://baru") || !strings.Contains(merged, "LISTEN_ADDR=127.0.0.1:9") || strings.Contains(merged, "lama") {
		t.Fatal(merged)
	}
}

func TestQucloudReal98(t *testing.T) {
	bin, pkg, pass := os.Getenv("HL_TEST_QUCLOUD_BINARY"), os.Getenv("HL_TEST_QCMIG"), os.Getenv("HL_TEST_QCMIG_PASSPHRASE")
	if bin == "" || pkg == "" || pass == "" {
		t.Skip("HL_TEST_QUCLOUD_BINARY/HL_TEST_QCMIG/HL_TEST_QCMIG_PASSPHRASE belum diatur")
	}
	m, home, state := nativeModule(t)
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "qucloud", Port: 18098, MigrationFile: pkg, MigrationPassphrase: pass}
	nativeDeploy(t, m, in)
	env, e := os.ReadFile(home + "/qucloud/config/env")
	if e != nil || !regular(home+"/qucloud/data/qucloud.db") || !strings.Contains(string(env), "APP_ORIGIN=http://127.0.0.1:18098") || !strings.Contains(string(env), "STORAGE_LOCAL_DIR="+home+"/qucloud/storage") {
		t.Fatal("real migration", e)
	}
	if pid, e := os.ReadFile(home + "/qucloud/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}

func TestQucloudFreshReal98(t *testing.T) {
	bin := os.Getenv("HL_TEST_QUCLOUD_BINARY")
	if bin == "" || os.Getenv("HL_TEST_QUCLOUD_FRESH") == "" {
		t.Skip("HL_TEST_QUCLOUD_BINARY/HL_TEST_QUCLOUD_FRESH belum diatur")
	}
	m, home, state := nativeModule(t)
	t.Setenv("HL_QUCLOUD_BINARY", bin)
	t.Setenv("HOME", state)
	in := installRequest{AppID: "qucloud", Port: 18099, AdminName: "Admin Uji", AdminEmail: "admin@uji.local", InitialPassword: rand.Text()}
	nativeDeploy(t, m, in)
	if !regular(home + "/qucloud/data/qucloud.db") {
		t.Fatal("fresh db")
	}
	if pid, e := os.ReadFile(home + "/qucloud/config/pid"); e == nil {
		if p, e := os.FindProcess(atoi(string(pid))); e == nil {
			p.Kill()
		}
	}
}
