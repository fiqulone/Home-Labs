package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestActivity119(t *testing.T) {
	rows := []obj{{"name": "homelabs-layarrumah"}, {"name": "qucloud"}}
	projectLabels(rows)
	if rows[0]["displayName"] != "Layar Rumah" || rows[1]["displayName"] != "Qucloud" {
		t.Fatal(rows)
	}
	m := &module{auth: &auth{}}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://192.168.1.8:8981/", nil)
	r.RemoteAddr = "192.168.1.10:4567"
	m.visitHandler(projectSite{port: 8981}, r.Host).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestCPU119(t *testing.T) {
	for _, test := range []struct {
		prev string
		want any
	}{{"5", float64(20)}, {"10", float64(0)}, {"11", nil}} {
		data, ok := containerStats([]byte(`{"cpu_stats":{"cpu_usage":{"total_usage":10},"online_cpus":4,"system_cpu_usage":200},"precpu_stats":{"cpu_usage":{"total_usage":` + test.prev + `},"system_cpu_usage":100}}`))
		if !ok || data["cpuPercent"] != test.want {
			t.Fatal(data)
		}
	}
}
