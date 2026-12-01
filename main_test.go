package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStats(t *testing.T) {
	ts := []Target{{ID: "cf4"}}
	rows := []Sample{{Values: map[string]Echo{"cf4": {OK: true, MS: 10}}}, {Values: map[string]Echo{"cf4": {OK: true, MS: 20}}}, {Values: map[string]Echo{"cf4": {OK: false}}}, {Values: map[string]Echo{"cf4": {OK: true, MS: 80}}}}
	s := statsFor(ts, rows)[0]
	if s.Loss != 25 || s.Jitter != 10 || s.Min != 10 || s.Max != 80 || s.Received != 3 {
		t.Fatalf("bad stats %+v", s)
	}
}
func TestICMPNotOutage(t *testing.T) {
	s := State{Samples: []Sample{{Values: map[string]Echo{}, TCP: map[string]bool{"cf4": true}}}, Stats: []Stats{{ID: "cf4", Loss: 100}}}
	f := findings(s)
	if len(f) == 0 || f[0].Status != "ok" {
		t.Fatal(f)
	}
}
func TestSpeedOnlyFinding(t *testing.T) {
	s := State{Speed: &Speed{Download: SpeedPhase{Error: "failure"}}}
	if len(findings(s)) == 0 {
		t.Fatal("missing speed finding")
	}
}
func TestRoute(t *testing.T) {
	c := Config{Routes: []Route{{Family: "IPv6", Gateway: "fe80::1", Index: 3, Metric: 50}, {Family: "IPv6", Gateway: "fe80::2", Index: 9, Metric: 10}}}
	if g := gateway(routeFor(c, "IPv6")); g != "fe80::2%9" {
		t.Fatal(g)
	}
}
func TestReport(t *testing.T) {
	s := State{Started: time.Now(), Targets: []Target{{ID: "cf4", Label: "Cloudflare", IP: "1.1.1.1"}}, Samples: []Sample{{Time: time.Now(), Values: map[string]Echo{"cf4": {OK: true, MS: 4}}, TCP: map[string]bool{"cf4": true}}}}
	b, _ := json.Marshal(s)
	z := report(b)
	r, e := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if e != nil || len(r.File) != 3 {
		t.Fatal(e)
	}
	if !strings.Contains(string(csvReport(s)), "Cloudflare;1.1.1.1;true;4;true") {
		t.Fatal("bad csv")
	}
}
