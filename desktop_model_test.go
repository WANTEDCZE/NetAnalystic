package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJitterRoundAndDesktopRows(t *testing.T) {
	r := DNSTrace{Target: Target{ID: "cf4", Label: "DNS", IP: "1.1.1.1"}}
	for i, v := range []float64{10, 20, 0, 50, 80, 40, 44} {
		r.Round = i + 1
		ip := "10.0.0.1"
		if i >= 5 {
			ip = "10.0.0.2"
		}
		p := Echo{From: ip, Status: 11013, MS: v}
		if v == 0 {
			p = Echo{Error: "timeout"}
		}
		r.record(summarizeHop(1, r.Target.IP, []Echo{p, p, p}))
	}
	a := r.Aggregates[0]
	// Pairs: 10->20, 50->80, 40->44. Timeout and changed IP interrupt sequence.
	if a.JitterPairs != 3 || a.JitterMS == nil || *a.JitterMS != 44.0/3 || *a.MinMS != 10 || *a.MaxMS != 80 {
		t.Fatalf("unexpected aggregate: %+v", a)
	}
	rows := routeRows(State{DNSTraces: []DNSTrace{r}})
	if len(rows) != 1 || len(rows[0]) != 15 || rows[0][7] != "10.0" || rows[0][9] != "80.0" || rows[0][10] != "14.7" {
		t.Fatal(rows)
	}
	pending := routeRows(State{DNSTraces: []DNSTrace{{Target: r.Target, Status: "queued"}}})
	if len(pending[0]) != len(rows[0]) {
		t.Fatal(pending)
	}
	raw, _ := json.Marshal(a)
	if !strings.Contains(string(raw), `"jitter_ms":`) {
		t.Fatal(string(raw))
	}
	if !strings.Contains(traceText(r), "14.7") {
		t.Fatal("no jitter in text export")
	}
}
func TestEndpointJitterAvailability(t *testing.T) {
	ts := []Target{{ID: "cf4"}}
	samples := []Sample{{Values: map[string]Echo{"cf4": {OK: true, MS: 10}}}, {Values: map[string]Echo{"cf4": {OK: false}}}, {Values: map[string]Echo{"cf4": {OK: true, MS: 30}}}}
	st := statsFor(ts, samples)[0]
	if st.JitterPairs != 0 {
		t.Fatal(st)
	}
	row := endpointRows(State{Targets: ts, Stats: []Stats{st}, Samples: samples})[0]
	if row[4] != "10.0" || row[5] != "20.0" || row[6] != "30.0" || row[7] != "—" {
		t.Fatal(row)
	}
	samples = append(samples, Sample{Values: map[string]Echo{"cf4": {OK: true, MS: 30}}})
	st = statsFor(ts, samples)[0]
	if st.JitterPairs != 1 || st.Jitter != 0 {
		t.Fatal(st)
	}
	row = endpointRows(State{Targets: ts, Stats: []Stats{st}, Samples: samples})[0]
	if row[7] != "0.0" {
		t.Fatal(row)
	}
}
