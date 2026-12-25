package httpapi

import (
	"math"
	"testing"
)

func TestVolumeBytesSaturate74(t *testing.T) {
	if volumeBytes(math.MaxUint64, 4096) != math.MaxUint64 || volumeBytes(3, 4096) != 12288 || volumeBytes(10, 0) != 0 {
		t.Fatal(volumeBytes(math.MaxUint64, 4096))
	}
}
