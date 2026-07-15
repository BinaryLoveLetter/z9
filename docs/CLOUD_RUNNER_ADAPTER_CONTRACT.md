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
- dry-run package manifest 已有本地契约和测试覆盖：只输出 workspace summary、allowed / denied file 摘要、validation command 摘要、policy snapshot 和 size limits，不上传文件内容。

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

## No-upload Handshake 契约

真实 provider adapter 接入前，允许先实现只读 handshake。handshake 的唯一目标是确认 provider endpoint 是否可识别、能力是否满足、当前是否仍 blocked；它不得创建远端任务，不得上传工作区内容，也不得绕过 readiness gate。

### 请求

handshake 请求只允许包含 secret-free 元信息：

| 字段 | 说明 |
|---|---|
| `protocol_version` | handshake 协议版本，初始建议为 `cloud-handshake.v1` |
| `provider` | provider adapter 名称 |
| `endpoint` 或 `endpoint_host` | 脱敏 endpoint；不得包含用户名、密码、token、query secret 或嵌入式凭据 |
| `workspace_template` | 远端工作区模板 ID 或名称 |
| `network_policy` | 当前网络策略 |
| `required_env_present` | 环境变量名到布尔值的映射，只表示是否存在，不包含值 |
| `remote_write` | 当前阶段必须固定为 `false` |
| `capability_probe` | 只读能力探测列表，例如 `prepare_supported`、`artifact_summary_supported` |

handshake 请求严禁包含：

- prompt、messages、完整任务上下文或用户输入正文。
- 仓库文件、文件摘要以外的文件内容、完整目录树。
- Git diff、patch、shell 输出、审计包、测试日志全文。
- API key、token、cookie、Bearer value、密码、SSH key、环境变量值。
- 本机绝对私密路径、用户主目录结构或凭据文件路径。

### 响应

handshake 响应必须能映射为脱敏结构：

| 字段 | 说明 |
|---|---|
| `status` | `ready`、`blocked` 或 `unavailable` |
| `reason` | `ok`、`auth_missing`、`capacity_unavailable`、`timeout`、`provider_error`、`not_supported`、`invalid_response` |
| `capabilities` | 只读能力枚举，例如 `prepare_supported`、`artifact_summary_supported` |
| `limits` | 脱敏限制，例如最大 artifact 数、最大摘要长度；不包含账号、余额或计费明细 |
| `message` | 经过脱敏和截断的可读说明 |
| `next_action` | 用户或开发者下一步动作 |

响应解析必须防御以下情况：

- 非 JSON、字段缺失、字段类型不匹配时映射为 `invalid_response`。
- HTTP 401/403 映射为 `auth_missing` 或 `permission_denied`，但不得回显认证头。
- HTTP 429/503 或 provider 明确容量不足映射为 `capacity_unavailable`。
- 超时映射为 `timeout`，并记录本地超时设置，不记录请求正文。
- provider 错误消息必须经过敏感信息清洗和长度截断后才能进入 audit。

### 超时和重试

- handshake 默认只允许短超时，建议不超过 cloud runner 配置的 `timeout`，且可以单独设更小上限。
- 本轮不设计自动重试；后续如需重试，必须先定义重试次数、退避策略、审计字段和取消语义。
- 超时或失败不得触发远端 run，也不得改变 local runner 的默认开启设置、权限策略或显式降级选择。

## Dry-run Package Manifest 契约

真实 provider adapter 接入前，允许生成本地 dry-run package manifest。manifest 的唯一目标是提前审计“将来是否具备打包条件”，不得创建压缩包，不得上传工作区内容，也不得把 manifest 解释成远端执行许可。

### 字段

manifest 当前由 `internal/app/web_cloud_runner_manifest.go` 生成，最小字段如下：

| 字段 | 说明 |
|---|---|
| `schema_version` | manifest schema 版本 |
| `mode` | 固定为 `dry_run` |
| `runner_kind` | 固定为 `cloud` |
| `remote_write` | 固定为 `false` |
| `workspace` | 工作目录摘要、Git branch、dirty file count |
| `allowed_files` | 允许候选文件的相对路径、类型、大小和 include reason；不含内容 |
| `denied_files` | 被拒绝文件或目录的相对路径和 deny reason；不读取内容 |
| `validation_commands` | 验证命令摘要；不含 stdout/stderr |
| `policy_snapshot` | no-upload、deny-by-default、secret scanning 等策略摘要 |
| `limits` | 文件数量、列表示例数量、单文件大小和总大小限制 |
| `summary` | manifest status、allowed / denied 计数、总大小、是否截断和 next action |

### 拒绝规则

当前 manifest 使用 deny-by-default 风格的保守拒绝：

- `.git`、`node_modules` 等目录不进入 manifest。
- `.env`、`.env.local`、包含 secret / token / credential 的路径会进入 `denied_files`。
- `.pem`、`.key`、`.p12`、`.pfx`、`.sqlite`、`.db` 等密钥或数据库文件会进入 `denied_files`。
- 超过单文件大小限制或总大小限制的文件会进入 `denied_files`。
- manifest 只记录路径、大小、类型和原因，不读取或保存文件内容。

### 审计字段

cloud runner audit map 会额外包含：

| 字段 | 说明 |
|---|---|
| `package_manifest_status` | 当前为 `dry_run_only` |
| `package_manifest_no_upload` | 固定为 `true` |
| `manifest.summary` | 只读摘要 |
| `manifest.allowed_files` | 截断后的候选文件摘要 |
| `manifest.denied_files` | 截断后的拒绝原因摘要 |

这些字段可以进入 final report、release preflight 和 audit export，但不得触发真实上传或远端执行。

## 错误分类

真实 adapter 不应返回任意字符串错误作为主判定。优先映射为：

| reason | 使用场景 |
|---|---|
| `not_configured` | cloud runner 未启用、缺少 provider、endpoint、workspace template 或 required env name |
| `not_implemented` | adapter contract 已定义但 provider 实现尚未接入 |
| `permission_denied` | 缺少用户确认、策略禁止远端写入、network policy 不允许或敏感扫描阻断 |
| `capacity_unavailable` | provider 容量、队列、工作区配额或远端资源不可用 |
| `auth_missing` | provider endpoint 可达但缺少认证或 required env name 不存在；不得记录认证值 |
| `timeout` | handshake 或 adapter 准备阶段超过本地超时 |
| `provider_error` | provider 返回无法进一步分类的错误，必须先脱敏和截断 |
| `invalid_response` | provider 返回非预期响应、非 JSON 或 schema 不匹配 |
| `not_supported` | provider 可达但不支持当前 handshake 协议或所需能力 |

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
| `handshake_status` | `not_run`、`ready`、`blocked` 或 `unavailable` |
| `handshake_reason` | 脱敏错误分类，例如 `auth_missing`、`timeout`、`capacity_unavailable` |
| `handshake_capabilities` | provider 返回的只读能力枚举 |
| `handshake_message` | 脱敏且截断后的说明 |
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
9. no-upload handshake 的 mock 覆盖 success、auth missing、timeout、capacity unavailable、provider error 和 invalid response。
10. handshake audit summary 已能进入 release preflight summary 或 Run Details 可复盘输出。

## 暂不实现

- 不实现真实 provider task create/run/cancel/logs。
- 不实现远端队列、账号同步、billing 或团队后台。
- 不上传仓库、diff、shell 输出或审计包。
- 不把 cloud runner 设为默认执行后端。
