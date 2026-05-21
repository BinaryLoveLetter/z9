# Alaric

Alaric is a local-project AI coding assistant with Web and TUI entry points. It includes chat sessions, slash commands, Agent workflows, Goal scheduling, search, memory, MCP integration, and multi-provider model support.

## Quick Start

Build and verify:

```powershell
go test -count=1 ./...
go build -o alaric.exe ./cmd/alaric
cd frontend
npm ci
npm run build
```

Configure provider credentials with local environment variables. Do not commit real secrets.

```powershell
$env:OPENAI_API_KEY="your-local-key"
$env:ANTHROPIC_API_KEY="your-local-key"
```

Start the Web UI:

```powershell
.\alaric.exe --web
```

Default URL:

```text
http://127.0.0.1:9876
```

Start the TUI:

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

## Verification Before Release

Recommended local checks:

```powershell
go test -short -count=1 ./...
go test -count=1 ./...
go vet ./...
go build ./...
cd frontend
npm run lint
npm run build
```

Use the Web Health panel release checklist for a guided run when available.

## Security Notes

- Keep real API keys, tokens, passwords, and bearer values out of repository files.
- Prefer local environment variables for provider credentials.
- Example docs should only contain placeholder values.

## Remaining Work

Current follow-up planning lives in:

- [docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md](docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md)
- [docs/OPTIMIZATION_EXECUTION_PLAN.md](docs/OPTIMIZATION_EXECUTION_PLAN.md)
- [DEV_PROGRESS.md](DEV_PROGRESS.md)
