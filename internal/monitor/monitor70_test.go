package monitor

import (
	"context"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCacheSlowClient70(t *testing.T) {
	c := &Cache{values: Object{}, changed: make(chan struct{})}
	c.publish("metrics", Object{"cpu": Object{"percent": 10.0}, "memory": Object{"usedBytes": uint64(5)}})
	c.publish("storage", Object{"drives": []Object{{"name": "sda"}}, "volumes": []Object{{"id": "home"}}})
	_, slow := c.Read()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 5000; i++ {
			c.publish("metrics", Object{"cpu": Object{"percent": float64(i)}, "memory": nil})
			c.publish("storage", nil)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("publish tertahan pelanggan lambat")
	}
	select {
	case <-slow:
	default:
		t.Fatal("channel lama pelanggan lambat tidak ditutup")
	}
	data, changed := c.Read()
	if data["storage"] == nil {
		t.Fatal("snapshot storage baik dikosongkan publish nil")
	}
	if data["memory"] == nil {
		t.Fatal("memory baik dikosongkan sumber hilang")
	}
	if len(c.values) != 2 {
		t.Fatal("cache tumbuh", len(c.values))
	}
	select {
	case <-changed:
		t.Fatal("channel terbaru sudah tertutup tanpa publish")
	default:
	}
	seq := data["seq"].(uint64)
	c.publish("storage", nil)
	c.publish("metrics", nil)
	again, _ := c.Read()
	if again["seq"].(uint64) != seq || again["storage"] == nil || again["cpu"] == nil {
		t.Fatal("publish nil mengubah snapshot baik", again)
	}
}

func TestCacheComponentRetention70(t *testing.T) {
	c := &Cache{values: Object{}, changed: make(chan struct{})}
	c.publish("storage", Object{"drives": []Object{{"name": "sda"}}, "volumes": []Object{{"id": "home", "usedBytes": uint64(1)}}})
	c.publish("storage", Object{"drives": nil, "volumes": []Object{{"id": "home", "usedBytes": uint64(2)}}})
	data, _ := c.Read()
	storage := data["storage"].(Object)
	if len(storage["drives"].([]Object)) != 1 || storage["volumes"].([]Object)[0]["usedBytes"] != uint64(2) {
		t.Fatal("drives baik hilang saat lsblk gagal", storage)
	}
	c.publish("storage", Object{"drives": []Object{{"name": "sdb"}}, "volumes": nil})
	data, _ = c.Read()
	storage = data["storage"].(Object)
	if storage["drives"].([]Object)[0]["name"] != "sdb" || len(storage["volumes"].([]Object)) != 1 {
		t.Fatal("volumes baik hilang saat volume gagal", storage)
	}
	c.publish("storage", Object{"drives": []Object{}, "volumes": []Object{}})
	data, _ = c.Read()
	storage = data["storage"].(Object)
	if len(storage["drives"].([]Object)) != 0 || len(storage["volumes"].([]Object)) != 0 {
		t.Fatal("kosong sah dari sumber sehat tertahan", storage)
	}
	c.publish("metrics", Object{"cpu": nil, "memory": nil, "temperature": nil, "uptimeSec": nil, "network": nil, "interfaces": []Object{}})
	data, _ = c.Read()
	if data["cpu"] != nil || data["memory"] != nil || data["temperature"] != nil {
		t.Fatal("startup dingin mengarang nilai", data)
	}
}

func TestCacheConcurrentTabs70(t *testing.T) {
	c := &Cache{values: Object{"metrics": Object{"cpu": nil}}, changed: make(chan struct{})}
	var group sync.WaitGroup
	for tab := 0; tab < 60; tab++ {
		group.Add(1)
		go func(tab int) {
			defer group.Done()
			var seq uint64
			for i := 0; i < 200; i++ {
				data, changed := c.Read()
				if got := data["seq"].(uint64); got < seq {
					t.Errorf("seq mundur %d < %d", got, seq)
					return
				} else {
					seq = got
				}
				if tab%2 == 0 {
					select {
					case <-changed:
					case <-time.After(2 * time.Millisecond):
					}
				}
			}
		}(tab)
	}
	for pub := 0; pub < 4; pub++ {
		group.Add(1)
		go func(pub int) {
			defer group.Done()
			for i := 0; i < 500; i++ {
				c.publish("metrics", Object{"cpu": Object{"percent": float64(i)}, "memory": nil})
				if i%50 == 0 {
					c.publish("storage", Object{"drives": []Object{}, "volumes": []Object{{"id": "home"}}})
				}
			}
		}(pub)
	}
	finished := make(chan struct{})
	go func() {
		group.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		t.Fatal("tab konkuren tidak selesai")
	}
	if len(c.values) != 2 {
		t.Fatal("cache tumbuh", len(c.values))
	}
}

func TestParseDrivesRobust70(t *testing.T) {
	for _, raw := range []string{"", "null", "{}", `{"blockdevices":null}`, `{"blockdevices":[{"name":"sda","type":"disk","size":1,"children":null}]}`} {
		_ = parseDrives([]byte(raw))
	}
	deep := `{"blockdevices":[{"name":"sda","type":"disk","size":1,"children":[` +
		strings.Repeat(`{"name":"x","children":[`, 20000) +
		strings.Repeat(`]}`, 20000) + `]}]}`
	if rows := parseDrives([]byte(deep)); rows != nil {
		t.Fatal("JSON terlalu dalam diterima", len(rows))
	}
	var wide strings.Builder
	wide.WriteString(`{"blockdevices":[{"name":"sda","type":"disk","size":1,"children":[`)
	for i := 0; i < 20000; i++ {
		if i > 0 {
			wide.WriteString(",")
		}
		wide.WriteString(`{"name":"p","mountpoint":"/mnt` + strconv.Itoa(i) + `","fstype":"ext4"}`)
	}
	wide.WriteString(`]}]}`)
	rows := parseDrives([]byte(wide.String()))
	if len(rows) != 1 || len(rows[0]["partitions"].([]Object)) != 20000 {
		t.Fatal("partisi lebar salah", len(rows))
	}
}

func TestSamplerKeepNetwork70(t *testing.T) {
	s := &sampler{}
	rows, first := s.keepNetwork([]Object{}, map[string]counters{}, nil)
	if rows == nil || len(rows) != 0 || first != nil {
		t.Fatal("startup dingin jaringan", rows, first)
	}
	good := []Object{{"id": "eth0"}}
	prev := map[string]counters{"eth0": {rx: 10, tx: 20, when: time.Now()}}
	rows, first = s.keepNetwork(good, prev, good[0])
	if len(rows) != 1 || first.(Object)["id"] != "eth0" {
		t.Fatal("jaringan baik", rows, first)
	}
	rows, first = s.keepNetwork([]Object{}, map[string]counters{}, nil)
	if len(rows) != 1 || rows[0]["id"] != "eth0" || first.(Object)["id"] != "eth0" || s.prev["eth0"].rx != 10 {
		t.Fatal("jaringan baik dikosongkan sumber hilang", rows, first, s.prev)
	}
	fresh := []Object{{"id": "wlan0"}}
	rows, _ = s.keepNetwork(fresh, map[string]counters{"wlan0": {}}, fresh[0])
	if len(rows) != 1 || rows[0]["id"] != "wlan0" {
		t.Fatal("jaringan pulih tidak mengganti lama", rows)
	}
}

func TestCappedWriter70(t *testing.T) {
	w := &cappedWriter{limit: 4}
	if n, e := w.Write([]byte("abcdef")); n != 6 || e != nil || !w.overflow || w.buf.String() != "abcd" {
		t.Fatal(n, e, w.overflow, w.buf.String())
	}
	if n, e := w.Write([]byte("gh")); n != 2 || e != nil || w.buf.Len() != 4 {
		t.Fatal(n, e, w.buf.Len())
	}
}

func TestSamplerCold70(t *testing.T) {
	s := &sampler{}
	m := s.metrics()
	if m["interfaces"] == nil || m["at"] == nil {
		t.Fatal(m)
	}
	if m["cpu"] != nil {
		t.Fatal("sampel pertama CPU tanpa baseline", m["cpu"])
	}
}

func TestStartCancelChurn70(t *testing.T) {
	runtime.GC()
	baseline := runtime.NumGoroutine()
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		c := Start(ctx, t.TempDir()+"/missing")
		data, _ := c.Read()
		if data["seq"] == nil {
			t.Fatal(data)
		}
		cancel()
	}
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > baseline+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > baseline+2 {
		t.Fatal("goroutine sampler bocor", baseline, got)
	}
}
