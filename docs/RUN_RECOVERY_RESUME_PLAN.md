# Run Recovery 自动续跑设计

本文记录“重启后自动发现中断任务，并由用户显式继续”的补强方案。目标是做出接近 Codex 的长期任务体验：会话能恢复、上次任务能看见、可一键继续，但不会在应用启动时静默执行工具或模型调用。

## 现状判断

- `internal/app/web_core_types.go` 的 `pollRequest` 是内存运行对象，包含 `cancelFn`、事件缓冲、SSE 通知通道和 `done` 状态。应用重启后这部分状态必然丢失，不能原地复活。
- `internal/app/web_start.go` 是启动运行的主 Seam：`/api/start` 生成 `request_id` / `run_id`，把 `task.run`、工具事件、最终报告写入事件流，并把运行对象放入 `s.requests`。
- `internal/db/events.go` 的 `session_events` 是已存在的持久事件账本，能按 session 和 position 读取历史事件。
- `internal/types/types.go` 已有 `SessionEventTaskRun` 和 `SessionEventRunReport`，足够判断一个 run 是否已终止、是否有最终报告。
- `internal/app/web_recovery.go` 已经能从最近 session 事件里推断 `interrupted_runs`，但目前只作为 Health 提示，缺少可执行的恢复决策和继续入口。
- `frontend/src/components/inspector/HealthTab.tsx` 已展示中断 run 计数和最近 run；`frontend/src/components/chat/TaskRunCard.tsx` 已展示 run 状态、工具、耗时和最终报告；`frontend/src/components/chat/composer/requestRunner.ts` 已封装 `/api/start` 后的 SSE / poll 生命周期。
- `internal/app/goal_run.go` 和 `internal/db/goals.go` 已有 goal resume / last_run_id 等能力，但这是目标调度层，不等价于普通任务 run recovery。普通任务需要单独 Module，再把 goal 关联作为增强字段接入。

## 核心结论

自动续跑不应该尝试恢复旧 goroutine、旧 SSE 连接或旧工具进程。正确做法是新增一个 Run Recovery Module：从持久事件和当前工作区状态生成恢复决策，然后在用户确认后创建一个新的 continuation run。

启动时可以自动恢复最近会话，但不能自动执行上次未完成任务。真正执行前必须展示门禁：中断 run、最后状态、是否有最终报告、工作区状态是否变化、将如何继续。

## 目标

- 自动发现最近可恢复的中断 run。
- 在 Health 面板和对应 RunCard 上展示“继续任务”入口。
- 继续任务时复用现有 `/api/start` 运行链路和 SSE / poll 生命周期。
- 继续 run 写入明确 metadata，能追溯 `resume_of_run_id`、恢复模式和确认来源。
- 不重复宣称已完成工作；继续前提示模型先复核持久事件和当前工作区，再推进剩余任务。

## 非目标

- 不恢复旧 `pollRequest`。
- 不恢复旧工具子进程、权限弹窗或未完成外部写操作。
- 不在应用启动时静默自动调用模型或工具。
- 不把 failed / aborted / done 的 run 直接当作“未完成自动续跑”；这些只提供“基于该结果继续新任务”或“复核后重试”。

## 模块设计

### 1. Run Recovery Analyzer

建议新增 `internal/app/run_recovery.go`，先放在 `app` 包内，避免过早抽包。

Interface：

```go
type runRecoveryAnalyzer struct{}

type runRecoveryRequest struct {
	SessionID string
	RunID     string
	Events    []types.SessionEvent
	Workspace webRecoveryWorkspaceState
}

type runRecoveryDecision struct {
	SessionID       string
	RunID           string
	LastStatus      string
	CanResume       bool
	ConfirmRequired bool
	Mode            string
	Reason          string
	Summary         string
	SuggestedPrompt string
}
```

规则：

- `planning`、`executing`、`retrying`、`validating`、`running`、`pending` 且没有 `run.report` 时，判为可恢复但需要确认。
- 已有 `run.report` 或最终 `task.run` 为 `done`、`failed`、`aborted`、`cancelled` 时，不做直接续跑。
- 若工作区 fingerprint 缺失或变化，`ConfirmRequired=true`，并在 reason 中说明需要先复核。
- 若 run 关联 `goal_id` / `goal_step_id`，决策里保留关联，后续交给 goal 层做状态约束。

### 2. Resume Prompt Builder

新增小型 builder，输入恢复决策、最近 user message、run 摘要、当前工作区摘要，输出 continuation message。

Prompt 方向：

```text
继续上次中断的任务。请先复核会话历史、持久 run 事件和当前工作区状态。
不要重复已经完成且有证据的步骤；如果发现工作区状态已变化，先说明风险并重新建立计划。
中断 run: ...
最后状态: ...
上次摘要: ...
```

这个 prompt 只作为新 run 的用户消息，不写入系统硬编码任务承诺。

### 3. Recovery API

建议新增两个 endpoint：

- `GET /api/session/recovery?session_id=...&run_id=...`
  - 只读返回恢复决策。
  - 没有指定 `run_id` 时返回该 session 最新可恢复 run。
- `POST /api/session/resume`
  - Body：`session_id`、`run_id`、`confirm`、`mode`。
  - `confirm` 必须为 true，否则返回 409 或 400。
  - 内部构造 `webStartRequest{SessionID, Message, startMetadata}`，调用现有 `startWebRun`。
  - `startMetadata` 至少包含 `resume_of_run_id`、`recovery_mode`、`recovery_reason`、`origin: "run_recovery"`。

`/api/status` 的 `recovery_summary.interrupted_runs` 可扩展 `can_resume`、`confirm_required` 和 `resume_endpoint`，但执行仍走单独 POST。

### 4. Frontend Adapter

前端不新造运行生命周期，应该复用 composer 的 SSE / poll adapter。

建议把 `frontend/src/components/chat/composer/requestRunner.ts` 抽成通用函数：

- `runStartRequest(...)`：现有 `/start`。
- `runResumeRequest(...)`：新 `/session/resume`。
- 共用 `attachStreamLifecycle(requestId, onEvent, onDone)`。

UI 落点：

- `HealthTab`：中断 run 卡片旁显示“继续”按钮；点击后弹确认层，展示状态、run_id、风险说明。
- `TaskRunCard`：历史恢复出的非终止 run 卡片可展示“继续任务”，但只对 Analyzer 判定可恢复的 run 显示。
- 继续成功后切换到对应 session，并按现有流式事件更新 ChatView。

### 5. 工作区门禁

第一阶段可以不新增复杂快照表，先用现有工作区摘要作为门禁提示：

- 如果 run start metadata 里没有 fingerprint，标记为 `unknown_workspace_state`，必须确认。
- 后续在 `web_start.go` 写入 run 起点 metadata 时补充轻量 fingerprint，例如 dirty count、branch、HEAD、worktree summary fingerprint。
- 恢复时如果当前 fingerprint 与 run 起点不同，允许继续，但提示“先复核，不要直接假定上次计划仍有效”。

### 6. Goal 集成

普通 run recovery 先独立实现。若事件 metadata 里有 `goal_id` / `goal_step_id`：

- Analyzer 返回 goal 关联字段。
- Resume API 调用 `startWebRun` 时带回 `GoalID` / `GoalStepID`。
- goal 已 terminal 时拒绝续跑。
- goal active / paused 时允许进入现有 `beginWebGoalRun` 生命周期。

## 分阶段任务

### RCR-01：抽出恢复决策 Module

- 从 `web_recovery.go` 抽出 run 状态聚合和恢复判定。
- 保留现有 `/api/status` 行为。
- 增加纯单元测试：活跃状态可恢复、最终报告不可恢复、failed / aborted 不直接恢复、缺 fingerprint 必须确认。

状态：已完成。`internal/app/web_run_recovery.go` 已承接 run 事件聚合、恢复判定和 continuation prompt 摘要；`/api/status` 的 `interrupted_runs` 继续兼容旧字段，并额外暴露 `can_resume`、`confirm_required` 和 `resume_endpoint`。

### RCR-02：补只读恢复决策接口

- 新增 `GET /api/session/recovery`。
- 扩展 status recovery payload，但不增加执行能力。
- 测试 session_id / run_id 校验、无可恢复 run、最新可恢复 run 选择。

状态：已完成。`GET /api/session/recovery?session_id=...&run_id=...` 只读返回恢复决策，不执行续跑；缺 run 起点 fingerprint 时标记工作区状态 unknown，并要求显式确认。

### RCR-03：补显式继续执行接口

- 新增 `POST /api/session/resume`。
- 强制 `confirm=true`。
- 复用 `startWebRun`，写入 `resume_of_run_id` metadata。
- 测试拒绝未确认、拒绝 terminal run、成功返回新 `request_id` / `run_id` / 原 session_id。

状态：已完成。`POST /api/session/resume` 已要求 `confirm=true`，并在服务端重新读取恢复决策；只有 `CanResume=true` 的中断 run 会创建新的 continuation run。新 run metadata 写入 `origin=run_recovery`、`resume_of_run_id`、`recovery_mode`、`recovery_reason`、`recovery_last_status` 和 `recovery_workspace_status`。

### RCR-04：前端接入

- 抽出通用 streaming request adapter。
- Health 面板增加继续按钮和确认层。
- TaskRunCard 对可恢复历史 run 增加继续入口。
- 增加 Vitest 覆盖按钮展示、确认、API body、SSE 接入。

状态：已完成最小接入。`requestRunner` 已抽出 resume streaming adapter；Health 面板显示最近可恢复 run 的“继续”按钮，并在确认后发起 `alaric-resume-run`；ChatView 统一接管 `/api/session/resume`、会话恢复和 SSE / poll 生命周期。TaskRunCard 入口暂缓，避免在首轮前端接入里重复放置续跑按钮；当前唯一入口在 Health 恢复状态面板。

### RCR-05：工作区 fingerprint 门禁

- 在 run start metadata 写入轻量 fingerprint。
- 恢复时比较当前状态。
- UI 展示“工作区已变化 / 状态未知 / 状态一致”。

状态：已完成。`web_start.go` 会在初始 `task.run(planning)` 事件写入 `workspace_fingerprint`；fingerprint 由 git branch、dirty / staged / unstaged / untracked 计数和变更路径状态 hash 组成，不保存 diff 或文件内容。Recovery 决策会比较 run 起点与当前工作区，并通过 `workspace_state.status` 返回 `same`、`changed`、`unknown_current`、`unknown` 或 `unavailable`；Health 面板显示对应短状态。

### RCR-06：Goal 关联补强

- 恢复决策带 goal 字段。
- 继续 goal step 时进入现有 goal run lifecycle。
- terminal goal 拒绝续跑并给出原因。

状态：已完成。初始 `task.run(planning)` 事件会记录 `goal_id` / `goal_step_id`；Recovery 决策返回 `goal` 摘要，并在服务端通过现有 `findGoal` / `Status.IsTerminal()` 约束续跑。关联 Goal 为 `complete`、`incomplete` 或 `failed` 时，`GET /api/session/recovery` 返回不可续跑，`POST /api/session/resume` 返回冲突；非终态 Goal 会把 `GoalID` / `GoalStepID` 带回 `startWebRun`，继续进入现有 Goal 生命周期。

## 验证清单

- `go test -count=1 ./internal/app ./internal/db ./internal/types`
- `npm test -- src/components/inspector/HealthTab.test.tsx src/components/chat/TaskRunCard.test.tsx src/components/chat/composer/requestRunner.test.ts`
- `npm run lint`
- `npm run build`
- `npm run build:embed`
- `git diff --check`
- `scripts/pre-commit-local.ps1 -PlanOnly`

## 风险

- 最大风险是把“恢复会话”误做成“自动执行”。这里必须坚持显式门禁。
- 第二个风险是重复执行危险工具。续跑 prompt 和权限系统都要要求先复核，不能继承未完成权限请求。
- 第三个风险是事件推断不准。第一阶段应保持保守：不确定就只提示复核，不给直接续跑。
