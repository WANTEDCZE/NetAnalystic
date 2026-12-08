package main

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"
)

const customLimit = 5

var hostnameLabel = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func validCustom(v string) bool {
	if canonicalIP(v) != "" {
		addr, zone, _ := strings.Cut(v, "%")
		ip := net.ParseIP(addr)
		return !ip.IsUnspecified() && !ip.IsMulticast() && (zone == "" || (ip.To4() == nil && ip.IsLinkLocalUnicast() && regexp.MustCompile(`^[0-9]{1,10}$`).MatchString(zone)))
	}
	if len(v) > 253 || v == "" {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(v, "."), ".") {
		if !hostnameLabel.MatchString(label) {
			return false
		}
	}
	return true
}
func validateCustom(s Settings) error {
	if len(s.Custom) > customLimit {
		return fmt.Errorf("Maximálně %d vlastních cílů", customLimit)
	}
	for _, v := range s.Custom {
		v = strings.TrimSpace(v)
		if !validCustom(v) {
			return fmt.Errorf("Neplatný cíl: %s (zadejte IP nebo doménu bez URL)", v)
		}
		if ip := canonicalIP(v); ip != "" && strings.Contains(ip, ":") && !s.IPv6 {
			return fmt.Errorf("Pro cíl %s zapněte IPv6", v)
		}
	}
	return nil
}
func resolveCustom(ctx context.Context, s Settings) ([]Target, []Check) {
	var out []Target
	var checks []Check
	seen := map[string]bool{}
	for i, raw := range s.Custom {
		if ctx.Err() != nil {
			break
		}
		v := strings.TrimSpace(raw)
		ip := canonicalIP(v)
		var err error
		if ip == "" {
			var ips []net.IPAddr
			ips, err = lookup(ctx, net.DefaultResolver, v)
			// Prefer IPv4 for names; when IPv6 is enabled, include one address per family.
			if err == nil {
				for _, family := range []bool{false, true} {
					if family && !s.IPv6 {
						continue
					}
					for _, a := range ips {
						if (a.IP.To4() == nil) != family || a.IP.IsUnspecified() || a.IP.IsMulticast() {
							continue
						}
						address := canonicalIP(a.String())
						if address == "" {
							continue
						}
						if !seen[address] {
							seen[address] = true
							out = append(out, Target{fmt.Sprintf("custom%d-%d", i+1, len(out)), "Vlastní · " + v, address})
						}
						if ip == "" {
							ip = address
						}
						break
					}
				}
			}
		} else if !seen[ip] {
			seen[ip] = true
			out = append(out, Target{fmt.Sprintf("custom%d-%d", i+1, len(out)), "Vlastní · " + v, ip})
		}
		detail := ip
		if err != nil {
			detail = err.Error()
		}
		if ip == "" && err == nil {
			detail = "Žádná adresa v povolené rodině IP"
		}
		checks = append(checks, Check{ID: fmt.Sprintf("custom-resolve-%d", i), Label: "Vlastní cíl · " + v, Status: status(ip != ""), Detail: detail})
	}
	return out, checks
}

// Reference endpoints are opt-in. The operator must choose hosts that answer ICMP and listen on TCP/443.
func validateReferences(s Settings) error {
	if len(s.Reference) > 3 {
		return fmt.Errorf("Maximálně 3 referenční cíle ISP")
	}
	return validateCustom(Settings{Custom: s.Reference, IPv6: s.IPv6})
}
func resolveReferences(ctx context.Context, s Settings) ([]Target, []Check) {
	ts, checks := resolveCustom(ctx, Settings{Custom: s.Reference, IPv6: s.IPv6})
	for i := range ts {
		ts[i].ID = strings.Replace(ts[i].ID, "custom", "ref", 1)
		ts[i].Label = strings.Replace(ts[i].Label, "Vlastní", "Reference ISP", 1)
	}
	for i := range checks {
		checks[i].ID = strings.Replace(checks[i].ID, "custom", "ref", 1)
		checks[i].Label = strings.Replace(checks[i].Label, "Vlastní cíl", "Reference ISP", 1)
	}
	return ts, checks
}
