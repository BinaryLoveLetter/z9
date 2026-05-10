//go:build !windows

package sandbox

import (
	"os/exec"
)

func applyWindowsRestrictedToken(cmd *exec.Cmd, config Config) (func(), error) {
	return nil, nil
}
