# ACP 核心提交块审查记录

更新时间：2026-07-03

## 范围

RAC-07 只审查 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 1 块：ACP adapter 与 runner activation 核心。

文件范围：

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

## 审查结论

第 1 块可以进入后续 staged diff 审查。默认 CLI / stdio 入口仍不传 `WithACPPromptRunnerActivation`，`session/prompt` 默认返回 refusal / non-executing metadata，不启动真实 runner、不调用 model/tool、不写文件、不访问网络、不保存 prompt/message/runner/final payload。

本轮发现并修复 1 个门禁收紧点：

- `WithACPPromptRunnerActivation` 之前会把空 `PermissionDecision` 规范化为 `selected`。虽然仍需要 runner、no-op 和 operator confirmation，但 permission decision 本身不是显式 gate。现在 `internal/acp` 记录 `permissionDecisionProvided`，缺显式 permission decision 时不进入 runner，继续走默认 `prompt_run_registry_non_executing_skeleton` / `StopReason=refusal`。

## 已确认边界

- `cmd/alaric-acp` 默认构造仍是 `acp.NewServer(version).Serve(stdin, stdout)`，不传 activation option。
- `session/prompt` 只有 runner、`NoOpEnabled=true`、`OperatorConfirmed=true`、显式 `PermissionDecision` 同时满足时，才会进入 no-op runner 分支。
- 要求本地 permission resume 但未确认时，`session/prompt` 不调用 runner，只输出 `prompt_runner_permission_wait_update` 并 refusal。
- resume confirmed 后只恢复到 no-op runner lifecycle update，不启动真实 model/tool runner。
- `ACPNoOpPromptRunner` 输出只包含安全摘要、状态、计数、stop reason 和布尔边界。

## 验证

- `gofmt -w internal\acp\server.go internal\acp\server_test.go`
- `go test -run "TestACPNoOpPromptRunner|TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestRunSessionPromptReturnsNonExecutingRefusal|TestNoOpPromptRunnerRequiresExplicitEnablementInCLIContext" -count=1 ./internal/acp ./cmd/alaric-acp`
- `go test -count=1 ./cmd/alaric-acp ./internal/acp`

## 后续

RAC-08 应按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 2 块审查只读 Web 能力 endpoint 和导出脚本，重点确认 endpoint / scripts 仍只读、不执行恢复、不打开真实 runner 或远程入口。
