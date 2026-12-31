package server

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ssidTimeout keeps the setup page from waiting on netsh.
const ssidTimeout = 500 * time.Millisecond

const defaultNetworkName = "My Clone Hero Network"

// wifiSSID is the name of the connected Wi-Fi on Windows, or empty: elsewhere,
// on Ethernet, or if netsh fails, is not permitted or takes too long.
func wifiSSID(ctx context.Context) string {
	if runtime.GOOS != "windows" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, ssidTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "netsh", "wlan", "show", "interfaces")
	cmd.WaitDelay = 100 * time.Millisecond
	noConsole(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return parseSSID(string(out))
}

// parseSSID returns the value of the "SSID : name" line, not of BSSID lines.
func parseSSID(output string) string {
	for line := range strings.Lines(output) {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "SSID" {
			continue
		}
		// netsh writes in the console code page, which may not be UTF-8.
		if value = strings.TrimSpace(value); value != "" && utf8.ValidString(value) {
			return value
		}
	}
	return ""
}

// suggestNames proposes names for a new node and network.
func suggestNames(host, ssid string) (node, network string) {
	host, ssid = strings.TrimSpace(host), strings.TrimSpace(ssid)
	node, network = "Serverus Node", defaultNetworkName
	if host != "" {
		node, network = "Serverus Node - "+host, "Serverus - "+host
	}
	if ssid != "" {
		network = "Serverus on " + ssid
	}
	return clipName(node), clipName(network)
}

// clipName makes a suggestion that validName accepts.
func clipName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if runes := []rune(name); len(runes) > maxNameRunes {
		name = string(runes[:maxNameRunes])
	}
	return strings.TrimSpace(name)
}
