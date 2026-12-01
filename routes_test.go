package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestDNSTargets(t *testing.T) {
	c := Config{Routes: []Route{{Family: "IPv4", Index: 2}, {Family: "IPv6", Index: 3}}, DNS: []DNS{{Index: 2, Servers: []string{"192.168.1.1", "1.1.1.1", "fe80::2"}}, {Index: 3, Servers: []string{"fe80::1", "8.8.4.4"}}, {Index: 4, Servers: []string{"10.0.0.2"}}}}
	v := dnsTargets(c, Settings{})
	if len(v) != 3 || v[2].IP != "192.168.1.1" || !strings.Contains(v[0].Label, "nastavený") {
		t.Fatal(v)
	}
	v = dnsTargets(c, Settings{IPv6: true})
	if len(v) != 6 || v[5].IP != "fe80::1%3" {
		t.Fatal(v)
	}
}
func TestTraceThroughSilentHop(t *testing.T) {
	var hops []TraceHop
	st := traceOne(context.Background(), Target{IP: "1.1.1.1"}, func(_ string, ttl byte, _ uint32, _ int, _ bool) Echo {
		switch ttl {
		case 1:
			return Echo{From: "192.168.1.1", Status: 11013, MS: 1}
		case 2:
			return Echo{Error: "timeout"}
		default:
			return Echo{From: "1.1.1.1", OK: true, MS: 12}
		}
	}, func(h TraceHop) { hops = append(hops, h) })
	if st != "reached" || len(hops) != 3 || hops[0].Replies != 3 || hops[1].AvgMS != nil || !hops[2].Reached || *hops[2].AvgMS != 12 {
		t.Fatal(st, hops)
	}
	tr := DNSTrace{Target: Target{ID: "cf4", IP: "1.1.1.1"}, Status: st, Hops: hops}
	b, _ := json.Marshal(State{DNSTraces: []DNSTrace{tr}})
	z := report(b)
	r, e := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if e != nil || len(r.File) != 5 {
		t.Fatal(e)
	}
	if !strings.Contains(string(hopCSV([]DNSTrace{tr})), "192.168.1.1;1.00;11013") {
		t.Fatal("missing CSV data")
	}
}
func TestTraceCancelAndLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	probe := func(string, byte, uint32, int, bool) Echo { return Echo{Error: "timeout"} }
	st := traceOne(ctx, Target{}, probe, func(h TraceHop) { calls++; cancel() })
	if st != "cancelled" || calls != 1 {
		t.Fatal(st, calls)
	}
	calls = 0
	st = traceOne(context.Background(), Target{}, probe, func(h TraceHop) { calls++ })
	if st != "limit" || calls != 30 {
		t.Fatal(st, calls)
	}
}
func TestRemovedProvider(t *testing.T) {
	a := &App{}
	sp := a.measure(context.Background(), Settings{Provider: "cloudflare"})
	if sp.Download.Error == "" || sp.Upload.Error == "" {
		t.Fatal(sp)
	}
}
