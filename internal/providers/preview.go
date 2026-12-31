package providers

import (
	"context"
	"errors"
	"io"
)

// Previewer is a provider whose songs can be heard without downloading them.
type Previewer interface {
	Preview(ctx context.Context, providerSongID string) (Preview, error)
}

// Preview is the audio of one of a provider's songs.
type Preview struct {
	Clip   bool // Tracks is a short preview rather than the song
	Tracks []AudioTrack
}

// AudioTrack is one stream of a preview. All of them play together.
type AudioTrack struct {
	Type string // the content type
	// Open returns the audio, fetched as it is read. Close it when done.
	Open func(context.Context) io.ReadSeekCloser
}

// ErrNoSong says that the provider has no song with that ID.
var ErrNoSong = errors.New("the provider has no such song")
