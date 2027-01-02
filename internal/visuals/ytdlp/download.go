package ytdlp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

var (
	// ErrMissing means yt-dlp or a JavaScript runtime is not installed.
	ErrMissing = errors.New("yt-dlp or its JavaScript runtime is missing")
	// ErrNoVideo means yt-dlp ended without an .mp4.
	ErrNoVideo = errors.New("no .mp4 video was downloaded")
	// ErrURL means a link that is not one YouTube video.
	ErrURL = errors.New("not a YouTube video link")
)

// Video only, H.264 first: Clone Hero mutes it, so no audio, and so no ffmpeg.
const format = "bestvideo[vcodec^=avc1][ext=mp4][height<=1080]/bestvideo[ext=mp4][height<=1080]/best[ext=mp4][height<=1080]"

const progressMark = "serverus-progress"

// args is yt-dlp's command line. No setting file, plugin or remote code of the
// user's applies, and the link comes after "--" so that it is never an option.
func args(runtimeName, runtimePath, video, dir string) []string {
	if runtimeName == "qjs" {
		runtimeName = "quickjs"
	}
	return []string{
		"--ignore-config", "--no-plugin-dirs", "--no-exec", "--no-remote-components",
		"--no-js-runtimes", "--js-runtimes", runtimeName + ":" + runtimePath,
		"--no-playlist", "--newline", "--progress", "--no-color", "--no-mtime",
		"--progress-template", "download:" + progressMark + " %(progress.downloaded_bytes)s %(progress.total_bytes)s %(progress.total_bytes_estimate)s",
		"-f", format, "-P", dir, "-o", "video.%(ext)s", "--", video,
	}
}

// parseProgress reads a line of the progress template; total is 0 if unknown.
func parseProgress(line string) (done, total int64, ok bool) {
	fields := strings.Fields(line)
	if len(fields) != 4 || fields[0] != progressMark {
		return 0, 0, false
	}
	number := func(s string) int64 { // "NA" where unknown, an estimate may have decimals
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || f < 0 {
			return 0
		}
		return int64(f)
	}
	done, total = number(fields[1]), number(fields[2])
	if total == 0 {
		total = number(fields[3])
	}
	return done, total, true
}

// Download saves the video of a link into dir, which must be empty, and returns
// the file.
func (m *Manager) Download(ctx context.Context, link, dir string, progress func(done, total int64)) (string, error) {
	video, ok := VideoURL(link)
	if !ok {
		return "", ErrURL
	}
	tool, js := m.ytdlp(ctx), m.jsRuntime(ctx)
	if !tool.Installed || !js.Installed {
		return "", ErrMissing
	}
	var failure string
	err := m.Stream(ctx, tool.path, args(js.Name, js.path, video, dir), func(line string) {
		if done, total, ok := parseProgress(line); ok {
			progress(done, total)
		} else if strings.HasPrefix(line, "ERROR:") {
			failure = line
		}
	})
	if err != nil {
		if failure != "" {
			err = fmt.Errorf("%s: %w", failure, err)
		}
		return "", err
	}
	if file := filepath.Join(dir, "video.mp4"); isFile(file) {
		return file, nil
	}
	return "", ErrNoVideo
}

// lines calls line for each line written to it.
type lines struct {
	buf  []byte
	line func(string)
}

const maxLine = 64 << 10

func (l *lines) Write(b []byte) (int, error) {
	l.buf = append(l.buf, b...)
	for {
		i := bytes.IndexAny(l.buf, "\r\n")
		if i < 0 {
			break
		}
		if i > 0 {
			l.line(string(l.buf[:i]))
		}
		l.buf = l.buf[i+1:]
	}
	if len(l.buf) > maxLine {
		l.buf = nil
	}
	return len(b), nil
}

func stream(ctx context.Context, path string, args []string, line func(string)) error {
	cmd := command(ctx, path, args...)
	out := &lines{line: line}
	cmd.Stdout, cmd.Stderr = out, out // one writer, so that calls never overlap
	return cmd.Run()
}
