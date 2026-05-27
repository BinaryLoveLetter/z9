# P3 第十五轮执行设计

## 目标

当前 Run Details、final report、timeline artifact 和 `diff_summary` artifact 已经能支持基础复盘，但 `diff_summary` 只保存文件级摘要，不保存安全截断后的 unified diff 行。用户事后复盘时仍可能需要打开当前工作树 diff，而当前工作树不一定等于某次 run 的真实变更。

第十五轮选择 **per-run unified diff artifact**。本轮目标不是保存完整原始 diff，而是定义并落地一个安全、脱敏、截断、可导出的 per-run diff artifact，用于补齐任务证据链。

## 当前依据

- `internal/app/web_run_diff.go` 已有 `diff_summary` artifact。
- `internal/app/web_audit_export.go` 已能导出 `diff_summary`，并明确不包含 `full_diff`、`lines` 等原始字段。
- `internal/app/web_workspace.go` 已有 `webGitDiffFor`、`parseWebGitDiffLines`、`webGitDiffStats` 等可复用的安全 diff 解析逻辑。
- `DEV_PROGRESS.md` 和长期复盘均把完整 per-run unified diff artifact 标记为后续可选增强。

## 执行原则

1. safe-by-default：只保存脱敏、截断、结构化 diff 行，不保存完整原始 diff。
2. bounded：限制文件数量、单文件行数、单行长度和总 artifact 大小。
3. path-safe：只接受工作区内相对路径，拒绝空路径、绝对路径、`..` 越界和明显敏感路径。
4. binary-safe：二进制、过大或敏感内容只记录 blocked/truncated 元数据，不记录内容行。
5. compatible：audit export 继续保留旧 `diff_summary`，新增 unified diff artifact 不破坏旧下载 schema。

## PV03-P3-26 per-run unified diff artifact

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-26A | diff artifact safety contract | 已完成。文档和代码中定义安全 schema、限制、允许字段和拒绝策略 | `go test -count=1 ./internal/app -run "TestWebRunUnifiedDiff|TestWebRunDiffSummary"` |
| PV03-P3-26B | diff artifact event builder | 已完成。基于已有 changed files 和 git diff helper 构建 `unified_diff` run artifact，失败时降级为 blocked 元数据 | `go test -count=1 ./internal/app -run "TestHandleStartFinalReportIncludesGitSnapshotFiles|TestWebRunUnifiedDiff"` |
| PV03-P3-26C | audit export compatibility | 已完成。audit export 新增安全 `unified_diff` 输出，同时保持旧 `diff_summary` 字段兼容 | `go test -count=1 ./internal/app -run "TestWebAuditExport|TestHandleAuditExport"` |
| PV03-P3-26D | docs and progress closeout | 已完成。更新长期复盘、统一 backlog 和进度记录，说明限制和后续边界 | `git diff --check` |

## `unified_diff` artifact schema

事件类型仍为 `run_artifact`，`data.artifact_type` 为 `unified_diff`。

允许字段：

- `session_id`
- `run_id`
- `request_id`
- `artifact_type`
- `summary`
- `files`
- `timestamp_ms`

单个 `files` item 允许字段：

- `path`
- `source`
- `added`
- `removed`
- `truncated`
- `blocked_reason`
- `lines`

单个 `lines` item 允许字段：

- `type`：`context`、`add`、`remove` 或 `meta`
- `text`

禁止字段：

- 原始 `full_diff`
- 原始命令输出
- 绝对路径
- 真实凭据、cookie、Bearer value 或环境变量值
- 二进制内容

## 暂不做

- 不保存完整原始 diff。
- 不为二进制文件生成内容预览。
- 不改变 `/api/git/diff` 当前按需查看工作树 diff 的行为。
- 不把该 artifact 作为发布阻断项。
- 不接入真实 provider 或远端写入。

## 推荐执行顺序

1. `PV03-P3-26A`：已完成，安全 schema 和过滤函数已定义。
2. `PV03-P3-26B`：已完成，run artifact event builder 已接入。
3. `PV03-P3-26C`：已完成，audit export 兼容输出已接入。
4. `PV03-P3-26D`：已完成，文档和进度已收口。

## 收口结果

`PV03-P3-26A-D` 已全部完成。run 结束时会在既有 `diff_summary` 之外追加安全 `unified_diff` artifact；audit export 会导出 `unified_diff` 字段，同时保留旧 `diff_summary` 和现有 `diff_files` 计数语义。

本轮只保存脱敏、截断、结构化 diff 行，不保存完整原始 diff。单文件 diff 不可用、路径不安全、内容敏感或过大时，会降级为 `blocked_reason` / `truncated` 元数据。

后续如果继续增强任务证据，建议优先补前端 Run Details 对 `unified_diff` 的可读展示，或者补更多二进制/大文件场景 fixture。
