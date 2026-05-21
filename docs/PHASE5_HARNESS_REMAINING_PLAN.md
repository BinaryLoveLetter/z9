# Phase 5 Harness Remaining Plan

## Current State

Completed low-risk splits:

- `events.go`: runtime events, session-event persistence, event redaction.
- `tool_summary.go`: tool target detection, dependency grouping, result truncation, compact-summary tool call/result formatting.
- `compaction_helpers.go`: token budget and CJK-aware token estimation helpers.
- `tool_analysis.go`: build/test output analysis helpers.
- `tool_summary_body.go`: pure tool-summary body construction.
- `context_layers.go` and `memory_context.go`: pre-existing context/memory splits.

`internal/harness/harness.go` is now about 56 KB. The remaining code is no longer mostly pure helpers; it is the orchestration core.

## Remaining Responsibility Groups

### Low Risk

- Public accessors and setters:
  - `Abort`
  - `State`
  - `Messages`
  - `SetMessages`
  - `Compact`
  - `Model`
  - `Tools`
  - `SystemPrompt`
  - `SetRuntime`
  - `SetPermissionRequester`
- Transaction helpers:
  - `startTransaction`
  - `rollbackTransaction`
  - `commitTransaction`
- Error classifier helpers:
  - `isContextOverflow`
  - `isOutputTokenLimit`
  - `isCancellation`

These can be moved mechanically if the goal is file-size reduction only.

### Medium Risk

- Memory and skill loading:
  - `loadMemories`
  - `loadAGENTSMD`
  - `loadFileMemories`
  - `loadMemoriesFromDB`
  - `extractSessionMemory`
  - `extractSkill`
  - `appendToMemoryFile`
- Persistence helpers:
  - `copyMessages`
  - `appendMessagesLocked`
  - `ensureMessageIdentity`
  - `persistMessages`
- Compaction orchestration:
  - `compact`
  - `buildCompactSummaryV2`
  - `reactiveCompact`
  - `escalateOutputTokens`

These are still reasonably separable, but they touch shared `State` and persistence behavior. Move only with focused tests.

### High Risk

- Runtime loop:
  - `Run`
  - `runTurn`
  - `processStream`
  - `processToolCalls`
  - `attemptRecovery`
  - `generateToolSummary`
- Provider/model routing:
  - `routeForTask`
  - provider stream integration
- Tool execution orchestration:
  - executor queueing
  - hook/runtime permission bridge
  - session event recording around tool calls

These functions define user-visible agent behavior. Do not split them as a mechanical cleanup. Any change here needs a dedicated design and broader regression pass.

## Recommended Next Steps

1. Stop broad helper extraction after the current Phase 5 slices unless there is a concrete maintainability blocker.
2. If continuing Phase 5, do one low-risk cleanup slice first:
   - move transaction helpers to `transactions.go`,
   - move public accessors/setters to `accessors.go`,
   - move error classifiers to `errors.go`.
3. Then run:
   - `go test -count=1 ./internal/harness`
   - `go test -count=1 ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
   - `git diff --check`
   - staged secret scan.
4. Before touching high-risk runtime loop code, write a separate design for:
   - target file boundaries,
   - state ownership,
   - lock ownership,
   - event/persistence ownership,
   - minimum regression tests.

## Recommended Pivot

The highest-value next product-engineering work is probably not more `harness.go` file-size reduction. Better next candidates:

- Release Checklist Web UI completion.
- Full product workflow smoke path from Web chat to tool execution to session resume.
- Frontend bundle/chunk reduction.
- Enterprise readiness audit focused on setup, health checks, and user-facing failure recovery.

## Acceptance Criteria For Any Further Harness Split

- No behavior changes in provider stream handling.
- No changes to tool permission semantics.
- No changes to session event persistence payloads.
- No changes to compaction trigger thresholds.
- No changes to TDD/build retry counters.
- Relevant harness/app tests pass.
- Any added file has one clear responsibility.
