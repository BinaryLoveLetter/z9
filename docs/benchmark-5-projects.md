# Alaric vs Claude Code vs Codex CLI vs Hermes Agent vs OpenCode 全维度对标

> 2026-05-15

---

## 项目概况

| | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **开发商** | Anthropic | OpenAI | Nous Research | SST (社区) | 独立 |
| **GitHub Stars** | — (闭源) | — | ~500 | **140,000+** | — |
| **许可** | Proprietary | Apache 2.0 | MIT | MIT | MIT (计划) |
| **语言** | TypeScript | Go + TS | Python | TypeScript (Bun) | **Go + TS** |
| **首次发布** | 2025 Q1 | 2025 Q2 | 2025 Q3 | 2024 Q4 | 2025 Q2 |
| **定位** | Claude 专属终端代理 | 通用 AI 编程终端代理 | 记忆型 Agent | 多模型终端 IDE | 多模型 AI 编程平台 |

---

## 界面与交互

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **TUI 终端界面** | ✅ Bubble Tea | ✅ 基础 | ✅ Python 终端 | ✅ Bubble Tea 风格 | ✅ Bubble Tea + Bubbles |
| **Web UI** | ❌ | ✅ Dashboard | ❌ | ✅ Solid.js | ✅ **React 19 + Tailwind + Monaco** |
| **桌面应用** | ❌ | ❌ | ❌ | ✅ **Tauri** | ❌ |
| **VS Code 插件** | ✅ 官方 | ❌ | ❌ | ✅ CLI 集成 | ✅ 侧边栏聊天 + 补全 + Diff |
| **双主题** | ❌ | ❌ | ❌ | ✅ | ✅ |
| **中英双语** | ❌ | ❌ | ❌ | ❌ | ✅ **70+ key i18n** |
| **移动端** | N/A | ❌ | ❌ | ❌ | ✅ |
| **多会话并行** | ⚠️ | ❌ | ❌ | ✅ | ❌ |

---

## 模型支持

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **Provider 数量** | 1 (Claude) | 1 (OpenAI) | 可配置 | **75+** | 12 |
| **OpenAI** | ❌ | ✅ | ✅ | ✅ | ✅ |
| **Anthropic** | ✅ | ❌ | ✅ | ✅ | ✅ |
| **Gemini** | ❌ | ❌ | ✅ | ✅ | ✅ |
| **DeepSeek** | ❌ | ❌ | ✅ | ✅ | ✅ |
| **Ollama 本地** | ❌ | ❌ | ❌ | ✅ | ✅ |
| **OpenRouter** | ❌ | ❌ | ✅ | ✅ | ✅ |
| **模型路由** | ❌ | ❌ | ❌ | ✅ planner/executor/fallback | ❌ |
| **ContextWindow 可配** | ❌ | ❌ | ❌ | ❌ | ✅ **.toml 覆盖** |
| **1M 上下文** | ✅ | ❌ | ❌ | ⚠️ | ✅ **多模型可配** |

---

## 记忆系统

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **文件级记忆** | ✅ CLAUDE.md | ✅ 项目级 | ❌ | ✅ **AGENTS.md 层级** | ✅ ALARIC.md + MEMORY.md |
| **对话提取记忆** | ❌ | ❌ | ✅ **LLM 策展** | ❌ | ✅ 中英 14 关键词 |
| **跨会话记忆** | ✅ 文件 | ✅ DB | ✅ Honcho dialectic | ✅ FTS5 | ✅ SessionEventMemory + DB |
| **全文搜索** | ❌ | ❌ | ✅ **FTS5 + trigram** | ❌ | ✅ **FTS5 unicode61** |
| **记忆自动刷新** | ❌ | ❌ | ✅ **periodic nudges** | ❌ | ❌ |
| **技能习得** | ❌ | ❌ | ✅ **自主创建 Skill** | ❌ | ⚠️ Plugin 系统 |
| **记忆数量限制** | 无 | 无 | 无 | 无 | ✅ 无 |
| **前端编辑** | 手动文件 | ❌ | ❌ | ❌ | ✅ **inline 编辑+删除** |

---

## 核心引擎

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **编排引擎** | ✅ queryLoop | ✅ ThreadManager | ✅ Agent loop | ✅ Agent Runtime | ✅ State + recover + compact |
| **上下文压缩** | ✅ | ✅ | ✅ **轨迹压缩+LLM摘要** | ✅ 三级保护 | ✅ 分层压缩 + PrefixLockCount |
| **Prompt Caching** | ✅ Anthropic | ❌ | ❌ | ❌ | ✅ **多模型前缀稳定化** |
| **Token 估算** | ✅ | ✅ | ✅ **HuggingFace tokenizer** | ✅ | ✅ CJK 感知 + rune 计数 |
| **智能工具分发** | ✅ | ❌ | ❌ | ❌ | ✅ 前3轮全量+核心+最近 |
| **工具结果截断** | ✅ | ❌ | ❌ | ❌ | ✅ 按类型分层 |
| **工具依赖分析** | ❌ | ✅ | ❌ | ❌ | ✅ 读优先/写串行/并 |

---

## 多 Agent 编排

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **串行编排** | ✅ | ✅ | ❌ | ✅ | ✅ RunSequential |
| **并行编排** | ✅ | ✅ | ❌ | ✅ | ✅ SpawnParallel |
| **角色定义** | ✅ | ✅ | ❌ | ✅ | ✅ 6 Profile |
| **Peer-to-Peer Mesh** | ❌ | ❌ | ❌ | ✅ **Full P2P** | ❌ |
| **治理预算** | ❌ | ✅ | ❌ | ❌ | ✅ |
| **可视化** | ❌ | ✅ | ❌ | ❌ | ✅ Web 10 Tab + TUI 4 Tab |
| **状态机** | ❌ | ❌ | ❌ | ✅ **2级 (5+10状态)** | ✅ |

---

## 安全

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **权限系统** | ✅ | ✅ | ❌ | ✅ | ✅ 4 模式 |
| **沙箱** | ✅ | ✅ RestrictedToken | ❌ | ❌ | ✅ **4 级** |
| **敏感文件保护** | ❌ | ✅ | ❌ | ❌ | ✅ **写保护** |
| **网络隔离** | ❌ | ✅ | ❌ | ❌ | ✅ **none/local/all** |
| **进程树 Kill** | ❌ | ❌ | ❌ | ❌ | ✅ |
| **密钥管理 Vault** | ❌ | ✅ | ❌ | ❌ | ✅ |
| **密钥扫描** | ✅ | ✅ | ❌ | ❌ | ✅ |

---

## 扩展性

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **MCP Client** | ✅ | ❌ | ❌ | ✅ **全协议** | ✅ Client + Server + stdio |
| **MCP Server** | ✅ | ❌ | ❌ | ❌ | ✅ |
| **Plugin 系统** | ❌ | ❌ | ❌ | ✅ Zod + Effect | ✅ **Go plugin (.so)** |
| **LSP 集成** | ✅ | ✅ | ❌ | ✅ **零配置** | ✅ gopls + 实时诊断 |
| **Slash Commands** | ✅ 自定义 | ❌ | ❌ | ✅ Markdown 定义 | ✅ 15 内置 + Plugin |
| **Hooks 系统** | ✅ | ❌ | ❌ | ✅ **25+ 钩子** | ✅ Event + Hook |

---

## 工程

| 功能 | Claude Code | Codex CLI | Hermes Agent | OpenCode | **Alaric** |
|---|:---:|:---:|:---:|:---:|:---:|
| **单元测试** | ✅ | ✅ | ✅ | ✅ | ✅ 31 files, 22 pkgs |
| **E2E 测试** | ❌ | ❌ | ❌ | ❌ | ✅ **10 E2E HTTP+SSE** |
| **Benchmark** | ❌ | ❌ | ❌ | ❌ | ✅ **7 benchmarks** |
| **DB 写入可靠性** | ❌ | ❌ | ✅ retry+jitter+WAL | ❌ | ✅ **executeWrite** |
| **Go vet** | ❌ | ❌ | ❌ | ❌ | ✅ clean |
| **CI/CD 非交互** | ❌ | ❌ | ❌ | ✅ `opencode run` | ❌ |
| **Conventional Commits** | ❌ | ❌ | ❌ | ❌ | ✅ 60+ |

---

## 独有优势汇总

### Claude Code 独有
- Anthropic 深度集成（Prompt Caching 原生支持）
- 1M 上下文（Claude 专用）

### Codex CLI 独有
- Go 原生 Tool Calling 链
- TDD + Build 自动修复循环
- 事务性编辑（git stash checkpoint）
- AST 搜索（go/parser）

### Hermes Agent 独有
- Honcho dialectic user modeling
- FTS5 + trigram 双分词（CJK 支持更好）
- 技能自主习得（完成复杂任务 → 自动创建 Skill）
- Periodic nudges（定期复查记忆是否过期）
- 轨迹压缩 + LLM 摘要
- HuggingFace tokenizer（真实 token 计数）

### OpenCode 独有
- **75+ Provider** 统一接口
- **模型路由**（planner/executor/fallback 分派不同模型）
- **AGENTS.md 层级**（项目/模块/组件三级）
- **Peer-to-Peer Agent Mesh**（多 Agent 平等协作）
- **Tauri 桌面应用**
- **多会话并行**（同一仓库不同分支同时跑）
- **150ms 冷启动**
- **非交互 CI/CD 模式**
- 25+ Hook 事件

### Alaric 独有
- **唯一同时有 Web+TUI+VS Code 三端的项目**
- **中英双语 i18n**
- **Plugin 系统（Go 原生）**
- **敏感文件保护 + 网络隔离 none/local/all + 进程树 Kill**
- **E2E 测试 + Benchmark 全覆盖**
- **12 Provider + Ollama 本地**
- **ContextWindow 用户可配**
- **MemoryTab（前端编辑/删除记忆）**
- **Cost 追踪（session/today/month）**

---

## 短板对照

| 短板 | 谁做得好 | Alaric 差距 |
|------|---------|------------|
| Provider 数量 | OpenCode (75+) | 12 |
| 模型路由 | OpenCode | ❌ |
| AGENTS.md 层级 | OpenCode | ALARIC.md 仅单文件 |
| Agent P2P Mesh | OpenCode | ❌ |
| 多会话并行 | OpenCode | ❌ |
| CI/CD 非交互 | OpenCode | ❌ |
| 桌面应用 | OpenCode (Tauri) | ❌ |
| FTS5 trigram (CJK) | Hermes Agent | unicode61 |
| 真实 tokenizer | Hermes Agent (HF) | 字符估算 |
| 技能自主习得 | Hermes Agent | Plugin 需手动 |
| 社区/生态 | OpenCode (140K★) | 0 |
