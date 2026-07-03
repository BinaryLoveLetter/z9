# 同类 AI Coding Agent 近期更新雷达

更新时间：2026-06-29
范围：本地优先、可接管项目上下文、支持工具调用或多入口的 AI coding assistant。重点观察 Claude Code、OpenAI Codex、OpenCode、Goose、Gemini CLI / Antigravity、Aider、Crush 和 Augment Code。

## 结论

近一个月同类项目的共同方向已经从“更会写代码的聊天工具”转向“本地 Agent 平台”。平台能力集中在七条线：

1. 多入口统一：CLI、TUI、Desktop、Web、IDE 和移动端复用同一套 agent harness。
2. 远程控制：本机或云端主机持续跑任务，手机或其他客户端查看进度、批准动作和接续 thread。
3. 标准协议：MCP 继续扩展到 OAuth、resources、resource templates、server instructions；ACP 正在成为 agent app、desktop 和 IDE 之间的另一层协议候选。
4. 可回放与可撤销：session snapshot、revert、rewind、Record & Replay 正在成为长任务的基础能力。
5. Subagent 与后台任务：后台 agent、agent view、动态 workflow 和多 agent 异步编排在快速增强。
6. 权限和安全 UX：auto mode、denial reason、recent denials、MCP auth 修复、sensitive path blocklist、远程路径边界都在补强。
7. 成本和缓存可观测：cache token、usage breakdown、provider/model 元数据和长输出管理成为常规状态面板的一部分。

Alaric 当前的 MCP、多 provider、Web/TUI/CLI/VS Code、多 agent、Goal、worktree review、Doctor/wake、权限审计和本地回归方向没有跑偏。主要缺口在 ACP、snapshot/revert、Record & Replay、移动/远程控制、MCP OAuth/resources 完整度，以及更细的权限和成本可观测。

## RAC-11 复核边界

本文件的外部信号截止到 2026-06-29，只作为路线依据和差距雷达，不代表 Alaric 已实现对应外部能力，也不承诺公开发布、云端 remote、ACP-compliant Agent、自动 restore 或跨设备同步。

截至 2026-07-03 的 Runner Activation Consolidation 进度已经补齐部分只读基础：ACP adapter skeleton、只读 capability draft、session snapshot、session revert plan 预览、Snapshot / Revert 前端展示和本地 workflow 门禁。下面“缺口”和“建议路线”仍按原始雷达保留，但应按当前实际状态理解为后续路线，不可反向解读为已经开放真实 runner、ACP handshake、remote endpoint 或执行型恢复。

## 近期外部信号

| 项目 | 截至 2026-06-29 的近期信号 | 对 Alaric 的含义 |
| --- | --- | --- |
| Claude Code | Week 26 加入 `claude mcp login/logout`、shell 输出解释、`/rewind` 穿过 `/clear` 恢复、后台 subagent 权限提示回主会话；Week 25 强化 auto mode、deny/ask 参数匹配和 artifact；Week 21 已有 agent view、`/goal` 和 usage breakdown。来源：[Claude Code What's New](https://code.claude.com/docs/en/whats-new)、[Claude Code releases](https://github.com/anthropics/claude-code/releases) | 我们的权限审计、Goal 和 subagent review 应继续做“可解释状态面板”，尤其是 denial reason、后台 agent 权限路由和 rewind/recover 语义。 |
| OpenAI Codex | 6 月 25 日 Codex Remote GA，ChatGPT mobile 可连接 Mac/Windows host、查看进度并批准动作；6 月 18 日 Codex Record & Replay 可把一次桌面演示变成 reusable skill；6 月 11 日补 Browser Developer Mode、`/init`、usage-limit guidance。来源：[ChatGPT release notes](https://help.openai.com/en/articles/6825453-chatgpt-release-notes)、[Codex releases](https://github.com/openai/codex/releases) | 本地 workflow、skill/plugin 和 browser/desktop automation 需要向“可录制、可重放、可审查”的闭环靠拢；远程控制不一定先做云执行，但需要先定义 handoff/approval envelope。 |
| OpenCode | v1.17.11 加 session snapshots 和 revert controls，可回到早期消息并包含文件变化；v1.17.10 加 MCP resource template listing、MCP resource read tools、MCP server instructions、MCP OAuth 细节、ACP 路径修复和 plugin API v2。来源：[OpenCode changelog](https://opencode.ai/changelog) | snapshot/revert 是直接竞品缺口；MCP resources/templates/OAuth 是近期最该补齐的协议面。 |
| Goose | v1.39.0 大量 ACP 相关更新：global config、session extensions、new session、cwd 切换、durable desktop session state、chat reply UI；同时加入 cache token cost、model interactions view、MCP extensions 和全局 `~/.agents/AGENTS.md` hints。来源：[Goose releases](https://github.com/aaif-goose/goose/releases)、[Goose ACP providers](https://goose-docs.ai/docs/guides/acp-providers/) | ACP 值得单独做 spike。即使不完整实现，也应先明确 Alaric 是 ACP client、provider，还是只暴露兼容 adapter。 |
| Gemini CLI / Antigravity | Google 5 月宣布 Gemini CLI 向 Antigravity CLI 迁移，强调多 agent、统一 backend、Go 实现、异步 workflow，并保留 Skills、Hooks、Subagents、Extensions。近期 Gemini CLI 仍有安全 blocklist 和 tool registry discovery 等更新。来源：[Google Developers Blog](https://developers.googleblog.com/an-important-update-transitioning-gemini-cli-to-antigravity-cli/)、[Gemini CLI releases](https://github.com/google-gemini/gemini-cli/releases) | 多入口统一 harness 是主线，不宜把 Web/TUI/VS Code 做成三套行为。Alaric 后续要减少入口差异，所有入口共享能力摘要、权限、Goal 和恢复状态。 |
| Aider | v0.85.0 主要是模型和 repo map 方向：Gemini 2.5、Responses API、o3-pro、thinking tokens、commit language、repo map 语言扩展和性能优化。来源：[Aider releases](https://github.com/Aider-AI/aider/releases) | Aider 的优势仍是轻量、repo map 和模型适配。Alaric 不必追同样形态，但 repo map 增量刷新、模型元数据和 commit 语言配置可吸收。 |
| Crush | v0.80.0 和 nightly 仍在快速发版，近期公开页面更偏 release artifact、签名验证和持续修复；社区定位是 TUI-first coding agent。来源：[Crush releases](https://github.com/charmbracelet/crush/releases) | TUI 体验和发布可信度可参考，但短期优先级低于 ACP、snapshot 和 MCP 协议完整度。 |
| Augment Code | 近期 changelog 强调 IDE 断线重连、长 tool output、超大文件编辑、MCP OAuth refresh token 和 OAuth proxy/custom header/scope 支持。来源：[Augment Code changelog](https://www.augmentcode.com/changelog) | MCP OAuth 的长期会话、刷新和错误恢复需要作为协议完整度的一部分，不只是“能连上”。 |

## Alaric 已经踩中的方向

- 本地优先：Web、TUI、CLI、VS Code 入口已存在，默认不作为公开 SaaS。
- Agent orchestration：已有 agent workflow、Goal scheduling、subagent review、worktree review decision。
- MCP：已有 stdio MCP client/server、MCP 配置管理和安全策略文档。
- 权限治理：已有 permission engine、permission audit、边界回归和敏感信息脱敏策略。
- 维护可观测：已有 Doctor、wake summary、agent regression、本地 workflow、review coverage 和变更留痕。
- 多 provider：已有 OpenAI、Anthropic、Gemini、DeepSeek、Ollama、Groq、XAI、OpenRouter、Bedrock、Azure、VertexAI、MiniMax、Copilot 等 provider 入口。
- 本地工作区安全：近期已经重点修过 `accept_edits`、test execution、web fetch、MCP 写入配置、plugin 路径、configured working dir 等边界。

## 明确缺口

### P0：协议和可恢复性

1. ACP 兼容性仍未完整实现
   Alaric 已补 ACP 边界文档、stdio skeleton 和只读 capability draft，但还不是 ACP-compliant Agent。后续仍需要回答：
   - Alaric 是否要作为 ACP provider 暴露给其他客户端？
   - Alaric 是否要作为 ACP client 调用 Goose/OpenCode/Antigravity 类 agent？
   - ACP 的 session extension、cwd、load session、reply UI、elicitation 能否映射到现有 Goal/session/run 状态？

2. Session snapshot / revert 仍是只读预览
   当前已有只读 snapshot export、revert plan 预览和 Snapshot tab 展示，但用户仍不能在 UI 中选择某条消息并自动回滚到当时的文件和 session 状态。OpenCode 已经把这变成核心功能；Alaric 仍应先保持人工复核和 non-destructive 边界。

3. Rewind / recover 语义不统一
   Alaric 有 wake、Goal、checkpoint 和 review decision，但需要一个用户可理解的“回到这里继续 / 回到这里并还原文件 / 只恢复上下文不改文件”的统一语义。

### P1：MCP 完整度和权限 UX

1. MCP OAuth、resources、resource templates
   需要补齐协议面，而不是只做 tools。建议按只读优先：
   - list resources / templates
   - read resource
   - OAuth login/logout/status
   - auth refresh 失败的明确 recovery guidance
   - server instructions 进入 session context 前的大小、脱敏和来源标注

2. Permission denial 可解释化
   需要在 Web/TUI/status 中稳定展示：
   - 最近 denied action
   - deny reason
   - 命中的 rule
   - 是否可通过 ask/approve 重试
   - 是否由 background agent 转交主会话审批

3. 长 tool output 和 MCP tool failure
   需要避免“吞掉细节”和“把巨大输出塞满上下文”两个极端。可采用 summary + artifact + explicit expand 的模式。

### P2：远程、录制和成本

1. Remote / handoff / mobile control
   Alaric 已有 cloud runner no-upload 设计沉淀，但真实产品面还缺：
   - host pairing / session binding
   - approval envelope
   - remote progress streaming
   - 断线恢复
   - 明确 no-upload / remote_write 边界

2. Record & Replay
   可以先不做桌面录屏识别，先把本地 workflow 变成可录制脚本：
   - 记录用户演示命令、浏览器动作、文件选择和验证动作
   - 输出可审查 skill/workflow
   - 每次 replay 前显示影响计划和权限需求

3. 成本和缓存 token 观测
   当前有 token/cost 字段，但同类项目开始按 skill、subagent、plugin、MCP server 拆分 usage。Alaric 可以先把 Run Details 和 status 中的 usage 按调用来源分组。

## 建议路线

### 第一轮：ACP 与 snapshot spike

目标：不先大改架构，只形成可验证边界。

- 已新增 `docs/ACP_COMPATIBILITY_SPIKE.md`，定义 ACP client/provider 的取舍和现有类型映射。
- 已新增只读能力与 snapshot/revert plan 相关 endpoint 和导出脚本，用于映射当前 session、capabilities、permission audit、Goal 和 worktree review 状态。
- 已形成 session snapshot / revert plan 的只读 schema 和前端展示。
- 仍不做自动 revert；revert plan 只作为人工复核预览。

建议验证：

```powershell
go test -count=1 ./internal/app ./internal/agent ./internal/worktree
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly
```

### 第二轮：MCP resources/OAuth 最小闭环

目标：先把只读资源和认证状态展示稳定下来。

- 后端 MCP manager 增加 resources/templates/list/read 的结构化摘要。
- Web settings/extensions 面板展示 MCP OAuth status、资源数量、最近 auth error。
- 认证失败时只展示 host、server name、env name 和 redacted 状态，不记录 token。
- agent regression 增加 marker，守住 resources 不泄露内容、OAuth error 不泄露 header/token。

### 第三轮：Session revert 原型

目标：先保持“从 snapshot 生成只读还原计划”，再决定是否另行设计执行型能力。

- 输入 snapshot id 或最新 snapshot，输出只读还原计划：会影响哪些 review group、哪些风险阻断、建议跑哪些验证。
- 当前不自动还原；即使未来评估执行型 restore，也必须要求显式人工确认。
- 所有潜在删除/覆盖必须限定在 workspace root 内，避开敏感配置文件，并单独设计验证门禁。

## 不建议近期追的方向

- 不急于做公开云服务。Codex/Claude 的 remote 能力强，但 Alaric 当前定位是私人本地自用，应先把 no-upload 和 approval envelope 做扎实。
- 不急于重做前端大视觉。OpenCode desktop 在补 polish，但 Alaric 当前更缺协议和恢复能力。
- 不急于扩 provider 数量。Aider 的模型适配值得跟踪，但 Alaric 已有 provider 面，短期更该补 provider metadata、错误恢复和 cost attribution。
- 不急于把 Record & Replay 做成完整录屏产品。先做本地 workflow capture，风险更低，也更贴合现有 scripts。

## 后续跟踪清单

- Claude Code：关注 `/rewind`、auto mode denial reason、agent view、background permission routing、MCP auth。
- Codex：关注 Remote、Record & Replay、plugin sharing、browser developer mode、remote workspace safety。
- OpenCode：关注 snapshot/revert、MCP resources/templates、MCP OAuth、ACP resource text、plugin API v2。
- Goose：关注 ACP providers、session extensions、durable desktop session state、cache token cost、MCP extensions。
- Gemini / Antigravity：关注 unified harness、Skills/Hooks/Subagents/Extensions 的迁移语义。
- Aider：关注 repo map、model metadata、thinking token 配置和 commit language。
- Augment：关注 IDE reconnect、long tool output、MCP OAuth refresh 和 large edit reliability。

## 参考来源

- [Claude Code What's New](https://code.claude.com/docs/en/whats-new)
- [Claude Code GitHub releases](https://github.com/anthropics/claude-code/releases)
- [ChatGPT release notes - Codex Remote、Record & Replay、Codex updates](https://help.openai.com/en/articles/6825453-chatgpt-release-notes)
- [OpenAI Codex GitHub releases](https://github.com/openai/codex/releases)
- [OpenCode changelog](https://opencode.ai/changelog)
- [Goose GitHub releases](https://github.com/aaif-goose/goose/releases)
- [Goose ACP providers](https://goose-docs.ai/docs/guides/acp-providers/)
- [Google Developers Blog - Gemini CLI 转向 Antigravity CLI](https://developers.googleblog.com/an-important-update-transitioning-gemini-cli-to-antigravity-cli/)
- [Gemini CLI GitHub releases](https://github.com/google-gemini/gemini-cli/releases)
- [Aider GitHub releases](https://github.com/Aider-AI/aider/releases)
- [Crush GitHub releases](https://github.com/charmbracelet/crush/releases)
- [Augment Code changelog](https://www.augmentcode.com/changelog)
