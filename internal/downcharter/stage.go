package downcharter

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// tempPrefix matches scanner.TempPrefix, so scans ignore unfinished output.
const tempPrefix = ".serverus-"

// Change is one rewritten notes file.
type Change struct {
	Name              string
	Original, Updated []byte
	Counts            []Count
}

// Result holds the generated output; nothing has been written yet.
type Result struct {
	Kind    string
	Changes []Change // empty if there is nothing to generate
	path    string
}

// Generate computes the missing levels of a song (only those in want, all of
// them if want is nil). It only reads.
func Generate(songPath string, want []Level) (*Result, error) {
	src, err := load(songPath)
	if err != nil {
		return nil, err
	}
	return src.generate(songPath, want)
}

// generate is Generate for notes files already read.
func (src *source) generate(songPath string, want []Level) (*Result, error) {
	r := &Result{Kind: src.kind, path: songPath}
	for _, f := range src.files {
		out, counts, err := rewrite(f.name, f.data, src.opts, want)
		if err != nil {
			return nil, err
		}
		if out != nil {
			r.Changes = append(r.Changes, Change{f.name, f.data, out, counts})
		}
	}
	return r, nil
}

type stagedFile struct {
	temp, target string
	original     []byte // to undo a partial commit; nil for a .sng
}

// Staged is output written to temporary files, ready to replace the song.
type Staged struct{ files []stagedFile }

// Stage writes the output to temporary files in tmpDir, which must be on the
// song's volume and outside the song folder; empty means the song's parent.
// Call Commit or Discard afterwards.
func (r *Result) Stage(tmpDir string) (s *Staged, err error) {
	if tmpDir == "" {
		tmpDir = filepath.Dir(filepath.Clean(r.path))
	}
	s = &Staged{}
	defer func() {
		if err != nil {
			s.Discard()
			s = nil
		}
	}()
	if r.Kind == KindSng {
		if len(r.Changes) > 0 {
			err = s.stageSng(r, tmpDir)
		}
		return s, err
	}
	for _, c := range r.Changes {
		target := filepath.Join(r.path, c.Name)
		err = s.add(tmpDir, target, c.Original, func(w io.Writer) error {
			_, err := w.Write(c.Updated)
			return err
		})
		if err != nil {
			return s, err
		}
	}
	return s, nil
}

func (s *Staged) stageSng(r *Result, tmpDir string) error {
	f, err := os.Open(r.path)
	if err != nil {
		return err
	}
	defer f.Close() // before Commit: Windows cannot replace an open file
	info, err := f.Stat()
	if err != nil {
		return err
	}
	pkg, err := openSng(f, info.Size())
	if err != nil {
		return err
	}
	files := map[string][]byte{}
	for _, c := range r.Changes {
		files[c.Name] = c.Updated
	}
	return s.add(tmpDir, r.path, nil, func(w io.Writer) error { return pkg.repack(w, files) })
}

// add writes and flushes one temporary file with the target's permissions.
func (s *Staged) add(tmpDir, target string, original []byte, write func(io.Writer) error) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(tmpDir, tempPrefix+"*")
	if err != nil {
		return err
	}
	s.files = append(s.files, stagedFile{f.Name(), target, original})
	err = write(f)
	if err == nil {
		err = f.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

// Commit renames the temporary files over the originals. If a later rename
// fails, the files already replaced get their original content back.
func (s *Staged) Commit() error {
	defer s.Discard()
	for i, f := range s.files {
		if err := os.Rename(f.temp, f.target); err != nil {
			err = fmt.Errorf("replace %s: %w", filepath.Base(f.target), err)
			for _, done := range s.files[:i] {
				if done.original != nil {
					err = errors.Join(err, os.WriteFile(done.target, done.original, 0o644))
				}
			}
			return err
		}
	}
	return nil
}

// Discard removes any temporary file that was not committed.
func (s *Staged) Discard() {
	for _, f := range s.files {
		os.Remove(f.temp) // already renamed files are simply not there
	}
}
