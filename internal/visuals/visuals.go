// Package visuals manages the custom visuals of Clone Hero (highways and
// backgrounds), the background videos of songs, and merges video packs into a
// library.
package visuals

import (
	"path/filepath"
	"slices"
	"strings"
)

// Category is one kind of custom visual, as the API names it.
type Category string

const (
	Highways         Category = "highways"
	VideoBackgrounds Category = "video_backgrounds"
	ImageBackgrounds Category = "image_backgrounds"
)

// Categories lists the categories in the order they are shown.
var Categories = []Category{Highways, VideoBackgrounds, ImageBackgrounds}

const (
	KindImage = "image"
	KindVideo = "video"
)

// videoHighways is where Clone Hero reads animated highways: a folder each,
// named as the highway, with a highway.webm in it. Highways holds the images.
const (
	videoHighways = "Video Highways"
	highwayStem   = "highway"
)

var (
	imageExts  = []string{".png", ".jpg", ".jpeg", ".webp"}
	// The video backgrounds Clone Hero plays.
	videoExts  = []string{".mp4", ".webm", ".ogv", ".avi", ".mpeg"}
	folders    = map[Category]string{Highways: "Highways", VideoBackgrounds: "Video Backgrounds", ImageBackgrounds: "Image Backgrounds"}
	extensions = map[Category][]string{
		Highways:         append(slices.Clone(imageExts), ".mp4", ".webm", ".ogv"),
		VideoBackgrounds: videoExts,
		ImageBackgrounds: imageExts,
	}
	contentTypes = map[string]string{
		".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp",
		".mp4": "video/mp4", ".webm": "video/webm", ".ogv": "video/ogg", ".avi": "video/x-msvideo",
		".mpeg": "video/mpeg",
	}
)

func ext(name string) string { return strings.ToLower(filepath.Ext(name)) }

// Allowed reports whether category takes a file of this name.
func Allowed(c Category, name string) bool { return slices.Contains(extensions[c], ext(name)) }

// Kind is KindImage or KindVideo, by the extension.
func Kind(name string) string {
	if slices.Contains(imageExts, ext(name)) {
		return KindImage
	}
	return KindVideo
}

// ContentType is the type of a file of an allowed extension.
func ContentType(name string) string {
	if t := contentTypes[ext(name)]; t != "" {
		return t
	}
	return "application/octet-stream"
}
