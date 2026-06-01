package harness

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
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
		h.recordTransactionError("start", "git stash push", err, out)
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
		h.recordTransactionError("rollback", "git stash pop", err, out)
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
		h.recordTransactionError("commit", "git stash drop", err, out)
	}
	h.state.Transaction.Active = false
}

func (h *Harness) recordTransactionError(operation, command string, err error, output []byte) {
	outputText := strings.TrimSpace(string(output))
	message := fmt.Sprintf("%s failed: %v", command, err)
	if outputText != "" {
		message = fmt.Sprintf("%s — %s", message, outputText)
	}
	h.emitEvent(EventError, message)
	h.recordSessionEvent(types.SessionEventError, map[string]any{
		"error":         sanitizeEventString(message),
		"error_cause":   "transaction_" + operation + "_failed",
		"operation":     operation,
		"command":       command,
		"output":        sanitizeEventString(outputText),
		"needs_review":  true,
		"recovery_hint": "检查工作区 git 状态；如果 stash 操作失败，先人工确认变更是否需要保留或回滚。",
	})
}
