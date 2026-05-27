# P3 长期方向执行设计

## 目标

本文档把 `PV03-P3-01` 到 `PV03-P3-04` 从方向性描述拆成可执行、可验收的下一批任务。P3 不是发布阻断项，执行时仍遵守当前安全基线：高风险操作必须审批，真实凭据不落库，远端写入默认 dry-run，验证结果和降级原因必须可复盘。

## 当前前提

- P1/P2 backlog 已完成第一版闭环，任务状态、Run Details、GitHub / PR、桌面安全输入、环境 profile 和自动验证策略都有可用基础。
- 本阶段不直接建设云端平台、团队后台或外部 SaaS 集成全量能力。
- P3 第一轮只做本地可验证的最小产品骨架，再决定是否连接真实外部服务。

## 执行原则

1. 先建本地契约，再接外部系统：Webhook、GitHub issue、Slack 等入口先抽象成统一 trigger event。
2. 先只读和 dry-run，再允许写入：外部触发、PR 回复、任务执行和通知都必须有审批或策略约束。
3. 先单机审计，再团队治理：把本机任务、工具、审批、敏感信息阻断导出清楚，再考虑账号和角色。
4. 先复用现有编排：继续复用 session events、task run、environment profiles、release checklist、GitHub handlers 和 desktop audit，不另造平行系统。

## PV03-P3-01 Automations 外部触发

### 范围

把现有本地 automation/goal 能力扩展为统一 trigger intake，先支持本地 Webhook smoke 和 GitHub issue payload dry-run，不直接接 Slack 真实写入。

### 第一批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-01A | trigger event 数据模型 | 已完成第一版：新增统一 trigger event 类型、SQLite 持久化、非空 dedupe key 去重 upsert、payload_summary 递归脱敏和 received_at/status 查询基础 | `go test -count=1 ./internal/db -run "TestTriggerEvent"` |
| PV03-P3-01B | 本地 Webhook intake | 已完成第一版：新增受 `ALARIC_TRIGGER_TOKEN` 保护的 `/api/triggers/webhook` 本地 intake 端点；默认只记录 trigger event，返回 `executed:false`，不自动执行任务 | `go test -count=1 ./internal/app -run "TestHandleTriggerWebhook"` |
| PV03-P3-01C | trigger 到本地任务 dry-run | 已完成第一版：新增 `/api/triggers/start`，默认只把 trigger event 转换为任务候选和 dry-run 预览；`confirm=true` 才进入本地 start flow 并标记 `converted` | `go test -count=1 ./internal/app -run "TestHandleTriggerStart"` |
| PV03-P3-01D | 运行历史和失败策略 | 已完成后端第一版：`TriggerEvent` 记录 `status_reason`，新增 `/api/triggers/history` 输出最近触发、状态计数和下一步动作；前端详情入口后续可复用该接口 | `go test -count=1 ./internal/app -run "TestHandleTriggerHistory|TestBuildTriggerHistorySummary"` |

### 暂不做

- 不直接保存 Slack bot token、GitHub App private key 或第三方 webhook secret 明文。
- 不让外部 payload 默认触发真实代码修改。

## PV03-P3-02 团队级治理和审计

### 范围

先做单机可导出的治理证据：策略快照、审批记录、工具调用摘要、文件变更摘要、GitHub 写入 dry-run/confirm 记录和敏感信息阻断记录。

### 第一批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-02A | audit export schema | 已完成第一版：从 `task.run`、`run.report`、`run.artifact` session events 生成审计包 schema，包含任务状态、最终报告、证据门禁、验证摘要、变更文件和 timeline 摘要，不包含原始密钥、完整大文件内容或完整 shell 输出 | `go test -count=1 ./internal/app -run "TestWebAuditExport"` |
| PV03-P3-02B | 审计导出接口 | 已完成第一版：新增只读 `/api/audit/export?session_id=...&run_id=...`，按 session/run 从本地事件库导出审计包，响应继续使用脱敏摘要 | `go test -count=1 ./internal/app -run "Test(WebAuditExport|HandleAuditExport)"` |
| PV03-P3-02C | 策略快照 | 已完成第一版：Web run 开始时记录权限模式、sandbox 状态、允许/禁止命令、执行策略 allow/ask/deny 和敏感规则摘要，并写入 `final_report.policy_snapshot` 供审计导出复用 | `go test -count=1 ./internal/app -run "Test(PolicySnapshot|WebAuditExport|HandleAuditExport|WebHarnessHTTPFlowPollsToolEventsAndPersistsMessages)"` |
| PV03-P3-02D | 前端导出入口 | 已完成第一版：Run Details 展开区新增审计包下载按钮，调用 `/api/audit/export` 下载当前 run 的脱敏 JSON，不新增独立面板 | `npm run build`（frontend）；`go test -count=1 ./internal/app -run "Test(WebAuditExport|HandleAuditExport)"` |

### 暂不做

- 不建设多人账号、角色权限和集中后台。
- 不把审计日志上传到外部服务。

## PV03-P3-03 云端托管任务

### 范围

这一项风险和成本最高，第一轮只做本地远程执行抽象设计和兼容层，不实现真实云 runner。

### 第一批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-03A | runner interface 设计 | 已完成第一版：新增 `internal/runner` 契约包，定义 local/worktree/cloud runner 的 `Prepare`、`Run`、`Events`、`CollectArtifacts`、`Cleanup` 最小接口、事件流、artifact 和不可用错误分类 | `go test -count=1 ./internal/runner` |
| PV03-P3-03B | local runner 适配 | 已完成第一版：新增 `LocalRunner`，把现有本地 harness 执行形态映射到 runner interface；本切片不接管 `/api/start` 生产路径，行为不变 | `go test -count=1 ./internal/runner`；`go test -count=1 ./internal/app -run "TestPlanWebStart|TestHandleStart|TestHandleTrigger|TestHandleGitHubCommentStart"` |
| PV03-P3-03C | cloud runner stub | 已完成第一版：新增 `CloudStubRunner`，实现 runner 契约但不执行远程任务，明确返回未配置、未实现、权限不足等 `UnavailableError` 和 skipped artifact | `go test -count=1 ./internal/runner` |
| PV03-P3-03D | 环境包契约 | 已完成第一版：`runner.EnvironmentPackage` 定义仓库信息、profile 摘要、允许/禁止命令、验证命令和敏感规则摘要；Web run metadata 会生成 `runner_environment` 供后续 runner 复用 | `go test -count=1 ./internal/runner`；`go test -count=1 ./internal/app -run "Test(RunnerEnvironmentForPlanUsesActiveProfile|PlanWebStartAttachesCapabilityPlan|BuildWebCapabilityPlan|HandleCapabilityPlan)"` |

### 暂不做

- 不创建云端队列、远程 devbox、账号同步或计费能力。
- 不把本地仓库代码自动上传到远端。

## PV03-P3-04 Codex-like 编排深化

### 范围

减少显性 UI 操作，把已有能力变成更稳定的上下文自动选择：任务开始前自动判断需要哪些工具、结束前自动核对证据是否足够。

### 第一批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-04A | capability planner | 已完成第一版：基于任务、工作区和可用能力生成能力计划，覆盖 workspace、shell、git、GitHub、desktop、vision、证据和审批建议；`/api/start` 会写入 `capability_plan` metadata，`/api/capability/plan` 可单独预览 | `go test -count=1 ./internal/app -run "Test(BuildWebCapabilityPlan|HandleCapabilityPlan|PlanWebStartAttachesCapabilityPlan|PlanWebStart)"` |
| PV03-P3-04B | evidence gate | 已完成第一版：`final_report` 增加 `evidence_gate`，按 capability planner 要求检查 `final_report`、`validation_summary`、`git_diff`、`changed_files`、`github_status` 等证据；缺失时写入 `remaining_risks` 和 `next_steps` | `go test -count=1 ./internal/app -run "Test(WebEvidenceGate|WebFinalReport|HandleStart.*Final|HandleStart.*Validation|HandleStartRunsAutoValidation|HandleStartRetriesOnceAfterValidationFailure|PlanWebStart)"` |
| PV03-P3-04C | 降级统一提示 | 已完成第一版：`capability_plan` 新增统一 `degradations`，覆盖 GitHub、desktop、vision 和 cloud runner 的不可用原因、影响和下一步动作 | `go test -count=1 ./internal/app -run "TestBuildWebCapabilityPlan|TestHandleCapabilityPlan|TestPlanWebStartAttachesCapabilityPlan"` |
| PV03-P3-04D | 少 UI 入口整理 | 已完成第一版：Run Details 展开区集中展示 `capability_status`、`policy_snapshot` 和 `runner_environment` 摘要，把自动编排依据沉淀到任务流复盘入口，不新增独立面板 | `npm run lint`（frontend）；`npm run build`（frontend） |

### 暂不做

- 不隐藏高风险审批。
- 不删除已有可见入口，除非有清晰迁移路径和回归验证。

## 推荐执行顺序

1. `PV03-P3-01A` 到 `PV03-P3-01C`：做本地 Webhook intake 和任务 dry-run。
2. `PV03-P3-03A` 到 `PV03-P3-03C`：只做 runner interface 和 cloud stub，为未来云端化留接口。

## 第一轮收口

`PV03-P3-01A` 到 `PV03-P3-01D`、`PV03-P3-02A-D` 审计主线、`PV03-P3-03A-D` runner 主线和 `PV03-P3-04A-D` 编排深化第一轮均已完成。下一步不再追加本轮编号任务，建议先做 P3 第二轮设计，再基于真实使用反馈选择新的小切片。
