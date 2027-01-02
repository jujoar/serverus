//go:build !windows

package ytdlp

import (
	"context"
	"os/exec"
	"time"
)

func command(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = 5 * time.Second
	return cmd
}
