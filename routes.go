package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"math"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxHops = 30
const hopProbes = 3
const historyLimit = 240
const trendLimit = 30

type TraceHop struct {
	TTL       int       `json:"ttl"`
	At        time.Time `json:"at"`
	Round     int       `json:"round"`
	Addresses []string  `json:"addresses"`
	Replies   int       `json:"replies"`
	AvgMS     *float64  `json:"avg_ms"`
	Probes    []Echo    `json:"probes"`
	Reached   bool      `json:"reached"`
}
type DNSTrace struct {
	Target     Target         `json:"target"`
	Hops       []TraceHop     `json:"hops"`
	Status     string         `json:"status"`
	Started    time.Time      `json:"started"`
	Ended      *time.Time     `json:"ended,omitempty"`
	Round      int            `json:"round"`
	Completed  int            `json:"completed"`
	Changes    int            `json:"changes"`
	LastChange *time.Time     `json:"last_change,omitempty"`
	LastStatus string         `json:"last_status,omitempty"`
	Aggregates []HopAggregate `json:"aggregates"`
	History    []TraceRound   `json:"history,omitempty"`
}

func canonicalIP(s string) string {
	addr, zone, _ := strings.Cut(s, "%")
	ip := net.ParseIP(addr)
	if ip == nil {
		return ""
	}
	if ip.To4() != nil {
		return ip.String()
	}
	if zone != "" {
		return ip.String() + "%" + zone
	}
	return ip.String()
}
func sameIP(a, b string) bool {
	x, _, _ := strings.Cut(a, "%")
	y, _, _ := strings.Cut(b, "%")
	ip := net.ParseIP(x)
	return ip != nil && ip.Equal(net.ParseIP(y))
}
func dnsTargets(c Config, set Settings) []Target {
	t := []Target{}
	seen := map[string]bool{}
	add := func(id, label, ip string) {
		ip = canonicalIP(ip)
		if ip == "" || seen[ip] || (!set.IPv6 && strings.Contains(ip, ":")) {
			return
		}
		seen[ip] = true
		t = append(t, Target{id, label, ip})
	}
	// Public references first: they remain distinct from the customer's DNS configuration.
	add("cf4", "Cloudflare DNS IPv4", "1.1.1.1")
	add("gg4", "Google DNS IPv4", "8.8.8.8")
	if set.IPv6 {
		add("cf6", "Cloudflare DNS IPv6", "2606:4700:4700::1111")
		add("gg6", "Google DNS IPv6", "2001:4860:4860::8888")
	}
	r4, r6 := routeFor(c, "IPv4"), routeFor(c, "IPv6")
	n := 0
	for _, d := range c.DNS {
		for _, addr := range d.Servers {
			ip := net.ParseIP(strings.SplitN(addr, "%", 2)[0])
			if ip == nil || ip.IsUnspecified() {
				continue
			}
			if ip.To4() != nil {
				if r4 == nil || d.Index != r4.Index {
					continue
				}
			} else {
				if !set.IPv6 || r6 == nil || d.Index != r6.Index {
					continue
				}
				if ip.IsLinkLocalUnicast() && !strings.Contains(addr, "%") {
					addr += "%" + strconv.Itoa(d.Index)
				}
			}
			if seen[canonicalIP(addr)] {
				for i := range t {
					if t[i].IP == canonicalIP(addr) && !strings.Contains(t[i].Label, "nastavený") {
						t[i].Label += " · nastavený DNS"
					}
				}
				continue
			}
			if n >= 8 {
				continue
			}
			n++
			add(fmt.Sprintf("dns%d", n), fmt.Sprintf("Nastavený DNS · rozhraní %d", d.Index), addr)
		}
	}
	return t
}
func directDNS(ctx context.Context, t Target) Check {
	res := &net.Resolver{PreferGo: true, Dial: func(c context.Context, n, addr string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(c, n, net.JoinHostPort(t.IP, "53"))
	}}
	start := time.Now()
	ips, e := lookup(ctx, res, "www.cloudflare.com.")
	detail := fmt.Sprint(ips)
	if e != nil {
		detail = e.Error()
	}
	return Check{ID: "dns-direct-" + t.ID, Label: "DNS dotaz · " + t.IP, Status: status(e == nil && len(ips) > 0), Detail: detail, MS: float64(time.Since(start).Microseconds()) / 1000}
}
func validProbeCount(h TraceHop) int {
	n := 0
	for _, p := range h.Probes {
		if !p.Invalid {
			n++
		}
	}
	return n
}
func summarizeHop(ttl int, target string, probes []Echo) TraceHop {
	h := TraceHop{TTL: ttl, Probes: probes, Addresses: []string{}}
	seen := map[string]bool{}
	sum := 0.0
	for _, p := range probes {
		if p.Invalid {
			continue
		}
		if net.ParseIP(strings.SplitN(p.From, "%", 2)[0]) == nil {
			continue
		}
		if !seen[p.From] {
			seen[p.From] = true
			h.Addresses = append(h.Addresses, p.From)
		}
		if p.OK || p.Status == 11013 || p.Status == 11014 {
			h.Replies++
			sum += p.MS
		}
		if p.OK && sameIP(p.From, target) {
			h.Reached = true
		}
	}
	sort.Strings(h.Addresses)
	if h.Replies > 0 {
		avg := sum / float64(h.Replies)
		h.AvgMS = &avg
	}
	return h
}

type echoFunc func(string, byte, uint32, int, bool) Echo

func traceOne(ctx context.Context, t Target, probe echoFunc, publish func(TraceHop)) string {
	for ttl := 1; ttl <= maxHops; ttl++ {
		if ctx.Err() != nil {
			return "cancelled"
		}
		p := make([]Echo, hopProbes)
		var wg sync.WaitGroup
		// Three independent samples in each TTL round, bounded to 900 ms each.
		for i := range p {
			wg.Add(1)
			go func(i int) { defer wg.Done(); p[i] = timedEcho(probe, t.IP, byte(ttl), 900, 32, false) }(i)
		}
		wg.Wait()
		if ctx.Err() != nil {
			return "cancelled"
		}
		h := summarizeHop(ttl, t.IP, p)
		publish(h)
		if h.Reached {
			return "reached"
		}
	}
	if ctx.Err() != nil {
		return "cancelled"
	}
	return "limit"
}

type TraceRound struct {
	Round  int        `json:"round"`
	At     time.Time  `json:"at"`
	Status string     `json:"status"`
	Hops   []TraceHop `json:"hops"`
}
type HopAggregate struct {
	TTL           int      `json:"ttl"`
	Sent          int      `json:"sent"`
	Replies       int      `json:"replies"`
	AvgMS         *float64 `json:"avg_ms"`
	MinMS         *float64 `json:"min_ms"`
	MaxMS         *float64 `json:"max_ms"`
	JitterMS      *float64 `json:"jitter_ms"`
	JitterPairs   int      `json:"jitter_pairs"`
	previousRTT   *float64
	previousRound int
	LastAddresses string     `json:"last_addresses"`
	Changes       int        `json:"changes"`
	Trend         []*float64 `json:"trend"`
}

func (r *DNSTrace) record(h TraceHop) {
	h.At = time.Now()
	h.Round = r.Round
	i := h.TTL - 1
	for len(r.Aggregates) <= i {
		r.Aggregates = append(r.Aggregates, HopAggregate{TTL: len(r.Aggregates) + 1})
	}
	ag := &r.Aggregates[i]
	sig := strings.Join(h.Addresses, " / ")
	changed := false
	if sig != "" {
		if ag.LastAddresses != "" && ag.LastAddresses != sig {
			changed = true
			ag.Changes++
			r.Changes++
			now := h.At
			r.LastChange = &now
		}
		ag.LastAddresses = sig
	}
	ag.Sent += validProbeCount(h)
	if h.Replies > 0 && h.AvgMS != nil {
		sum := *h.AvgMS * float64(h.Replies)
		if ag.AvgMS != nil {
			sum += *ag.AvgMS * float64(ag.Replies)
		}
		mean := sum / float64(ag.Replies+h.Replies)
		ag.AvgMS = &mean
		for _, p := range h.Probes {
			if !p.Invalid && p.From != "" && (p.OK || p.Status == 11013 || p.Status == 11014) {
				ms := p.MS
				if ag.MinMS == nil || ms < *ag.MinMS {
					ag.MinMS = &ms
				}
				if ag.MaxMS == nil || ms > *ag.MaxMS {
					ag.MaxMS = &ms
				}
			}
		}
	}
	// Jitter between mean RTTs of consecutive successful rounds at this TTL.
	if h.AvgMS != nil && ag.previousRTT != nil && ag.previousRound+1 == h.Round && !changed {
		delta := math.Abs(*h.AvgMS - *ag.previousRTT)
		if ag.JitterMS != nil {
			delta += *ag.JitterMS * float64(ag.JitterPairs)
		}
		ag.JitterPairs++
		v := delta / float64(ag.JitterPairs)
		ag.JitterMS = &v
	}
	ag.previousRTT = h.AvgMS
	ag.previousRound = h.Round
	ag.Replies += h.Replies
	ag.Trend = append(ag.Trend, h.AvgMS)
	if len(ag.Trend) > trendLimit {
		ag.Trend = ag.Trend[1:]
	}
	if i < len(r.Hops) {
		r.Hops[i] = h
	} else {
		r.Hops = append(r.Hops, h)
	}
}
func (r *DNSTrace) finish(result string, n int) {
	now := time.Now()
	r.Ended = &now
	r.Status = result
	if result == "cancelled" {
		return
	}
	r.LastStatus = result
	r.Completed++
	r.Hops = r.Hops[:n]
	// Copy the slice; future rounds replace elements in the live route.
	h := append([]TraceHop(nil), r.Hops...)
	r.History = append(r.History, TraceRound{Round: r.Round, At: now, Status: result, Hops: h})
	if len(r.History) > historyLimit {
		r.History = r.History[1:]
	}
}
func (a *App) traceDNS(ctx context.Context, ts []Target, interval time.Duration, probe echoFunc) {
	a.edit(func(s *State) {
		for _, t := range ts {
			s.DNSTraces = append(s.DNSTraces, DNSTrace{Target: t, Status: "queued", Hops: []TraceHop{}})
		}
	})
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, t := range ts {
		wg.Add(1)
		go func(i int, t Target) {
			defer wg.Done()
			defer a.edit(func(s *State) { s.DNSTraces[i].Status = "stopped" })
			for ctx.Err() == nil {
				select {
				case sem <- struct{}{}:
				case <-ctx.Done():
					return
				}
				if ctx.Err() != nil {
					<-sem
					return
				}
				a.edit(func(s *State) { r := &s.DNSTraces[i]; r.Round++; r.Started = time.Now(); r.Status = "running" })
				n := 0
				result := traceOne(ctx, t, probe, func(h TraceHop) { n++; a.edit(func(s *State) { s.DNSTraces[i].record(h) }) })
				a.edit(func(s *State) { s.DNSTraces[i].finish(result, n) })
				<-sem
				if ctx.Err() != nil {
					return
				}
				// Pause after a round, not between hops. At most four complete routes run concurrently.
				select {
				case <-ctx.Done():
					return
				case <-time.After(interval):
				}
			}
		}(i, t)
	}
	wg.Wait()
}
func hopCSV(traces []DNSTrace) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.Write([]string{"target_id", "target_ip", "target_label", "trace_status", "round", "time", "ttl", "probe", "source_ip", "rtt_ms", "icmp_status", "echo_ok", "error", "probe_at", "call_duration_ms", "local_error"})
	for _, t := range traces {
		write := func(status string, hs []TraceHop) {
			for _, h := range hs {
				for i, p := range h.Probes {
					ms := ""
					if !p.Invalid && p.From != "" && (p.OK || p.Status == 11013 || p.Status == 11014) {
						ms = strconv.FormatFloat(p.MS, 'f', 2, 64)
					}
					w.Write([]string{t.Target.ID, t.Target.IP, t.Target.Label, status, strconv.Itoa(h.Round), h.At.Format(time.RFC3339Nano), strconv.Itoa(h.TTL), strconv.Itoa(i + 1), p.From, ms, strconv.FormatUint(uint64(p.Status), 10), strconv.FormatBool(p.OK), p.Error, echoTime(p, h.At).Format(time.RFC3339Nano), fmt.Sprint(p.DurationMS), strconv.FormatBool(p.Invalid)})
				}
			}
		}
		for _, r := range t.History {
			write(r.Status, r.Hops)
		}
		if len(t.History) == 0 {
			write(t.Status, t.Hops)
		} else if t.History[len(t.History)-1].Round != t.Round {
			var partial []TraceHop
			for _, h := range t.Hops {
				if h.Round == t.Round {
					partial = append(partial, h)
				}
			}
			write(t.Status, partial)
		}
	}
	w.Flush()
	return b.Bytes()
}
func traceText(t DNSTrace) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s) — %s; rounds %d, changes %d\n", t.Target.Label, t.Target.IP, t.Status, t.Completed, t.Changes)
	for _, h := range t.Hops {
		ms := "—"
		if h.AvgMS != nil {
			ms = fmt.Sprintf("%.1f ms", *h.AvgMS)
		}
		fmt.Fprintf(&b, "%2d  %-44s  %d/%d  %s\n", h.TTL, strings.Join(h.Addresses, ", "), h.Replies, len(h.Probes), ms)
	}
	fmt.Fprintln(&b, "\nCumulative per TTL: min / avg / max / round jitter (ms)")
	for _, a := range t.Aggregates {
		fmt.Fprintf(&b, "%2d %s / %s / %s / %s; %d/%d\n", a.TTL, msPDF(a.MinMS), msPDF(a.AvgMS), msPDF(a.MaxMS), msPDF(a.JitterMS), a.Replies, a.Sent)
	}
	return b.String()
}
