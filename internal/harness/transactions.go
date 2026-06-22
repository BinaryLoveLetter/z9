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
		h.emitTransactionEvent("start")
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
	} else {
		h.emitTransactionEvent("rollback")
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
	} else {
		h.emitTransactionEvent("commit")
	}
	h.state.Transaction.Active = false
}

// emitTransactionEvent 上报事务生命周期事件（start/commit/rollback 成功路径）。
// 同时通过 emitEvent 推送运行时事件和 recordSessionEvent 持久化到 session_events，
// 便于前端 Changes 面板展示 transaction 生命周期时间线。
// 使用 emitEvent 的 recover 保护，事件上报失败不影响 transaction 核心逻辑。
func (h *Harness) emitTransactionEvent(operation string) {
	data := TransactionData{
		Operation:  operation,
		StashRef:   h.state.Transaction.StashRef,
		WorkingDir: h.state.WorkingDir,
	}
	h.emitEvent(transactionEventType(operation), data)
	h.recordSessionEvent(types.SessionEventTransaction, map[string]any{
		"operation":   data.Operation,
		"stash_ref":   data.StashRef,
		"working_dir": data.WorkingDir,
	})
}

// transactionEventType 将 operation 字符串映射为对应的 EventType 常量。
func transactionEventType(operation string) EventType {
	switch operation {
	case "start":
		return EventTransactionStart
	case "commit":
		return EventTransactionCommit
	case "rollback":
		return EventTransactionRollback
	default:
		return EventTransactionStart
	}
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
