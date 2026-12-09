package main

// Minimal, dependency-free PDF writer. Uses standard PDF fonts and a Czech
// glyph encoding; no font binaries or external converters are required.
import (
	"bytes"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

var pdfGlyphs = []struct {
	r    rune
	name string
}{
	{'á', "aacute"}, {'č', "ccaron"}, {'ď', "dcaron"}, {'é', "eacute"}, {'ě', "ecaron"}, {'í', "iacute"}, {'ň', "ncaron"}, {'ó', "oacute"}, {'ř', "rcaron"}, {'š', "scaron"}, {'ť', "tcaron"}, {'ú', "uacute"}, {'ů', "uring"}, {'ý', "yacute"}, {'ž', "zcaron"},
	{'Á', "Aacute"}, {'Č', "Ccaron"}, {'Ď', "Dcaron"}, {'É', "Eacute"}, {'Ě', "Ecaron"}, {'Í', "Iacute"}, {'Ň', "Ncaron"}, {'Ó', "Oacute"}, {'Ř', "Rcaron"}, {'Š', "Scaron"}, {'Ť', "Tcaron"}, {'Ú', "Uacute"}, {'Ů', "Uring"}, {'Ý', "Yacute"}, {'Ž', "Zcaron"}, {'·', "periodcentered"}, {'—', "emdash"}, {'–', "endash"}, {'…', "ellipsis"},
}

func pdfHex(s string) string {
	var b strings.Builder
	b.WriteByte('<')
	for _, r := range s {
		v := byte('?')
		if r >= 32 && r <= 126 {
			v = byte(r)
		} else {
			for i, g := range pdfGlyphs {
				if g.r == r {
					v = byte(128 + i)
					break
				}
			}
		}
		fmt.Fprintf(&b, "%02X", v)
	}
	b.WriteByte('>')
	return b.String()
}
func pdfEncoding() string {
	var b strings.Builder
	b.WriteString("<< /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [128")
	for _, g := range pdfGlyphs {
		fmt.Fprintf(&b, " /%s", g.name)
	}
	b.WriteString("] >>")
	return b.String()
}
func pdfUnicode() string {
	var b strings.Builder
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /NetAnalysticCzech def\n/CMapType 2 def\n1 begincodespacerange\n<00> <FF>\nendcodespacerange\n1 beginbfrange\n<20> <7E> <0020>\nendbfrange\n")
	fmt.Fprintf(&b, "%d beginbfchar\n", len(pdfGlyphs))
	for i, g := range pdfGlyphs {
		fmt.Fprintf(&b, "<%02X> <%04X>\n", 128+i, g.r)
	}
	b.WriteString("endbfchar\nendcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.String()
}

type pdfLayout struct {
	pages []string
	page  strings.Builder
	y     float64
	stamp string
}

func (d *pdfLayout) text(x, y, size float64, font, color, s string) {
	fmt.Fprintf(&d.page, "BT /%s %.1f Tf %s rg 1 0 0 1 %.1f %.1f Tm %s Tj ET\n", font, size, color, x, y, pdfHex(s))
}
func (d *pdfLayout) rect(x, y, w, h float64, color string) {
	fmt.Fprintf(&d.page, "%s rg %.1f %.1f %.1f %.1f re f\n", color, x, y, w, h)
}
func (d *pdfLayout) next() {
	if d.page.Len() > 0 {
		d.footer()
		d.pages = append(d.pages, d.page.String())
		d.page.Reset()
	}
	d.rect(0, 798, 595, 44, "0.06 0.16 0.23")
	d.text(36, 815, 16, "F2", "1 1 1", "NetAnalystic 3.0 Community RC2.1")
	d.text(36, 780, 9, "F1", "0.30 0.36 0.42", "DIAGNOSTICKÝ REPORT  |  "+d.stamp)
	d.y = 755
}
func (d *pdfLayout) footer() {
	d.rect(36, 40, 523, 0.6, "0.76 0.82 0.85")
	d.text(36, 25, 8, "F1", "0.30 0.36 0.42", "Lokální diagnostika | orientační výsledky")
	d.text(502, 25, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("Strana %d", len(d.pages)+1))
}
func (d *pdfLayout) ensure(h float64) {
	if d.y-h < 55 {
		d.next()
	}
}
func (d *pdfLayout) section(s string) {
	d.ensure(46)
	d.y -= 9
	d.rect(36, d.y-5, 523, 23, "0.91 0.95 0.96")
	d.text(44, d.y+2, 12, "F2", "0.08 0.27 0.31", s)
	d.y -= 24
}
func wrapPDF(s string, max int) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line = strings.ReplaceAll(line, "\t", " ")
		for utf8.RuneCountInString(line) > max {
			rs := []rune(line)
			n := max
			for i := max; i > max/2; i-- {
				if rs[i] == ' ' {
					n = i
					break
				}
			}
			out = append(out, string(rs[:n]))
			line = strings.TrimLeft(string(rs[n:]), " ")
		}
		out = append(out, line)
	}
	return out
}
func (d *pdfLayout) line(s string) {
	for _, l := range wrapPDF(s, 91) {
		d.ensure(15)
		d.text(39, d.y, 9.3, "F3", "0.13 0.18 0.23", l)
		d.y -= 14
	}
}
func (d *pdfLayout) gap() { d.y -= 5 }
func msPDF(v *float64) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f", *v)
}
func timePDF(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("02.01.2006 15:04:05 MST")
}
func pdfStatus(s string) string {
	switch s {
	case "reached":
		return "cíl dosažen"
	case "limit":
		return "bez potvrzení cíle"
	case "running":
		return "probíhá"
	case "queued":
		return "čeká"
	case "stopped":
		return "zastaveno"
	case "cancelled":
		return "přerušeno"
	case "":
		return "—"
	}
	return s
}
func pdfReport(s State) []byte {
	d := pdfLayout{stamp: timePDF(time.Now())}
	d.next()
	d.section("Souhrn měření")
	if s.Demo {
		d.line("DEMO: syntetická data, nikoli skutečné měření.")
	}
	d.line("Začátek: " + timePDF(s.Started))
	d.line("Konec:   " + timePDF(s.Ended))
	d.line("Stav:    " + s.Phase)
	if s.Running {
		d.line("Průběžný snímek: měření ještě probíhá.")
	}
	d.line(fmt.Sprintf("Vzorky: %d / %d | interval: %d s | IPv6: %s", len(s.Samples), s.SampleCount, s.Settings.Interval, choose(s.Settings.IPv6, "ano", "ne")))
	d.line("Statistiky cílů: nejvýše 10 000 posledních vzorků. Hop statistiky: celá relace.")
	d.line("ICMP bez odpovědi nemusí znamenat ztrátu přeposílaného provozu.")
	d.line("ICMP: Windows RTT v celých ms. TCP: čas navázání spojení; ne ICMP RTT.")
	d.line("P50/P95/P99: nearest-rank z úspěšných sond. Lokální chyby vyloučeny.")
	d.section("Automatické vyhodnocení")
	if len(s.Findings) == 0 {
		d.line("Zatím není dostatek výsledků nebo nebyla zjištěna odchylka.")
	}
	for _, f := range s.Findings {
		d.line("[" + f.Status + "] " + f.Label)
		d.line(f.Detail)
		d.gap()
	}
	d.section("Ookla Speedtest")
	if s.Speed == nil {
		d.line("Měření nebylo provedeno.")
	} else {
		p := s.Speed
		d.line("Čas: " + timePDF(p.At))
		d.line("Server: " + p.Server)
		d.line("ISP: " + p.ISP)
		for _, v := range []struct {
			name  string
			phase SpeedPhase
		}{{"Download", p.Download}, {"Upload", p.Upload}} {
			if v.phase.Error != "" {
				d.line(v.name + ": " + v.phase.Error)
			} else {
				d.line(fmt.Sprintf("%s: %.2f Mb/s | latence při zátěži: %s ms", v.name, v.phase.Mbps, msPDF(v.phase.LoadedMS)))
			}
		}
		d.line("Ping: " + msPDF(p.IdleMS) + " ms | jitter: " + msPDF(p.JitterMS) + " ms | ztráty: " + msPDF(p.PacketLoss) + " %")
		if p.ResultURL != "" {
			d.line(p.ResultURL)
		}
	}
	d.section("Dosažitelnost cílů")
	if len(s.Stats) == 0 {
		d.line("Bez vzorků.")
	}
	for _, st := range s.Stats {
		label := st.ID
		for _, t := range s.Targets {
			if t.ID == st.ID {
				label = t.Label + " (" + t.IP + ")"
				break
			}
		}
		d.ensure(78)
		d.line(label)
		if st.Received > 0 {
			d.line(fmt.Sprintf("  Odp. %d/%d | bez odp. %.1f %% | min/prům/max %.1f/%.1f/%.1f ms | jitter %s ms", st.Received, st.Sent, st.Loss, st.Min, st.Avg, st.Max, statMS(st.Jitter, st.JitterPairs > 0)))
		} else {
			d.line(fmt.Sprintf("  Odp. %d/%d | bez odp. %s | RTT —", st.Received, st.Sent, choose(st.Sent > 0, fmt.Sprintf("%.1f %%", st.Loss), "—")))
		}
		d.line(fmt.Sprintf("  P50/P95/P99: %s/%s/%s ms | směrodatná odchylka %s ms", msPDF(st.P50), msPDF(st.P95), msPDF(st.P99), msPDF(st.StdDev)))
		d.line(fmt.Sprintf("  Série neodpovědí: %d | nejdelší: %d sond (rozpětí %.1f s) | lokální chyby %d", st.NonresponseEvents, st.LongestStreak, st.LongestSpan, st.InvalidCount))
		if st.TCPSent > 0 {
			d.line(fmt.Sprintf("  TCP/443: %d/%d navázáno | prům. čas spojení %s ms", st.TCPReceived, st.TCPSent, statMS(st.TCPAvg, st.TCPMeasured > 0)))
		}
	}
	for _, r := range s.DNSTraces {
		d.section("Trasa: " + r.Target.ID)
		d.line(r.Target.Label + " | " + r.Target.IP)
		d.line(fmt.Sprintf("Kola: %d dokončeno / %d zahájeno | změny odpovídajících IP: %d", r.Completed, r.Round, r.Changes))
		d.line("Poslední stav: " + pdfStatus(r.LastStatus) + " | aktuální: " + pdfStatus(r.Status))
		d.line("Jitter = prům. abs. změna RTT sousedních kol se stejnou sadou IP.")
		d.line("TTL  Kolo   Odp/celkem   Bez odp.   Min / prům / max (ms)   Jit. ms")
		for _, h := range r.Hops {
			var a HopAggregate
			for _, ag := range r.Aggregates {
				if ag.TTL == h.TTL {
					a = ag
					break
				}
			}
			loss := 0.0
			if a.Sent > 0 {
				loss = 100 * float64(a.Sent-a.Replies) / float64(a.Sent)
			}
			ips := strings.Join(h.Addresses, " / ")
			if ips == "" {
				ips = "* * *"
			}
			if d.y-42 < 55 {
				d.next()
				d.line("Trasa: " + r.Target.ID + " (pokračování)")
				d.line("TTL  Kolo   Odp/celkem   Bez odp.   Min / prům / max (ms)   Jit. ms")
			}
			d.line(fmt.Sprintf("%2d   %4d   %5d/%-5d   %6.1f%%   %6s/%6s/%6s       %s", h.TTL, h.Round, a.Replies, a.Sent, loss, msPDF(a.MinMS), msPDF(a.AvgMS), msPDF(a.MaxMS), msPDF(a.JitterMS)))
			d.line("     IP: " + ips)
			grouped := responderRTT(r, h.TTL)
			if len(grouped) > 1 {
				d.line("     Odezvy podle IP (uchovaná dokončená kola):")
				for _, v := range grouped[:min(8, len(grouped))] {
					d.line(fmt.Sprintf("     %s | %d odp. | %.0f/%.1f/%.0f ms", v.IP, v.Count, v.Min, v.Avg, v.Max))
				}
				if len(grouped) > 8 {
					d.line(fmt.Sprintf("     Dalších IP: %d (viz surová data)", len(grouped)-8))
				}
			}
		}
		d.gap()
		if len(r.History) > 0 {
			d.ensure(100)
			d.line("Poslední dokončená kola: čas | stav | RTT cíle (ms)")
			for _, round := range r.History[max(0, len(r.History)-5):] {
				var rtt *float64
				for _, h := range round.Hops {
					if h.Reached {
						rtt = h.AvgMS
						break
					}
				}
				d.line(fmt.Sprintf("  %d | %s | %s | %s", round.Round, timePDF(round.At), pdfStatus(round.Status), msPDF(rtt)))
			}
		}
	}
	// Charts precede raw configuration and are based on retained data only.
	d.section("Časová historie měření")
	d.line("Časová osa vychází ze skutečných časů sond. Mezery nejsou nulová odezva.")
	d.line("Grafy: nejvýše 10 000 vzorků celé relace; mapy: posledních 60 dokončených kol.")
	charts := 0
	for _, t := range s.Targets {
		var points []plotPoint
		for _, row := range s.Samples {
			p := plotPoint{Time: row.Time}
			if e, ok := row.Values[t.ID]; ok && !e.Invalid {
				p.Time = echoTime(e, row.Time)
				p.Loss = !e.OK
				if e.OK {
					v := e.MS
					p.RTT = &v
				}
			} else {
				p.Missing = true
			}
			points = append(points, p)
		}
		if len(points) > 0 {
			d.plot(t.Label+" | "+t.IP, points, "Červená: neúspěšná sonda; šedá: neměřeno.")
			if t.ID == "cf4" {
				d.histogram(t.Label, points)
			}
			charts++
		}
	}
	for _, r := range s.DNSTraces {
		var points []plotPoint
		for _, round := range r.History {
			p := plotPoint{Time: round.At, Loss: true}
			for _, h := range round.Hops {
				if h.Reached {
					p.RTT = h.AvgMS
					p.Loss = h.Replies < hopProbes
					break
				}
			}
			points = append(points, p)
		}
		if len(points) > 0 {
			d.plot("Traceroute: "+r.Target.IP, points, "Červená: cíl nepotvrzen / částečná neodpověď.")
			d.hopMap(r)
			charts++
		}
	}
	if charts == 0 {
		d.line("Zatím není dostupná historie pro vykreslení grafů.")
	}
	if len(s.SpeedSamples) > 0 {
		d.section("Nezávislá odezva během speedtestu")
		d.line("Oddělené ICMP měření před, při a po Ookle. Zátěž vytváří speedtest.")
		d.line("Horní značky: modrá download, fialová upload, šedá ostatní fáze.")
		for _, ck := range speedObservations(s) {
			d.line(ck.Label)
			d.line(ck.Detail)
		}
		for _, t := range s.SpeedTargets {
			var points []plotPoint
			for _, r := range s.SpeedSamples {
				p := plotPoint{Time: r.Time, Phase: r.Phase}
				if e, ok := r.Values[t.ID]; ok && !e.Invalid {
					p.Time = echoTime(e, r.Time)
					p.Loss = !e.OK
					if e.OK {
						v := e.MS
						p.RTT = &v
					}
				} else {
					p.Missing = true
				}
				points = append(points, p)
			}
			if len(points) > 0 {
				d.plot(t.Label+" | "+t.IP, points, "Červená: neodpověď; šedá: neměřeno.")
			}
		}
	}
	d.section("Konfigurace a kontroly")
	if s.Config.Error != "" {
		d.line("Konfigurace: " + s.Config.Error)
	}
	for _, a := range s.Config.Adapters {
		d.line(fmt.Sprintf("Adaptér %s | %s | %s", a.Name, a.InterfaceDescription, a.LinkSpeed))
	}
	for _, i := range s.Config.Interfaces {
		d.line(fmt.Sprintf("Rozhraní %s (index %d, MTU %d): %s", i.Name, i.Index, i.MTU, strings.Join(i.Addresses, ", ")))
	}
	for _, r := range s.Config.Routes {
		d.line(fmt.Sprintf("Výchozí trasa %s: %s (index %d, metrika %d)", r.Family, r.Gateway, r.Index, r.Metric))
	}
	for _, r := range s.Config.DNS {
		d.line(fmt.Sprintf("DNS %d: %s", r.Index, strings.Join(r.Servers, ", ")))
	}
	if s.Config.Wifi != "" {
		d.line("Wi-Fi:")
		d.line(s.Config.Wifi)
	}
	d.line("Kontroly (nejvýše 100 posledních; úplnější data v ZIP):")
	for _, c := range s.Checks[max(0, len(s.Checks)-100):] {
		d.line("[" + c.Status + "] " + c.Label)
		d.line(c.Detail)
	}
	d.gap()
	d.line("Pro detailní časovou historii a jednotlivé sondy použijte ZIP report.")
	d.footer()
	d.pages = append(d.pages, d.page.String())
	return assemblePDF(d.pages)
}
func pdfStream(s string) string {
	return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(s), s)
}
func assemblePDF(pages []string) []byte {
	// Object 1 catalog, 2 pages, 3 encoding, 4 unicode, 5-7 fonts, page/stream pairs.
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "", pdfEncoding(), pdfStream(pdfUnicode())}
	for _, font := range []string{"Helvetica", "Helvetica-Bold", "Courier"} {
		objects = append(objects, fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /%s /Encoding 3 0 R /ToUnicode 4 0 R >>", font))
	}
	var kids strings.Builder
	for _, p := range pages {
		id := len(objects) + 1
		fmt.Fprintf(&kids, " %d 0 R", id)
		objects = append(objects, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 5 0 R /F2 6 0 R /F3 7 0 R >> >> /Contents %d 0 R >>", id+1), pdfStream(p))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s ] >>", len(pages), kids.String())
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := []int{0}
	for i, o := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, o := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return b.Bytes()
}

type plotPoint struct {
	Time    time.Time
	RTT     *float64
	Loss    bool
	Missing bool
	Phase   string
}

func (d *pdfLayout) plot(label string, points []plotPoint, legend string) {
	if len(points) == 0 {
		return
	}
	sort.SliceStable(points, func(i, j int) bool { return points[i].Time.Before(points[j].Time) })
	d.ensure(220)
	d.line(label)
	d.ensure(184)
	x, y, w, h := 78.0, d.y-126, 469.0, 112.0
	maxRTT := 1.0
	for _, p := range points {
		if p.RTT != nil && !math.IsNaN(*p.RTT) && !math.IsInf(*p.RTT, 0) && *p.RTT > maxRTT {
			maxRTT = *p.RTT
		}
	}
	step := math.Pow(10, math.Floor(math.Log10(maxRTT/4)))
	maxRTT = math.Ceil(maxRTT/(step*4)) * step * 4
	start, end := points[0].Time, points[len(points)-1].Time
	span := end.Sub(start).Seconds()
	if span <= 0 {
		span = 1
	}
	for i := 0; i <= 4; i++ {
		v := float64(i) / 4
		d.rect(x, y+v*h, w, .4, "0.83 0.88 0.90")
		d.text(39, y+v*h-3, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("%.1f", maxRTT*v))
	}
	d.text(39, y+h+7, 8, "F1", "0.30 0.36 0.42", "ms")
	var prevX, prevY float64
	connected := false
	for _, p := range points {
		px := x + w*p.Time.Sub(start).Seconds()/span
		if start.Equal(end) {
			px = x + w/2
		}
		if p.Phase != "" {
			color := "0.55 0.60 0.65"
			if p.Phase == "download" {
				color = "0.16 0.40 0.82"
			}
			if p.Phase == "upload" {
				color = "0.58 0.36 0.73"
			}
			d.rect(px, y+h+2, 2, 4, color)
		}
		if p.Missing {
			d.rect(px, y-8, 1.3, 5, "0.55 0.60 0.65")
		}
		if p.Loss {
			d.rect(px, y-8, 1.3, 5, "0.78 0.20 0.20")
		}
		if p.RTT == nil || math.IsNaN(*p.RTT) || math.IsInf(*p.RTT, 0) || *p.RTT < 0 {
			connected = false
			continue
		}
		py := y + h**p.RTT/maxRTT
		if connected {
			fmt.Fprintf(&d.page, "0.05 0.46 0.48 RG 0.8 w %.2f %.2f m %.2f %.2f l S\n", prevX, prevY, px, py)
		}
		d.rect(px-.5, py-.5, 1, 1, "0.05 0.46 0.48")
		prevX, prevY, connected = px, py, true
	}
	d.text(x, y-20, 8, "F1", "0.30 0.36 0.42", start.Format("02.01. 15:04:05"))
	if !start.Equal(end) {
		d.text(x+w-76, y-20, 8, "F1", "0.30 0.36 0.42", end.Format("02.01. 15:04:05"))
	}
	d.text(x, y-34, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("%s | %d vzorků", legend, len(points)))
	d.y = y - 47
}

// Each column is a completed round (not a uniform time interval).
func (d *pdfLayout) hopMap(r DNSTrace) {
	rounds := r.History
	if len(rounds) == 0 {
		return
	}
	if len(rounds) > 60 {
		rounds = rounds[len(rounds)-60:]
	}
	maxTTL := 0
	for _, round := range rounds {
		for _, hop := range round.Hops {
			if hop.TTL > maxTTL {
				maxTTL = hop.TTL
			}
		}
	}
	if maxTTL == 0 {
		return
	}
	d.ensure(float64(maxTTL)*10 + 112)
	d.line("Mapa hopů: " + r.Target.IP + " | posledních až 60 dokončených kol")
	d.line("Barvy RTT: do 20 ms zelená, 20–50 žlutá, nad 50 oranžová.")
	d.line("Červená: neodpověď; fialová: částečná; šedá: neměřeno.")
	x, w := 77.0, 469.0
	cell := w / float64(len(rounds))
	y := d.y - 8
	for ttl := 1; ttl <= maxTTL; ttl++ {
		rowY := y - float64(ttl)*10
		d.text(39, rowY+1, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("%d", ttl))
		for i, round := range rounds {
			color := "0.92 0.93 0.94"
			for _, hop := range round.Hops {
				if hop.TTL != ttl {
					continue
				}
				switch {
				case len(hop.Probes) > 0 && validProbeCount(hop) == 0:
					color = "0.92 0.93 0.94"
				case hop.Replies == 0:
					color = "0.78 0.20 0.20"
				case hop.Replies < validProbeCount(hop) || (len(hop.Probes) == 0 && hop.Replies < hopProbes):
					color = "0.58 0.36 0.73"
				case hop.AvgMS == nil:
					color = "0.92 0.93 0.94"
				case *hop.AvgMS > 50:
					color = "0.91 0.49 0.18"
				case *hop.AvgMS > 20:
					color = "0.91 0.75 0.26"
				default:
					color = "0.18 0.61 0.53"
				}
				break
			}
			d.rect(x+float64(i)*cell, rowY, max(.5, cell-.5), 8, color)
		}
	}
	d.y = y - float64(maxTTL)*10 - 15
	d.text(x, d.y, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("Kolo %d | %s", rounds[0].Round, rounds[0].At.Format("15:04:05")))
	d.text(430, d.y, 8, "F1", "0.30 0.36 0.42", fmt.Sprintf("%d | %s", rounds[len(rounds)-1].Round, rounds[len(rounds)-1].At.Format("15:04:05")))
	d.y -= 18
	d.line("Sloupce představují kola, ne stejně dlouhé časové intervaly.")
	d.line("Neodpovídající mezilehlý hop nemusí znamenat poruchu přeposílání.")
}

// Compact fixed-bin distribution for the primary reference destination. Only successful RTTs.
func (d *pdfLayout) histogram(label string, points []plotPoint) {
	limits := []float64{10, 20, 50, 100, 200, math.Inf(1)}
	names := []string{"0–10", "10–20", "20–50", "50–100", "100–200", "200+"}
	counts := make([]int, len(limits))
	n, largest := 0, 0
	for _, p := range points {
		if p.RTT == nil || *p.RTT < 0 || math.IsNaN(*p.RTT) || math.IsInf(*p.RTT, 0) {
			continue
		}
		for i, l := range limits {
			if *p.RTT < l {
				counts[i]++
				largest = max(largest, counts[i])
				n++
				break
			}
		}
	}
	if n == 0 {
		return
	}
	d.ensure(148)
	d.line("Rozdělení RTT: " + label + fmt.Sprintf(" | %d úspěšných sond", n))
	x, y := 78., d.y-80
	w := 469. / 6
	for i, c := range counts {
		height := 64 * float64(c) / float64(largest)
		d.rect(x+float64(i)*w+8, y, w-16, height, "0.18 0.61 0.53")
		d.text(x+float64(i)*w+10, y+height+3, 8, "F1", "0.30 0.36 0.42", fmt.Sprint(c))
		d.text(x+float64(i)*w+7, y-12, 8, "F1", "0.30 0.36 0.42", names[i])
	}
	d.y = y - 22
	d.line("Intervaly v ms: dolní hranice včetně, horní bez ní.")
}
