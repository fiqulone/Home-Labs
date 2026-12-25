package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var endpointLine = regexp.MustCompile(`(?m)^Endpoint = .*$`)

const onlineWindow = 35 * time.Second

type livePeer struct {
	Key, PSK, Endpoint, IP string
	Handshake, Rx, Tx      int64
}

type PeerView struct {
	Owner     string  `json:"-"`
	Ovpn      bool    `json:"ovpn"`
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	IP        string  `json:"ip"`
	Online    bool    `json:"online"`
	Disabled  bool    `json:"disabled"`
	HasConf   bool    `json:"hasConf"`
	Handshake int64   `json:"handshake"`
	Down      int64   `json:"down"`
	Up        int64   `json:"up"`
	User      string  `json:"user"`
	Quota     int64   `json:"quota"`
	Used      int64   `json:"used"`
	Over      bool    `json:"over"`
	OVQuota   int64   `json:"ovQuota"`
	OVUsed    int64   `json:"ovUsed"`
	OVOver    bool    `json:"ovOver"`
	Deletable bool    `json:"deletable"`
	TotalDown int64   `json:"totalDown"`
	TotalUp   int64   `json:"totalUp"`
	DownRate  float64 `json:"downRate"`
	UpRate    float64 `json:"upRate"`
}

type Snapshot struct {
	Now     int64       `json:"now"`
	Active  bool        `json:"active"`
	Iface   string      `json:"iface"`
	Addr    string      `json:"addr"`
	Port    string      `json:"port"`
	Peers   []PeerView  `json:"peers"`
	Month   int64       `json:"month"`
	Admin   bool        `json:"admin"`
	AllDown int64       `json:"allDown"`
	AllUp   int64       `json:"allUp"`
	Quota   int         `json:"quota"`
	System  SystemStats `json:"system"`
}

type Monitor struct {
	iface, dir string
	st         *Store
	loc        *time.Location

	op        sync.Mutex
	mu        sync.RWMutex
	snap      Snapshot
	online    map[string]bool
	active    map[string]time.Time
	kick      chan struct{}
	port      string
	pub       string
	last      time.Time
	sys       sysReader
	subs      map[chan Snapshot]struct{}
	nameMap   map[string]string
	blockedWG map[string]bool
	blockedOV map[string]bool
}

func newMonitor(iface, dir string, st *Store, loc *time.Location) *Monitor {
	return &Monitor{iface: iface, dir: dir, st: st, loc: loc, online: map[string]bool{}, active: map[string]time.Time{}, kick: make(chan struct{}, 1), subs: map[chan Snapshot]struct{}{}}
}

func (m *Monitor) poke() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

func (m *Monitor) run(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for n := 0; ; n++ {
		m.tick()
		if n%1800 == 0 {
			m.st.Prune(time.Now().AddDate(0, 0, -62).Unix())
		}
		if err := m.st.Flush(); err != nil {
			log.Println(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-m.kick:
		}
	}
}

func command(stdin, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	if stdin != "" {
		c.Stdin = strings.NewReader(stdin)
	}
	out, err := c.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("%s: %s", name, strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (m *Monitor) dump() ([]livePeer, error) {
	out, err := command("", "wg", "show", m.iface, "dump")
	if err != nil {
		return nil, err
	}
	var peers []livePeer
	for i, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if i == 0 {
			if len(f) >= 3 {
				m.pub, m.port = f[1], f[2]
			}
			continue
		}
		if len(f) < 8 {
			continue
		}
		p := livePeer{Key: f[0], PSK: f[1], Endpoint: f[2]}
		if p.PSK == "(none)" {
			p.PSK = ""
		}
		p.IP, _, _ = strings.Cut(strings.Split(f[3], ",")[0], "/")
		p.Handshake, _ = strconv.ParseInt(f[4], 10, 64)
		p.Rx, _ = strconv.ParseInt(f[5], 10, 64)
		p.Tx, _ = strconv.ParseInt(f[6], 10, 64)
		peers = append(peers, p)
	}
	return peers, nil
}

func (m *Monitor) fileName(key string) string {
	files, _ := filepath.Glob(filepath.Join(m.dir, "*.pub"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err == nil && strings.TrimSpace(string(b)) == key {
			n := strings.TrimSuffix(filepath.Base(f), ".pub")
			if n != "server" {
				return n
			}
		}
	}
	return ""
}

func (m *Monitor) apply(p Peer) error {
	args := []string{"set", m.iface, "peer", p.Key, "allowed-ips", p.IP + "/32"}
	stdin := ""
	if p.PSK != "" {
		args = append(args, "preshared-key", "/dev/stdin")
		stdin = p.PSK + "\n"
	}
	_, err := command(stdin, "wg", args...)
	return err
}

func (m *Monitor) remove(key string) error {
	_, err := command("", "wg", "set", m.iface, "peer", key, "remove")
	if err == nil {
		m.st.ResetCounter(key)
	}
	return err
}

func (m *Monitor) reconcile(live []livePeer) ([]Peer, map[string]livePeer, error) {
	var err error
	stored := m.st.Peers()
	known := map[string]bool{}
	for _, p := range stored {
		known[p.Key] = true
	}
	byKey := map[string]livePeer{}
	for _, l := range live {
		byKey[l.Key] = l
		if known[l.Key] {
			continue
		}
		name := m.fileName(l.Key)
		if name == "" {
			name = "Perangkat " + l.IP
		}
		p := Peer{Key: l.Key, Name: name, IP: l.IP, PSK: l.PSK}
		if err := m.st.AddPeer(p); err != nil {
			return nil, nil, err
		}
		stored = append(stored, p)
	}
	failed, _ := m.guard()
	stored = m.st.Peers()
	for _, p := range stored {
		_, up := byKey[p.Key]
		switch {
		case (p.Disabled || p.Over() || failed[p.Key]) && up:
			err = m.remove(p.Key)
			delete(byKey, p.Key)
		case !p.Disabled && !p.Over() && !failed[p.Key] && !up:
			err = m.apply(p)
		}
		if err != nil {
			log.Println(err)
		}
	}
	return stored, byKey, nil
}

func delta(cur, prev int64) int64 {
	if cur < prev {
		return cur
	}
	return cur - prev
}

func (m *Monitor) meterWireGuard(live []livePeer, now time.Time) {
	known := map[string]bool{}
	for _, p := range m.st.Peers() {
		known[p.Key] = true
	}
	for _, l := range live {
		if !known[l.Key] {
			continue
		}
		old, seen := m.st.Counter(l.Key)
		var down, up int64
		if seen {
			down, up = delta(l.Tx, old.Tx), delta(l.Rx, old.Rx)
		}
		handshake := old.Handshake
		if l.Handshake > 0 {
			handshake = l.Handshake
		}
		m.st.Record(l.Key, counter{l.Rx, l.Tx, handshake}, down, up, now)
	}
}

func (m *Monitor) tick() {
	m.op.Lock()
	defer m.op.Unlock()
	now := time.Now().In(m.loc)
	live, err := m.dump()
	snap := Snapshot{Now: now.Unix(), Iface: m.iface, Active: err == nil, Quota: m.st.Quota(), System: m.sys.read(), Peers: []PeerView{}}
	if err != nil {
		log.Println(err)
		m.publish(snap)
		return
	}
	m.meterWireGuard(live, now)
	ov := m.meterOvpn(now)
	stored, byKey, err := m.reconcile(live)
	if err != nil {
		log.Println(err)
		return
	}
	snap.Port = m.port
	snap.Addr, _ = command("", "sh", "-c", `ip -4 -o addr show dev "$0" | awk '{print $4}'`, m.iface)
	secs := now.Sub(m.last).Seconds()
	week := dayStart(now).AddDate(0, 0, -6).Unix()
	for _, p := range stored {
		v := PeerView{Ovpn: p.OVPNConf != "", Owner: p.Owner, Key: p.Key, Name: p.Name, IP: p.IP, Disabled: p.Disabled, HasConf: m.config(p) != "", User: p.User, Quota: p.Quota, OVQuota: p.OVQuota, Deletable: p.Conf != ""}
		old, seen := m.st.Counter(p.Key)
		v.Handshake = old.Handshake
		if l, ok := byKey[p.Key]; ok {
			var down, up int64
			if seen {
				down, up = delta(l.Tx, old.Tx), delta(l.Rx, old.Rx)
			}
			if l.Handshake > 0 {
				v.Handshake = l.Handshake
			}
			first := m.last.IsZero() && now.Unix()-l.Handshake < 180
			if first || (seen && (l.Rx != old.Rx || v.Handshake != old.Handshake)) || (!seen && l.Handshake > 0) {
				m.active[p.Key] = now
			}
			m.st.Record(p.Key, counter{l.Rx, l.Tx, v.Handshake}, down, up, now)
			if !m.last.IsZero() && secs > 0 {
				v.DownRate, v.UpRate = float64(down)/secs, float64(up)/secs
			}
			v.Online = l.Handshake > 0 && now.Sub(m.active[p.Key]) < onlineWindow
		}
		if a, ok := ov[p.Key]; ok && !p.Disabled {
			v.Online, v.Handshake = true, now.Unix()
			if !m.last.IsZero() && secs > 0 {
				v.DownRate += float64(a.Down) / secs
				v.UpRate += float64(a.Up) / secs
			}
		}
		was, tracked := m.online[p.Key]
		if tracked && was != v.Online {
			kind := "Terputus"
			if v.Online {
				kind = "Tersambung"
			}
			m.st.AddEvent(p.Name, kind, now)
		}
		m.online[p.Key] = v.Online
		v.Down, v.Up = m.st.Sum(p.Key, week, now.Unix()+3600)
		if cur, err := m.find(p.Key); err == nil {
			if _, live := byKey[p.Key]; live && cur.Over() {
				if err := m.remove(p.Key); err != nil {
					log.Println(err)
				}
				v.Online, v.DownRate, v.UpRate = false, 0, 0
			}
			if cur.Over() {
				if _, ovLive := ov[p.Key]; !ovLive || cur.OVOver() {
					v.Online, v.DownRate, v.UpRate = false, 0, 0
				}
			}
			v.Used, v.Over, v.OVUsed, v.OVOver, v.TotalDown, v.TotalUp = cur.Used, cur.Over(), cur.OVUsed, cur.OVOver(), cur.TotalDown, cur.TotalUp
		}
		snap.Peers = append(snap.Peers, v)
	}
	m.syncOvpn()
	md, mu := m.st.Sum("", time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, m.loc).Unix(), now.Unix()+3600)
	snap.Month = md + mu
	snap.AllDown, snap.AllUp = m.st.Totals()
	m.last = now
	m.publish(snap)
}

func (m *Monitor) publish(s Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.snap = s
	for ch := range m.subs {
		select {
		case ch <- s:
		default:
		}
	}
}

func (m *Monitor) subscribe() (chan Snapshot, func()) {
	ch := make(chan Snapshot, 1)
	m.mu.Lock()
	if m.snap.Now > 0 {
		ch <- m.snap
	}
	m.subs[ch] = struct{}{}
	m.mu.Unlock()
	return ch, func() {
		m.mu.Lock()
		delete(m.subs, ch)
		m.mu.Unlock()
	}
}

func (m *Monitor) config(p Peer) string {
	if p.Conf != "" {
		if e := wgEndpoint(); e != "" {
			return endpointLine.ReplaceAllLiteralString(p.Conf, "Endpoint = "+e)
		}
		return p.Conf
	}
	name := m.fileName(p.Key)
	if name == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(m.dir, name+".conf"))
	if err != nil {
		return ""
	}
	return string(b)
}

func (m *Monitor) find(key string) (Peer, error) {
	for _, p := range m.st.Peers() {
		if p.Key == key {
			return p, nil
		}
	}
	return Peer{}, errors.New("perangkat tidak ditemukan")
}

func (m *Monitor) Toggle(key, requester string) error {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.find(key)
	if err != nil {
		return err
	}
	if !p.Disabled && p.IP == requester {
		return errors.New("ini perangkat yang sedang Anda pakai, tidak bisa dinonaktifkan")
	}
	p.Disabled = !p.Disabled
	if err := m.sync(p); err != nil {
		return err
	}
	for _, c := range m.children(p.User) {
		c.Disabled = p.Disabled
		if err := errors.Join(m.sync(c), m.st.Update(c.Key, func(o *Peer) { o.Disabled = c.Disabled })); err != nil {
			return err
		}
	}
	return m.st.Update(key, func(o *Peer) { o.Disabled = p.Disabled })
}

func (m *Monitor) sync(p Peer) error {
	failed, _ := m.guard()
	m.syncOvpn()
	if failed[p.Key] {
		return errors.Join(errors.New("pembatas kuota WireGuard (nftables) gagal dipasang"), m.remove(p.Key))
	}
	if !p.Disabled && !p.Over() {
		return m.apply(p)
	}
	return m.remove(p.Key)
}

func applyQuotaMode(mode string, quota, used, amount int64, reset bool) (int64, int64, error) {
	switch mode {
	case "", "keep":
	case "unlimited":
		quota = 0
	case "add":
		if quota == 0 {
			return 0, 0, errors.New("akun unlimited, pilih Atur total untuk membatasi")
		}
		quota += amount
	case "set":
		if quota == 0 {
			used = 0
		}
		quota = amount
	default:
		return 0, 0, errors.New("pilihan kuota tidak valid")
	}
	if reset {
		used = 0
	}
	return quota, used, nil
}

func (m *Monitor) Edit(key, requester, mode string, amount int64, reset bool, ovMode string, ovAmount int64, ovReset bool, salt, hash string) error {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.find(key)
	if err != nil {
		return err
	}
	oldQuota, oldOVQuota := p.Quota, p.OVQuota
	if p.Quota, p.Used, err = applyQuotaMode(mode, p.Quota, p.Used, amount, reset); err != nil {
		return err
	}
	if p.OVQuota, p.OVUsed, err = applyQuotaMode(ovMode, p.OVQuota, p.OVUsed, ovAmount, ovReset); err != nil {
		return err
	}
	if p.Quota != oldQuota || p.OVQuota != oldOVQuota || reset || ovReset {
		p.Gen = time.Now().UnixNano()
	}
	if p.Quota > 0 && len(m.children(p.User)) > 0 {
		return errors.New("hapus perangkat tambahan dulu sebelum membatasi kuota WireGuard")
	}
	if p.IP == requester && p.Over() {
		return errors.New("kuota WireGuard ini akan memutus perangkat yang sedang Anda pakai")
	}
	if err := m.st.Update(key, func(o *Peer) {
		o.Quota, o.Used, o.OVQuota, o.OVUsed, o.Gen, o.QuotaSplit = p.Quota, p.Used, p.OVQuota, p.OVUsed, p.Gen, true
		if hash != "" && o.User != "" {
			o.Salt, o.Hash = salt, hash
		}
	}); err != nil {
		return err
	}
	return m.sync(p)
}

func (m *Monitor) Delete(key, requester string) error {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.find(key)
	if err != nil {
		return err
	}
	if p.Conf == "" {
		return errors.New("perangkat dari wg0.conf tidak bisa dihapus dari sini")
	}
	if p.IP == requester {
		return errors.New("ini perangkat yang sedang Anda pakai")
	}
	if err := m.remove(key); err != nil {
		return err
	}
	for _, c := range m.children(p.User) {
		if err := errors.Join(m.remove(c.Key), m.st.Delete(c.Key)); err != nil {
			return err
		}
	}
	delete(m.online, key)
	if err := m.st.Delete(key); err != nil {
		return err
	}
	m.guard()
	m.syncOvpn()
	return nil
}

func (m *Monitor) Add(p Peer, endpoint string, full bool) (string, error) {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	peers := m.st.Peers()
	if m.pub == "" {
		return "", errors.New("WireGuard belum aktif")
	}
	if p.Owner != "" {
		if err := m.allowDevice(p.Owner); err != nil {
			return "", err
		}
	}
	used := map[string]bool{}
	for _, o := range peers {
		used[o.IP] = true
		if p.User != "" && (strings.EqualFold(o.User, p.User) || strings.EqualFold(o.Name, p.User)) {
			return "", errors.New("nama pengguna sudah dipakai")
		}
	}
	addr, _ := command("", "sh", "-c", `ip -4 -o addr show dev "$0" | awk '{print $4}'`, m.iface)
	self, _, _ := strings.Cut(addr, "/")
	dot := strings.LastIndex(self, ".")
	if dot < 0 {
		return "", errors.New("alamat wg tidak terbaca")
	}
	ip := ""
	for i := 2; i < 255; i++ {
		c := self[:dot+1] + strconv.Itoa(i)
		if c != self && !used[c] {
			ip = c
			break
		}
	}
	if ip == "" {
		return "", errors.New("alamat IP habis")
	}
	if endpoint == "" {
		return "", errors.New("ENDPOINT belum diisi di konfigurasi layanan")
	}
	priv, err := command("", "wg", "genkey")
	if err != nil {
		return "", err
	}
	pub, err := command(priv+"\n", "wg", "pubkey")
	if err != nil {
		return "", err
	}
	psk, err := command("", "wg", "genpsk")
	if err != nil {
		return "", err
	}
	allowed, dns := self[:dot+1]+"0/24", ""
	if full {
		allowed, dns = "0.0.0.0/0", "DNS = 1.1.1.1\n"
	}
	conf := fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\n%s\n[Peer]\nPublicKey = %s\nPresharedKey = %s\nEndpoint = %s\nAllowedIPs = %s\nPersistentKeepalive = 25\n", priv, ip, dns, m.pub, psk, endpoint, allowed)
	if p.Name == "" {
		p.Name = p.User
	}
	p.Key, p.IP, p.PSK, p.Conf = pub, ip, psk, conf
	p.Gen = time.Now().UnixNano()
	if err := m.st.AddPeer(p); err != nil {
		return "", err
	}
	if err := m.sync(p); err != nil {
		return "", errors.Join(err, m.st.Delete(p.Key))
	}
	return pub, nil
}
