# P3 第三轮执行设计

## 目标

P3 第一轮完成 trigger、审计、runner 契约和编排证据；第二轮补齐 trigger 前端复盘、任务级 diff 证据和 local runner 灰度接管。第三轮不扩张到真实云端或团队后台，先把已经接入的灰度链路做成可观察、可回退、可验证的本地闭环。

第三轮重点处理三类问题：

- local runner 已能在内部开关下接管 `/api/start`，但前端和审计里还缺少清晰的灰度状态、回退原因和现场验证入口。
- trigger 已能 dry-run/confirm 启动任务，但缺少失败重试和重复事件处理的前端闭环。
- 审计包已有多类证据，但还缺少面向“交付前复核”的轻量摘要，用户需要快速判断这一轮是否能交。

## 执行原则

1. 默认关闭高风险路径：`local_runner_enabled` 继续默认关闭，第三轮只增加可见性和 smoke，不默认切换用户行为。
2. 先本地 smoke，再考虑默认启用：local runner 必须通过真实 Web run smoke 和审计复核后，才讨论扩大使用面。
3. 先展示已有证据，不制造新协议：Run Details、audit export、session events 已经够用，优先复用。
4. 失败必须可复盘：runner fallback、trigger retry、审计摘要都要保留原因和下一步动作。

## PV03-P3-08 Local Runner 灰度可见性

### 范围

把 `local_runner_enabled` 从隐藏内部开关变成可复盘的本地灰度能力：Run Details 能看见当前 run 是 legacy harness 还是 local runner，settings API 能读写该开关，测试能证明默认关闭不变。

### 第三批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-08A | Run Details 展示 runner plan | 已完成第一版：Run Details 的运行上下文显示 `runner_plan.execution_mode`、`target_kind`、fallback reason 和 environment package version；不新增独立面板 | `npm run lint`；`npm run build` |
| PV03-P3-08B | Settings API 覆盖 local runner 开关 | 已完成第一版：`/api/settings` GET/POST 明确覆盖 `local_runner_enabled`，默认值为 false，写入 `.alaric/settings.json` 后可恢复读取 | `go test -count=1 ./internal/app -run "TestHandleSettings"` |
| PV03-P3-08C | local runner Web smoke | 已完成第一版：新增只在显式环境变量启用时运行的本地 smoke，打开 `local_runner_enabled` 后启动一次 Web run，确认 runner plan、task_run、final report 和 artifact 可复盘 | `ALARIC_LOCAL_RUNNER_SMOKE=1 go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v` |

### 暂不做

- 不默认启用 local runner。
- 不接入 cloud runner。
- 不新增前端高风险“一键切换执行后端”入口；先通过 settings API 和文档化 smoke 验证。

## PV03-P3-09 Trigger 失败复盘和重试

### 范围

基于已有 trigger history / dry-run / confirm，补齐失败事件的可操作复盘：用户能看见失败原因、重新 dry-run、确认重试，并且 dedupe 语义不被绕过。

### 第三批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-09A | Trigger retry dry-run | 对 `failed` / `skipped` trigger event 支持重新 dry-run，返回任务候选和原失败原因；不修改事件状态 | `go test -count=1 ./internal/app -run "TestHandleTriggerStart"` |
| PV03-P3-09B | Trigger retry confirm | 用户确认后允许对失败事件重新启动本地任务，记录 retry metadata 和新的 converted 状态原因 | `go test -count=1 ./internal/app -run "TestHandleTrigger(Start|History)"` |
| PV03-P3-09C | 前端失败复盘入口 | Trigger History 对失败/跳过事件显示更明确的重试入口、失败原因和 dry-run 预览；保持 remote_write false | `npm run lint`；`npm run build` |

### 暂不做

- 不自动重试外部触发。
- 不绕过 dedupe key 创建新事件。
- 不把失败 payload 原文展示到前端，只展示脱敏摘要。

## PV03-P3-10 交付前审计摘要

### 范围

把 audit export 中已有的 final report、evidence gate、validation、diff summary 和 runner plan 汇总成轻量交付摘要，帮助用户快速判断当前 run 是否可交付。

### 第三批任务

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-10A | audit delivery summary schema | 审计导出新增 `delivery_summary`，包含 overall_status、validation_status、diff_files、runner_mode、missing_evidence 和 recommended_next_action | `go test -count=1 ./internal/app -run "TestWebAuditExport"` |
| PV03-P3-10B | Run Details 展示交付摘要 | Run Details 展示交付摘要的状态和下一步动作；不替代详细验证、文件和风险列表 | `npm run lint`；`npm run build` |
| PV03-P3-10C | 交付摘要下载兼容 | audit JSON 下载继续兼容旧字段，新增摘要不包含完整 diff、完整 shell 输出或敏感值 | `go test -count=1 ./internal/app -run "Test(HandleAuditExport|WebAuditExport)"` |

### 暂不做

- 不自动发布、push、创建 PR 或远端评论。
- 不把审计包上传到外部服务。
- 不用交付摘要替代人工复核。

## 推荐执行顺序

1. 先做 `PV03-P3-08A-B`：让 local runner 灰度状态可见、可配置、可测试。
2. 再做 `PV03-P3-10A`：把 runner mode、证据门禁和 diff 摘要合成可读交付判断。
3. 最后做 `PV03-P3-09A-C`：trigger 重试会触达任务启动路径，等 runner 可见性更稳后再做。

## 第一轮建议切片

下一轮建议做 `PV03-P3-10A audit delivery summary schema`。`PV03-P3-08A-C` 已让 local runner 灰度状态可见、可配置、可显式 smoke，下一步应把 final report、evidence gate、validation、diff summary 和 runner mode 汇总成交付前摘要。
