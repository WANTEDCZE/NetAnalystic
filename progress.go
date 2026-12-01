package main

import (
	"encoding/json"
	"strings"
)

// Partial Ookla events are separate from the final reportable result.
type SpeedProgress struct {
	Stage          string   `json:"stage"`
	Fraction       *float64 `json:"fraction,omitempty"`
	Download       *float64 `json:"download_mbps,omitempty"`
	Upload         *float64 `json:"upload_mbps,omitempty"`
	Ping           *float64 `json:"ping_ms,omitempty"`
	Jitter         *float64 `json:"jitter_ms,omitempty"`
	DownloadLoaded *float64 `json:"download_loaded_ms,omitempty"`
	UploadLoaded   *float64 `json:"upload_loaded_ms,omitempty"`
	Server         string   `json:"server,omitempty"`
	ISP            string   `json:"isp,omitempty"`
}

type progressPhase struct {
	Bandwidth *float64 `json:"bandwidth"`
	Progress  *float64 `json:"progress"`
	Latency   struct {
		IQM *float64 `json:"iqm"`
	} `json:"latency"`
}

func updateSpeedProgress(p SpeedProgress, line []byte) (SpeedProgress, bool) {
	var ev struct {
		Type   string `json:"type"`
		Server struct {
			Name     string
			Location string
			Country  string
		} `json:"server"`
		ISP  string `json:"isp"`
		Ping struct {
			Latency  *float64 `json:"latency"`
			Jitter   *float64 `json:"jitter"`
			Progress *float64 `json:"progress"`
		} `json:"ping"`
		Download progressPhase `json:"download"`
		Upload   progressPhase `json:"upload"`
	}
	if json.Unmarshal(line, &ev) != nil {
		return p, false
	}
	set := func(dst **float64, v *float64) {
		if v != nil && *v >= 0 {
			*dst = v
		}
	}
	rate := func(dst **float64, v *float64) {
		if v != nil && *v >= 0 {
			x := *v * 8 / 1e6
			*dst = &x
		}
	}
	var fraction *float64
	switch ev.Type {
	case "testStart":
		p.Stage = "server"
		p.Server = strings.Trim(strings.Join([]string{ev.Server.Name, ev.Server.Location, ev.Server.Country}, ", "), ", ")
		p.ISP = ev.ISP
	case "ping":
		p.Stage = "ping"
		fraction = ev.Ping.Progress
		set(&p.Ping, ev.Ping.Latency)
		set(&p.Jitter, ev.Ping.Jitter)
	case "download":
		p.Stage = "download"
		fraction = ev.Download.Progress
		rate(&p.Download, ev.Download.Bandwidth)
		set(&p.DownloadLoaded, ev.Download.Latency.IQM)
	case "upload":
		p.Stage = "upload"
		fraction = ev.Upload.Progress
		rate(&p.Upload, ev.Upload.Bandwidth)
		set(&p.UploadLoaded, ev.Upload.Latency.IQM)
	default:
		return p, false
	}
	p.Fraction = nil
	if fraction != nil && *fraction >= 0 && *fraction <= 1 {
		p.Fraction = fraction
	}
	return p, true
}
