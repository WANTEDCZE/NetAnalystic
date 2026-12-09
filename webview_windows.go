package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var u32 = syscall.NewLazyDLL("user32.dll")
var k32 = syscall.NewLazyDLL("kernel32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var active *webWindow

type wPoint struct{ X, Y int32 }
type wRect struct{ Left, Top, Right, Bottom int32 }
type wMinMax struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack wPoint }
type wMessage struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             wPoint
	Private        uint32
}
type wClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}
type handler struct {
	Vtbl *[4]uintptr
	IID  guid
	refs int32
	call func(uintptr, uintptr) uintptr
}
type webWindow struct {
	app                         *App
	hwnd, controller, view, env uintptr
	url                         string
	handlers                    []*handler
	started, closedAt           time.Time
	ready, closing, saving      bool
	err                         error
	dll                         *syscall.DLL
}

func wstr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func wp(p *uint16) uintptr             { return uintptr(unsafe.Pointer(p)) }
func failed(h uintptr) bool            { return int32(h) < 0 }
func hrErr(op string, h uintptr) error { return fmt.Errorf("%s: HRESULT 0x%08X", op, uint32(h)) }
func com(p uintptr, index int, args ...uintptr) uintptr {
	if p == 0 {
		return 0x80004003
	}
	vt := *(*uintptr)(unsafe.Pointer(p))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(index)*unsafe.Sizeof(p)))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{p}, args...)...)
	return r
}

var unknown = guid{D: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
var hv = [4]uintptr{
	syscall.NewCallback(func(this, iid, out uintptr) uintptr {
		if out == 0 {
			return 0x80004003
		}
		*(*uintptr)(unsafe.Pointer(out)) = 0
		h := (*handler)(unsafe.Pointer(this))
		if iid != 0 && (*(*guid)(unsafe.Pointer(iid)) == h.IID || *(*guid)(unsafe.Pointer(iid)) == unknown) {
			*(*uintptr)(unsafe.Pointer(out)) = this
			atomic.AddInt32(&h.refs, 1)
			return 0
		}
		return 0x80004002
	}),
	syscall.NewCallback(func(this uintptr) uintptr { return uintptr(atomic.AddInt32(&(*handler)(unsafe.Pointer(this)).refs, 1)) }),
	syscall.NewCallback(func(this uintptr) uintptr {
		return uintptr(atomic.AddInt32(&(*handler)(unsafe.Pointer(this)).refs, -1))
	}),
	syscall.NewCallback(func(this, a, b uintptr) uintptr { return (*handler)(unsafe.Pointer(this)).call(a, b) }),
}

func (d *webWindow) handler(i guid, f func(uintptr, uintptr) uintptr) uintptr {
	h := &handler{Vtbl: &hv, IID: i, refs: 1, call: f}
	d.handlers = append(d.handlers, h)
	return uintptr(unsafe.Pointer(h))
}
func (d *webWindow) alert(s string) {
	u32.NewProc("MessageBoxW").Call(d.hwnd, wp(wstr(s)), wp(wstr("NetAnalystic")), 0x30)
}
func (d *webWindow) fail(e error) { d.err = e; u32.NewProc("PostMessageW").Call(d.hwnd, 0x8001, 0, 0) }
func (d *webWindow) resize() {
	if d.controller == 0 {
		return
	}
	var r wRect
	u32.NewProc("GetClientRect").Call(d.hwnd, uintptr(unsafe.Pointer(&r)))
	com(d.controller, 6, uintptr(unsafe.Pointer(&r)))
}
func stringResult(p uintptr, index int) string {
	var q *uint16
	if failed(com(p, index, uintptr(unsafe.Pointer(&q)))) || q == nil {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(wp(q))
	a := unsafe.Slice(q, 32768)
	for i, v := range a {
		if v == 0 {
			return syscall.UTF16ToString(a[:i])
		}
	}
	return ""
}
func (d *webWindow) environment(hr, env uintptr) uintptr {
	if failed(hr) || env == 0 {
		d.fail(hrErr("WebView2 environment", hr))
		return 0
	}
	if d.closing {
		return 0
	}
	d.env = env
	com(env, 1)
	h := d.handler(guid{0x6C4819F3, 0xC9B7, 0x4260, [8]byte{0x81, 0x27, 0xc9, 0xf5, 0xbd, 0xe7, 0xf6, 0x8c}}, d.controllerDone)
	r := com(env, 3, d.hwnd, h)
	if failed(r) {
		d.fail(hrErr("WebView2 controller", r))
	}
	return 0
}
func (d *webWindow) controllerDone(hr, c uintptr) uintptr {
	if failed(hr) || c == 0 {
		d.fail(hrErr("WebView2 controller", hr))
		return 0
	}
	if d.closing {
		return 0
	}
	d.controller = c
	com(c, 1)
	if r := com(c, 25, uintptr(unsafe.Pointer(&d.view))); failed(r) || d.view == 0 {
		d.fail(hrErr("WebView2 Core", r))
		return 0
	}
	v := d.view
	// Disable developer tools and context menus for this dedicated local UI.
	var settings uintptr
	if !failed(com(v, 3, uintptr(unsafe.Pointer(&settings)))) && settings != 0 {
		com(settings, 12, 0)
		com(settings, 14, 0)
		com(settings, 2)
	}
	// Permit only the private application URL (and its in-page anchors).
	nav := d.handler(guid{0x9adbe429, 0xf36d, 0x432b, [8]byte{0x9d, 0xdc, 0xf8, 0x88, 0x1f, 0xbd, 0x76, 0xe3}}, func(sender, args uintptr) uintptr {
		url := stringResult(args, 3)
		if url != d.url && !strings.HasPrefix(url, d.url+"#") {
			com(args, 8, 1)
		}
		return 0
	})
	var tok int64
	if r := com(v, 7, nav, uintptr(unsafe.Pointer(&tok))); failed(r) {
		d.fail(hrErr("Navigation guard", r))
		return 0
	}
	msg := d.handler(guid{0x57213f19, 0x00e6, 0x49fa, [8]byte{0x8e, 0x07, 0x89, 0x8e, 0xa0, 0x1e, 0xcb, 0xd2}}, func(sender, args uintptr) uintptr {
		src := stringResult(args, 3)
		if src != d.url && !strings.HasPrefix(src, d.url+"#") {
			return 0
		}
		switch stringResult(args, 5) {
		case "close":
			u32.NewProc("PostMessageW").Call(d.hwnd, 0x10, 0, 0)
		case "save-pdf":
			u32.NewProc("PostMessageW").Call(d.hwnd, 0x8002, 1, 0)
		case "save-private":
			u32.NewProc("PostMessageW").Call(d.hwnd, 0x8002, 2, 0)
		case "save-zip":
			u32.NewProc("PostMessageW").Call(d.hwnd, 0x8002, 0, 0)
		}
		return 0
	})
	if r := com(v, 34, msg, uintptr(unsafe.Pointer(&tok))); failed(r) {
		d.fail(hrErr("Report bridge", r))
		return 0
	}
	d.resize()
	com(c, 4, 1)
	if r := com(v, 5, wp(wstr(d.url))); failed(r) {
		d.fail(hrErr("Navigate", r))
		return 0
	}
	d.ready = true
	return 0
}
func (d *webWindow) close() {
	if d.closing {
		return
	}
	d.closing = true
	d.closedAt = time.Now()
	d.app.mu.Lock()
	if d.app.cancel != nil {
		d.app.cancel()
	}
	d.app.mu.Unlock()
	u32.NewProc("SetWindowTextW").Call(d.hwnd, wp(wstr("NetAnalystic 3.0 Community RC2.1 - ukončování")))
}
func wndProc(hwnd, m, w, l uintptr) uintptr {
	d := active
	if d != nil {
		switch m {
		case 3:
			if d.controller != 0 {
				com(d.controller, 23)
			}
			return 0
		case 5:
			d.resize()
			return 0
		case 0x24:
			if l != 0 {
				dpi := uintptr(96)
				if p := u32.NewProc("GetDpiForWindow"); p.Find() == nil {
					if v, _, _ := p.Call(hwnd); v != 0 {
						dpi = v
					}
				}
				// Scale the minimum window with DPI, but never exceed the available screen.
				sw, _, _ := u32.NewProc("GetSystemMetrics").Call(0)
				sh, _, _ := u32.NewProc("GetSystemMetrics").Call(1)
				(*wMinMax)(unsafe.Pointer(l)).MinTrack = wPoint{int32(min(int(580*dpi/96), int(sw)-16)), int32(min(int(540*dpi/96), int(sh)-80))}
			}
			return 0
		case 0x10:
			if !d.closing {
				d.app.mu.Lock()
				running := d.app.s.Running
				d.app.mu.Unlock()
				if running {
					r, _, _ := u32.NewProc("MessageBoxW").Call(hwnd, wp(wstr("Ukončit probíhající měření?")), wp(wstr("NetAnalystic")), 0x24)
					if r != 6 {
						return 0
					}
				}
				d.close()
			}
			return 0
		case 0x8001:
			u32.NewProc("DestroyWindow").Call(hwnd)
			return 0
		case 0x8002:
			if !d.closing {
				d.save(w)
			}
			return 0
		case 0x113:
			if d.closing {
				d.app.mu.Lock()
				running := d.app.s.Running
				d.app.mu.Unlock()
				if !running || time.Since(d.closedAt) > 15*time.Second {
					u32.NewProc("DestroyWindow").Call(hwnd)
				}
			} else if !d.ready && time.Since(d.started) > 30*time.Second {
				d.fail(fmt.Errorf("WebView2 se nepodařilo inicializovat do 30 sekund."))
			}
			return 0
		case 2:
			if d.controller != 0 {
				com(d.controller, 24)
			}
			u32.NewProc("PostQuitMessage").Call(0)
			return 0
		}
	}
	r, _, _ := u32.NewProc("DefWindowProcW").Call(hwnd, m, w, l)
	return r
}
func registryString(root syscall.Handle, key, name string) string {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(root, wstr(key), 0, 0x20019|0x200, &h) != nil {
		return ""
	}
	defer syscall.RegCloseKey(h)
	var t, n uint32
	if syscall.RegQueryValueEx(h, wstr(name), nil, &t, nil, &n) != nil || n < 2 || n > 65536 || (t != 1 && t != 2) {
		return ""
	}
	b := make([]uint16, (n+1)/2)
	if syscall.RegQueryValueEx(h, wstr(name), nil, &t, (*byte)(unsafe.Pointer(&b[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(b)
}
func runtimeDLLs() []string {
	const key = `SOFTWARE\Microsoft\EdgeUpdate\ClientState\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	var paths []string
	for _, r := range []syscall.Handle{syscall.HKEY_LOCAL_MACHINE, syscall.HKEY_CURRENT_USER} {
		if s := registryString(r, key, "EBWebView"); filepath.IsAbs(s) {
			paths = append(paths, filepath.Join(s, "EBWebView", "x64", "EmbeddedBrowserWebView.dll"))
		}
	}
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if !filepath.IsAbs(base) {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(base, "Microsoft", "EdgeWebView", "Application", "*", "EBWebView", "x64", "EmbeddedBrowserWebView.dll"))
		sort.Slice(matches, func(i, j int) bool { return versionGreater(matches[i], matches[j]) })
		paths = append(paths, matches...)
	}
	return paths
}
func versionGreater(a, b string) bool {
	version := func(s string) []string {
		return strings.Split(filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(s)))), ".")
	}
	x, y := version(a), version(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return a > b
}
func (d *webWindow) create(profile string) error {
	h := d.handler(guid{0x4e8a3389, 0xc9d8, 0x4bd2, [8]byte{0xb6, 0xb5, 0x12, 0x4f, 0xee, 0x6c, 0xc1, 0x4d}}, d.environment)
	// Optional official SDK loader (absolute executable directory). Otherwise use the installed runtime export.
	if exe, e := os.Executable(); e == nil {
		p := filepath.Join(filepath.Dir(exe), "WebView2Loader.dll")
		if _, e = os.Stat(p); e == nil {
			if dll, e := syscall.LoadDLL(p); e == nil {
				if f, e := dll.FindProc("CreateCoreWebView2EnvironmentWithOptions"); e == nil {
					d.dll = dll
					r, _, _ := f.Call(0, wp(wstr(profile)), 0, h)
					if failed(r) {
						return hrErr("WebView2Loader", r)
					}
					return nil
				}
				dll.Release()
			}
		}
	}
	for _, p := range runtimeDLLs() {
		if _, e := os.Stat(p); e != nil {
			continue
		}
		dll, e := syscall.LoadDLL(p)
		if e != nil {
			continue
		}
		f, e := dll.FindProc("CreateWebViewEnvironmentWithOptionsInternal")
		if e != nil {
			dll.Release()
			continue
		}
		d.dll = dll
		r, _, _ := f.Call(1, 0, wp(wstr(profile)), 0, h)
		if failed(r) {
			return hrErr("WebView2 runtime", r)
		}
		return nil
	}
	return fmt.Errorf("Microsoft Edge WebView2 Runtime nebyl nalezen. Nainstalujte x64 Evergreen Runtime z https://developer.microsoft.com/microsoft-edge/webview2/ a spusťte aplikaci znovu.")
}
func runWindow(a *App, url string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if failed(r) {
		return hrErr("COM", r)
	}
	defer ole.NewProc("CoUninitialize").Call()
	if p := u32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	d := &webWindow{app: a, url: url, started: time.Now()}
	active = d
	defer func() { active = nil }()
	base, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	profile := filepath.Join(base, "NetAnalystic", "WebView2")
	if e = os.MkdirAll(profile, 0700); e != nil {
		return e
	}
	inst, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
	cur, _, _ := u32.NewProc("LoadCursorW").Call(0, 32512)
	ico, _, _ := u32.NewProc("LoadIconW").Call(0, 32512)
	cls := wClass{Style: 3, Proc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cur, Icon: ico, SmallIcon: ico, Background: 16, Name: wstr("NetAnalysticWebView19")}
	cls.Size = uint32(unsafe.Sizeof(cls))
	if r, _, e := u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&cls))); r == 0 {
		return e
	}
	sw, _, _ := u32.NewProc("GetSystemMetrics").Call(0)
	sh, _, _ := u32.NewProc("GetSystemMetrics").Call(1)
	width, height := min(1280, int(sw)-40), min(900, int(sh)-90)
	hwnd, _, e := u32.NewProc("CreateWindowExW").Call(0, wp(cls.Name), wp(wstr("NetAnalystic 3.0 Community RC2.1")), 0x00cf0000, 0x80000000, 0x80000000, uintptr(width), uintptr(height), 0, 0, inst, 0)
	if hwnd == 0 {
		return e
	}
	d.hwnd = hwnd
	u32.NewProc("ShowWindow").Call(hwnd, 5)
	u32.NewProc("SetTimer").Call(hwnd, 1, 250, 0)
	if e = d.create(profile); e != nil {
		u32.NewProc("DestroyWindow").Call(hwnd)
		return e
	}
	var msg wMessage
	for {
		r, _, _ := u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
	if d.view != 0 {
		com(d.view, 2)
	}
	if d.controller != 0 {
		com(d.controller, 2)
	}
	if d.env != 0 {
		com(d.env, 2)
	}
	runtime.KeepAlive(d.handlers)
	return d.err
}
