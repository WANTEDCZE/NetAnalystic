package main

import (
	"context"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCheckpointRecovery(t *testing.T) {
	dir := t.TempDir()
	s := demoState()
	s.Demo = false
	s.Running = true
	s.Ended = time.Time{}
	s.Settings.AutoArchive = true
	a := &App{s: s}
	if err := a.writeCheckpoint(dir); err != nil {
		t.Fatal(err)
	}
	id := archiveName(s)
	got, err := readArchive(dir, id)
	if err != nil || !got.Recovered || got.Running || got.SampleCount != 120 || !got.Cancelled || got.SavedAt == nil {
		t.Fatalf("invalid checkpoint: %v", err)
	}
	if !strings.Contains(got.Phase, "neúplné") {
		t.Fatal(got.Phase)
	}
	if !a.s.Running || a.s.SavedAt == nil || a.s.Recovered {
		t.Fatal("live run changed")
	}
	rows, err := listArchives(dir)
	if err != nil || len(rows) != 1 || !rows[0].Recovered {
		t.Fatal(rows, err)
	}
	s.Ended = time.Now()
	s.Running = false
	s.Phase = "Dokončeno"
	if err := saveArchive(dir, checkpointState(s, time.Now(), true)); err != nil {
		t.Fatal(err)
	}
	got, err = readArchive(dir, id)
	if err != nil || got.Recovered || !got.AutoSaved || got.Phase != "Dokončeno" {
		t.Fatal(err, got.Phase)
	}
}
func TestCheckpointOptInAndLoop(t *testing.T) {
	dir := t.TempDir()
	s := demoState()
	s.Demo = false
	s.Running = true
	a := &App{s: s}
	if err := a.writeCheckpoint(dir); err == nil {
		t.Fatal("saved without opt-in")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 0 {
		t.Fatal(files)
	}
	a.s.Settings.AutoArchive = true
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); a.checkpointLoop(ctx, dir, 5*time.Millisecond) }()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		a.mu.Lock()
		saved := a.s.SavedAt != nil
		a.mu.Unlock()
		if saved {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if a.s.SavedAt == nil {
		t.Fatal("no checkpoint")
	}
	if err := a.writeCheckpoint(dir + "/" + archiveName(s) + ".json"); err == nil {
		t.Fatal("expected error")
	}
	if a.s.ArchiveError == "" || a.s.SavedAt == nil {
		t.Fatal("save error hidden")
	}
}
func TestEventTarget(t *testing.T) {
	s := demoState()
	found := false
	for _, ev := range networkEvents(s) {
		if ev.Title == "ICMP bez odpovědi" {
			found = true
			if ev.TargetID != "cf4" {
				t.Fatal(ev)
			}
			match := false
			for _, p := range s.Samples {
				if p.Time.Equal(ev.At) {
					match = true
				}
			}
			if !match {
				t.Fatal(ev)
			}
		}
	}
	if !found {
		t.Fatal("no event")
	}
}

func TestFinalCheckpointOnCancellation(t *testing.T) {
	// Cancel before any external network operations; use platform config stubs on Linux.
	if runtime.GOOS != "linux" {
		t.Skip("Linux integration")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	settings := Settings{AutoArchive: true, Interval: 2, Minutes: 5}
	s := State{Version: version, Settings: settings, Running: true, Started: time.Now(), Routes: map[string]string{}}
	a := &App{s: s}
	a.run(ctx, settings, false)
	dir, err := archiveDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := readArchive(dir, archiveName(s))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Cancelled || got.Recovered || got.Running || !got.AutoSaved || a.s.Running || a.s.ArchiveError != "" {
		t.Fatal("wrong final state")
	}
}
