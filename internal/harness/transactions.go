package harness

import (
	"fmt"
	"os/exec"
	"strings"
)

func (h *Harness) startTransaction() {
	if h.state.WorkingDir == "" || h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "push", "-m", "alaric-checkpoint")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err == nil {
		h.state.Transaction.Active = true
		h.state.Transaction.StashRef = strings.TrimSpace(string(out))
	} else {
		h.emitEvent(EventError, fmt.Sprintf("git stash push failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
}

func (h *Harness) rollbackTransaction() {
	if !h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "pop")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.emitEvent(EventError, fmt.Sprintf("git stash pop failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
	h.state.Transaction.Active = false
}

func (h *Harness) commitTransaction() {
	if !h.state.Transaction.Active {
		return
	}
	cmd := exec.Command("git", "stash", "drop")
	cmd.Dir = h.state.WorkingDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		h.emitEvent(EventError, fmt.Sprintf("git stash drop failed: %v — %s", err, strings.TrimSpace(string(out))))
	}
	h.state.Transaction.Active = false
}
