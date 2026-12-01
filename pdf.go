package main

// Minimal, dependency-free PDF writer. Uses standard PDF fonts and a Czech
// glyph encoding; no font binaries or external converters are required.
import (
	"bytes"
	"fmt"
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
	d.text(36, 815, 16, "F2", "1 1 1", "NetAnalystic 2.1")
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
	d.line("Začátek: " + timePDF(s.Started))
	d.line("Konec:   " + timePDF(s.Ended))
	d.line("Stav:    " + s.Phase)
	if s.Running {
		d.line("Průběžný snímek: měření ještě probíhá.")
	}
	d.line(fmt.Sprintf("Vzorky: %d / %d | interval: %d s | IPv6: %s", len(s.Samples), s.SampleCount, s.Settings.Interval, choose(s.Settings.IPv6, "ano", "ne")))
	d.line("Statistiky cílů: nejvýše 10 000 posledních vzorků. Hop statistiky: celá relace.")
	d.line("ICMP bez odpovědi nemusí znamenat ztrátu přeposílaného provozu.")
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
		d.ensure(35)
		d.line(label)
		if st.Received > 0 {
			d.line(fmt.Sprintf("  Odp. %d/%d | bez odp. %.1f %% | min/prům/max %.1f/%.1f/%.1f ms | jitter %s ms", st.Received, st.Sent, st.Loss, st.Min, st.Avg, st.Max, statMS(st.Jitter, st.JitterPairs > 0)))
		} else {
			d.line(fmt.Sprintf("  Odp. %d/%d | bez odp. %.1f %% | RTT —", st.Received, st.Sent, st.Loss))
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
		}
		d.gap()
		if len(r.History) > 0 {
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
