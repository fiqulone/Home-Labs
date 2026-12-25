package monitor

import (
	"os"
	"testing"
	"time"
)

func TestPowerRAPL(t *testing.T) {
	if _, e := os.Stat("/sys/class/powercap/intel-rapl:0/energy_uj"); e != nil {
		t.Skip("RAPL tidak tersedia")
	}
	s := sampler{}
	now := time.Now()
	if got := s.power(now); got != nil {
		t.Fatal("sampel pertama harus kosong", got)
	}
	time.Sleep(50 * time.Millisecond)
	got := s.power(time.Now())
	watts, ok := got.(float64)
	if !ok || watts < 0 || watts > 100000 {
		t.Fatal("watt tidak valid", got)
	}
}
