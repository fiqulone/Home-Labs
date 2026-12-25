package monitor

import (
	"context"
	"testing"
	"time"
)

func TestMissingVolume(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := Start(ctx, t.TempDir()+"/missing")
	data, ch := c.Read()
	if data["storage"] != nil || data["memory"] == nil || data["uptimeSec"] == nil {
		t.Fatal(data)
	}
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("no updates")
	}
	next, _ := c.Read()
	if next["seq"].(uint64) <= data["seq"].(uint64) {
		t.Fatal(next)
	}
}
func TestVolume(t *testing.T) {
	v := volume(t.TempDir())
	if v == nil {
		t.Fatal("no volume")
	}
	home := v.(Object)["volumes"].([]Object)[0]
	if home["totalBytes"].(uint64) < home["usedBytes"].(uint64) {
		t.Fatal(home)
	}
}
