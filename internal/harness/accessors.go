package harness

import (
	"context"
	"os/exec"

	"github.com/alaric-ai/alaric/internal/db"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func dbIfNotNil(database *db.DB) SessionEventRecorder {
	if database == nil {
		return nil
	}
	return database
}

func (h *Harness) Abort() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.aborted {
		h.aborted = true
		close(h.abortChan)
		h.executor.Interrupt()
	}
}

func (h *Harness) State() State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return *h.state
}

// RunStats 返回最近一次 Run 调用结束时的稳定统计快照。
func (h *Harness) RunStats() RunStats {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.runStats
}

func (h *Harness) Messages() []types.Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Messages
}

func (h *Harness) SetMessages(messages []types.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()
	copied := make([]types.Message, len(messages))
	copy(copied, messages)
	for i := range copied {
		ensureMessageIdentity(&copied[i])
	}
	h.state.Messages = copied
}

func (h *Harness) Compact(ctx context.Context) error {
	return h.compact(ctx)
}

func (h *Harness) Model() types.Model {
	return h.state.Provider.Model()
}

func (h *Harness) Tools() []tools.Tool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.Tools
}

func (h *Harness) SystemPrompt() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.SystemPrompt
}

func (h *Harness) HasMutatingToolCalls() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.MutatingToolCallCount > 0
}

func (h *Harness) MutatingToolCallCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state.MutatingToolCallCount
}

func (h *Harness) markMutatingToolCall() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.MutatingToolCallCount++
}

func (h *Harness) SetRuntime(runtime types.ToolRuntime) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.ToolContext.Runtime = runtime
}

func (h *Harness) SetPermissionRequester(requester types.PermissionRequester) {
	if requester == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	base := h.state.ToolContext.Runtime
	if wrapper, ok := base.(*permissionRuntime); ok {
		wrapper.requester = requester
		return
	}

	h.state.ToolContext.Runtime = &permissionRuntime{
		base:      base,
		requester: requester,
	}
}

type permissionRuntime struct {
	base      types.ToolRuntime
	requester types.PermissionRequester
}

func (r *permissionRuntime) PrepareCommand(ctx context.Context, cmd *exec.Cmd) (*exec.Cmd, error) {
	if r != nil && r.base != nil {
		return r.base.PrepareCommand(ctx, cmd)
	}
	return cmd, nil
}

func (r *permissionRuntime) CleanupCommand(cmd *exec.Cmd) {
	if r != nil && r.base != nil {
		r.base.CleanupCommand(cmd)
	}
}

func (r *permissionRuntime) PreToolUse(ctx context.Context, data types.ToolHookData) types.HookDecision {
	if r != nil && r.base != nil {
		return r.base.PreToolUse(ctx, data)
	}
	return types.HookDecision{Outcome: "allow"}
}

func (r *permissionRuntime) PostToolUse(ctx context.Context, data types.ToolHookData, result types.ToolResult) {
	if r != nil && r.base != nil {
		r.base.PostToolUse(ctx, data, result)
	}
}

func (r *permissionRuntime) RequestPermission(ctx context.Context, data types.PermissionRequestData) types.PermissionDecision {
	if r != nil && r.requester != nil {
		return r.requester.RequestPermission(ctx, data)
	}
	if r != nil && r.base != nil {
		return r.base.RequestPermission(ctx, data)
	}
	return types.PermissionDecision{
		Behavior: "deny",
		Reason:   "interactive permission approval is unavailable",
	}
}
