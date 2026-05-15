# Alaric — AI 编程智能体

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)](https://go.dev)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.8-3178C6?logo=typescript)](https://www.typescriptlang.org)
[![Tailwind](https://img.shields.io/badge/Tailwind-4-06B6D4?logo=tailwindcss)](https://tailwindcss.com)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

**Alaric** 是一个 Web 优先的 AI 编程智能体，支持 TUI 终端界面。零安装、跨设备、远程可访问。

---

## 界面

```
┌──────────────────────────────────────────────────────────┐
│  Header: Logo + 模型选择 + Zen模式 + 主题 + 设置          │
├──────────┬───────────────────────┬───────────────────────┤
│ 16 Tab   │   Chat Area           │   IDE (Right Panel)   │
│ 纵向侧栏  │                       │                       │
│          │   Message Bubbles     │   Tab Bar             │
│ 📁 文件   │   (Claude Code 风格)  │   Monaco Editor       │
│ 🔀 变更   │                       │   (全屏编辑)           │
│ 🎯 Goal  │   Tool Cards          │                       │
│ 📋 复盘   │                       │                       │
│ 🩺 诊断   │   / 斜杠命令          │                       │
│ ⌨ 命令   │   @ 文件引用           │                       │
│ ⚡ 事件   │   ! 终端模式           │                       │
│ 🤖 Agent │                       │                       │
│ 🧠 记忆   │                       │                       │
│ 🔌 MCP   │                       │                       │
│ 📖 故事线 │                       │                       │
│ 💰 成本   │                       │                       │
│ 📝 片段   │                       │                       │
│ 📄 记录   │                       │                       │
│ 📊 状态   │                       │                       │
├──────────┴───────────────────────┴───────────────────────┤
│  StatusBar: Running · Turn 3 · Token 1.2K                │
│  Terminal Panel (Ctrl+J)                                  │
└──────────────────────────────────────────────────────────┘
```

---

## 功能特性

### 核心能力
- **多 Provider 支持**: Anthropic / OpenAI / DeepSeek / Ollama
- **流式对话**: SSE 实时推送 + 轮询回退 + 指数退避自动重连
- **8 个内置工具**: read / write / edit / patch / bash / grep / glob / ls
- **17 个斜杠命令**: /goal /review /commit /compact /help /clear 等
- **权限系统**: 3 模式 + 拒绝优先 + 30+ 安全检查规则

### 编辑器 & 终端
- **Monaco Editor**: CDN 加载 + 回退 textarea + LSP 诊断标记 + 主题同步
- **Diff 对比**: Changes Tab 点击文件查看 git diff
- **Terminal**: xterm.js + WebSocket 连接 + 自动重连
- **Zen 模式**: 全屏沉浸编码 (Ctrl+Z)

### 特色功能 (7 项)
1. **代码故事线** — AI 自动生成项目演进时间线
2. **小火人成就** — 10 种成就自动追踪 + 弹窗通知
3. **MCP 插件市场** — 可视化管理 MCP 服务器
4. **代码健康报告** — 评分 A-D + LSP/Git/费用汇总
5. **AI 工作报告** — 会话结束自动生成工作总结
6. **智能嗅探** — 根据文件状态推荐下一步操作
7. **记忆宫殿** — 分类卡片管理跨会话偏好

### 上下文管理 (5 层)
1. Budget Reduction — 单条消息大小限制
2. Snip — 裁剪最早消息 (200条上限)
3. Microcompact — 合并连续工具调用
4. Context Collapse — 虚拟投影 (>80K token 触发)
5. Auto-Compact — 模型生成摘要 (95% 预算阈值)

### 输入增强
- `/` 斜杠命令自动补全 (17 个后端 + 3 个前端 + 自定义)
- `@` 文件引用模糊搜索 + `#L10-20` 行号引用
- `!` 终端模式直接执行命令
- `/copy` `/export` `/review` `/zen` 快捷命令

### 会话管理
- 16 Tab 纵向侧栏 + 三栏可拖拽布局
- 会话归档/删除 + 快速切换标签
- Transcript 对话记录查看器
- 原生 Windows 文件夹选择器

### 设置系统
- 12 个功能开关 + 3 种审批模式
- 文件持久化 (.alaric/settings.json) + AI 可编辑
- 桌面通知 + 跟随系统自动主题

### 其他
- TUI 终端界面 (Bubble Tea + Lipgloss)
- 移动端适配
- i18n 国际化 (中/英 90+ key)
- 自定义斜杠命令
- PWA 支持
- 代码片段库 + 成本仪表板
- Circuit Breaker 熔断保护

---

## 快速开始

### 安装

```bash
git clone https://github.com/alaric-ai/alaric.git
cd alaric
go build -o alaric ./cmd/alaric
```

### 配置

创建 `.z9.toml` (参考 `.z9.example.toml`)：

```toml
default_provider = "anthropic"

[provider.anthropic]
api_key = "sk-ant-..."
base_url = "https://api.anthropic.com"
model = "claude-sonnet-4-20250514"
```

### 启动

```bash
# Web 界面 (默认 http://127.0.0.1:9876)
./alaric --web

# TUI 终端界面
./alaric

# 命令行提问
./alaric "帮我写一个 HTTP 服务"
```

---

## 技术架构

```
┌─────────────────────────────────────────────┐
│  Frontend (React 19 + TypeScript + Tailwind) │
│  SPA → embedded in Go binary via //go:embed  │
├─────────────────────────────────────────────┤
│  Backend (Go)                                │
│  HTTP/SSE/WS Server + Harness Agent Loop     │
│  + Command Registry + Permission Engine      │
├─────────────────────────────────────────────┤
│  Provider Layer                              │
│  Anthropic / OpenAI / DeepSeek / Ollama      │
├─────────────────────────────────────────────┤
│  Storage                                     │
│  SQLite (sessions/messages/chronicle)        │
│  + File System (settings/memory/snippets)    │
└─────────────────────────────────────────────┘
```

### 前端组件 (44 个)

```
components/
  chat/     ChatView, MessageList, InputArea, TaskLauncher,
            ContextHints, SessionTabs, OnboardingWizard,
            MessageContextMenu
  common/   Markdown, ToolCard, Toast, Skeleton, ErrorBoundary,
            CommandCenter, KeyboardHelp, MascotAvatar,
            AchievementNotification, AppDialog, FileTree
  editor/   MonacoEditor, TabBar, DiffView
  inspector/ WorkspaceTab, ChangesTab, GoalTab, DigestTab,
            HealthTab, CommandsTab, EventsTab, AgentsTab,
            MemoryTab, MCPTab, ChronicleTab, CostTab,
            SnippetsTab, TranscriptTab, RuntimeTab
  layout/   Header, Sidebar, Inspector, StatusBar, RightPanel
  settings/ SettingsPanel
  terminal/ TerminalPanel
```

### 后端包 (23 个)

```
internal/
  agent/ app/ commands/ config/ db/ e2e/ executor/
  goal/ harness/ hooks/ lsp/ mcp/ patch/ permission/
  plugin/ provider/ safety/ sandbox/ schema/ skills/
  tools/ tui/ types/ vault/
```

---

## 项目结构

```
.
├── cmd/alaric/          # 入口
├── internal/            # 后端核心
│   ├── app/             # Web 服务器 + 应用组装
│   ├── harness/         # Agent 编排循环
│   ├── commands/        # 17 个斜杠命令
│   ├── tools/           # 8 个内置工具
│   ├── provider/        # 多模型适配
│   └── tui/             # 终端界面
├── frontend/            # React SPA
│   └── src/
│       ├── components/  # 44 个组件
│       ├── store/       # 5 个 Zustand store
│       ├── hooks/       # 2 个自定义 hook
│       ├── services/    # API + SSE
│       ├── i18n/        # 中/英翻译
│       └── styles/      # Tailwind + CSS 变量
├── docs/                # 文档
├── scripts/             # 构建脚本
└── vscode-extension/    # VS Code 插件
```

---

## 构建

```bash
# 完整构建 (前端 + 后端)
./scripts/build.bat   # Windows
./scripts/build.sh    # Unix

# 或分步:
cd frontend && npm install && npm run build
cd .. && go build -o alaric ./cmd/alaric
```

输出: 单二进制 ~42MB（含嵌入式前端 SPA）。

---

## 开发

```bash
# 前端开发 (HMR, 端口 5173)
cd frontend && npm run dev

# 后端开发 (端口 9876)
go run ./cmd/alaric --web --debug
```

前端 Vite 开发服务器自动代理 `/api` 到后端 9876。

---

## License

MIT
