package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func testEmptyCatalog(t *testing.T, ctx context.Context, m *module, p profile, c catalogs) {
	t.Helper()
	n := "hl_test" + strings.ToLower(rand.Text()[:8])
	path := "/_core/databases/" + p.ID + "/catalogs"
	call := func(method, suffix string, x dbInput, key string, status int) obj {
		t.Helper()
		req := httptest.NewRequest(method, path+suffix, nil)
		if strings.HasPrefix(suffix, "/"+n) {
			req.SetPathValue("catalogId", n)
		}
		req.Header.Set("X-Confirm-Name", n)
		req.Header.Set("X-Confirmation-Token", key)
		w := httptest.NewRecorder()
		m.catalogs(ctx, w, req, p, x)
		if w.Code != status {
			t.Fatal(p.Engine, suffix, w.Code, w.Body.String())
		}
		var result obj
		json.Unmarshal(w.Body.Bytes(), &result)
		return result
	}
	x := dbInput{}
	x.Name = n
	x.PlanID = call("POST", "/validate", x, "", 200)["planId"].(string)
	call("POST", "", x, "", 200)
	key := call("GET", "/"+n+"/removal-plan", x, "", 200)["confirmationToken"].(string)
	if key == "" {
		t.Fatal("Blokir tak terduga", p.Engine)
	}
	call("DELETE", "/"+n, x, "salah", 409)
	call("DELETE", "/"+n, x, key, 204)
	call("DELETE", "/"+n, x, key, 404)
	t.Log("Hapus kosong terkonfirmasi", p.Engine)
}
