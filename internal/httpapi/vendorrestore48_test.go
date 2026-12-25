package httpapi

import (
	"context"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func vendorRestore48(t *testing.T, ctx context.Context, m *module, id string, p resumePlan, cli func(...string) string) {
	t.Helper()
	if os.Getenv("HL_TEST_VENDOR_RESTORE") != "1" {
		return
	}
	if id != "paperlessngx" || os.Getenv("HL_LAB_DOCKER") != "1" {
		t.Fatal("lingkungan")
	}
	row := func(n string) obj { return obj{"project": "homelabs-" + id, "service": n, "id": p.Services[n].ID} }
	if cli("exec", p.Services["redis"].ID, "redis-cli", "SET", "hl_restore58", "persisten") != "OK" {
		t.Fatal("Redis SET sebelum pemulihan")
	}
	for i := len(p.Order) - 1; i >= 0; i-- {
		n := p.Order[i]
		if !m.intent(row(n), "/stop", true) {
			t.Fatal("hentikan", n)
		}
		cli("stop", "--time", "90", p.Services[n].ID)
	}
	b, failed, ok := m.pack("app:"+id, "")
	if !ok || len(failed) != 0 || b.Stack == "" {
		t.Fatal("cadangan")
	}
	name := "before48"
	marker := m.appDir(id) + "/data/check-" + rand.Text()
	if os.WriteFile(marker, []byte(id), 0600) != nil {
		t.Fatal("penanda")
	}
	scope, _ := m.appRestoreScope(ctx, b, name, true)
	if scope == "" {
		t.Fatal("rencana")
	}
	session := rand.Text()
	m.mu.Lock()
	m.sessions = map[string]time.Time{session: time.Now().Add(20 * time.Minute)}
	m.mu.Unlock()
	m.guard.Lock()
	m.proof[session] = time.Now().Add(20 * time.Minute)
	m.guard.Unlock()
	r := httptest.NewRequestWithContext(ctx, "POST", "/_core/backups/"+b.ID+"/restore", nil)
	r.AddCookie(&http.Cookie{Name: "hl_session", Value: session})
	if !m.applyApp(r, b, m.bundlePath(b, ""), name, scope, nil) {
		t.Fatal("pemulihan")
	}
	if _, err := os.Lstat(marker); !os.IsNotExist(err) {
		t.Fatal("data lama aktif")
	}
	prior, err := os.ReadFile(m.home + "/restore/" + name + "/data" + marker[len(m.appDir(id)+"/data"):])
	if err != nil || string(prior) != id {
		t.Fatal("salinan lama")
	}
	for _, n := range p.Order {
		if !m.intent(row(n), "/start", true) {
			t.Fatal("identitas", n)
		}
		cli("start", p.Services[n].ID)
		for {
			health := cli("inspect", "-f", "{{.State.Health.Status}}", p.Services[n].ID)
			if health == "healthy" {
				break
			}
			if health == "unhealthy" {
				t.Fatal("kesehatan", n)
			}
			select {
			case <-ctx.Done():
				t.Fatal("batas waktu")
			case <-time.After(3 * time.Second):
			}
		}
	}
	if cli("exec", p.Services["redis"].ID, "redis-cli", "GET", "hl_restore58") != "persisten" {
		t.Fatal("Redis GET setelah pemulihan")
	}
	if !connectorReady(ctx, 19241, connectorPath(id)) {
		t.Fatal("akses sesudah restore")
	}
	t.Log("Stack aktif kembali, salinan lama dan Redis diverifikasi")
}
