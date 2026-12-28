package server

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseSSID(t *testing.T) {
	const connected = "    Name                   : Wi-Fi\r\n    State                  : connected\r\n" +
		"    AP BSSID               : aa:bb:cc:dd:ee:ff\r\n    BSSID                  : 11:22:33:44:55:66\r\n" +
		"    SSID                   : Peach's Castle: 5G\r\n"
	for output, want := range map[string]string{
		connected:                                  "Peach's Castle: 5G",
		"    BSSID : 11:22:33:44:55:66\r\n":        "",
		"    State : disconnected\r\n":             "",
		"    SSID                   : \r\n":        "",
		"    SSID                   : Caf\x82\r\n": "",
		"There is no wireless interface.":          "",
	} {
		if got := parseSSID(output); got != want {
			t.Errorf("parseSSID(%q) = %q, want %q", output, got, want)
		}
	}
}

func TestSuggestNames(t *testing.T) {
	for _, c := range []struct{ host, ssid, node, network string }{
		{"Bowser Jr", "Castle", "Serverus Node - Bowser Jr", "Serverus on Castle"},
		{"Bowser Jr", "", "Serverus Node - Bowser Jr", "Serverus - Bowser Jr"},
		{"", "", "Serverus Node", "My Clone Hero Network"},
		{"", "Castle", "Serverus Node", "Serverus on Castle"},
	} {
		if node, network := suggestNames(c.host, c.ssid); node != c.node || network != c.network {
			t.Errorf("suggestNames(%q, %q) = %q, %q", c.host, c.ssid, node, network)
		}
	}
	node, network := suggestNames(strings.Repeat("é", 80), "")
	if utf8.RuneCountInString(node) != maxNameRunes || utf8.RuneCountInString(network) != maxNameRunes {
		t.Errorf("not clipped: %q, %q", node, network)
	}
}
