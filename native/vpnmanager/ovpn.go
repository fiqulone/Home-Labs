package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func ovDir() string { return env("OVPN_DIR", "/etc/openvpn/rumah") }

func ovpnSubnet() (*net.IPNet, error) {
	_, subnet, err := net.ParseCIDR(env("OVPN_SUBNET", "10.9.0.0/24"))
	if err != nil || subnet.IP.To4() == nil {
		return nil, errors.New("OVPN_SUBNET tidak valid, contoh 10.9.0.0/24")
	}
	ones, bits := subnet.Mask.Size()
	if bits != 32 || ones < 16 || ones > 30 {
		return nil, errors.New("OVPN_SUBNET harus IPv4 /16 sampai /30")
	}
	return subnet, nil
}

func ovpnAllocIP(used map[string]bool) (string, error) {
	subnet, err := ovpnSubnet()
	if err != nil {
		return "", err
	}
	base := subnet.IP.To4()
	ones, _ := subnet.Mask.Size()
	size := 1 << (32 - ones)
	start := int(base[0])<<24 | int(base[1])<<16 | int(base[2])<<8 | int(base[3])
	for offset := 2; offset < size-1; offset++ {
		value := start + offset
		candidate := net.IPv4(byte(value>>24), byte(value>>16), byte(value>>8), byte(value)).String()
		if !used[candidate] {
			return candidate, nil
		}
	}
	return "", errors.New("alamat OpenVPN habis")
}

func ovpnNetmask() string {
	subnet, err := ovpnSubnet()
	if err != nil {
		return "255.255.255.0"
	}
	return net.IP(subnet.Mask).String()
}

func pemText(kind string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
}

func ovpnProfile(cn string) (string, error) {
	host, port, err := net.SplitHostPort(os.Getenv("OVPN_ENDPOINT"))
	if err != nil {
		return "", errors.New("OVPN_ENDPOINT belum diisi (contoh vpn.domain.com:1194)")
	}
	ca, err := tls.LoadX509KeyPair(filepath.Join(ovDir(), "ca.crt"), filepath.Join(ovDir(), "ca.key"))
	if err != nil {
		return "", errors.New("OpenVPN belum dipasang, jalankan install.sh")
	}
	root, err := x509.ParseCertificate(ca.Certificate[0])
	if err != nil {
		return "", err
	}
	tc, err := os.ReadFile(filepath.Join(ovDir(), "tc.key"))
	if err != nil {
		return "", err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return "", err
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: cn},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(2, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}, root, &key.PublicKey, ca.PrivateKey)
	if err != nil {
		return "", err
	}
	priv, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("client\ndev tun\nproto udp\nremote %s %s\nresolv-retry infinite\nnobind\npersist-key\npersist-tun\nremote-cert-tls server\ndata-ciphers AES-256-GCM:AES-128-GCM\nauth SHA256\ntls-version-min 1.2\n<ca>\n%s</ca>\n<cert>\n%s</cert>\n<key>\n%s</key>\n<tls-crypt>\n%s</tls-crypt>\n",
		host, port, pemText("CERTIFICATE", root.Raw), pemText("CERTIFICATE", der), pemText("PRIVATE KEY", priv), tc), nil
}

func (m *Monitor) SetOvpn(key string, on bool) error {
	defer m.poke()
	m.op.Lock()
	defer m.op.Unlock()
	p, err := m.find(key)
	if err != nil {
		return err
	}
	cn, ip, conf := "", "", ""
	if on {
		if p.User == "" || p.Disabled {
			return errors.New("OpenVPN hanya untuk akun aktif")
		}
		if p.OVPNConf != "" {
			return nil
		}
		used := map[string]bool{}
		for _, o := range m.st.Peers() {
			used[o.OVPNIP] = true
		}
		if ip, err = ovpnAllocIP(used); err != nil {
			return err
		}
		cn = "ov-" + random(12)
		if conf, err = ovpnProfile(cn); err != nil {
			return err
		}
	}
	if err := m.st.Update(key, func(o *Peer) { o.OVPNCN, o.OVPNIP, o.OVPNConf = cn, ip, conf }); err != nil {
		return err
	}
	m.guard()
	m.syncOvpn()
	return nil
}

func (m *Monitor) syncOvpn() {
	dir := filepath.Join(ovDir(), "ccd")
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	want := map[string]string{}
	for _, p := range m.st.Peers() {
		if p.OVPNCN != "" && !p.Disabled && !p.OVOver() && !m.blockedOV[p.Key] {
			want[p.OVPNCN] = "ifconfig-push " + p.OVPNIP + " " + ovpnNetmask() + "\n"
		}
	}
	for _, f := range files {
		if _, ok := want[f.Name()]; !ok && strings.HasPrefix(f.Name(), "ov-") {
			os.Remove(filepath.Join(dir, f.Name()))
			if c, err := net.DialTimeout("unix", env("OVPN_SOCK", "/run/openvpn-rumah.sock"), time.Second); err == nil {
				c.SetDeadline(time.Now().Add(time.Second))
				fmt.Fprintf(c, "kill %s\nquit\n", f.Name())
				c.Read(make([]byte, 256))
				c.Close()
			}
		}
	}
	for cn, line := range want {
		path := filepath.Join(dir, cn)
		if b, _ := os.ReadFile(path); string(b) != line {
			os.WriteFile(path, []byte(line), 0o644)
		}
	}
}

func (s *Server) setOvpn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key string
		On  bool
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fail(w, 400, "permintaan tidak valid")
		return
	}
	audit(r, fmt.Sprintf("ovpn_%t", in.On), in.Key)
	done(w, s.wg.SetOvpn(in.Key, in.On))
}

func (s *Server) ovpnFile(w http.ResponseWriter, r *http.Request) {
	own, _ := s.who(r)
	key := r.URL.Query().Get("key")
	if own != "" && own != key {
		fail(w, 403, "bukan milik Anda")
		return
	}
	p, err := s.wg.find(key)
	if err != nil || p.OVPNConf == "" || p.Disabled {
		fail(w, 404, "OpenVPN belum aktif untuk akun ini")
		return
	}
	w.Header().Set("Content-Type", "application/x-openvpn-profile")
	w.Header().Set("Content-Disposition", `attachment; filename="`+unsafeName.ReplaceAllString(p.User, "-")+`.ovpn"`)
	w.Write([]byte(p.OVPNConf))
}
