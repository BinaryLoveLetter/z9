# Alaric vs Claude Code vs Codex CLI 对比

> 2026-05-15

---

## 产品定位

| | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **开发商** | Anthropic | OpenAI | 独立 |
| **许可** | Proprietary | Apache 2.0 | MIT (计划) |
| **语言** | TypeScript | Go (后端) + TypeScript (前端) | Go + TypeScript |
| **定位** | Claude 专属终端代理 | 通用 AI 编程终端代理 | 多模型 AI 编程平台 |

---

## 界面

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **TUI (终端界面)** | ✅ Bubble Tea 风格 | ✅ 基础终端 | ✅ Bubble Tea + Bubbles |
| **Web UI** | ❌ | ✅ React Dashboard | ✅ React 19 + Tailwind + Monaco |
| **VS Code 插件** | ✅ 官方插件 | ❌ | ✅ 侧边栏聊天 + 行内补全 + Diff |
| **双主题 (亮/暗)** | ❌ | ❌ | ✅ CSS 变量 + Tailwind |
| **移动端响应式** | N/A | ❌ | ✅ |
| **中文界面** | ❌ | ❌ | ✅ 70+ key 中英双语 |

---

## 记忆系统

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **文件记忆** | ✅ CLAUDE.md / MEMORY.md | ✅ 项目级 memory 文件 | ❌ |
| **对话提取记忆** | ❌ | ❌ | ✅ 正则提取 + 关键词匹配 |
| **跨会话记忆** | ✅ (文件持久) | ✅ (DB) | ✅ SessionEventMemory + DB |
| **记忆数量限制** | 无限制 (文件) | 无限制 | ⚠️ 最多 5 条 |
| **记忆可编辑** | ✅ (手动编辑文件) | ✅ | ⚠️ MemoryTab 前端骨架 |
| **记忆注入 system prompt** | ✅ | ✅ | ✅ line 714 |
| **自动记忆提取** | ❌ | ❌ | ✅ "重要"/"记住" 关键词触发 |
| **启动时加载记忆** | ✅ 自动读文件 | ✅ | ✅ loadMemoriesFromDB() |

**Alaric 记忆系统薄弱点：**
- MemoryTab 前端 UI 只有骨架，无法编辑/删除（待验证）
- 记忆提取依赖关键词匹配，语义理解不足

---

## 核心引擎

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **编排引擎 (Harness)** | ✅ queryLoop | ✅ ThreadManager | ✅ State + recover + compact |
| **上下文压缩** | ✅ | ✅ | ✅ 分层压缩 + PrefixLockCount |
| **Prompt Caching** | ✅ Anthropic 专属 | ❌ | ✅ 多模型前缀稳定化 |
| **Token 准确估算** | ✅ | ✅ | ✅ CJK 感知 + rune 计数 |
| **1M 上下文** | ✅ (Claude 专用) | ❌ | ✅ 多模型可配置 |
| **智能工具分发** | ✅ | ❌ | ✅ 前3轮全量 + 后续核心+最近 |
| **工具结果截断** | ✅ | ❌ | ✅ 按类型分层截断 |
| **工具依赖分析** | ❌ | ✅ | ✅ 读优先/写串行/无依赖并行 |
| **TaskTracker (TODO)** | ✅ | ❌ | ✅ 自动解析 + 进度追踪 |
| **对话记忆跨会话** | ❌ | ✅ | ✅ SessionEventMemory + DB |

---

## 多 Agent 编排

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **串行编排** | ✅ | ✅ | ✅ RunSequential |
| **并行编排** | ✅ | ✅ | ✅ SpawnParallel |
| **角色定义** | ✅ | ✅ | ✅ 6 种 Agent Profile |
| **治理预算** | ❌ | ✅ | ✅ MaxAgents/Events/Duration |
| **Agent 线程可视化** | ❌ | ✅ | ✅ Web 10 Tab + TUI 4 Tab |
| **工作流复查** | ❌ | ✅ | ✅ Review/复盘 panel |

---

## 开发生态

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **TDD 自动修复** | ❌ | ✅ | ✅ 3 次重试 + 递增修复 |
| **Build 自动修复** | ❌ | ✅ | ✅ 5 次重试 + 编译器错误提取 |
| **事务性编辑** | ❌ | ✅ (git stash) | ✅ git stash + EventError 日志 |
| **/ship 命令** | ❌ | ✅ | ✅ 暂存前安全自审 + 密钥扫描 |
| **/test /status** | ✅ | ✅ | ✅ 完整命令体系 |
| **AST 搜索** | ❌ | ✅ (go/parser) | ✅ 6 种查询 (func/type/call/impl/ref/symbols) |
| **Computer Use** | ✅ (浏览器) | ❌ | ✅ chromedp 10 操作 |
| **Browser 工具** | ✅ | ❌ | ✅ screenshot/navigate/click/type/find |

---

## 安全

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **权限系统** | ✅ allow/deny/always | ✅ | ✅ ModeDefault/AcceptEdits/Bypass |
| **沙箱执行** | ✅ | ✅ (RestrictedToken) | ✅ 4 级 (Policy/Platform/Kernel) |
| **敏感文件保护** | ❌ | ✅ | ✅ .env/git config/credentials 写保护 |
| **网络隔离** | ❌ | ✅ | ✅ none/local/all 三级 |
| **进程树 Kill** | ❌ | ❌ | ✅ taskkill(win) + kill -9(unix) |
| **密钥管理 (Vault)** | ❌ | ✅ | ✅ CredentialEntry + scope |
| **密钥泄露扫描** | ✅ | ✅ | ✅ sk-... bearer password token |

---

## 扩展性

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **MCP 协议** | ✅ Client + Server | ❌ | ✅ Client + Server + stdio |
| **Plugin 系统** | ❌ | ❌ | ✅ Go plugin (.so) + 接口 |
| **多 Provider** | ❌ (仅 Claude) | ✅ | ✅ 12 Provider + Ollama 本地 |
| **LSP 集成** | ❌ | ✅ | ✅ gopls + 实时诊断 |
| **OpenRouter** | ❌ | ❌ | ✅ |
| **Slash Commands** | ✅ 自定义 | ❌ | ✅ 15 内置 + Plugin 可注册 |

---

## 测试 & 工程质量

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **单元测试** | ✅ | ✅ | ✅ 31 test files, 22 packages |
| **E2E 测试** | ❌ | ❌ | ✅ 10 E2E HTTP + SSE |
| **Benchmark** | ❌ | ❌ | ✅ 7 benchmarks + -benchmem |
| **Go vet** | ❌ | ❌ | ✅ clean |
| **Conventional Commits** | ❌ | ❌ | ✅ 60+ commits |

---

## 成本 & 模型

| 功能 | Claude Code | Codex CLI | Alaric |
|---|:---:|:---:|:---:|
| **Provider 数量** | 1 (Claude) | 1 (OpenAI) | **12** |
| **本地模型 (Ollama)** | ❌ | ❌ | ✅ |
| **Cost 追踪** | ✅ | ❌ | ✅ usage_logs + session/today/month |
| **ContextWindow 可配** | ❌ | ❌ | ✅ .toml 覆盖 |

---

## 总览

| 维度 | Alaric 优势 | Alaric 差距 |
|------|------------|------------|
| 界面 | Web+TUI+VS Code 三端, 中英双语, 移动端 | — |
| 引擎 | 多模型 Prompt Caching, CJK Token 估算, 1M 可配 | — |
| 记忆 | 自动提取对话记忆, ALARIC.md/MEMORY.md/AGENTS.md 文件级记忆 | MemoryTab UI 待完善, 语义提取不足 |
| 安全 | 敏感文件保护, 网络隔离, 进程树 Kill | — |
| 扩展 | Plugin 系统, 12 Provider, Ollama 本地, MCP Client/Server/stdio | MCP 缺 StreamableHTTP transport |
| 工程 | E2E 测试, Benchmark, go vet 全覆盖 | 未在真实项目大规模验证 |
| 模型 | 12 Provider vs 1, 成本追踪 | 无模型训练/微调能力 |
| 生态 | 开源 (计划中) | 无官方支持/社区 |
