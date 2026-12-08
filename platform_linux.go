package main

import (
	"context"
	"fmt"
	"os/exec"
)

func ping(ip string, ttl byte, timeout uint32, size int, df bool) Echo {
	return Echo{Error: "Windows ICMP unavailable on Linux", Invalid: true}
}
func platformConfig(ctx context.Context) (Config, error) {
	return Config{}, fmt.Errorf("Windows configuration unavailable on Linux")
}
func wifiInfo(ctx context.Context) string            { return "Windows only" }
func routeRaw(ctx context.Context, ip string) string { return "Windows only" }
func openBrowser(url string) error                   { fmt.Println(url); return nil }
func notifyError(msg string)                         { fmt.Println(msg) }

func hidden(ctx context.Context, exe string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, exe, args...)
}

func runWindow(a *App, url string) error { fmt.Println(url); select {} }

func speedPreflight(ctx context.Context) []Check {
	return []Check{{ID: "speed-preflight", Label: "Podmínky speedtestu", Status: "info", Detail: "Dostupné pouze na Windows."}}
}
