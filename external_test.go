package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOoklaJSON(t *testing.T) {
	raw := `{"type":"result","ping":{"latency":8.2,"jitter":1.1},"download":{"bandwidth":62500000,"bytes":300000000,"elapsed":5000,"latency":{"iqm":22}},"upload":{"bandwidth":12500000,"bytes":60000000,"elapsed":4900,"latency":{"iqm":50}},"packetLoss":0,"isp":"Example ISP","server":{"id":42,"name":"Example","location":"Praha","country":"Czech Republic"},"result":{"url":"https://www.speedtest.net/result/c/example"}}`
	sp, e := parseOokla([]byte(raw))
	if e != nil || sp.Download.Mbps != 500 || sp.Upload.Mbps != 100 || sp.ServerID != 42 || !strings.Contains(sp.Server, "Praha") || *sp.Upload.LoadedMS != 50 || *sp.PacketLoss != 0 {
		t.Fatalf("%+v %v", sp, e)
	}
	for _, b := range []string{`{}`, `{"type":"result"}`, `not json`} {
		if _, e := parseOokla([]byte(b)); e == nil {
			t.Fatal("accepted invalid result")
		}
	}
}

func TestEmbeddedOokla(t *testing.T) {
	p, cleanup, err := extractOokla()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "c73c4ac2a7cdc48829fe0f9d7ec91ca41c8b434490d4eb3205aad69c7aa3b921" {
		t.Fatal("embedded binary changed")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(p), "speedtest.md")); err != nil {
		t.Fatal(err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(p)); !os.IsNotExist(err) {
		t.Fatal("temp dir remains", err)
	}
}
func TestOoklaBanner(t *testing.T) {
	raw := "License acceptance recorded. Continuing.\r\n" + `{"type":"result","ping":{"latency":10},"download":{"bandwidth":1000000},"upload":{"bandwidth":500000}}` + "\r\n"
	s, err := parseOoklaOutput([]byte(raw))
	if err != nil || s.Download.Mbps != 8 || s.Upload.Mbps != 4 {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := parseOoklaOutput([]byte("failed\n{}")); err == nil {
		t.Fatal("invalid output accepted")
	}
}

func TestLiveOoklaProgress(t *testing.T) {
	p := SpeedProgress{Stage: "server"}
	for _, line := range []string{
		`{"type":"testStart","server":{"name":"Example","location":"Praha","country":"CZ"},"isp":"ISP"}`,
		`{"type":"ping","ping":{"latency":8.2,"jitter":1.1,"progress":0.5}}`,
		`{"type":"download","download":{"bandwidth":62500000,"progress":0.75,"latency":{"iqm":22}}}`,
		`{"type":"upload","upload":{"bandwidth":12500000,"progress":0.25,"latency":{"iqm":50}}}`,
	} {
		next, ok := updateSpeedProgress(p, []byte(line))
		if !ok {
			t.Fatal(line)
		}
		p = next
	}
	if p.Stage != "upload" || *p.Fraction != 0.25 || *p.Download != 500 || *p.Upload != 100 || *p.Ping != 8.2 || *p.Jitter != 1.1 || *p.UploadLoaded != 50 || *p.DownloadLoaded != 22 || !strings.Contains(p.Server, "Praha") {
		t.Fatalf("%+v", p)
	}
	if _, ok := updateSpeedProgress(p, []byte(`{"type":"result"}`)); ok {
		t.Fatal("result accepted as progress")
	}
	p, _ = updateSpeedProgress(p, []byte(`{"type":"upload","upload":{"progress":2}}`))
	if p.Fraction != nil {
		t.Fatal("invalid progress")
	}
}
