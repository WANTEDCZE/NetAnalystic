package main

import (
	"testing"
	"time"
)

func TestHistoryView(t *testing.T) {
	r := DNSTrace{Target: Target{ID: "cf4", IP: "1.1.1.1"}, Round: 1}
	r.record(summarizeHop(1, r.Target.IP, []Echo{{From: "192.168.1.1", Status: 11013, MS: 2}, {Error: "timeout"}}))
	r.finish("reached", 1)
	r.Round = 2
	r.record(summarizeHop(1, r.Target.IP, []Echo{{Error: "timeout"}}))
	a := App{s: State{DNSTraces: []DNSTrace{r}, Targets: []Target{r.Target}, Samples: []Sample{{Time: time.Now(), Values: map[string]Echo{"cf4": {OK: true, MS: 0}}}, {Time: time.Now(), Values: map[string]Echo{"cf4": {Error: "timeout"}}}}}}
	h, ok := a.history("cf4", 1)
	if !ok || len(h.Points) != 2 || h.Points[0].Replies != 1 || *h.Points[0].RTT != 2 || h.Points[1].RTT != nil || h.Points[1].Round != 2 {
		t.Fatal(h)
	}
	a.s.DNSTraces[0].finish("reached", 1)
	h, _ = a.history("cf4", 1)
	if len(h.Points) != 2 {
		t.Fatal("duplicate round", h)
	}
	h, ok = a.history("cf4", 0)
	if !ok || len(h.Points) != 2 || h.Points[0].RTT == nil || *h.Points[0].RTT != 0 || h.Points[1].RTT != nil {
		t.Fatal(h)
	}
	if _, ok = a.history("bad", 0); ok {
		t.Fatal("unknown target")
	}
	if _, ok = a.history("cf4", 2); ok {
		t.Fatal("unknown hop")
	}
}
