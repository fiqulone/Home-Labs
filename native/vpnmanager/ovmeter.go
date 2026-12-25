package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

func ovStatus() map[string]counter {
	out := map[string]counter{}
	c, err := net.DialTimeout("unix", env("OVPN_SOCK", "/run/openvpn-rumah.sock"), time.Second)
	if err != nil {
		return out
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	fmt.Fprint(c, "status 2\n")
	for sc := bufio.NewScanner(c); sc.Scan() && sc.Text() != "END"; {
		f := strings.Split(sc.Text(), ",")
		if len(f) < 9 || f[0] != "CLIENT_LIST" {
			continue
		}
		var v counter
		v.Rx, _ = strconv.ParseInt(f[5], 10, 64)
		v.Tx, _ = strconv.ParseInt(f[6], 10, 64)
		v.Handshake, _ = strconv.ParseInt(f[8], 10, 64)
		out[f[1]] = v
	}
	return out
}

func (s *Store) Meter(cn, key string, c counter, now time.Time) (down, up int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.d.Counters["ov|"+cn]
	down, up = c.Tx, c.Rx
	if old.Handshake == c.Handshake && c.Tx >= old.Tx && c.Rx >= old.Rx {
		down, up = c.Tx-old.Tx, c.Rx-old.Rx
	}
	s.d.Counters["ov|"+cn] = c
	if down+up == 0 {
		return
	}
	for i := range s.d.Peers {
		if p := &s.d.Peers[i]; p.Key == key {
			p.OVUsed += down + up
			if p.OVQuota > 0 {
				p.OVUsed = min(p.OVUsed, p.OVQuota)
			}
			p.TotalDown += down
			p.TotalUp += up
		}
	}
	k := usageKey(key, "ov", now)
	a := s.d.Usage[k]
	s.d.Usage[k] = amount{a.Down + down, a.Up + up}
	s.dirty = true
	return
}

func (m *Monitor) meterOvpn(now time.Time) map[string]amount {
	live, out := ovStatus(), map[string]amount{}
	for _, p := range m.st.Peers() {
		if c, ok := live[p.OVPNCN]; ok && p.OVPNCN != "" {
			d, u := m.st.Meter(p.OVPNCN, p.Key, c, now)
			out[p.Key] = amount{d, u}
		}
	}
	return out
}
