package harness

import (
	"fmt"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

func (h *Harness) recordDesktopToolEvidence(toolName, callID string, result types.ToolResult) {
	if !strings.HasPrefix(toolName, "desktop") {
		return
	}
	if len(result.Images) == 0 && result.Vision == nil {
		return
	}
	h.recordSessionEvent(types.SessionEventRunArtifact, map[string]any{
		"thread_id":     h.state.ThreadID,
		"agent_name":    toolName,
		"agent_role":    "desktop_audit",
		"status":        desktopEvidenceStatus(result),
		"summary":       desktopEvidenceSummary(result),
		"error_message": sanitizeEventString(result.Error),
		"duration_ms":   int64(0),
		"tool_calls":    1,
		"started_at":    time.Now(),
		"finished_at":   time.Now(),
		"worktree":      h.state.WorkingDir,
	})
}

func desktopEvidenceSummary(result types.ToolResult) string {
	parts := make([]string, 0, 3)
	if n := len(result.Images); n > 0 {
		parts = append(parts, fmt.Sprintf("%d image(s)", n))
	}
	if result.Vision != nil {
		parts = append(parts, "vision:"+result.Vision.Mode)
	}
	if len(parts) == 0 {
		return "desktop evidence captured"
	}
	return "desktop evidence captured (" + strings.Join(parts, ", ") + ")"
}

func desktopEvidenceStatus(result types.ToolResult) string {
	if result.IsError {
		return "failed"
	}
	return "completed"
}
