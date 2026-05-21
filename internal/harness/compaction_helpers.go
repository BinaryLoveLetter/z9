package harness

import "github.com/alaric-ai/alaric/internal/types"

func (h *Harness) checkTokenBudget() bool {
	estimatedTokens := h.estimateTotalTokens()
	threshold := int64(float64(h.state.AutoCompactTracking.TokenBudget) * 0.95)
	return estimatedTokens >= threshold
}

func (h *Harness) estimateTotalTokens() int64 {
	var total int64
	for _, msg := range h.state.Messages {
		for _, part := range msg.Parts {
			if text, ok := part.(types.TextContent); ok {
				total += estimateTextTokens(text.Text)
			} else {
				total += 50
			}
		}
	}
	return total
}

func estimateTextTokens(text string) int64 {
	var tokens float64
	for _, r := range text {
		if r <= 127 {
			tokens += 0.25
		} else if (r >= 0x4E00 && r <= 0x9FFF) ||
			(r >= 0x3400 && r <= 0x4DBF) ||
			(r >= 0x3000 && r <= 0x303F) ||
			(r >= 0xFF00 && r <= 0xFFEF) ||
			(r >= 0x3040 && r <= 0x309F) ||
			(r >= 0x30A0 && r <= 0x30FF) ||
			(r >= 0xAC00 && r <= 0xD7AF) {
			tokens += 1.0
		} else if r <= 0x7FF {
			tokens += 0.5
		} else {
			tokens += 0.5
		}
	}
	return int64(tokens) + 1
}
