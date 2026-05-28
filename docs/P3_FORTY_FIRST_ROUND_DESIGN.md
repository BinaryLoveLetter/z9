# P3 第四十一轮执行设计

## 目标

第四十轮已经确认 per-run unified diff artifact 由现有实现覆盖，当前不应继续重复做 diff 证据。第四十一轮转向任务证据链的另一个真实缺口：**验证命令证据收敛**。

本轮定义 `PV03-P3-52A-D Validation evidence summary`。目标是在现有 `validation_start`、`validation_summary`、timeline artifact、final report validation 和 audit export 基础上，补一层单次运行的验证证据摘要，让用户复盘时能更快回答四个问题：

1. 系统建议验证什么。
2. 实际执行了什么。
3. 什么被跳过以及为什么跳过。
4. 当前交付是否因为验证缺失或失败而需要阻断。

## 作用

- 降低复盘成本：用户不需要在 timeline、final report、task_run 和 release checklist 之间来回找验证信息。
- 提高交付可信度：交付前可以明确看到“已跑、失败、跳过、未配置”的验证状态，而不是只看最终文本总结。
- 减少误解：重型验证默认不开启时，应清楚标记 `skipped` 和原因，避免被误读为已经通过。
- 保护安全边界：只保存命令名称、检查 id、状态、摘要、跳过原因和截断后的安全文本，不保存完整命令输出、不记录真实凭据。
- 保持可验证：不需要真实 provider、真实 cloud runner、GitHub 写入或新凭据，主要通过 Go 单测和前端 smoke 验证。

## 当前依据

- `internal/app/auto_validation.go` 已能根据 `validation_strategy` 选择轻量验证，重型验证未启用时会生成 skipped validation summary。
- `internal/app/web_run_timeline.go` 已能把 `validation_start` 和 `validation_summary` 写入 timeline artifact，但字段偏事件级，缺少聚合后的验证证据摘要。
- `frontend/src/components/inspector/RunValidationSummary.tsx` 已能展示 final report validation，但不专门解释“建议但跳过”的检查。
- `frontend/src/components/inspector/RunEvidenceTabs.tsx` 已能展示 timeline 中的验证事件，但用户需要自己拼接原因和结果。
- `internal/app/web_audit_export.go` 已有 audit export 安全白名单，可作为新摘要导出的边界参考。

## 执行原则

1. evidence first：摘要表达证据，不替代真实验证执行，也不伪造通过状态。
2. bounded output：每个检查项、消息、命令和原因都必须截断，不保存完整输出。
3. no secrets：继续复用现有 `webAuditSafeString` / `webRuntimeLogMessage` 类安全路径，禁止记录真实 API key、token、cookie、Bearer value、密码或 private value。
4. compatible：不破坏现有 `validation_summary`、timeline artifact、final report validation、Run Details 和 audit export 兼容路径。
5. no remote write：本轮不执行远端写入，不上传代码，不接真实 cloud runner。

## PV03-P3-52 Validation evidence summary

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-52A | Validation evidence contract | 已完成。定义 `validation_evidence` run artifact schema，包含 recommended、executed、skipped、status、reason、next_action 和安全限制 | `go test -count=1 ./internal/app -run "TestWebRunValidationEvidence"` |
| PV03-P3-52B | Artifact persistence | 已完成。Web run 收口时基于 `validation_start`、`validation_summary`、`task_run.validating` 和 metadata 生成安全 `run.artifact`，`artifact_type=validation_evidence` | `go test -count=1 ./internal/app -run "TestHandleStart.*Validation|TestWebRunValidationEvidence"` |
| PV03-P3-52C | Run Details and audit export compatibility | 已完成。Run Details 能展示验证证据摘要；audit export 只导出白名单字段并保持旧 schema 兼容 | `go test -count=1 ./internal/app -run "TestWebAuditExport"`，`npm run smoke:run-details` |
| PV03-P3-52D | Docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，记录第四十一轮完成状态、验证结果和剩余边界 | `git diff --check` |

## 建议实现切片

### 52A：安全契约

- artifact 顶层字段：`session_id`、`run_id`、`request_id`、`artifact_type=validation_evidence`、`summary`、`status`、`recommended`、`executed`、`skipped`、`next_action`、`timestamp_ms`。
- 每个检查项只保留：`id`、`title`、`status`、`command`、`summary`、`reason`、`source`。
- `command` 只保留 release definition 或测试摘要中的安全命令名，必须截断；不保存 stdout/stderr。
- 对 unknown status、空 id/title、过长文本和疑似敏感文本做降级或过滤。

### 52B：持久化

- 优先从现有事件快照聚合，不新增额外 shell 调用。
- `validation_start` 作为实际执行开始证据；`validation_summary.results` 作为执行结果；`task_run.validating.skipped` 和 heavy validation skipped summary 作为跳过证据。
- 缺少验证事件时生成明确 `status=not_run` 或不生成 artifact，二选一需要在设计中明确；建议只有存在推荐验证或跳过/执行证据时生成，避免空噪声。
- final report 仍保持现有 validation 字段，新增 artifact 只是复盘增强。

### 52C：消费与导出

- Run Details 可在 validation 区域下方或 evidence tabs 中展示 `validation_evidence` 摘要，重点展示 skipped reason 和 next action。
- audit export 新增 `validation_evidence` 字段，只导出白名单字段。
- 旧导出仍保留 `validation`、`timeline`、`diff_summary`、`unified_diff` 和 `delivery_summary`。

## 覆盖边界

- 覆盖：验证建议、实际执行、跳过原因、聚合状态、下一步动作、Run Details 展示和 audit export 安全导出。
- 不覆盖：真实 provider 验证、远端 runner、完整命令输出归档、CI 集成、把重型验证改为默认开启、把 optional smoke 改为 required。
- 不改变：当前自动验证允许列表、heavy validation 设置默认值、release checklist required/optional 规则和 local runner 默认关闭策略。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "TestWebRunValidationEvidence|TestHandleStart.*Validation|TestWebAuditExport"` 已通过。
- 前端数据 smoke：`npm run smoke:run-details-data` 已通过。
- 前端检查：`npm run lint`、`npm run build`、`npm run smoke:run-details` 已通过。
- 基础检查：`git diff --check` 作为最终收口检查执行。
- 敏感信息扫描：扫描新增代码、fixture 和文档，确认未写入真实 API key、token、cookie、Bearer value、密码或 private value。

## 收口预期

`PV03-P3-52A-D` 已完成。Run Details 和 audit export 现在能清楚回答“建议验证了什么、实际跑了什么、什么被跳过、下一步该修什么”。这会把当前分散在 timeline 和 final report 中的验证信息收束为单次运行证据，但不扩大执行权限、不上传代码、不记录完整命令输出。
