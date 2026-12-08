package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestVisualHistoryReport(t *testing.T) {
	now := time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC)
	target := Target{"cf4", "Cloudflare DNS IPv4", "1.1.1.1"}
	gw := Target{"gw4", "Místní brána", "192.168.1.1"}
	s := State{Version: version, Started: now, Ended: now.Add(4 * time.Minute), Phase: "Ukončeno - ilustrační data", Settings: Settings{Interval: 2}, Targets: []Target{gw, target}, Findings: []Check{{ID: "reach4", Label: "Ukázka zvýšené odezvy", Status: "info", Detail: "Příklad syntetických dat. Nejde o skutečné měření zákazníka."}}}
	tr := DNSTrace{Target: target, Status: "stopped", LastStatus: "reached", Round: 24, Completed: 24}
	for i := 0; i < 120; i++ {
		v := float64(8 + i%6)
		if i >= 45 && i <= 62 {
			v += 60
		}
		vals := map[string]Echo{"gw4": {OK: true, MS: 1 + float64(i%3)/10}, "cf4": {OK: i != 53 && i != 54, MS: v}}
		if i == 70 {
			delete(vals, "cf4")
		}
		s.Samples = append(s.Samples, Sample{Time: now.Add(time.Duration(i*2) * time.Second), Values: vals})
	}
	s.SampleCount = len(s.Samples)
	s.Stats = statsFor(s.Targets, s.Samples)
	for i := 0; i < 24; i++ {
		r := TraceRound{Round: i + 1, At: now.Add(time.Duration(i*10) * time.Second), Status: "reached"}
		for j := 1; j <= 6; j++ {
			v := float64(j * 2)
			if i >= 9 && i <= 12 && j >= 3 {
				v += 60
			}
			ip := fmt.Sprintf("10.0.0.%d", j)
			if j == 1 {
				ip = gw.IP
			}
			if j == 6 {
				ip = target.IP
			}
			h := TraceHop{TTL: j, Round: i + 1, At: r.At, Replies: 3, AvgMS: &v, Reached: j == 6, Addresses: []string{ip}}
			if i == 10 && j >= 3 {
				h.Replies = 0
				h.AvgMS = nil
				h.Reached = false
				r.Status = "limit"
			}
			if i == 8 && j == 2 {
				h.Replies = 2
			}
			for k := 0; k < 3; k++ {
				if k < h.Replies {
					h.Probes = append(h.Probes, Echo{From: ip, MS: v, OK: j == 6, Status: 11013})
				} else {
					h.Probes = append(h.Probes, Echo{Error: "timeout"})
				}
			}
			if h.Replies == 0 {
				h.Addresses = nil
			}
			tr.Round = i + 1
			tr.record(h)
			r.Hops = append(r.Hops, h)
		}
		tr.History = append(tr.History, r)
	}
	tr.Hops = tr.History[len(tr.History)-1].Hops
	s.DNSTraces = []DNSTrace{tr}
	s.SpeedTargets = []Target{gw, target}
	s.Ended = now.Add(6 * time.Minute)
	idle, jitter, dl, ul := 10., 2., 36., 91.
	s.Speed = &Speed{Provider: "ookla-cli", Server: "Ukázkový server – syntetická data", At: now.Add(5 * time.Minute), IdleMS: &idle, JitterMS: &jitter, Download: SpeedPhase{Mbps: 480, LoadedMS: &dl}, Upload: SpeedPhase{Mbps: 240, LoadedMS: &ul}}
	for i := 0; i < 30; i++ {
		ph := "before"
		if i >= 5 && i < 15 {
			ph = "download"
		}
		if i >= 15 && i < 25 {
			ph = "upload"
		}
		if i >= 25 {
			ph = "after"
		}
		v := 10.
		if ph == "download" {
			v = 35
		}
		if ph == "upload" {
			v = 90
		}
		s.SpeedSamples = append(s.SpeedSamples, Sample{Time: now.Add(time.Duration(i)*time.Second + 5*time.Minute), Phase: ph, Values: map[string]Echo{"gw4": {OK: true, MS: 1}, "cf4": {OK: true, MS: v + float64(i%3)}}})
	}
	b := pdfReport(s)
	for _, v := range []string{"startxref", pdfHex("Časová historie měření"), "0.78 0.20 0.20", pdfHex("Mapa hopů: 1.1.1.1 | posledních až 60 dokončených kol")} {
		if !strings.Contains(string(b), v) {
			t.Fatalf("missing %s", v)
		}
	}
	if p := os.Getenv("NETANALYSTIC_VISUAL_PDF"); p != "" {
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
