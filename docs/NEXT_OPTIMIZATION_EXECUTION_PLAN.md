# Next Optimization Execution Plan

## Current Position

Completed optimization work:

- Phase 1: test tiering and slow-test control.
- Phase 2: reproducible build scripts with `npm ci`.
- Phase 3: Web handler domain split.
- Phase 4: command package domain split.

Current verified baseline:

- `go test -count=1 ./...` passed.
- `go vet ./...` passed.
- `go build ./...` passed.
- `git diff --check` passed.

The next wave should focus on frontend maintainability and release readiness before touching the deeper Harness runtime.

## Execution Order

1. Phase 4.5: remove or convert the now-empty `internal/commands/commands.go` shell.
2. Phase 8A: frontend quality baseline and low-risk lint cleanup.
3. Phase 8B: split `InputArea.tsx`.
4. Phase 8C: split `AgentsTab.tsx`.
5. Phase 8D: extract shared frontend types and typed storage helpers.
6. Phase 10A: release checklist backend/service model.
7. Phase 10B: release checklist Web panel.
8. Phase 6A: model routing and effort.
9. Phase 7A: search and recommendation enhancement.
10. Phase 5: Harness deep split.

## Phase 4.5: Command Package Cleanup

Goal: fully close the command split.

Tasks:

- Inspect whether `internal/commands/commands.go` only contains package comments.
- Either delete it or convert it into `doc.go` with a package comment.
- Keep command registration and handler behavior unchanged.

Verification:

```powershell
go test -count=1 ./internal/commands
go test -count=1 ./internal/app ./internal/tui
go test -short -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

## Phase 8A: Frontend Quality Baseline

Goal: record a concrete frontend quality baseline before component splitting.

Known high-value targets:

- `frontend/src/components/chat/InputArea.tsx` around 23 KB.
- `frontend/src/components/inspector/AgentsTab.tsx` around 20 KB.
- `frontend/src/components/inspector/DigestTab.tsx` around 13 KB.
- scattered direct `localStorage` access.
- a few `any` usages and eslint suppressions.

Tasks:

```powershell
cd frontend
npm run lint
npm run build
```

Then categorize lint output into safe cleanup, type extraction, intentional exception, and deferred risk. Clean only low-risk items in this phase.

Acceptance:

- `npm run build` passes.
- `npm run lint` passes or has a documented, smaller warning list.
- no visible UI behavior changes.

## Phase 8B: Split `InputArea.tsx`

Goal: reduce the largest chat composer file without changing send, stream, permission, or suggestion behavior.

Recommended target structure:

```text
frontend/src/components/chat/InputArea.tsx
frontend/src/components/chat/composer/ComposerToolbar.tsx
frontend/src/components/chat/composer/ComposerTextarea.tsx
frontend/src/components/chat/composer/CommandSuggestions.tsx
frontend/src/components/chat/composer/FileMentionSuggestions.tsx
frontend/src/components/chat/composer/PermissionPrompt.tsx
frontend/src/components/chat/composer/useComposerState.ts
frontend/src/components/chat/composer/useComposerShortcuts.ts
frontend/src/components/chat/composer/useComposerSubmit.ts
```

Behavior that must not regress:

- Enter and Ctrl+Enter behavior.
- `/` command completion.
- `@` file mention completion.
- `!` terminal mode behavior.
- permission prompt flow.
- streaming placeholder cleanup.
- stop request behavior.
- stale SSE fallback handling.

Verification:

```powershell
cd frontend
npm run build
npm run lint
cd ..
go test -count=1 ./internal/app
```

## Phase 8C: Split `AgentsTab.tsx`

Goal: separate Agent orchestration UI into reviewable units.

Recommended target structure:

```text
frontend/src/components/inspector/AgentsTab.tsx
frontend/src/components/inspector/agents/AgentThreadList.tsx
frontend/src/components/inspector/agents/AgentThreadCard.tsx
frontend/src/components/inspector/agents/AgentGovernancePanel.tsx
frontend/src/components/inspector/agents/AgentRunForm.tsx
frontend/src/components/inspector/agents/AgentArtifactView.tsx
frontend/src/components/inspector/agents/useAgentThreads.ts
frontend/src/components/inspector/agents/useAgentArtifact.ts
```

Behavior that must not regress:

- thread polling starts while pending/running threads exist.
- thread tree and child-thread display remain intact.
- governance budget/status display remains intact.
- artifact loading still works.
- abort action still writes visible state.

Verification:

```powershell
cd frontend
npm run build
npm run lint
cd ..
go test -count=1 ./internal/app -run Agent
go test -count=1 ./internal/app ./internal/agent
```

## Phase 8D: Shared Frontend Types and Storage Helpers

Goal: reduce duplicated parsing and unsafe `localStorage` access.

Tasks:

- Create `frontend/src/types/` for shared API/UI types when duplication exists.
- Create `frontend/src/utils/storage.ts`.
- Add helpers such as `readJSON<T>`, `writeJSON<T>`, and `readString`.
- Tolerate invalid JSON without crashing UI.
- Keep `alaric_token` handling separate and never log token values.

Candidates:

- archived session IDs.
- snippets.
- digests.
- achievements.
- onboarding flag.
- theme preferences.

## Phase 10A: Release Checklist Backend Model

Goal: make release verification commands explicit and machine-readable.

Suggested package:

```text
internal/release/checklist.go
internal/release/checklist_test.go
```

Initial checks:

- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- frontend `npm run build`
- frontend `npm run lint`
- `git diff --check`
- secret scan
- Web HTTP smoke

Acceptance:

- checks are described centrally.
- output excerpts are bounded.
- secret scan never prints raw secret values.

## Phase 10B: Release Checklist Web Panel

Goal: expose release readiness inside Web UI.

Recommended location:

- `HealthTab` for the first slice, or a new `ReleaseTab` if the flow grows.

Required behavior:

- run selected checks.
- run all checks.
- show status, duration, and last result.
- expand failure summary.
- do not auto-commit.
- do not auto-push.

## Phase 6A: Model Routing and Effort

Goal: add configurable task-to-model routing without breaking manual `/model`.

Implementation order:

1. Extend config schema with disabled-by-default routing.
2. Add pure routing resolver tests.
3. Add provider capability metadata for effort support.
4. Pass effort/reasoning params only when supported.
5. Show effective route in `/doctor` and Web status.

Default behavior:

- routing disabled.
- current `DefaultModel` and `/model` override continue to win.
- unsupported effort parameters are ignored safely.

## Phase 7A: Search and Recommendation Enhancement

Goal: improve CJK and long-history recall after frontend quality gates are stable.

Implementation order:

1. Add migration tests around existing databases.
2. Add CJK-friendly index path.
3. Merge unicode/token search with CJK results.
4. Add scoring explanation to API response.
5. Update Web search result display.

Acceptance:

- English search does not regress.
- Chinese keyword recall improves in tests.
- migration is safe for existing DB files.

## Phase 5: Harness Deep Split

Do this last in the next wave.

Reason:

- Harness is core Agent runtime behavior.
- Provider calls, tool execution, context compression, memory injection, goal binding, and event emission are tightly coupled.
- It should be split only after frontend quality and release checks give fast feedback.

Recommended first slice:

- extract pure helper functions only.
- avoid moving provider/tool runtime call sites in the first slice.

## Commit Strategy

Use one commit per slice:

- `refactor: clean command package shell`
- `chore: record frontend lint baseline`
- `refactor: split chat composer components`
- `refactor: split agent inspector components`
- `refactor: add typed frontend storage helpers`
- `feat: add release checklist model`
- `feat: add release checklist panel`
- `feat: add configurable model routing`

Each commit should include code changes, focused tests, `DEV_PROGRESS.md` update, and no real secrets.

## Immediate Next Action

Start with Phase 4.5 because it is tiny and validates that Phase 4 is completely closed. Then run Phase 8A to establish the frontend baseline before touching component structure.
