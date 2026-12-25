package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
)

const maxDevices = 3

var deviceName = regexp.MustCompile(`^[A-Za-z0-9 _-]{2,30}$`)

func (s *Server) device(action string) http.HandlerFunc {
	return s.guard(func(w http.ResponseWriter, r *http.Request) {
		session, _ := s.who(r)
		me, err := s.wg.find(session)
		if session == "" || err != nil {
			fail(w, 403, "khusus akun pengguna")
			return
		}
		var in struct{ Key, Name string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail(w, 400, "permintaan tidak valid")
			return
		}
		var d Peer
		if action != "add" {
			d, err = s.wg.find(in.Key)
			if err != nil || (d.Key != me.Key && !strings.EqualFold(d.Owner, me.User)) {
				fail(w, 403, "bukan milik Anda")
				return
			}
		}
		if (action == "add" || action == "rename") && !deviceName.MatchString(in.Name) {
			fail(w, 400, "nama 2-30 karakter: huruf, angka, spasi, _ atau -")
			return
		}
		switch action {
		case "add":
			full := strings.Contains(me.Conf, "0.0.0.0/0")
			_, err = s.wg.Add(Peer{Owner: me.User, Name: in.Name}, env("ENDPOINT", wgEndpoint()), full)
		case "rename":
			err = s.st.Update(d.Key, func(o *Peer) { o.Name = in.Name })
			s.wg.poke()
		case "regen":
			var key string
			if key, err = s.wg.Regen(d.Key); key != "" {
				s.mu.Lock()
				for id, v := range s.sessions {
					if v.key == d.Key {
						v.key = key
						s.sessions[id] = v
					}
				}
				s.mu.Unlock()
			}
		case "delete":
			if d.Key == me.Key {
				err = errors.New("perangkat utama tidak bisa dicabut, buat ulang config-nya")
			} else {
				err = s.wg.Delete(d.Key, clientIP(r))
			}
		}
		audit(r, "device_"+action, me.User)
		done(w, err)
	})
}

func (m *Monitor) children(user string) []Peer {
	var out []Peer
	for _, p := range m.st.Peers() {
		if user != "" && strings.EqualFold(p.Owner, user) {
			out = append(out, p)
		}
	}
	return out
}

func (m *Monitor) allowDevice(owner string) error {
	for _, p := range m.st.Peers() {
		if strings.EqualFold(p.User, owner) {
			if p.Disabled || p.Quota > 0 {
				return errors.New("tambah perangkat hanya untuk akun aktif tanpa kuota, hubungi admin")
			}
			if len(m.children(owner)) >= maxDevices-1 {
				return errors.New("batas 3 perangkat tercapai")
			}
			return nil
		}
	}
	return errors.New("akun tidak ditemukan")
}

var secretLines = regexp.MustCompile(`(?m)^(PrivateKey|PresharedKey) = .*$`)

func (m *Monitor) Regen(old string) (string, error) {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.find(old)
	if err != nil {
		return "", err
	}
	if p.Conf == "" {
		return "", errors.New("config perangkat ini tidak tersimpan di server")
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
	conf := secretLines.ReplaceAllStringFunc(p.Conf, func(line string) string {
		if strings.HasPrefix(line, "PrivateKey") {
			return "PrivateKey = " + priv
		}
		return "PresharedKey = " + psk
	})
	if err := m.remove(old); err != nil {
		return "", err
	}
	if err := m.st.Rekey(old, pub, psk, conf); err != nil {
		return "", err
	}
	delete(m.online, old)
	p.Key, p.PSK, p.Conf = pub, psk, conf
	return pub, m.sync(p)
}

func (s *Store) Rekey(old, key, psk, conf string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.d.Peers {
		if p := &s.d.Peers[i]; p.Key == old {
			p.Key, p.PSK, p.Conf = key, psk, conf
		}
	}
	delete(s.d.Counters, old)
	for k, a := range s.d.Usage {
		if id, _, _ := usageParts(k); id == old {
			s.d.Usage[key+k[len(old):]] = a
			delete(s.d.Usage, k)
		}
	}
	s.dirty = true
	return s.flush()
}
