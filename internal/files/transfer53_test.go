package files

import (
	"bytes"
	"io/fs"
	"testing"
)

func TestTransfer53(t *testing.T) {
	allowed := true
	r := transfer{ReadSeeker: bytes.NewReader(make([]byte, 2<<20)), check: func() bool { return allowed }}
	buf := make([]byte, 2<<20)
	if n, e := r.Read(buf); n != 1<<20 || e != nil {
		t.Fatal(n, e)
	}
	allowed = false
	for range 2 {
		if n, e := r.Read(buf); n != 0 || e != fs.ErrPermission {
			t.Fatal(n, e)
		}
	}
}
