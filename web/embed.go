// Package web embeds the built UI.
package web

import (
	"embed"
	"io/fs"
)

// dist is the output of "npm run build". Only .gitkeep is committed, so that Go
// builds without it; "all:" is what embeds that file.
//
//go:embed all:dist
var dist embed.FS

// Dist is the built UI, without index.html if it was not built before Go was.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a valid path
	}
	return sub
}
