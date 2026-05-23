# Alaric 与 OpenAI Codex 功能对比

日期：2026-05-23

## 对比范围

本次对比基于当前 Alaric 仓库状态，以及 OpenAI Codex 当前公开产品定位：

- Codex CLI、IDE、App 的本地协作能力。
- Codex 云端委托任务能力。
- 基于 worktree 和云端环境的并行 Agent 工作流。
- PR 审查、GitHub 集成、Automations、Skills、视觉/浏览器验证和企业级控制能力。

## 总体结论

Alaric 已经覆盖了本地编程智能体的大部分核心能力：本地 Web/TUI 入口、仓库工具、Shell 执行、权限审批、会话持久化、Slash Commands、Goal 调度、多 Provider 路由、MCP、Skills、浏览器截图分析、图片附件、多 Agent 线程、独立 worktree、审查/应用变更流程和发布检查。

和 Codex 相比，主要差距不在“能不能作为本地编码智能体使用”，而在更完整的产品化闭环：

- 还没有 Codex 风格的云端托管任务运行时，也没有按任务创建的云端隔离容器。
- 还没有基于账号的 CLI、IDE、Web、App、移动端跨端连续体验。
- GitHub/PR 自动化目前只是本地产品原语，还没有形成完整的 GitHub App、PR review、CI 检查闭环。
- Automations 已有本地基础，但还不是 Codex 那种常驻团队工作流。
- 视觉验证能力已经具备，但还需要更紧密地接入 Agent 执行循环和证据留存。
- 企业级治理、审计、合规导出、策略控制和团队管理还没有达到 Codex 级别。

## 功能矩阵

| 领域 | Codex | Alaric 当前状态 | 对齐程度 |
|---|---|---|---|
| 本地 CLI 智能体 | CLI 可以在本地读写代码、运行命令和测试，并支持审批模式。 | 已有 TUI/CLI 入口；Harness 支持读写、编辑、Patch、搜索、Shell 和测试。 | 本地能力强对齐 |
| 桌面/App 指挥中心 | Codex App 用于管理多个 Agent 和长任务。 | Web 工作台 + TUI；Web 有会话、Inspector、Agent、Health、Terminal、Release 面板。 | 部分对齐 |
| IDE 集成 | Codex IDE extension 支持编辑器侧工作流。 | 当前仓库没有一等 IDE extension；主要是 Web/TUI。 | 明显差距 |
| 云端委托任务 | Codex 可为每个任务创建隔离云端容器，并产出 PR。 | 当前是本地运行时；没有托管任务队列和云端容器环境。 | 重大差距 |
| 并行 Agent | Codex 支持多 Agent 并行工作流。 | 已有 Agent Orchestrator、Profiles、Governance、Artifacts、Web Agent Tab、worktree 隔离。 | 本地能力强对齐 |
| Worktree 隔离 | Codex 使用内置 worktree/云端环境做并行隔离。 | `internal/worktree` 会在 `.alaric/worktrees` 下为每个 Agent 创建 git worktree。 | 本地能力强对齐 |
| PR/代码审查 | Codex 可以在 GitHub 中审查 PR 并建议修改。 | 已有 `/review`、Agent Artifact 审查、Apply/Discard、创建 PR 的 UI 原语；还没有完整 GitHub review comment 闭环。 | 部分对齐 |
| 浏览器/视觉验证 | Codex 可使用浏览器、截图并附带证据。 | 已有 Browser Tool、截图分析 API、Health 视觉 smoke、图片上传、native/adapter/fallback vision 模式。 | 部分到较强对齐 |
| 多模态输入 | Codex CLI 支持截图/图表等图片输入，云端/App 也支持图片。 | Web Composer 支持图片附件；OpenAI-compatible、Anthropic、Gemini 支持 native 图片路由；也有 vision adapter/fallback。 | 在模型或 adapter 支持时强对齐 |
| Skills/自定义指令 | Codex 支持 Skills 和项目指令。 | Skills Manager 扫描 `.z9/skills` 和配置 roots，注入 prompt，并在 `/skills`、`/doctor` 中可见。 | 部分到较强对齐 |
| MCP/工具生态 | Codex 当前客户端支持工具和 MCP 风格扩展。 | 已有 MCP client/server/stdio manager，并在状态面板暴露；另有 plugin 系统。 | 部分对齐 |
| Automations | Codex Automations 可执行 issue triage、CI 监控等后台工作。 | 已有本地 cron automation store 和 Goal enqueue 路径；缺少 Codex 级外部触发/管理 UX。 | 部分对齐 |
| 会话连续性 | Codex 通过 ChatGPT 账号连接不同端。 | 本地 DB 会话和历史记录；Web 支持会话恢复；无账号同步。 | 仅本地对齐 |
| 权限/沙箱 | Codex 有审批模式、沙箱和网络访问配置。 | 已有 Permission Broker、Session Approval、sandbox policy/platform、网络隔离配置和敏感信息保护。 | 本地能力强对齐 |
| Provider/模型策略 | Codex 使用 OpenAI 前沿编程模型。 | 支持 OpenAI-compatible、Anthropic、Gemini、DeepSeek、Ollama 等多 Provider，并有模型路由。 | 方向不同，Alaric 有多 Provider 优势 |
| 发布就绪 | Codex 强调实现、测试和审查闭环。 | 已有 Release Checklist、Go/前端检查、Health 面板、日志、诊断、成本/历史记录。 | 本地能力强对齐 |
| 企业级控制 | Codex 支持计划、账号、团队和合规控制。 | 当前主要是本地配置和本地安全控制。 | 重大差距 |

## Alaric 的优势

1. 多 Provider 灵活性：Alaric 不绑定单一模型厂商，可以在 OpenAI-compatible、Anthropic、Gemini、Ollama/本地模型和其他已配置 Provider 之间路由。
2. Local-first 数据姿态：源码和历史记录可以保持在本地，只有选择的模型 Provider 会接收必要 prompt。
3. Web Inspector 信息密度高：运行状态、MCP、LSP、Goals、Release Checks、Memory、Credentials 摘要、Git、Logs 和 Agent Review 都能在本地工作台查看。
4. 视觉 fallback 架构清晰：Alaric 能区分 native multimodal、独立 vision adapter 和 local fallback，不会假装文本模型真的理解像素。
5. 工程闭环显式化：Release Checklist、Diagnostics、History、Tests 和 Secret Scan 都是产品表面的一部分。

## Codex 的优势

1. 托管云端执行：按任务创建云端容器、后台任务队列、环境初始化和 PR 输出，是 Codex 当前最大的产品优势。
2. 生态连接完整：Codex 可以通过同一个 ChatGPT 账号连接 Web、IDE、CLI、Desktop App、移动端和 GitHub 场景。
3. GitHub 原生审查更完整：自动 PR Review 和团队仓库工作流比 Alaric 当前的本地 review/apply 原语更成熟。
4. 团队与企业治理：计划级访问、合规/审计集成、管理员设置和集中策略控制，超出了 Alaric 当前本地架构范围。
5. 多 Agent 监督体验更产品化：Codex App 定位为 Agent 团队指挥中心；Alaric 有底层本地能力，但跨任务编排 UX 还没那么完整。

## 优先补齐方案

### P0：本地产品闭环

- 在 Web 中增加一个“Codex-style task run”引导流程：Plan -> Edit -> Test -> Review Diff -> Apply/Commit。
- 增加一等视觉验证循环：打开页面 -> 截图 -> 分析 -> 将 before/after 证据挂到 session/review。
- 让 Agent Tab 以生命周期时间线展示 worktree 路径、变更文件、测试结果、Apply/Discard 和 PR 状态。

### P1：PR 与 GitHub 工作流

- 增加 GitHub Provider 抽象，覆盖列出 PR、审查当前分支、发布 review comments、创建/更新 PR、获取 CI 状态和日志。
- 密钥只允许来自环境变量或加密 vault。
- 增加 dry-run 模式，并用 mock GitHub API 做测试。

### P1：让 Automations 变成真正后台工作流

- 为本地 Automations 增加 Web UI。
- 增加外部触发类型：Webhook、手动运行、Cron 定时。
- 持久化 automation 运行历史、关联 Goal、日志、结果 Artifact 和失败原因。
- 增加安全默认并发限制和超时控制。

### P2：IDE 入口

- 构建最小 VS Code/Cursor extension，连接本地 Web API。
- 第一版覆盖会话列表、发送 prompt、显示 diff、审批工具权限、打开 review artifacts。

### P2：云端兼容架构

- 引入 Task Runner 抽象，后续可分别指向本地进程、本地 worktree、远端/容器 runner。
- 在 runner 边界、artifact 合约、权限策略和密钥策略稳定前，不急着实现云端执行。

### P2：企业级就绪

- 增加 audit log 导出。
- 增加 policy 文件，统一声明允许的工具、网络、受保护路径、Provider 限制和审批模式。
- 增加脱敏 diagnostics bundle，用于支持和排障。

## 建议验收用例

- 本地任务：让 Alaric 修改一个小功能、运行测试、展示 diff、应用变更并提交。
- 多 Agent：并行运行 3 个 Agent，确认 worktree 隔离，审查所有 artifacts，应用一个并丢弃其他。
- 视觉：普通聊天附加图片，验证 image-capable model 路径；切换文本模型后确认明确 fallback 或报错。
- 浏览器循环：对 Web UI 运行截图分析，确认 Health 面板和 Release Checklist 能看到结果。
- Automation：创建一个定时 Goal，强制运行，验证关联 Goal、Session、History 和 Log 输出。
- PR 路径：用 mock 或真实非敏感 GitHub auth 从 Agent Artifact 创建 PR，确认失败模式清晰。

## 最终判断

Alaric 已经接近 Codex CLI/本地智能体能力，并且有多 Provider、Local-first 和本地诊断工作台优势。它还不等价于完整 Codex 产品，因为 Codex 还包含托管云端执行、连接式 App/IDE/GitHub 入口、更成熟的多 Agent 监督、自动 PR 审查和团队治理。

下一步最有价值的是先完成本地 Codex-style 生命周期闭环，再推进 GitHub 自动化和 IDE 集成。云端执行应当放在本地 runner、artifact、权限和密钥边界稳定之后。
