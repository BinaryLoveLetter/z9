# 更新日志

本文件记录 Alaric 的所有重要变更。

## [1.1.0] - 2026-06-01

### 新增
- 智能代码编辑工具：`code_complete`、`code_generate`、`refactor`。
- 自动 Git 工作流工具：`git_auto_commit`、`git_analyze_change`、`git_smart_push`、`git_smart_pull`、`git_conflict_resolver`。
- 测试优化工具：`test_coverage`、`test_smart_generate`、`test_run`、`test_report`、`test_quality`。
- 安全与依赖工具：`secret_scan`、`sql_injection`、`xss_detection`、`path_traversal`、`command_injection`、`dependency_vuln`、`security_report`、`security_fix`。
- 错误处理、工作流模板、工具推荐、批量文件操作、格式化、语法高亮、结果过滤、导出和工具组合能力。

### 工程改进
- 重构批量操作、测试优化、代码生成和工作流工具实现，移除旧 `workflow_tools.go` 聚合文件。
- 新增默认工具注册覆盖测试，防止 v1.0 后扩展工具实现后未注册到 `BuiltinTools`。

### 修复
- 清理前端实际组件中的 hook/lint warning：文件拖拽附件处理、消息列表可见数量重置、权限模式翻译 key 类型和 Digest 自动生成回调。
- 前端 lint 清零：忽略生成的 coverage 目录，收窄成就翻译 key 类型，并仅在测试文件中放宽 fixture/cast 的 `any` 规则。

## [1.0.0] - 2026-05-31

### 工程改进
- Monaco Editor 代码分割（主包 419KB → 418KB，Monaco 单独 4MB）
- Release 二进制精简（58MB → 46MB，-ldflags="-s -w"）

## [0.9.1] - 2026-05-31

### 测试改进
- **覆盖率提升**:
  - tools: 54.6% → 58.4%
  - provider: 50.7% → 51.9%
  - git: 7.4% → 9.3%

- **新增测试**:
  - PatchTool 执行/路径逃逸/文件不存在
  - getFloat/int 多类型测试（float64/int/int64/string/缺失）
  - truncateStr/GetToolDescription 测试
  - classifyGHPRViewError/firstStringField 测试
  - mustParseJSON/handleError 测试
  - ReadTool/WriteTool/EditTool 完整测试
  - FormatCodeTool/LintCheckTool/detectLanguage 测试
  - TodoTool.updateTask 测试
  - detectProjectLanguage 测试

### 工程改进
- 添加 CLAUDE.md 项目指令文件
- CI 新增 integration-test job（Chromium 浏览器集成测试）

## [0.9.0] - 2026-05-31

### Added
- **Tool System Enhancement**:
  - 16 new tools: think, todo, web_search, web_fetch, search_replace, create_directory, delete_file, copy_file, move_file, explain, summarize, test_generate, diff_compare, format_code, lint_check, dependency_analyze
  - Total tools: 16 → 32
  - Detailed tool descriptions (200+ words each)

- **Competitive Optimization**:
  - User-friendly error messages with actionable suggestions
  - Differentiated tool result renderers (bash, file, search, diff, git)
  - Pre-turn context check with proactive compaction
  - Backpressure control for streaming delta updates
  - Model thinking/reasoning display (ThinkingBlock)
  - HTTP gzip compression middleware

- **Quality & Security**:
  - Transaction protection for ClearMessages and SaveMessage
  - Structured error codes (8 error types)
  - Pre-turn context overflow prevention
  - Concurrent safety improvements (atomic writeCount, mutex protection)

- **Testing**:
  - 30 new tests for tools, harness, and provider packages
  - Test coverage: tools 34% → 47%, harness 55% → 59%, provider 45% → 48%

### Changed
- Simplified message handling: LLM now judges chat vs task (no hardcoded keywords)
- Error messages now include user-friendly descriptions and suggestions
- Tool results now rendered with specialized formatters per tool type
- Streaming updates use backpressure control (50ms batching)
- API response format unified with {ok, data} envelope

### Fixed
- React Hooks violation in MessageContextMenu
- EventSource memory leak in ParallelTaskPanel
- Garbled error message in OpenAI provider
- Hardcoded Chinese in achievement store and other components
- Transaction protection for database operations

## [0.8.0] - 2026-05-30

### Added
- Git panel: status, branches, log, commit, push, pull, PR creation
- CI status panel: view GitHub Actions checks with pass/fail indicators
- Review comments panel: view PR review comments with author and file info
- PR automation panel: toggle for automatic PR creation after task completion
- Backend API: GET /git/status, /git/branches, /git/log; POST /git/push, /git/pull
- Git operations: GetStatus, ListBranches, GetRecentLog, SwitchBranch, DeleteBranch, Pull
- 5 new git operations tests (GetStatus, GetStatusDirty, ListBranches, SwitchBranch, DeleteBranch, GetRecentLog)
- i18n: Chinese and English translations for all git/CI/review/automation UI

### Changed
- Enhanced /api/git/branch to support create/switch/delete actions
- Inspector: added Git, CI, Reviews, PR Automation tabs

## [0.7.0] - 2026-05-30

### Added
- MCP StreamableHTTP transport: connect to remote MCP servers via HTTP+SSE
- Config: `url` and `headers` fields on mcp_servers for HTTP transport
- MCPClient interface unifying stdio and HTTP clients
- 8 StreamableHTTP tests (connect, error, callTool, SSE, session ID, custom headers, close, manager integration)
- Harness coverage improvement: summarizeToolCall/Result, parseGoTestOutput, memory context providers (49.9% → 57%)

### Changed
- MCP gap closed: supports MCP Client/Server via both stdio and HTTP transports

## [0.6.2] - 2026-05-30

### Added
- Frontend test round 7: i18n translation function (7 tests), total 285 tests across 17 suites
- Harness accessor and permission runtime tests, coverage 49.9% → 51.3%
- Competitive comparison doc updated: memory system, MCP gap clarification

### Fixed
- Tests updated for new default settings (memory_enabled and local_runner_enabled now true)
- Missing type fields in test fixtures (isDir, branch, RunArtifact required fields)

## [0.6.1] - 2026-05-30

### Added
- Frontend test round 6: trace (6), workspaceStore (14), agents helpers (12), healthUtils (18), SSE (14)
- Total frontend tests: 278 across 16 suites
- Improved memory extraction: 12 new English keywords, relaxed line length limits

### Fixed
- Updated comparison doc to reflect current memory system capabilities (file-level memory already exists)

## [0.6.0] - 2026-05-30

### Added
- Frontend test round 4: LeftTree groupSessionsByDate (9 tests), total 184 tests across 10 suites
- Complete streamEvents i18n: all hardcoded Chinese replaced with translation keys (40+ keys in zh.json and en.json)
- Zero Chinese character leakage in streamEvents.ts (verified by automated scan)

### Fixed
- Localized last hardcoded permission status string in streamEvents

### Changed
- streamEvents format functions now fully i18n-aware: formatFinalReport, formatExecutionSummary, formatExecutionPlan, formatExecutionLoop, formatValidationStart, formatValidationSummary, formatPermissionMessage, execution_retry, all action labels

## [0.5.1] - 2026-05-30

### Added
- Task duration panel in Run Details: horizontal bar chart showing each timeline step's duration, percentage, and color-coded progress bar
- Duration helpers: computeDurationSteps, formatDuration (ms/s/m)
- Frontend test round 3: runDetailsHelpers (44 tests), storage utils (17 tests), duration panel (12 tests)
- Total frontend tests: 175 across 9 suites

### Fixed
- Removed unused remainingText import in runDetailsHelpers test

## [0.5.0] - 2026-05-30

### Added
- Session-level model binding: each session stores its own model_id, persisted in DB
- Model selector dropdown in header (DeepSeek V4 Flash/Pro/V3, Claude Sonnet/Opus, GPT-4o)
- Model tag displayed in sidebar session list
- POST /api/session/model API endpoint for updating session model
- Undo send: toast with 撤回 button appears for 5 seconds after sending
- Input history: ↑/↓ arrow keys browse previously sent messages (max 50, deduped)
- Code block line numbers for blocks with 3+ lines
- Message search: search icon toggles filter in message list (case-insensitive)
- Frontend unit tests: 102 tests across 7 suites (shortcuts, runDetailsData, streamEvents, chatStore, sessionStore, session types, settingsStore)
- Vitest framework with test/test:watch scripts

### Fixed
- Removed unused normalizeKey import in shortcuts test

### Changed
- CreateSession API signature adds model_id parameter (backward compatible with empty string)
- Sessions API now returns model_id field
- settingsStore tightened: no-empty and no-unused-vars back to error

## [0.4.0] - 2026-05-30

### Added
- Real task end-to-end acceptance (B1-B5): lifecycle tests, understandability tests, failure recovery tests, acceptance checklist, provider E2E guide
- Task lifecycle browser smoke scenario (`smoke:task-lifecycle`)
- Report understandability browser smoke scenario (`smoke:report-understandability`)
- Retry policy display in Run Details (decision, cause, source, next action)
- Execution plan review with plan_review, evidence_gate, retry_policy in final report
- High-risk cause detection (runner_mode_changed, plan_quality_incomplete) blocking auto-retry
- `validation_not_run` auto-retry via retry policy
- Regression preflight script (`scripts/regression-preflight.ps1` and `.sh`)
- Architecture boundary stability tests
- Interaction performance smoke test
- Workspace lazy loading
- Cloud runner handshake health and request envelope
- Release health matrix
- MIT LICENSE, CONTRIBUTING.md, CHANGELOG.md
- CI multi-platform matrix (ubuntu + windows), coverage reporting, smoke tests
- Harness-level performance benchmarks (single turn 21.6μs, 100 messages 166μs)
- Drag-and-drop files to input area (images as attachments, text files as snippets)
- Scroll-to-top to load more messages (IntersectionObserver)
- Session grouping by date in sidebar (today/yesterday/this week/older)
- VS Code extension README and icon
- Cross-platform regression-preflight script (bash)

### Fixed
- Chat stream showing raw `not_run` instead of localized `未验证` for validation status
- Input textarea re-focus after sending message
- ErrorBoundary now wraps entire app (Header, StatusBar, overlays included)
- Workspace conflict reload content preservation
- Session selection persistence after refresh
- Chat state recovery after stream failures
- Web permission prompt surfacing

### Changed
- Memory enabled by default (AI injects project memory into system prompt)
- Local runner enabled by default (standardized runner abstraction with artifact collection)
- Lint rules tightened: `no-empty` and `no-unused-vars` back to error
- Run Details card refactored into smaller components
- Final report includes plan_review, evidence_gate, and retry_policy sections
- Validation evidence artifact includes recommended/executed/skipped items
- Removed dead feature toggles (review, warRoom, workshop, releaseNotes)
- README enhanced with architecture diagram, feature matrix, CI badge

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
