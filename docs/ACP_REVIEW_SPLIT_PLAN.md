# ACP 大体量 Diff 审查拆分方案

更新时间：2026-07-03

## 目标

当前工作树同时包含 ACP adapter、runner activation、只读 Web 能力、session snapshot / revert plan、前端 Snapshot tab、workflow 门禁和进度文档。RAC-06 的目标不是继续扩功能，而是把这些变更拆成可以逐块审查、逐块验证、逐块提交的顺序。

本轮已运行：

- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review`

本地 ignored 报告显示当前脏工作树为 `status=review`、`total=36`、`groups=6`。`.alaric/` 下的临时报告只作为本机辅助，不进入提交。

## 拆分原则

- 优先按文件级提交块拆分，避免同一文件在多个提交块里来回 partial stage。
- `internal/acp/server.go` 和 `internal/acp/server_test.go` 已承载 ACP adapter 与 RAC-01 到 RAC-05 的主线，若后续一定要更细拆，只能用 patch staging，并且每个 patch 后都要重跑对应 Go 测试。
- 每个提交块必须能独立说明“不执行真实 runner、不写 payload、不读私有配置”的安全边界。
- 不提交 `.alaric/`、`.env`、`.z9.toml`、`.alaric.toml`、key、credential、临时报告或真实密钥值。
- 最后一块统一收尾共享索引、进度和 API 文档，避免前面每块都反复改同一份索引。

## 建议提交块

### 1. ACP adapter 与 runner activation 核心

状态：RAC-07 已审查，见 `docs/ACP_CORE_REVIEW_RAC07.md`。审查中已收紧缺显式 `PermissionDecision` 时的 fail-closed 行为。

范围：

- `cmd/alaric-acp/main.go`
- `cmd/alaric-acp/main_test.go`
- `internal/acp/server.go`
- `internal/acp/server_test.go`
- `docs/ACP_ADAPTER_ADR.md`
- `docs/ACP_COMPATIBILITY_SPIKE.md`
- `docs/ACP_EXECUTION_PLAN.md`
- `docs/ACP_PROMPT_EXECUTION_DESIGN.md`
- `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`
- `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`

审查重点：

- `cmd/alaric-acp` 默认构造不传 activation option。
- `session/prompt` 默认仍是 refusal / non-executing metadata。
- 显式 no-op runner、lifecycle update、permission resume gate 都只在本地 option 下启用。
- 不调用 model/tool、不写文件、不访问网络、不保存 prompt/message/runner/final payload。

建议验证：

- `go test -run "TestACPNoOpPromptRunner|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp`
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp`
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp`

### 2. 只读 Web 能力 endpoint

状态：RAC-08 已审查，见 `docs/ACP_WEB_READONLY_REVIEW_RAC08.md`。审查中已收紧 `GET /api/session/snapshot` 的非法 `session_id` 校验顺序，确保输入门禁先于 DB 可用性检查。

范围：

- `internal/app/web_acp_capabilities.go`
- `internal/app/web_acp_capabilities_test.go`
- `internal/app/web_session_snapshot.go`
- `internal/app/web_session_snapshot_test.go`
- `internal/app/web_session_revert_plan.go`
- `internal/app/web_session_revert_plan_test.go`
- `internal/app/web_server.go`
- `scripts/export-acp-readonly-capabilities.ps1`
- `scripts/export-session-snapshot.ps1`
- `scripts/export-session-revert-plan.ps1`

审查重点：

- 所有 endpoint 和脚本保持只读，不执行恢复、不调用真实 runner、不生成破坏性命令。
- 输出写入 ignored 本地路径时，必须先确认目标在仓库内且被 git ignore。
- 只返回摘要、计数、fingerprint、blocked reason 和计划，不返回私有配置正文。

建议验证：

- `go test -count=1 ./internal/app`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-acp-readonly-capabilities.ps1 -OutputPath .alaric/acp/capabilities-draft.json`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-snapshot.ps1 -OutputPath .alaric/snapshots/latest.json`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-revert-plan.ps1 -SnapshotPath .alaric/snapshots/latest.json -OutputPath .alaric/snapshots/revert-plan.json -MarkdownPath .alaric/snapshots/revert-plan.md`

### 3. 前端 Snapshot / Revert 展示面

状态：RAC-09 已审查，见 `docs/ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md`。审查中已修正实际工作台入口：`SnapshotTab` 现在接入 `RightContext` 的 More 菜单和渲染路径，不再只停留在旧 `Inspector`。

范围：

- `frontend/src/components/inspector/SnapshotTab.tsx`
- `frontend/src/components/inspector/SnapshotTab.test.ts`
- `frontend/src/components/inspector/healthCommon.tsx`
- `frontend/src/components/layout/Inspector.tsx`
- `frontend/src/components/layout/RightContext.tsx`
- `frontend/src/components/layout/RightContext.test.ts`
- `frontend/src/i18n/en.json`
- `frontend/src/i18n/zh.json`
- `frontend/src/styles/globals.css`

审查重点：

- UI 只展示 snapshot、revert plan、ACP capability 的只读状态，不提供执行恢复按钮。
- 文案明确 blocked / readonly / local-only 状态。
- 移动端和右侧 inspector 布局不应因为新增 tab 造成文字溢出。

建议验证：

- `cd frontend && npm run lint`
- `cd frontend && npm test`
- `cd frontend && npm run build:embed`
- Browser 插件桌面与移动端 smoke：从右侧 More 菜单打开 Snapshot，确认只读状态和“不执行”指标可见，且没有恢复/删除/checkout/reset/clean 类按钮。

### 4. 本地 workflow 与门禁

状态：RAC-10 已审查，见 `docs/ACP_WORKFLOW_GATE_REVIEW_RAC10.md`。审查中已修正两个映射缺口：Snapshot / Revert 前端入口和 snapshot i18n 文案变更会触发 Agent 回归，`test-impact-plan.ps1` 自身变更也会触发 Agent 回归。

范围：

- `scripts/run-local-workflow.ps1`
- `scripts/personal-doctor.ps1`
- `scripts/pre-commit-local.ps1`
- `scripts/test-impact-plan.ps1`
- `scripts/agent-regression-check.ps1`
- `docs/LOCAL_WORKFLOWS.md`

审查重点：

- workflow catalog 包含 `worktree-review`、`session-snapshot`、`session-revert-plan`、`acp-readonly-capabilities`。
- `pre-commit-local.ps1` 和 `test-impact-plan.ps1` 能识别 `cmd/alaric-acp`、`internal/acp`、`internal/app/web_*`、export 脚本、Snapshot / Revert 前端入口和门禁脚本自身的影响范围。
- `agent-regression-check.ps1` 只校验安全边界和文档锚点，不保存或输出真实敏感值。

建议验证：

- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -List`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly`

### 5. 外部对标和路线文档

状态：RAC-11 已审查，见 `docs/ACP_ROUTE_DOC_REVIEW_RAC11.md`。审查中已收紧竞品雷达、ACP capability draft 和 session revert plan 文档的承诺边界，确认它们只作为路线依据或只读草案，不代表生产能力已经开放。

范围：

- `docs/COMPETITOR_UPDATE_RADAR.md`
- `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`
- `docs/SESSION_SNAPSHOT_REVERT_PLAN.md`

审查重点：

- 竞品雷达只作为路线依据，不引入未经确认的实现承诺。
- ACP capability draft 不能声明完整 ACP-compliant Agent，只能声明当前只读草案。
- session revert plan 明确只读预览，不执行恢复。

建议验证：

- `rg -n "只读|不执行|blocked|capability|revert plan|ACP" docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md`
- `git diff --check -- docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md`

### 6. 共享索引、API 和进度收尾

状态：RAC-12 已审查，见 `docs/ACP_SHARED_DOC_REVIEW_RAC12.md`。审查中已补 API 只读边界，确认共享索引、API 和进度文档只记录当前本地只读接口、审查状态和最终整体验证入口，不把 capability draft、session snapshot 或 revert plan 写成生产承诺。

范围：

- `DEV_PROGRESS.md`
- `docs/API.md`
- `docs/INDEX.md`
- `docs/ACP_REVIEW_SPLIT_PLAN.md`
- `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`

审查重点：

- `DEV_PROGRESS.md` 只记录安全元数据、验证命令和当前阶段，不记录真实密钥值。
- `docs/API.md` 只描述当前只读接口，不把草案能力写成生产承诺。
- `docs/INDEX.md` 指向当前活跃入口，不展开过长历史日志。
- 本文件只记录提交拆分方案，不保存 `.alaric/` 报告内容。

建议验证：

- `git diff --check -- DEV_PROGRESS.md docs\API.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly`

## 最终整体验证

所有提交块都审查完成后，至少运行：

- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1`
- `go test -count=1 ./cmd/alaric-acp ./internal/acp ./internal/app`
- `cd frontend && npm run lint`
- `cd frontend && npm test`
- `cd frontend && npm run build:embed`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly`

## 下一步

RAC-01 到 RAC-12 已覆盖 6 个提交块。下一步不是继续增加 ACP fixture，而是先运行最终整体验证，然后按本拆分方案进入提交前整理或人工复核。重点确认所有提交块仍满足默认不执行真实 runner、不发布 remote ACP endpoint、不保存私有 payload、不提交 `.alaric/` 本地报告的边界。

## 提交前整理状态

更新时间：2026-07-03

当前 `git status --short` 显示尚未 stage 或 commit。未跟踪文件均落在 ACP / RAC 源码、测试、脚本或文档范围内；`git ls-files --others --exclude-standard` 未列出 `.env`、`.alaric/`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告。

为降低 partial staging 风险，提交前建议按文件级分 6 块执行：

1. ACP adapter 与 runner activation 核心
   `cmd/alaric-acp/*`、`internal/acp/*`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`。
2. 只读 Web 能力 endpoint
   `internal/app/web_acp_capabilities*`、`internal/app/web_session_snapshot*`、`internal/app/web_session_revert_plan*`、`internal/app/web_server.go`、`scripts/export-acp-readonly-capabilities.ps1`、`scripts/export-session-snapshot.ps1`、`scripts/export-session-revert-plan.ps1`。
3. 前端 Snapshot / Revert 展示面
   `frontend/src/components/inspector/SnapshotTab*`、`frontend/src/components/inspector/healthCommon.tsx`、`frontend/src/components/layout/Inspector.tsx`、`frontend/src/components/layout/RightContext*`、`frontend/src/i18n/en.json`、`frontend/src/i18n/zh.json`、`frontend/src/styles/globals.css`。
4. 本地 workflow 与门禁
   `scripts/run-local-workflow.ps1`、`scripts/personal-doctor.ps1`、`scripts/pre-commit-local.ps1`、`scripts/test-impact-plan.ps1`、`scripts/agent-regression-check.ps1`、`docs/LOCAL_WORKFLOWS.md`。
5. 外部对标和路线文档
   `docs/COMPETITOR_UPDATE_RADAR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/SESSION_SNAPSHOT_REVERT_PLAN.md`。
6. 共享索引、API、审查记录和进度收尾
   `DEV_PROGRESS.md`、`docs/API.md`、`docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_CORE_REVIEW_RAC07.md`、`docs/ACP_WEB_READONLY_REVIEW_RAC08.md`、`docs/ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md`、`docs/ACP_WORKFLOW_GATE_REVIEW_RAC10.md`、`docs/ACP_ROUTE_DOC_REVIEW_RAC11.md`、`docs/ACP_SHARED_DOC_REVIEW_RAC12.md`。

提交前仍需在每个块 stage 后复核 staged diff。特别是第 6 块会承载共享进度和审查索引，应最后提交，避免早期提交块反复修改同一份索引或进度文件。

当前提交状态：

- 第 1 块已提交：`8ab37b5 feat(acp): add runner activation core`。
- 第 2 块已提交：`105978f feat(acp): add readonly web endpoints`。
- 第 3 块已提交：`6bf7d56 feat(frontend): add snapshot review panel`。
- 第 4 块已提交：`1ee6a55 chore(workflow): cover acp snapshot gates`。
- 第 5 块已提交：`aa61822 docs(acp): clarify readonly route boundaries`。
- 第 6 块正在收尾，将包含共享索引、API、审查记录和进度文档。
