# P3 第四十四轮执行设计

## 目标

第四十三轮已经把 local runner 扩大灰度前的样本矩阵、事件顺序和 fallback 证据收口。下一阶段建议转向 **cloud runner provider adapter dry-run package contract**，但仍保持 no-upload、no remote write 和不接真实 cloud provider。

本轮定义 `PV03-P3-55A-D Cloud runner dry-run package contract`。目标不是实现真实云端执行，而是在本地先把“如果未来要交给 provider 执行，需要哪些包清单、禁止内容、审计字段和 blocked reason”定义清楚。这样后续即使接入真实 provider，也不会临时发明上传格式或误把敏感文件、完整命令输出、真实凭据带入远端。

## 作用

- 降低真实 cloud runner 接入风险：先定义 dry-run package manifest，不直接上传代码。
- 保护敏感信息：明确禁止收集真实 API key、token、cookie、Bearer value、密码、private value、`.env`、密钥文件和完整命令输出。
- 提高可审计性：cloud runner blocked、ready、not configured 等状态应能解释“差什么、下一步是什么、是否允许继续”。
- 复用现有能力：基于已有 cloud runner no-upload handshake、readiness gate、release preflight 和 audit export，不创造平行接口。
- 为未来 provider adapter 打基础：先固定本地契约和测试 fixture，再决定是否接入真实 provider。

## 当前依据

- cloud runner 当前仍是 stub / no-upload 路径，不执行真实远端任务。
- 已有 `CLOUD_RUNNER_ADAPTER_CONTRACT.md` 记录 no-upload handshake 和 adapter 接入前约束。
- release preflight 已能展示 cloud runner 状态，并通过 rerun plan 给出 blocked / review 建议。
- audit export 已具备 policy snapshot、delivery summary、runner plan、validation evidence 等安全导出基础。
- P3 长期复盘明确真实 cloud runner 仍缺文件上传白名单、打包格式、provider API 协议、远端日志截断、用户确认链路、失败清理和成本边界。

## 执行原则

1. no-upload：本轮不上传代码、不创建远端包、不调用真实 provider。
2. manifest-first：先定义 dry-run package manifest 的字段、限制和审计输出。
3. deny-by-default：未明确允许的文件、目录、命令输出和敏感字段不得进入 manifest。
4. reusable：复用现有 cloud runner readiness / preflight / audit export 字段，不新增平行状态体系。
5. Chinese docs：仓库文档除专业术语外使用中文。

## PV03-P3-55 Cloud runner dry-run package contract

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-55A | Package manifest contract | 已完成。新增 cloud runner dry-run package manifest schema，包含 workspace summary、allowed files、denied files、validation commands、policy snapshot 和 size limits | `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Manifest"` |
| PV03-P3-55B | Dry-run audit fixture | 已完成。新增本地 dry-run audit fixture，验证 manifest 不包含真实文件内容、完整命令输出或凭据值 | `go test -count=1 ./internal/app -run "TestWebCloudRunnerDryRunManifestDeniesSensitiveFiles"` |
| PV03-P3-55C | Blocked reason refinement | 已完成。cloud runner audit、final report、release preflight 和 audit export 均能复盘 manifest status、no-upload 和 blocked reason | `go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"` |
| PV03-P3-55D | Docs and progress closeout | 已完成。更新 cloud runner 契约、统一 backlog、长期复盘、文档索引和进度记录，明确仍不接真实 provider | `git diff --check` |

## 建议实现切片

### 55A：manifest schema

已在 `internal/app/web_cloud_runner_manifest.go` 定义 dry-run manifest 的最小字段：

- `schema_version`：当前契约版本。
- `mode`：固定为 `dry_run`。
- `runner_kind`：固定为 `cloud`。
- `workspace`：只包含工作目录摘要、Git branch、dirty file count，不包含文件内容。
- `allowed_files`：只包含相对路径、类型、大小摘要和 include reason。
- `denied_files`：只包含相对路径、deny reason，不读取内容。
- `validation_commands`：只保存白名单命令摘要，不保存 stdout/stderr。
- `policy_snapshot`：复用现有脱敏策略摘要。
- `limits`：文件数量、单文件大小、总大小和文本截断上限。

### 55B：dry-run audit

- 用脱敏 fixture 覆盖 `.env`、secret 路径、私钥路径、超大文件、二进制文件和普通源码文件。
- 断言 manifest 只记录路径和原因，不记录内容。
- 断言敏感词只作为规则名或 deny reason 出现，不包含真实值。

### 55C：blocked reason

- cloud runner 未配置时显示 `not_configured`。
- no-upload 模式下显示 `dry_run_only` 或等价状态，避免用户误解为已可远端执行。
- release preflight rerun plan 只给 review / blocked 建议，不触发自动复跑。
- audit export 只导出 manifest 摘要和 blocked reason，不导出完整文件列表以外的内容。

## 覆盖边界

- 覆盖：dry-run manifest schema、敏感路径拒绝、manifest 审计摘要、cloud blocked reason、文档说明和 focused tests。
- 不覆盖：真实 provider adapter、真实上传、远端任务执行、远端日志拉取、远端写入、GitHub PR 写入、成本计费和队列调度。
- 不改变：local runner 默认关闭策略、release checklist required/optional 规则、现有 Web 任务默认执行路径。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "Test.*CloudRunner|Test.*Package.*Manifest|TestWebReleasePreflight|TestWebAuditExport"`
- 基础检查：`git diff --check`
- 敏感信息扫描：扫描新增代码、fixture 和文档，确认未写入真实 API key、token、cookie、Bearer value、密码、private value、`.env` 内容或完整命令输出。

## 收口预期

`PV03-P3-55A-D` 已完成。项目现在具备一份本地可验证的 cloud runner dry-run package contract。它不会让 cloud runner 真正执行远端任务，但已经明确未来接入 provider 前必须满足的包清单、安全拒绝、审计字段和 blocked reason。

当前结论仍是：cloud runner 不接真实 provider、不上传代码、不执行远端写入。下一步是否继续推进真实 provider adapter，应以 dry-run manifest 和审计测试结果为依据。
