package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCommunityArchive(t *testing.T) {
	dir := t.TempDir()
	s := demoState()
	s.Started = s.Started.Add(123456789)
	if e := saveArchive(dir, s); e != nil {
		t.Fatal(e)
	}
	id := archiveName(s)
	a, e := readArchive(dir, id)
	if e != nil || !a.Demo || len(a.Samples) != 120 {
		t.Fatal(e)
	}
	rows, e := listArchives(dir)
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
	if e := saveArchive(dir, s); e != nil {
		t.Fatal(e)
	}
	if e := removeArchive(dir, "../outside"); e == nil {
		t.Fatal("unsafe path")
	}
	if e := removeArchive(dir, id); e != nil {
		t.Fatal(e)
	}
	if _, e := readArchive(dir, id); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	s.Running = true
	if e := saveArchive(dir, s); e == nil {
		t.Fatal("running saved")
	}
}
func TestPrivateSummary(t *testing.T) {
	s := demoState()
	s.Targets[0].Label = "secret-host"
	s.Config.Wifi = "secret-ssid"
	s.Speed = &Speed{ISP: "secret-isp", ResultURL: "https://secret", Download: SpeedPhase{Mbps: 123}, Upload: SpeedPhase{Mbps: 45}}
	b := privateSummary(s)
	for _, v := range []string{"secret", "192.0.2.1", "198.51.100.10", "2026-01-01"} {
		if strings.Contains(string(b), v) {
			t.Fatal(v)
		}
	}
	if !json.Valid(b) || !strings.Contains(string(b), `"demo": true`) {
		t.Fatal(string(b))
	}
}
func TestEvents(t *testing.T) {
	s := demoState()
	es := networkEvents(s)
	var miss, restore, high bool
	for _, e := range es {
		miss = miss || e.Title == "ICMP bez odpovědi"
		restore = restore || e.Title == "ICMP odpověď obnovena"
		high = high || e.Title == "Zvýšená odezva"
	}
	if !miss || !restore || !high {
		t.Fatal(es)
	}
	s.Samples = []Sample{{Time: time.Now(), Values: map[string]Echo{"cf4": {Invalid: true}}}}
	for _, e := range networkEvents(s) {
		if e.Title == "ICMP bez odpovědi" {
			t.Fatal(e)
		}
	}
}
func TestCommunityDemoPDF(t *testing.T) {
	s := demoState()
	b := pdfReport(s)
	if !strings.Contains(string(b), pdfHex("DEMO: syntetická data, nikoli skutečné měření.")) {
		t.Fatal("missing demo notice")
	}
	if p := os.Getenv("COMMUNITY_SAMPLE_PDF"); p != "" {
		if e := os.WriteFile(p, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
