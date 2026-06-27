# MCP 与网络安全策略

本策略面向私人自用场景，目标是让 MCP 和网络能力可用但不失控。项目不按公开托管服务处理，默认保护本地配置、私有代码和个人账号。

## 默认原则

- 默认不信任新的 MCP server。
- 默认不把真实密钥、token、cookie、Bearer value、密码或 private value 发给 MCP server。
- 默认不允许 MCP server 执行外部写操作，除非当前任务明确需要并已确认目标。
- 默认不把 MCP 输出原样写进仓库文档，先脱敏再记录。

## MCP server 准入

新增 MCP server 前需要确认：

- server 名称、来源和用途明确。
- 启动命令、参数和环境变量来源可解释。
- 是否需要网络访问。
- 是否会读写本地文件、数据库、浏览器状态或外部账号。
- 是否会输出敏感信息。

## 网络访问边界

- 查官方文档、依赖版本、开源源码和 CI 状态可以使用网络。
- 涉及登录态、账号写操作、仓库推送、Issue/PR 写入、云端部署时，必须先确认操作目标。
- 不把私人仓库内容、配置文件或本地上下文包上传到第三方服务。
- `web_fetch` / `web_search` 默认必须走权限确认；`accept_edits` 不自动放行网络访问，`plan` 模式必须直接拒绝网络访问。
- `web_fetch` 的权限规则只记录 scheme、host 和 port，不记录 query；URL 中的 `userinfo`（例如 `user:secret@host`）必须在权限确认和实际请求前被拒绝，避免把可能存在的 token 写入权限记录或发送到网络。
- `web_fetch` 必须在权限确认和实际请求前拒绝敏感 query 参数名，例如 `api_key`、`token`、`access_token`、`client_secret`、`password`、`secret` 和 `private_key`。
- 网络工具传给 permission UI 和本地 hook 的输入必须先脱敏：`web_fetch.url` 只保留 origin，`web_search.query` 不回显原文。

## 外部写操作

以下操作属于高风险写操作：

- `git push`
- 创建或修改 GitHub Issue/PR/Release
- 云端部署
- 数据库写入或迁移
- 修改外部账号配置
- 调用可发送消息、邮件或通知的 MCP 工具

高风险写操作默认不自动执行，除非用户明确要求或现有本地门禁脚本专门覆盖。

## 本地权限边界

- MCP remote tool 即使在 `accept_edits` 模式下也必须走确认；该模式只用于自动允许本地文件编辑，不代表信任远端 MCP side effect。
- MCP remote tool 传给 permission UI 和本地 hook 的输入必须整体替换为脱敏摘要；确认界面依靠 tool name 与权限 rule 展示 server/tool，不回显远端工具参数名或参数值。
- 内置 `mcp_call_tool` 入口同样必须走确认；权限规则只记录 server/tool 名称，不记录 arguments 中可能包含的 token、路径或 private value。传给 permission UI、本地 hook 和占位执行输出的 arguments 必须替换为脱敏摘要，不回显原始参数。
- 内置 `mcp_read_resource` 也必须走确认和共享审计；权限规则只保留 server 名称，不记录 `resource_uri`。`resource_uri` 传给本地 hook 和占位执行输出前必须替换为脱敏摘要，不回显 URI path、query、token 或 private value。
- 只有显式 `bypass_permissions` 才跳过 MCP remote tool 确认，用于用户明确选择完全放行的本地会话。
- 本地权限检查应进入脱敏审计轨迹，至少能复盘 tool、mode、rule、reason、session/call 标识和截断后的输入摘要；审计轨迹不得保存真实 token、Bearer value、API key 或密码。`/api/status` 只暴露最近脱敏摘要，不暴露原始敏感输入。
- `/api/status` 的 shell action 只能执行本地白名单和参数级检查允许的命令；允许和拒绝结果都要写入共享 permission audit，并可在 status 的 boundary coverage 和 replay 摘要中复盘。

## 检查入口

- `scripts/agent-behavior-fixtures.ps1`
- `scripts/agent-regression-check.ps1`
- `scripts/personal-quick-check.ps1`
- `scripts/personal-weekly-maintenance.ps1`
