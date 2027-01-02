package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"serverus/internal/db"
	"serverus/internal/downloader"
	"serverus/internal/visuals/sheets"
)

// catalogProvider marks the queue entries of the catalog, which are not charts.
const catalogProvider = "catalog"

// targetVideo is a timecode's video; the other targets are those of the sheets.
const targetVideo = "video"

// catalogJob is what a queued catalog download is to do. It is kept with the
// queue entry, so that it outlasts a refresh of the sheet and can be retried.
type catalogJob struct {
	Target string `json:"target"`
	URL    string `json:"url"`
	SongID int64  `json:"song_id,omitempty"`
	Path   string `json:"path,omitempty"` // of that song, which must not have moved
	Offset *int   `json:"offset,omitempty"`
}

// needsSongs reports whether a target writes into the songs folder, which a
// read-only node does not.
func needsSongs(target string) bool { return target == sheets.TargetPack || target == targetVideo }

// planCatalogJob turns an entry into a job, writing the error response for one
// that cannot be downloaded. chosen is the target of a link the sheet does not
// say the use of.
func (s *server) planCatalogJob(ctx context.Context, w http.ResponseWriter, item sheets.Item, chosen string) (catalogJob, bool) {
	job := catalogJob{Target: item.Target, URL: item.URL}
	refuse := func(status int, code, message string) (catalogJob, bool) {
		writeErrorCode(w, status, code, message)
		return job, false
	}
	host, _ := sheets.Classify(item.URL)
	switch {
	case item.Kind == sheets.KindTimecode:
		job.Target = targetVideo
	case job.Target == "" && (chosen == sheets.TargetPack || chosen == sheets.TargetHighway || chosen == sheets.TargetBackground):
		job.Target = chosen
	case job.Target == "":
		return refuse(http.StatusBadRequest, "catalog_target", "say what the file is for")
	}
	fromYouTube := host == sheets.HostYouTube && (job.Target == targetVideo || job.Target == sheets.TargetBackground)
	switch {
	case !fromYouTube && (!sheets.Fetchable(item.URL) || job.Target == targetVideo && sheets.IsFolder(item.URL)):
		return refuse(http.StatusConflict, "catalog_manual", "this has to be downloaded by hand")
	case needsSongs(job.Target) && s.readOnly():
		return refuse(http.StatusForbidden, "read_only_node", "this node is read-only: edit songs on a read-write node")
	}
	if job.Target != targetVideo {
		return job, true
	}
	library, songs, err := s.catalogLibrary(ctx)
	if err != nil {
		internalError(w, err)
		return job, false
	}
	song, _, ok := library.Find(item.Artist, item.Title, item.Charter)
	switch {
	case !ok:
		return refuse(http.StatusConflict, "catalog_no_song", "the song is not in the library")
	case !song.Folder:
		return refuse(http.StatusConflict, "video_sng", ".sng packages cannot take a video file")
	}
	for _, stored := range songs {
		if stored.ID == song.ID {
			job.SongID, job.Path, job.Offset = stored.ID, stored.FilePath, item.Offset
		}
	}
	return job, true
}

// downloadCatalogItem queues one entry of the catalog.
func (s *server) downloadCatalogItem(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	var req struct {
		Target string `json:"target"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if s.worker == nil {
		writeError(w, http.StatusServiceUnavailable, "downloads unavailable")
		return
	}
	row, found, err := s.store.CatalogItem(r.Context(), r.PathValue("itemId"))
	if err != nil {
		internalError(w, err)
		return
	}
	var item sheets.Item
	if !found || json.Unmarshal([]byte(row.Data), &item) != nil {
		writeErrorCode(w, http.StatusNotFound, "catalog_gone", "that entry is no longer in the catalog")
		return
	}
	job, ok := s.planCatalogJob(r.Context(), w, item, req.Target)
	if !ok {
		return
	}
	meta, err := json.Marshal(job)
	if err != nil {
		internalError(w, err)
		return
	}
	s.queueCatalog(w, r, db.Download{ProviderSongID: item.ID, Title: item.Title, Artist: item.Artist,
		Charter: item.Charter, Meta: string(meta)})
}

// queueCatalog adds a catalog download. Without Meta, as on a retry, the queue
// takes that of the earlier download of the same entry.
func (s *server) queueCatalog(w http.ResponseWriter, r *http.Request, d db.Download) {
	d.GameID, d.ProviderID, d.Downchart = "clone-hero", catalogProvider, false
	added, err := s.worker.Enqueue(r.Context(), d)
	switch {
	case errors.Is(err, downloader.ErrAlreadyQueued):
		writeErrorCode(w, http.StatusConflict, "catalog_queued", err.Error())
	case err != nil:
		internalError(w, err)
	default:
		s.writeDownload(w, r.Context(), http.StatusAccepted, added)
	}
}
