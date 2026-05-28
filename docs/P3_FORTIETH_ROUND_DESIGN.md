# P3 第四十轮执行设计

## 目标

第三十八轮和第三十九轮已经把 `EventsTab.tsx` 的 trigger history 面板和 Run Details 数据聚合拆出，前端复盘容器进入可维护状态。下一阶段不继续拆普通 event list，转回 P3 长期方向中的 **任务证据链增强**。

第四十轮选择 **per-run unified diff artifact safety and persistence**。初始目标是在现有 diff summary / final report 基础上，为单次任务沉淀更精确的 unified diff artifact，同时保持安全边界：不保存完整无上限 diff、不保存二进制内容、不记录真实凭据、不混淆当前工作树 diff 和单次任务证据。

本轮执行时复核发现：该能力已在前序轮次中落地，第四十轮实际工作调整为 **复核收口和计划状态校正**，不重复实现已存在代码。

## 当前依据

- `internal/app/web_run_diff.go` 已包含 `webRunUnifiedDiffArtifactEvent`、`webRunUnifiedDiffInputs` 和安全过滤逻辑。
- `internal/app/web_runtime_events.go` 已在 final report 收口后同时追加 `diff_summary` 和 `unified_diff` artifact。
- `internal/app/web_audit_export.go` 已导出 `unified_diff` 安全摘要，并通过白名单字段、行类型白名单和截断逻辑控制输出。
- Run Details / audit export 已能消费 `diff_summary` 和 `unified_diff` artifact 类型，前端展示基础已经具备。
- 本轮不需要真实 provider、真实远端执行、GitHub 写入或新凭据，验证路径可控。

## 执行原则

1. safety first：先定义安全契约，再实现持久化；所有路径、内容和大小都必须有上限与脱敏。
2. run-scoped：artifact 只表达本次 run 的安全 diff 摘要，不等同于当前 Git 工作树完整状态。
3. compatible：不破坏已有 `diff_summary`、`final_report.changed_files`、Run Details 和 audit export 兼容路径。
4. bounded output：每个文件、每个 diff、总 artifact 都必须有行数/字节数限制和 `truncated` 标记。
5. no secrets：继续复用现有脱敏逻辑或新增最小专用过滤，禁止记录真实 API key、token、cookie、Bearer value、密码或 private value。
6. no remote write：本轮不执行任何远端写入，不上传代码，不接真实 cloud runner。

## PV03-P3-51 Per-run unified diff artifact

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-51A | Unified diff safety contract | 已复核。现有实现定义 artifact schema、路径过滤、行数限制、脱敏规则和截断字段 | `go test -count=1 ./internal/app -run "TestWebRunUnifiedDiff"` |
| PV03-P3-51B | Artifact persistence | 已复核。Web run 收口处生成安全 `run.artifact`，`artifact_type=unified_diff`，与现有 `diff_summary` 并存 | `go test -count=1 ./internal/app -run "TestHandleStartFinalReportIncludesGitSnapshotFiles"` |
| PV03-P3-51C | Run Details and audit export compatibility | 已复核。Run Details 能消费 artifact；audit export 导出安全 unified diff 摘要并保持旧 schema 兼容 | `go test -count=1 ./internal/app -run "TestWebAuditExport"`，`npm run smoke:run-details` |
| PV03-P3-51D | Docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，记录第四十轮完成状态、验证结果和剩余边界 | `git diff --check` |

## 建议实现切片

### 51A：安全契约

- 新增或复用统一 diff artifact 数据结构：`run_id`、`artifact_type=unified_diff`、`summary`、`files`。
- 每个 file 至少包含：`path`、`kind/source`、`added`、`removed`、`truncated`、`blocked_reason`、`lines`。
- 每行只保留 `type` 和安全截断后的 `text`；不保存完整原始 patch。
- 对以下内容降级或跳过：
  - 二进制文件。
  - 超过大小/行数上限的文件。
  - 路径越界或疑似敏感路径。
  - 命中凭据模式的行，必须脱敏或替换。

### 51B：持久化

- 优先从现有 run diff / changed file 采集链路生成 artifact，避免重复 shell 调用或引入新的 Git 状态竞态。
- 如果缺少可靠 diff 来源，显式写入降级 artifact 或 blocked reason，不假装拥有完整证据。
- 与 `diff_summary` 并存，保留现有 UI 和 audit export 的后向兼容。

### 51C：消费与导出

- Run Details 已有 `unifiedDiff` 展示路径，本轮重点确认后端 artifact 字段与前端类型一致。
- audit export 只导出安全摘要和截断行，不导出完整 diff。
- 缺失 unified diff 时不影响现有 diff summary 和 final report 展示。

## 覆盖边界

- 覆盖：安全 schema、截断/脱敏/跳过规则、run artifact 持久化、Run Details / audit export 兼容验证。
- 不覆盖：完整 Git patch 归档、二进制 diff、远端 cloud runner 上传、真实 GitHub PR 写入、UI 新设计、普通 event list 拆分。
- 不改变：现有 `diff_summary` 契约、final report 基础字段、release checklist 必选项、local runner 默认关闭策略。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "TestWebRunUnifiedDiff|TestHandleStartFinalReportIncludesGitSnapshotFiles|TestWebAuditExport"` 已通过。
- 前端 smoke：`npm run smoke:run-details` 已通过。
- 基础检查：`git diff --check` 作为最终收口检查执行。
- 敏感信息扫描：扫描新增 diff、fixture 和文档，确认未写入真实 API key、token、cookie、Bearer value、密码或 private value。

## 收口预期

`PV03-P3-51A-D` 已完成复核收口。单次任务复盘能够同时保留轻量 changed file summary 和安全 unified diff artifact；若统一 diff 来源不足或安全规则触发，系统会通过 `blocked_reason` / `truncated` 标记降级，而不是展示当前工作树 diff 冒充本次 run 证据。

后续不再重复实现该 artifact；下一阶段应另行策划新的 P3 小边界。
