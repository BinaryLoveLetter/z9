# P3 第二轮执行设计

## 目标

P3 第一轮已经完成本地 trigger、审计导出、runner 契约和 Run Details 编排证据入口。第二轮不直接扩张到真实云端、团队后台或外部 SaaS 全量集成，而是补齐第一轮骨架在真实使用中最容易暴露的三类断点：

- 外部触发已经有后端历史，但前端还缺少可复盘入口。
- Run Details 已能显示最终文件摘要，但单次任务的 diff 证据仍容易和当前工作树混在一起。
- runner 契约已经存在，但 `/api/start` 生产路径仍直接使用旧 harness，runner 还没有进入真实编排链路。

## 执行原则

1. 先补复盘闭环，再加执行能力：能看清楚发生了什么，比更早接入更多入口更重要。
2. 先做只读和摘要，再做写入和远端：trigger 历史、run diff 和 runner 事件都先以本地只读证据落地。
3. 先保留旧路径，再灰度替换：runner 接管生产路径必须有 feature flag 或内部开关，默认行为保持不变。
4. 先小切片验收，再决定下一步：每个任务都必须有明确接口、UI 或测试验收，不接受“顺手重构”。

## PV03-P3-05 Trigger 前端复盘

### 范围

复用后端 `/api/triggers/history` 和 `/api/triggers/start`，让用户能在现有 Inspector 中看到最近外部触发、状态分布、失败原因和 dry-run/confirm 动作。默认不执行真实任务，仍由 `confirm=true` 控制启动。

### 第二批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-05A | Trigger History 面板 | 已完成第一版：Events 面板顶部新增紧凑 trigger 历史视图，显示最近事件、状态计数、失败原因和下一步动作；不新增远端写入能力 | `npm run lint`；`npm run build` |
| PV03-P3-05B | Trigger dry-run 预览入口 | 已完成第一版：单条 trigger event 可调用 `/api/triggers/start` 的默认 dry-run，展示任务候选、prompt 摘要和 `remote_write:false`，不会启动任务 | `npm run lint`；`npm run build`；`go test -count=1 ./internal/app -run "TestHandleTriggerStart"` |
| PV03-P3-05C | Trigger confirm 启动入口 | 已完成第一版：在 dry-run 预览后通过确认框调用 `confirm=true`，启动本地任务后切换到返回的会话并刷新 trigger 历史；失败时保留错误反馈 | `npm run lint`；`npm run build`；`go test -count=1 ./internal/app -run "TestHandleTrigger(Start|History)"` |

### 暂不做

- 不接 Slack bot、GitHub App private key 或第三方 webhook secret 配置界面。
- 不让外部 payload 绕过审批直接修改代码。

## PV03-P3-06 Run-scoped Diff 证据

### 范围

把“本次任务产生了哪些变更”从“当前 Git 工作树状态”里分离出来。第一版只记录脱敏摘要和受限 diff artifact，避免保存大文件、二进制内容或敏感内容。

### 第二批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-06A | run diff artifact schema | 已完成第一版：定义 `run.artifact` 的 `artifact_type=diff_summary`，包含文件路径、变更类型、摘要、来源、截断标记和敏感阻断原因；审计导出新增 `diff_summary` 字段 | `go test -count=1 ./internal/app -run "Test(WebRunDiff|WebAuditExport)"` |
| PV03-P3-06B | Web run 结束时生成 diff artifact | 已完成第一版：final report 阶段会从兼容的 `changed_files` 生成 `diff_summary` run artifact，并继续保留现有 Run Details 的 `changed_files` 字段 | `go test -count=1 ./internal/app -run "Test(WebFinalReport|WebEvidenceGate|WebAuditExport)"` |
| PV03-P3-06C | Run Details 展示 diff artifact | 已完成第一版：Run Details 聚合 `artifact_type=diff_summary` 的文件摘要并优先展示，保留 `final_report.changed_files` 作为兼容 fallback；当前工作树 Changes Tab 继续只表示全局 Git 状态 | `npm run lint`；`npm run build` |

### 暂不做

- 不保存完整大文件 diff、二进制 diff 或疑似密钥内容。
- 不替代 Git 本身的 diff 查看，只做任务级证据摘要。

## PV03-P3-07 Runner 生产路径灰度接管

### 范围

把第一轮的 `internal/runner` 契约逐步接入 Web start 编排，但保持默认行为不变。先做内部计划和事件映射，再让 local runner 在可控开关下跑通同等行为。

### 第二批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-07A | Web start runner plan | 已完成第一版：`/api/start` 会构建 `runner_plan`，记录目标 kind、执行模式、环境包版本和 fallback 原因；默认仍走旧 harness，不接管执行 | `go test -count=1 ./internal/app -run "Test(PlanWebStart|RunnerEnvironmentForPlan|WebHarnessHTTPFlowPollsToolEventsAndPersistsMessages|HandleStartLocalCommand|HandleStartFinalReportIncludesGitSnapshotFiles)"` |
| PV03-P3-07B | runner event 到 session event 映射 | 已完成第一版：新增 runner event 兼容转换层，`prepared/started/completed/failed` 映射为现有 `task_run`，`artifact_ready` 映射为 `timeline` 和可选 `diff_summary` run artifact；执行路径仍未切到 runner | `go test -count=1 ./internal/app -run "Test(WebRunnerEventToSessionEvents|HarnessEventToMap|WebRunTimeline|WebRunDiff|WebAuditExport)"`；`go test -count=1 ./internal/runner` |
| PV03-P3-07C | local runner 灰度执行 | 已完成第一版：新增默认关闭的 `local_runner_enabled` 内部开关；开启时 `/api/start` 通过 `LocalRunner` 适配现有本地 harness 并复用 runner event 映射，默认关闭时仍走旧 harness | `go test -count=1 ./internal/app -run "Test(WebHarnessHTTPFlowPollsToolEventsAndPersistsMessages|WebStartUsesLocalRunnerWhenEnabled|PlanWebStart|RunnerEnvironmentForPlan|HandleStart|Settings)"`；`go test -count=1 ./internal/runner` |

### 暂不做

- 不启用真实 cloud runner。
- 不上传仓库代码、环境变量或未脱敏 artifact 到远端。
- 不改变默认 `/api/start` 用户可见行为，直到灰度路径通过真实 smoke。

## 推荐执行顺序

1. 先做 `PV03-P3-05A`：它只读、风险低，能让外部触发后端能力真正可见。
2. 再做 `PV03-P3-06A-C`：补齐任务级 diff 证据，改善 Run Details 和审计导出价值。
3. 最后做 `PV03-P3-07A-B`：先记录 runner plan，再映射 runner event，不接管执行，为后续灰度替换铺路。

## 第一轮建议切片

本轮建议项已完成。`PV03-P3-05A-C`、`PV03-P3-06A-C` 和 `PV03-P3-07A-C` 均已收口；下一步建议重新规划 P3 第三轮，基于本地 trigger、任务级 diff 证据和 local runner 灰度链路选择新的小切片。
