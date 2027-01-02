package sheets

import (
	"net/url"
	"slices"
	"strings"
)

// Sites where people talk, give or get tools: a link there is a contact, not
// something to download.
var socialHosts = []string{"twitter.com", "x.com", "reddit.com", "redd.it", "discord.com", "discord.gg",
	"twitch.tv", "facebook.com", "instagram.com", "tiktok.com", "patreon.com", "ko-fi.com", "paypal.com",
	"paypal.me", "4kdownload.com", "customscreators.com", "steamcommunity.com"}

// social reports whether a link is of such a site, or a YouTube channel.
func social(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if slices.ContainsFunc(socialHosts, func(d string) bool { return host == d || strings.HasSuffix(host, "."+d) }) {
		return true
	}
	if host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") {
		for _, prefix := range []string{"/@", "/c/", "/channel/", "/user/"} {
			if strings.HasPrefix(u.Path, prefix) {
				return true
			}
		}
	}
	return false
}
