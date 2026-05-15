package harness

import (
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

// injectMemoryContext loads and injects session memory + chronicle as System context.
// Injects at turn 1 and every 5 turns thereafter. Deduplicates and caps at 20 items.
func (h *Harness) injectMemoryContext() {
	// Load on first turn
	if h.state.TurnCount == 1 {
		if len(h.state.SessionMemory) == 0 {
			h.loadMemories()
		}
		h.loadChronicleContext()
	}

	// Inject every 5 turns
	if (h.state.TurnCount != 1 && h.state.TurnCount%5 != 0) || len(h.state.SessionMemory) == 0 {
		return
	}

	// Dedup and cap at 20
	seen := make(map[string]bool)
	var deduped []string
	for _, m := range h.state.SessionMemory {
		if !seen[m] {
			seen[m] = true
			deduped = append(deduped, m)
		}
	}
	if len(deduped) > 20 {
		deduped = deduped[:20]
	}
	h.state.SessionMemory = deduped

	// Build System message (not User — this is background context)
	var sb strings.Builder
	sb.WriteString("[Session Context]\n")
	for _, m := range deduped {
		sb.WriteString("- " + m + "\n")
	}
	sb.WriteString("Use the above context to inform your work.")

	msg := types.Message{
		Role: types.RoleSystem,
		Parts: []types.ContentPart{
			types.TextContent{Text: sb.String()},
		},
	}
	ensureMessageIdentity(&msg)
	h.mu.Lock()
	h.state.Messages = append(h.state.Messages, msg)
	h.mu.Unlock()
}

// loadChronicleContext loads recent chronicle entries as session context.
func (h *Harness) loadChronicleContext() {
	if h.state.DB == nil {
		return
	}
	entries, err := h.state.DB.GetChronicle("", 10)
	if err != nil || len(entries) == 0 {
		return
	}
	for _, e := range entries {
		content, _ := e["content"].(string)
		if content == "" {
			continue
		}
		cat, _ := e["category"].(string)
		item := content
		if cat != "" {
			item = fmt.Sprintf("[%s] %s", cat, content)
		}
		h.state.SessionMemory = append(h.state.SessionMemory, item)
	}
}

// SetGoalContextProvider sets a function that returns active goal context.
func (h *Harness) SetGoalContextProvider(fn func() string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.GoalContextProvider = fn
}

// SetAgentContextProvider sets a function that returns completed agent results.
func (h *Harness) SetAgentContextProvider(fn func() string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.state.AgentContextProvider = fn
}

// defaultAgentContextProvider returns completed agent thread results from DB.
func (h *Harness) defaultAgentContextProvider() string {
	if h.state.DB == nil || h.state.SessionID == "" {
		return ""
	}
	threads, err := h.state.DB.ListAgentThreads(h.state.SessionID)
	if err != nil || len(threads) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, t := range threads {
		if t.Status == types.AgentThreadCompleted || t.Status == types.AgentThreadFailed {
			result := t.ResultSummary
			if result == "" {
				result = t.ErrorMessage
			}
			if result != "" {
				fmt.Fprintf(&sb, "- [%s] %s: %s\n", t.Status, t.AgentName, result)
			}
		}
	}
	return sb.String()
}
