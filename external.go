package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The operator-supplied, unmodified x64 CLI and accompanying notices are embedded.
//
//go:embed assets/speedtest.exe assets/speedtest.md
var ooklaAssets embed.FS

func extractOokla() (string, func(), error) {
	dir, err := os.MkdirTemp("", "NetAnalystic-Ookla-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	for _, name := range []string{"speedtest.exe", "speedtest.md"} {
		data, err := ooklaAssets.ReadFile("assets/" + name)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), data, 0600)
		}
		if err != nil {
			cleanup()
			return "", nil, err
		}
	}
	return filepath.Join(dir, "speedtest.exe"), cleanup, nil
}

// First-run terms may precede the final machine-readable output.
func parseOoklaOutput(b []byte) (Speed, error) {
	if sp, err := parseOokla(b); err == nil {
		return sp, nil
	}
	lines := bytes.Split(b, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if sp, err := parseOokla(bytes.TrimSpace(lines[i])); err == nil {
			return sp, nil
		}
	}
	return Speed{}, fmt.Errorf("Ookla nevrátil platný výsledek JSON")
}

type ooklaJSON struct {
	Type string `json:"type"`
	Ping struct {
		Latency *float64 `json:"latency"`
		Jitter  *float64 `json:"jitter"`
	} `json:"ping"`
	Download struct {
		Bandwidth int64 `json:"bandwidth"`
		Bytes     int64 `json:"bytes"`
		Elapsed   int64 `json:"elapsed"`
		Latency   struct {
			IQM *float64 `json:"iqm"`
		} `json:"latency"`
	} `json:"download"`
	Upload struct {
		Bandwidth int64 `json:"bandwidth"`
		Bytes     int64 `json:"bytes"`
		Elapsed   int64 `json:"elapsed"`
		Latency   struct {
			IQM *float64 `json:"iqm"`
		} `json:"latency"`
	} `json:"upload"`
	Server struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Location string `json:"location"`
		Country  string `json:"country"`
	} `json:"server"`
	ISP        string   `json:"isp"`
	PacketLoss *float64 `json:"packetLoss"`
	Result     struct {
		URL string `json:"url"`
	} `json:"result"`
}

func parseOokla(b []byte) (Speed, error) {
	var r ooklaJSON
	if err := json.Unmarshal(b, &r); err != nil {
		return Speed{}, err
	}
	if r.Type != "result" || r.Download.Bandwidth <= 0 || r.Upload.Bandwidth <= 0 || r.Ping.Latency == nil || *r.Ping.Latency < 0 {
		return Speed{}, fmt.Errorf("neúplný výsledek Ookla")
	}
	return Speed{Provider: "ookla-cli", Source: "Automatické měření – Ookla CLI", At: time.Now(), Server: strings.Trim(strings.Join([]string{r.Server.Name, r.Server.Location, r.Server.Country}, ", "), ", "), ServerID: r.Server.ID, ISP: r.ISP, ResultURL: r.Result.URL, IdleMS: r.Ping.Latency, JitterMS: r.Ping.Jitter, PacketLoss: r.PacketLoss, Download: SpeedPhase{Mbps: float64(r.Download.Bandwidth) * 8 / 1e6, Bytes: r.Download.Bytes, Seconds: float64(r.Download.Elapsed) / 1000, LoadedMS: r.Download.Latency.IQM}, Upload: SpeedPhase{Mbps: float64(r.Upload.Bandwidth) * 8 / 1e6, Bytes: r.Upload.Bytes, Seconds: float64(r.Upload.Elapsed) / 1000, LoadedMS: r.Upload.Latency.IQM}}, nil
}
func (a *App) measure(ctx context.Context, s Settings) (final Speed) {
	progress := SpeedProgress{Stage: "server"}
	initial := progress
	a.edit(func(s *State) { s.SpeedProgress = &initial })
	defer func() { a.edit(func(s *State) { s.SpeedProgress = nil; s.Speed = &final }) }()
	if s.Provider != "" && s.Provider != "ookla-cli" {
		msg := "Nepodporovaná měřicí služba"
		return Speed{Provider: s.Provider, At: time.Now(), Download: SpeedPhase{Error: msg}, Upload: SpeedPhase{Error: msg}}
	}
	sp := Speed{Provider: "ookla-cli", Source: "Automatické měření – Ookla CLI", At: time.Now()}
	fail := func(e error) Speed { sp.Download.Error = e.Error(); sp.Upload.Error = e.Error(); return sp }
	if !s.OoklaConsent {
		return fail(fmt.Errorf("Spusťte měření po seznámení s podmínkami Ookla"))
	}
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return fail(fmt.Errorf("Zabudovaný Ookla CLI vyžaduje Windows x64"))
	}
	p, cleanup, e := extractOokla()
	if e != nil {
		return fail(e)
	}
	defer cleanup()
	a.phase("Ookla · automatický výběr serveru a měření")
	tc, cancel := context.WithTimeout(ctx, 150*time.Second)
	defer cancel()
	// Only invoked after the UI discloses terms and the user explicitly starts the test.
	cmd := hidden(tc, p, "--accept-license", "--accept-gdpr", "--format=jsonl", "--progress=yes", "--progress-update-interval=500")
	cmd.Dir = filepath.Dir(p)
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		return fail(e)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if e = cmd.Start(); e != nil {
		return fail(e)
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var result Speed
	found := false
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if r, err := parseOokla(line); err == nil {
			result = r
			found = true
			continue
		}
		if next, ok := updateSpeedProgress(progress, line); ok {
			progress = next
			copy := next
			a.edit(func(s *State) { s.SpeedProgress = &copy })
		}
	}
	scanErr := scanner.Err()
	if scanErr != nil {
		cancel()
	}
	e = cmd.Wait()
	if tc.Err() != nil {
		return fail(tc.Err())
	}
	if scanErr != nil {
		return fail(scanErr)
	}
	if e != nil {
		detail := strings.TrimSpace(stderr.String())
		if len(detail) > 500 {
			detail = detail[:500]
		}
		return fail(fmt.Errorf("Ookla CLI skončil chybou: %v. %s", e, detail))
	}
	if !found {
		return fail(fmt.Errorf("Ookla nevrátil platný výsledek JSON"))
	}
	return result
}
