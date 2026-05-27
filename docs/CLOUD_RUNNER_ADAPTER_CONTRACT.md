# Cloud Runner Adapter 契约草案

## 目标

本文档定义未来 cloud runner provider adapter 的最小契约。当前阶段仍不连接真实 cloud provider，不执行远端任务，不上传代码、diff、shell 输出、审计包或凭据。

本契约只用于约束后续实现边界，避免后续靠猜接口推进。

## 当前前置能力

- `internal/runner` 已定义通用 runner interface：`Prepare`、`Run`、`Events`、`CollectArtifacts`、`Cleanup`。
- `CloudStubRunner` 已实现非执行 stub，返回明确 `UnavailableError`。
- `cloud_runner` 配置只保存 secret-free 元信息：`enabled`、`provider`、`endpoint`、`workspace_template`、`timeout`、`network_policy`、`required_env`。
- `CloudRunnerReadiness` 已提供本地只读 gate，输出 ready/blocked/skipped、缺失原因、权限状态和 `remote_write=false`。
- capability plan、Run Details 数据源 final report、audit export 和 release preflight summary 已能复盘 cloud runner 不可用状态。

## Adapter 最小接口

未来 provider adapter 必须实现现有 `runner.Runner` interface，不新增平行执行协议：

| 方法 | 作用 | cloud adapter 要求 |
|---|---|---|
| `Kind()` | 返回 runner 类型 | 必须返回 `cloud` |
| `Prepare(ctx, spec)` | 校验请求并准备远端任务 | 必须先通过 readiness gate、权限策略和敏感扫描；失败返回 `UnavailableError` |
| `Run(ctx, prepared, spec)` | 执行已准备任务 | 只有在显式允许远端写入、用户确认且 adapter contract 已落地后才可执行 |
| `Events()` | 提供事件流 | 事件必须可映射到现有 Web run timeline，不包含原始密钥或完整 shell 输出 |
| `CollectArtifacts(ctx, prepared)` | 收集任务摘要 | 只返回摘要、状态、脱敏错误、测试摘要和受控 artifact 元信息 |
| `Cleanup(ctx, prepared)` | 清理本地/远端临时资源 | 清理失败要返回可审计错误，不吞异常 |

## 输入契约

cloud adapter 的输入只能来自以下结构：

- `runner.Spec`
- `runner.Environment`
- `config.CloudRunnerConfig`
- `config.CloudRunnerReadinessGate`
- 用户显式确认后的最小执行策略快照

允许字段：

| 字段 | 说明 |
|---|---|
| `spec.id`、`session_id`、`thread_id` | 用于本地和远端审计关联 |
| `spec.prompt` 或 `spec.messages` | 任务上下文；后续真实接入前必须再定义截断和敏感扫描策略 |
| `spec.environment.package` | secret-free 环境包，包含仓库摘要、profile、允许/禁止命令、validation 和敏感规则 |
| `cloud_runner.provider` | provider adapter 名称 |
| `cloud_runner.endpoint` | provider API endpoint，不得含嵌入式凭据 |
| `cloud_runner.workspace_template` | 远端工作区模板 ID 或名称 |
| `cloud_runner.timeout` | 单次任务超时 |
| `cloud_runner.network_policy` | `restricted`、`disabled` 或 `allowlist` |
| `cloud_runner.required_env` | 本机需要存在的环境变量名，只传名称，不传值 |

## 输出契约

adapter 输出必须能降级为现有 runner 结构：

| 输出 | 要求 |
|---|---|
| `runner.Prepared` | 包含 `run_id`、`kind=cloud`、started time 和脱敏 metadata |
| `runner.Event` | 使用现有事件类型；事件 data 只放结构化摘要 |
| `runner.Result` | 终态必须是 completed、failed、canceled 或 skipped |
| `runner.Artifact` | 只包含摘要、diff stat、文件路径列表、测试摘要和脱敏错误 |
| `UnavailableError` | 必须包含 `kind=cloud`、reason 和可读 detail |

## 错误分类

真实 adapter 不应返回任意字符串错误作为主判定。优先映射为：

| reason | 使用场景 |
|---|---|
| `not_configured` | cloud runner 未启用、缺少 provider、endpoint、workspace template 或 required env name |
| `not_implemented` | adapter contract 已定义但 provider 实现尚未接入 |
| `permission_denied` | 缺少用户确认、策略禁止远端写入、network policy 不允许或敏感扫描阻断 |
| `capacity_unavailable` | provider 容量、队列、工作区配额或远端资源不可用 |

后续如需新增错误分类，必须先更新 `internal/runner`、audit export 和 Run Details 展示，不允许只在 adapter 内部私有化。

## 审计字段

所有 cloud adapter 尝试都必须能进入 Run Details 和 audit export。最小字段：

| 字段 | 说明 |
|---|---|
| `target_kind=cloud` | 标识 cloud runner |
| `execution_mode` | `dry_run`、`adapter_prepare`、`adapter_run` 等受控状态 |
| `remote_write` | 未正式启用前必须为 `false` |
| `provider` | provider 名称 |
| `endpoint` | 脱敏 endpoint |
| `workspace_template` | 模板名或 ID |
| `network_policy` | 当前网络策略 |
| `required_env` | 环境变量名列表 |
| `permission_status` | `not_required`、`metadata_only`、`required_env_present` 或 `missing_required_env` |
| `missing` | 缺失原因列表 |
| `fallback_to` / `fallback_reason` | 回退本地执行或 stub 的原因 |
| `next_action` | 用户或开发者下一步动作 |

## 严禁上传内容

真实 adapter 接入前，以下内容不得上传到 provider：

- 真实 API key、token、cookie、Bearer value、密码、SSH key 或环境变量值。
- `.env`、`.env.local`、key 文件、数据库、浏览器 profile、私密日志。
- 完整 Git diff、完整 shell 输出、完整审计包。
- 未经用户确认的工作区文件内容。
- 本机绝对私密路径、主目录敏感结构或凭据路径。
- 未经过敏感扫描的 artifact。

后续若需要上传代码包，必须新增独立设计和验收标准，至少覆盖文件白名单、大小限制、敏感扫描、用户确认、审计留档和失败清理。

## 接入门禁

真实 provider adapter 开发前必须同时满足：

1. `CloudRunnerReadiness` 返回 ready。
2. `remote_write=false` 的 dry-run 和 audit export 已可复盘。
3. release preflight summary 能显示 cloud runner 状态。
4. provider endpoint 不含嵌入式凭据。
5. required env 只记录变量名，不记录值。
6. network policy 不允许默认开放公网写入。
7. 用户确认链路已经设计完成，并能记录到 audit export。
8. 失败时能回退本地 runner 或明确保持 skipped。

## 暂不实现

- 不实现真实 provider HTTP 调用。
- 不实现远端队列、账号同步、billing 或团队后台。
- 不上传仓库、diff、shell 输出或审计包。
- 不把 cloud runner 设为默认执行后端。
