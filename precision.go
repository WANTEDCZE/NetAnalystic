package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A connection establishment time, not an ICMP RTT. A refusal is distinct from a timeout.
type TCPProbe struct {
	At     time.Time `json:"at"`
	MS     float64   `json:"ms"`
	Status string    `json:"status"`
	Error  string    `json:"error,omitempty"`
}

func tcpProbe(ctx context.Context, ip string) TCPProbe {
	return tcpProbeAddress(ctx, net.JoinHostPort(ip, "443"))
}
func tcpProbeAddress(ctx context.Context, address string) TCPProbe {
	start := time.Now()
	p := TCPProbe{At: start}
	d := net.Dialer{Timeout: 1800 * time.Millisecond}
	c, e := d.DialContext(ctx, "tcp", address)
	p.MS = float64(time.Since(start).Microseconds()) / 1000
	if e == nil {
		c.Close()
		p.Status = "connected"
		return p
	}
	p.Error = e.Error()
	p.Status = "failed"
	if ctx.Err() != nil {
		p.Status = "cancelled"
	} else if errors.Is(e, syscall.ECONNREFUSED) {
		p.Status = "refused"
	} else if ne, ok := e.(net.Error); ok && ne.Timeout() {
		p.Status = "timeout"
	}
	return p
}
func timedEcho(probe echoFunc, ip string, ttl byte, timeout uint32, size int, df bool) Echo {
	start := time.Now()
	p := probe(ip, ttl, timeout, size, df)
	p.At = &start
	p.DurationMS = float64(time.Since(start).Microseconds()) / 1000
	return p
}
func echoTime(p Echo, fallback time.Time) time.Time {
	if p.At != nil {
		return *p.At
	}
	return fallback
}
func percentile(sorted []float64, q float64) *float64 {
	if len(sorted) == 0 {
		return nil
	}
	i := int(math.Ceil(q*float64(len(sorted)))) - 1
	v := sorted[max(0, min(i, len(sorted)-1))]
	return &v
}
func enrichStats(st *Stats, t Target, rows []Sample) {
	var values []float64
	var sumsq float64
	var streak int
	var first, last time.Time
	for _, row := range rows {
		if p, ok := row.TCPDetail[t.ID]; ok && p.Status != "cancelled" {
			st.TCPSent++
			if p.Status == "connected" {
				st.TCPReceived++
				st.TCPAvg += p.MS
			}
		} else if v, ok := row.TCP[t.ID]; ok {
			st.TCPSent++
			if v {
				st.TCPReceived++
			}
		}
		p, ok := row.Values[t.ID]
		if !ok || p.Invalid {
			streak = 0
			continue
		}
		if p.OK {
			values = append(values, p.MS)
			sumsq += (p.MS - st.Avg) * (p.MS - st.Avg)
			streak = 0
			continue
		}
		at := echoTime(p, row.Time)
		if streak == 0 {
			st.NonresponseEvents++
			first = at
		}
		streak++
		last = at
		if streak > st.LongestStreak {
			st.LongestStreak = streak
		}
		if !first.IsZero() && last.Sub(first).Seconds() > st.LongestSpan {
			st.LongestSpan = last.Sub(first).Seconds()
		}
	}
	sort.Float64s(values)
	st.P50 = percentile(values, .5)
	st.P95 = percentile(values, .95)
	st.P99 = percentile(values, .99)
	if len(values) > 0 {
		v := math.Sqrt(sumsq / float64(len(values)))
		st.StdDev = &v
	}
	// Only connection-time samples contribute to this mean, not legacy booleans.
	n := 0
	for _, r := range rows {
		if p, ok := r.TCPDetail[t.ID]; ok && p.Status == "connected" {
			n++
		}
	}
	if n > 0 {
		st.TCPAvg /= float64(n)
		st.TCPMeasured = n
	}
}

// Correlation uses completed rounds and identical responder sets; no attribution of a faulty router.
func routeEvidence(r DNSTrace) []Check {
	isolated, shared, spikes := 0, 0, 0
	var last *TraceRound
	for i := range r.History {
		round := &r.History[i]
		if round.Status != "reached" && round.Status != "limit" {
			continue
		}
		hs := round.Hops
		for j, h := range hs {
			if h.Reached || validProbeCount(h) == 0 || h.Replies == validProbeCount(h) {
				continue
			}
			for _, later := range hs[j+1:] {
				if later.Reached && validProbeCount(later) > 0 && later.Replies == validProbeCount(later) {
					isolated++
					break
				}
			}
		}
		if len(hs) > 1 {
			end := hs[len(hs)-1]
			if end.Reached && end.Replies > 0 && end.Replies < validProbeCount(end) {
				for _, h := range hs[:len(hs)-1] {
					if h.Replies > 0 && h.Replies < validProbeCount(h) {
						shared++
						break
					}
				}
			}
		}
		if last != nil && round.Round == last.Round+1 && len(hs) == len(last.Hops) && len(hs) > 1 {
			// Compare the same set of responders and require a matching rise at the destination.
			deltas := make([]float64, len(hs))
			valid := true
			for j, h := range hs {
				old := last.Hops[j]
				if h.AvgMS == nil || old.AvgMS == nil || strings.Join(h.Addresses, "|") != strings.Join(old.Addresses, "|") {
					valid = false
					break
				}
				deltas[j] = *h.AvgMS - *old.AvgMS
			}
			if valid && hs[len(hs)-1].Reached && last.Hops[len(hs)-1].Reached && deltas[len(hs)-1] >= 20 {
				for _, d := range deltas[:len(deltas)-1] {
					if d >= 20 {
						spikes++
						break
					}
				}
			}
		}
		last = round
	}
	var out []Check
	add := func(id, label, detail string) {
		out = append(out, Check{ID: id + "-" + r.Target.ID, Label: label + " · " + r.Target.Label, Status: "info", Detail: detail})
	}
	if isolated > 0 {
		add("hop-filter", "Mezilehlé neodpovědi", fmt.Sprintf("%d případů neodpovědi mezilehlého hopu při plné odpovědi cíle ve stejném kole; možné omezení ICMP.", isolated))
	}
	if shared > 0 {
		add("hop-shared", "Společné neodpovědi", fmt.Sprintf("%d kol s částečnými neodpověďmi na trase i cíli. Sondy nejsou současné; nejde o důkaz místa závady.", shared))
	}
	if spikes > 0 {
		add("hop-rtt", "Společný nárůst RTT", fmt.Sprintf("%d sousedních kol se stejnou sadou IP a nárůstem RTT alespoň 20 ms u mezilehlého uzlu i cíle.", spikes))
	}
	return out
}
func probeSample(ctx context.Context, ts []Target, withTCP bool, phase string, probe echoFunc) Sample {
	s := Sample{Time: time.Now(), Values: map[string]Echo{}, TCP: map[string]bool{}, TCPDetail: map[string]TCPProbe{}, Phase: phase}
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 8)
	for _, x := range ts {
		x := x
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			r := timedEcho(probe, x.IP, 128, 1500, 32, false)
			if ctx.Err() != nil {
				return
			}
			mu.Lock()
			s.Values[x.ID] = r
			mu.Unlock()
		}()
		if withTCP && !strings.HasPrefix(x.ID, "gw") && !strings.HasPrefix(x.ID, "custom") {
			wg.Add(1)
			go func() {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
				case <-ctx.Done():
					return
				}
				defer func() { <-sem }()
				r := tcpProbe(ctx, x.IP)
				if r.Status == "cancelled" {
					return
				}
				mu.Lock()
				s.TCP[x.ID] = r.Status == "connected"
				s.TCPDetail[x.ID] = r
				mu.Unlock()
			}()
		}
	}
	wg.Wait()
	return s
}
func jitteredInterval(d time.Duration) time.Duration {
	return d + time.Duration(rand.Int63n(int64(d/5)+1)) - d/10
}

// Independent, low-rate ICMP observation around Ookla. Kept apart from ordinary monitoring.
func (a *App) measureObserved(ctx context.Context, set Settings, fresh bool) Speed {
	if ctx.Err() != nil {
		return a.measure(ctx, set)
	}
	a.phase("Kontrola podmínek speedtestu")
	for _, ck := range speedPreflight(ctx) {
		a.check(ck)
	}
	a.phase("Referenční odezva před speedtestem")
	a.mu.Lock()
	ts := append([]Target(nil), a.s.Targets...)
	a.mu.Unlock()
	if len(ts) == 0 || fresh {
		c := inspect(ctx)
		ts = targets(c, set)
		refs, cks := resolveReferences(ctx, set)
		ts = append(ts, refs...)
		for _, ck := range cks {
			a.check(ck)
		}
	}
	filtered := ts[:0]
	for _, t := range ts {
		if strings.HasPrefix(t.ID, "gw") || t.ID == "cf4" || t.ID == "gg4" || strings.HasPrefix(t.ID, "ref") {
			filtered = append(filtered, t)
		}
	}
	ts = filtered
	a.edit(func(s *State) { s.SpeedTargets = ts; s.SpeedSamples = nil })
	monitor, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	ready := make(chan struct{})
	var phaseMu sync.Mutex
	phase := "before"
	phaseAt := func() string {
		phaseMu.Lock()
		p := phase
		phaseMu.Unlock()
		a.mu.Lock()
		defer a.mu.Unlock()
		if p == "during" && a.s.SpeedProgress != nil {
			return a.s.SpeedProgress.Stage
		}
		return p
	}
	go func() {
		defer close(done)
		n := 0
		for monitor.Err() == nil {
			p := phaseAt()
			r := probeSample(monitor, ts, false, p, ping)
			if phaseAt() != p {
				r.Phase = "transition"
			}

			if len(r.Values) > 0 {
				a.edit(func(s *State) { s.SpeedSamples = append(s.SpeedSamples, r) })
			}
			n++
			if n == 3 {
				close(ready)
			}
			select {
			case <-monitor.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}()
	select {
	case <-ready:
	case <-ctx.Done():
	}
	phaseMu.Lock()
	phase = "during"
	phaseMu.Unlock()
	result := a.measure(ctx, set)
	phaseMu.Lock()
	phase = "after"
	phaseMu.Unlock()
	a.phase("Referenční odezva po speedtestu")
	if ctx.Err() == nil && result.Download.Error == "" && result.Upload.Error == "" {
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second):
		}
	}
	cancel()
	<-done
	return result
}

// Per-phase summaries of the independent reference pings (not Ookla's own latency).
func speedObservations(s State) []Check {
	var out []Check
	for _, t := range s.SpeedTargets {
		var parts []string
		var before *float64
		for _, ph := range []string{"before", "download", "upload", "after"} {
			var rows []Sample
			for _, r := range s.SpeedSamples {
				if r.Phase == ph {
					rows = append(rows, r)
				}
			}
			if len(rows) == 0 {
				continue
			}
			st := statsFor([]Target{t}, rows)[0]
			if st.Sent == 0 {
				continue
			}
			label := map[string]string{"before": "před", "download": "download", "upload": "upload", "after": "po"}[ph]
			part := fmt.Sprintf("%s: %d/%d odp.", label, st.Received, st.Sent)
			if st.P50 != nil {
				part += fmt.Sprintf(", medián %.0f ms", *st.P50)
				if ph == "before" && st.Received >= 3 {
					before = st.P50
				}
				if (ph == "download" || ph == "upload") && before != nil && st.Received >= 3 {
					part += fmt.Sprintf(" (změna %+.0f ms)", *st.P50-*before)
				}
			}
			parts = append(parts, part)
		}
		if len(parts) > 0 {
			out = append(out, Check{ID: "speed-observed-" + t.ID, Label: "Nezávislá odezva při Ookla · " + t.Label, Status: "info", Detail: strings.Join(parts, "; ") + ". Odlišné cíle a metodika než Ookla; nejde o určení místa závady."})
		}
	}
	return out
}

// RTT grouped by actual responder; nonresponses cannot be assigned to an unknown IP.
type ResponderRTT struct {
	IP            string
	Count         int
	Min, Avg, Max float64
}

func responderRTT(r DNSTrace, ttl int) []ResponderRTT {
	m := map[string]ResponderRTT{}
	for _, round := range r.History {
		for _, h := range round.Hops {
			if h.TTL != ttl {
				continue
			}
			for _, p := range h.Probes {
				if p.Invalid || p.From == "" || !(p.OK || p.Status == 11013 || p.Status == 11014) {
					continue
				}
				v := m[p.From]
				if v.Count == 0 {
					v.IP = p.From
					v.Min = p.MS
					v.Max = p.MS
				}
				v.Count++
				v.Min = math.Min(v.Min, p.MS)
				v.Max = math.Max(v.Max, p.MS)
				v.Avg += (p.MS - v.Avg) / float64(v.Count)
				m[p.From] = v
			}
		}
	}
	out := make([]ResponderRTT, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].IP < out[j].IP
		}
		return out[i].Count > out[j].Count
	})
	return out
}
