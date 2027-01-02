package ytdlp

import (
	"encoding/hex"
	"path"
	"strings"
)

func isSum(s string) bool {
	raw, err := hex.DecodeString(s)
	return err == nil && len(raw) == 32
}

// findSum returns the SHA-256 of name in a release's checksum file: "hash  name"
// lines, as of yt-dlp, or a PowerShell Get-FileHash listing, as Deno publishes
// for Windows.
func findSum(sums []byte, name string) (string, bool) {
	var hash, file string
	for line := range strings.Lines(strings.TrimPrefix(string(sums), "\ufeff")) {
		line = strings.TrimSpace(line)
		if fields := strings.Fields(line); len(fields) == 2 && isSum(fields[0]) && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), true
		}
		if key, value, ok := strings.Cut(line, ":"); ok {
			switch strings.TrimSpace(key) {
			case "Hash":
				hash = strings.TrimSpace(value)
			case "Path":
				file = path.Base(strings.ReplaceAll(strings.TrimSpace(value), `\`, "/"))
			}
		}
	}
	if isSum(hash) && file == name {
		return strings.ToLower(hash), true
	}
	return "", false
}
