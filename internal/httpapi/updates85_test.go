package httpapi

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestImageReportRetainedOnEngineFailure85(t *testing.T) {
	key := strings.Repeat("c", 64)
	m := &module{auth: &auth{dir: t.TempDir()}}
	m.images.rows = map[string]imageStatus{key: {App: "jellyfin", Service: "app", State: "Update", At: 12345}}
	m.images.revision = 6789
	m.engine = func(context.Context, string, string) ([]byte, error) {
		return nil, errors.New("docker tidak terjangkau")
	}
	failed := m.scanImages(context.Background(), func(context.Context, string) ([]byte, error) {
		t.Fatal("manifest tidak boleh dibaca saat Engine gagal")
		return nil, nil
	})
	rows, revision := m.imageReport()
	if !failed || len(rows) != 1 || rows[key].State != "Update" || rows[key].At != 12345 || revision != 6789 {
		t.Fatal("laporan update baik terhapus kegagalan Engine sesaat", failed, rows, revision)
	}
	m.engine = func(context.Context, string, string) ([]byte, error) {
		return []byte("[]"), nil
	}
	failed = m.scanImages(context.Background(), func(context.Context, string) ([]byte, error) {
		t.Fatal("manifest tidak boleh dibaca tanpa container terkelola")
		return nil, nil
	})
	rows, revision = m.imageReport()
	if failed || len(rows) != 0 || revision == 6789 {
		t.Fatal("scan sukses tanpa container terkelola tidak mengosongkan laporan lama", failed, rows, revision)
	}
}
