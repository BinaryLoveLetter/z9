package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const webReviewGitCommandTimeout = 30 * time.Second

func runWebReviewGitCommand(workingDir string, stdin io.Reader, args ...string) ([]byte, error) {
	if strings.TrimSpace(workingDir) == "" {
		return nil, fmt.Errorf("working directory not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), webReviewGitCommandTimeout)
	defer cancel()
	// #nosec G204 -- fixed git executable; args are built from review-safe paths and static git subcommands.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = workingDir
	cmd.Stdin = stdin
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_PAGER=cat",
		"PAGER=cat",
		"TERM=dumb",
		"NO_COLOR=1",
	)
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("git command timed out after %s", webReviewGitCommandTimeout)
	}
	return out, err
}
