package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var dll = syscall.NewLazyDLL("iphlpapi.dll")
var create4 = dll.NewProc("IcmpCreateFile")
var create6 = dll.NewProc("Icmp6CreateFile")
var closeICMP = dll.NewProc("IcmpCloseHandle")
var echo4 = dll.NewProc("IcmpSendEcho")
var echo6 = dll.NewProc("Icmp6SendEcho2")

type ipOptions struct {
	TTL, TOS, Flags, Size byte
	Data                  uintptr
}

func ping(ip string, ttl byte, timeout uint32, size int, df bool) Echo {
	addr, zone, _ := strings.Cut(ip, "%")
	a := net.ParseIP(addr)
	if a == nil {
		return Echo{Error: "invalid IP", Invalid: true}
	}
	payload := make([]byte, size)
	for i := range payload {
		payload[i] = byte(i)
	}
	if size == 0 {
		payload = make([]byte, 1)
	}
	reply := make([]byte, size+512)
	opt := ipOptions{TTL: ttl}
	if df {
		opt.Flags = 2
	}
	var h, n uintptr
	var err error
	var status, ms uint32
	var from string
	if v4 := a.To4(); v4 != nil {
		h, _, err = create4.Call()
		if h == ^uintptr(0) || h == 0 {
			return Echo{Error: fmt.Sprint(err), Invalid: true}
		}
		defer closeICMP.Call(h)
		n, _, err = echo4.Call(h, uintptr(binary.LittleEndian.Uint32(v4)), uintptr(unsafe.Pointer(&payload[0])), uintptr(size), uintptr(unsafe.Pointer(&opt)), uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)), uintptr(timeout))
		if n != 0 {
			status = binary.LittleEndian.Uint32(reply[4:8])
			ms = binary.LittleEndian.Uint32(reply[8:12])
			from = net.IP(reply[:4]).String()
		}
	} else {
		h, _, err = create6.Call()
		if h == ^uintptr(0) || h == 0 {
			return Echo{Error: fmt.Sprint(err), Invalid: true}
		}
		defer closeICMP.Call(h)
		var src, dst [28]byte
		binary.LittleEndian.PutUint16(src[:2], 23)
		binary.LittleEndian.PutUint16(dst[:2], 23)
		copy(dst[8:24], a.To16())
		z, _ := strconv.Atoi(zone)
		if z == 0 && zone != "" {
			if i, e := net.InterfaceByName(zone); e == nil {
				z = i.Index
			}
		}
		binary.LittleEndian.PutUint32(dst[24:], uint32(z))
		// ICMPv6 uses the Windows 32-bit IP_OPTION_INFORMATION layout even on x64.
		var opt6 [8]byte
		opt6[0] = ttl
		n, _, err = echo6.Call(h, 0, 0, 0, uintptr(unsafe.Pointer(&src[0])), uintptr(unsafe.Pointer(&dst[0])), uintptr(unsafe.Pointer(&payload[0])), uintptr(size), uintptr(unsafe.Pointer(&opt6[0])), uintptr(unsafe.Pointer(&reply[0])), uintptr(len(reply)), uintptr(timeout))
		if n != 0 {
			status = binary.LittleEndian.Uint32(reply[28:32])
			ms = binary.LittleEndian.Uint32(reply[32:36])
			from = net.IP(reply[8:24]).String()
		}
	}
	if n == 0 {
		code, _ := err.(syscall.Errno)
		// IP_STATUS codes indicate network/probe outcomes; Win32 local errors are not packet loss.
		return Echo{Error: fmt.Sprint(err), Status: uint32(code), Invalid: code < 11000 || code >= 12000 || code == 11006 || code == 11050}
	}
	return Echo{OK: status == 0, MS: float64(ms), From: from, Status: status, Error: statusText(status)}
}
func statusText(s uint32) string {
	if s == 0 {
		return ""
	}
	return fmt.Sprintf("ICMP %d", s)
}
func hidden(ctx context.Context, exe string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, exe, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}
func ps(ctx context.Context, script string) ([]byte, error) {
	u := utf16.Encode([]rune("[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false); $ErrorActionPreference='Stop'; " + script))
	b := make([]byte, len(u)*2)
	for i, x := range u {
		binary.LittleEndian.PutUint16(b[i*2:], x)
	}
	return hidden(ctx, "powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b)).Output()
}
func platformConfig(ctx context.Context) (Config, error) {
	b, e := ps(ctx, `$a=@(Get-NetAdapter -IncludeHidden | Select-Object Name,InterfaceDescription,ifIndex,Status,LinkSpeed,MediaType); $r=@(Get-NetRoute | Where-Object {$_.DestinationPrefix -in @('0.0.0.0/0','::/0')} | ForEach-Object {$i=Get-NetIPInterface -InterfaceIndex $_.InterfaceIndex -AddressFamily $_.AddressFamily -ErrorAction SilentlyContinue; [pscustomobject]@{family=[string]$_.AddressFamily; index=$_.InterfaceIndex; gateway=$_.NextHop; metric=([int]$_.RouteMetric+[int]$i.InterfaceMetric)}}); $d=@(Get-DnsClientServerAddress | ForEach-Object {[pscustomobject]@{index=$_.InterfaceIndex; servers=@($_.ServerAddresses)}}); $s=@(Get-NetAdapterStatistics -ErrorAction SilentlyContinue | Select-Object Name,ReceivedPacketErrors,OutboundPacketErrors,ReceivedDiscardedPackets,OutboundDiscardedPackets); [pscustomobject]@{adapters=$a; routes=$r; dns=$d; counters=$s} | ConvertTo-Json -Depth 6 -Compress`)
	var c Config
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	return c, nil
}
func wifiInfo(ctx context.Context) string {
	b, e := ps(ctx, `netsh wlan show interfaces | Out-String`)
	if e != nil {
		return e.Error()
	}
	return strings.TrimSpace(string(b))
}
func routeRaw(ctx context.Context, ip string) string {
	flag := "-4"
	if strings.Contains(ip, ":") {
		flag = "-6"
	}
	b, e := ps(ctx, fmt.Sprintf(`tracert.exe -d %s -h 20 -w 700 '%s' | Out-String`, flag, ip))
	if e != nil {
		return string(b) + "\n" + e.Error()
	}
	return string(b)
}
func openBrowser(url string) error {
	p := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	op, _ := syscall.UTF16PtrFromString("open")
	u, _ := syscall.UTF16PtrFromString(url)
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(u)), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("ShellExecute: %d", r)
	}
	return nil
}
func notifyError(msg string) {
	p := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	a, _ := syscall.UTF16PtrFromString(msg)
	b, _ := syscall.UTF16PtrFromString("NetAnalystic")
	p.Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 0x10)
}

// Query Windows counters in one PowerShell process. Elapsed time is measured by Stopwatch.
func speedPreflight(ctx context.Context) []Check {
	c, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	b, e := ps(c, `$a=@(Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object {$_.Status -eq 'Up'}); $x=@{}; foreach($i in $a){$s=Get-NetAdapterStatistics -Name $i.Name -ErrorAction SilentlyContinue; if($null -ne $s){$x[$i.Name]=@($s.ReceivedBytes,$s.SentBytes,$s.ReceivedPacketErrors,$s.OutboundPacketErrors)}}; $sw=[Diagnostics.Stopwatch]::StartNew(); Start-Sleep -Milliseconds 1500; $r=@(foreach($i in $a){$s=Get-NetAdapterStatistics -Name $i.Name -ErrorAction SilentlyContinue; if($null -ne $s -and $x.ContainsKey($i.Name)){ $old=$x[$i.Name]; [pscustomobject]@{name=$i.Name;link=$i.LinkSpeed;seconds=$sw.Elapsed.TotalSeconds;rx=([double]$s.ReceivedBytes-[double]$old[0]);tx=([double]$s.SentBytes-[double]$old[1]);errors=([double]$s.ReceivedPacketErrors-[double]$old[2]+[double]$s.OutboundPacketErrors-[double]$old[3])}}}); ConvertTo-Json -InputObject $r -Compress`)
	if e != nil {
		return []Check{{ID: "speed-preflight", Label: "Podmínky speedtestu", Status: "info", Detail: "Statistiky adaptérů se nepodařilo načíst: " + e.Error()}}
	}
	var rows []struct {
		Name, Link              string
		Seconds, Rx, Tx, Errors float64
	}
	if json.Unmarshal(b, &rows) != nil || len(rows) == 0 {
		return []Check{{ID: "speed-preflight", Label: "Podmínky speedtestu", Status: "info", Detail: "Nejsou dostupné počitadla aktivních fyzických adaptérů."}}
	}
	var out []Check
	for _, r := range rows {
		if r.Seconds <= 0 || r.Rx < 0 || r.Tx < 0 || r.Errors < 0 {
			continue
		}
		rx, tx := r.Rx*8/1e6/r.Seconds, r.Tx*8/1e6/r.Seconds
		st := "info"
		detail := fmt.Sprintf("Linka %s; před měřením příjem %.2f Mb/s, odesílání %.2f Mb/s, přírůstek chyb %.0f. Jde o krátký snímek všech přenosů adaptéru.", r.Link, rx, tx, r.Errors)
		if rx > 5 || tx > 5 || r.Errors > 0 {
			st = "warn"
			detail += " Jiný provoz nebo chyby mohou ovlivnit výsledek; limit 5 Mb/s je orientační."
		}
		out = append(out, Check{ID: "speed-preflight", Label: "Podmínky měření · " + r.Name, Status: st, Detail: detail})
	}
	return out
}
