package main

import (
	"context"
	"math"
	"net"
	"strings"
	"testing"
	"time"
)

func TestPrecisionStatistics(t *testing.T) {
	now := time.Now()
	ts := []Target{{ID: "cf4"}}
	var rows []Sample
	for i := 1; i <= 100; i++ {
		rows = append(rows, Sample{Time: now.Add(time.Duration(i) * time.Second), Values: map[string]Echo{"cf4": {OK: true, MS: float64(i)}}})
	}
	rows = append(rows, Sample{Values: map[string]Echo{"cf4": {Invalid: true, Error: "local"}}}, Sample{Time: now.Add(101 * time.Second), Values: map[string]Echo{"cf4": {}}}, Sample{Time: now.Add(102 * time.Second), Values: map[string]Echo{"cf4": {}}}, Sample{Time: now.Add(103 * time.Second), Values: map[string]Echo{"cf4": {OK: true, MS: 5}}})
	st := statsFor(ts, rows)[0]
	if st.Sent != 103 || st.Received != 101 || st.InvalidCount != 1 || st.LongestStreak != 2 || st.LongestSpan != 1 || st.NonresponseEvents != 1 || st.JitterPairs != 99 || *st.P50 != 50 || *st.P95 != 95 || *st.P99 != 99 || math.Abs(st.Loss-200./103) > 1e-8 {
		t.Fatalf("unexpected: %+v P50 %v P95 %v P99 %v", st, *st.P50, *st.P95, *st.P99)
	}
}
func TestPrecisionMissingNotOutage(t *testing.T) {
	s := State{Samples: []Sample{{Values: map[string]Echo{"cf4": {Invalid: true}}, TCP: map[string]bool{"cf4": false}}}}
	f := findings(s)
	if len(f) == 0 || f[0].Status != "info" {
		t.Fatal(f)
	}
	s.Samples = []Sample{{Values: map[string]Echo{"cf4": {}, "gg4": {}}, TCP: map[string]bool{"cf4": false, "gg4": false}}}
	if findings(s)[0].Status != "warn" {
		t.Fatal(findings(s))
	}
	s.Samples[0].TCPDetail = map[string]TCPProbe{"cf4": {Status: "refused"}}
	if findings(s)[0].Status != "ok" {
		t.Fatal(findings(s))
	}
}
func TestPrecisionRouteEvidence(t *testing.T) {
	dest := "1.1.1.1"
	node := "192.168.1.1"
	r := DNSTrace{Target: Target{ID: "cf4", IP: dest}}
	h1 := summarizeHop(1, dest, []Echo{{From: node, Status: 11013, MS: 5}, {Error: "timeout"}, {Invalid: true}})
	h2 := summarizeHop(2, dest, []Echo{{From: dest, OK: true, MS: 10}})
	if validProbeCount(h1) != 2 || h1.Replies != 1 {
		t.Fatal(h1)
	}
	r.History = []TraceRound{{Round: 1, Status: "reached", Hops: []TraceHop{h1, h2}}}
	f := routeEvidence(r)
	if len(f) != 1 || !strings.HasPrefix(f[0].ID, "hop-filter") {
		t.Fatal(f)
	}
	r.History = append(r.History, TraceRound{Round: 2, Status: "reached", Hops: []TraceHop{summarizeHop(1, dest, []Echo{{From: node, Status: 11013, MS: 40}}), summarizeHop(2, dest, []Echo{{From: dest, OK: true, MS: 60}})}})
	f = routeEvidence(r)
	if len(f) != 2 || !strings.HasPrefix(f[1].ID, "hop-rtt") {
		t.Fatal(f)
	}
	r.History = append(r.History, TraceRound{Round: 3, Status: "reached", Hops: []TraceHop{summarizeHop(1, dest, []Echo{{From: "10.0.0.1", Status: 11013, MS: 80}}), summarizeHop(2, dest, []Echo{{From: dest, OK: true, MS: 110}})}})
	v := responderRTT(r, 1)
	if len(v) != 2 || v[0].Count != 2 || v[0].Avg != 22.5 {
		t.Fatal(v)
	}
}
func TestPrecisionProbeTimingAndCancel(t *testing.T) {
	ts := []Target{{ID: "cf4", IP: "1.1.1.1"}}
	start := time.Now()
	s := probeSample(context.Background(), ts, false, "monitor", func(ip string, _ byte, _ uint32, _ int, _ bool) Echo { return Echo{OK: true, From: ip, MS: 3} })
	if s.Values["cf4"].At == nil || s.Values["cf4"].At.Before(start) {
		t.Fatal(s)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s = probeSample(ctx, ts, false, "monitor", func(string, byte, uint32, int, bool) Echo { t.Error("cancelled probe"); return Echo{} })
	if len(s.Values) != 0 {
		t.Fatal(s)
	}
}
func TestPrecisionSpeedPhases(t *testing.T) {
	s := State{SpeedTargets: []Target{{ID: "cf4", Label: "test"}}}
	for _, ph := range []string{"before", "download", "upload", "after", "transition"} {
		for i := 0; i < 3; i++ {
			ms := 10.
			if ph == "upload" {
				ms = 60
			}
			if ph == "transition" {
				ms = 999
			}
			s.SpeedSamples = append(s.SpeedSamples, Sample{Phase: ph, Values: map[string]Echo{"cf4": {OK: true, MS: ms}}})
		}
	}
	f := speedObservations(s)
	if len(f) != 1 || !strings.Contains(f[0].Detail, "změna +50 ms") || strings.Contains(f[0].Detail, "999") {
		t.Fatal(f)
	}
}
func TestPrecisionReferences(t *testing.T) {
	s := Settings{Reference: []string{"192.0.2.1", "192.0.2.2"}}
	if validateReferences(s) != nil {
		t.Fatal(s)
	}
	ts, _ := resolveReferences(context.Background(), s)
	if len(ts) != 2 || !strings.HasPrefix(ts[0].ID, "ref") {
		t.Fatal(ts)
	}
	s.Reference = []string{"::1"}
	if validateReferences(s) == nil {
		t.Fatal("IPv6 must be enabled")
	}
}

// Local TCP port check: prove the system dialer observes successful connection establishment.
func TestPrecisionTCP(t *testing.T) {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Skip(e)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	p := tcpProbeAddress(ctx, ln.Addr().String())
	if p.Status != "connected" || p.MS < 0 || p.At.IsZero() {
		t.Fatal(p)
	}
}
