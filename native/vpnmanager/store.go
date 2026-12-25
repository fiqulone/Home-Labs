package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Peer struct {
	Key, Name, IP, PSK, Conf string
	Disabled                 bool
	User, Salt, Hash, Owner  string
	OVPNCN, OVPNIP, OVPNConf string
	Quota, Used              int64
	OVQuota, OVUsed          int64
	QuotaSplit               bool
	Gen                      int64
	TotalDown, TotalUp       int64
}

func (p Peer) Over() bool { return p.Quota > 0 && p.Used >= p.Quota }

func (p Peer) OVOver() bool { return p.OVQuota > 0 && p.OVUsed >= p.OVQuota }

type counter struct{ Rx, Tx, Handshake int64 }

type amount struct{ Down, Up int64 }

type Event struct {
	At   int64  `json:"at"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type state struct {
	Peers    []Peer
	Usage    map[string]amount
	Counters map[string]counter
	Events   []Event
	Quota    int
	Gone     amount
}

type Store struct {
	mu    sync.Mutex
	path  string
	d     state
	dirty bool
}

func openStore(path string) (*Store, error) {
	s := &Store{path: path, d: state{Usage: map[string]amount{}, Counters: map[string]counter{}, Quota: 200}}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.d); err != nil {
		return s, err
	}
	for i := range s.d.Peers {
		if p := &s.d.Peers[i]; !p.QuotaSplit {
			p.OVQuota, p.OVUsed, p.QuotaSplit = p.Quota, 0, true
			s.dirty = true
		}
	}
	return s, s.flush()
}

func (s *Store) flush() error {
	if !s.dirty {
		return nil
	}
	b, err := json.Marshal(s.d)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.flush()
}

func (s *Store) Peers() []Peer {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Peer(nil), s.d.Peers...)
}

func (s *Store) AddPeer(p Peer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.QuotaSplit = true
	s.d.Peers = append(s.d.Peers, p)
	s.dirty = true
	return s.flush()
}

func (s *Store) Update(key string, change func(*Peer)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Peers {
		if s.d.Peers[i].Key == key {
			change(&s.d.Peers[i])
		}
	}
	s.dirty = true
	return s.flush()
}

func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.d.Peers {
		if p.Key == key {
			s.d.Gone.Down += p.TotalDown
			s.d.Gone.Up += p.TotalUp
			s.d.Peers = append(s.d.Peers[:i:i], s.d.Peers[i+1:]...)
			break
		}
	}
	delete(s.d.Counters, key)
	for k := range s.d.Usage {
		if strings.HasPrefix(k, key+"|") {
			delete(s.d.Usage, k)
		}
	}
	s.dirty = true
	return s.flush()
}

func (s *Store) ResetCounter(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.d.Counters[key]; ok {
		s.d.Counters[key] = counter{0, 0, c.Handshake}
		s.dirty = true
	}
}

func (s *Store) Totals() (down, up int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	down, up = s.d.Gone.Down, s.d.Gone.Up
	for _, p := range s.d.Peers {
		down += p.TotalDown
		up += p.TotalUp
	}
	return
}

func (s *Store) Counter(key string) (counter, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.d.Counters[key]
	return c, ok
}

func (s *Store) Record(key string, c counter, down, up int64, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.d.Counters[key]; ok && old == c && down+up == 0 {
		return
	}
	s.d.Counters[key] = c
	if down+up > 0 {
		for i := range s.d.Peers {
			if p := &s.d.Peers[i]; p.Key == key {
				p.Used += down + up
				if p.Quota > 0 {
					p.Used = min(p.Used, p.Quota)
				}
				p.TotalDown += down
				p.TotalUp += up
			}
		}
		k := usageKey(key, "wg", now)
		a := s.d.Usage[k]
		s.d.Usage[k] = amount{a.Down + down, a.Up + up}
	}
	s.dirty = true
}

func usageKey(key, proto string, now time.Time) string {
	return key + "|" + proto + "|" + strconv.FormatInt(now.Unix()/3600*3600, 10)
}

func usageParts(k string) (key, proto string, hour int64) {
	parts := strings.Split(k, "|")
	if len(parts) == 2 {
		hour, _ = strconv.ParseInt(parts[1], 10, 64)
		return parts[0], "legacy", hour
	}
	if len(parts) >= 3 {
		hour, _ = strconv.ParseInt(parts[len(parts)-1], 10, 64)
		return strings.Join(parts[:len(parts)-2], "|"), parts[len(parts)-2], hour
	}
	return k, "legacy", 0
}

func (s *Store) Sum(key string, from, to int64) (down, up int64) {
	return s.SumProto(key, "", from, to)
}

func (s *Store) SumProto(key, proto string, from, to int64) (down, up int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, a := range s.d.Usage {
		id, p, hour := usageParts(k)
		if (key == "" || id == key) && (proto == "" || p == proto) && hour >= from && hour < to {
			down += a.Down
			up += a.Up
		}
	}
	return
}

func (s *Store) Prune(before int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.d.Usage {
		_, _, hour := usageParts(k)
		if hour < before {
			delete(s.d.Usage, k)
			s.dirty = true
		}
	}
}

func (s *Store) AddEvent(name, kind string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Events = append(s.d.Events, Event{at.Unix(), name, kind})
	if n := len(s.d.Events); n > 200 {
		s.d.Events = s.d.Events[n-200:]
	}
	s.dirty = true
}

func (s *Store) Events() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Event{}
	for i := len(s.d.Events) - 1; i >= 0 && len(out) < 50; i-- {
		out = append(out, s.d.Events[i])
	}
	return out
}

func (s *Store) Quota() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Quota
}

func (s *Store) SetQuota(n int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Quota = n
	s.dirty = true
	return s.flush()
}
