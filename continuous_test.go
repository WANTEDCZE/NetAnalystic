package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestContinuousRounds(t *testing.T) {
	a := &App{}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		a.traceDNS(ctx, []Target{{ID: "cf4", IP: "1.1.1.1"}}, 2*time.Millisecond, func(ip string, ttl byte, _ uint32, _ int, _ bool) Echo {
			if ttl == 1 {
				return Echo{From: "192.168.1.1", Status: 11013, MS: 1}
			}
			return Echo{From: ip, OK: true, MS: 10}
		})
		close(done)
	}()
	deadline := time.After(800 * time.Millisecond)
	for {
		var s State
		_ = json.Unmarshal(a.snapshot(), &s)
		if len(s.DNSTraces) > 0 && s.DNSTraces[0].Completed >= 3 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("no repeated routes")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	<-done
	var s State
	_ = json.Unmarshal(a.snapshot(), &s)
	r := s.DNSTraces[0]
	if r.Completed < 3 || r.Status != "stopped" || r.Aggregates[0].Sent < 9 || *r.Aggregates[1].AvgMS != 10 || len(r.History) < 3 {
		t.Fatal(r)
	}
	if !strings.Contains(string(hopCSV(s.DNSTraces)), "round;time;ttl") {
		t.Fatal("CSV missing timestamps")
	}
	var live State
	_ = json.Unmarshal(a.liveSnapshot(), &live)
	if len(live.DNSTraces[0].History) != 0 {
		t.Fatal("raw history leaked into live response")
	}
}
func TestHopAggregateAndRetention(t *testing.T) {
	r := DNSTrace{Target: Target{IP: "1.1.1.1"}}
	for i := 1; i <= historyLimit+10; i++ {
		r.Round = i
		addr := "192.168.1.1"
		if i > 1 {
			addr = "192.168.1.2"
		}
		r.record(summarizeHop(1, r.Target.IP, []Echo{{From: addr, Status: 11013, MS: 2}, {Error: "timeout"}, {From: addr, Status: 11013, MS: 4}}))
		r.finish("limit", 1)
	}
	a := r.Aggregates[0]
	if r.Changes != 1 || a.Changes != 1 || a.Sent != (historyLimit+10)*3 || a.Replies != (historyLimit+10)*2 || *a.AvgMS != 3 || *a.MinMS != 2 || *a.MaxMS != 4 || len(a.Trend) != trendLimit || len(r.History) != historyLimit || r.History[0].Round != 11 {
		t.Fatal(r.Changes, a, len(r.History))
	}
	if r.History[0].Hops[0].Round != 11 {
		t.Fatal("history aliased")
	}
}
func TestCustom(t *testing.T) {
	for _, x := range []string{"seznam.cz", "192.168.1.1", "2001:4860:4860::8888", "fe80::1%12"} {
		if !validCustom(x) {
			t.Fatal(x)
		}
	}
	for _, x := range []string{"https://seznam.cz", "a b", "127.0.0.1:123", "0.0.0.0", "ff02::1", "1.1.1.1%2", "x;whoami"} {
		if validCustom(x) {
			t.Fatal(x)
		}
	}
	if validateCustom(Settings{Custom: []string{"::1"}}) == nil {
		t.Fatal("IPv6 must be enabled")
	}
	s := Settings{Custom: []string{"192.168.1.2", "192.168.1.2", "::1"}, IPv6: true}
	if err := validateCustom(s); err != nil {
		t.Fatal(err)
	}
	ts, ck := resolveCustom(context.Background(), s)
	if len(ts) != 2 || len(ck) != 3 {
		t.Fatal(ts, ck)
	}
}
func TestPDFReport(t *testing.T) {
	now := time.Now()
	r := DNSTrace{Target: Target{"cf4", "Cloudflare DNS IPv4", "1.1.1.1"}, Round: 1}
	r.record(summarizeHop(1, "1.1.1.1", []Echo{{From: "192.168.1.1", Status: 11013, MS: 1}, {From: "192.168.1.1", Status: 11013, MS: 2}, {Error: "timeout"}}))
	r.record(summarizeHop(2, "1.1.1.1", []Echo{{From: "1.1.1.1", OK: true, MS: 12}, {From: "1.1.1.1", OK: true, MS: 13}, {From: "1.1.1.1", OK: true, MS: 12}}))
	r.finish("reached", 2)
	r.Round = 2
	r.record(summarizeHop(1, "1.1.1.1", []Echo{{From: "192.168.1.1", Status: 11013, MS: 3}, {From: "192.168.1.1", Status: 11013, MS: 4}, {From: "192.168.1.1", Status: 11013, MS: 5}}))
	r.record(summarizeHop(2, "1.1.1.1", []Echo{{From: "1.1.1.1", OK: true, MS: 18}, {From: "1.1.1.1", OK: true, MS: 19}, {From: "1.1.1.1", OK: true, MS: 20}}))
	r.finish("reached", 2)
	s := State{Started: now.Add(-time.Minute), Ended: now, Phase: "Zastaveno — ukázková data", Settings: Settings{Interval: 2}, SampleCount: 1, Targets: []Target{{ID: "cf4", Label: "Cloudflare DNS IPv4", IP: "1.1.1.1"}}, Samples: []Sample{{Time: now, Values: map[string]Echo{"cf4": {OK: true, MS: 12}}}}, Stats: []Stats{{ID: "cf4", Sent: 1, Received: 1, Min: 12, Avg: 12, Max: 12}}, DNSTraces: []DNSTrace{r}, Findings: []Check{{Status: "info", Label: "Příliš vysoká odezva", Detail: "Příčina může být místní síť. Čísla jsou pouze ilustrační."}}, Config: Config{Wifi: "Připojeno k síti, síla signálu 90 %"}}
	b := pdfReport(s)
	if !strings.HasPrefix(string(b), "%PDF-1.4") || !strings.Contains(string(b), "startxref") {
		t.Fatal("invalid PDF header/trailer")
	}
	if path := os.Getenv("NETTRACE_TEST_PDF"); path != "" {
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
