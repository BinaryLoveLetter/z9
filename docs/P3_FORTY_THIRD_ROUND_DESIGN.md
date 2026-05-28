# P3 第四十三轮执行设计

## 目标

第四十二轮已经让 release preflight 能给出结构化复跑建议。下一阶段建议选择 **local runner 扩大灰度验收**，但仍保持 local runner 默认关闭，不改变普通 Web 任务默认执行路径。

本轮定义 `PV03-P3-54A-D Local runner gray validation matrix`。目标不是扩大权限，也不是直接默认启用 local runner，而是补齐“能不能更安全地扩大灰度”的证据：用固定样本、事件顺序回归、失败回退说明和 Run Details / audit export 复盘来判断 local runner 是否足够稳定。

## 作用

- 为未来是否默认启用 local runner 提供依据，而不是凭感觉切换执行路径。
- 降低真实使用失败率：先固化样本矩阵和失败场景，避免只凭单个 smoke 结果判断。
- 保护用户体验：失败时要能明确看到 fallback reason、validation 状态、artifact 证据和下一步动作。
- 保持风险边界：不默认启用 local runner，不连接 cloud provider，不上传代码，不执行远端写入。
- 提高可复查性：Run Details、audit export 和 release preflight 应能解释 local runner 为什么可用、为什么跳过或为什么失败。

## 当前依据

- `local-runner-preflight` 已是 optional release action，只读检查扩大灰度前置条件。
- `local-runner-smoke` 已是 optional release action，显式选择后运行 gated local runner Web smoke。
- Run Details 已有 timeline、diff summary、unified diff、validation evidence 和 delivery summary。
- audit export 已能导出 task_run、final_report、timeline、diff、validation evidence 和安全摘要。
- release preflight 已有 rerun plan，能解释 optional failure 不阻断 required preflight。

## 执行原则

1. 默认关闭：本轮不改变 local runner 默认关闭策略。
2. 样本优先：先定义小型样本矩阵，再决定是否补测试或 smoke。
3. 事件稳定：重点验证 prepared、started、artifact_ready、completed、failed、validation retry 等事件顺序。
4. 复盘完整：失败与跳过必须能在 Run Details、audit export 和 preflight 中解释清楚。
5. no secrets：样本、fixture、日志和文档不记录真实 API key、token、cookie、Bearer value、密码或 private value。

## PV03-P3-54 Local runner gray validation matrix

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-54A | Gray sample matrix | 已完成。新增只读灰度样本矩阵，覆盖成功、validation failed、retry resolved、retry failed、artifact missing 和 runner unavailable | `go test -count=1 ./internal/app -run "TestWebLocalRunnerGray"` |
| PV03-P3-54B | Event order regression | 已完成。固化 local runner prepared -> started -> completed 顺序、final report、timeline artifact 和 validation evidence 行为 | `go test -count=1 ./internal/app -run "TestWebStartLocalRunnerGray|Test.*LocalRunner|Test.*Runner.*Event|Test.*Validation"` |
| PV03-P3-54C | Failure and fallback review | 已完成。默认关闭时保留 legacy harness fallback reason，失败/跳过仍由 validation evidence、preflight rerun plan、Run Details 和 audit export 复盘 | `go test -count=1 ./internal/app -run "TestWebAuditExport|TestWebReleasePreflight|TestWebStartLocalRunnerDefaultDisabled"` |
| PV03-P3-54D | Docs and progress closeout | 已完成。更新统一 backlog、长期复盘、local runner 说明和进度记录，记录第四十三轮完成状态与剩余边界 | `git diff --check` |

## 建议实现切片

### 54A：样本矩阵

已写入 `internal/app/web_local_runner_gray_matrix.go`，定义以下样本：

- happy path：runner 完成并生成 timeline、diff summary、final report。
- validation failed：验证失败后进入 blocked/review 状态。
- retry resolved：第一次验证失败，重试后通过。
- retry failed：重试后仍失败，final report 保留失败验证证据。
- artifact missing：runner 完成但缺少 diff 或 timeline 时要明确 missing evidence。
- runner unavailable：runner 不可用时 fallback reason 可见。

### 54B：事件顺序

- 固化 runner event 到 session event 的映射。
- 验证 final report 必须在关键执行事件之后生成。
- 验证 timeline artifact 和 validation evidence artifact 不吞掉失败事件。
- 验证 retry 场景中 validation summary 数量和顺序稳定。

### 54C：失败复盘

- Run Details 中能看到 retry、validation evidence、blocked reason 和 next action。
- audit export 中能看到安全字段，不包含完整命令输出。
- release preflight rerun plan 对 optional `local-runner-smoke` failure 只给 review 建议，不改变 required 阻断规则。

## 覆盖边界

- 覆盖：local runner 扩大灰度前的样本矩阵、事件顺序、失败复盘、文档说明和 smoke。
- 不覆盖：默认启用 local runner、真实长任务执行、真实 cloud runner、远端写入、GitHub PR 写入、完整命令输出归档。
- 不改变：现有 release checklist required/optional 规则、heavy validation 默认关闭、cloud runner no-upload 边界。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "Test.*LocalRunner|Test.*Runner.*Event|Test.*Validation|TestWebAuditExport|TestWebReleasePreflight"`
- 前端 smoke：`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`git diff --check`
- 敏感信息扫描：扫描新增代码、fixture 和文档，确认未写入真实 API key、token、cookie、Bearer value、密码或 private value。

## 收口预期

`PV03-P3-54A-D` 已完成。项目现在具备一份可复查的 local runner 扩大灰度证据矩阵，并用 focused Go 测试固化样本覆盖、事件顺序、validation evidence 收口和默认关闭 fallback 证据。

当前结论仍是：local runner 可以继续作为显式灰度路径验证，但不默认启用。下一轮若继续推进，应继续基于样本、测试和复盘证据判断，而不是凭单次 smoke 结果切换默认执行后端。
