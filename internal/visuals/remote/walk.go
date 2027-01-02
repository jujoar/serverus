package remote

import (
	"cmp"
	"context"
	"path"
	"slices"
	"strings"
)

// Bounds of one walk.
const (
	maxFolders = 2000
	maxFiles   = 20_000
	maxDepth   = 5
)

// Verdict is what the library says of a name.
type Verdict int

const (
	Unknown Verdict = iota // no song goes by it
	Wanted                 // a song that has no video yet
	Have                   // only songs that have one
)

// Video is the video of a wanted song.
type Video struct {
	File Node
	Name string // what the song was found by: its folder, or the file's name
	Ini  *Node  // the song.ini beside it, if any
}

// Found is what a walk for videos picked.
type Found struct {
	Videos  []Video
	Zips    []Node // a folder of whole packs holds these instead
	Present int    // names passed over because their songs have a video
}

var videoExts = []string{".mp4", ".webm", ".ogv", ".avi"}

func stem(name string) string { return strings.TrimSuffix(name, path.Ext(name)) }

type walk struct {
	tree    Tree
	want    func(name string) Verdict
	found   Found
	folders int
}

// FindVideos looks in tree for the videos of songs that want one. A folder of
// song folders is not listed one by one: once two of them turn out to hold
// nothing but a song's files, the others no song goes by are left alone.
func FindVideos(ctx context.Context, tree Tree, want func(name string) Verdict) (Found, error) {
	w := &walk{tree: tree, want: want}
	root, err := w.list(ctx, tree.Root())
	if err != nil {
		return w.found, err
	}
	for _, n := range root {
		if !n.Dir && strings.EqualFold(path.Ext(n.Name), ".zip") {
			w.found.Zips = append(w.found.Zips, n)
		}
	}
	if len(w.found.Zips) > 0 {
		return w.found, nil
	}
	return w.found, w.folder(ctx, tree.Root().Name, root, 0)
}

func (w *walk) list(ctx context.Context, dir Node) ([]Node, error) {
	if w.folders++; w.folders > maxFolders {
		return nil, ErrTooLarge
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	nodes, err := w.tree.List(ctx, dir)
	slices.SortStableFunc(nodes, func(a, b Node) int { return cmp.Compare(a.Name, b.Name) })
	return nodes, err
}

// leaf reports whether a folder holds the files of one song.
func leaf(nodes []Node) bool {
	return !slices.ContainsFunc(nodes, func(n Node) bool { return n.Dir }) &&
		slices.ContainsFunc(nodes, func(n Node) bool { return !n.Dir && strings.EqualFold(stem(n.Name), "video") })
}

func (w *walk) folder(ctx context.Context, name string, nodes []Node, depth int) error {
	w.files(name, nodes)
	if depth >= maxDepth {
		return nil
	}
	var others []Node
	for _, n := range nodes {
		if !n.Dir {
			continue
		}
		switch w.want(n.Name) {
		case Have:
			w.found.Present++
		case Wanted:
			if err := w.enter(ctx, n, depth); err != nil {
				return err
			}
		default:
			others = append(others, n)
		}
	}
	leaves := 0
	for _, n := range others {
		inside, err := w.list(ctx, n)
		if err != nil {
			return err
		}
		if leaf(inside) {
			if leaves++; leaves >= 2 && !w.tree.Local() {
				break
			}
		}
		if err := w.folder(ctx, n.Name, inside, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (w *walk) enter(ctx context.Context, dir Node, depth int) error {
	inside, err := w.list(ctx, dir)
	if err != nil {
		return err
	}
	return w.folder(ctx, dir.Name, inside, depth+1)
}

// files takes the videos of one folder: "video.*" goes by the folder's name, any
// other by its own.
func (w *walk) files(folder string, nodes []Node) {
	var ini *Node
	var own []Node // video.*, the preferred kind first
	for i, n := range nodes {
		switch {
		case n.Dir:
		case strings.EqualFold(n.Name, "song.ini"):
			ini = &nodes[i]
		case !slices.Contains(videoExts, strings.ToLower(path.Ext(n.Name))):
		case strings.EqualFold(stem(n.Name), "video"):
			own = append(own, n)
		default:
			w.take(Video{File: n, Name: stem(n.Name)})
		}
	}
	if len(own) > 0 {
		best := slices.MinFunc(own, func(a, b Node) int {
			return slices.Index(videoExts, strings.ToLower(path.Ext(a.Name))) -
				slices.Index(videoExts, strings.ToLower(path.Ext(b.Name)))
		})
		w.take(Video{File: best, Name: folder, Ini: ini})
	}
}

func (w *walk) take(v Video) {
	switch w.want(v.Name) {
	case Wanted:
		if len(w.found.Videos) < maxFiles {
			w.found.Videos = append(w.found.Videos, v)
		}
	case Have:
		w.found.Present++
	}
}

// File is a file of a walk over everything, with the folder that holds it.
type File struct {
	Node
	Folder string
}

// FindFiles lists every file of tree.
func FindFiles(ctx context.Context, tree Tree) ([]File, error) {
	w := &walk{tree: tree}
	var found []File
	var visit func(dir Node, depth int) error
	visit = func(dir Node, depth int) error {
		nodes, err := w.list(ctx, dir)
		if err != nil {
			return err
		}
		for _, n := range nodes {
			switch {
			case n.Dir && depth < maxDepth:
				if err := visit(n, depth+1); err != nil {
					return err
				}
			case !n.Dir:
				if len(found) == maxFiles {
					return ErrTooLarge
				}
				found = append(found, File{n, dir.Name})
			}
		}
		return nil
	}
	return found, visit(tree.Root(), 0)
}
