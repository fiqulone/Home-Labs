package main

import (
	"os"
	"testing"
	"time"
)

func TestTrafficProtocolSplit(t *testing.T) {
	d := t.TempDir()
	path := d + "/d.json"
	now := time.Date(2026, 12, 22, 10, 30, 0, 0, time.UTC)
	hour := now.Unix() / 3600 * 3600
	legacy := []byte(`{"Peers":[{"Key":"a","User":"andi","QuotaSplit":true}],"Usage":{"a|` + itoa(hour) + `":{"Down":100,"Up":10}},"Counters":{}}`)
	os.WriteFile(path, legacy, 0o600)
	st, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	st.AddPeer(Peer{Key: "b", User: "budi"})
	st.Record("a", counter{5, 50, 1}, 50, 5, now)
	st.Meter("cn-a", "a", counter{7, 70, 2}, now)
	st.Record("b", counter{1, 10, 1}, 10, 1, now)

	out := traffic(st, "a", "7d", now)
	last := out[len(out)-1]
	if last.Down != 220 || last.Up != 22 || last.WGDown != 50 || last.WGUp != 5 || last.OVDown != 70 || last.OVUp != 7 || last.LegacyDown != 100 || last.LegacyUp != 10 {
		t.Fatalf("pisah protokol salah: %+v", last)
	}
	all := traffic(st, "", "7d", now)
	last = all[len(all)-1]
	if last.Down != 230 || last.WGDown != 60 || last.OVDown != 70 || last.LegacyDown != 100 {
		t.Fatalf("global admin salah: %+v", last)
	}
	if err := st.Rekey("a", "a2", "psk", "conf"); err != nil {
		t.Fatal(err)
	}
	out = traffic(st, "a2", "7d", now)
	if last = out[len(out)-1]; last.Down != 220 || last.WGDown != 50 || last.OVDown != 70 || last.LegacyDown != 100 {
		t.Fatalf("rekey menghilangkan riwayat: %+v", last)
	}
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	b := []byte{}
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}
