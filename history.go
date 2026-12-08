package main

import "time"

// A narrow, on-demand snapshot. Live polling never transfers raw route history.
type HistoryPoint struct {
	Time      time.Time `json:"time"`
	Round     int       `json:"round"`
	RTT       *float64  `json:"rtt"`
	Sent      int       `json:"sent"`
	Replies   int       `json:"replies"`
	Addresses []string  `json:"addresses,omitempty"`
	Probes    []Echo    `json:"probes,omitempty"`
}
type HistoryView struct {
	Started time.Time      `json:"started"`
	Running bool           `json:"running"`
	Target  Target         `json:"target"`
	TTL     int            `json:"ttl"`
	Limit   int            `json:"limit"`
	Points  []HistoryPoint `json:"points"`
}

func (a *App) history(id string, ttl int) (HistoryView, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v := HistoryView{Started: a.s.Started, Running: a.s.Running, TTL: ttl, Points: []HistoryPoint{}}
	if ttl == 0 {
		v.Limit = maxSamples
		found := false
		for _, t := range a.s.Targets {
			if t.ID == id {
				v.Target = t
				found = true
				break
			}
		}
		if !found {
			return v, false
		}
		for _, s := range a.s.Samples {
			if p, ok := s.Values[id]; ok {
				pt := HistoryPoint{Time: echoTime(p, s.Time), Sent: 1, Probes: []Echo{p}}
				if p.Invalid {
					pt.Sent = 0
				}
				if p.OK {
					ms := p.MS
					pt.RTT = &ms
					pt.Replies = 1
				}
				if p.From != "" {
					pt.Addresses = []string{p.From}
				}
				v.Points = append(v.Points, pt)
			}
		}
		return v, true
	}
	v.Limit = historyLimit
	for _, r := range a.s.DNSTraces {
		if r.Target.ID == id {
			v.Target = r.Target
			if ttl > len(r.Aggregates) {
				return v, false
			}
			last := 0
			add := func(h TraceHop) {
				v.Points = append(v.Points, HistoryPoint{Time: h.At, Round: h.Round, RTT: h.AvgMS, Sent: validProbeCount(h), Replies: h.Replies, Addresses: append([]string(nil), h.Addresses...), Probes: append([]Echo(nil), h.Probes...)})
			}
			for _, round := range r.History {
				last = round.Round
				for _, h := range round.Hops {
					if h.TTL == ttl {
						add(h)
						break
					}
				}
			}
			for _, h := range r.Hops {
				if h.TTL == ttl && h.Round > last {
					add(h)
					break
				}
			}
			return v, true
		}
	}
	return v, false
}
