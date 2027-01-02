package server

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"serverus/internal/diskspace"
	"serverus/internal/visuals"
)

// uploadReader starts reading a multipart upload as it arrives, writing the
// error response if it is not one. See uploadHeader.
func uploadReader(w http.ResponseWriter, r *http.Request, limit int64) (*multipart.Reader, bool) {
	if r.Header.Get(uploadHeader) == "" {
		writeError(w, http.StatusForbidden, "missing "+uploadHeader+" header")
		return nil, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	parts, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected a multipart upload")
		return nil, false
	}
	return parts, true
}

// roomFor refuses an upload that would not fit on the drive of dir.
func roomFor(w http.ResponseWriter, r *http.Request, dir string) bool {
	if r.ContentLength <= 0 {
		return true
	}
	// A drive whose free space is unknown is tried: a full one still fails.
	if err := checkSpace(dir, uint64(r.ContentLength)); errors.Is(err, diskspace.ErrInsufficientSpace) {
		writeErrorCode(w, http.StatusInsufficientStorage, "visual_disk_full", err.Error())
		return false
	}
	return true
}

// filePart is the next part that holds a file.
func filePart(w http.ResponseWriter, parts *multipart.Reader) (*multipart.Part, bool) {
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "no file in the upload")
			return nil, false
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "the upload was cut short")
			return nil, false
		}
		if part.FileName() != "" {
			return part, true
		}
	}
}

func (s *server) writeUploadError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, visuals.ErrType):
		writeErrorCode(w, http.StatusBadRequest, "visual_type", err.Error())
	case errors.Is(err, visuals.ErrEmpty):
		writeErrorCode(w, http.StatusBadRequest, "visual_empty", err.Error())
	case errors.As(err, &tooLarge):
		writeErrorCode(w, http.StatusRequestEntityTooLarge, "visual_too_large", err.Error())
	case diskspace.IsDiskFull(err):
		writeErrorCode(w, http.StatusInsufficientStorage, "visual_disk_full", err.Error())
	case errors.Is(err, io.ErrUnexpectedEOF):
		writeError(w, http.StatusBadRequest, "the upload was cut short")
	default:
		internalError(w, err)
	}
}
