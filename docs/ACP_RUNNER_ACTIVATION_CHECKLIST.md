# ACP Runner Activation 稳定门禁清单

更新时间：2026-07-03

## 用途

本清单是 RAC-01 的交付物，用来替代继续新增 ACP-68、ACP-69 这类同形 fixture。后续真实 runner 激活工作必须先对照本清单，不再通过加长 Go 类型名或 regression marker 表达进度。

当前冻结基线是 ACP-67：

- `ACPRunnerPreflightGate` 当前计数为 `RequiredGateCount=79`、`PassedGateCount=23`、`BlockedGateCount=56`。
- ACP-67 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up fixture 当前 `CheckCount=78`，blocked reason 为 7 个。
- 默认行为仍是非执行：`session/prompt` 不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不写 prompt/message/payload。

RAC-02 已补 `ACPPromptRunner` 接口和默认关闭的 `ACPNoOpPromptRunner`。RAC-03 已补 `WithACPPromptRunnerActivation` 本地 option，把 `session/prompt` 做成默认关闭的可切换入口；只有同时传入 runner、启用 no-op、具备 operator confirmation 并提供显式 permission decision 时才进入 no-op runner。RAC-04 已把 no-op runner 事件映射为额外 lifecycle `session/update`，只输出固定安全摘要。RAC-05 已补本地 permission resume gate：显式要求 resume confirmation 时，未确认不会调用 runner，只返回安全 permission wait update。RAC-07 已审查核心提交块并收紧缺显式 permission decision 的 fail-closed 行为。默认 CLI / stdio 路径仍走 ACP-67 refusal / non-executing metadata。

## 冻结门禁

| 门禁 | 必须保持 | 当前锚点 | 后续动作 |
| --- | --- | --- | --- |
| 执行入口 | 默认 `session/prompt` 返回 refusal / non-executing metadata | `internal/acp/server.go`、`cmd/alaric-acp` | RAC-03 已加默认关闭 option，默认仍不得执行 |
| Runner 调用 | `CallsModelRunner=false`、`CallsToolRunner=false` | `ACPRunnerPreflightGate` 与 prompt local meta | RAC-02 只允许 no-op runner 显式路径 |
| 工具和文件副作用 | `ExecutesTools=false`、`WritesFiles=false` | `ACPRunnerPreflightReport`、CLI metadata | 真实 tool runner 必须独立审批 |
| Prompt 生命周期 | 不完成真实 prompt turn，不 dispatch client response | prompt turn quarantine / handoff / commit fixture | no-op 闭环只能写安全状态，不写正文 payload |
| Payload 存储 | 不保存 prompt body、message body、event data、runner input/output、tool output、diff、file content、stdout/stderr | no-store flags 与 regression marker | 任何新增字段默认只存摘要、计数、布尔值 |
| Permission | 不派发真实 client permission request，不等待真实 client response | permission wire skeleton、本地 resume gate | RAC-05 已补本地显式 resume gate，真实 client wire 仍保持 skeleton |
| 远程入口 | 不发布远程 ACP endpoint，不接受 remote client | remote transport / auth / endpoint publication fixture | 本地 no-op runner 不得顺带开放远程 endpoint |
| Run registry | 不 close/cleanup/apply retention/delete expired entries | run registry close/cleanup/retention fixture | 后续实现必须先有 dry-run 与回滚验证 |
| Audit 输出 | 不 approve/export/publish/archive/review/finalize 真实 audit payload | audit export/archive/finalize fixture | 只允许安全摘要和计数 |
| 配置和密钥 | 不读取、不写入、不记录真实密钥值 | 项目安全规则与 pre-commit secret scan | 只记录环境变量名、配置路径和安全状态 |

## RAC-02 进入条件

RAC-02 只做 `ACPPromptRunner` 接口与 no-op runner，不接真实模型、不接真实工具。进入 RAC-02 前必须满足：

- 保留 ACP-67 冻结说明和本清单链接。
- 不新增 ACP-68 或更长同形 fixture。
- `session/prompt` 默认仍走当前 refusal 路径。
- 新增 runner 接口不得接收或返回需要落盘的 prompt body、message body、tool output、diff、file content 或完整 stdout/stderr。
- no-op runner 只能产生固定安全事件、状态和最终摘要。
- no-op runner 入口必须受显式本地配置或测试 fixture 控制，不能被外部请求隐式打开。
- 测试必须覆盖默认关闭路径和 no-op 显式开启路径。

## RAC-02 验收清单

- `ACPPromptRunner` 接口能表达 session id、adapter run id、cancel signal、permission decision、event stream 和 final response envelope。
- no-op runner 不调用 model、不调用 tool、不写文件、不访问网络、不读取私有配置。
- no-op runner 的输出只包含安全摘要、状态、计数、stop reason 和布尔边界。
- 默认配置下 `session/prompt` 的可观察行为与 ACP-67 一致。
- 显式 no-op 路径能完成一次状态机流转：prompt run created、preflight checked、runner invoked、event consumed、final response prepared、prompt run completed。
- no-op 路径仍不保存 prompt body、message body、runner input/output、event payload 原文或 final response payload。
- cancel、permission denied、runner error 都有确定的 stop reason 和安全摘要。

## 推荐验证

RAC-02 或后续修改至少运行：

- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp`
- `go test -run "TestACPNoOpPromptRunner|TestNoOpPromptRunnerRequiresExplicitEnablementInCLIContext|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp`
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -Quiet -TrustFreshRepoMap`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly`

RAC-02 已覆盖 no-op runner 正向、默认关闭、cancel、permission denied、runner error 和 CLI 可见默认关闭路径。如后续 RAC-03 修改真实 `session/prompt` 状态机，需要继续补默认关闭入口测试和显式开关测试。

## RAC-03 验收清单

- `NewServer` 默认不配置 runner，`cmd/alaric-acp` 不传 activation option。
- `WithACPPromptRunnerActivation` 只接受内存态 runner、no-op 开关、operator confirmation 和显式 permission decision；不读取 `.env`、私有配置或真实密钥值。
- 缺 runner、缺 no-op 开关、缺 operator confirmation 或缺显式 permission decision 时，`session/prompt` 仍返回 `prompt_run_registry_non_executing_skeleton` / `StopReason=refusal`。
- 显式 no-op 入口只调用 `ACPNoOpPromptRunner`，可返回 `noop_runner_completed`、`noop_runner_permission_denied` 或 `noop_runner_error`，并继续不调用 model/tool、不写文件、不访问网络、不保存 payload。
- 默认 CLI prompt 测试必须保持 refusal；internal/acp 测试覆盖显式 no-op 成功、permission denied 和 runner error。

## RAC-04 验收清单

- 显式 no-op runner 返回事件后，`session/prompt` 先保留 run registry pending update，再追加 `prompt_runner_noop_lifecycle_update`。
- lifecycle update 使用 `session/update` plan notification，只包含 `ACPPromptRunnerEvent.SafeSummary` 和 final safe summary，不包含 prompt 原文、runner input/output、tool output、stdout/stderr 或私有配置值。
- lifecycle update 的 plan entries 必须为 completed 状态；最终 prompt response 的 `PendingUpdatesFlushed` 能反映初始 pending update 与 lifecycle update 两条 flush。
- permission denied 和 runner error 也要 flush lifecycle update，并映射为确定 stop reason。
- 默认 CLI / stdio 路径仍不传 activation option，不新增 no-op lifecycle update。

## RAC-05 验收清单

- `WithACPPromptRunnerActivation` 只用内存态字段表达 `RequirePermissionResume` 和 `PermissionResumeConfirmed`，不读取 `.env`、私有配置或真实密钥值。
- 显式 no-op runner 路径要求 permission resume 但未确认时，`session/prompt` 不调用 runner，追加 `prompt_runner_permission_wait_update`，最终返回 `StopReason=refusal` / `Mode=prompt_runner_permission_wait_required`。
- permission wait update 只包含固定安全 plan entries，不包含 prompt 原文、runner input/output、tool output、stdout/stderr 或 permission wire payload。
- permission resume confirmed 后，`ACPPromptRunnerRequest` 必须携带 resume gate 布尔值，并继续进入 no-op runner lifecycle update。
- 默认 CLI / stdio 路径仍不传 activation option，不创建本地 resume gate，也不派发真实 client permission request。

## RAC-07 核心审查结论

- `cmd/alaric-acp` 默认构造仍不传 activation option。
- `internal/acp` 已增加 `permissionDecisionProvided` 私有门禁；缺显式 `PermissionDecision` 时不调用 runner。
- 新增测试覆盖缺显式 permission decision 时 runner 调用次数为 0，并保持默认 refusal / non-executing metadata。
- 第 1 个提交块审查记录见 `ACP_CORE_REVIEW_RAC07.md`。
