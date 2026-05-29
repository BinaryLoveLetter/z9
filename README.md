# Alaric

Alaric is a local-project AI coding assistant with Web and TUI entry points. It includes chat sessions, slash commands, Agent workflows, Goal scheduling, search, memory, MCP integration, and multi-provider model support.

## 快速开始

开发验证可以先跑 Go 检查和前端 lint。准备发布或构建单二进制时，必须使用 `npm run build:embed` 或仓库构建脚本，让 `frontend/dist` 同步到 Go 的 `internal/app/dist` 嵌入目录。

```powershell
go test -count=1 ./...
cd frontend
npm ci
npm run lint
npm run build:embed
cd ..
go build -o alaric.exe ./cmd/alaric
```

也可以直接使用发布构建脚本：

```powershell
.\scripts\build.bat
```

配置 Provider 凭证时使用本地环境变量，不要提交真实密钥。

```powershell
$env:OPENAI_API_KEY="your-local-key"
$env:ANTHROPIC_API_KEY="your-local-key"
```

启动 Web UI：

```powershell
.\alaric.exe --web
```

默认地址：

```text
http://127.0.0.1:9876
```

启动 TUI：

```powershell
.\alaric.exe
```

## Main Entry Points

- Full user test guide: [docs/USER_TEST_GUIDE.md](docs/USER_TEST_GUIDE.md)
- Documentation index: [docs/INDEX.md](docs/INDEX.md)
- Runtime diagnosis: `/doctor`
- Command help: `/help`
- Example config: [.z9.example.toml](.z9.example.toml)

## Core Features

- Web chat and TUI workflows
- Session history, search, recommendations, and transcript view
- Slash commands such as `/goal`, `/review`, `/commit`, `/compact`, `/doctor`, and `/help`
- Agent thread orchestration, artifacts, review/apply flow, and governance status
- Goal scheduling and recovery
- Workspace file tree, content search, diff view, terminal panel, and health panels
- MCP, LSP diagnostics, memory, snippets, cost tracking, and release checklist
- Provider support for OpenAI-compatible APIs, Anthropic, Gemini, DeepSeek, Ollama, and related configured providers

## 发布前验证

推荐本地检查：

```powershell
go test -short -count=1 ./...
go test -count=1 ./...
go vet ./...
go build ./...
cd frontend
npm run lint
npm run build:embed
```

`npm run build` 只生成 `frontend/dist`，`npm run build:embed` 会额外同步 `internal/app/dist`，用于 Go `go:embed` 和最终二进制。可用时优先通过 Web Health 面板的 release checklist 做引导式检查。

性能基线可用以下命令复跑，结果用于同机纵向对比，不作为跨机器硬门禁：

```powershell
.\scripts\perf-baseline.ps1
```

性能与架构稳定性常用回归可用以下命令复跑，覆盖架构边界、核心 Go 包、前端 lint、Run Details、工作区懒加载和交互性能 smoke：

```powershell
.\scripts\regression-preflight.ps1
```

## Security Notes

- Keep real API keys, tokens, passwords, and bearer values out of repository files.
- Prefer local environment variables for provider credentials.
- Example docs should only contain placeholder values.

## Remaining Work

Current follow-up planning lives in:

- [docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md](docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md)
- [docs/OPTIMIZATION_EXECUTION_PLAN.md](docs/OPTIMIZATION_EXECUTION_PLAN.md)
- [DEV_PROGRESS.md](DEV_PROGRESS.md)
