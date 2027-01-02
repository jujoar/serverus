package server

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"serverus/internal/visuals"
)

// routes registers the API. Each path also gets a method-less pattern that
// catches other methods, so that the 405 is JSON.
func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	allowed := map[string][]string{} // by path
	handle := func(method, path string, h http.HandlerFunc) {
		mux.HandleFunc(method+" "+path, h)
		if method == http.MethodGet {
			method = "GET, HEAD"
		}
		allowed[path] = append(allowed[path], method)
	}

	handle("GET", "/api/health", s.health)
	handle("GET", "/api/config/status", s.configStatus)
	handle("POST", "/api/setup", s.setup)
	handle("GET", "/api/setup/defaults", s.localSetup(s.setupDefaults))
	handle("POST", "/api/setup/browse-folder", s.localSetup(s.browseFolder))
	handle("POST", "/api/setup/create-network", s.createNetwork)
	handle("POST", "/api/setup/join-network", s.joinNetwork)
	handle("POST", "/api/auth/login", s.rateLimit(newRateLimiter(10, time.Minute), s.login))
	handle("POST", "/api/auth/logout", s.logout)
	handle("GET", "/api/auth/me", s.RequireAuth(s.me))
	handle("POST", "/api/auth/password", s.rateLimit(newRateLimiter(10, time.Minute), s.RequireAuth(s.changePassword)))
	handle("GET", "/api/me/preferences", s.RequireAuth(s.getPreferences))
	handle("PATCH", "/api/me/preferences", s.RequireAuth(s.updatePreferences))
	handle("POST", "/api/auth/register", s.rateLimit(newRateLimiter(5, 10*time.Minute), s.register))
	handle("GET", "/api/account-requests", s.RequireAdmin(s.listAccountRequests))
	handle("POST", "/api/account-requests/{requestId}/approve", s.RequireAdmin(s.approveAccountRequest))
	handle("POST", "/api/account-requests/{requestId}/deny", s.RequireAdmin(s.denyAccountRequest))
	handle("POST", "/api/account-requests/{requestId}/revoke", s.RequireAdmin(s.revokeAccountRequest))
	handle("GET", "/api/users", s.RequireAdmin(s.listUsers))
	handle("POST", "/api/users", s.RequireAdmin(s.createUser))
	handle("PATCH", "/api/users/{userId}", s.RequireAdmin(s.updateUser))
	handle("DELETE", "/api/users/{userId}", s.RequireAdmin(s.deleteUser))

	handle("POST", "/api/setup/request-join", s.requestJoin)
	handle("GET", "/api/setup/request-join/status", s.requestJoinStatus)
	handle("POST", "/api/setup/request-join/cancel", s.cancelRequestJoin)
	handle("POST", "/api/mesh/join-requests", s.rateLimit(newRateLimiter(5, 10*time.Minute), s.createJoinRequest))
	handle("GET", "/api/mesh/join-requests", s.RequireAdmin(s.listJoinRequests))
	handle("POST", "/api/mesh/join-requests/{id}/reveal", s.rateLimit(newRateLimiter(5, 10*time.Minute), s.revealJoinRequest))
	handle("DELETE", "/api/mesh/join-requests/{id}", s.rateLimit(newRateLimiter(10, 10*time.Minute), s.cancelJoinRequest))
	// Polled every 2s while a device waits.
	handle("GET", "/api/mesh/join-requests/{id}", s.rateLimit(newRateLimiter(120, time.Minute), s.joinRequestStatus))
	handle("POST", "/api/mesh/join-requests/{id}/approve", s.RequireAdmin(s.reviewJoinRequest(true)))
	handle("POST", "/api/mesh/join-requests/{id}/deny", s.RequireAdmin(s.reviewJoinRequest(false)))
	handle("GET", "/api/mesh/ping", s.RequirePeerAuth(s.meshPing))
	handle("GET", "/api/mesh/state", s.RequirePeerAuth(s.meshState))
	handle("GET", "/api/mesh/songs/download", s.RequirePeerAuth(s.meshDownload))
	handle("GET", "/api/mesh/media", s.RequirePeerAuth(s.meshMedia))
	handle("GET", "/api/mesh/media/file", s.RequirePeerAuth(s.meshMediaFile))
	handle("GET", "/api/mesh/status", s.RequireAuth(s.meshStatus))
	handle("POST", "/api/mesh/sync", s.RequireAdmin(s.meshSync))
	handle("POST", "/api/mesh/latency", s.RequireAdmin(s.meshLatency))
	handle("POST", "/api/mesh/bulk-deletes/{id}/confirm", s.RequireAdmin(s.resolveBulkDelete(true)))
	handle("POST", "/api/mesh/bulk-deletes/{id}/cancel", s.RequireAdmin(s.resolveBulkDelete(false)))
	handle("GET", "/api/mesh/discover", s.meshDiscover)
	handle("GET", "/api/mesh/info", s.RequireAdmin(s.meshInfo))
	handle("PATCH", "/api/mesh/settings", s.RequireAdmin(s.meshSettings))
	handle("POST", "/api/mesh/peers", s.RequireAdmin(s.addPeer))
	handle("DELETE", "/api/mesh/peers", s.RequireAdmin(s.removePeer))

	handle("POST", "/api/ui/touch-keyboard", s.touchKeyboard)
	handle("GET", "/api/access-urls", s.RequireAuth(s.accessURLs))
	handle("GET", "/api/node/launch-mode", s.RequireAdmin(s.getLaunchMode))
	handle("PATCH", "/api/node/launch-mode", s.RequireAdmin(s.setLaunchMode))
	handle("POST", "/api/node/launch-mode/apply", s.RequireAdmin(s.applyLaunchMode))
	handle("GET", "/api/node/delete-mode", s.RequireAdmin(s.getDeleteMode))
	handle("PATCH", "/api/node/delete-mode", s.RequireAdmin(s.setDeleteMode))
	handle("GET", "/api/node/sources", s.RequireAuth(s.getSources))
	handle("PATCH", "/api/node/sources", s.RequireAdmin(s.setSources))
	handle("GET", "/api/node/score-data", s.RequireAdmin(s.getScoreData))
	handle("PATCH", "/api/node/score-data", s.RequireAdmin(s.setScoreData))
	handle("GET", "/api/node/yarg-scores", s.RequireAdmin(s.getYargScores))
	handle("PATCH", "/api/node/yarg-scores", s.RequireAdmin(s.setYargScores))
	handle("GET", "/api/node/setlists-folder", s.RequireAdmin(s.getSetlistsFolder))
	handle("PATCH", "/api/node/setlists-folder", s.RequireAdmin(s.setSetlistsFolder))
	handle("GET", "/api/node/custom-folder", s.RequireAdmin(s.getCustomFolder))
	handle("PATCH", "/api/node/custom-folder", s.RequireAdmin(s.setCustomFolder))
	handle("GET", "/api/node/media-sync", s.RequireAdmin(s.getMediaSync))
	handle("PATCH", "/api/node/media-sync", s.RequireAdmin(s.setMediaSync))

	handle("GET", "/api/visuals", s.RequireAuth(s.listVisuals))
	handle("GET", "/api/visuals/file/{category}/{name}", s.RequireAuth(s.visualFile))
	// A route per category: a {category} wildcard would clash with merge-zip.
	for _, c := range visuals.Categories {
		handle("POST", "/api/visuals/"+string(c), s.RequireAdmin(s.uploadVisual(c)))
		handle("DELETE", "/api/visuals/"+string(c)+"/{name}", s.RequireAdmin(s.deleteVisual(c)))
	}
	handle("POST", "/api/visuals/merge-zip/preview", s.RequireAdmin(s.previewMerge))
	handle("POST", "/api/visuals/merge-zip/apply", s.RequireAdmin(s.applyMerge))
	handle("GET", "/api/visuals/merge-zip/status", s.RequireAdmin(s.mergeStatus))
	handle("DELETE", "/api/visuals/merge-zip", s.RequireAdmin(s.discardMerge))
	handle("GET", "/api/visuals/catalog", s.RequireAuth(s.listCatalog))
	handle("POST", "/api/visuals/catalog/sheets", s.RequireAdmin(s.addCatalogSheet))
	handle("DELETE", "/api/visuals/catalog/sheets/{sheetId}", s.RequireAdmin(s.deleteCatalogSheet))
	handle("POST", "/api/visuals/catalog/refresh", s.RequireAdmin(s.refreshCatalog))
	handle("POST", "/api/visuals/catalog/items/{itemId}/download", s.RequireAdmin(s.downloadCatalogItem))
	handle("GET", "/api/visuals/tools/status", s.RequireAdmin(s.withTools(s.toolsStatus)))
	handle("POST", "/api/visuals/tools/install", s.RequireAdmin(s.withTools(s.installTools(false))))
	handle("POST", "/api/visuals/tools/update", s.RequireAdmin(s.withTools(s.installTools(true))))
	handle("DELETE", "/api/visuals/tools", s.RequireAdmin(s.withTools(s.removeTools)))
	handle("POST", "/api/songs/{id}/video", s.RequireAdmin(s.putSongVideo))
	handle("DELETE", "/api/songs/{id}/video", s.RequireAdmin(s.deleteSongVideo))
	handle("PATCH", "/api/songs/{id}/video-offset", s.RequireAdmin(s.setVideoOffset))

	handle("GET", "/api/node/yarg", s.RequireAdmin(s.getYarg))
	handle("PATCH", "/api/node/yarg", s.RequireAdmin(s.setYarg))
	handle("GET", "/api/launcher/status", s.RequireAdmin(s.getLauncher))
	handle("POST", "/api/launcher/launch", s.RequireAdmin(s.launchGame))
	handle("POST", "/api/launcher/scan", s.RequireAdmin(s.getLauncher))
	handle("PATCH", "/api/launcher/settings", s.RequireAdmin(s.setLauncher))
	handle("GET", "/api/node/version", s.RequireAuth(s.nodeVersion))
	handle("GET", "/api/node/update", s.RequireAdmin(s.withUpdater(s.getUpdate)))
	handle("PATCH", "/api/node/update", s.RequireAdmin(s.withUpdater(s.setAutoUpdateCheck)))
	handle("POST", "/api/node/update/check", s.RequireAdmin(s.withUpdater(s.checkUpdate)))
	handle("POST", "/api/node/update/install", s.RequireAdmin(s.withUpdater(s.installUpdate)))

	handle("GET", "/api/notifications", s.RequireAuth(s.listNotifications))
	handle("POST", "/api/notifications/{id}/read", s.RequireAuth(s.readNotification))
	handle("POST", "/api/notifications/read-all", s.RequireAuth(s.readAllNotifications))

	const game = "/api/games/{gameId}"
	handle("GET", game+"/manifest", s.RequireAuth(s.manifest))
	handle("DELETE", game+"/songs/{songId}", s.RequireAdmin(s.deleteSong))
	handle("GET", game+"/songs/{songId}/ini", s.RequireAdmin(s.getSongIni))
	handle("PATCH", game+"/songs/{songId}/ini", s.RequireAdmin(s.patchSongIni))
	handle("POST", game+"/songs/{songId}/move", s.RequireAdmin(s.moveSong))
	handle("GET", game+"/songs/{songId}/downchart", s.RequireAdmin(s.inspectDownchart))
	handle("POST", game+"/songs/{songId}/downchart", s.RequireAdmin(s.generateDownchart))
	handle("GET", game+"/doctor", s.RequireAdmin(s.doctorScan))
	handle("POST", game+"/doctor/delete", s.RequireAdmin(s.doctorDelete))
	handle("GET", game+"/songs/{songId}/download", s.RequireAuth(s.download))
	handle("GET", game+"/songs/{songId}/art", s.RequireAuth(s.songArt))
	handle("GET", game+"/scores", s.RequireAuth(s.scoreSummaries))
	handle("GET", game+"/scores/recent", s.RequireAuth(s.recentScores))
	handle("GET", game+"/songs/{songId}/scores", s.RequireAuth(s.songScores))
	handle("GET", game+"/songs/{songId}/audio", s.RequireAuth(s.songAudio))
	handle("GET", game+"/songs/{songId}/audio/{track}", s.RequireAuth(s.songTrack))
	handle("GET", game+"/previews/{songId}", s.RequireAuth(s.previewAudio))
	handle("GET", game+"/previews/{songId}/{track}", s.RequireAuth(s.previewTrack))
	handle("POST", game+"/rescan", s.RequireAdmin(s.rescan))
	handle("GET", game+"/scan-status", s.RequireAuth(s.scanStatus))
	handle("GET", game+"/search", s.RequireAuth(s.search))
	handle("GET", game+"/downloads", s.RequireAuth(s.listDownloads))
	handle("POST", game+"/downloads", s.RequireAdmin(s.enqueueDownload))
	handle("POST", game+"/batch-downloads", s.RequireAdmin(s.enqueueBatch))
	handle("POST", game+"/library/import", s.RequireAdmin(s.importCharts))
	handle("POST", game+"/spotify/playlist", s.RequireAdmin(s.spotifyPlaylist))
	handle("POST", game+"/spotify/match", s.RequireAdmin(s.spotifyMatch))
	handle("GET", game+"/downloads/{downloadId}", s.RequireAuth(s.getDownload))
	handle("POST", game+"/downloads/{downloadId}/cancel", s.RequireAuth(s.cancelDownload))
	handle("GET", game+"/requests", s.RequireAuth(s.listRequests))
	handle("POST", game+"/requests", s.RequireAuth(s.createRequest))
	handle("POST", game+"/requests/{requestId}/approve", s.RequireAdmin(s.approveRequest))
	handle("POST", game+"/requests/{requestId}/deny", s.RequireAdmin(s.denyRequest))
	handle("POST", game+"/requests/{requestId}/revoke", s.RequireAdmin(s.revokeRequest))
	handle("GET", game+"/plays", s.RequireAuth(s.listPlays))
	handle("GET", game+"/setlists", s.RequireAuth(s.listSetlists))
	handle("POST", game+"/setlists", s.setlistEdit(s.createSetlist))
	handle("GET", game+"/setlists/{setlistId}", s.RequireAuth(s.getSetlist))
	handle("PATCH", game+"/setlists/{setlistId}", s.setlistEdit(s.renameSetlist))
	handle("DELETE", game+"/setlists/{setlistId}", s.setlistEdit(s.deleteSetlist))
	handle("POST", game+"/setlists/{setlistId}/songs", s.setlistEdit(s.addSetlistSong))
	handle("PUT", game+"/setlists/{setlistId}/items", s.setlistEdit(s.setSetlistItems))
	handle("POST", game+"/setlists/{setlistId}/file", s.setlistEdit(s.resolveSetlistFile))
	// Not below setlists/, where it would clash with a setlist's ID.
	handle("POST", game+"/setlist-import", s.setlistEdit(s.importSetlists))
	handle("POST", game+"/plays", s.RequireAuth(s.recordPlay))

	for path, methods := range allowed {
		slices.Sort(methods)
		allow := strings.Join(methods, ", ")
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})
	}
	mux.HandleFunc("/", s.fallback)
	return mux
}
