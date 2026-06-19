# Alaric

> Local AI coding assistant with Web, TUI, CLI, and VS Code entry points.

[![CI](https://github.com/alaric-ai/alaric/actions/workflows/ci.yml/badge.svg)](https://github.com/alaric-ai/alaric/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Alaric is a local-project AI coding assistant with Web and TUI entry points. It includes chat sessions, slash commands, Agent workflows, Goal scheduling, search, memory, MCP integration, and multi-provider model support.

## Architecture

```
cmd/alaric/main.go
  ├── --web   → internal/app (HTTP server, go:embed React SPA)
  ├── --tui   → internal/tui (Bubble Tea terminal UI)
  └── --run   → single-prompt execution

internal/app/
  ├── harness/    → conversation loop, compaction, context shaping
  ├── provider/   → 13 LLM provider adapters
  ├── tools/      → built-in tools (bash, edit, browser, desktop, vision)
  ├── runner/     → local runner + cloud runner stub
  ├── mcp/        → MCP client/server (stdio)
  ├── lsp/        → LSP diagnostics
  ├── db/         → SQLite (WAL, FTS5, 12 tables)
  ├── release/    → release checklist, validation runner
  ├── sandbox/    → platform-specific isolation
  └── agent/      → agent orchestration, governance

frontend/src/
  ├── components/ → React 19 SPA (Monaco, xterm, 28+ inspector tabs)
  ├── store/      → Zustand state (chat, session, settings, workspace)
  ├── i18n/       → zh/en translations
  └── services/   → API client, SSE streaming
```

## Feature Matrix

| Feature | Web | TUI | CLI | VS Code |
|---------|:---:|:---:|:---:|:-------:|
| Chat sessions | ✓ | ✓ | ✓ | ✓ |
| Slash commands | ✓ | ✓ | ✓ | — |
| Agent orchestration | ✓ | ✓ | — | — |
| Goal scheduling | ✓ | — | — | — |
| MCP integration | ✓ | ✓ | — | — |
| LSP diagnostics | ✓ | — | — | — |
| Desktop automation | ✓ | — | — | — |
| Vision/image analysis | ✓ | — | — | — |
| Sandbox isolation | ✓ | ✓ | ✓ | ✓ |
| Release checklist | ✓ | — | — | — |
| Cost tracking | ✓ | — | — | — |
| i18n (zh/en) | ✓ | — | — | — |
| Code diff view | ✓ | — | — | ✓ |
| Terminal panel | ✓ | — | — | — |

## Quick Start

```bash
# Build
cd frontend && npm ci && npm run build:embed && cd ..
go build -o alaric ./cmd/alaric

# Run Web UI
./alaric --web
# → http://127.0.0.1:9876

# Run TUI
./alaric

# Single prompt
./alaric --run "explain this codebase"
```

Configure provider credentials via environment variables:

```bash
export OPENAI_API_KEY="<your-openai-api-key>"
export ANTHROPIC_API_KEY="<your-anthropic-api-key>"
export DEEPSEEK_API_KEY="<your-deepseek-api-key>"
```

Supported providers: Anthropic, OpenAI, Gemini, DeepSeek, Ollama, Groq, XAI, OpenRouter, Bedrock, Azure, VertexAI, MiniMax, Copilot.

## Development

本地自用优先使用这些 PowerShell 入口；它们封装了当前项目约定的快速检查、提交前计划门禁和临时产物清理：

```powershell
.\scripts\dev-web.ps1 -CheckOnly
.\scripts\pre-commit-local.ps1 -PlanOnly
.\scripts\personal-quick-check.ps1 -FastOnly
.\scripts\clean-local-artifacts.ps1
```

```bash
# Go tests
go test -short -count=1 ./...    # fast
go test -count=1 ./...           # full

# Frontend
cd frontend
npm run lint                     # lint
npm run smoke:acceptance         # smoke tests

# Regression
.\scripts\regression-preflight.ps1

# Full build
.\scripts\build.bat              # Windows
.\scripts\build.sh               # Unix
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

## Documentation

- [个人自用维护手册](docs/PERSONAL_SELF_USE_MAINTENANCE.md)
- [当前文档索引](docs/INDEX.md)
- [开发进度](DEV_PROGRESS.md)
- [配置示例](.z9.example.toml)
- Runtime: `/doctor`, `/help`

## Security

- API keys only via environment variables, never committed
- Sandbox isolation with platform-specific restrictions
- Secret scanning in CI (gitleaks)
- Sensitive file protection (.env, credentials)

## License

[MIT](LICENSE)
