package main

import (
	"fmt"
	"strings"
)

func statMS(v float64, valid bool) string {
	if !valid {
		return "—"
	}
	return fmt.Sprintf("%.1f", v)
}
func trendText(v []*float64) string {
	if len(v) == 0 {
		return "—"
	}
	peak := 1.0
	for _, n := range v {
		if n != nil && *n > peak {
			peak = *n
		}
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	var b strings.Builder
	for _, n := range v {
		if n == nil {
			b.WriteRune('·')
		} else {
			i := int(*n / peak * 7)
			if i < 0 {
				i = 0
			}
			if i > 7 {
				i = 7
			}
			b.WriteRune(blocks[i])
		}
	}
	return b.String()
}
func endpointRows(s State) [][]string {
	var rows [][]string
	for _, st := range s.Stats {
		label, ip := st.ID, ""
		for _, t := range s.Targets {
			if t.ID == st.ID {
				label, ip = t.Label, t.IP
				break
			}
		}
		var trend []*float64
		var sent, ok int
		for _, sample := range s.Samples {
			if r, has := sample.Values[st.ID]; has {
				if r.OK {
					v := r.MS
					trend = append(trend, &v)
				} else {
					trend = append(trend, nil)
				}
			}
			if v, has := sample.TCP[st.ID]; has {
				sent++
				if v {
					ok++
				}
			}
		}
		if len(trend) > 30 {
			trend = trend[len(trend)-30:]
		}
		tcp := "—"
		if sent > 0 {
			tcp = fmt.Sprintf("%d/%d", ok, sent)
		}
		rows = append(rows, []string{label, ip, fmt.Sprintf("%d/%d", st.Received, st.Sent), statMS(st.Loss, st.Sent > 0), statMS(st.Min, st.Received > 0), statMS(st.Avg, st.Received > 0), statMS(st.Max, st.Received > 0), statMS(st.Jitter, st.JitterPairs > 0), tcp, trendText(trend)})
	}
	return rows
}
func routeRows(s State) [][]string {
	var rows [][]string
	for _, r := range s.DNSTraces {
		if len(r.Hops) == 0 {
			rows = append(rows, []string{r.Target.Label + " / " + r.Target.IP, "—", pdfStatus(r.Status), "—", "—", "—", "—", "—", "—", "—", "—", "—", "—", "—", "—"})
			continue
		}
		for _, h := range r.Hops {
			var a HopAggregate
			for _, ag := range r.Aggregates {
				if ag.TTL == h.TTL {
					a = ag
					break
				}
			}
			ips := strings.Join(h.Addresses, " / ")
			if ips == "" {
				ips = "* * *"
			}
			loss := 0.0
			if a.Sent > 0 {
				loss = 100 * float64(a.Sent-a.Replies) / float64(a.Sent)
			}
			name := r.Target.Label + " / " + r.Target.IP
			probes := []string{}
			for _, p := range h.Probes {
				if p.From != "" && (p.OK || p.Status == 11013 || p.Status == 11014) {
					probes = append(probes, fmt.Sprintf("%.1f", p.MS))
				} else {
					probes = append(probes, "*")
				}
			}
			status := fmt.Sprintf("%s; %d kol", pdfStatus(r.Status), r.Completed)
			if r.LastStatus != "" {
				status += "; " + pdfStatus(r.LastStatus)
			}
			if h.Reached {
				ips += " (cíl)"
			}
			rows = append(rows, []string{name, fmt.Sprint(h.TTL), ips, fmt.Sprint(h.Round), msPDF(h.AvgMS), fmt.Sprintf("%d/%d", a.Replies, a.Sent), statMS(loss, a.Sent > 0), msPDF(a.MinMS), msPDF(a.AvgMS), msPDF(a.MaxMS), msPDF(a.JitterMS), trendText(a.Trend), strings.Join(probes, " / "), fmt.Sprint(a.Changes), status})
		}
	}
	return rows
}
