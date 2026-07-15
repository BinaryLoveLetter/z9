package app

import (
	"math"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
)

type webHarnessRunStatsProvider interface {
	RunStats() harness.RunStats
}

func webHarnessRunStats(runner webHarnessRunner) harness.RunStats {
	provider, ok := runner.(webHarnessRunStatsProvider)
	if !ok || provider == nil {
		return harness.RunStats{}
	}
	return provider.RunStats()
}

func combineWebHarnessRunStats(first, next harness.RunStats) harness.RunStats {
	combined := harness.RunStats{
		Transition:    first.Transition,
		TurnCount:     saturatingAddRunUint32(first.TurnCount, next.TurnCount),
		ToolCallCount: saturatingAddRunUint32(first.ToolCallCount, next.ToolCallCount),
		InputTokens:   saturatingAddRunInt64(first.InputTokens, next.InputTokens),
		OutputTokens:  saturatingAddRunInt64(first.OutputTokens, next.OutputTokens),
		Elapsed:       saturatingAddRunDuration(first.Elapsed, next.Elapsed),
	}
	if next.Transition != "" {
		combined.Transition = next.Transition
	}
	return combined
}

func saturatingAddRunUint32(first, next uint32) uint32 {
	if next > math.MaxUint32-first {
		return math.MaxUint32
	}
	return first + next
}

func saturatingAddRunInt64(first, next int64) int64 {
	if first < 0 {
		first = 0
	}
	if next < 0 {
		next = 0
	}
	if next > math.MaxInt64-first {
		return math.MaxInt64
	}
	return first + next
}

func saturatingAddRunDuration(first, next time.Duration) time.Duration {
	if first < 0 {
		first = 0
	}
	if next < 0 {
		next = 0
	}
	if next > time.Duration(math.MaxInt64)-first {
		return time.Duration(math.MaxInt64)
	}
	return first + next
}
