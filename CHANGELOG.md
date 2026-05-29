# Changelog

All notable changes to Alaric will be documented in this file.

## [Unreleased]

### Added
- Real task end-to-end acceptance (B1-B5): lifecycle tests, understandability tests, failure recovery tests, acceptance checklist, provider E2E guide
- Task lifecycle browser smoke scenario (`smoke:task-lifecycle`)
- Report understandability browser smoke scenario (`smoke:report-understandability`)
- Retry policy display in Run Details (decision, cause, source, next action)
- Execution plan review with plan_review, evidence_gate, retry_policy in final report
- High-risk cause detection (runner_mode_changed, plan_quality_incomplete) blocking auto-retry
- `validation_not_run` auto-retry via retry policy
- Regression preflight script (`scripts/regression-preflight.ps1`)
- Architecture boundary stability tests
- Interaction performance smoke test
- Workspace lazy loading
- Cloud runner handshake health and request envelope
- Release health matrix
- MIT LICENSE
- CONTRIBUTING.md

### Fixed
- Chat stream showing raw `not_run` instead of localized `未验证` for validation status
- Workspace conflict reload content preservation
- Session selection persistence after refresh
- Chat state recovery after stream failures
- Web permission prompt surfacing

### Changed
- Run Details card refactored into smaller components (types, helpers, delivery summary, validation summary, evidence tabs, followup lists)
- Final report now includes plan_review, evidence_gate, and retry_policy sections
- Validation evidence artifact includes recommended/executed/skipped items

## [0.3.0] - 2026-05-15

### Added
- Web UI with React 19, Monaco Editor, xterm.js terminal
- TUI mode with Bubble Tea framework
- 13 LLM provider support (Anthropic, OpenAI, Gemini, DeepSeek, Ollama, Groq, XAI, OpenRouter, Bedrock, Azure, VertexAI, MiniMax, Copilot)
- MCP client and server (stdio transport)
- LSP diagnostics integration
- Plugin system (Go native .so)
- Goal scheduling and recovery
- Agent thread orchestration with governance
- Desktop automation (Windows)
- Sandbox with platform-specific isolation
- Session history, search, and full-text search (FTS5 with CJK support)
- Slash commands (/goal, /review, /commit, /compact, /doctor, /help)
- Internationalization (zh/en) for frontend
- Cost tracking dashboard
- VS Code extension (chat, fix, explain, diff accept/reject)
- Achievement system
- Credential vault
- Automation trigger system
- Health monitoring panel
- Release checklist with 16 validation items
- CI pipeline with Go tests, frontend build/lint, secret scanning
