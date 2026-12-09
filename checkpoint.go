package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

const checkpointInterval = 30 * time.Second

// A checkpoint is a readable, explicitly incomplete archive, never a resumed live run.
func checkpointState(s State, at time.Time, final bool) State {
	s.AutoSaved = true
	s.SavedAt = &at
	s.ArchiveError = ""
	s.Running = false
	if !final {
		s.Recovered = true
		s.Ended = at
		s.Cancelled = true
		s.Stopped = false
		s.SpeedProgress = nil
		s.Phase = "Obnovený checkpoint – neúplné měření"
	} else {
		s.Recovered = false
	}
	s.Events = nil
	return s
}

func (a *App) writeCheckpoint(dir string) error {
	var s State
	if err := json.Unmarshal(a.snapshot(), &s); err != nil {
		return err
	}
	if s.Started.IsZero() || s.Demo || !s.Settings.AutoArchive {
		return fmt.Errorf("Automatické ukládání není povoleno")
	}
	at := time.Now()
	s = checkpointState(s, at, false)
	err := saveArchive(dir, s)
	a.edit(func(live *State) {
		if !live.Started.Equal(s.Started) {
			return
		}
		if err != nil {
			live.ArchiveError = err.Error()
			return
		}
		live.SavedAt = &at
		live.AutoSaved = true
		live.ArchiveError = ""
	})
	return err
}

func (a *App) checkpointLoop(ctx context.Context, dir string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.mu.Lock()
			ready := a.s.SampleCount > 0
			a.mu.Unlock()
			if ready {
				_ = a.writeCheckpoint(dir)
			}
		}
	}
}
