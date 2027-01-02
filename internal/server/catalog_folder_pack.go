package server

import (
	"context"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"serverus/internal/downloader"
	"serverus/internal/visuals"
	"serverus/internal/visuals/remote"
)

// runFolderPack downloads, from a shared folder of song videos, those of songs
// the library has without one, and nothing else. A folder of whole packs is
// downloaded pack by pack and merged the same way.
func (s *server) runFolderPack(ctx context.Context, job catalogJob, run downloader.Run, result *catalogResult) error {
	root := s.songsDirs()["clone-hero"]
	if root == "" {
		return catalogError("song_changed")
	}
	tree, err := s.openFolder(ctx, job.URL)
	if err != nil {
		return err
	}
	songs, hasVideo, err := s.packSongs(ctx, root)
	if err != nil {
		return err
	}
	names := visuals.NewNames(songs)
	have := map[int64]bool{}
	for _, song := range songs {
		have[song.ID] = hasVideo(song)
	}
	// lacking are the songs of a name that have no video yet.
	lacking := func(name string) []visuals.LibrarySong {
		return slices.DeleteFunc(names.Find(name), func(s visuals.LibrarySong) bool { return have[s.ID] })
	}
	found, err := remote.FindVideos(ctx, tree, func(name string) remote.Verdict {
		switch {
		case len(lacking(name)) > 0:
			return remote.Wanted
		case len(names.Find(name)) > 0:
			return remote.Have
		}
		return remote.Unknown
	})
	switch {
	case err != nil:
		return err
	case len(found.Zips) > 0:
		return s.runZipSet(ctx, tree, found.Zips, root, run, result)
	case len(found.Videos) == 0 && found.Present == 0:
		return catalogError("catalog_no_match")
	}
	result.Skipped = found.Present
	nodes := make([]remote.Node, len(found.Videos))
	for i, v := range found.Videos {
		nodes[i] = v.File
	}
	b, last := newFolderBatch(s, run, nodes), error(nil)
	for _, v := range found.Videos {
		targets := lacking(v.Name)
		if len(targets) == 0 { // another video of the folder was this song's
			continue
		}
		err := s.folderVideo(ctx, b, tree, v, root, targets, result)
		if err != nil {
			last = err
		} else {
			for _, song := range targets {
				have[song.ID] = true
			}
		}
		if err := b.check(ctx, err, result); err != nil {
			return err
		}
	}
	return ended(last, result)
}

// folderVideo downloads one video and gives it to the copies of its song.
func (s *server) folderVideo(ctx context.Context, b *folderBatch, tree remote.Tree, v remote.Video, root string,
	targets []visuals.LibrarySong, result *catalogResult) error {
	name, err := visuals.SongVideoName(strings.ToLower("video" + path.Ext(v.File.Name)))
	if err != nil {
		return err
	}
	tmp, err := b.save(ctx, tree, v.File, root, "video", maxVideoUpload)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // gone already once moved into a song
	offset := startOfNode(ctx, tree, v.Ini)
	for i, target := range targets {
		song, ok, err := s.store.GetSong(ctx, target.ID)
		if err != nil || !ok || song.FilePath != target.Path {
			return errSongChanged
		}
		file := tmp
		if i < len(targets)-1 { // the last one takes the download itself
			if file, err = copyTemp(root, tmp); err != nil {
				return err
			}
			defer os.Remove(file)
		}
		if err := s.installCatalogVideo(context.WithoutCancel(ctx), root, song, file, name, offset); err != nil {
			return err
		}
		result.Added++
		s.triggerSync()
	}
	return nil
}

func copyTemp(dir, from string) (string, error) {
	source, err := os.Open(from)
	if err != nil {
		return "", err
	}
	defer source.Close()
	tmp, _, err := visuals.WriteTemp(dir, "video", source)
	return tmp, err
}

// startOfNode reads video_start_time from the song.ini beside a video.
func startOfNode(ctx context.Context, tree remote.Tree, ini *remote.Node) *int {
	if ini == nil {
		return nil
	}
	body, _, err := tree.Open(ctx, *ini)
	if err != nil {
		return nil // the video is still worth having
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, 64<<10))
	if err != nil {
		return nil
	}
	return visuals.StartOf(data)
}

// runZipSet downloads the packs of a folder and merges each.
func (s *server) runZipSet(ctx context.Context, tree remote.Tree, zips []remote.Node, root string,
	run downloader.Run, result *catalogResult) error {
	b, last := newFolderBatch(s, run, zips), error(nil)
	for _, node := range zips {
		err := func() error {
			tmp, err := b.save(ctx, tree, node, root, "merge", maxPackUpload)
			if err != nil {
				return err
			}
			defer os.Remove(tmp) // already gone once merged
			return s.mergePack(ctx, tmp, node.Name, root, result)
		}()
		if err != nil {
			last = err
		}
		if err := b.check(ctx, err, result); err != nil {
			return err
		}
	}
	return ended(last, result)
}
