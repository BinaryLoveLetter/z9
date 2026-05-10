# AI 编程智能体项目 - 调研与方案文档

> 保存日期：2026-05-07
> 项目目录：d:\AI\github氛围编程\z9

---

## 一、项目目标

打造一个类似 Claude Code / Codex CLI 的 AI 编程智能体，包含：
- CLI 终端界面
- 桌面应用（IDE 级别）
- VS Code 扩展
- 多模型支持（Claude / GPT / Gemini / 本地模型）
- 工作流引擎（/goal、Triggers、Automations）

---

## 二、竞品调研总结

### 2.1 Claude Code（Anthropic）

**最新版本**：v2.1.62（2026.2）

**技术栈**：
- 核心语言：TypeScript / Node.js（运行时：Bun）
- TUI 框架：React + Ink
- CLI 解析：Commander.js
- Schema 验证：Zod
- MCP 协议：@modelcontextprotocol/sdk
- 认证：OAuth 2.0 + API Key + macOS Keychain

**架构**：三层设计
1. 核心层：工具集（Read, Write, Edit, Bash, Glob, Grep, Task, LS, WebFetch, NotebookEdit）
2. 委托层：子 Agent（Explore / Plan / Custom），支持异步并行
3. 扩展层：MCP + Hooks + Skills + Plugins

**关键特性**：
- 200K token 上下文（订阅版）/ 1M token（API）
- Agent Teams 多 Agent 并行
- 生命周期 Hooks（PreToolUse / PostToolUse / Stop Logic）
- 通配符权限（Bash(npm *)）
- 桌面应用（2026.4 重构，多会话侧边栏、拖拽布局、内置终端+文件编辑器）
- 闭源，仅 SDK 部分开源

**模型**：仅 Claude 系列（Opus 4.6 / Sonnet 4.6 / Haiku）

**定价**：Pro $20/月, Max 5x $100/月, Max 20x $200/月

### 2.2 OpenAI Codex CLI

**最新版本**：rust-v0.128.0（2026.5.6）

**技术栈**：
- 核心语言：Rust（2025.6 从 TypeScript 全面重写）
- TUI 框架：Ratatui
- 沙箱：Landlock + seccomp（Linux）/ Seatbelt（macOS）/ PseudoConsole（Windows）
- MCP 协议：MCP Server + Client
- 扩展：Wire Protocol（多语言扩展）

**架构**：
```
codex/
├── codex-rs/           # Rust 核心实现
│   ├── core/           # 业务逻辑核心（Agent 循环 / Harness）
│   ├── tui/            # 终端用户界面（Ratatui）
│   ├── exec/           # 命令执行引擎
│   ├── mcp-server/     # MCP 协议服务端
│   └── linux-sandbox/  # Linux 安全沙箱
├── codex-cli/          # Node.js CLI 包装器（过渡期）
├── sdk/                # SDK（多语言扩展）
└── docs/               # 文档
```

**关键特性**：
- Harness 模式：可观测、可暂停、可恢复的 Agent 循环
- 内核级沙箱：Landlock + seccomp + Seatbelt 四层防护
- /goal 命令：目标驱动的自主循环（Token 预算控制）
- MultiAgentV2：多 Agent 并行（线程池 + 深度控制）
- 插件系统：Skills / MCP / App Connectors / 插件市场
- Triggers：GitHub 事件自动触发
- Automations：定时/长期任务（跨天/周）
- Computer Use：操控电脑（视觉识别+点击+输入）
- 90+ Plugins：Figma/Slack/Notion/Sentry/Datadog 等
- Skills：可复用团队规范（Markdown 定义）
- 记忆系统：diff-based forgetting + 工作区隔离
- 完全开源 Apache-2.0

**模型**：仅 OpenAI 系列（GPT-5.5 / GPT-5.4 / GPT-5.3-Codex）+ Amazon Bedrock

**定价**：ChatGPT Plus $20/月, Pro $200/月

### 2.3 OpenCode（开源社区）

**GitHub**：github.com/opencode-ai/opencode（150K+ Stars）

**技术栈**：
- 核心语言：Go
- TUI 框架：Bubble Tea（Charmbracelet 生态）
- 桌面应用：Tauri（Rust 后端 + React 前端）
- VS Code 扩展：TypeScript
- 数据库：SQLite（会话持久化）
- LSP：内置语言服务器协议支持

**架构**：
```
opencode/
├── cmd/opencode/       # CLI 入口
├── internal/
│   ├── agent/          # Agent 循环与编排
│   ├── tool/           # 工具系统（file_read/write/edit, bash, grep, glob, web_fetch 等）
│   ├── llm/            # 多模型提供商适配层（9+ Provider）
│   ├── session/        # 会话管理
│   ├── mcp/            # MCP 协议客户端
│   ├── lsp/            # LSP 集成
│   ├── config/         # 配置管理
│   └── storage/        # SQLite 持久化
├── pkg/tui/            # TUI 界面（Bubble Tea）
├── desktop/            # 桌面应用（Tauri + React）
└── vscode/             # VS Code 扩展
```

**关键特性**：
- 75+ LLM 提供商支持（OpenAI/Anthropic/Google/Groq/Ollama/Azure/OpenRouter/xAI/Mistral）
- 内置 LSP 集成（代码诊断、定义跳转、引用查找）
- 多会话并行
- 会话分享（链接）
- 订阅登录（Claude Pro / ChatGPT Plus）
- 隐私优先（不存储代码数据）
- 完全开源 MIT 协议
- 650万+ 月活开发者

**模型**：75+ 提供商，包括本地模型（Ollama）

**定价**：免费开源，仅付 API 费用

### 2.4 claude-code-rebuilt（源码重建版）

**GitHub**：github.com/weikma/claude-code-rebuilt

**背景**：2026.3.31 Anthropic npm 包泄露 source map → 源码泄露 → weikma 补全所有缺失部分重建

**技术栈**：与 Claude Code 官方一致
- TypeScript + Bun + React + Ink + Commander.js + Zod + MCP SDK

**与官方差异**：
- 禁用功能：Daemon Workers、Voice Mode、Computer Use（feature flag 控制）
- 无桌面应用、无 IDE 扩展
- 法律灰色地带（基于泄露源码重建）

**价值**：学习 Claude Code 内部实现的最佳参考

---

## 三、三方源码深度对比

### 3.1 Agent Loop 对比

| 维度 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| 设计模式 | Go goroutine 循环 | async/await 循环 | Harness 模式（可观测/可暂停/可恢复） |
| 子 Agent | 独立 Agent 实例 | Task 工具委派 | MultiAgentV2（线程池+深度控制） |
| 上下文管理 | 截断+摘要 | 截断+摘要 | Context Compaction（自动压缩） |
| 可暂停/恢复 | ❌ | ❌ | ✅ 原生支持 |
| Token 预算 | ❌ | ❌ | ✅ /goal + 预算控制 |

### 3.2 工具系统对比

| 工具 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| 文件读取 | file_read | Read | read_file |
| 文件写入 | file_write | Write | write_file |
| 精确编辑 | file_edit (search/replace) | Edit (search/replace) | apply_patch (统一diff) |
| 命令执行 | bash | Bash | shell |
| 文件搜索 | glob | Glob | glob |
| 内容搜索 | grep | Grep | grep |
| 子任务 | ❌ | Task | subagent |
| JS REPL | ❌ | ❌ | js_repl |
| 图像生成 | ❌ | ❌ | image_gen |
| 参数验证 | JSON Schema | Zod（最强） | Rust 类型系统 |
| MCP 动态工具 | ✅ | ✅ | ✅ + 插件市场 |

### 3.3 安全机制对比

| 维度 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| 权限模型 | allow/deny/ask | allow/deny + 通配符 | 内核级沙箱 |
| 沙箱实现 | 无 | 无 | Landlock+seccomp+Seatbelt |
| 文件系统隔离 | ❌ | ❌ | ✅ |
| 网络隔离 | ❌ | ❌ | ✅ |
| 敏感数据保护 | ❌ | ❌ | ✅ |

### 3.4 UI 层对比

| 维度 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| TUI 框架 | Bubble Tea (Go) | Ink (React) | Ratatui (Rust) |
| Vim 支持 | ❌ | ❌ | ✅ |
| 桌面应用 | ✅ Tauri (Beta) | ❌ | ✅ 独立桌面 App |
| VS Code 扩展 | ✅ | ❌ | ✅ |
| JetBrains 插件 | ❌ | ❌ | ✅ |

### 3.5 扩展性对比

| 维度 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| MCP 协议 | 客户端 | 客户端 | 客户端+服务端 |
| 插件系统 | ❌ | ❌ | ✅ 插件市场+Skills |
| Hooks | ❌ | ❌ | ✅ PreToolUse/PostToolUse/Stop |
| Triggers | ❌ | ❌ | ✅ GitHub 事件触发 |
| Automations | ❌ | ❌ | ✅ 定时/长期任务 |
| LSP 集成 | ✅ 内置 | ❌ | ❌ |

### 3.6 综合评分

| 维度 | OpenCode | claude-code-rebuilt | Codex CLI |
|---|---|---|---|
| Agent 核心能力 | ⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| 多模型支持 | ⭐⭐⭐⭐⭐ | ⭐ | ⭐⭐ |
| 安全机制 | ⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐⭐ |
| 扩展生态 | ⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐⭐ |
| 桌面应用 | ⭐⭐⭐ | ⭐ | ⭐⭐⭐⭐ |
| IDE 集成 | ⭐⭐⭐ | ⭐ | ⭐⭐⭐⭐ |
| 开发门槛 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| 法律合规 | ⭐⭐⭐⭐⭐ | ⭐ | ⭐⭐⭐⭐⭐ |
| 社区生态 | ⭐⭐⭐⭐⭐ | ⭐ | ⭐⭐⭐⭐ |
| 性能 | ⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐⭐ |

---

## 四、推荐方案

### 最终建议：以 OpenCode 为骨架 + 参考 Codex 架构 + Go 实现

**理由**：
1. OpenCode 已有 CLI + 桌面应用(Tauri) + IDE 扩展 + 多模型支持 → 省去大量基础工作
2. Codex 的 Agent 核心（Harness 模式）、安全机制（内核沙箱）、扩展生态（插件+Hooks+Triggers）最成熟 → 值得参考移植
3. Go 语言开发效率高、单二进制分发、并发模型好 → 适合快速迭代

**需要补充的能力**：
- [ ] Harness 模式 Agent 循环（参考 Codex codex-rs/core/）
- [ ] 工作流引擎（/goal 命令、Triggers、Automations）
- [ ] 更强的安全机制（参考 Codex 的沙箱设计）
- [ ] 插件系统（Skills + 插件市场）
- [ ] Hooks 系统（PreToolUse / PostToolUse / Stop Logic）
- [ ] Computer Use 能力
- [ ] 记忆系统（跨会话持久化 + Context Compaction）
- [ ] 中文本地化
- [ ] JetBrains 插件

---

## 五、待克隆的源码仓库

```bash
# 在项目目录下克隆三个参考项目
cd d:\AI\github氛围编程\z9

# OpenCode（主项目骨架）
git clone https://github.com/opencode-ai/opencode.git

# Codex CLI（架构参考）
git clone https://github.com/openai/codex.git

# claude-code-rebuilt（学习参考）
git clone https://github.com/weikma/claude-code-rebuilt.git
```

---

## 六、2026 年 AI 编程工具市场格局

### 三条赛道

1. **订阅型 CLI**（Claude Code $20-200/月、Codex $20/月起）→ 开箱即用，供应商锁定
2. **免费/开源型 CLI**（OpenCode、Aider、Gemini CLI）→ 灵活自主，需动手
3. **编排型框架**（Symphony、OpenClaw）→ 团队自动化，配置复杂

### 其他重要开源项目

| 工具 | Stars | 语言 | 模型支持 | 界面 | 亮点 |
|---|---|---|---|---|---|
| Aider | 40K | Python | 75+ | CLI | 终端极客最爱，BYOK |
| Cline | 58K | TypeScript | 75+ | VS Code | 人机协同 GUI |
| Roo Code | 22K | TypeScript | 30+ | VS Code | 多模式（架构师/编码/询问） |
| Goose | - | Go | 多 | CLI | Block 出品 |
| Continue | 31K | TypeScript | BYOK | VS Code/JetBrains | 完全开源 |

### 2026 年关键趋势

1. 多 Agent 协同编码成为主流
2. 低代码与 AI Coding 深度融合
3. 聚焦"工程化落地"，拒绝"原型化玩具"
4. MCP 协议成为行业标准
5. Context Compaction（上下文自动压缩）解决长任务问题
6. Adaptive Thinking（自适应思考）动态调整推理深度
