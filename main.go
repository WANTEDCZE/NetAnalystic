package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var assets embed.FS

const version = "3.0.0-rc.2.1"
const maxSamples = 10000
const maxChecks = 2000

type Echo struct {
	At         *time.Time `json:"at,omitempty"`
	DurationMS float64    `json:"duration_ms,omitempty"`
	Invalid    bool       `json:"invalid,omitempty"`
	OK         bool       `json:"ok"`
	MS         float64    `json:"ms"`
	From       string     `json:"from,omitempty"`
	Status     uint32     `json:"status,omitempty"`
	Error      string     `json:"error,omitempty"`
}
type Route struct {
	Family  string `json:"family"`
	Index   int    `json:"index"`
	Gateway string `json:"gateway"`
	Metric  int    `json:"metric"`
}
type DNS struct {
	Index   int      `json:"index"`
	Servers []string `json:"servers"`
}
type Adapter struct {
	Name                 string
	InterfaceDescription string
	IfIndex              int
	Status               any
	LinkSpeed            string
	MediaType            any
}
type Config struct {
	Adapters   []Adapter        `json:"adapters"`
	Routes     []Route          `json:"routes"`
	DNS        []DNS            `json:"dns"`
	Counters   []map[string]any `json:"counters"`
	Interfaces []Interface      `json:"interfaces"`
	Wifi       string           `json:"wifi"`
	Error      string           `json:"error,omitempty"`
}
type Interface struct {
	Index     int      `json:"index"`
	Name      string   `json:"name"`
	Flags     string   `json:"flags"`
	MTU       int      `json:"mtu"`
	Addresses []string `json:"addresses"`
}
type Check struct {
	At     *time.Time `json:"at,omitempty"`
	ID     string     `json:"id"`
	Label  string     `json:"label"`
	Status string     `json:"status"`
	Detail string     `json:"detail"`
	MS     float64    `json:"ms,omitempty"`
}
type Target struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	IP    string `json:"ip"`
}
type Sample struct {
	TCPDetail map[string]TCPProbe `json:"tcp_detail,omitempty"`
	Phase     string              `json:"phase,omitempty"`
	Time      time.Time           `json:"time"`
	Values    map[string]Echo     `json:"values"`
	TCP       map[string]bool     `json:"tcp,omitempty"`
}
type Stats struct {
	InvalidCount      int      `json:"invalid_count"`
	P50               *float64 `json:"p50"`
	P95               *float64 `json:"p95"`
	P99               *float64 `json:"p99"`
	StdDev            *float64 `json:"stddev"`
	NonresponseEvents int      `json:"nonresponse_events"`
	LongestStreak     int      `json:"longest_streak"`
	LongestSpan       float64  `json:"longest_span_s"`
	TCPSent           int      `json:"tcp_sent"`
	TCPReceived       int      `json:"tcp_received"`
	TCPAvg            float64  `json:"tcp_avg"`
	TCPMeasured       int      `json:"tcp_measured"`
	ID                string   `json:"id"`
	Sent              int      `json:"sent"`
	Received          int      `json:"received"`
	Loss              float64  `json:"loss"`
	Min               float64  `json:"min"`
	Avg               float64  `json:"avg"`
	Max               float64  `json:"max"`
	Jitter            float64  `json:"jitter"`
	JitterPairs       int      `json:"jitter_pairs"`
}
type SpeedPhase struct {
	Mbps     float64  `json:"mbps"`
	Bytes    int64    `json:"bytes"`
	Seconds  float64  `json:"seconds"`
	LoadedMS *float64 `json:"loaded_ms"`
	Error    string   `json:"error,omitempty"`
}
type Speed struct {
	Provider   string     `json:"provider"`
	Source     string     `json:"source"`
	ServerID   int        `json:"server_id,omitempty"`
	ISP        string     `json:"isp,omitempty"`
	ResultURL  string     `json:"result_url,omitempty"`
	JitterMS   *float64   `json:"jitter_ms,omitempty"`
	PacketLoss *float64   `json:"packet_loss,omitempty"`
	Server     string     `json:"server"`
	IdleMS     *float64   `json:"idle_ms"`
	Download   SpeedPhase `json:"download"`
	Upload     SpeedPhase `json:"upload"`
	At         time.Time  `json:"at"`
}
type Settings struct {
	AutoArchive  bool     `json:"auto_archive,omitempty"`
	Reference    []string `json:"reference,omitempty"`
	Provider     string   `json:"provider"`
	Custom       []string `json:"custom"`
	OoklaConsent bool     `json:"ookla_consent"`
	IPv6         bool     `json:"ipv6"`
	Minutes      int      `json:"minutes"`
	Interval     int      `json:"interval"`
	Trace        bool     `json:"trace"`
	Speed        bool     `json:"speed"`
}
type State struct {
	AutoSaved         bool              `json:"auto_saved,omitempty"`
	Recovered         bool              `json:"recovered,omitempty"`
	SavedAt           *time.Time        `json:"saved_at,omitempty"`
	ArchiveError      string            `json:"archive_error,omitempty"`
	Demo              bool              `json:"demo,omitempty"`
	Events            []NetworkEvent    `json:"events,omitempty"`
	SpeedObservations []Check           `json:"speed_observations,omitempty"`
	SpeedSamples      []Sample          `json:"speed_samples,omitempty"`
	SpeedTargets      []Target          `json:"speed_targets,omitempty"`
	Version           string            `json:"version"`
	Running           bool              `json:"running"`
	Phase             string            `json:"phase"`
	Started           time.Time         `json:"started"`
	Ended             time.Time         `json:"ended"`
	Settings          Settings          `json:"settings"`
	Config            Config            `json:"config"`
	Targets           []Target          `json:"targets"`
	Checks            []Check           `json:"checks"`
	Samples           []Sample          `json:"samples"`
	Stats             []Stats           `json:"stats"`
	Routes            map[string]string `json:"routes"`
	DNSTraces         []DNSTrace        `json:"dns_traces"`
	Speed             *Speed            `json:"speed"`
	SpeedProgress     *SpeedProgress    `json:"speed_progress,omitempty"`
	Findings          []Check           `json:"findings"`
	Cancelled         bool              `json:"cancelled"`
	Stopped           bool              `json:"stopped"`
	SampleCount       int               `json:"sample_count"`
}
type App struct {
	mu     sync.Mutex
	s      State
	cancel context.CancelFunc
}

func (a *App) edit(fn func(*State)) { a.mu.Lock(); defer a.mu.Unlock(); fn(&a.s) }
func (a *App) snapshot() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, _ := json.Marshal(a.s)
	return b
}

// Live polling excludes raw route history and older endpoint samples.
func (a *App) liveSnapshot() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.s
	s.SpeedObservations = speedObservations(s)
	s.Events = networkEvents(s)
	s.SpeedSamples = nil
	s.DNSTraces = append([]DNSTrace(nil), s.DNSTraces...)
	for i := range s.DNSTraces {
		s.DNSTraces[i].History = nil
	}
	if len(s.Samples) > 180 {
		s.Samples = s.Samples[len(s.Samples)-180:]
	}
	if len(s.Checks) > 100 {
		var base []Check
		for _, c := range s.Checks[:len(s.Checks)-100] {
			if strings.HasPrefix(c.ID, "dns-direct-") || strings.HasPrefix(c.ID, "custom-resolve-") {
				base = append(base, c)
			}
		}
		s.Checks = append(base, s.Checks[len(s.Checks)-100:]...)
	}
	b, _ := json.Marshal(s)
	return b
}
func (a *App) phase(p string) { a.edit(func(s *State) { s.Phase = p }) }
func (a *App) check(c Check) {
	if c.At == nil {
		now := time.Now()
		c.At = &now
	}
	a.edit(func(s *State) {
		s.Checks = append(s.Checks, c)
		if len(s.Checks) > maxChecks {
			s.Checks = append([]Check(nil), s.Checks[len(s.Checks)-maxChecks:]...)
		}
	})
}
func status(ok bool) string {
	if ok {
		return "ok"
	}
	return "warn"
}
func routeFor(c Config, f string) *Route {
	var best *Route
	for _, r := range c.Routes {
		if r.Family != f && !(f == "IPv4" && r.Family == "2") && !(f == "IPv6" && r.Family == "23") {
			continue
		}
		if best == nil || r.Metric < best.Metric {
			x := r
			best = &x
		}
	}
	return best
}
func gateway(r *Route) string {
	if r == nil || r.Gateway == "0.0.0.0" || r.Gateway == "::" {
		return ""
	}
	if ip := net.ParseIP(r.Gateway); ip != nil && ip.IsLinkLocalUnicast() && ip.To4() == nil {
		return r.Gateway + "%" + strconv.Itoa(r.Index)
	}
	return r.Gateway
}
func tcp(ctx context.Context, ip string) bool {
	d := net.Dialer{Timeout: 1800 * time.Millisecond}
	c, e := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, "443"))
	if e == nil {
		c.Close()
		return true
	}
	return false
}
func lookup(ctx context.Context, res *net.Resolver, host string) ([]net.IPAddr, error) {
	c, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	return res.LookupIPAddr(c, host)
}
func client(family string) *http.Client {
	d := &net.Dialer{Timeout: 4 * time.Second}
	t := &http.Transport{DisableCompression: true, ForceAttemptHTTP2: true, MaxIdleConnsPerHost: 8, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if family != "" {
			network = family
		}
		return d.DialContext(ctx, network, addr)
	}, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 8 * time.Second}
	return &http.Client{Transport: t, Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
}
func httpCheck(ctx context.Context, family, url string, expect int) (float64, error) {
	c := client(family)
	defer c.CloseIdleConnections()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	t := time.Now()
	r, e := c.Do(req)
	if e != nil {
		return 0, e
	}
	defer r.Body.Close()
	io.Copy(io.Discard, io.LimitReader(r.Body, 1024))
	if r.StatusCode != expect {
		return 0, fmt.Errorf("HTTP %d (expected %d)", r.StatusCode, expect)
	}
	return float64(time.Since(t).Microseconds()) / 1000, nil
}
func inspect(ctx context.Context) Config {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	c, e := platformConfig(cctx)
	if e != nil {
		c.Error = e.Error()
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		x := Interface{Index: i.Index, Name: i.Name, Flags: i.Flags.String(), MTU: i.MTU}
		aa, _ := i.Addrs()
		for _, ad := range aa {
			x.Addresses = append(x.Addresses, ad.String())
		}
		c.Interfaces = append(c.Interfaces, x)
	}
	wctx, wcancel := context.WithTimeout(ctx, 8*time.Second)
	defer wcancel()
	c.Wifi = wifiInfo(wctx)
	return c
}
func (a *App) baseline(ctx context.Context, c Config, set Settings) {
	r4 := routeFor(c, "IPv4")
	r6 := routeFor(c, "IPv6")
	a.check(Check{ID: "config", Label: "Konfigurace Windows", Status: status(c.Error == ""), Detail: choose(c.Error == "", "Načtena konfigurace adaptérů a směrování.", c.Error)})
	a.check(Check{ID: "route4", Label: "Výchozí trasa IPv4", Status: status(r4 != nil), Detail: fmt.Sprint(r4)})
	if set.IPv6 {
		a.check(Check{ID: "route6", Label: "Výchozí trasa IPv6", Status: choose(r6 != nil, "ok", "info"), Detail: fmt.Sprint(r6)})
	}
	var wg sync.WaitGroup
	run := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }
	run(func() {
		for _, host := range []string{"www.cloudflare.com", "www.google.com"} {
			t := time.Now()
			ips, e := lookup(ctx, net.DefaultResolver, host)
			d := fmt.Sprint(ips)
			if e != nil {
				d = e.Error()
			}
			a.check(Check{ID: "dns-system", Label: "Systémové DNS · " + host, Status: status(e == nil && len(ips) > 0), Detail: d, MS: float64(time.Since(t).Microseconds()) / 1000})
		}
	})
	for _, target := range dnsTargets(c, set) {
		run(func() { a.check(directDNS(ctx, target)) })
	}
	for _, f := range []string{"tcp4", "tcp6"} {
		if f == "tcp6" && !set.IPv6 {
			continue
		}
		for _, p := range []struct {
			url  string
			code int
		}{{"https://www.cloudflare.com/cdn-cgi/trace", 200}, {"https://www.google.com/generate_204", 204}} {
			run(func() {
				ms, e := httpCheck(ctx, f, p.url, p.code)
				d := "HTTP/TLS v pořádku"
				if e != nil {
					d = e.Error()
				}
				a.check(Check{ID: "https-" + f, Label: "HTTPS " + f + " · " + p.url, Status: status(e == nil), Detail: d, MS: ms})
			})
		}
	}
	run(func() {
		for _, size := range []int{1472, 1464, 1400, 1200} {
			if ctx.Err() != nil {
				return
			}
			r := ping("1.1.1.1", 128, 1200, size, true)
			a.check(Check{ID: "mtu", Label: fmt.Sprintf("IPv4 MTU %d (DF)", size+28), Status: choose(r.OK, "ok", "info"), Detail: choose(r.OK, "Odpověď přijata", "Bez úspěšné odpovědi: "+r.Error)})
		}
	})
	wg.Wait()
}
func choose[T any](b bool, x, y T) T {
	if b {
		return x
	}
	return y
}
func targets(c Config, set Settings) []Target {
	t := []Target{}
	if g := gateway(routeFor(c, "IPv4")); g != "" {
		t = append(t, Target{"gw4", "Brána IPv4", g})
	}
	t = append(t, Target{"cf4", "Cloudflare IPv4", "1.1.1.1"}, Target{"gg4", "Google IPv4", "8.8.8.8"})
	if set.IPv6 {
		if g := gateway(routeFor(c, "IPv6")); g != "" {
			t = append(t, Target{"gw6", "Brána IPv6", g})
		}
		t = append(t, Target{"cf6", "Cloudflare IPv6", "2606:4700:4700::1111"}, Target{"gg6", "Google IPv6", "2001:4860:4860::8888"})
	}
	return t
}
func sample(ctx context.Context, t []Target) Sample {
	return probeSample(ctx, t, true, "monitor", ping)
}
func statsFor(t []Target, s []Sample) []Stats {
	out := []Stats{}
	for _, x := range t {
		st := Stats{ID: x.ID, Min: math.MaxFloat64}
		var prev float64
		var pairs int
		var lastOK bool
		for _, row := range s {
			r, exists := row.Values[x.ID]
			if !exists || r.Invalid {
				if exists && r.Invalid {
					st.InvalidCount++
				}
				lastOK = false
				continue
			}
			st.Sent++
			if !r.OK {
				lastOK = false
				continue
			}
			st.Received++
			st.Min = math.Min(st.Min, r.MS)
			st.Max = math.Max(st.Max, r.MS)
			st.Avg += r.MS
			if lastOK {
				st.Jitter += math.Abs(r.MS - prev)
				pairs++
			}
			prev = r.MS
			lastOK = true
		}
		if st.Sent > 0 {
			st.Loss = 100 * float64(st.Sent-st.Received) / float64(st.Sent)
		}
		if st.Received > 0 {
			st.Avg /= float64(st.Received)
		} else {
			st.Min = 0
		}
		st.JitterPairs = pairs
		if pairs > 0 {
			st.Jitter /= float64(pairs)
		}
		enrichStats(&st, x, s)
		out = append(out, st)
	}
	return out
}
func findings(s State) []Check {
	out := []Check{}
	add := func(id, label, st, detail string) {
		out = append(out, Check{ID: id, Label: label, Status: st, Detail: detail})
	}
	if s.Stopped {
		add("stop", "Test ručně ukončen", "info", "Report obsahuje měření do okamžiku zastavení.")
	} else if s.Cancelled {
		add("cancel", "Test přerušen", "info", "Výsledky jsou neúplné.")
	}
	for _, f := range []string{"4", "6"} {
		if len(s.Samples) == 0 {
			break
		}
		if f == "6" && !s.Settings.IPv6 {
			continue
		}
		var gw *Stats
		var pubs []Stats
		for _, st := range s.Stats {
			v := st
			if st.ID == "gw"+f {
				gw = &v
			}
			if st.ID == "cf"+f || st.ID == "gg"+f {
				pubs = append(pubs, v)
			}
		}
		allbad, comparable, available := 0, 0, 0
		for _, row := range s.Samples {
			p, pok := row.Values["cf"+f]
			q, qok := row.Values["gg"+f]
			tc, tcok := row.TCP["cf"+f]
			tg, tgok := row.TCP["gg"+f]
			if p.OK || q.OK || tc || tg || row.TCPDetail["cf"+f].Status == "refused" || row.TCPDetail["gg"+f].Status == "refused" {
				available++
				continue
			}
			if pok && qok && !p.Invalid && !q.Invalid && tcok && tgok {
				allbad++
				comparable++
			}
		}

		if allbad > 0 {
			label := "Výpadky dosažitelnosti IPv" + f
			detail := fmt.Sprintf("%d z %d vzorků bez ICMP i TCP odpovědi od obou veřejných cílů. Nelze určit přesný bod závady.", allbad, comparable+available)
			if gw != nil && gw.Received > 0 && gw.Loss == 0 {
				detail += " Brána odpovídala ve všech vzorcích; podezření na úsek za bránou, WAN, filtrování nebo směrování."
			}
			if gw != nil && gw.Loss > 0 {
				detail += " Zkontrolujte také místní síť a router; výpadky brány nemusí znamenat ztrátu přeposílaného provozu."
			}
			sev := "warn"
			if f == "6" && s.Config.Error == "" && routeFor(s.Config, "IPv6") == nil {
				sev = "info"
				detail += " Chybí výchozí IPv6 trasa; IPv6 nemusí být poskytováno."
			}
			add("reach"+f, label, sev, detail)
		} else if available == len(s.Samples) {
			add("reach"+f, "Dosažitelnost IPv"+f, "ok", "V každém uchovaném vzorku přišla alespoň jedna ICMP nebo TCP odpověď od veřejného cíle (včetně odmítnutí TCP).")
		} else {
			add("reach"+f, "Dosažitelnost IPv"+f, "info", "Některé vzorky nemají úplné ICMP a TCP údaje; výpadek nelze potvrdit ani vyloučit.")
		}
		if gw != nil && gw.Loss > 0 {
			add("gw"+f, "Odezva místní brány IPv"+f, "info", fmt.Sprintf("%.1f %% neúspěšných ICMP sond; router může ICMP omezovat. Porovnejte s veřejnými cíli.", gw.Loss))
		}
		for _, p := range pubs {
			if p.Loss > 0 || p.Jitter > 20 {
				add(p.ID, "Kolísání · "+p.ID, "info", fmt.Sprintf("ICMP neúspěšnost %.1f %%, jitter %.1f ms. Samotné ICMP není důkaz poruchy.", p.Loss, p.Jitter))
			}
		}
	}
	dnsOK, dnsN := 0, 0
	httpsOK, httpsN := 0, 0
	for _, c := range s.Checks {
		if c.ID == "speed-preflight" {
			out = append(out, c)
		}
		if c.ID == "dns-system" {
			dnsN++
			if c.Status == "ok" {
				dnsOK++
			}
		}
		if c.ID == "https-tcp4" {
			httpsN++
			if c.Status == "ok" {
				httpsOK++
			}
		}
	}
	for _, c := range s.Checks {
		if strings.HasPrefix(c.ID, "dns-direct-") && c.Status != "ok" {
			add(c.ID, c.Label+" – přímý dotaz neuspěl", "info", "Klasický DNS na portu 53 nevrátil platnou odpověď. Příčinou může být nedostupnost, filtrování nebo konfigurace; systém může používat jiný resolver či DoH.")
		}
	}
	if dnsN > 0 && dnsOK < dnsN {
		add("dns", "Podezření na DNS", "warn", "Ne všechny systémové DNS dotazy uspěly; porovnejte s přímým TCP/IP testem a konfigurovanými DNS servery.")
	}
	if httpsN > 0 && httpsOK < httpsN {
		add("https", "HTTPS nedostupné nebo nestandardní", "warn", "Ověřte DNS, TLS, čas systému, proxy, firewall nebo přihlašovací portál. Test používá přímé spojení.")
	}
	for _, st := range s.Stats {
		if st.InvalidCount > 0 {
			add("local-probe-"+st.ID, "Měřicí chyba · "+st.ID, "info", fmt.Sprintf("%d lokálních chyb sond bylo vyloučeno z výpočtu neodpovědí.", st.InvalidCount))
		}
	}
	for _, r := range s.DNSTraces {
		out = append(out, routeEvidence(r)...)
	}
	if s.Speed != nil {
		for _, p := range []struct {
			name string
			v    SpeedPhase
		}{{"Download", s.Speed.Download}, {"Upload", s.Speed.Upload}} {
			if p.v.Error != "" {
				add("speed", p.name+" – měření neúplné", "info", p.v.Error)
			} else if s.Speed.IdleMS != nil && p.v.LoadedMS != nil && *p.v.LoadedMS-*s.Speed.IdleMS > 40 {
				add("buffer", p.name+" – latence pod zátěží", "warn", fmt.Sprintf("Odezva vzrostla o %.1f ms. Možné fronty/bufferbloat; není určeno, na kterém zařízení.", *p.v.LoadedMS-*s.Speed.IdleMS))
			}
		}
	}
	out = append(out, speedObservations(s)...)
	return out
}
func (a *App) run(ctx context.Context, set Settings, onlySpeed bool) {
	var checkpointDir string
	stopCheckpoints := func() {}
	if set.AutoArchive && !onlySpeed {
		dir, err := archiveDir()
		if err != nil {
			a.edit(func(s *State) { s.ArchiveError = err.Error() })
		} else {
			checkpointDir = dir
			cpctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})
			go func() { defer close(done); a.checkpointLoop(cpctx, dir, checkpointInterval) }()
			stopCheckpoints = func() { cancel(); <-done }
		}
	}
	defer func() {
		stopCheckpoints()
		a.edit(func(s *State) {
			s.Ended = time.Now()
			s.Stopped = ctx.Err() != nil && !onlySpeed && set.Minutes == -1 && s.SampleCount > 0
			s.Cancelled = ctx.Err() != nil && !s.Stopped
			s.Phase = choose(ctx.Err() != nil, "Zastaveno", "Dokončeno")
			if ctx.Err() == nil && s.Speed != nil && (s.Speed.Download.Error != "" || s.Speed.Upload.Error != "") {
				s.Phase = "Dokončeno s chybou speedtestu"
			}
			s.SpeedObservations = speedObservations(*s)
			s.Findings = findings(*s)
			// Keep the session busy until the final checkpoint is saved.
			if checkpointDir != "" {
				at := time.Now()
				saved := checkpointState(*s, at, true)
				if err := saveArchive(checkpointDir, saved); err != nil {
					s.ArchiveError = err.Error()
				} else {
					s.AutoSaved = true
					s.SavedAt = &at
					s.ArchiveError = ""
				}
			}
			s.Running = false
			a.cancel = nil
		})
	}()
	if onlySpeed {
		a.phase("Speedtest")
		sp := a.measureObserved(ctx, set, onlySpeed)
		a.edit(func(s *State) { s.Speed = &sp })
		return
	}
	a.phase("Konfigurace sítě")
	c := inspect(ctx)
	t := targets(c, set)
	custom, checks := resolveCustom(ctx, set)
	refs, refChecks := resolveReferences(ctx, set)
	t = append(t, custom...)
	t = append(t, refs...)
	checks = append(checks, refChecks...)
	for _, ck := range checks {
		a.check(ck)
	}
	a.edit(func(s *State) { s.Config = c; s.Targets = t })
	if ctx.Err() != nil {
		return
	}
	if set.Minutes == -1 && set.Speed && ctx.Err() == nil {
		a.phase("Úvodní Ookla speedtest (před monitoringem)")
		sp := a.measureObserved(ctx, set, onlySpeed)
		a.edit(func(s *State) { s.Speed = &sp })
	}
	if ctx.Err() != nil {
		return
	}
	a.phase("DNS, HTTPS, MTU a monitoring")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); a.baseline(ctx, c, set) }()
	traceCtx, stopTrace := context.WithCancel(ctx)
	defer stopTrace()
	if set.Trace {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.traceDNS(traceCtx, append(append(dnsTargets(c, set), custom...), refs...), max(10*time.Second, time.Duration(set.Interval)*time.Second), ping)
		}()
	}
	end := time.Now().Add(time.Duration(set.Minutes) * time.Minute)
	if set.Minutes == 0 {
		end = time.Now().Add(18 * time.Second)
	}
	// Repeat application-layer probes independently of the ICMP cadence.
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-monitorCtx.Done():
				return
			case <-ticker.C:
				stamp := time.Now().Format("15:04:05")
				t := time.Now()
				ips, e := lookup(monitorCtx, net.DefaultResolver, "www.cloudflare.com")
				if monitorCtx.Err() != nil {
					return
				}
				detail := fmt.Sprint(ips)
				if e != nil {
					detail = e.Error()
				}
				a.check(Check{ID: "dns-system", Label: "DNS opakovaný · " + stamp, Status: status(e == nil && len(ips) > 0), Detail: detail, MS: float64(time.Since(t).Microseconds()) / 1000})
				for _, f := range []string{"tcp4", "tcp6"} {
					if f == "tcp6" && !set.IPv6 {
						continue
					}
					ms, e := httpCheck(monitorCtx, f, "https://www.google.com/generate_204", 204)
					if monitorCtx.Err() != nil {
						return
					}
					detail := "HTTP/TLS v pořádku"
					if e != nil {
						detail = e.Error()
					}
					a.check(Check{ID: "https-" + f, Label: "HTTPS opakovaný · " + f + " · " + stamp, Status: status(e == nil), Detail: detail, MS: ms})
				}
			}
		}
	}()
	for ctx.Err() == nil {
		start := time.Now()
		row := sample(ctx, t)
		if ctx.Err() != nil {
			break
		}
		a.edit(func(s *State) {
			s.Samples = append(s.Samples, row)
			s.SampleCount++
			if len(s.Samples) > maxSamples {
				s.Samples = s.Samples[1:]
			}
			s.Stats = statsFor(t, s.Samples)
			s.Findings = findings(*s)
		})
		if set.Minutes != -1 && time.Now().After(end) {
			break
		}
		wait := jitteredInterval(time.Duration(set.Interval)*time.Second) - time.Since(start)
		if wait < 0 {
			wait = 0
		}
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
	stopMonitor()
	stopTrace()
	if set.Trace && ctx.Err() == nil {
		a.phase("Dokončení analýzy tras DNS a kontrol")
	}
	wg.Wait()
	if set.Minutes != -1 && set.Speed && ctx.Err() == nil {
		a.phase("Speedtest")
		sp := a.measureObserved(ctx, set, onlySpeed)
		a.edit(func(s *State) { s.Speed = &sp })
	}
}
func (a *App) start(set Settings, onlySpeed bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s.Running {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	if !onlySpeed {
		a.s = State{Version: version, Settings: set, Started: time.Now(), Routes: map[string]string{}, Phase: "Spouštění"}
	} else {
		if a.s.Started.IsZero() || a.s.Demo || a.s.Recovered {
			a.s = State{Version: version, Routes: map[string]string{}}
			a.s.Settings = set
			a.s.Started = time.Now()
		}
		a.s.ArchiveError = ""
		a.s.Speed = nil
		a.s.SpeedSamples = nil
		a.s.SpeedTargets = nil
		var retained []Check
		for _, c := range a.s.Checks {
			if c.ID != "speed-preflight" {
				retained = append(retained, c)
			}
		}
		a.s.Checks = retained
		a.s.Ended = time.Time{}
		a.s.Cancelled = false
		a.s.Stopped = false
	}
	a.s.Running = true
	go a.run(ctx, set, onlySpeed)
	return true
}
func csvReport(s State) []byte {
	var b bytes.Buffer
	b.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.Write([]string{"time", "target", "ip", "icmp_success", "rtt_ms", "tcp_443", "error", "probe_at", "call_duration_ms", "local_error", "tcp_at", "tcp_connect_ms", "tcp_status", "phase"})
	for _, row := range s.Samples {
		for _, t := range s.Targets {
			r, ok := row.Values[t.ID]
			if !ok {
				continue
			}
			ms := ""
			if r.OK {
				ms = fmt.Sprint(r.MS)
			}
			tcpS := ""
			if v, ok := row.TCP[t.ID]; ok {
				tcpS = strconv.FormatBool(v)
			}
			p, exists := row.TCPDetail[t.ID]
			ta, tm := "", ""
			if exists {
				ta = p.At.Format(time.RFC3339Nano)
				tm = fmt.Sprint(p.MS)
			}
			w.Write([]string{row.Time.Format(time.RFC3339Nano), t.Label, t.IP, strconv.FormatBool(r.OK), ms, tcpS, r.Error, echoTime(r, row.Time).Format(time.RFC3339Nano), fmt.Sprint(r.DurationMS), strconv.FormatBool(r.Invalid), ta, tm, p.Status, row.Phase})
		}
	}
	w.Flush()
	return b.Bytes()
}
func report(b []byte) []byte {
	var s State
	json.Unmarshal(b, &s)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	put := func(n string, b []byte) { w, _ := z.Create(n); w.Write(b) }
	put("report.json", b)
	put("samples.csv", csvReport(s))
	if len(s.SpeedSamples) > 0 {
		put("speed-latency.csv", csvReport(State{Targets: s.SpeedTargets, Samples: s.SpeedSamples}))
	}
	var lines strings.Builder
	if s.Demo {
		lines.WriteString("DEMO: syntetická data, nikoli skutečné měření.\n")
	}
	fmt.Fprintf(&lines, "NetAnalystic %s\nStart: %s\nEnd: %s\nPhase: %s\nEndpoint samples retained: %d / %d; up to %d checks; last %d complete trace rounds per target.\n\n", version, s.Started, s.Ended, s.Phase, len(s.Samples), s.SampleCount, maxChecks, historyLimit)
	for _, f := range s.Findings {
		fmt.Fprintf(&lines, "[%s] %s: %s\n", f.Status, f.Label, f.Detail)
	}
	for _, st := range s.Stats {
		fmt.Fprintf(&lines, "%s: %d/%d, loss %.1f%%, min/prum/max %s/%s/%s ms, jitter %s ms\n", st.ID, st.Received, st.Sent, st.Loss, statMS(st.Min, st.Received > 0), statMS(st.Avg, st.Received > 0), statMS(st.Max, st.Received > 0), statMS(st.Jitter, st.JitterPairs > 0))
	}
	for _, c := range s.Checks {
		fmt.Fprintf(&lines, "[%s] %s: %s\n", c.Status, c.Label, c.Detail)
	}
	if s.Speed != nil {
		fmt.Fprintf(&lines, "Speedtest provider: %s\nSource: %s\nServer ID: %d\nISP: %s\nResult URL: %s\n", s.Speed.Provider, s.Speed.Source, s.Speed.ServerID, s.Speed.ISP, s.Speed.ResultURL)
		for _, item := range []struct {
			name  string
			value *float64
		}{{"Idle RTT (ms)", s.Speed.IdleMS}, {"Jitter (ms)", s.Speed.JitterMS}, {"Packet loss (%)", s.Speed.PacketLoss}, {"Download loaded latency (ms)", s.Speed.Download.LoadedMS}, {"Upload loaded latency (ms)", s.Speed.Upload.LoadedMS}} {
			if item.value != nil {
				fmt.Fprintf(&lines, "%s: %.2f\n", item.name, *item.value)
			}
		}
		fmt.Fprintf(&lines, "Speedtest %s: DL %.2f Mbps (%s), UL %.2f Mbps (%s)\n", s.Speed.Server, s.Speed.Download.Mbps, s.Speed.Download.Error, s.Speed.Upload.Mbps, s.Speed.Upload.Error)
	}
	for _, tr := range s.DNSTraces {
		fmt.Fprintln(&lines, "\nDNS trasa:")
		fmt.Fprint(&lines, traceText(tr))
		put("traceroute-"+tr.Target.ID+".txt", []byte(traceText(tr)))
	}
	if len(s.DNSTraces) > 0 {
		put("dns-routes.csv", hopCSV(s.DNSTraces))
	}
	put("summary.txt", []byte(lines.String()))
	for id, r := range s.Routes {
		put("traceroute-"+id+".txt", []byte(r))
	}
	z.Close()
	return buf.Bytes()
}
func main() {
	a := &App{s: State{Version: version, Phase: "Připraveno", Routes: map[string]string{}}}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		notifyError(e.Error())
		return
	}
	token := make([]byte, 24)
	if _, e = rand.Read(token); e != nil {
		notifyError(e.Error())
		return
	}
	prefix := "/" + hex.EncodeToString(token)
	host := ln.Addr().String()
	origin := "http://" + host
	ui, _ := assets.ReadFile("ui.html")
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+"/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Invalid host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Method == "POST" && r.Header.Get("Origin") != origin {
			http.Error(w, "Invalid origin", 403)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix+"/")
		switch {
		case path == "" && r.Method == "GET":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(ui)
		case path == "demo" && r.Method == "POST":
			a.mu.Lock()
			if a.s.Running {
				a.mu.Unlock()
				http.Error(w, "Probíhá měření", 409)
				return
			}
			a.s = demoState()
			a.mu.Unlock()
			w.WriteHeader(204)
		case path == "archives" && r.Method == "GET":
			dir, e := archiveDir()
			if e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			archiveMu.Lock()
			rows, e := listArchives(dir)
			archiveMu.Unlock()
			if e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(rows)
		case (path == "archive-save" || path == "archive-open" || path == "archive-delete") && r.Method == "POST":
			dir, e := archiveDir()
			if e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			var req struct {
				ID string `json:"id"`
			}
			if e = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); e != nil {
				http.Error(w, "Neplatný požadavek", 400)
				return
			}
			a.mu.Lock()
			if a.s.Running {
				a.mu.Unlock()
				http.Error(w, "Nejprve zastavte měření", 409)
				return
			}
			if path == "archive-save" {
				e = saveArchive(dir, a.s)
			} else if path == "archive-delete" {
				e = removeArchive(dir, req.ID)
			} else {
				archiveMu.Lock()
				var old State
				old, e = readArchive(dir, req.ID)
				archiveMu.Unlock()
				if e == nil {
					a.s = old
				}
			}
			a.mu.Unlock()
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			w.WriteHeader(204)
		case path == "private-summary" && r.Method == "GET":
			var s State
			json.Unmarshal(a.snapshot(), &s)
			if s.Started.IsZero() {
				http.Error(w, "Nejprve spusťte test", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Disposition", `attachment; filename="NetAnalystic-summary.json"`)
			w.Write(privateSummary(s))
		case path == "state" && r.Method == "GET":
			w.Header().Set("Content-Type", "application/json")
			w.Write(a.liveSnapshot())
		case path == "history" && r.Method == "GET":
			ttl, err := strconv.Atoi(r.URL.Query().Get("ttl"))
			if err != nil || ttl < 0 || ttl > maxHops {
				http.Error(w, "Invalid TTL", 400)
				return
			}
			h, ok := a.history(r.URL.Query().Get("id"), ttl)
			if !ok {
				http.Error(w, "Cíl nebo hop nebyl nalezen", 404)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(h)
		case (path == "start" || path == "speed") && r.Method == "POST":
			var s Settings
			if path == "speed" {
				if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&s); e != nil {
					http.Error(w, "Invalid settings", 400)
					return
				}
			}
			if path == "start" {
				if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&s); e != nil || !(s.Minutes == -1 || s.Minutes == 0 || s.Minutes == 1 || s.Minutes == 5 || s.Minutes == 15 || s.Minutes == 30 || s.Minutes == 60 || s.Minutes == 120 || s.Minutes == 360 || s.Minutes == 1440) || !(s.Interval == 1 || s.Interval == 2 || s.Interval == 5 || s.Interval == 10) {
					http.Error(w, "Invalid settings", 400)
					return
				}
			}
			if s.Provider == "" {
				s.Provider = "ookla-cli"
			}
			if s.Provider != "ookla-cli" {
				http.Error(w, "Invalid provider", 400)
				return
			}
			if err := validateReferences(s); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if err := validateCustom(s); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if s.Speed || path == "speed" {
				if _, e := localOokla(); e != nil {
					http.Error(w, e.Error(), 400)
					return
				}
			}
			if s.Provider == "ookla-cli" && (s.Speed || path == "speed") && !s.OoklaConsent {
				http.Error(w, "Spusťte měření po seznámení s podmínkami Ookla", 400)
				return
			}
			if !a.start(s, path == "speed") {
				http.Error(w, "Busy", 409)
				return
			}
			w.WriteHeader(204)
		case path == "stop" && r.Method == "POST":
			a.mu.Lock()
			if a.cancel != nil {
				a.cancel()
			}
			a.mu.Unlock()
			w.WriteHeader(204)
		case path == "pdf" && r.Method == "GET":
			var s State
			_ = json.Unmarshal(a.snapshot(), &s)
			if s.Started.IsZero() {
				http.Error(w, "Nejprve spusťte test", 400)
				return
			}
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="NetAnalystic-report-`+time.Now().Format("20060102-150405")+`.pdf"`)
			w.Write(pdfReport(s))
		case path == "export" && r.Method == "GET":
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", `attachment; filename="NetAnalystic-report-`+time.Now().Format("20060102-150405")+`.zip"`)
			w.Write(report(a.snapshot()))
		case path == "exit" && r.Method == "POST":
			w.WriteHeader(204)
			go func() {
				a.mu.Lock()
				if a.cancel != nil {
					a.cancel()
				}
				a.mu.Unlock()
				deadline := time.Now().Add(15 * time.Second)
				for time.Now().Before(deadline) {
					a.mu.Lock()
					running := a.s.Running
					a.mu.Unlock()
					if !running {
						break
					}
					time.Sleep(100 * time.Millisecond)
				}
				time.Sleep(350 * time.Millisecond)
				os.Exit(0)
			}()
		default:
			http.NotFound(w, r)
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	go func() {
		if e := srv.Serve(ln); e != nil && e != http.ErrServerClosed {
			log.Print(e)
		}
	}()
	defer srv.Close()
	if e := runWindow(a, origin+prefix+"/"); e != nil {
		notifyError(e.Error())
	}
}
