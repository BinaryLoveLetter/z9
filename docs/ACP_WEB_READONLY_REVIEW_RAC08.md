# ACP Web 只读能力提交块审查记录（RAC-08）

日期：2026-07-03

## 结论

RAC-08 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 2 块完成审查。只读 Web endpoint 和导出脚本仍保持本地只读边界：不执行恢复、不调用真实 runner、不生成破坏性命令、不保存 prompt body、message body、event data、audit input、diff、文件内容或完整输出。

本轮只做了一处行为收紧：`GET /api/session/snapshot` 现在会先校验非法 `session_id`，再检查 DB 可用性。这样即使 DB 不可用，明显非法的 `session_id` 也会按输入错误返回 `400`，与 `/api/acp/capabilities` 的输入门禁一致。

## 审查范围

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

## 后端 endpoint 边界

- `/api/acp/capabilities` 只接受 `GET`，返回 ACP capability draft；`compliantAgent=false`，baseline method、terminal、fs write、session delete 和 destructive restore 都保持不可用。
- `/api/session/snapshot` 只接受 `GET`，返回 session 元数据、runtime 计数、latest event key 摘要、permission audit 摘要和 Goal 摘要；不返回 message body、event data 或 audit input。
- `/api/session/revert-plan` 只接受 `GET`，只读取当前工作目录固定 ignored 报告 `.alaric/snapshots/revert-plan.json`；报告缺失时返回结构化 unavailable。
- `session revert plan` response 会重新 normalize 输入报告，强制 `revert_plan.executes_revert=false`、`revert_plan.destructive_command_generated=false`，并把敏感策略重置为 read-only / non-destructive。
- `web_server.go` 只注册 Web route，不新增 ACP remote transport、runner start 或 restore route。

## 导出脚本边界

- `export-acp-readonly-capabilities.ps1` 只访问 loopback URL；Web 可用时优先读 `/api/acp/capabilities`，旧构建退回 `/api/status` 和 `/api/session/snapshot` 生成只读 draft。
- `export-session-snapshot.ps1` 只访问 loopback `/api/session/snapshot`，并刷新/读取 ignored worktree summary 合并 fingerprint。
- `export-session-revert-plan.ps1` 只读取 ignored snapshot、worktree summary、worktree review plan 和 review decision summary，写入 ignored JSON/Markdown 计划。
- 三个脚本写入或读取本地报告前都会校验路径在仓库内，并要求目标或输入路径被 `git check-ignore` 命中。
- 脚本中没有 `Remove-Item`、`git restore`、`git checkout`、`git reset`、`git clean` 或非 GET Web 写调用。

## 测试补强

新增 `TestHandleSessionSnapshotRejectsUnsupportedInputs`：

- `POST /api/session/snapshot` 返回 `405`。
- 非法 `session_id` 返回 `400`，并且该校验不依赖 DB 可用性。

## 验证记录

本轮已执行：

- `gofmt -w internal\app\web_session_snapshot.go internal\app\web_session_snapshot_test.go` 已执行。
- `go test -run "TestHandleACP|TestHandleSessionSnapshot|TestHandleSessionRevertPlan" -count=1 ./internal/app` 已通过。
- `go test -count=1 ./internal/app` 已通过。
- `go test -count=1 ./cmd/alaric-acp ./internal/acp ./internal/app` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-acp-readonly-capabilities.ps1 -OutputPath .alaric/acp/capabilities-draft.json` 已通过；当前本地 Web 未启动，报告按预期为 `status=skipped`、`failure=server_unavailable`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-snapshot.ps1 -OutputPath .alaric/snapshots/latest.json` 已通过；当前本地 Web 未启动，报告按预期为 `status=skipped`、`failure=server_unavailable`，worktree 状态为 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-revert-plan.ps1 -SnapshotPath .alaric/snapshots/latest.json -OutputPath .alaric/snapshots/revert-plan.json -MarkdownPath .alaric/snapshots/revert-plan.md` 已通过；当前因 snapshot unavailable，报告按预期为 `status=unavailable`、`failure=snapshot_unavailable`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=12343`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

## 剩余风险

- 当前 `session-revert-plan` 仍只是计划预览，不提供真实 restore。任何真实 restore 都必须另行设计显式人工确认、敏感路径阻断、untracked 删除风险处理和独立验证。
- Web draft 仍不是 ACP JSON-RPC `initialize` 响应，不代表公开 ACP server；真实 ACP remote transport 仍关闭。

## 下一步

RAC-09：按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 3 块审查前端 Snapshot / Revert 展示面，确认 UI 只展示 readonly / blocked / local-only 状态，不提供执行恢复按钮，并补前端 lint / test / build 验证。
