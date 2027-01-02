package server

import (
	"context"
	"io"

	"serverus/internal/visuals/drive"
	"serverus/internal/visuals/mega"
	"serverus/internal/visuals/remote"
)

// opened is a catalog file as its host hands it over.
type opened struct {
	body io.ReadCloser
	size int64 // -1 if unknown
	name string
}

type opener func(ctx context.Context) (opened, error)

// openLink opens a link to one file: a MEGA file is decrypted as it arrives,
// anything else is downloaded as it is, following Google Drive's confirmation.
func (s *server) openLink(link string) opener {
	return func(ctx context.Context) (opened, error) {
		if l, ok := mega.Parse(link); ok {
			file, err := s.mega.Open(ctx, l)
			if err != nil {
				return opened{}, err
			}
			return opened{file.Body, file.Size, file.Name}, nil
		}
		file, err := s.files.Open(ctx, link)
		if err != nil {
			return opened{}, err
		}
		return opened{file.Body, file.Size, file.Name}, nil
	}
}

// openNode opens one file of a shared folder.
func openNode(tree remote.Tree, node remote.Node) opener {
	return func(ctx context.Context) (opened, error) {
		body, size, err := tree.Open(ctx, node)
		if err != nil {
			return opened{}, err
		}
		return opened{body, size, node.Name}, nil
	}
}

// openFolder reads the shared folder a link names.
func (s *server) openFolder(ctx context.Context, link string) (remote.Tree, error) {
	if l, ok := mega.Parse(link); ok {
		folder, err := s.mega.Folder(ctx, l)
		if err != nil {
			return nil, err
		}
		return folder, nil
	}
	if ref, ok := drive.Parse(link); ok {
		return drive.New(ref, s.files), nil
	}
	return nil, catalogError("catalog_manual")
}
