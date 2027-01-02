package server

import (
	"context"
	"errors"
	"io"
	"os"

	"serverus/internal/diskspace"
	"serverus/internal/downloader"
	"serverus/internal/visuals"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/remote"
	"serverus/internal/visuals/sheets"
)

// A job of a shared folder stays cancellable to its end: every file is put in
// place whole, and a cancel stops before the next one.

// maxFailures in a row end a folder job: the host has had enough of us.
const maxFailures = 3

// folderBatch downloads the files of a folder one after another, reporting the bytes
// of all of them together.
type folderBatch struct {
	s      *server
	run    downloader.Run
	done   int64
	total  int64 // 0 if any size is unknown
	failed int
}

func newFolderBatch(s *server, run downloader.Run, nodes []remote.Node) *folderBatch {
	b := &folderBatch{s: s, run: run}
	for _, n := range nodes {
		if n.Size < 0 {
			return &folderBatch{s: s, run: run}
		}
		b.total += n.Size
	}
	return b
}

// fetch opens one file of the folder.
func (b *folderBatch) fetch(ctx context.Context, tree remote.Tree, node remote.Node, limit int64) (*remoteFile, error) {
	return b.s.fetchFrom(ctx, openNode(tree, node), node.Name, limit, func(done, _ int64) {
		b.run.Progress(b.done+done, b.total)
	})
}

// save fetches one file into a temporary one in dir.
func (b *folderBatch) save(ctx context.Context, tree remote.Tree, node remote.Node, dir, kind string, limit int64) (string, error) {
	file, err := b.fetch(ctx, tree, node, limit)
	if err != nil {
		return "", err
	}
	defer file.close()
	if err := roomOn(dir, file.size); err != nil {
		return "", err
	}
	visuals.Sweep(dir, kind)
	tmp, size, err := visuals.WriteTemp(dir, kind, file)
	b.done += size
	return tmp, err
}

// check counts the outcome of one file; an error ends the job.
func (b *folderBatch) check(ctx context.Context, err error, result *catalogResult) error {
	switch {
	case err == nil:
		b.failed = 0
		return nil
	case ctx.Err() != nil || diskspace.IsDiskFull(err) || errors.Is(err, mega.ErrQuota):
		return err
	}
	result.Failed++
	b.s.logger.Warn("catalog file failed", "err", err)
	if b.failed++; b.failed >= maxFailures {
		return err
	}
	return nil
}

// ended fails a job of which nothing worked.
func ended(last error, result *catalogResult) error {
	if result.Added == 0 && result.Failed > 0 {
		return last
	}
	return nil
}

// runFolderVisual adds the highways, or the backgrounds, of a shared folder
// that the Custom folder does not have yet.
func (s *server) runFolderVisual(ctx context.Context, title, link string, highway bool, root string, run downloader.Run, result *catalogResult) error {
	tree, err := s.openFolder(ctx, link)
	if err != nil {
		return err
	}
	files, err := remote.FindFiles(ctx, tree)
	if err != nil {
		return err
	}
	type wanted struct {
		node     remote.Node
		category visuals.Category
		name     string
	}
	var list []wanted
	var nodes []remote.Node
	for _, f := range files {
		name := visuals.FolderName(highway, f.Folder, title, f.Name)
		category, ok := visuals.CategoryFor(highway, name)
		switch {
		case !ok:
		case visuals.Has(root, category, name):
			result.Present++
		default:
			list, nodes = append(list, wanted{f.Node, category, name}), append(nodes, f.Node)
		}
	}
	if len(list) == 0 && result.Present == 0 {
		return visuals.ErrType
	}
	b, last := newFolderBatch(s, run, nodes), error(nil)
	for _, w := range list {
		err := func() error {
			file, err := b.fetch(ctx, tree, w.node, maxVisualUpload)
			if err != nil {
				return err
			}
			defer file.close()
			if err := roomOn(root, file.size); err != nil {
				return err
			}
			counted := &counter{r: file}
			_, err = visuals.Save(root, w.category, w.name, counted)
			b.done += counted.n
			if err == nil {
				result.Added++
			}
			return err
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

type counter struct {
	r io.Reader
	n int64
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// runFolder dispatches a job whose link is a shared folder.
func (s *server) runFolder(ctx context.Context, title string, job catalogJob, run downloader.Run, result *catalogResult) error {
	if job.Target == sheets.TargetPack {
		return s.runFolderPack(ctx, job, run, result)
	}
	root := s.customDir()
	if root == "" {
		return catalogError("custom_missing")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	return s.runFolderVisual(ctx, title, job.URL, job.Target == sheets.TargetHighway, root, run, result)
}
