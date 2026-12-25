package httpapi

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestStreaming47(t *testing.T) {
	if os.Getenv("HL_TEST_STREAM47") != "1" {
		t.Skip()
	}
	home, state := t.TempDir(), t.TempDir()+"/state"
	if Init(state) != nil || Register(state, home) != nil || os.Mkdir(home+"/Files", 0700) != nil {
		t.Fatal("volume")
	}
	m := (&auth{dir: state}).modules(http.NewServeMux(), "localhost", home)
	src := home + "/Files/archive"
	f, e := os.Create(src)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = io.CopyN(f, rand.Reader, 64<<20); e != nil || f.Close() != nil {
		t.Fatal("isi")
	}
	for i := 0; i < 1000; i++ {
		if os.WriteFile(fmt.Sprintf("%s/Files/doc%d", home, i), []byte("47"), 0600) != nil {
			t.Fatal("folder")
		}
	}
	report := func(label string, start time.Time) {
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		t.Logf("%s %.3fs heap %.2f MiB goroutine %d", label, time.Since(start).Seconds(), float64(stats.HeapAlloc)/(1<<20), runtime.NumGoroutine())
	}
	sample := func() func() {
		done, stopped := make(chan struct{}), make(chan struct{})
		var peak, heap uint64
		go func() {
			defer close(stopped)
			tick := time.NewTicker(10 * time.Millisecond)
			defer tick.Stop()
			for {
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				heap = max(heap, stats.HeapAlloc)
				raw, _ := os.ReadFile("/proc/self/statm")
				var pages, rss uint64
				fmt.Sscan(string(raw), &pages, &rss)
				peak = max(peak, rss*uint64(os.Getpagesize()))
				select {
				case <-done:
					return
				case <-tick.C:
				}
			}
		}()
		return func() {
			close(done)
			<-stopped
			t.Logf("puncak sampel RSS %.2f MiB heap %.2f MiB", float64(peak)/1048576, float64(heap)/1048576)
		}
	}
	hash := digest(src)
	start := time.Now()
	report("awal", start)
	end := sample()
	b, _, ok := m.pack("files:all", "")
	end()
	if !ok || b.Size < 64<<20 {
		t.Fatal("backup")
	}
	report("backup", start)
	dest := t.TempDir()
	start = time.Now()
	end = sample()
	ok = unpack(m.bundlePath(b, ""), dest)
	end()
	if !ok {
		t.Fatal("restore")
	}
	report("restore", start)
	files, e := os.ReadDir(dest)
	if e != nil || len(files) != 1001 || hash == "" || digest(dest+"/archive") != hash {
		t.Fatal("verifikasi", len(files))
	}
}
