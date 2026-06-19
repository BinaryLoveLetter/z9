# Alaric Agent 工作规则

本文件是给 Codex、Gemini CLI、OpenCode、Aider 等 Agent 读取的项目级规则入口。人类使用说明仍以 `README.md` 和 `docs/` 为准。

## 项目定位

- Alaric 是私人自用的本地 AI coding assistant，不按公开发布产品处理。
- 默认在当前分支推进，除非用户明确要求，不新建分支、不推送远端、不创建公开 PR。
- 优先本地完成可推导、整理、验证或自动化处理的事项，不把可本地完成的工作交还给用户。

## 安全边界

- 禁止提交真实 API Key、token、cookie、Bearer value、密码、私有 URL 中的密钥片段或其他 private value。
- 禁止把 `.env`、`.env.local`、`.env.production`、`.z9.toml`、`.z9.local.toml`、`.alaric.toml`、`.alaric/`、`*.pem`、`*.key`、`*.pkcs12`、`*.pfx`、`id_rsa`、`id_ed25519`、`id_ecdsa`、`credentials`、`credentials*.json`、`credentials.yml`、`credentials.yaml`、`secrets.yml`、`secrets.yaml`、`service-account*.json` 加入提交。
- 需要记录凭据时，只记录服务名、配置文件路径、环境变量名和安全状态，不记录真实值。
- 涉及网络、MCP、GitHub 写操作、推送、发布或外部账号时，先确认现有配置和权限边界。

## 修改原则

- 以认真查询真实源码为准，不臆想接口、函数、参数或返回结构。
- 以最小改动为准，不擅改稳定代码，不做无关重构。
- 优先复用现有架构、脚本、测试和文档模式。
- 新增仓库文档除专业术语外使用中文。
- 命名要见名知意，错误处理要具体，避免吞异常或全局兜底掩盖问题。
- 数据库增删改必须有明确条件，优先参数化查询。

## 验证要求

- 改代码前先看 `git status`，保留用户已有改动。
- 改动完成后运行最相关的本地验证；至少运行 `scripts/pre-commit-local.ps1 -PlanOnly` 或更高等级门禁。
- 日常自检优先使用 `scripts/personal-quick-check.ps1`；阶段性巡检使用 `scripts/personal-weekly-maintenance.ps1`。
- 提交前检查 staged diff，确认没有敏感信息和生成私有文件。

## 维护入口

- 项目进度：`DEV_PROGRESS.md`
- 文档索引：`docs/INDEX.md`
- 个人工作约定：`docs/PERSONAL_WORKING_RULES.md`
- 项目上下文摘要：`docs/PROJECT_CONTEXT_SUMMARY.md`
- 本地 Doctor：`scripts/personal-doctor.ps1`
- 推送前门禁：`scripts/personal-push-gate.ps1`
- 每周维护：`scripts/personal-weekly-maintenance.ps1`
