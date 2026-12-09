package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var cd32 = syscall.NewLazyDLL("comdlg32.dll")

type saveDialog struct {
	Size                      uint32
	Owner, Instance           uintptr
	Filter, CustomFilter      *uint16
	MaxCustom, FilterIndex    uint32
	File                      *uint16
	MaxFile                   uint32
	FileTitle                 *uint16
	MaxTitle                  uint32
	InitialDir, Title         *uint16
	Flags                     uint32
	FileOffset, FileExtension uint16
	DefExt                    *uint16
	CustData, Hook            uintptr
	TemplateName              *uint16
	Reserved                  uintptr
	Reserved2, FlagsEx        uint32
}

func (d *webWindow) save(kind uintptr) {
	if d.saving {
		return
	}
	d.saving = true
	defer func() { d.saving = false }()
	d.app.mu.Lock()
	started := !d.app.s.Started.IsZero()
	d.app.mu.Unlock()
	if !started {
		d.alert("Nejprve spusťte test.")
		return
	}
	ext, descr := "zip", "ZIP report"
	if kind == 1 {
		ext, descr = "pdf", "PDF report"
	}
	if kind == 2 {
		ext, descr = "json", "Souhrn bez identifikátorů"
	}
	f := make([]uint16, 32768)
	copy(f, syscall.StringToUTF16("NetAnalystic-report-"+time.Now().Format("20060102-150405")+"."+ext))
	filter := append(syscall.StringToUTF16(descr+" (*."+ext+")"), syscall.StringToUTF16("*."+ext)...)
	filter = append(filter, 0)
	of := saveDialog{Owner: d.hwnd, Filter: &filter[0], FilterIndex: 1, File: &f[0], MaxFile: uint32(len(f)), Title: wstr("Uložit diagnostický report"), Flags: 0x00080000 | 0x2 | 0x4 | 0x800 | 0x200000, DefExt: wstr(ext)}
	of.Size = uint32(unsafe.Sizeof(of))
	ret, _, _ := cd32.NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&of)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(f)
	if ret == 0 {
		if e, _, _ := cd32.NewProc("CommDlgExtendedError").Call(); e != 0 {
			d.alert(fmt.Sprintf("Dialog uložení: chyba %d", e))
		}
		return
	}
	path := syscall.UTF16ToString(f)
	raw := d.app.snapshot()
	var data []byte
	if kind == 1 {
		var s State
		_ = json.Unmarshal(raw, &s)
		data = pdfReport(s)
	} else if kind == 2 {
		var s State
		_ = json.Unmarshal(raw, &s)
		data = privateSummary(s)
	} else {
		data = report(raw)
	}
	if e := os.WriteFile(path, data, 0600); e != nil {
		d.alert(e.Error())
		return
	}
	d.alert("Report uložen:\n" + path)
}
