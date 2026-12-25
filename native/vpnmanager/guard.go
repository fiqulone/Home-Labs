package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)

var guardPrefixPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{2,24}$`)

func guardPrefix() string {
	if prefix := os.Getenv("GUARD_PREFIX"); guardPrefixPattern.MatchString(prefix) {
		return prefix
	}
	return "rvpn_"
}

func ownGuardTable(name string) bool {
	return strings.HasPrefix(name, guardPrefix())
}

type kernelQuota struct{ Bytes, Used int64 }

func guardName(p Peer, ovpn bool) string {
	if ovpn {
		return fmt.Sprintf("%s%s_%d_ovpn%s", guardPrefix(), strings.ReplaceAll(p.IP, ".", "_"), p.Gen, strings.ReplaceAll(p.OVPNIP, ".", "_"))
	}
	return fmt.Sprintf("%s%s_%d_wg", guardPrefix(), strings.ReplaceAll(p.IP, ".", "_"), p.Gen)
}

func guardRules(table string, limit int64, ips ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {\n quota q { over %d bytes }\n", table, limit)
	for _, hook := range []string{"input", "output", "forward"} {
		fmt.Fprintf(&b, " chain %s {\n  type filter hook %s priority -10; policy accept;\n", hook, hook)
		for _, ip := range ips {
			if ip == "" {
				continue
			}
			if hook != "output" {
				fmt.Fprintf(&b, "  ip saddr %s quota name \"q\" drop\n", ip)
			}
			if hook != "input" {
				fmt.Fprintf(&b, "  ip daddr %s quota name \"q\" drop\n", ip)
			}
		}
		b.WriteString(" }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func listGuards() (map[string]kernelQuota, error) {
	out, err := command("", "nft", "-j", "list", "quotas")
	if err != nil {
		return nil, err
	}
	var doc struct {
		Nftables []struct {
			Quota *struct {
				Table       string
				Bytes, Used int64
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return nil, err
	}
	found := map[string]kernelQuota{}
	for _, e := range doc.Nftables {
		if q := e.Quota; q != nil && ownGuardTable(q.Table) {
			found[q.Table] = kernelQuota{q.Bytes, q.Used}
		}
	}
	return found, nil
}

func (m *Monitor) guard() (map[string]bool, map[string]bool) {
	failedWG, failedOV := map[string]bool{}, map[string]bool{}
	m.blockedWG, m.blockedOV = failedWG, failedOV
	peers := m.st.Peers()
	have, err := listGuards()
	if err != nil {
		log.Println(err)
		for _, p := range peers {
			if p.Quota > 0 {
				failedWG[p.Key] = true
			}
			if p.OVQuota > 0 && p.OVPNIP != "" {
				failedOV[p.Key] = true
			}
		}
		return failedWG, failedOV
	}
	want := map[string]bool{}
	for _, p := range peers {
		specs := []struct {
			ovpn        bool
			quota, used int64
			ip          string
			over        bool
			failed      map[string]bool
		}{
			{false, p.Quota, p.Used, p.IP, p.Over(), failedWG},
			{true, p.OVQuota, p.OVUsed, p.OVPNIP, p.OVOver(), failedOV},
		}
		for _, sp := range specs {
			if sp.quota <= 0 || sp.ip == "" {
				continue
			}
			name := guardName(p, sp.ovpn)
			want[name] = true
			if q, ok := have[name]; ok {
				if q.Used >= q.Bytes && !sp.over {
					ovpn := sp.ovpn
					if err := m.st.Update(p.Key, func(o *Peer) {
						if ovpn {
							o.OVUsed = o.OVQuota
						} else {
							o.Used = o.Quota
						}
					}); err != nil {
						log.Println(err)
					}
				}
				continue
			}
			if _, err := command(guardRules(name, max(sp.quota-sp.used, 1), sp.ip), "nft", "-f", "-"); err != nil {
				log.Println(err)
				sp.failed[p.Key] = true
			}
		}
	}
	for name := range have {
		if !want[name] && ownGuardTable(name) {
			if _, err := command("", "nft", "delete", "table", "inet", name); err != nil {
				log.Println(err)
			}
		}
	}
	return failedWG, failedOV
}
