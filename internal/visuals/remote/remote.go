// Package remote reads shared folders of file hosts and picks out of them what
// Serverus has a place for, so that nothing else is downloaded.
package remote

import (
	"context"
	"errors"
	"io"
)

// Errors of shared folders, whatever their host.
var (
	ErrGone = errors.New("the shared folder or file is no longer there")
	ErrList = errors.New("the shared folder could not be listed")
	// ErrTooLarge means more folders or files than is believable.
	ErrTooLarge = errors.New("the shared folder is too large")
)

// Node is a file or a folder of a shared folder.
type Node struct {
	ID   string // as its host names it
	Name string
	Dir  bool
	Size int64 // -1 where the host does not say
}

// Tree is a shared folder of a host.
type Tree interface {
	// Root is the folder that was shared.
	Root() Node
	List(ctx context.Context, dir Node) ([]Node, error)
	// Open streams a file. size is -1 if unknown.
	Open(ctx context.Context, file Node) (body io.ReadCloser, size int64, err error)
	// Local reports that listing costs no requests, so that a walk may list
	// every folder.
	Local() bool
}
