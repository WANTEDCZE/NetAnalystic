package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Archives are saved manually or by explicit session opt-in; no telemetry.
const archiveLimit = 30
const archiveBytes = 32 << 20

var archiveMu sync.Mutex
var archiveID = regexp.MustCompile(`^[0-9]{8}T[0-9]{15}Z$`)

type ArchiveEntry struct {
	Recovered bool      `json:"recovered,omitempty"`
	AutoSaved bool      `json:"auto_saved,omitempty"`
	ID        string    `json:"id"`
	Started   time.Time `json:"started"`
	Ended     time.Time `json:"ended"`
	Count     int       `json:"count"`
	Demo      bool      `json:"demo"`
	Stats     []Stats   `json:"stats"`
	Targets   []Target  `json:"targets"`
}

func archiveDir() (string, error) {
	p, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(p, "NetAnalystic-Community", "sessions"), nil
}
func archiveName(s State) string {
	return strings.ReplaceAll(s.Started.UTC().Format("20060102T150405.000000000Z"), ".", "")
}
func archivePath(dir, id string) (string, error) {
	if !archiveID.MatchString(id) {
		return "", fmt.Errorf("Neplatná relace")
	}
	return filepath.Join(dir, id+".json"), nil
}
func readArchive(dir, id string) (State, error) {
	var s State
	p, e := archivePath(dir, id)
	if e != nil {
		return s, e
	}
	f, e := os.Open(p)
	if e != nil {
		return s, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, archiveBytes+1))
	if e != nil {
		return s, e
	}
	if len(b) > archiveBytes {
		return s, fmt.Errorf("Archiv překročil limit")
	}
	e = json.Unmarshal(b, &s)
	if e != nil {
		return s, e
	}
	if s.Started.IsZero() || s.Running || archiveName(s) != id {
		return s, fmt.Errorf("Neplatný obsah relace")
	}
	return s, nil
}
func listArchives(dir string) ([]ArchiveEntry, error) {
	out := []ArchiveEntry{}
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return out, nil
	}
	if e != nil {
		return nil, e
	}
	for _, f := range entries {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(f.Name(), ".json")
		if !archiveID.MatchString(id) {
			continue
		}
		s, e := readArchive(dir, id)
		if e != nil {
			return nil, fmt.Errorf("Relace %s: %w", id, e)
		}
		out = append(out, ArchiveEntry{Recovered: s.Recovered, AutoSaved: s.AutoSaved, ID: id, Started: s.Started, Ended: s.Ended, Count: s.SampleCount, Demo: s.Demo, Stats: s.Stats, Targets: s.Targets})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Started.After(out[j].Started) })
	return out, nil
}
func saveArchive(dir string, s State) error {
	archiveMu.Lock()
	defer archiveMu.Unlock()
	if s.Running || s.Started.IsZero() {
		return fmt.Errorf("Ukládat lze pouze ukončené měření")
	}
	id := archiveName(s)
	p, e := archivePath(dir, id)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	files, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	n := 0
	var total int64
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".json") && archiveID.MatchString(strings.TrimSuffix(f.Name(), ".json")) && f.Name() != id+".json" {
			n++
			if st, e := f.Info(); e == nil {
				total += st.Size()
			}
		}
	}
	if n >= archiveLimit {
		return fmt.Errorf("Archiv je plný (30 relací). Smažte nepotřebnou relaci.")
	}
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	if len(b) > archiveBytes || total+int64(len(b)) > 256<<20 {
		return fmt.Errorf("Překročen limit archivu (32 MiB/relace, 256 MiB celkem)")
	}
	f, e := os.CreateTemp(dir, ".pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), p)
}
func removeArchive(dir, id string) error {
	archiveMu.Lock()
	defer archiveMu.Unlock()
	p, e := archivePath(dir, id)
	if e != nil {
		return e
	}
	return os.Remove(p)
}

type NetworkEvent struct {
	TargetID string    `json:"target_id,omitempty"`
	At       time.Time `json:"at"`
	Title    string    `json:"title"`
	Detail   string    `json:"detail"`
	Status   string    `json:"status"`
}

// Events derive from retained samples; missing/invalid samples break continuity.
func networkEvents(s State) []NetworkEvent {
	out := []NetworkEvent{}
	add := func(at time.Time, title, detail, status string) {
		out = append(out, NetworkEvent{At: at, Title: title, Detail: detail, Status: status})
	}
	if s.Started.IsZero() {
		return out
	}
	add(s.Started, "Začátek relace", "", "info")
	for _, t := range s.Targets {
		missing := false
		high := false
		var baseline []float64
		var threshold float64
		addTarget := func(at time.Time, title, detail, status string) {
			out = append(out, NetworkEvent{At: at, Title: title, Detail: detail, Status: status, TargetID: t.ID})
		}
		for _, r := range s.Samples {
			p, ok := r.Values[t.ID]
			if !ok || p.Invalid {
				missing = false
				high = false
				continue
			}
			at := echoTime(p, r.Time)
			if !p.OK {
				if !missing {
					addTarget(at, "ICMP bez odpovědi", t.Label, "warn")
				}
				missing = true
				high = false
				continue
			}
			if missing {
				addTarget(at, "ICMP odpověď obnovena", t.Label, "ok")
				missing = false
			}
			if len(baseline) < 10 {
				baseline = append(baseline, p.MS)
				if len(baseline) == 10 {
					sort.Float64s(baseline)
					median := (baseline[4] + baseline[5]) / 2
					threshold = math.Max(median*3, median+30)
				}
				continue
			}
			if p.MS >= threshold && !high {
				addTarget(at, "Zvýšená odezva", fmt.Sprintf("%s: %.0f ms (orientační hranice %.0f ms)", t.Label, p.MS, threshold), "warn")
			}
			if p.MS < threshold && high {
				addTarget(at, "Odezva pod hranicí", t.Label, "ok")
			}
			high = p.MS >= threshold
		}
	}
	for _, tr := range s.DNSTraces {
		if tr.LastChange != nil {
			add(*tr.LastChange, "Poslední změna odpovídající IP", fmt.Sprintf("%s: %d změn v relaci", tr.Target.Label, tr.Changes), "info")
		}
	}
	if s.Speed != nil {
		add(s.Speed.At, "Speedtest", "Výsledek nebo chyba měření", "info")
	}
	if !s.Ended.IsZero() {
		add(s.Ended, choose(s.Recovered, "Čas uloženého checkpointu", "Konec relace"), "", "info")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if len(out) > 200 {
		out = out[:200]
	}
	return out
}

// Deliberate allowlist: never copy raw labels, addresses, errors, IDs or timestamps.
// This reduces disclosure, not a guarantee of anonymity.
func privateSummary(s State) []byte {
	type metric struct {
		Target   int      `json:"target"`
		Sent     int      `json:"sent"`
		Received int      `json:"received"`
		Loss     float64  `json:"icmp_nonresponse_pct"`
		Min      *float64 `json:"min_ms"`
		Avg      *float64 `json:"avg_ms"`
		Max      *float64 `json:"max_ms"`
		P95      *float64 `json:"p95_ms"`
		Jitter   *float64 `json:"jitter_ms"`
	}
	rows := []metric{}
	for i, v := range s.Stats {
		m := metric{Target: i + 1, Sent: v.Sent, Received: v.Received, Loss: v.Loss, P95: v.P95}
		if v.Received > 0 {
			m.Min = &v.Min
			m.Avg = &v.Avg
			m.Max = &v.Max
		}
		if v.JitterPairs > 0 {
			m.Jitter = &v.Jitter
		}
		rows = append(rows, m)
	}
	out := struct {
		Version  string   `json:"version"`
		Demo     bool     `json:"demo"`
		Samples  int      `json:"samples"`
		Metrics  []metric `json:"metrics"`
		Download *float64 `json:"download_mbps,omitempty"`
		Upload   *float64 `json:"upload_mbps,omitempty"`
	}{version, s.Demo, len(s.Samples), rows, nil, nil}
	if s.Speed != nil && s.Speed.Download.Error == "" && s.Speed.Upload.Error == "" {
		out.Download = &s.Speed.Download.Mbps
		out.Upload = &s.Speed.Upload.Mbps
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	return b
}

func demoState() State {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	ts := []Target{{"gw4", "Ukázková brána", "192.0.2.1"}, {"cf4", "Ukázkový veřejný cíl", "198.51.100.10"}}
	s := State{Version: version, Demo: true, Started: now, Ended: now.Add(119 * time.Second), Phase: "DEMO – syntetická data, nikoli měření", Settings: Settings{Interval: 1, Trace: true}, Targets: ts, Routes: map[string]string{}}
	for i := 0; i < 120; i++ {
		v := float64(8 + i%5)
		if i >= 45 && i < 60 {
			v += 60
		}
		s.Samples = append(s.Samples, Sample{Time: now.Add(time.Duration(i) * time.Second), Values: map[string]Echo{"gw4": {OK: true, MS: 1}, "cf4": {OK: i != 50 && i != 51, MS: v}}})
	}
	s.SampleCount = len(s.Samples)
	s.Stats = statsFor(ts, s.Samples)
	s.Findings = []Check{{ID: "demo", Label: "Ukázkový výpadek", Status: "warn", Detail: "Syntetická data: brána stabilní, veřejný cíl má výkyv RTT a dvě neodpovědi. Žádné skutečné měření."}}
	tr := DNSTrace{Target: ts[1], Status: "reached", LastStatus: "reached"}
	for i := 0; i < 12; i++ {
		tr.Round = i + 1
		r := TraceRound{Round: i + 1, At: now.Add(time.Duration(i*10) * time.Second), Status: "reached"}
		for j := 1; j <= 4; j++ {
			ip := fmt.Sprintf("192.0.2.%d", j)
			if j == 4 {
				ip = ts[1].IP
			}
			ms := float64(j * 2)
			if i >= 4 && i < 6 && j >= 2 {
				ms += 60
			}
			h := TraceHop{TTL: j, Round: i + 1, At: r.At, Addresses: []string{ip}, Replies: 3, AvgMS: &ms, Reached: j == 4}
			for k := 0; k < 3; k++ {
				h.Probes = append(h.Probes, Echo{OK: j == 4, From: ip, MS: ms, Status: 11013})
			}
			tr.record(h)
			r.Hops = append(r.Hops, h)
		}
		tr.History = append(tr.History, r)
		tr.Completed++
	}
	tr.Hops = tr.History[len(tr.History)-1].Hops
	s.DNSTraces = []DNSTrace{tr}
	return s
}
