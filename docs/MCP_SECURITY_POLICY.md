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

## 外部写操作

以下操作属于高风险写操作：

- `git push`
- 创建或修改 GitHub Issue/PR/Release
- 云端部署
- 数据库写入或迁移
- 修改外部账号配置
- 调用可发送消息、邮件或通知的 MCP 工具

高风险写操作默认不自动执行，除非用户明确要求或现有本地门禁脚本专门覆盖。

## 检查入口

- `scripts/agent-behavior-fixtures.ps1`
- `scripts/agent-regression-check.ps1`
- `scripts/personal-quick-check.ps1`
- `scripts/personal-weekly-maintenance.ps1`
