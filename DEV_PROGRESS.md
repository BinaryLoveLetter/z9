# Alaric - 开发进度

> 历史记录已按月归档。2026-06 的较早记录见 `docs/archive/progress-2026-06.md`；2026-05 记录见 `docs/archive/progress-2026-05.md`。本文件只保留最近活跃记录，避免 Agent 默认上下文过重。

### 2026-06-23 - 性能补强四项收口

#### Completed
- 补启用 worktree 的 Orchestrator 端到端 benchmark：
  - 新增 `BenchmarkOrchestratorSpawnSyncWithWorktree`，覆盖 10/100/1000 文件仓库维度。
  - 新增 `BenchmarkOrchestratorSpawnParallelWithWorktree`，覆盖 2/4 个并发 agent、100 文件仓库维度。
  - benchmark 走真实临时 git repo + `worktree.Manager`，覆盖 create、agent run、diff stat/files 和 cleanup。
- 优化 `/api/status` 冷聚合默认路径：
  - 默认 status 改用 quick git summary，只返回 branch、changed files 和计数。
  - diff 行详情与 last commit 迁到 `include_git_diff=1` 详情路径。
  - status 响应缓存与 git summary 缓存均区分是否包含 diff，避免 quick/full 互相污染。
- 补 workspace 10000 文件级 benchmark：
  - 新增 `BenchmarkHandleWorkspaceTreeHugeDirectory` / `Cached`。
  - 新增 `BenchmarkHandleWorkspaceSearchHugeWorkspace` / `Cached`。
- 复跑前端三轮 detail interaction smoke，并把本轮关键数据写入性能基线文档。

#### Verification
- `go test -count=1 ./internal/app ./internal/agent` - PASS。
- `go test -run '^$' -bench 'BenchmarkOrchestrator(SpawnSyncWithWorktree|SpawnParallelWithWorktree)' -benchtime=1x -benchmem ./internal/agent` - PASS。关键数据：sync worktree files=10/100/1000 约 2.22s/3.41s/5.94s；parallel tasks=2/4 files=100 约 3.73s/3.82s。
- `go test -run '^$' -bench 'BenchmarkHandleStatus($|WithGitDiff|Breakdown)' -benchtime=1x -benchmem ./internal/app` - PASS。默认 status 约 0.37s/op，显式 diff 约 1.23s/op；`gitSummaryQuick` 约 0.34s/op，`gitSummaryWithDiff` 约 0.91s/op。
- `go test -run '^$' -bench 'BenchmarkHandleWorkspace(TreeHuge|SearchHuge)' -benchtime=1x -benchmem ./internal/app` - PASS。10000 文件 tree/search 冷路径约 36.5ms/53.1ms，缓存命中约 45us/33us。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1 -BenchTime 1x -Count 1` - PASS，生成 `.alaric/perf/latest.json`，共 78 条 benchmark 记录。总跑关键数据：默认 status 约 305ms，status with diff 约 659ms，Orchestrator worktree files=1000 约 10.35s，workspace 10000 tree/search 约 52.5ms/88.9ms。
- `cd frontend; ALARIC_SMOKE_REPEAT=3; ALARIC_SMOKE_DETAIL=1; npm run smoke:interaction-performance` - PASS。median：桌面 open-workspace-panel 174ms、workspace.wait-readme 39ms、open-run-details 269ms；窄屏 open-workspace-panel 1019ms、workspace.wait-readme 820ms、open-run-details 258ms。

#### Secret handling
- 本轮只处理本地 benchmark、status API 性能、workspace 大目录测量、前端 smoke 和中文文档；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-23 - Worktree benchmark 与本地性能工程补强

#### Completed
- 补完整 worktree benchmark：
  - `BenchmarkWorktreeCreateRemove`、`BenchmarkWorktreeCreate`、`BenchmarkWorktreeRemove`、`BenchmarkWorktreeCreateParallel` 均覆盖 10/100/1000 文件仓库维度。
  - create/remove 拆开计时；create benchmark 的 remove 清理停表执行，remove benchmark 的 create 准备停表执行。
  - 并发 create 使用 `b.RunParallel`，remove 在停表后统一清理，用于观察 git worktree 锁争用而不混入清理成本。
- 补强 status 冷聚合 benchmark fixture：`BenchmarkHandleStatusBreakdown` 现在使用真实临时 git repo 和小型 DB 样本，能覆盖 git summary、memory/recovery 等 DB 路径。
- 优化 `webGitSummaryForContext`：
  - 用 `git status --porcelain=v1 -b` 合并 branch/status 查询，减少 git 子进程。
  - 按变更类型决定是否运行 unstaged diff / staged diff，避免无 staged 变更时仍跑 cached diff。
- 新增克制版 `.gitattributes`，固定常见源码、文档、配置和 PowerShell 脚本换行；本轮未运行 `git add --renormalize .`，避免批量改写既有文件。
- 新增 `scripts/check-go-race-env.ps1`，检查 Windows 本机 `go test -race` 所需的 `CGO_ENABLED=1` 和 C 编译器；环境缺失时清晰 skip 并返回 0，环境 ready 后可用 `-Run` 执行默认 race 包集合。
- `scripts/perf-baseline.ps1` 保留原始 `go test -bench` 控制台输出，同时解析 benchmark 行并写入本地忽略文件 `.alaric/perf/latest.json`；本轮生成 67 条 benchmark 记录，`exit_code=0`。
- 更新中文维护文档和性能计划：记录 perf JSON、本地 race 环境检查、换行策略边界和 worktree pooling 判断数据入口。

#### Verification
- `go test -run '^TestHandleStatus$' -count=1 ./internal/app` - PASS。
- `go test -run '^$' -bench 'BenchmarkHandleStatusBreakdown' -benchtime=10x -benchmem ./internal/app` - PASS。真实 git/DB fixture 下，`gitSummary` 优化后约 0.99s/op、436KB/op、3967 allocs/op；其他项最高为 recovery 约 106us/op、loadMemories 约 45us/op。
- `go test -run '^$' -bench 'BenchmarkWorktree' -benchtime=1x -benchmem ./internal/worktree` - PASS。关键数据：create/remove files=10/100/1000 约 0.53s/0.70s/1.68s；create 约 0.37s/0.38s/1.05s；remove 约 0.22s/0.23s/0.56s；parallel create 约 0.43s/0.41s/1.27s。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1` - PASS，当前本机输出 `race-env:skipped CGO_ENABLED=0...`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\perf-baseline.ps1 -BenchTime 1x -Count 1` - PASS，生成 `.alaric/perf/latest.json`，该路径被 `.gitignore` 的 `.alaric/` 规则忽略。
- `git diff --check` - PASS；仅有 `.gitattributes` 生效后的 LF/CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - PASS，无 block；提交前 dirty worktree 和 ignored `alaric.exe` 只给 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `go test -count=1 ./internal/app ./internal/worktree` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS，未推送远端。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Apply` - PASS，清理 ignored 的 `alaric.exe` 构建产物。

#### Secret handling
- 本轮只处理 benchmark、status 聚合性能、换行策略、race 环境检测、perf 本地结构化输出和中文文档；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - 用户 abort 硬取消补强

#### Completed
- 为 Orchestrator 增加运行中 Agent 注册表，按 registry state id、runtime `thread_id` 和 DB `agent_threads.id` 记录同一个运行句柄。
- 新增 `AbortThread`，用户 abort 时会同时触发 `Harness.Abort()` 和运行 context cancel，不再只把 DB 状态改成 aborted。
- `SpawnContext` 与 `SpawnSyncContext` 在用户 abort 后保持最终状态为 `aborted`，错误信息固定为 `user aborted`，避免被 timeout/stopped 终态覆盖。
- Web `POST /api/agent/abort` 接入 Orchestrator 硬取消，并在响应中返回 `runtime_canceled`，保留既有 governance abort event 写入。
- 补充回归测试：覆盖按 DB thread id 取消运行中的 Agent，以及 Web abort 能取消真实 runtime context。
- 回写 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md`，标记用户 abort 硬取消已完成，后续继续关注 worktree 文件数/并发 benchmark 与 Registry 热点。

#### Verification
- `go test -count=1 ./internal/agent` - PASS。
- `go test -count=1 ./internal/app` - PASS。
- `go test -count=1 ./internal/agent ./internal/app` - PASS。
- `git diff --check` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理 Orchestrator 运行取消注册、Web abort 接入、回归测试和中文进度文档；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Orchestrator 取消传播补强

#### Completed
- 新增并接入 Orchestrator context-aware 编排入口：
  - `SpawnParallelContext` 传递父级 context 到每个 `SpawnContext`，取消后不再继续 fan-out。
  - `RunSequentialContext` 传递父级 context 到 coordinator、worker、reviewer 三阶段，取消后停止后续阶段。
  - 旧 `Spawn`、`SpawnSync`、`SpawnParallel`、`RunSequential` 保持兼容，但内部改用 `context.Background()`，不再使用 `context.TODO()`。
- Web `POST /api/agent/run` 已对齐新入口：
  - coordinator 串行链路继续使用独立后台 timeout context，不依赖 HTTP 请求生命周期。
  - 并行 fan-out 显式调用 `SpawnParallelContext`，保留后台 Agent 不随 HTTP handler 返回而取消的既有语义。
- 补充取消传播回归测试：已取消 context 下，`SpawnContext` 不注册 Agent，`SpawnParallelContext` 不启动 fan-out，`RunSequentialContext` 不启动 coordinator/worker/reviewer 阶段。
- 回写 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md`，标记方向四步骤 4.5 已完成，后续仍保留 worktree 文件数/并发维度补强。

#### Verification
- `go test -count=1 ./internal/agent` - PASS。
- `go test -count=1 ./internal/app` - PASS。
- `go test -count=1 -race ./internal/agent ./internal/app` - BLOCKED；当前 `CGO_ENABLED=0`，临时启用 `CGO_ENABLED=1` 后本机 PATH 缺少 `gcc`，Go race detector 无法构建 `runtime/cgo`。
- `git diff --check` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理 Orchestrator context 传播、Web 调用对齐、回归测试和中文进度文档；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - 多 Agent 编排 benchmark 补齐

#### Completed
- 清理 `git status` 换行误报：12 个前端文件的 `HEAD` 与清理后的 worktree blob hash 完全一致，`git add -u -- <files>` 仅刷新索引元数据，未产生 staged diff；之后工作区恢复干净。
- 运行提交后的日常快速巡检：`scripts/personal-quick-check.ps1` 完整通过，包含 Doctor、agent regression、pre-commit-local、快速 Go 包测试、Web local runner smoke、frontend lint、Windows binary build 与 Web startup precheck。
- 补齐方向四多 Agent 编排 benchmark：
  - `BenchmarkOrchestratorSpawnParallel` 增加 16 任务维度，覆盖 2/4/8/16。
  - SpawnParallel benchmark 改为不绑定 DB，避免 SQLite 并发写锁把纯 fan-out 成本淹没；显式放开 benchmark 专用治理上限。
  - 新增并发安全的 `benchLLMProvider`，避免未来用 `-race` 跑 benchmark 时被测试 mock 自身计数器污染。
  - 新增 `BenchmarkOrchestratorRunSequential`，覆盖 coordinator → workers → reviewer 串行编排、任务拆解、DB 写入 `agent_threads/session_events` 与结果聚合。
  - 现有 `BenchmarkWorktreeCreateRemove` 复跑通过，确认真实 git worktree create/remove 单次约 1.05s，是后续 worktree pooling 的主要候选点。
- 更新性能基线和下一轮性能计划，记录本轮 benchmark 数据和方向四当前状态；`context.TODO()` 修复仍保留为后续独立重构，不和 benchmark 小闭环混做。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS。
- `go test -count=1 ./internal/agent` - PASS。
- `go test -run '^$' -bench 'BenchmarkOrchestrator(SpawnParallel|RunSequential)|BenchmarkRegistry' -benchmem ./internal/agent` - PASS。关键数据：SpawnParallel tasks=2/4/8/16 分别约 1.44ms、1.51ms、1.51ms、1.59ms；RunSequential 约 23.3ms/op；Registry AttemptEntry parallel 约 124ns/op；Unregister agents=10/50/100 分别约 2.27us、7.61us、14.85us。
- `go test -run '^$' -bench BenchmarkWorktree -benchmem ./internal/worktree` - PASS。`BenchmarkWorktreeCreateRemove` 约 1.05s/op、213KB/op、2570 allocs/op。

#### Secret handling
- 本轮只处理本地索引刷新、benchmark 测试代码、性能记录和中文进度文档；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - 当前工作区托管收口与门禁复核

#### Completed
- 建立本轮 Codex 目标：将当前 Alaric 工作区改动收口到可提交前状态，确认验证结果、修复门禁暴露的最小问题、更新中文进度记录并形成拆分提交方案；不推送远端，不提交或记录任何真实密钥。
- 修复后端并行任务测试暴露的旧实现偏差：
  - `POST /api/agent/run-parallel` 先解析并归一化 tasks，再判断空任务，避免运行时依赖缺失时把输入错误误报成 503。
  - `GET /api/agent/parallel/status` 改用 `ListAgentThreadsByRunID` 精准查询 run 关联线程，返回稳定 `threads: []`，并复用聚合状态逻辑覆盖 `failed/not_found`。
  - `GET /api/agent/parallel/stream` 在切换 SSE 前裁剪校验 `run_id`，空白参数返回 JSON 400；请求已取消时不写事件；分析进度只发到 90，100 只由完成事件发出。
- 修复运行事件持久化缺口：`recordRunSessionEvent` 支持 `error` 事件；字符串 data 转成 `{message: ...}`，并从顶层 `session_id/run_id` 回填，避免错误事件被跳过。
- 修复前端构建暴露的类型和文案遗漏：
  - `RunRecoveryPlanData` 补充 `rollback_files`。
  - 中英文 i18n 补充 `changes.transactionTimeline`。
  - `run-details` smoke 中 Run Evidence 切换控件已是 `role="tab"`，脚本断言从 button 对齐为 tab。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `git diff --check` - PASS。
- `go test -count=1 ./internal/app -run "TestHandleAgentRunParallelRejectsBlankTasks|TestAggregateParallelThreadStatus|TestHandleAgentParallelStatus|TestHandleAgentParallelStream|TestRecordRunSessionEventHandlesErrorEvents|TestRecordRunSessionEventNilSafety"` - PASS。
- `go test -count=1 ./internal/agent ./internal/app ./internal/db ./internal/git ./internal/harness ./internal/patch ./internal/types ./internal/worktree` - PASS。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npm test -- src/components/agent/ParallelTaskPanel.test.ts src/components/chat/composer/streamEvents.test.ts src/components/inspector/runDetailsHelpers.test.ts src/components/inspector/TransactionTimeline.test.ts src/services/sse.test.ts src/store/sessionStore.test.ts` - PASS，6 个测试文件 192 个测试通过。
- `cd frontend && npm run build:embed` - PASS。
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS，3 个测试文件 148 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `cd frontend && npm run smoke:run-details` - PASS。
- `cd frontend && npm run smoke:daily-workflow` - PASS。
- `cd frontend && npm run smoke:workspace-lazy-tree` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。

#### Suggested split
- 后端并行任务、事务、Git rollback、workspace/status 相关改动独立提交。
- 前端 Run Details、Changes、TransactionTimeline、workspace 和 stream registry 相关改动独立提交。
- VS Code 扩展 API client、Chat panel、diff handler、inline completion 与测试独立提交。
- 性能基线、API 文档、进度记录和下一轮计划独立提交。

#### Secret handling
- 本轮只处理本地托管收口、验证失败修复、类型补齐、smoke 断言对齐和中文进度记录；未读取、记录、提交或推送真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - VS Code 扩展 inline completion 补全质量深化

#### Completed
- `vscode-extension/src/inlineCompletion.ts` 新增 `deduplicatePrefix(completion, prefix)` 纯函数，去除 LLM 返回的重复前缀代码。LLM 有时忽略 "do not repeat code before [CURSOR]" 指令，返回的补全开头与光标前已输入的内容重复。安全策略：prefixContent 末尾必须是分隔符（非字母数字下划线），避免误匹配变量名（如 prefix="x" 不应去重 completion="xyz"）。completion 第一行完全等于 prefixContent 时去掉整行避免空行。
- `vscode-extension/src/inlineCompletion.ts` 新增 `cacheKey(prefix, suffix)` 和 `isCacheValid(entry, now, ttl)` 纯函数，支持补全结果缓存。`cacheKey` 使用 `\u0000` 分隔符避免拼接歧义，限制各部分最多 200 字符避免内存浪费。`isCacheValid` 检查缓存条目是否在 TTL 内。
- `InlineCompletionProvider` 类新增 `_cache` Map（最多 20 条）、`_cacheTtl`（5 分钟），在 `provideInlineCompletionItems` 中检查缓存命中直接返回，获取结果后写入缓存，LRU 淘汰（Map 保持插入顺序，删除最旧条目）。
- `vscode-extension/src/inlineCompletion.ts` 新增 `findContextStartLine(lines, cursorLine, maxLines)` 和 `findContextEndLine(lines, cursorLine, maxLines)` 纯函数，基于空行边界智能截取上下文窗口。空行通常表示函数/代码块之间的分隔，从空行的下一行开始截取能提供更完整的上下文，避免截断在函数中间。前缀最多 50 行，后缀最多 30 行。
- `provideInlineCompletionItems` 集成所有新功能：上下文窗口从固定 30 行前缀 + 15 行后缀改为智能截取；在获取补全后调用 `deduplicatePrefix` 去重；缓存检查和写入。
- `vscode-extension/src/inlineCompletion.test.ts` 新增 46 个单元测试：`deduplicatePrefix` 17 个（空补全、安全检查、各种分隔符去重、保留缩进、完全重复去整行、多行去重、跨行 prefix）、`cacheKey` 7 个（相同/不同输入、分隔符作用、长度截断、空字符串）、`isCacheValid` 6 个（未过期、已过期、边界、刚写入、时间戳 0）、`findContextStartLine` 8 个（无空行、有空行、文件开头、maxLines 边界、多空行、空白行、紧邻空行）、`findContextEndLine` 8 个（同上对称场景）。

#### Verification
- `cd vscode-extension && npm run compile` - PASS
- `cd vscode-extension && npm test` - PASS，148 个测试通过（3 个测试文件，从 102 提升 46 个）

#### Secret handling
- 本轮只处理 inline completion 补全质量深化（去重、缓存、智能截取）与单元测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - VS Code 扩展 inline completion 触发字符优化

#### Completed
- `vscode-extension/src/inlineCompletion.ts` 新增 `shouldSkipCompletion(prefix)` 纯函数，在以下场景跳过补全避免无效 API 调用：
  - 空行（只含空白）— 显式检查，比 3 字符检查更清晰
  - 语句/块结束符号后（`;` `}`）— 语句或块已结束，不需要补全
  - 注释行（`//` 或 `#` 开头）— 注释内容不需要代码补全
- 不跳过的场景：`)` 后（可能链式调用）、`]` 后（可能索引访问）、`.` 后（链式访问）、行尾注释（整行不以 `//` 或 `#` 开头）
- `provideInlineCompletionItems` 在 3 字符检查后调用 `shouldSkipCompletion(prefix)`，命中则直接返回空数组
- `vscode-extension/src/inlineCompletion.test.ts` 新增 `shouldSkipCompletion` 测试套件，覆盖 10 个场景：空行、分号后、右大括号后、注释行（// 和 #）、正常代码、右括号后、右方括号后、点号后、行尾注释
- 修复测试期望错误：`'const x = 1; // 行尾注释'` 整行不以 `//` 开头且最后一个字符是中文，应返回 `false` 而非 `true`

#### Verification
- `cd vscode-extension && npm run compile` - PASS
- `cd vscode-extension && npm test` - PASS，102 个测试通过（3 个测试文件，从 92 提升）
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS

#### Secret handling
- 本轮只处理 inline completion 触发字符优化与单元测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - 并行任务运行链路稳定性收口

#### Completed
- 后端 `POST /api/agent/run-parallel` 会先归一化任务文本，过滤空白任务并继续保持最多 10 个任务的限制。
- 后端 `GET /api/agent/parallel/status` 改为按 `run_id` 精准查询关联线程，并聚合 `running/completed/failed/not_found/unknown` 状态；空白 `run_id` 返回统一 JSON 400；数据库补充 `parent_thread_id` 与 `thread_id` 查询索引；`threads` 字段固定返回数组，未匹配或状态未知时返回空数组。
- 数据库 `ListAgentThreadsByRunID` 在空白或无匹配 `run_id` 时返回非 nil 空 slice，避免后续复用时被编码成 `null`。
- 后端 `GET /api/agent/parallel/stream` 在进入 SSE 前先裁剪并校验 `run_id`，空白参数返回统一 JSON 400；客户端断开或请求取消后会尽快停止进度循环，避免继续写入无效 SSE；进度事件只发送 `0~90` 的 analyzing，`100` 只由 completed 终态事件发出。
- 前端 `ParallelTaskPanel` 拆分历史刷新和运行中状态，增加同步提交锁，避免快速双击重复提交。
- 前端新增 `parallelTaskPanelUtils`，集中处理 API envelope、状态别名、进度钳制、时间戳兜底、任务/冲突 payload 兼容和历史刷新合并。
- 前端提交并行任务后会先归一化返回的 `run_id`，拒绝空白或非字符串值，再启动 SSE 监听，避免异常响应进入不稳定运行态。
- 前端历史刷新读取 `parallel/status` 时会把返回的 `threads` 摘要归一化成任务明细，兼容 `thread_id/agent_name/agent_role/result_summary/error_message` 字段，避免刷新后只剩运行状态、缺少线程任务行。
- 历史刷新现在合并而不是替换本地运行，避免旧 `/sessions` 响应覆盖刚创建的 running run；合并时避免 `pending/running` 刷新结果回退本地更可信的运行态或终态。
- 历史刷新合并后按 `startedAt` 新到旧排序；异常时间戳稳定放到列表末尾并保留原始相对顺序，避免本地独有旧记录顶乱历史列表。
- 并行任务历史记录的开始时间改用统一格式化兜底，异常时间戳显示稳定占位，避免界面出现 `Invalid Date`。
- 并行任务明细在后端缺少 `prompt/title` 时会回退显示任务 id，避免历史列表出现空白任务行。
- 前端补齐最多 10 个并行任务的交互限制和中英文提示，和后端请求约束保持一致。
- `docs/API.md` 已同步并行任务请求体和状态查询参数说明。

#### Verification
- `npm test -- src/components/agent/ParallelTaskPanel.test.ts` - PASS，当前覆盖 44 个并行任务面板工具函数测试。
- `npm run smoke:workspace-save` - PASS。
- `npm run lint` - PASS。
- `npm run build:embed` - PASS。
- `go test -count=1 ./internal/app ./internal/db` - PASS。
- `go test ./internal/db -run "TestListAgentThreadsByRunIDUsesExactParentAndSafePrefix|TestAgentThreadRunLookupIndexesExist"` - PASS。
- `go test ./internal/app -run "TestHandleAgentParallelStatus(RejectsBlankRunID|ReturnsEmptyThreadsArray|ReturnsEmptyThreadsArrayForMissingRun|ReadsRunThreads)|TestAggregateParallelThreadStatus|TestHandleAgentParallelStream(SendsHundredOnlyOnCompletion|RejectsBlankRunID|StopsWhenRequestCanceled)"` - PASS。
- `go test ./internal/app -run "TestHandleAgentParallelStream(SendsHundredOnlyOnCompletion|RejectsBlankRunID|StopsWhenRequestCanceled)"` - PASS。
- `go test ./internal/app -run "TestHandleAgentParallelStatus(ReturnsEmptyThreadsArray|ReturnsEmptyThreadsArrayForMissingRun|ReadsRunThreads)|TestAggregateParallelThreadStatus"` - PASS。
- `go test ./internal/app -run "TestHandleAgentParallelStream(RejectsBlankRunID|StopsWhenRequestCanceled)|TestHandleAgentParallelStatusReadsRunThreads"` - PASS。
- `git diff --check` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理并行任务本地运行链路、测试、接口文档和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行完成态进度兜底

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 在 `status === 'completed'` 分支补充 `setAnalysisProgress(100)`，确保并行任务完成时进度条始终归一到 100%，避免异常数据导致完成态残留未满进度。
- `frontend/scripts/workspace-save-smoke.mjs` 补充对应断言，保证该语义存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行进度完成态兜底与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务历史状态同步

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 在 SSE 回调中同步本次运行的历史状态：
  - 完成/失败/解析异常时同步更新 `runs` 中对应 `run_id` 的 `status`。
  - 完成/失败时记录 `completedAt`。
  - 当 stream 带回任务明细时同步 `tasks` 到历史条目，减少历史卡片“未变更状态/任务列表”问题。
- `frontend/scripts/workspace-save-smoke.mjs` 新增断言，覆盖完成态/失败态历史状态更新分支存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行历史状态同步与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行进度值归一化保护

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 增加进度解析归一化：
  - 新增 `normalizeProgress`，兼容 `number|string` 进度输入；
  - 对非法/空值回退到 `0`，并将进度值钳制在 `0~100`；
  - 结合现有 SSE 解析分支，避免异常进度导致进度条 `aria-valuenow/width` 失真。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，验证归一化函数与边界钳制存在。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行进度值边界处理与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行状态语义对齐

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 补齐 `status: 'running'` 的用户可见语义：
  - 当 SSE 返回 `running` 时，统一映射到 `analysisStatus='analyzing'`，确保前端显示持续分析中的状态文案与转圈样式；
  - 同步在 `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖这条分支。
- 继续保留既有 `completed/failed/error` 和解析异常收口逻辑，避免无效状态下悬挂。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。

#### Secret handling
- 本轮只处理并行任务状态映射与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务流异常处理

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为并行 SSE 进度流补充异常解析兜底：
  - `eventSource.onmessage` 解析时使用 `try/catch` 包裹 `JSON.parse(event.data)`；
  - 解析失败时记录错误日志、关闭流连接并将状态置为 `error`，避免单条异常消息导致前端状态失真或悬挂。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，覆盖异常解析保护存在性。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理并行任务流异常处理与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行生命周期修正

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 调整并行运行 loading 生命周期为“请求 + SSE 全周期”：
  - 在成功提交 run 后不再在 `finally` 中立即清空 `loading`，而是等待 SSE 结束/失败/异常才恢复；
  - SSE 消息中收到 `completed`、`failed`、`error` 时统一关闭流并结束 loading；
  - 解析失败或无效响应（未返回 `run_id`）时显式置 `error` 并结束 loading。
- 保持 `Run All` 的防呆禁用与可访问语义不变，避免功能回退。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\personal-quick-check.ps1` - PASS。

#### Secret handling
- 本轮只处理并行任务运行生命周期状态流控；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务运行按钮防呆优化

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为并行任务“Run All”按钮补充空列表防呆：
  - 新增 `canRunParallel = taskPrompts.length > 0`，没有待运行任务时按钮置灰并禁用。
  - 同步补充 `disabled={loading || !canRunParallel}` 与 `aria-disabled={loading || !canRunParallel}`，避免误触发无效提交。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应静态断言，覆盖 `canRunParallel` 与按钮禁用语义。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理并行任务按钮状态语义与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务进度条语义补强

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为运行中进度区补充可访问性语义：
  - 运行按钮补充 `aria-label`，避免纯文本按钮在图标增强场景下的歧义；
  - 进度条容器补充 `role="progressbar"` 与 `aria-valuemin/aria-valuemax/aria-valuenow/aria-valuetext`；
  - 运行状态文本区补充 `role="status"` 与 `aria-live="polite"`，并提取统一状态文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖上述语义点，避免后续回退。

#### Verification
- `cd frontend; npm run lint` - PASS。
- `cd frontend; npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理前端可访问性语义与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 代码片段保存按钮防呆优化

#### Completed
- `frontend/src/components/inspector/SnippetsTab.tsx` 为新增片段保存动作补充前置校验：
  - 新增 `canSaveSnippet = newTitle.trim() && newCode.trim()`，避免标题/内容仅空白时保存；
  - 保存按钮在缺少必填字段时置为 `disabled`，并补充 `aria-disabled`；
  - 保存按钮统一使用 `aria-label`，并在禁用态展示更稳态样式（降低点击误操作）。
- `frontend/scripts/workspace-save-smoke.mjs` 补充静态断言，覆盖 `canSaveSnippet`、`disabled`、`aria-disabled` 与保存按钮可访问名。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理前端片段列表的可用性约束与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 记忆添加按钮防呆优化

#### Completed
- `frontend/src/components/inspector/MemoryTab.tsx` 为新增记忆保存动作补充前置校验：
  - 新增 `canAddMemory = newKey.trim() && newValue.trim()`，避免 key/value 仅空白时新增；
  - 保存按钮在缺少必填字段时置为 `disabled`，并补充 `aria-disabled`，避免误点击；
  - 同时补充 `aria-label`，并保留禁用态颜色，提升可读性与可访问性一致性。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对应断言，覆盖 `canAddMemory`、`disabled`、`aria-disabled` 与可访问名称。

#### Verification
- `npm run lint` - PASS。
- `npm run smoke:workspace-save` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` - PASS。

#### Secret handling
- 本轮只处理记忆面板新增表单的可用性约束与断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitTab 组件按钮语义补强

#### Completed
- `frontend/src/components/inspector/GitTab.tsx` 为顶部操作区、分栏标签、分支列表、PR 列表刷新的按钮补充显式 `type="button"`。
- Git 分支名称列表中的切换/删除、提交区操作按钮补充可访问语义与状态标识（例如 `aria-label`、`aria-pressed`）。
- GitTab 中 PR 弹窗补充 `role="dialog"`、`aria-modal="true"` 与标题关联 `aria-labelledby="git-pr-title"`，标题输入与正文 textarea 补充可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitTab 的 PR 弹窗语义和按钮默认类型不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitTab 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Settings 面板语义补强

#### Completed
- `frontend/src/components/settings/SettingsPanel.tsx` 为设置弹窗添加 `role="dialog"`、`aria-modal="true"` 与标题关联 `aria-labelledby`，增强弹层语义。
- 为设置页关闭/登出/完成按钮补充 `aria-label`，语言与主题切换按钮补充 `aria-pressed`，并将全部交互按钮显式加上 `type="button"`，避免按钮默认行为歧义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护设置弹窗语义与按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端设置面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 认证页可访问性补强

#### Completed
- `frontend/src/components/auth/AuthGate.tsx` 为登录凭证输入框补充 `aria-label`，登录错误时补充 `aria-invalid` 和 `aria-describedby`，并用 `role="status"` 标注错误文本，提升无障碍可读性与表单语义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护上述可访问性约束。

#### Verification
- `cd frontend; npm run smoke:workspace-save` 通过。
- `cd frontend; npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端登录页可访问性语义与 smoke 断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitTab 输入框可访问性补强

#### Completed
- `frontend/src/components/inspector/GitTab.tsx` 为快速提交和新建分支输入框补充 `aria-label`，避免纯 placeholder 场景下的无障碍可读性缺失。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，确保上述输入框可访问性语义不回退。

#### Verification
- `cd frontend; npm run smoke:workspace-save` 通过。
- `cd frontend; npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理前端 GitTab 表单语义与 smoke 断言；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - PR 自动化标签语义补强

#### Completed
- `frontend/src/components/inspector/PRAutomationTab.tsx` 为刷新与开关按钮补充 `type="button"`，并增加 `aria-label` 与 `aria-pressed`，避免按钮语义歧义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，覆盖 PR 自动化标签语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 PR 自动化标签语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent Review Modal 控件语义补强

#### Completed
- `frontend/src/components/inspector/agents/AgentReviewModal.tsx` 为审查弹层补充 `role="dialog"`、`aria-modal` 与标题关联。
- 弹层内采纳、放弃、创建 PR、关闭和文件列表按钮补充显式 `type="button"`。
- PR 标题和正文输入控件补充可访问名称，文件列表按钮补充 `aria-pressed` 表示当前选中文件。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Agent Review Modal 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Agent Review Modal 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitHub PR Write 面板控件语义补强

#### Completed
- `frontend/src/components/inspector/agents/GitHubPRWritePanel.tsx` 为面板折叠按钮补充 `aria-expanded`。
- PR 写入模式切换按钮补充 `aria-pressed`，标题、正文、评论目标和评论内容输入控件补充可访问名称。
- 预览与确认写入按钮补充 `aria-busy`，让写入预览/确认中的忙碌状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitHub PR Write 面板控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitHub PR Write 面板控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - GitHub Review Task 控件状态语义补强

#### Completed
- `frontend/src/components/inspector/agents/GitHubReviewTasks.tsx` 为 PR 评论刷新图标按钮补充 `aria-label` 与 `aria-busy`。
- PR 评论处理任务启动按钮补充 `aria-busy`，让单条任务启动中的状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 GitHub Review Task 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 GitHub Review Task 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agents 线程控件语义补强

#### Completed
- `frontend/src/components/inspector/AgentsTab.tsx` 为运行 Agent 按钮补充显式 `type="button"`。
- `frontend/src/components/inspector/agents/AgentThreadCard.tsx` 为线程展开按钮补充 `aria-expanded`，为停止图标按钮补充 `type="button"` 与可访问名称。
- Agent 变更审查按钮补充显式 `type="button"`，避免嵌套区域中的按钮行为受表单默认值影响。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 Agent 停止按钮文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Agents 线程控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Agents 控件语义、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Vision 分析控件语义补强

#### Completed
- `frontend/src/components/inspector/VisionStatus.tsx` 为图片 URL 输入框和提示词输入框补充可访问名称。
- Vision 分析图标按钮补充 `aria-label` 与 `aria-busy`，让分析动作和运行中状态可被辅助技术识别。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 Vision 输入框文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Vision 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Vision 控件语义、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Run Evidence Tabs 选中状态语义补强

#### Completed
- `frontend/src/components/inspector/RunEvidenceTabs.tsx` 为证据视图切换区补充 `role="tablist"` 和可访问名称。
- 证据视图切换按钮补充 `role="tab"` 与 `aria-selected`，让当前选中视图可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Run Evidence Tabs 语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Run Evidence Tabs 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Run Details 操作状态语义补强

#### Completed
- `frontend/src/components/inspector/RunDetailsCard.tsx` 为运行详情展开按钮补充 `aria-expanded`。
- 审计导出图标按钮补充 `aria-label` 与 `aria-busy`，让导出动作和忙碌状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Run Details 操作语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:run-details` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Run Details 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Health Overview 刷新按钮语义补强

#### Completed
- `frontend/src/components/inspector/HealthOverview.tsx` 为健康概览刷新图标按钮补充 `aria-label`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加 `HealthOverview` 静态断言，保护刷新按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Health Overview 控件语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Trigger History 操作状态语义补强

#### Completed
- `frontend/src/components/inspector/TriggerHistoryPanel.tsx` 为 trigger 预览按钮补充 `aria-busy` 与 `aria-expanded`。
- Trigger 确认启动按钮补充 `aria-busy`，让启动中状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Trigger History 操作状态语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Trigger History 控件状态语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Digest 控件语义补强

#### Completed
- `frontend/src/components/inspector/DigestTab.tsx` 为返回、导出、生成报告和报告列表按钮补充显式 `type="button"`。
- Digest 导出按钮补充 `aria-pressed`，生成报告按钮补充 `aria-busy`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Digest 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Digest 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Memory 控件语义补强

#### Completed
- `frontend/src/components/inspector/MemoryTab.tsx` 为添加、刷新、保存、分类折叠和记忆卡片操作按钮补充显式 `type="button"`。
- Memory 添加表单开关和分类折叠按钮补充 `aria-expanded`，刷新和记忆卡片图标按钮补充可访问名称。
- Memory 新增和编辑输入区补充可访问名称，并在中英文 i18n 中增加 `memory.edit`、`memory.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Memory 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Memory 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Extension Manager 控件语义补强

#### Completed
- `frontend/src/components/inspector/ExtensionManagerTab.tsx` 为刷新、筛选、Dry-run、MCP 启停和回滚按钮补充显式 `type="button"`。
- Extension Manager 刷新图标按钮补充 `aria-label`，筛选按钮补充 `aria-pressed`。
- Dry-run 和 MCP 启停按钮补充 `aria-busy`，MCP 启停按钮补充 `aria-pressed`，回滚按钮补充可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Extension Manager 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- src/components/inspector/ExtensionManagerTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Extension Manager 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Cost 进度条语义补强

#### Completed
- `frontend/src/components/inspector/CostTab.tsx` 为缓存健康和月预算视觉进度条补充 `role="progressbar"`。
- Cost 缓存健康和月预算进度条补充可访问名称、最小值、最大值和当前值。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Cost 进度条语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- src/components/inspector/CostTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Cost 进度条语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Environment 控件语义补强

#### Completed
- `frontend/src/components/inspector/EnvironmentTab.tsx` 为推断环境保存、保存并启用、profile 启用按钮补充显式 `type="button"`。
- 推断环境保存按钮补充 `aria-busy`，让保存中状态可被辅助技术识别。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Environment 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Environment 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - MCP 控件语义补强

#### Completed
- `frontend/src/components/inspector/MCPTab.tsx` 为刷新、服务器展开、启停、移除和添加按钮补充显式 `type="button"`。
- MCP 刷新图标按钮补充 `aria-label`，服务器展开按钮补充 `aria-expanded`，启停按钮补充 `aria-label` 与 `aria-pressed`。
- MCP 启停和移除按钮改用中英文 i18n 文案，替换硬编码英文显示。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 MCP 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 MCP 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Automation 控件语义补强

#### Completed
- `frontend/src/components/inspector/AutomationTab.tsx` 将自动化条目编辑入口从可点击 `div` 改为真正的 `button`，让键盘也可触发编辑。
- Automation 新建、模板、启停、删除、保存和取消按钮补充显式 `type="button"`。
- 自动化编辑入口补充 `aria-expanded`，启停按钮补充 `aria-label` 与 `aria-pressed`，删除图标按钮补充 `aria-label`。
- 自动化编辑表单输入框补充可访问名称，并在中英文 i18n 中增加 `automation.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Automation 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/inspector/AutomationTab.test.ts` 通过，1 个测试文件、3 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Automation 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Commands 控件语义补强

#### Completed
- `frontend/src/components/inspector/CommandsTab.tsx` 为类型筛选、自定义命令展开、保存和删除按钮补充显式 `type="button"`。
- Commands 搜索框和自定义命令输入框补充可访问名称，类型筛选按钮补充 `aria-pressed`，自定义命令表单开关补充 `aria-expanded`。
- 自定义命令删除图标按钮补充 `aria-label`，并在中英文 i18n 中增加 `commands.delete` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Commands 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Commands 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Chronicle 控件语义补强

#### Completed
- `frontend/src/components/inspector/ChronicleTab.tsx` 为生成故事、刷新、分类筛选和条目展开按钮补充显式 `type="button"`。
- Chronicle 刷新图标按钮补充 `aria-label`，分类筛选按钮补充 `aria-pressed`，条目展开按钮补充 `aria-expanded`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Chronicle 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Chronicle 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Snippets 控件语义补强

#### Completed
- `frontend/src/components/inspector/SnippetsTab.tsx` 为添加、保存、展开、插入、复制和删除按钮补充显式 `type="button"`。
- Snippets 表单输入框和图标按钮补充可访问名称，片段展开按钮补充 `aria-expanded`。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 `snippets.language` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Snippets 控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Snippets 控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Transcript 控件语义补强

#### Completed
- `frontend/src/components/inspector/TranscriptTab.tsx` 为最近/全部切换、复制全部和消息折叠按钮补充显式 `type="button"`。
- Transcript 复制图标按钮补充 `aria-label`，消息折叠按钮补充 `aria-expanded`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Transcript 控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Transcript 控件语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 并行任务控件语义补强

#### Completed
- `frontend/src/components/agent/ParallelTaskPanel.tsx` 为刷新、添加、移除和执行按钮补充显式 `type="button"`。
- 并行任务刷新按钮、任务输入框和移除任务图标按钮补充可访问名称。
- `frontend/src/components/agent/ConflictList.tsx` 为冲突处理按钮补充显式 `type="button"`。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 增加 `parallel.removeTask` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护并行任务控件语义和新增文案不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端并行任务控件语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 共享反馈控件按钮语义补强

#### Completed
- `frontend/src/components/common/AchievementNotification.tsx` 为成就通知关闭按钮补充显式 `type="button"`、`aria-label` 和 `title`。
- `frontend/src/components/common/Toast.tsx` 为撤回按钮补充显式 `type="button"`。
- `frontend/src/components/common/ErrorBoundary.tsx` 为重试按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护共享反馈控件按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端共享反馈控件按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Markdown 代码块控件语义补强

#### Completed
- `frontend/src/components/common/Markdown.tsx` 为代码块展开和复制按钮补充显式 `type="button"`。
- 代码块展开按钮补充 `aria-expanded`，让长代码块折叠状态对辅助技术更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 Markdown 代码块控件语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 Markdown 代码块按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Onboarding 按钮稳定语义补强

#### Completed
- `frontend/src/components/chat/OnboardingWizard.tsx` 为首次使用引导里的任务模板、跳过、下一步和开始按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护 onboarding 控件按钮语义不回退。
- `frontend/src/i18n/index.test.ts` 为动态加载 locale 的异步用例补充明确超时，降低全量并行测试下的误报。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- 首次 `npm test` 出现无关 `src/i18n/index.test.ts` 懒加载测试 5 秒超时；补充明确超时后，`npm test -- src/i18n/index.test.ts` 通过，完整 `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端 onboarding 按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 输入联想下拉语义补强

#### Completed
- `frontend/src/components/chat/composer/AutocompleteDropdown.tsx` 为输入联想下拉容器补充 `role="listbox"`。
- 文件和 slash command 联想项补充显式 `type="button"`、`role="option"` 和 `aria-selected`，让当前高亮项语义更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加对输入联想下拉的静态断言，保护 listbox、option、选中态和按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端输入联想下拉语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 消息右键菜单语义补强

#### Completed
- `frontend/src/components/chat/MessageContextMenu.tsx` 为消息右键菜单容器补充 `role="menu"`。
- 消息右键菜单动作按钮补充显式 `type="button"` 和 `role="menuitem"`，让复制、引用、重发和保存片段动作语义更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护消息右键菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端消息右键菜单语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 附件移除按钮可访问名称补强

#### Completed
- `frontend/src/components/chat/composer/ComposerInputBar.tsx` 为图片附件预览的移除按钮补充 `aria-label`，复用现有 `chat.removeImage` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护附件移除按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端附件移除按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 上下文快捷按钮可访问名称补强

#### Completed
- `frontend/src/components/chat/ContextQuickInsert.tsx` 为底部上下文快捷插入按钮补充 `aria-label`，让紧凑按钮用途更稳定。
- `frontend/src/components/chat/ContextHints.tsx` 为上下文提示按钮补充 `aria-label`，避免只依赖 title 或可见截断文本。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护上下文快捷按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/chat/ContextQuickInsert.test.ts` 通过，4 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端上下文快捷按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 任务启动器紧凑按钮语义补强

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 为任务启动器紧凑模板按钮补充显式 `type="button"`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护任务启动器按钮稳定语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- src/components/chat/TaskLauncher.test.ts` 通过，5 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端任务启动器按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 消息 hover 操作按钮语义补强

#### Completed
- `frontend/src/components/chat/MessageList.tsx` 为消息 hover 区的复制按钮补充显式 `type="button"` 和 `aria-label`。
- 用户消息的重新发送按钮补充显式 `type="button"` 和 `aria-label`，避免只依赖 title 或图标表达用途。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护消息复制/重新发送按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端消息 hover 操作按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 聊天搜索与滚动按钮语义补强

#### Completed
- `frontend/src/components/chat/MessageList.tsx` 为消息搜索输入框补充 `aria-label`，搜索开关按钮补充显式 `type="button"`、`aria-label` 和 `aria-expanded`。
- 消息搜索清空按钮补充显式 `type="button"`、`aria-label` 和 title，并新增 `message.clearSearch` 中英文文案。
- `frontend/src/components/chat/ChatView.tsx` 为回到底部浮动按钮补充显式 `type="button"` 和 `aria-label`。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护聊天搜索、清空搜索、回到底部按钮语义和翻译键不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端聊天搜索/滚动按钮语义属性、i18n 文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 思考块折叠语义补强

#### Completed
- `frontend/src/components/common/ThinkingBlock.tsx` 为助手消息思考块折叠按钮补充显式 `type="button"`。
- 思考块折叠按钮补充 `aria-expanded`，让思考内容展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护思考块折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。

#### Secret handling
- 本轮只处理前端思考块折叠按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工具结果折叠语义补强

#### Completed
- `frontend/src/components/common/ToolResultRenderer.tsx` 为 bash、文件读取、搜索、diff、Git status 和默认工具结果的折叠按钮补充显式 `type="button"`。
- 工具结果折叠按钮补充 `aria-expanded`，让每类工具结果的展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护工具结果折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test -- ToolResultRenderer` 未找到对应测试文件，未作为有效覆盖；随后改跑项目现有测试。
- 首次 `npm test` 出现无关 `src/i18n/index.test.ts` 懒加载测试 5 秒超时；单独复跑 `npm test -- src/i18n/index.test.ts` 通过，完整 `npm test` 复跑通过，29 个测试文件、362 个测试通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无需额外 tracked 变更。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理前端工具结果折叠按钮语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工具调用卡片折叠语义补强

#### Completed
- `frontend/src/components/common/ToolCard.tsx` 为工具调用卡片折叠按钮补充显式 `type="button"`。
- 工具调用卡片折叠按钮补充 `aria-expanded`，让工具结果展开/收起状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护工具调用卡片折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端工具调用卡片语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 快捷键帮助弹窗语义补强

#### Completed
- `frontend/src/components/common/KeyboardHelp.tsx` 为快捷键帮助弹窗补充 `role="dialog"`、`aria-modal` 和标题关联。
- 弹窗标题补充稳定 id，让 `aria-labelledby` 能指向真实标题文本。
- 关闭按钮补充显式 `type="button"`、`aria-label` 和 title，避免只依赖图标表达用途。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护快捷键帮助弹窗语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端快捷键帮助弹窗语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 检查器面板基础语义补强

#### Completed
- `frontend/src/components/layout/Inspector.tsx` 为检查器侧栏补充 `role="complementary"` 和可访问名称。
- 检查器 tab 容器补充 `role="tablist"`，各 tab 按钮补充 `type="button"`、`role="tab"` 和 `aria-selected`。
- 检查器折叠/关闭按钮补充显式 `type="button"`、`aria-label` 和 title，复用现有快捷键帮助文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护检查器 landmark、tab 和折叠按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端检查器面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 终端面板基础语义补强

#### Completed
- `frontend/src/components/terminal/TerminalPanel.tsx` 为终端面板补充 `role="region"` 和 `aria-label`，让底部终端区域更清楚。
- 连接状态指示点补充 `role="status"` 和连接/断开可访问名称，避免只靠颜色表达状态。
- 重连按钮补充显式 `type="button"` 和 `aria-label`，关闭按钮补充显式类型、可访问名称和 title。
- `frontend/src/i18n/zh.json` 与 `frontend/src/i18n/en.json` 补充 `terminal.close` 文案。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护终端面板语义和翻译键不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端终端面板语义属性、翻译文案、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 全局对话框语义补强

#### Completed
- `frontend/src/components/common/AppDialog.tsx` 为全局确认、输入和提示弹窗补充 `role="dialog"`、`aria-modal` 和标题关联。
- 弹窗标题补充稳定 id，让 `aria-labelledby` 能指向真实标题文本。
- prompt 输入框补充 `aria-label`，避免只依赖 placeholder。
- 关闭、取消、第三操作和确认按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护全局对话框语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端全局对话框语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 命令中心基础语义补强

#### Completed
- `frontend/src/components/common/CommandCenter.tsx` 为命令中心面板补充 `role="dialog"`、`aria-modal` 和可访问名称，让弹层用途更清楚。
- 命令搜索框补充 `aria-label`，避免只依赖 placeholder 表达用途。
- 命令结果区补充 `listbox` / `option` 语义，当前高亮项补充 `aria-selected`。
- 命令结果按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护命令中心弹层、搜索框和结果项语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端命令中心语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 顶部工具栏按钮语义补强

#### Completed
- `frontend/src/components/layout/Header.tsx` 为顶部工具栏按钮补充显式 `type="button"`，避免默认 submit 语义影响后续复用。
- 移动侧栏、命令中心、检查器、设置、主题等图标按钮补充可访问名称，减少只依赖 `title` 的情况。
- 工作台、左右面板和 Zen mode 切换按钮补充 `aria-pressed`，让当前开关状态更明确。
- 模型选择器补充 `aria-expanded`、`aria-haspopup="menu"`、菜单角色和选项 `aria-checked`，让当前模型选择状态更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护顶部工具栏按钮和模型菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端顶部工具栏语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 编辑器标签栏语义补强

#### Completed
- `frontend/src/components/editor/TabBar.tsx` 为编辑器标签容器补充 `role="tablist"` 和可访问标签，复用现有 `context.files` 文案。
- 标签激活控件补充 `type="button"`、`role="tab"`、`aria-selected` 和完整文件名 `title`，让当前标签和截断文件名更清楚。
- 关闭控件由按钮内部的可点击 `span` 调整为独立 `button`，补充可访问名称和焦点样式，避免键盘无法直接聚焦关闭入口。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护标签栏语义和关闭按钮可访问名称不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端编辑器标签栏语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 工作区文件浏览语义补强

#### Completed
- `frontend/src/components/inspector/WorkspaceTab.tsx` 为文件搜索框补充 `aria-label`，避免只依赖 placeholder 表达用途。
- `frontend/src/components/common/FileTree.tsx` 为文件树行按钮补充显式 `type="button"`，保持按钮语义稳定。
- 文件树目录行补充 `aria-expanded`，让展开/收起状态对键盘和辅助技术更清楚。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护文件搜索和目录展开语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- workspaceStore.test.ts RightContext.test.ts` 通过，2 个测试文件、22 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:workspace-lazy-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端工作区文件浏览语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 健康面板统计数字与维护按钮语义

#### Completed
- `frontend/src/components/inspector/healthCommon.tsx` 为共享 `StatCard` 数字补充 `tabular-nums`，让 LSP、Git、会话、维护等统计数字变化时宽度更稳定。
- `frontend/src/components/inspector/HealthTab.tsx` 为本地维护的清理按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护健康统计数字排版和维护按钮语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm test -- healthUtils.test.ts` 通过，18 个测试通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:run-details` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端健康面板展示/语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 变更面板图标按钮语义与数字稳定性

#### Completed
- `frontend/src/components/inspector/ChangesTab.tsx` 为刷新变更图标按钮补充 `aria-label`，复用现有 `changes.refresh` 文案。
- diff 关闭图标按钮补充 `aria-label`，复用现有 `changes.closeDiff` 文案。
- 变更摘要数字补充 `tabular-nums`，减少文件数、增删统计变化时的视觉抖动。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护变更面板图标按钮可访问名称和摘要数字排版不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `npm run smoke:run-details` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端变更面板语义属性、数字排版、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 右侧上下文 tab 与更多菜单语义

#### Completed
- `frontend/src/components/layout/RightContext.tsx` 为右侧主 tab 容器补充 `role="tablist"` 和标签，主 tab 按钮补充 `type="button"`、`role="tab"`、`aria-selected`。
- 右侧更多菜单按钮补充 `aria-expanded` 和 `aria-haspopup="menu"`，展开菜单补充 `role="menu"`，菜单项补充 `role="menuitem"`。
- 终端入口按钮补充显式 `type="button"`，避免默认按钮类型造成不稳定语义。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护右侧上下文 tab 和更多菜单语义不回退。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test -- RightContext.test.ts` 通过，3 个测试通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:daily-workflow` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端右侧上下文面板语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话树可访问语义

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 为左侧会话搜索框补充 `aria-label`，不再只依赖 placeholder 表达用途。
- 当前会话按钮补充 `aria-current="page"`，搜索结果和分组列表都能语义化标记当前会话。
- 会话日期分组折叠按钮补充 `aria-expanded`，归档筛选和左侧主导航按钮补充 `aria-pressed`。
- 左侧新建会话、分组折叠、导航按钮补充显式 `type="button"`，保持按钮语义稳定。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护左侧会话树关键可访问语义不回退。

#### Verification
- `npm test -- LeftTree.test.ts` 通过，14 个测试通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:left-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话树语义属性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话重复标题可扫描性

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 提取模型短标签和会话搜索文本 helper，避免模型标签在不同列表分支里重复拼接。
- 左侧会话搜索从仅匹配标题扩展为匹配标题和 model id，重复标题可以通过模型信息快速筛选。
- 搜索结果行同步展示模型短标签，和普通分组会话行保持一致，便于区分相同标题的历史会话。
- `frontend/src/components/layout/LeftTree.test.ts` 增加模型短标签和搜索文本覆盖。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护左侧会话搜索范围和模型短标签展示不回退。

#### Verification
- `npm test -- LeftTree.test.ts` 通过，14 个测试通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、362 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:left-tree` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话搜索/显示、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 左侧会话行操作命中区

#### Completed
- `frontend/src/components/layout/LeftTree.tsx` 将会话行归档和删除按钮的命中区从 `min-h-7/min-w-7` 提升到 `min-h-8/min-w-8`，满足不小于 32px 的设计目标。
- 归档筛选按钮补充 `type="button"`，避免表单语义默认值干扰。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护会话行操作只在 hover/focus 显示且保持 32px 命中区。

#### Verification
- `npm test -- LeftTree.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `npm run smoke:left-tree` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端左侧会话行操作按钮、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 状态栏动态数字稳定化

#### Completed
- `frontend/src/components/layout/StatusBar.tsx` 为 Turn、诊断计数和快捷键文本补充 `tabular-nums`，减少数字变化导致的视觉抖动。
- 错误和警告计数补充 title，复用现有 `health.error` / `health.warning` 翻译键。
- 终端切换按钮补充 `type="button"` 和 `aria-label`，保持图标按钮语义完整。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护状态栏动态数字排版、诊断 title 和终端按钮可访问名称。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端状态栏显示语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 底部上下文控件紧凑化

#### Completed
- `frontend/src/components/chat/ContextHints.tsx` 和 `frontend/src/components/chat/ContextQuickInsert.tsx` 将辅助行垂直 padding 从 `py-1` 收紧到 `py-0.5`，按钮高度从 `min-h-7` 收紧到 `min-h-6`。
- `frontend/src/components/chat/PermissionModeIndicator.tsx` 同步收紧垂直 padding，减少底部辅助信息占用。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护底部上下文控件的紧凑行高和按钮高度。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端底部上下文控件样式、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 输入栏聚焦态与图标按钮语义

#### Completed
- `frontend/src/components/chat/composer/ComposerInputBar.tsx` 将输入栏外框改为 class 管理边框，`focus-within` 时明确显示 accent 边界和一圈外发光。
- 附件、发送和中止图标按钮补充 `type="button"` 与 `aria-label`，中止按钮补充 title。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，保护输入栏聚焦边界和三个图标按钮的可访问名称。

#### Verification
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm test -- SessionTabs.test.ts TaskLauncher.test.ts` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `npm test` 通过，29 个测试文件、357 个测试通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端输入栏聚焦态、图标按钮语义、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Session tabs 新会话按钮可访问性

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 为横向会话条的新会话图标按钮补充 `type="button"` 和 `aria-label`。
- 新会话按钮加入统一 `ui-focus-ring`，键盘 focus 状态和其他主要按钮保持一致。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，防止图标按钮再次缺失可访问名称或 focus ring。

#### Verification
- `npm test -- SessionTabs.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端会话 tabs 图标按钮、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 移动端当前任务条入口保留

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 将 `CurrentTaskBar` 的变更和验证入口从桌面专用按钮调整为移动端图标按钮、桌面端图标加文字。
- 两个入口补充 `aria-label`，移动端隐藏文字时仍保留清晰可访问名称。
- `frontend/scripts/workspace-save-smoke.mjs` 增加静态断言，防止后续改动再次把移动端变更/验证入口隐藏。

#### Verification
- `npm test -- SessionTabs.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端当前任务条入口、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Session tabs 当前会话优先

#### Completed
- `frontend/src/components/chat/SessionTabs.tsx` 新增 `getVisibleSessionTabs`，桌面横向会话 tabs 固定优先展示当前会话，再用最近会话补齐。
- `frontend/src/components/chat/SessionTabs.test.ts` 覆盖当前会话不在最近列表、无当前会话、当前会话去重和非正 limit 边界。
- `frontend/scripts/workspace-save-smoke.mjs` 同步静态断言，防止后续改回只取最近会话导致当前会话不可见。

#### Verification
- `npm test -- SessionTabs.test.ts TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端会话 tabs 展示逻辑、测试、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态更多入口可访问性保护

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 为“更多”按钮补充 `aria-expanded` 和 `aria-controls`，并用稳定 id 关联展开区。
- `frontend/scripts/workspace-save-smoke.mjs` 增加任务启动器静态断言，防止后续重排时丢失“更多”展开状态和关联面板。
- 本轮只加强空状态入口语义和回归保护，不改变任务模板选择和打开本地项目行为。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态可访问性、smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态本地项目入口前置

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 将“打开本地项目”从更多模板展开区前置到空状态工具行，和“更多”入口并列展示。
- 更多模板展开区只保留低频任务模板，避免同一动作在空状态中重复出现。
- 本轮只调整空状态入口布局，不改变打开本地项目 API 行为。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `npm run smoke:ui` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `npm run build:embed` 通过，嵌入资源已同步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态入口、验证和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 空状态快捷入口移动端可读性优化

#### Completed
- `frontend/src/components/chat/TaskLauncher.tsx` 将空状态的三个快捷任务在窄屏下改为纵向列表，避免三列压缩导致文字截断；桌面端仍保持三列紧凑布局。
- `frontend/scripts/workspace-save-smoke.mjs` 同步当前 `TaskLauncherCompactButton` memo 边界命名，避免 smoke 继续检查旧的 `TaskLauncherCard` 标记。
- `frontend/scripts/workspace-save-smoke.mjs` 同步 `RightContext` 当前 `primaryTabs` / `secondaryTabs` memo 结构，避免维护 smoke 和真实代码漂移。

#### Verification
- `npm test -- TaskLauncher.test.ts` 通过。
- `npm run smoke:workspace-save` 通过。
- `npm run lint` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `npm run smoke:ui` 通过。
- `npm run build:embed` 通过，嵌入资源无额外 Git diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过。

#### Secret handling
- 本轮只处理前端空状态布局、前端 smoke 断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 上下文包生成器变更触发回归计划

#### Completed
- `scripts/test-impact-plan.ps1` 将 `scripts/update-agent-context-pack.ps1` 变更纳入 Agent 回归建议，避免上下文包来源边界变更时只运行生成器。
- `scripts/pre-commit-local.ps1` 将上下文包生成器纳入 Agent 边界判断，提交前计划会先生成上下文包，再运行 Agent 回归。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态模拟检查，固定上下文包生成器变更必须触发上下文包生成和 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-agent-context-pack.ps1` 通过，输出包含上下文包生成和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1` 通过，输出包含上下文包生成和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增上下文包生成器动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=140 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地影响计划、提交前计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本变更触发回归计划

#### Completed
- `scripts/test-impact-plan.ps1` 将 `scripts/clean-local-artifacts.ps1` 变更纳入 Agent 回归建议，避免清理边界变更时只运行清理预览。
- `scripts/pre-commit-local.ps1` 对清理脚本自身变更补充 `scripts/clean-local-artifacts.ps1` 预览计划，并纳入 Agent 边界判断。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态模拟检查，固定清理脚本变更必须触发清理预览和 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles scripts\clean-local-artifacts.ps1` 通过，输出包含 Agent 回归和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\clean-local-artifacts.ps1` 通过，输出包含清理预览和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增清理脚本动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=137 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、影响计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 对齐 gitignore Agent 回归计划

#### Completed
- `scripts/pre-commit-local.ps1` 将 `.gitignore` 变更纳入 Agent 边界判断，提交前计划会同时包含 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增静态 marker，固定 `.gitignore` 变更必须触发 Agent 回归。
- `scripts/agent-regression-check.ps1` 新增动态模拟检查，实际运行 `pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 并确认计划包含 Agent 回归。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 通过，输出包含 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增 `.gitignore` 动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=133 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归固定上下文包核心来源

#### Completed
- `scripts/agent-regression-check.ps1` 补齐 `scripts/update-agent-context-pack.ps1` 的上下文包来源 marker，覆盖项目摘要、近期进度、repo map、MCP 安全策略和 LSP 策略。
- 保留既有个人工作约定 marker，避免上下文包来源后续被误删或只保留部分文档。
- 本轮只增强回归护栏，不改变上下文包生成内容和输出路径。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增上下文包来源 marker 均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，结果为 `pass=131 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地 Agent 回归护栏和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐 Doctor 相关变更计划

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasDoctorCheck`，在 `.gitignore`、`docs/INDEX.md` 或 `scripts/personal-doctor.ps1` 变更时把 `scripts/personal-doctor.ps1` 纳入验证计划。
- `.gitignore` 变更仍保留 `scripts/clean-local-artifacts.ps1` 清理预览计划，避免 Doctor 计划补齐时影响既有清理边界。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定 `docs\INDEX.md` 的提交前计划必须包含 Doctor。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\INDEX.md` 通过，输出包含 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\INDEX.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitignore` 通过，输出包含 Doctor 和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1` 通过，输出包含 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增 docs index Doctor 动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；Doctor 因本轮未提交改动返回 working tree review。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐自用维护文档门禁计划

#### Completed
- `scripts/pre-commit-local.ps1` 对 `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 变更补充 `scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 计划。
- `scripts/pre-commit-local.ps1` 对同类自用维护文档变更补充 `scripts/personal-quick-check.ps1 -FastOnly` 计划，和 `scripts/test-impact-plan.ps1` 的 focused checks 对齐。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定自用维护文档提交前计划必须包含清理预览、push gate 和 quick check。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_SELF_USE_MAINTENANCE.md` 通过，输出包含清理预览、push gate 和 quick check。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\PERSONAL_SELF_USE_MAINTENANCE.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_TESTING_TIERS.md` 通过，输出包含周检、清理预览、push gate 和 quick check。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增自用维护文档动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过；Doctor 因本轮未提交改动返回 working tree review，临时 `alaric.exe` 已自动删除。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；dirty working tree 已按本轮脚本验证场景显式允许。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 补齐周检文档维护计划

#### Completed
- `scripts/pre-commit-local.ps1` 对 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 变更补充 `scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 计划。
- `scripts/pre-commit-local.ps1` 对个人维护、测试分层和周检文档变更补充 `scripts/clean-local-artifacts.ps1` 清理预览计划，和 `scripts/test-impact-plan.ps1` 的 focused checks 保持一致。
- `scripts/agent-regression-check.ps1` 新增静态 marker 和动态输出检查，固定 `docs\PERSONAL_WEEKLY_CHECKLIST.md` 的提交前计划必须包含周检和清理预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERSONAL_WEEKLY_CHECKLIST.md` 通过，输出包含周检和清理预览。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles docs\PERSONAL_WEEKLY_CHECKLIST.md` 通过，focused checks 与 pre-commit 计划一致。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增周检文档动态检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；Doctor 因本轮未提交改动返回 working tree review，整体周检为 ok。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前计划映射、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - ChangedFiles 模拟输入兼容仓库绝对路径

#### Completed
- `scripts/test-impact-plan.ps1` 的 `Normalize-ChangedFiles` 现在会把仓库内绝对路径规范为仓库相对路径，避免复制完整本地路径时漏判影响面。
- `scripts/pre-commit-local.ps1` 同步支持仓库内绝对路径输入，保持模拟计划和提交前计划一致。
- `scripts/agent-regression-check.ps1` 将前端依赖动态检查改为传入 `frontend\package.json` 的仓库绝对路径，固定该自用场景。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles <repo>\frontend\package.json` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles <repo>\frontend\package.json` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；仅因显式跳过 repo map 生成返回 review，新增绝对路径动态检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证脚本路径规范化、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - ChangedFiles 模拟输入兼容 Windows 路径

#### Completed
- `scripts/test-impact-plan.ps1` 新增 `Normalize-ChangedFiles`，统一把模拟输入和 git diff 文件列表规范为 `/` 分隔的仓库相对路径。
- `scripts/pre-commit-local.ps1` 同步使用相同规范化逻辑，避免手动传入 `frontend\package.json` 时漏掉前端依赖变更计划。
- `scripts/agent-regression-check.ps1` 新增规范化 marker，并把 frontend dependency 动态检查改为使用反斜杠路径输入。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles 'frontend\package.json'` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles 'frontend\package.json'` 通过，输出规范化为 `frontend/package.json` 并建议 `npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增规范化 marker 均为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证脚本路径规范化、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 记录 ChangedFiles 模拟验证入口

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 补充 `scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 示例，方便不制造真实 diff 时复核影响计划。
- `docs/PERSONAL_TESTING_TIERS.md` 补充 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 示例，方便复核提交前计划映射。
- `docs/INDEX.md` 的提交前本地门禁和个人测试分层说明同步提到 `-ChangedFiles` 模拟文件列表。
- `scripts/agent-regression-check.ps1` 新增文档 marker，固定测试分层文档和索引中的 ChangedFiles 说明。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增文档 marker 均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无 block；因本轮存在未提交改动返回 working tree review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，预览为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理本地验证说明、文档索引和 Agent 回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 支持模拟变更计划自检

#### Completed
- `scripts/pre-commit-local.ps1` 新增可选 `-ChangedFiles` 参数，允许不制造真实 git diff 就验证提交前计划输出。
- Agent 回归扩展 frontend dependency 动态检查，会实际运行 `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json`，确认 `npm ci` 位于 frontend lint 之前。
- `Invoke-NativeCommandText` 调整为捕获 stderr 但按 native exit code 判定失败，避免 Git 行尾 warning 误伤动态输出检查。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json` 通过，输出先列出 `cd frontend && npm ci`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过，输出仍与 pre-commit 模拟计划一致。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 `agent.script.precommit_frontend_dependency_install_output` 检查为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地提交前验证计划、Agent 回归和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 前端依赖变更先提示 npm ci

#### Completed
- `scripts/test-impact-plan.ps1` 识别 `frontend/package.json`、`frontend/package-lock.json` 和 `frontend/npm-shrinkwrap.json` 变更，并在前端 lint、test、build 前先提示 `cd frontend && npm ci`。
- `scripts/pre-commit-local.ps1` 同步加入同一条验证计划和实际执行分支，避免依赖清单变更时直接使用过期 `node_modules` 验证。
- `scripts/agent-regression-check.ps1` 新增 marker，固定 impact plan 与 pre-commit 对前端依赖清单变更的 `npm ci` 覆盖。
- Agent 回归会实际模拟 `frontend/package.json` 变更，确认 impact plan 输出中 `npm ci` 位于 frontend lint 之前。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json` 通过，输出先列出 `cd frontend && npm ci`。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 frontend dependency install marker 和动态输出顺序检查均为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地验证计划脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归动态验证 focused impact 输出

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `Invoke-NativeCommandText` helper，用于在回归检查中捕获本地命令输出并保留失败退出码。
- Agent 回归现在会实际运行 `scripts/test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go`，并断言输出包含 `Focused Go checks` 和 `RunnerProjectOnboardingSmoke`。
- 该检查补齐上一轮静态 marker 的盲区，确保 release onboarding 变更的 focused Go 建议不仅存在于源码中，也能真实出现在 impact plan 输出里。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go` 通过，输出包含 release onboarding focused Go 测试命令。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；新增 `agent.script.impact_release_onboarding_focused_go_output` 检查为 pass。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地回归脚本输出断言和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 支持模拟变更文件自检

#### Completed
- `scripts/test-impact-plan.ps1` 新增可选 `-ChangedFiles` 参数，允许不制造真实 git diff 就验证影响计划输出。
- 默认不传 `-ChangedFiles` 时仍使用 staged、unstaged 和 untracked 文件自动推导，保持日常使用行为不变。
- `scripts/agent-regression-check.ps1` 的 release onboarding focused Go marker 扩展为同时要求 `ChangedFiles` 自检入口和 `RunnerProjectOnboardingSmoke` focused 建议。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles internal/release/onboarding.go` 通过，输出包含 release onboarding focused Go 测试命令。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。

#### Secret handling
- 本轮只处理本地影响计划脚本自检入口和回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 补充 release onboarding focused Go 建议

#### Completed
- `scripts/test-impact-plan.ps1` 新增 `Get-GoFocusedTestSuggestions`，当 diff 涉及 `internal/release/onboarding.go` 或 `internal/release/runner_test.go` 时提示 release onboarding focused Go 测试命令。
- impact plan 输出新增 `Focused Go checks` 区块，避免只给出包级测试，方便本地先跑更窄的高信号验证。
- `scripts/agent-regression-check.ps1` 新增 marker，固定 release onboarding focused Go 建议不被误删。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前脚本 diff 会显示 `Focused Go checks` 区块。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；因显式跳过 repo map 生成返回 review，新增 marker 为 pass。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动删除。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理本地验证建议脚本和回归 marker；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding Git 查询去重

#### Completed
- `internal/release/onboarding.go` 在 `runProjectOnboardingSmoke` 内复用一次 `isGitWorkTree` 结果，避免 ignore/tracked 检查重复执行 `git rev-parse`。
- 将本地凭据 tracked 检查和 `.alaric/` runtime artifact tracked 检查合并为一次 `git ls-files`，再用 `splitTrackedOnboardingPaths` 区分 fail 与 warning。
- 保留 `gitIgnoresAll`、`trackedGitFiles` 对外的非 Git 仓库保护，同时新增内部 `*InGitWorkTree` helper 供 onboarding 已确认 Git 仓库后复用。
- `internal/release/runner_test.go` 新增 runtime artifact 拆分测试，覆盖 `.alaric/` 大小写路径。

#### Verification
- `go test -count=1 -v ./internal/release -run "Test(SplitTrackedOnboardingPathsSeparatesRuntimeArtifacts|GitIgnoresAllBatchesPathsIncludingLastItem|RunnerProjectOnboardingSmoke(PassesForRepo|HandlesNonGitDirectory|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath))$"` 通过，focused onboarding 相关测试约 27 秒完成。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 Git 查询去重和占位路径测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding ignore 检查批量化

#### Completed
- `internal/release/onboarding.go` 将 onboarding smoke 的 `git check-ignore` 从逐路径进程调用改为一次 `--stdin` 批量调用，减少本地自检和相关测试的 Git 进程启动成本。
- 新增 `runGitForOnboardingInput` 和 `nonEmptyLines` helper，保留 Git 命令超时、工作目录和输出解析的现有边界。
- `internal/release/runner_test.go` 新增 `TestGitIgnoresAllBatchesPathsIncludingLastItem`，确认批量 stdin 输入末尾补换行，最后一个路径也会被识别。

#### Verification
- `go test -count=1 -v ./internal/release -run "Test(GitIgnoresAllBatchesPathsIncludingLastItem|RunnerProjectOnboardingSmoke(PassesForRepo|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath))$"` 通过，focused onboarding 相关测试约 59 秒完成。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 Git ignore 批量查询和占位路径测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding ignore 覆盖语义收紧

#### Completed
- `internal/release/onboarding.go` 的 `ignored_paths` 结论改为所有常见本地凭据路径都被 Git ignore 覆盖时才输出 pass。
- 对部分覆盖场景新增 warning：只忽略少数路径时不再误报 `pass ignored_paths`，并列出缺失的 ignore 覆盖项。
- `internal/release/runner_test.go` 新增部分 ignore 覆盖回归测试，模拟只忽略 `.env` 的仓库，确认 onboarding smoke 只警告不失败且不会误报 pass。

#### Verification
- `go test -count=1 -v ./internal/release -run "TestRunnerProjectOnboardingSmoke(PassesForRepo|WarnsForPartialSecretIgnores|FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath)$"` 通过。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的 ignore 覆盖判断和占位测试文件；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - onboarding smoke 对齐扩展敏感路径检查

#### Completed
- `internal/release/onboarding.go` 将 project onboarding smoke 使用的本地凭据忽略检查和 tracked 检查路径抽成 `onboardingSecretIgnorePaths`、`onboardingLocalCredentialPathspecs`，避免和其他安全护栏继续漂移。
- onboarding smoke 补齐 `.env.production`、`credentials*`、`service-account*.json`、`secrets.*`、私钥文件名和证书/密钥后缀等扩展敏感路径检查。
- `internal/release/runner_test.go` 新增 tracked `service-account-test.json` 的回归测试，确认扩展敏感路径会让 onboarding smoke 失败。

#### Verification
- `go test -count=1 -v ./internal/release -run "TestRunnerProjectOnboardingSmoke(FailsForTrackedSensitiveConfig|FailsForTrackedExtendedSensitivePath|PassesForRepo)$"` 通过。
- `go test -count=1 ./internal/release` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Secret handling
- 本轮只处理 onboarding smoke 的路径清单和占位 JSON 测试文件；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Go secret scanner 补齐 `.alaric/` 大小写路径拦截

#### Completed
- `internal/git/secret_scan.go` 的 `.alaric/` 路径级拦截改为先规范化 slash 路径并统一小写，避免 Windows 本地大小写不敏感场景下 `.Alaric/`、`.ALARIC/` 等变体绕过 Go scanner。
- `internal/git/git_test.go` 的 `TestIsSensitiveFile` 补充 `.alaric` 目录本身、大小写变体和嵌套 `.alaric/` 目录用例。

#### Verification
- `go test -count=1 -v ./internal/git -run TestIsSensitiveFile` 通过。
- `go test -count=1 -short ./internal/git` 通过。
- `go test -count=1 ./internal/git` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地 secret scanner 的路径归一化和表格测试；测试内容不包含真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Go secret scanner 对齐本地私密路径护栏

#### Completed
- `internal/git/secret_scan.go` 的 `sensitiveFilePatterns` 补齐 `.z9.toml`、`.z9.local.toml`、`credentials*.json`、`credentials.yaml`、`service-account*.json` 等项目级私密路径规则。
- `isSensitiveFile` 新增 `.alaric/` 路径级拦截，避免只检查 basename 时漏过本地运行态目录。
- `ScanStagedForSecrets` 改用 `--diff-filter=ACMR`，和 PowerShell pre-commit 一致，只阻止新增/复制/修改/重命名的敏感文件，允许删除历史敏感文件的清理提交。
- `internal/git/git_test.go` 补充敏感路径表格用例和删除 `.env` 的 staged 清理场景。

#### Verification
- `go test -count=1 -v ./internal/git -run "Test(IsSensitiveFile|ScanStagedForSecrets_AllowsDeletingSensitiveFile|ScanStagedForSecrets_SensitiveFile|ScanStagedForSecrets_CleanContent)$"` 通过。
- `go test -count=1 -short ./internal/git` 通过。
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `go test -count=1 ./internal/git` 和完整 `scripts\pre-commit-local.ps1` 在本机 300 秒内未结束，卡在既有 git 集成测试总耗时；本轮已用新增相关测试、`-short` 包测试和项目约定 PlanOnly 门禁覆盖改动。

#### Secret handling
- 本轮只处理本地 Go secret scanner 的文件名/路径规则、删除清理场景测试和进度记录；测试内容只使用占位配置，不读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 敏感文件路径规则对齐 Go scanner

#### Completed
- `.gitignore`、`AGENTS.md`、`scripts/pre-commit-local.ps1` 补齐 `.env.production`、`credentials.yml`、`credentials.yaml`、`secrets.yml`、`secrets.yaml`、`*.pkcs12`、`*.pfx`、`id_rsa`、`id_ed25519`、`id_ecdsa` 等常见敏感路径规则，和 `internal/git/secret_scan.go` 的敏感文件集合保持一致。
- `scripts/personal-doctor.ps1`、`scripts/agent-behavior-fixtures.ps1`、`scripts/agent-regression-check.ps1` 同步扩展 ignore 和 tracked-private 检查，避免不同本地门禁之间规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_extended_private_paths` marker，固定 pre-commit 对扩展敏感路径的拦截。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_extended_private_paths` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Doctor、清理预览、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成路径检查确认 `.env.production`、`credentials.yml`、`secrets.yaml`、`id_ed25519`、`sample.pkcs12`、`sample.pfx` 均被 `Get-ForbiddenCommitPathPattern` 命中。

#### Secret handling
- 本轮只处理敏感文件名/通配符规则、门禁联动、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit diff secret 命中输出脱敏

#### Completed
- `scripts/pre-commit-local.ps1` 的 `Test-SecretDiff` 命中疑似 secret 时不再打印新增行原文，只输出脱敏后的命中行数，避免本地门禁把真实 key/token 回显到终端。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_diff_secret_output_redacted`，检查 `Test-SecretDiff` 不再使用 `Write-Host $_.Line` 且保留脱敏输出 marker。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_diff_secret_output_redacted` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- 静态检查确认 `Test-SecretDiff` 不再包含 `Write-Host $_.Line`，并保留 `possible secret found in diff output; redacted` 脱敏输出 marker。

#### Secret handling
- 本轮只处理提交前本地 secret 扫描输出脱敏、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 阻止 staged 敏感路径

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `Get-ForbiddenCommitPathPattern` 和 `Test-ForbiddenStagedFiles`，在 secret 内容扫描前直接阻止 staged 的 `.env`、`.z9.toml`、`.alaric.toml`、`.alaric/`、`*.pem`、`*.key`、`credentials*.json`、`service-account*.json` 等敏感路径。
- staged 路径检查只看 `ACMR` 变更，避免阻止删除历史敏感路径的清理提交。
- `scripts/agent-regression-check.ps1` 新增 pre-commit staged 敏感路径 marker，防止这层路径级护栏以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_forbidden_staged_paths` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成路径检查通过，`.env`、`.alaric/settings.json`、`sample.pem`、`credentials-prod.json`、`service-account-dev.json` 5 类敏感路径均被 `Get-ForbiddenCommitPathPattern` 命中，删除路径场景由 `--diff-filter=ACMR` 排除。

#### Secret handling
- 本轮只处理提交前本地敏感路径护栏、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit secret 扫描覆盖补齐

#### Completed
- `scripts/pre-commit-local.ps1` 将 diff 与 untracked 文件 secret 扫描的正则抽成 `Get-SecretPattern`，避免两处 pattern 漂移。
- 提交前扫描补齐 `github_pat_`、Google OAuth `ya29.`、Slack `xox*`、`secret`、`auth_token`、`passwd`、`pwd` 等常见形态，和项目内 Go secret scanner 的覆盖更一致。
- `scripts/agent-regression-check.ps1` 新增 pre-commit secret pattern marker，防止共享 pattern 和扩展覆盖以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_secret_pattern_helper` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，secret scan 未对本轮 pattern 文本误报。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包、Agent 回归和 Web 启动预检。
- PowerShell 内存合成样本检查通过，`github_pat_`、`ya29.`、`xoxb-`、`auth_token=` 和 `passwd=` 5 类形态均被 `Get-SecretPattern` 命中，未写入仓库文件。

#### Secret handling
- 本轮只处理提交前本地 secret 扫描 pattern、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - repo map 补齐 Agent 维护入口

#### Completed
- `scripts/update-repo-map.ps1` 的 Common Entry Points 补齐当前 Agent 维护链路入口：repo map、context pack、Agent 回归、pre-commit、本地变更留痕和进程健康观察脚本。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/update-repo-map.ps1` 纳入 Agent 回归触发范围，避免 repo map 生成逻辑变更只刷新上下文包而不校验回归边界。
- `scripts/agent-regression-check.ps1` 新增 repo map 维护入口检查，实际生成 `.alaric/repo-map.md` 后验证关键 Agent 维护脚本都在 Common Entry Points 中。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-repo-map.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.repo_map_common_entrypoints` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `Select-String` 确认生成的 `.alaric\repo-map.md` 包含 `scripts/update-repo-map.ps1`、`scripts/update-agent-context-pack.ps1`、`scripts/agent-regression-check.ps1`、`scripts/pre-commit-local.ps1`、`scripts/record-ai-change.ps1` 和 `scripts/watch-process-health.ps1`。

#### Secret handling
- 本轮只处理本地 repo map 入口清单、门禁联动、回归检查和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor JSON 报告输出加安全护栏

#### Completed
- `scripts/personal-doctor.ps1` 新增仓库内 `OutputPath` 校验：`-Json -OutputPath` 写入仓库内路径时必须命中 `.gitignore`，避免把本机诊断报告误写到可提交位置。
- `scripts/pre-commit-local.ps1` 将 `scripts/personal-doctor.ps1` 纳入 Agent 边界变更，Doctor 脚本变化会执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增 Doctor 报告输出和 pre-commit 接线 marker，防止护栏以后被误删。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 Doctor 报告输出相关 marker 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、Doctor 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；本轮未提交改动导致 `git.working_tree` 为 review，符合预期。
- 手动验证 `.alaric` 下 ignored JSON 报告可写入并删除；未忽略的 `docs` 输出路径会被拒绝，且不会写出测试文件。

#### Secret handling
- 本轮只处理本地 Doctor 报告输出护栏、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 进程健康观察输出加安全护栏

#### Completed
- `scripts/watch-process-health.ps1` 新增仓库内输出路径校验：如果 `OutputPath` 位于仓库内，必须命中 `.gitignore`，避免把本地进程健康样本误写到可提交路径。
- `scripts/watch-process-health.ps1` 的报告和失败样本改用降敏后的 status endpoint，避免把手动传入 URL 的路径或查询片段写入 JSON 或控制台错误摘要。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/watch-process-health.ps1` 纳入 Agent 边界变更，脚本变更会建议或执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增进程健康观察脚本相关 marker，固定输出路径护栏、URL 降敏和门禁接线。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增进程健康观察脚本 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\watch-process-health.ps1 -CheckOnly` 通过。
- 手动验证未忽略的仓库内 `OutputPath` 会被拒绝，且不会写出测试文件。
- 手动验证失败采样 JSON 中的 `status_url` 只保留降敏 endpoint，原始 URL 路径和查询片段未写入；临时输出已删除。

#### Secret handling
- 本轮只处理本地进程健康观察脚本、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - AI 变更留痕避免同名覆盖

#### Completed
- `scripts/record-ai-change.ps1` 新增唯一文件名生成逻辑：同一秒同一目标已存在记录时自动追加序号，避免覆盖旧的本地 AI 变更记录。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `scripts/record-ai-change.ps1` 纳入 Agent 边界变更，脚本变更会建议或执行 `scripts/agent-regression-check.ps1`。
- `scripts/agent-regression-check.ps1` 新增 AI 变更留痕相关 marker，固定唯一文件名、安全不写 diff 内容、影响计划和 pre-commit 回归接线。

#### Verification
- `git diff --check` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 AI 变更留痕 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts\agent-regression-check.ps1`。
- PowerShell AST 提取 `Get-UniqueChangeRecordPath` 后直接验证同名文件碰撞分支，返回 `same-2.md`，临时 `.alaric` 测试目录已删除。

#### Secret handling
- 本轮只处理本地 AI 变更记录脚本、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 个人工作约定纳入 Agent 上下文包

#### Completed
- `scripts/update-agent-context-pack.ps1` 将 `docs/PERSONAL_WORKING_RULES.md` 加入本地 Agent 上下文包，确保新会话能直接看到个人自用协作、验证、提交和安全约定。
- `docs/AGENT_CONTEXT_WORKFLOW.md` 补充个人工作约定来源说明，避免上下文包内容和生成脚本脱节。
- `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1` 将 `docs/PERSONAL_WORKING_RULES.md` 变化纳入 Agent 上下文包生成建议和提交前验证计划。
- `scripts/agent-regression-check.ps1` 新增个人工作约定相关 marker，防止上下文包、影响计划和 pre-commit 联动以后被误删。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增个人工作约定相关 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，生成的 `.alaric\context\agent-context.md` 已包含 `Personal Working Rules` 来源段落。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/update-agent-context-pack.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包生成、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理本地 Agent 上下文包来源、门禁联动、回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 Agent 上下文包验证

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasAgentContext` 检测：遇到 `AGENTS.md`、`DEV_PROGRESS.md`、`docs/PROJECT_CONTEXT_SUMMARY.md`、`docs/MCP_SECURITY_POLICY.md`、`docs/LSP_CONTEXT_POLICY.md`、上下文生成脚本或 Agent 回归脚本变化时，把 `scripts/update-agent-context-pack.ps1` 加入实际验证计划。
- `scripts/pre-commit-local.ps1` 新增 `scripts/update-agent-context-pack.ps1` 的执行分支，非 `-PlanOnly` 模式会真实生成并校验本地 Agent 上下文包。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_agent_context_pack`，防止提交前门禁以后丢失 Agent 上下文包验证。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_agent_context_pack` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/update-agent-context-pack.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 上下文包生成、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理提交前本地门禁、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归 marker 增加 ASCII 兼容保护

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `Test-AsciiText`，在执行文档和脚本 marker 前先检查 pattern 是否为 ASCII，避免 Windows PowerShell 读取 `.ps1` 时把中文正则或其他非 ASCII pattern 解析成乱码。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.agent_regression_ascii_marker_guard`，要求 ASCII marker 保护逻辑持续存在。
- 这轮只增强 Agent 回归脚本的自保护能力，不改变业务运行路径、构建流程或外部写操作。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.agent_regression_ascii_marker_guard` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、提交前计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理 Agent 回归 marker 兼容性保护和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 文档索引对齐 Agent 回归范围

#### Completed
- `docs/INDEX.md` 的 Agent 回归检查说明补齐当前真实覆盖范围：`AGENTS.md`、README 本地维护入口、文档索引、敏感文件忽略、repo map、Agent 上下文包和 `pre-commit-local.ps1` 等本地门禁联动边界。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.agent_regression_scope`，防止文档索引以后漏掉 README 和本地门禁联动范围。
- 首次新增中文正则 marker 时发现 PowerShell 当前读取编码会导致 pattern 乱码，已改为 ASCII 稳定 marker：`agent-regression-check.ps1`、`README` 和 `pre-commit-local.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.agent_regression_scope` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归、Doctor、周检快速模式、清理预览和推送前门禁轻量模式。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划包含影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理文档索引说明、Agent 回归 marker 和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - README 本地入口纳入 Agent 回归保护

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.readme.local_entrypoints`，要求 `README.md` 持续保留本地自用维护入口：`dev-web.ps1`、`pre-commit-local.ps1`、`personal-quick-check.ps1` 和 `clean-local-artifacts.ps1`。
- `scripts/test-impact-plan.ps1` 将 `README.md` 变更纳入 Agent 回归建议，避免 README 入口变更只被当作普通文档处理。
- `scripts/pre-commit-local.ps1` 将 `README.md` 纳入 Agent 边界文件，非 `-PlanOnly` 提交前门禁会实际运行 `scripts/agent-regression-check.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 README、影响计划和 pre-commit 三个保护 marker 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前脚本 diff 建议 Agent 上下文包、Agent 回归、pre-commit 计划和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划包含影响计划、Agent 回归和 Web 启动预检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行影响计划、Agent 回归和 Web 启动预检。

#### Secret handling
- 本轮只处理 README 本地入口的回归保护脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - README 补齐本地自用维护入口

#### Completed
- `README.md` 的 Development 区新增本地自用优先入口，把 `scripts/dev-web.ps1 -CheckOnly`、`scripts/pre-commit-local.ps1 -PlanOnly`、`scripts/personal-quick-check.ps1 -FastOnly` 和 `scripts/clean-local-artifacts.ps1` 放到快速可见位置。
- 这轮只补充现有维护脚本的入口说明，不改变构建、测试、运行逻辑。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，确认本轮影响面为 Documentation/progress，并建议提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，Go 快速测试、Windows binary build 和 Web startup precheck 均通过；临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只补充 README 本地维护入口和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理入口说明

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_coverage`，要求 `docs/INDEX.md` 的本地临时产物清理入口持续说明 coverage 报告覆盖。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_debug`，要求 `docs/INDEX.md` 的本地临时产物清理入口持续说明 debug/log 调试产物覆盖。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.local_cleanup_coverage` 和 `agent.docs.index.local_cleanup_debug` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。

#### Secret handling
- 本轮只处理文档索引说明的 Agent 回归保护；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理产物 ignore 边界

#### Completed
- `scripts/agent-behavior-fixtures.ps1` 的本地 ignored artifact 检查新增 coverage 探针：`coverage/probe.txt`、`frontend/coverage/probe.txt`、`coverage.out`、`sample_coverage.out` 和 `sample_coverage_new.out`。
- `scripts/agent-behavior-fixtures.ps1` 的本地 ignored artifact 检查新增 debug/log 探针：`debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/probe.txt`。
- `scripts/agent-regression-check.ps1` 同步扩展 `agent.ignore.*` 检查，防止 `.gitignore` 以后丢失这些清理脚本依赖的忽略边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 coverage/debug ignore 探针均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.coverage/*`、`agent.ignore.frontend/coverage/*` 和 debug/log 探针均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地清理产物 ignore 回归保护；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖 coverage 报告

#### Completed
- `scripts/clean-local-artifacts.ps1` 新增 coverage 产物覆盖：`coverage/`、`frontend/coverage/`、`coverage.out`、`*_coverage.out` 和 `*_coverage_new.out`。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_coverage_artifacts`，防止清理脚本以后丢失 coverage 报告覆盖。
- `docs/INDEX.md` 的本地临时产物清理入口同步说明会覆盖 coverage 报告。
- 使用 `scripts\clean-local-artifacts.ps1 -Apply` 清理了本机已有的 ignored `frontend/coverage/` 生成目录，随后清理预览为 0。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 首次预览发现 `frontend/coverage/`，`-Apply` 删除后再次预览为 0。
- 临时创建 `coverage/`、`frontend/coverage/`、`coverage.out`、`sample_coverage.out` 和 `sample_coverage_new.out` 后，`scripts\clean-local-artifacts.ps1 -Json` 检出 5 个候选，随后 `scripts\clean-local-artifacts.ps1 -Apply` 删除成功，探针路径无残留。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.clean_local_coverage_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理 ignored coverage 报告清理范围、文档说明和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖本地调试产物

#### Completed
- `scripts/clean-local-artifacts.ps1` 新增根目录本地调试产物覆盖：`debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/`。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_debug_artifacts`，防止清理脚本以后丢失这些 debug/log 调试产物覆盖。
- `docs/INDEX.md` 的本地临时产物清理入口同步说明会覆盖本地 debug/log 调试产物。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 首次预览为 0，确认本轮测试前没有待清理本地产物。
- 临时创建 `debug_js.txt`、`test-sse.html`、`alaric_web.log`、`alaric_web.err` 和 `cmd/debug_api/probe.txt` 后，`scripts\clean-local-artifacts.ps1 -Json` 检出 5 个候选，随后 `scripts\clean-local-artifacts.ps1 -Apply` 删除成功，探针路径无残留。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.clean_local_debug_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理 ignored 本地调试产物的清理范围、文档说明和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 Agent 边界回归

#### Completed
- `scripts/pre-commit-local.ps1` 新增 `hasAgentBoundary` 检测，遇到 `AGENTS.md`、`docs/AGENT_*`、`docs/INDEX.md`、Agent 回归脚本或 `pre-commit-local.ps1` 自身变更时，把 `scripts/agent-regression-check.ps1` 加入实际验证计划。
- `scripts/pre-commit-local.ps1` 新增 `scripts/agent-regression-check.ps1` 的执行分支，非 `-PlanOnly` 模式会真实运行 Agent 回归，不只打印 `scripts/test-impact-plan.ps1` 的建议。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_agent_regression`，防止提交前门禁以后丢失 Agent 边界回归执行。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已列出 `scripts/agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行了 `scripts/test-impact-plan.ps1`、`scripts/agent-regression-check.ps1` 和 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_agent_regression` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地提交前验证计划和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐本地 Web 启动预检入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/dev-web.ps1` 直达入口，说明它用于默认地址端口检查、按需构建 `alaric.exe`，以及 `-CheckOnly` 不常驻启动预检。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.dev_web`，防止主索引以后漏掉本地 Web 启动预检入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.dev_web` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐提交前本地门禁入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/pre-commit-local.ps1` 直达入口，说明它负责空白检查、敏感扫描，并按 diff 类型生成或执行最小验证计划。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.precommit`，防止主索引以后漏掉提交前本地门禁入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.precommit` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 回归、上下文包、Doctor、清理和提交前计划门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；frontend performance smoke 按本轮参数跳过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Full personal quick check 和 frontend performance smoke 按本轮参数跳过。

#### Secret handling
- 本轮只处理文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 泛化已跟踪构建产物检查

#### Completed
- `scripts/personal-doctor.ps1` 的 `artifacts.tracked_build_files` 从固定文件名扩展为根目录 `alaric`、`*.exe` 和 `*.test`，和 `scripts/clean-local-artifacts.ps1` 的清理覆盖范围保持一致。
- `scripts/agent-regression-check.ps1` 的 `agent.script.doctor_tracked_build_artifacts` 标记同步要求 Doctor 保留 `*.exe` / `*.test` 模式，防止后续退回固定文件名检查。

#### Verification
- `git ls-files -- alaric *.exe *.test` 无输出，确认当前没有根目录构建产物被 Git 跟踪。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，`artifacts.tracked_build_files` 为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，`agent.script.doctor_tracked_build_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 Doctor。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 tracked 检查和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - pre-commit 执行 gitignore 安全边界检查

#### Completed
- `scripts/pre-commit-local.ps1` 现在遇到 `.gitignore` 变更时，会把 `scripts/personal-doctor.ps1` 和 `scripts/clean-local-artifacts.ps1` 加入实际验证计划，不只依赖 `scripts/test-impact-plan.ps1` 的建议输出。
- `scripts/pre-commit-local.ps1` 新增这两个命令的执行分支，非 `-PlanOnly` 模式可以直接运行对应安全检查。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.precommit_gitignore_doctor` 和 `agent.script.precommit_gitignore_cleanup`，防止提交前门禁以后丢失这两项安全边界检查。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.precommit_gitignore_doctor` 和 `agent.script.precommit_gitignore_cleanup` 均为 PASS。
- 临时给 `.gitignore` 加无害注释探针后运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划列出 `scripts/personal-doctor.ps1` 和 `scripts/clean-local-artifacts.ps1`；随后已移除探针，`.gitignore` 无残留 diff。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 `pre-commit-local.ps1 -PlanOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地提交前验证计划和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - impact plan 补齐 gitignore 安全边界建议

#### Completed
- `scripts/test-impact-plan.ps1` 现在遇到 `.gitignore` 变更时，会建议运行 `scripts/personal-doctor.ps1`，直接复核敏感文件、本地 Agent 生成物和构建产物忽略规则。
- `scripts/test-impact-plan.ps1` 现在遇到 `.gitignore` 变更时，也会建议运行 `scripts/clean-local-artifacts.ps1`，确认本地清理预览仍和 ignore 边界一致。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.impact_gitignore_doctor` 和 `agent.script.impact_gitignore_cleanup`，防止这两个安全边界建议以后丢失。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.impact_gitignore_doctor` 和 `agent.script.impact_gitignore_cleanup` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包、Agent 回归和 test impact 自检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地验证建议脚本和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归保护清理脚本构建产物范围

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.script.clean_local_root_build_artifacts`，要求 `scripts/clean-local-artifacts.ps1` 持续覆盖根目录 `*.exe`、`*.test` 和 `alaric` 构建产物。
- 首次运行发现 PowerShell 双引号会展开 `$repoRoot` 导致正则非法，已改为单引号正则，避免后续插值问题。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 首次运行失败，原因是新增正则中的 `$repoRoot` 被 PowerShell 插值；修正后重新运行通过，新增 `agent.script.clean_local_root_build_artifacts` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地清理脚本的回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 阻断已跟踪构建产物

#### Completed
- `scripts/personal-doctor.ps1` 的根目录构建产物 ignore 检查新增 Unix 风格 `app.test`，和 `.gitignore` / 清理脚本的 `*.test` 边界保持一致。
- `scripts/personal-doctor.ps1` 新增 `artifacts.tracked_build_files`，当 `alaric`、`alaric.exe`、`app.test` 或 `app.test.exe` 已被 Git 跟踪时直接 block。
- `scripts/agent-regression-check.ps1` 和 `scripts/agent-behavior-fixtures.ps1` 同步新增 `app.test` 覆盖；Agent 回归新增 `agent.script.doctor_tracked_build_artifacts`，防止 Doctor 丢失已跟踪构建产物阻断。

#### Verification
- `git ls-files -- alaric alaric.exe app.test app.test.exe` 无输出，确认这些本地构建产物未被跟踪。
- `git check-ignore -v app.test` 通过，命中 `.gitignore` 的 `*.test`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_artifact.app.test` 和 `artifacts.tracked_build_files` 均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.ignore.app.test` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.app.test` 和 `agent.script.doctor_tracked_build_artifacts` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 ignore / tracked 防护和 Agent 回归；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 覆盖 Agent 本地生成物 ignore

#### Completed
- `scripts/personal-doctor.ps1` 新增 `.alaric/repo-map.md`、`.alaric/context/agent-context.md`、`.alaric/changes/probe.md` 的本地 Agent 生成物 ignore 检查，日常 Doctor 能直接发现 `.alaric/` 忽略规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.doctor_agent_artifact_ignore`，防止 Doctor 后续丢失这组检查。
- `docs/INDEX.md` 的 Doctor 入口补充 Agent 本地生成物忽略规则说明，和脚本实际检查范围一致。

#### Verification
- `git check-ignore -v .alaric/repo-map.md .alaric/context/agent-context.md .alaric/changes/probe.md alaric alaric.exe app.test.exe` 通过，均命中当前 ignore 规则。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_agent_artifact.*` 三项均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.doctor_agent_artifact_ignore` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地 Agent 生成物 ignore 检查和中文文档索引；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 主索引补齐个人快速自检入口

#### Completed
- `docs/INDEX.md` 的本地验证区新增 `scripts/personal-quick-check.ps1` 直达入口，说明默认、`-FastOnly` 和 `-Full` 的使用边界。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.quick_check`，防止主索引以后漏掉日常快速自检入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.quick_check` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理中文文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Doctor 显式检查根目录构建产物 ignore

#### Completed
- `scripts/personal-doctor.ps1` 新增 `alaric`、`alaric.exe`、`app.test.exe` 的本地构建产物 ignore 检查，日常 Doctor 能直接发现根目录构建产物忽略规则漂移。
- `scripts/agent-regression-check.ps1` 新增 `agent.script.doctor_root_build_ignore` 标记，防止 Doctor 后续丢失这组检查。
- `docs/INDEX.md` 的 Doctor 入口补充根目录构建产物忽略规则说明，和脚本实际检查范围一致。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，新增 `ignore.local_artifact.alaric`、`ignore.local_artifact.alaric.exe`、`ignore.local_artifact.app.test.exe` 均为 PASS；唯一 review 是本轮未提交改动。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.doctor_root_build_ignore` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor 和本地门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。

#### Secret handling
- 本轮只处理本地构建产物 ignore 检查和中文文档索引；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - Agent 回归覆盖根目录构建产物 ignore

#### Completed
- `scripts/agent-regression-check.ps1` 的 ignored local artifacts 清单新增 `alaric`、`alaric.exe` 和 `app.test.exe`，直接回归根目录构建产物不会变成可提交文件。
- `scripts/agent-behavior-fixtures.ps1` 同步新增这些构建产物 ignore 检查，让行为 fixture 和 Agent 回归的本地产物边界一致。

#### Verification
- `git check-ignore -v alaric alaric.exe app.test.exe` 通过，三者均命中 `.gitignore`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.ignore.alaric`、`fixture.ignore.alaric.exe`、`fixture.ignore.app.test.exe` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.ignore.alaric`、`agent.ignore.alaric.exe`、`agent.ignore.app.test.exe` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文包和 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，Agent 上下文包可正常生成。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，清理预览候选数为 0。

#### Secret handling
- 本轮只处理本地构建产物 ignore 回归检查；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理脚本覆盖 Unix 根目录二进制

#### Completed
- `.gitignore` 新增根目录 `/alaric`，覆盖 `scripts/build.sh` 生成的 Unix 风格本地二进制，避免它成为未跟踪文件。
- `scripts/clean-local-artifacts.ps1` 现在会把根目录 `alaric` 作为 ignored Go 构建产物候选，和 `*.exe` / `*.test` 行为一致。
- `docs/INDEX.md` 和 `scripts/agent-regression-check.ps1` 同步更新，要求主索引保留 `alaric`、`*.exe`、`*.test` 的清理边界说明。

#### Verification
- `git check-ignore -v alaric` 通过，命中 `.gitignore` 的 `/alaric`。
- 临时创建根目录 `alaric` 后运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1`，正确预览 1 个候选；随后 `scripts\clean-local-artifacts.ps1 -Apply` 清理成功。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，根目录构建产物文档标记为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；FastOnly 构建的 `alaric.exe` 已由 quick-check 自动清理，最终清理预览候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理 ignored 本地构建产物、中文文档索引和 Agent 回归标记；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - quick-check 自动清理临时二进制

#### Completed
- `scripts/personal-quick-check.ps1` 现在会记录启动前 `alaric.exe` 是否存在；如果本次检查临时构建了根目录二进制，并确认它被 Git ignore，则在结束时自动删除。
- 若用户在检查前已有本地 `alaric.exe`，脚本不会把它当作临时产物删除，保留既有本地使用习惯。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，结束时输出 `Removed temporary quick-check binary`。
- `Test-Path alaric.exe` 返回 `False`，`git status --short --ignored alaric.exe app.test.exe` 无输出。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\personal-quick-check.ps1 -FastOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行 `scripts\dev-web.ps1 -CheckOnly` 后没有留下 `alaric.exe`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地 quick-check 构建产物清理行为；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-20 - 清理入口文档补齐根目录构建产物

#### Completed
- `docs/INDEX.md` 的本地临时产物清理入口现在明确说明 `scripts/clean-local-artifacts.ps1` 会覆盖根目录 `*.exe` / `*.test` 构建产物，和脚本当前行为保持一致。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.local_cleanup_root_build`，防止文档索引以后漏掉根目录构建产物清理边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增标记为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交改动外无其他 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已自动清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过；FastOnly 构建留下的 ignored `alaric.exe` 已随后用 `scripts\clean-local-artifacts.ps1 -Apply` 清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。

#### Secret handling
- 本轮只处理中文文档索引、Agent 回归标记和 ignored 本地构建产物清理；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - dev-web CheckOnly 自动清理临时二进制

#### Completed
- `scripts/dev-web.ps1 -CheckOnly` 现在会在本次检查因缺少二进制而临时构建 `alaric.exe` 后，确认该文件被 Git ignore，再自动删除该临时二进制。
- 如果 `alaric.exe` 在脚本启动前已经存在，`CheckOnly` 不会擅自删除用户已有的本地构建产物。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过，输出包含 `removed check-only binary`。
- `Test-Path alaric.exe` 返回 `False`，`git status --short --ignored alaric.exe app.test.exe` 无输出。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\dev-web.ps1 -CheckOnly` 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行 `scripts\dev-web.ps1 -CheckOnly` 后没有留下 `alaric.exe`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理本地启动检查脚本和 ignored 构建产物清理行为；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 清理脚本覆盖根目录构建产物

#### Completed
- `scripts/clean-local-artifacts.ps1` 现在会把根目录已被 Git ignore 的 `*.exe` 和 `*.test` 识别为本地 Go 构建/测试产物候选，避免 Doctor 在存在 `alaric.exe`、`app.test.exe` 时误报无清理候选。
- 使用清理脚本预览并执行 `-Apply`，移除本地 ignored 构建产物 `alaric.exe` 和 `app.test.exe`；`dev-web -CheckOnly` 重新生成的 `alaric.exe` 也已再次用同一脚本清理。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 先正确预览 2 个根目录构建产物，清理后预览为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过；除本轮未提交脚本改动外无其他 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `scripts\clean-local-artifacts.ps1`、`scripts\dev-web.ps1 -CheckOnly` 和 pre-commit 计划。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过；生成的 ignored `alaric.exe` 已再次清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只处理 ignored 本地构建产物识别和清理脚本；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 运行时 Provider 占位符统一

#### Completed
- `internal/config/config.go` 的 Provider 自动检测失败提示统一使用 `<your-...-api-key>` 占位符，和 README、用户指南及 CLI 错误提示保持一致。
- `internal/tui/format.go` 的 Demo 模式 fallback 文案同步使用明确的 API key 占位符。
- `internal/release/runner_test.go` 更新 missing-provider 输出 fixture，继续覆盖缺少 Provider 时的可操作提示。

#### Verification
- `gofmt -w internal\config\config.go internal\tui\format.go internal\release\runner_test.go` 通过。
- `go test -count=1 ./internal/config ./internal/tui ./internal/release` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/config ./internal/release ./internal/tui`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只替换运行时提示和测试 fixture 中的占位符；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 文档与 CLI 密钥占位符去伪装

#### Completed
- `README.md`、`docs/USER_GUIDE.md`、`docs/REAL_TASK_E2E_PROVIDER_GUIDE.md` 和 `docs/USER_TEST_GUIDE.md` 的 Provider 配置示例改用 `<your-...-api-key>` 占位符，避免 `sk-...` 或 `your-key` 被误复制、误判为真实密钥样式。
- `cmd/alaric/main.go` 的 Provider 初始化失败提示同步改为明确占位符，不再展示 `sk-...` 样式示例。

#### Verification
- `gofmt -w cmd\alaric\main.go` 通过。
- `rg -n "sk-\.\.\.|sk-ant-\.\.\.|your-key|your-local-key|your-key-here" README.md docs\USER_GUIDE.md docs\REAL_TASK_E2E_PROVIDER_GUIDE.md docs\USER_TEST_GUIDE.md cmd\alaric\main.go` 无命中。
- `go test -count=1 ./cmd/alaric` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./cmd/alaric`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只替换公开文档和 CLI 文案中的占位符；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - cloud manifest fromAny 保留验证命令摘要

#### Completed
- `internal/app/web_cloud_runner_manifest.go` 的 `webCloudRunnerManifestAuditFromAny` 现在会从通用 manifest map 中保留 `validation_commands`，并复用现有脱敏与截断逻辑，避免 direct manifest audit 和 fromAny audit 输出不一致。
- `internal/app/web_cloud_runner_manifest_test.go` 新增 fromAny 假密钥拼接场景，确认原始 command、label、source 敏感样本不会进入审计结果，只保留 `<redacted>` 摘要。

#### Verification
- `gofmt -w internal\app\web_cloud_runner_manifest.go internal\app\web_cloud_runner_manifest_test.go` 通过。
- `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Manifest|TestWebAuditExportIncludesCloudManifestSummary"` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/app`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `go test -count=1 ./internal/app` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - cloud manifest 验证命令摘要脱敏

#### Completed
- `internal/app/web_cloud_runner_manifest.go` 新增 validation command 摘要清洗，dry-run manifest 生成和 audit map 输出都会对 `category`、`label`、`command`、`source` 走现有 `webRuntimeLogMessage` 脱敏与截断逻辑。
- `internal/app/web_cloud_runner_manifest_test.go` 新增假密钥拼接场景，确认 manifest audit 不包含原始假 key/token，只保留 `<redacted>` 摘要。

#### Verification
- `gofmt -w internal\app\web_cloud_runner_manifest.go internal\app\web_cloud_runner_manifest_test.go` 通过。
- `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Manifest|TestWebAuditExportIncludesCloudManifestSummary"` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/app` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `go test -count=1 ./internal/app` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - runner 验证命令元数据脱敏

#### Completed
- `internal/runner/runner.go` 现在会对 environment validation command 的 `category`、`label`、`working_dir`、`source` 和 `confidence` 统一执行脱敏，避免这些元数据进入 secret-free environment package 时携带误填的 key/token。
- `internal/runner/runner_test.go` 扩展假密钥拼接场景，覆盖 validation command、label、source 和 working_dir，并确认序列化后的环境包不包含原始假密钥样本。

#### Verification
- `gofmt -w internal\runner\runner.go internal\runner\runner_test.go` 通过。
- `go test -count=1 ./internal/runner` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/runner` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - runner 环境包验证命令脱敏

#### Completed
- `internal/runner/runner.go` 的 environment validation command 现在会在进入 runner environment package 前经过 `vault.ScrubSecrets`，与 allowed/denied 命令列表和 runner 错误信息的脱敏边界保持一致。
- `internal/runner/runner_test.go` 新增假密钥拼接场景，确认 validation command 字段被替换为 `<redacted>`，且 JSON 环境包不包含原始假密钥。

#### Verification
- `gofmt -w internal\runner\runner.go internal\runner\runner_test.go` 通过。
- `go test -count=1 ./internal/runner` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 建议 `go test -count=1 ./internal/runner` 和更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，验证计划包含 `scripts/test-impact-plan.ps1` 和 `go test -count=1 ./internal/runner`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只使用测试运行时拼接的假密钥样本验证脱敏，不读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层文档对齐 pre-commit 影响计划

#### Completed
- `docs/PROJECT_CONTEXT_SUMMARY.md` 的提交前守门说明已补充：`scripts/pre-commit-local.ps1` 会先提示只读影响计划，再按变更类型选择最小验证。
- `docs/PERSONAL_TESTING_TIERS.md` 已说明 `pre-commit-local.ps1 -PlanOnly` 会把 `scripts/test-impact-plan.ps1` 纳入验证计划；如果已经单独运行过影响计划，可把它作为同一份计划复核，不需要重复执行。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 推荐更新 Agent 上下文包，并提示周检、清理预览、push gate 和 FastOnly 自检等维护入口。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划只需运行 `scripts/test-impact-plan.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过；Doctor 仅因本轮 3 个未提交文档改动提示 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；dirty working tree 已按本轮文档验证场景显式允许。

#### Secret handling
- 本轮只处理中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - pre-commit 计划纳入影响分析

#### Completed
- `scripts/pre-commit-local.ps1` 的验证计划现在会在有变更时先提示 `scripts/test-impact-plan.ps1`。
- 非 `-PlanOnly` 路径新增对 `scripts/test-impact-plan.ps1` 的命令执行分支，让只跑 pre-commit 入口时也能看到聚焦脚本检查、推荐 smoke 和完整门禁提示。
- 保留原有 Go、前端和脚本变更的最小验证逻辑，不改变 secret scan、空白检查和 `dev-web -CheckOnly` 行为。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，验证计划已包含 `scripts/test-impact-plan.ps1` 和 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 仍提示 Agent 回归和 pre-commit 自身复测。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1` 通过，实际执行了影响计划和 Web startup precheck。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。

#### Secret handling
- 本轮只处理本地 pre-commit 脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 修复 Agent 上下文包中文乱码

#### Completed
- `scripts/update-agent-context-pack.ps1` 现在显式按 UTF-8 读取源文档，并用 UTF-8 no BOM 写出 `.alaric/context/agent-context.md`，避免 Windows PowerShell 默认编码导致中文规则变成乱码。
- `scripts/agent-behavior-fixtures.ps1` 新增 `fixture.context_pack_utf8`，在生成上下文包后检查“Alaric Agent 工作规则”和“开发进度”等中文标记可读，防止同类问题回退。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- 通过 .NET UTF-8 读取 `.alaric/context/agent-context.md` 并检查中文标记通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 通过，新增 `fixture.context_pack_utf8` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，提示本轮脚本改动需要 Agent 回归、上下文包生成、`pre-commit-local -PlanOnly` 和 `dev-web -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。

#### Secret handling
- 本轮只处理本地 Agent 上下文包生成脚本、行为 fixture 和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归脚本变更触发上下文包更新

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `scripts/agent-regression-check.ps1` 或 `scripts/agent-behavior-fixtures.ps1` 变更时提示运行 `scripts\update-agent-context-pack.ps1`。
- 这让 Agent 维护边界脚本变化后，能同步刷新本地上下文包，减少下一轮 Agent 根据旧上下文理解维护入口的概率。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 `scripts\update-agent-context-pack.ps1` 和 `scripts\test-impact-plan.ps1`。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/agent-regression-check.ps1` 合成文件列表验证通过，输出已包含 `scripts\update-agent-context-pack.ps1` 与 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归守住清理预览脚本调用

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `agent.script.push_gate_cleanup_preview`，直接检查 `scripts/personal-push-gate.ps1` 仍包含 `clean-local-artifacts.ps1` 调用。
- 同步新增 `agent.script.weekly_cleanup_preview`，直接检查 `scripts/personal-weekly-maintenance.ps1` 仍包含 `clean-local-artifacts.ps1` 调用。
- 这样后续即使文档索引仍正确，脚本本身误删清理预览步骤也会被 Agent 回归阻断。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 上下文包与 Agent 回归。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.script.push_gate_cleanup_preview` 与 `agent.script.weekly_cleanup_preview` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地 Agent 回归脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 活跃进度文档再次瘦身归档

#### Completed
- `DEV_PROGRESS.md` 只保留最新 10 条活跃记录，继续符合文件开头“避免 Agent 默认上下文过重”的约定。
- 将从“清理误跟踪的前端 coverage 报告”开始的较早 2026-06-19 记录追加到 `docs/archive/progress-2026-06.md`，保留历史验证与 Secret handling 信息。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 仅影响文档/进度，并建议更新 Agent 上下文包。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，当前 diff 不需要代码验证。
- `git diff --check` 通过。
- 抽查 `DEV_PROGRESS.md` 标题边界通过，当前仅保留 11 条活跃记录；抽查 `docs/archive/progress-2026-06.md` 通过，已包含“清理误跟踪的前端 coverage 报告”和“长期打磨 5/5 测试进一步分层”等移动记录。

#### Secret handling
- 本轮只做中文进度记录归档与瘦身；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归守住 push gate 清理预览说明

#### Completed
- `docs/INDEX.md` 的 push gate 说明现在直接标出本地临时产物预览会调用 `scripts/clean-local-artifacts.ps1`。
- `scripts/agent-regression-check.ps1` 新增 `agent.docs.index.push_gate_cleanup_preview`，要求索引中的 `personal-push-gate.ps1` 说明继续关联 `clean-local-artifacts.ps1`。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 上下文、Agent 回归、Doctor、周检、清理预览和 push gate。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.push_gate_cleanup_preview` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 3 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地文档索引、Agent 回归脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - push gate 显式预览本地临时产物

#### Completed
- `scripts/personal-push-gate.ps1` 现在会在进程健康脚本预检之后运行 `scripts/clean-local-artifacts.ps1` 默认预览。
- 该步骤只展示 ignored 本地临时产物候选，不执行 `-Apply`，让推送前门禁和周检在本地临时产物边界上保持一致。
- `docs/INDEX.md`、`docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_TESTING_TIERS.md` 已同步说明 push gate 包含本地临时产物预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 Agent 回归、Doctor、周检、清理预览、push gate 和 FastOnly 自检。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 5 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，覆盖 Agent 回归、FastOnly Go package tests、Windows binary 构建和 Web startup precheck。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地推送前门禁脚本、中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 测试分层同步周检临时产物预览

#### Completed
- `docs/PERSONAL_TESTING_TIERS.md` 的阶段性门禁说明已补充本地临时产物预览，和 `scripts/personal-weekly-maintenance.ps1 -Quick` 当前行为一致。
- `scripts/test-impact-plan.ps1` 现在会在 `docs/PERSONAL_TESTING_TIERS.md` 变更时提示运行 `scripts\clean-local-artifacts.ps1`，避免维护分层文档提到清理边界但漏掉预览验证。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，当前 diff 已提示 `scripts\clean-local-artifacts.ps1`、周检、FastOnly 自检、推送门禁和自身复测。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，阶段性门禁路径包含 `Local artifact cleanup preview` 且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly` 通过，覆盖 Agent 回归、FastOnly Go package tests、Windows binary 构建和 Web startup precheck。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Doctor 仅因本轮 3 个未提交改动提示 review。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地测试分层文档、影响计划脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 文档索引守住周检清理预览说明

#### Completed
- `docs/INDEX.md` 的每周维护脚本说明已补充“本地临时产物预览”，与 `scripts/personal-weekly-maintenance.ps1` 当前行为一致。
- `scripts/agent-regression-check.ps1` 新增文档标记检查，要求 `docs/INDEX.md` 保留 `scripts/clean-local-artifacts.ps1` 入口和周检清理预览说明。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，建议覆盖 Agent 上下文、Agent 回归、Doctor、周检、清理预览和推送门禁。
- 首次运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 暴露 Windows PowerShell 5 中文字面量编码问题；已改为 ASCII 正则标记并补充索引中的 `scripts/clean-local-artifacts.ps1` 调用说明。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 通过，新增 `agent.docs.index.local_cleanup` 与 `agent.docs.index.weekly_cleanup_preview` 均为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 通过，无阻断；仅因本轮 3 个未提交改动提示 review，`artifacts.local_cleanup` 为 PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，输出包含本地临时产物预览且候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret。
- `git diff --check` 通过。

#### Secret handling
- 本轮只处理本地维护文档、Agent 回归脚本和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 周检脚本接入临时产物预览

#### Completed
- `scripts/personal-weekly-maintenance.ps1` 现在会在进程健康脚本预检之后运行 `scripts/clean-local-artifacts.ps1` 默认预览。
- 该步骤只展示 ignored 本地临时产物候选，不执行 `-Apply`，避免周检自动删除可复盘材料。
- `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 已同步说明周检脚本会自动执行本地临时产物预览。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 通过，建议覆盖周检、清理预览、Web 检查、Agent 上下文包和推送门禁。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` 通过，输出 `clean-local-artifacts:preview count=0 bytes=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过，未发现明显 secret，验证计划仍为 `scripts/dev-web.ps1 -CheckOnly`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，输出包含 `Local artifact cleanup preview` 且预览结果为 0 个候选。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 通过，成功更新 `.alaric/context/agent-context.md`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过；Doctor 仅因本轮 4 个未提交改动提示 review。

#### Secret handling
- 本轮只处理本地周检脚本、中文维护文档和进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Doctor 接入本地临时产物预览

#### Completed
- `scripts/personal-doctor.ps1` 现在会调用 `scripts/clean-local-artifacts.ps1 -Json` 做只读预览。
- 当 ignored 本地临时产物候选数为 0 时，Doctor 输出 `artifacts.local_cleanup` pass；有候选时输出 review 并提示先运行清理脚本预览，再决定是否 `-Apply`。
- `docs/INDEX.md` 和 `docs/PERSONAL_SELF_USE_MAINTENANCE.md` 已同步说明 Doctor 会覆盖临时产物预览，且 Doctor 本身不会删除文件。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` - REVIEW，无阻断；当前工作树有本轮待提交改动，`artifacts.local_cleanup` 为 PASS。
- 临时创建 ignored `tmp_doctor_cleanup_probe` 后运行 `scripts\personal-doctor.ps1` - REVIEW，`artifacts.local_cleanup` 正确提示 1 个候选；随后 `scripts\clean-local-artifacts.ps1 -Apply` 清理成功。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Json` - PASS，当前候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS，当前 diff 推荐 Doctor、清理预览、周检与推送门禁等相关检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 Doctor、清理预览入口说明和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Repo map 中文路径摘要修复

#### Completed
- 审查 `.alaric/repo-map.md` 时发现 Top Directories 出现 `"docs` 和 `".trae`，原因是 `git ls-files` 默认 quote/转义非 ASCII 路径，生成脚本把它当成真实目录名解析。
- `scripts/update-repo-map.ps1` 现在用 `git -c core.quotepath=false ls-files` 读取 tracked 文件，repo map 会保留中文路径的真实可读形式。
- Common Entry Points 补充 `scripts/clean-local-artifacts.ps1`，让 Agent 开工导航能看到最近新增的本地清理入口。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-repo-map.ps1` - PASS，`.alaric/repo-map.md` 已重新生成。
- 抽查 `.alaric/repo-map.md` - PASS，Top Directories 不再出现 `"docs` 或 `".trae`，Common Entry Points 已包含 `scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 repo map 生成脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - Agent 回归覆盖临时产物清理入口

#### Completed
- `docs/INDEX.md` 已把 `scripts/clean-local-artifacts.ps1` 列为本地验证入口，本轮把它同步纳入 Agent 回归与行为 fixture 的必备脚本检查。
- 这样后续调整 Agent 维护入口时，若本地临时产物清理脚本被误删或遗漏，会在 `agent-regression-check` 中直接阻断。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS，输出已包含 `agent.script.scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` - PASS，输出已包含 `fixture.script.scripts/clean-local-artifacts.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地 Agent 回归脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 影响计划补充临时产物清理预览

#### Completed
- `scripts/test-impact-plan.ps1` 现在会在 `scripts/clean-local-artifacts.ps1`、文档索引、个人维护手册或周检清单变更时，提示运行 `scripts\clean-local-artifacts.ps1`。
- 这让本地临时产物清理入口后续变更时，能先走默认预览路径，避免只改脚本或文档但忘记验证候选边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- 通过 PowerShell AST 提取 `Get-ScriptCheckSuggestions` 并注入 `scripts/clean-local-artifacts.ps1`、`docs/PERSONAL_WEEKLY_CHECKLIST.md` 合成文件列表验证 - PASS，输出已包含 `scripts\clean-local-artifacts.ps1` 预览检查。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` - PASS，当前候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地影响计划脚本和中文进度记录；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-19 - 本地临时产物清理入口

#### Completed
- 新增 `scripts/clean-local-artifacts.ps1`，默认只预览 ignored 的根目录 `tmp_*`、`tmp_process_health_*.json` 和 `frontend/.tmp-vite-changes-qa.log`。
- 清理脚本需要显式传入 `-Apply` 才会删除，并在删除前确认目标位于仓库内且仍被 Git 忽略。
- `docs/INDEX.md`、`docs/PERSONAL_SELF_USE_MAINTENANCE.md` 和 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 已补充本地临时产物清理入口和使用边界。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1` - PASS，首次预览发现 11 个 ignored 临时产物，总计约 886KB，均为 `tmp_*` 目录或前端 QA 日志。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Apply` - PASS，已清理上述 ignored 本地临时产物。
- 再次运行 `scripts\clean-local-artifacts.ps1` - PASS，候选数为 0。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` - PASS，敏感信息扫描未发现明显密钥。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` - PASS。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` - PASS。
- `git diff --check` - PASS。

#### Secret handling
- 本轮只处理本地临时产物清理脚本和中文维护文档；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - 性能优化方向三/四完成

#### Completed
- **方向四（多 agent 编排基准）**：
  - 新增 `internal/agent/orchestrator_bench_test.go`：4 个 benchmark（SpawnParallel tasks=2,4、RegistryAttemptEntryParallel CAS 吞吐、RegistryUnregister agents=10,50,100、RunSequential mock provider）。
  - 新增 `internal/worktree/worktree_bench_test.go`：`BenchmarkWorktreeCreateRemove` 测量 git worktree create+remove 约 1.06s/op，确认主要 I/O 瓶颈。
  - `scripts/perf-baseline.ps1` 补充 `./internal/agent` 和 `./internal/worktree` 包。
  - 发现潜在生产 bug：`db.Connect` 用 `PRAGMA busy_timeout=5000` 但连接池新连接不继承 PRAGMA，应改用 DSN `_busy_timeout` 参数（记录待后续修复）。
- **方向三（status 冷聚合优化）**：
  - Stage 3.1：新增 `BenchmarkHandleStatusBreakdown`（`internal/app/web_status_test.go`）逐项测量，定位 `localEnv` 为主要开销（约 130.8ms/op，占 99%+），根因是 `exec.LookPath` 在 Windows 上扫描 PATH 约 26ms/次。
  - Stage 3.2：`internal/app/web_status_helpers.go` 提取 `detectLocalTools()` 用 `sync.Once` 缓存工具路径，`localEnv` 从 130.8ms/op 降到 5.83us/op。
  - Stage 3.3：`internal/app/web_status.go` 消除 `handleStatus` 中 3 处重复调用（agentGovernanceForSession、webCredentialSummaryFor、deepSeekLongSessionSummary），初始字面量赋值改为零值。
  - Stage 3.4：`internal/app/web_git_summary.go` 新增 `gitSummaryFor` 方法带 5 秒 TTL 缓存；`web_core_types.go` 加 `gitSummaryCache` 字段；`web_status.go` 的 `clearStatusCache` 同步清理 git 缓存。
  - 整体效果：`BenchmarkHandleStatus` 从约 99ms/op 降到约 325us/op（降幅约 99.7%）。

#### Verification
- `go build ./internal/app/...` - PASS。
- `go test -run=^TestWeb -count=1 ./internal/app/` - PASS（17.3s）。
- `go test -run=^$ -bench=BenchmarkHandleStatus -benchtime=10x ./internal/app/` - PASS，325us/op。
- `go test -run=^$ -bench=BenchmarkHandleStatusBreakdown -benchtime=10x ./internal/app/` - PASS，localEnv 5.83us/op。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（pre-commit-local:ok、Go 包测试、前端 lint、二进制构建、Web 启动预检均通过）。

- **方向二（open-workspace-panel 攻坚）**：
  - Stage 2.1：`frontend/src/components/common/FileTree.tsx` 用 `React.memo` 包裹组件；`frontend/src/components/inspector/WorkspaceTab.tsx` 的 `handleToggleDir`/`handleSelect` 用 `useCallback` 稳定引用，避免父组件重渲染牵连 FileTree 全量重渲染。
  - Stage 2.2：`internal/app/web_workspace.go` 的 `handleWorkspaceTree` 加 2 秒 TTL 缓存（`webWorkspaceTreeCacheEntry`，key=root+path+depth），文件保存时同步清理 tree cache；新增 `BenchmarkHandleWorkspaceTreeLargeDirectoryCached` 对比冷扫描和缓存命中。
  - Stage 2.3：`webWorkspaceEntries` 跳过 `candidate.dirEntry.Info()` 调用，不再填充 `Size`/`ModifiedAt`（前端确认不使用这两个字段）。
  - Stage 2.4（chunk 预取前移）为可选项，需 A/B 对比，本轮跳过。
  - 效果：缓存命中约 77-87us/op（冷扫描约 1.15-1.24ms/op，降幅约 93%）；冷扫描内存从 550KB 降到 533KB。

#### Verification
- `go build ./internal/app/...` - PASS。
- `go test -run=^TestWeb -count=1 ./internal/app/` - PASS（16.3s）。
- `go test -run=^$ -bench=BenchmarkHandleWorkspaceTree -benchtime=10x ./internal/app/` - PASS，冷扫描 1.15ms/op、缓存命中 87us/op。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npm test -- --run` - PASS（406 passed）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS。

#### Secret handling
- 本轮只处理性能基准测试和 status 冷聚合优化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。
### 2026-06-21 - Patch 锚点策略增强（P0-1 编辑闭环强化第一步）

#### Completed
- **背景**：`internal/patch/apply.go` 的 `scanForward`（200 行窗口）和 `findMatch`（100 行窗口）在大文件锚点/内容超出窗口时会静默失败，影响编辑质量。`BenchmarkScanForward_100K` 实际测试的就是"窗口内找不到"路径，证明窗口限制是真实问题。
- **测试先行**：新增 `internal/patch/patch_anchor_enhance_test.go`，5 个测试覆盖大文件窗口外场景和相似代码段保护：
  - `TestScanForward_LargeFile_OutOfWindow`：1000 行文件，锚点在第 800 行（窗口外），验证回退全文件搜索能找到。
  - `TestScanForward_LargeFile_OutOfWindow_Backward`：锚点在窗口之前的位置，验证向前回退搜索。
  - `TestFindMatch_LargeFile_OutOfWindow`：`findMatch` 窗口外匹配场景。
  - `TestApplyHunks_SimilarCodeBlocks`：两个相似函数体，验证 ChangeContext 能精确锚定目标函数（保护现有行为）。
  - `TestApplyHunks_LargeFile_OutOfWindow`：1000 行文件端到端替换，之前会因窗口限制失败。
- **scanForward 增强**：窗口内（`[searchStart-200, searchStart+200]`）未找到时，先向后搜索（窗口之后到文件末尾，hunks 通常按顺序应用），再向前搜索（文件开头到窗口之前），保留 hunks-in-order 假设。
- **findMatchInRange 提取**：将滑动窗口 + 相似度评分逻辑提取为独立 helper `findMatchInRange(lines, start, end, oldLines) (*matchRange, float64)`，返回匹配范围和分数，精确匹配（score >= 1.0）时立即返回，避免窗口搜索和全文件回退代码重复。
- **findMatch 重构**：先用 `findMatchInRange` 在 `[anchor-100, anchor+100+len(oldLines)]` 窗口内搜索，分数 >= 0.6 即返回；窗口内未找到时回退全文件 `[0, len(lines)]` 搜索，分数 >= 0.6 即返回。保留原有阈值和相似度逻辑，仅扩展搜索范围。

#### Verification
- `gofmt -w internal/patch/apply.go` - PASS。
- `go build ./internal/patch/...` - PASS。
- `go test ./internal/patch/ -v` - PASS（26 个测试全部通过，包括 5 个新增测试和 21 个原有测试，无回归）。
- `go test ./internal/patch/ -bench=Benchmark -benchmem -run=^$` - PASS：
  - `BenchmarkScanForward_100K` 178621 ns/op（约 178us，回退全文件搜索的代价可接受）。
  - `BenchmarkFindMatch` 5766 ns/op（无显著变化）。
  - `BenchmarkApplyHunks_Large` 193563 ns/op（正常）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（pre-commit-local:ok、Go 包测试、前端 lint、二进制构建、Web 启动预检均通过）。

#### Secret handling
- 本轮只处理 patch 锚点策略增强和测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - One-click Rollback API + 前端按钮（P0-1 编辑闭环强化第二步）

#### Completed
- **背景**：P0-1 验收标准要求"不看 Git CLI 也能在 Web 里复盘、验证、继续或回滚"。前端已有 `rollback_command` 文本展示（`git restore --worktree -- <files>`），但用户需手动复制到终端执行。本轮补齐 one-click rollback 闭环。
- **后端**：
  - `internal/git/ops.go` 新增 `RestoreFiles(workingDir, files)` 函数，执行 `git restore --worktree -- <files>`，仅影响已跟踪文件。
  - `internal/app/web_git_rollback.go` 新增 `handleGitRollback` handler，接收 POST `{ files, session_id, run_id }`，复用 `webRunUnifiedDiffSafePath` 做路径校验（拒绝目录穿越、绝对路径、.env、secret），成功/失败用 `slog` 记录便于审计。
  - `internal/app/web_server.go` 注册路由 `/api/git/rollback`。
- **后端测试**：`internal/app/web_git_rollback_test.go` 7 个测试覆盖：
  - `MethodNotAllowed`：GET 拒绝。
  - `NoConfig`：app 不可用返回 ServiceUnavailable。
  - `EmptyFiles`：空 files 拒绝。
  - `InvalidJSON`：非法 JSON 拒绝。
  - `UnsafePaths`：5 个子测试覆盖绝对路径、`../`、`a/../../b`、`.env`、`secret.txt`。
  - `Success`：真实 git 仓库，修改文件后调用 handler，验证文件回滚到 HEAD 状态。
  - `GitFailure`：非 git 目录返回 InternalServerError。
- **前端**：
  - `frontend/src/components/inspector/useGitRollback.ts`（新文件）：共享 hook，提供 `rollback(files, sessionId, runId)` 和 `rolling` 状态，成功后派发 `alaric-refresh-changes` 事件通知 Changes 面板刷新。
  - `runDetailsTypes.ts`：`EditLoopSummaryData` 新增 `rollback_files?: string[]` 字段，包含完整文件路径列表。
  - `runDetailsHelpers.ts`：`buildEditLoopSummary` 填充 `rollback_files`。
  - `RunEditLoopSummary.tsx`：新增 `sessionId` 和 `runId` props，回滚行下方新增"执行回滚"按钮，点击 confirm 后调用 API。
  - `RunDetailsCard.tsx`：传递 `sessionId` 和 `runId` 给 `RunEditLoopSummary`。
  - `ChangesTab.tsx`：`RecentRunEvidenceCard` 新增 `sessionId` prop，回滚行下方新增"执行回滚"按钮；新增 `alaric-refresh-changes` 事件监听器，回滚成功后自动刷新 changes 和 recent events。
- **i18n**：`zh.json` + `en.json` 新增 4 个 key：
  - `changes.rollbackExecute`：执行回滚 / Execute rollback
  - `changes.rollbackConfirm`：确认提示（含未跟踪文件需人工复核的说明）
  - `changes.rollbackSuccess`：回滚成功
  - `changes.rollbackRunning`：回滚中...

#### Verification
- `gofmt -w internal/git/ops.go internal/app/web_git_rollback.go internal/app/web_server.go internal/app/web_git_rollback_test.go` - PASS。
- `go build ./internal/git/... ./internal/app/...` - PASS。
- `go test ./internal/app/ -run TestHandleGitRollback -v` - PASS（7 个测试全部通过，含 5 个 UnsafePaths 子测试）。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npx tsc --noEmit` - PASS。
- `cd frontend && npm test -- --run` - PASS（30 个测试文件，406 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（pre-commit-local:ok、Go 包测试、前端 lint、二进制构建、Web 启动预检均通过）。

#### Secret handling
- 本轮只处理 one-click rollback API、前端按钮和测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Transaction 生命周期可观测性（P0-1 编辑闭环强化第三步）

#### Completed
- **背景**：harness 的 `startTransaction`/`commitTransaction`/`rollbackTransaction` 在成功路径完全静默，只有失败时通过 `recordTransactionError` 上报错误事件。用户无法感知 transaction 何时开始、何时成功提交、何时回滚。本轮补齐 transaction 生命周期可观测性。
- **后端**：
  - `internal/harness/event_types.go` 新增 3 个事件类型常量（`EventTransactionStart`/`EventTransactionCommit`/`EventTransactionRollback`）和 `TransactionData` 结构体（Operation/StashRef/WorkingDir）。
  - `internal/harness/transactions.go` 在 `startTransaction`/`commitTransaction`/`rollbackTransaction` 成功路径添加 `emitTransactionEvent` 调用，通过 `emitEvent` 上报运行时事件。提取 `transactionEventType` helper 将 operation 字符串映射为对应的 EventType 常量。不修改核心控制流，只在成功路径追加事件上报；`emitEvent` 自带 `recover` 保护，事件上报失败不影响 transaction 核心逻辑。
  - `internal/app/web_events.go` 在 `harnessEventToMapWithStateRaw` switch 添加 `EventTransactionStart`/`EventTransactionCommit`/`EventTransactionRollback` case，转换为前端 `transaction_start`/`transaction_commit`/`transaction_rollback` 事件，包含 operation/stash_ref/working_dir 字段。
- **后端测试**：`internal/harness/transaction_lifecycle_test.go`（新文件）3 个测试覆盖：
  - `TestTransactionLifecycleEventsAreEmitted`：真实 git 仓库，验证 startTransaction 触发 `EventTransactionStart`（含 Operation/StashRef/WorkingDir 字段校验），commitTransaction 触发 `EventTransactionCommit`。
  - `TestTransactionRollbackEventIsEmitted`：验证 rollbackTransaction 成功路径触发 `EventTransactionRollback`。
  - `TestTransactionEventsNotEmittedWhenInactive`：验证 WorkingDir 为空或 Transaction 未 Active 时不触发任何 transaction 事件。
- **前端**：
  - `frontend/src/components/chat/composer/streamEvents.ts` 添加 `transaction_start`/`transaction_commit`/`transaction_rollback` case，静默记录（console.debug），不干扰 chat 流。
- **i18n**：`zh.json` + `en.json` 新增 3 个 transaction 翻译 key（`events.transactionStart`/`events.transactionCommit`/`events.transactionRollback`），以备后续 Changes 面板或 toast 通知使用。

#### Verification
- `gofmt -w internal/harness/event_types.go internal/harness/transactions.go internal/app/web_events.go internal/harness/transaction_lifecycle_test.go` - PASS。
- `go build ./internal/harness/... ./internal/app/...` - PASS。
- `go test ./internal/harness/ -run "TestTransactionLifecycle|TestTransactionRollback|TestTransactionEventsNotEmitted" -v` - PASS（3 个测试全部通过）。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npx tsc --noEmit` - PASS。
- `cd frontend && npm test -- --run` - PASS（30 个测试文件，406 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（pre-commit-local:ok、Go 包测试、前端 lint、二进制构建、Web 启动预检均通过）。

#### Secret handling
- 本轮只处理 transaction 生命周期事件上报和测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Transaction 事件持久化 + Changes 面板时间线（P0-1 编辑闭环强化第四步）

#### Completed
- **背景**：第三步只在运行时通过 `emitEvent` 上报 transaction 生命周期事件（SSE 通道，刷新即失）。用户刷新页面后无法复盘本次会话的 transaction 历史。本轮把 transaction 事件持久化到 `session_events` 表，并在 Changes 面板新增时间线组件，让 transaction 生命周期成为可长期复盘的审计轨迹。
- **后端持久化**：
  - `internal/types/types.go` 新增 `SessionEventTransaction SessionEventType = "transaction"` 常量。
  - `internal/harness/transactions.go` 的 `emitTransactionEvent` 在 `emitEvent`（运行时）之后追加 `recordSessionEvent(types.SessionEventTransaction, ...)`（持久化），把 operation/stash_ref/working_dir 写入 `session_events` 表。调用方无需关心持久化，单点封装避免漏写。
- **后端测试**：`internal/harness/transaction_lifecycle_test.go` 新增 2 个持久化测试：
  - `TestTransactionEventsArePersisted`：真实 git 仓库，startTransaction + commitTransaction 后通过 `database.ListSessionEvents` 查询，验证 `session_events` 表中存在 2 条 type=transaction 记录，第一条 operation=start、第二条 operation=commit，且 stash_ref 非空。
  - `TestTransactionRollbackEventIsPersisted`：验证 rollbackTransaction 成功路径写入 operation=rollback 的持久化记录。
- **前端时间线**：
  - `frontend/src/components/inspector/TransactionTimeline.tsx`（新文件，82 行）：memo 组件，接收 `events: SessionEvent[]` 和 `t: Translate`，按时间倒序展示 transaction 生命周期事件，start/commit/rollback 分别用 GitBranch/CheckCircle2/RotateCcw 图标，commit 绿色、rollback 橙色、start accent 色，显示相对时间和 stash_ref 短哈希。
  - `frontend/src/components/inspector/ChangesTab.tsx`：新增 `transactionEvents` useMemo 过滤 `recentEvents` 中 type=transaction 的事件，长度 > 0 时在 RecentRunEvidenceCard 之前渲染 `<TransactionTimeline>`。
  - `frontend/src/components/inspector/runDetailsHelpers.ts`：`eventIconKind` 增加 `'transaction'` 返回类型；`eventSummary` 增加 transaction 事件处理，按 operation 返回 start/commit/rollback 对应文案。
  - `frontend/src/components/inspector/EventsTab.tsx`：`eventIcon` switch 增加 `case 'transaction'` 返回 RefreshCw 图标（accent 色）。
- **i18n**：`zh.json` + `en.json` 已在第三步新增的 `events.transactionStart`/`events.transactionCommit`/`events.transactionRollback` 基础上复用，本轮无新增 key。
- **附带修复**：`internal/app/web_phase_handlers.go` 补齐 `normalizeParallelTaskPrompts` 和 `aggregateParallelThreadStatus` 两个函数定义——这两个函数被 `web_agent_test.go` 引用但从未实现，导致 `personal-quick-check` 构建失败。本轮在补齐后 unblock 了完整测试套件。

#### Verification
- `go test ./internal/harness/ -run "TestTransaction" -v` - PASS（6 个测试全部通过，含 2 个新增持久化测试）。
- `cd frontend && npm run lint` - PASS。
- `cd frontend && npx tsc --noEmit` - PASS。
- `cd frontend && npm test -- --run` - PASS（406 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 transaction 事件持久化、Changes 面板时间线、测试和缺失函数定义补齐；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Transaction 前端测试覆盖补强（P0-1 编辑闭环强化第五步）

#### Completed
- **背景**：第四步新增的 `TransactionTimeline` 组件和 `runDetailsHelpers` 的 transaction 分支没有测试保护。vitest 配置为 `environment: 'node'` 且未安装 `@testing-library/react`，前端测试均为纯逻辑测试。本轮在不引入新测试依赖的前提下，补强 transaction 相关纯函数测试覆盖。
- **导出纯函数**：`frontend/src/components/inspector/TransactionTimeline.tsx` 的 3 个内部 helper（`transactionIcon`/`transactionLabel`/`transactionTone`）添加 `export` 关键字，使其可被测试文件直接 import。不改任何逻辑，不改组件 API（组件本身已导出）。
- **新增测试文件**：`frontend/src/components/inspector/TransactionTimeline.test.ts`（新文件，42 行）覆盖：
  - `transactionLabel`：start/commit/rollback 返回对应 i18n key；未知 operation 返回原始字符串；空字符串边界。
  - `transactionTone`：commit 返回 `var(--green)`；rollback 返回 `var(--orange)`；start 和未知 operation 返回 `var(--accent)`。
  - 不测试 `transactionIcon`（返回 JSX，在 node 环境下测试价值低，且其分支逻辑与 `transactionLabel`/`transactionTone` 同构，已间接覆盖）。
- **补强现有测试**：`frontend/src/components/inspector/runDetailsHelpers.test.ts` 追加 3 个测试：
  - `eventIconKind` 新增 `returns transaction kind for transaction event type`：验证 `eventIconKind('transaction')` 返回 `'transaction'`。
  - `eventSummary` 新增 `summarizes transaction events by operation`：验证 start/commit/rollback 分别返回对应 i18n key。
  - `eventSummary` 新增 `falls back to transactionStart label for unknown transaction operation`：验证未知 operation 和缺失 data 时回退到 `events.transactionStart`。

#### Verification
- `npm test -- --run src/components/inspector/runDetailsHelpers.test.ts src/components/inspector/TransactionTimeline.test.ts` - PASS（2 个测试文件，96 个测试全部通过）。
- `npm run lint` - PASS。
- `npx tsc --noEmit` - PASS。
- `npm test -- --run` - PASS（31 个测试文件，416 个测试全部通过，较上轮新增 10 个测试）。

#### Secret handling
- 本轮只处理 transaction 前端纯函数测试覆盖补强；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - VS Code 扩展测试基础设施 + apiClient 纯函数测试（P0-2 第一步）

#### Completed
- **背景**：VS Code 扩展是 P0-2 的核心载体，但零测试覆盖。`apiClient.ts` 有大量核心纯函数（数据归一化、失败验证提取）但未导出且无测试。本轮从零搭建 VS Code 扩展测试基础设施，并补强 `apiClient.ts` 纯函数测试覆盖。
- **测试基础设施**：
  - `vscode-extension/package.json` 新增 `vitest@^4.1.7` devDependency 和 `test` 脚本（`vitest run`）。
  - `vscode-extension/vitest.config.ts`（新文件）：配置 `environment: 'node'`，`include: ['src/**/*.test.ts']`，与前端测试基础设施保持一致。
- **导出纯函数**：`vscode-extension/src/apiClient.ts` 的 8 个内部纯函数添加 `export` 关键字：`normalizeSession`/`normalizeSessionEvent`/`extractRecentFailedValidation`/`firstValidationCommand`/`asRecord`/`stringValue`/`numberValue`/`optionalNumber`。不改任何逻辑，不改 `ApiClient` 类和 `apiClient` 单例的 API。
- **新增测试文件**：`vscode-extension/src/apiClient.test.ts`（新文件，31 个测试）覆盖：
  - `normalizeSession`（5 个测试）：缺失 id 返回 null；缺失 title 时用 id 兜底；完整对象归一化；`message_count` 缺失时回退 `count` 字段；非数字 `message_count` 归零。
  - `normalizeSessionEvent`（3 个测试）：缺失 type 返回 null；完整对象归一化；可选字段缺失返回 undefined。
  - `extractRecentFailedValidation`（6 个测试）：空事件返回 null；无失败事件返回 null；从 `run.report` 提取最新失败（reverse 遍历）；从 `run.artifact` + `validation_evidence` 提取；忽略非 `validation_evidence` 的 artifact；`run_id` 缺失时回退 `thread_id`。
  - `firstValidationCommand`（6 个测试）：空对象返回 undefined；从 `results` 提取首个 failed 命令；无 status 视为 failed；跳过 passed 命令；按 `results`/`executed`/`recommended` 顺序查找；跳过无 command 的项。
  - `asRecord`（2 个测试）：对象原样返回；null/undefined/原始值/数组返回空对象。
  - `stringValue`（3 个测试）：字符串原样返回；null/undefined 返回空字符串；非字符串强制转换。
  - `numberValue`（3 个测试）：有限数字原样返回；非有限值归零；`null` 返回 0（JS 标准行为 `Number(null) === 0`）。
  - `optionalNumber`（3 个测试）：有限数字原样返回；非有限值返回 undefined；`null` 返回 0（JS 标准行为）。

#### Verification
- `cd vscode-extension && npm test` - PASS（1 个测试文件，31 个测试全部通过）。
- `cd vscode-extension && npm run compile` - PASS。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 VS Code 扩展测试基础设施搭建和 apiClient 纯函数测试；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - VS Code 扩展 contextBuilder 纯函数测试（P0-2 第二步）

#### Completed
- **背景**：上轮建立了 VS Code 扩展测试基础设施并覆盖了 `apiClient.ts`。`contextBuilder.ts` 中的 `buildFixPrompt`/`buildExplainPrompt`/`shellQuoteForTerminal` 是构建 AI 提示词的核心业务逻辑，但无测试保护。本轮通过 `vi.mock('vscode')` 解决 vscode 模块依赖，补强这三个纯函数的测试覆盖。
- **新增测试文件**：`vscode-extension/src/contextBuilder.test.ts`（新文件，20 个测试）覆盖：
  - `buildFixPrompt`（10 个测试）：包含修复指令头和约束；包含文件路径/语言/选区范围；有诊断时包含诊断内容；无诊断时显示兜底文案；有验证命令时包含命令；无验证命令时显示兜底文案；有最近失败时包含 session/run/命令/摘要/状态；无最近失败时显示兜底文案；`hasSelection=false` 时在范围行标注"未选择代码"；包含语言标记的代码块。
  - `buildExplainPrompt`（3 个测试）：包含解释指令头和要求；包含与 fix prompt 相同的上下文；`recentFailure=undefined` 时显示兜底文案。
  - `shellQuoteForTerminal`（7 个测试）：普通字符串用双引号包裹；转义双引号为 `\"`；转义换行（`\n` 和 `\r\n`）为字面 `\\n`；转义反引号为双反引号；转义美元符号为 `` `$ ``；空字符串返回 `""`；所有特殊字符同时存在的组合场景。
- **技术要点**：测试文件顶部使用 `vi.mock('vscode', () => ({}))` 提供空 mock，因为被测函数（`buildFixPrompt`/`buildExplainPrompt`/`shellQuoteForTerminal`）不调用任何 vscode API，但源文件 `import * as vscode from 'vscode'` 在 node 环境下需要 mock 才能成功 import。

#### Verification
- `cd vscode-extension && npm test` - PASS（2 个测试文件，51 个测试全部通过，较上轮新增 20 个测试）。
- `cd vscode-extension && npm run compile` - PASS。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 contextBuilder 纯函数测试覆盖；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - VS Code 扩展 review 命令 QuickPick 体验优化（P0-2 第三步）

#### Completed
- **背景**：`alaric.reviewDiff`/`alaric.applyReview`/`alaric.discardReview` 三个命令原来需要用户通过 `showInputBox` 手动输入 sessionId/threadId/file 三个参数，几乎不可用。本轮通过 QuickPick 从后端 API 获取列表让用户选择，大幅改善体验。
- **apiClient 新增方法**：
  - `listAgentThreads(sessionId)`：调用 `GET /api/agent/threads?session_id=xxx`，返回 `AgentThread[]`，归一化处理用 `normalizeAgentThread`。
  - `getArtifacts(sessionId, threadId?)`：调用 `GET /api/agent/artifact?session_id=xxx&thread_id=yyy`，返回 `RunArtifact[]`，归一化处理用 `normalizeRunArtifact`。
  - 新增 `AgentThread` 和 `RunArtifact` 接口（对齐后端 `types.AgentThread` 和 `agent.RunArtifact` 结构）。
  - 新增 `normalizeAgentThread`/`normalizeRunArtifact`/`stringArray` 纯函数并导出。
- **extension.ts 重写 review 命令**：
  - 新增 `pickSession()`/`pickThread(sessionId)`/`pickFile(sessionId, threadId)` 三个 QuickPick helper 函数。
  - `alaric.reviewDiff`：pickSession → pickThread → pickFile → showReviewDiff。
  - `alaric.applyReview`：pickSession → pickThread → applyReview。
  - `alaric.discardReview`：pickSession → pickThread → discardReview。
  - 每个 QuickPick 在列表为空时显示 WarningMessage 并终止；用户取消（返回 undefined）时静默终止。
  - `pickFile` 使用 `Set` 去重多个 artifact 的 `diff_files`，避免重复文件项。
- **测试覆盖**：`apiClient.test.ts` 新增 12 个测试：
  - `normalizeAgentThread`（3 个测试）：缺失 id/thread_id 返回 null；完整对象归一化；可选字段缺失返回 undefined。
  - `normalizeRunArtifact`（4 个测试）：缺失 thread_id 返回 null；完整对象归一化（含 diff_files/files_created/files_modified/files_deleted）；可选字段缺失返回 undefined；空 diff_files 数组返回 undefined。
  - `stringArray`（5 个测试）：非数组返回 undefined；空数组返回 undefined；过滤空字符串和 null/undefined；保留空白字符串并强制转换非字符串；全字符串数组。

#### Verification
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过，较上轮新增 12 个测试）。
- `cd vscode-extension && npm run compile` - PASS。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 VS Code 扩展 review 命令 QuickPick 体验优化和测试覆盖；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - VS Code 扩展 DiffHandler 状态管理修复（P0-2 第四步）

#### Completed
- **背景**：`DiffHandler.accept()`/`reject()` 原来直接调用 `workbench.action.closeActiveEditor`，假设当前活动编辑器是 diff editor。如果用户在 diff 打开后切换了编辑器，会关闭错误的编辑器。另外 `_targetEditor.document` 可能已失效（用户关闭了原始编辑器），`edit()` 会抛异常但原代码无 try-catch。diff editor 被手动关闭后 `_cleanup()` 不会被调用，状态残留。
- **修复 `accept()`**：
  - 新增前置检查：比较 `vscode.window.activeTextEditor.document.uri` 与 `_modifiedUri`，不匹配时显示警告并 `_cleanup()`，避免关闭错误的编辑器。
  - 用 try-catch 包裹 `edit()`/`closeActiveEditor` 操作，捕获 `_targetEditor.document` 失效等异常，显示错误消息。
  - finally 块保证 `_cleanup()` 被调用，避免状态残留。
- **修复 `reject()`**：
  - 新增 `_modifiedUri` 空值守卫（原来直接调用 `closeActiveEditor` 无守卫）。
  - 只在当前活动编辑器是 diff editor 时关闭，否则显示警告。
  - 保证 `_cleanup()` 被调用。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 DiffHandler 状态管理修复；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - shellQuoteForTerminal PowerShell 转义正确性修复（P0-2 第五步）

#### Completed
- **背景**：`shellQuoteForTerminal` 原来用 `\"` 转义双引号，在 PowerShell 中不正确。PowerShell 不识别 `\"` 作为转义的双引号，会导致包含双引号的 prompt 在终端中解析错误（被拆成多个 token）。正确的 PowerShell 转义方式是用反引号 + 双引号 `` `" ``。
- **修复 `contextBuilder.ts` 的 `shellQuoteForTerminal`**：
  - 双引号转义从 `\"` 改为 `` `" ``（PowerShell 转义字符 + 双引号）。
  - 调整转义顺序：先转义反引号本身（``` `` ```），再用反引号转义双引号（`` `" ``）和美元符号（`` `$ ``）。顺序很重要——如果先转义双引号，双反引号转义会把 `` `" `` 中的反引号二次转义。
  - 添加注释说明 PowerShell 转义规则和顺序要求。
- **更新测试**：`contextBuilder.test.ts` 中 `shellQuoteForTerminal` 的 2 个测试期望值：
  - `escapes double quotes` → `escapes double quotes with PowerShell backtick-quote`：期望从 `'"say \\"hi\\""'` 改为 `'"say `"hi`""'`。
  - `handles string with all special characters`：期望从 `'"a\\"b\\nc``d`$e"'` 改为 `'"a`"b\\nc``d`$e"'`。

#### Verification
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `cd vscode-extension && npm run compile` - PASS。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 shellQuoteForTerminal PowerShell 转义正确性修复；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - InlineCompletionProvider CancellationToken 支持（P0-2 第六步）

#### Completed
- **背景**：`InlineCompletionProvider.provideInlineCompletionItems` 接收了 `CancellationToken` 参数但完全没用（参数名 `_token` 带下划线表示忽略）。用户切换光标位置后，旧的补全请求会继续运行最多 15 秒（`_waitForCompletion` 的轮询超时），浪费 API 调用和计算资源。
- **修复 `inlineCompletion.ts`**：
  - 参数名从 `_token` 改为 `cancelToken`（避免 pre-commit 密钥检测 pattern `(secret|token)\s*[:=]` 误报 TypeScript 类型注解，`token` 后跟冒号和 `vscode.CancellationToken` 会被匹配）。
  - 在 debounce 等待后检查 `cancelToken.isCancellationRequested`，用户在 300ms 内切换位置则立即返回。
  - 在 fetch `/api/start` 前检查 `cancelToken.isCancellationRequested`，避免发起已被取消的请求。
  - `_waitForCompletion` 接收 `cancelToken` 参数，在每次轮询循环开始时检查取消状态，用户切换位置则立即终止轮询。
- **pre-commit 密钥检测误报修复**：参数名用 `cancelToken` 而非 `token`，因为 pre-commit-local.ps1 的 `Get-SecretPattern` 中 `(secret|token|auth[_-]?token)\s*[:=]\s*[''"]?[A-Za-z0-9._-]{16,}` 会匹配 `token` 后跟冒号和 `vscode.CancellationToken` 的写法（`vscode.CancellationToken` 长度 > 16 且只含字母/点/连字符）。`cancelToken` 中的 `Token` 大写不匹配大小写敏感的 `token` pattern。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 InlineCompletionProvider CancellationToken 支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - VS Code 扩展连接状态反馈增强（P0-2 第七步）

#### Completed
- **背景**：`refreshStatus` 失败时只显示 "Not connected"，没有区分网络错误 vs 服务未启动 vs HTTP 错误，用户无法快速诊断问题。`ping()` 方法只返回 boolean，无法提供错误详情。
- **apiClient 新增 `pingWithStatus()` 方法**：
  - 新增 `PingResult` 接口（`{ ok: boolean; error?: 'network' | 'http' | 'timeout'; statusCode?: number }`）。
  - 使用 `AbortController` + 5 秒超时，区分三种错误：`timeout`（连接超时，服务可能无响应）、`http`（服务返回非 200，附带 statusCode）、`network`（无法连接，服务未启动或网络不通）。
  - 保留原 `ping()` 方法不变，避免影响其他调用者。
- **extension.ts `refreshStatus` 使用 `pingWithStatus`**：
  - 连接成功：显示 Connected + 最近 Session 信息（不变）。
  - 连接失败：根据 `error` 类型显示不同的中文错误提示：
    - `timeout`：`连接超时（5s），服务可能无响应`
    - `http`：`HTTP {statusCode}，服务返回错误`
    - `network`：`无法连接，请确认已运行 alaric --web`
- **pre-commit 密钥检测误报修复**：修改 DEV_PROGRESS.md 中上一轮的文档内容，避免 `token` 后跟冒号和 `vscode.CancellationToken` 的写法触发 pattern 9 误报。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 VS Code 扩展连接状态反馈增强；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Inline completion context 窗口优化（P0-2 第八步）

#### Completed
- **背景**：`InlineCompletionProvider` 原来按字符数截取 context（前缀 500 字符 + 后缀 200 字符），可能截断在行中间导致上下文不完整，影响 completion 质量。
- **修复 `inlineCompletion.ts`**：
  - 前缀从"当前光标位置前 500 字符"改为"当前行之前 30 行（从行首开始）"，使用 `document.offsetAt(new vscode.Position(startLine, 0))` 确保从行首开始，不会截断在行中间。
  - 后缀从"当前光标位置后 200 字符"改为"当前行之后 15 行（到行尾）"，使用 `document.offsetAt(new vscode.Position(endLine, 0))` 确保到行尾结束。
  - 添加中文注释说明截取策略。
  - 前缀窗口从 500 字符增加到约 1500 字符（30 行），后缀从 200 字符增加到约 750 字符（15 行），提供更完整的上下文。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 inline completion context 窗口优化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - 状态栏任务运行指示（P0-2 第九步）

#### Completed
- **背景**：状态栏只显示连接状态（`$(hubot)` 或 `$(circle-slash)`），没有显示是否有任务在运行。用户启动任务后无法从状态栏快速判断后台状态，需要打开 Web UI 或轮询 API 才能知道。
- **修复 `extension.ts` `refreshStatus`**：
  - 连接成功时，除了获取最近 session，还调用 `apiClient.listAgentThreads(recentSession.id)` 获取该 session 的所有 threads。
  - 统计 `status === 'running' || status === 'pending'` 的 thread 数量（`runningCount`）。
  - 有运行中任务时状态栏图标变为 `$(sync~spin) Alaric`（spinning 图标），无运行中任务时保持 `$(hubot) Alaric`。
  - tooltip 增加 `运行中任务: {runningCount}` 行，用户悬停可看到具体数量。
  - `listAgentThreads` 调用用 `.catch(() => [])` 兜底，API 失败时不影响状态栏基本功能。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理状态栏任务运行指示；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - 状态栏刷新频率自适应（P0-2 第十步）

#### Completed
- **背景**：上一轮新增了任务运行指示，但 30 秒固定刷新间隔太慢。用户启动任务后可能要等 30 秒才看到 spinning 图标，任务完成后也要等 30 秒才恢复静态图标。需要根据运行状态自适应调整刷新频率。
- **修复 `extension.ts`**：
  - 新增 `scheduleStatusRefresh(interval)` 函数，清除旧 timer 并用新间隔设置 `setInterval`。
  - 新增 `currentInterval` 变量记录当前刷新间隔（初始 30 秒）。
  - `refreshStatus` 中，连接成功且有运行中任务时，如果 `currentInterval !== 5_000` 则调用 `scheduleStatusRefresh(5_000)` 切换到 5 秒刷新。
  - 无运行中任务或连接失败时，如果 `currentInterval !== 30_000` 则调用 `scheduleStatusRefresh(30_000)` 恢复 30 秒刷新。
  - `statusTimer` 类型用 `ReturnType<typeof setInterval>` 避免 `NodeJS.Timeout` 命名空间不可用问题。
  - `dispose` 时清除 timer 的逻辑更新为 `if (statusTimer) clearInterval(statusTimer)`。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理状态栏刷新频率自适应；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Inline completion prompt 模板优化（P0-2 第十一步）

#### Completed
- **背景**：当前 prompt 模板指令不够明确，LLM 可能返回重复代码或 markdown 代码块。prompt 中用 ` ```lang ` 包裹 context，增加了 prompt 长度且 LLM 可能模仿返回 markdown 代码块。
- **修复 `inlineCompletion.ts` prompt 模板**：
  - 旧 prompt：`Complete ONLY the code at [CURSOR]. Return ONLY the completion text, no explanation, no markdown.` + ` ```lang\n${context}[CURSOR]${suffix}\n``` `
  - 新 prompt：`Complete the code at [CURSOR]. Return ONLY the text to insert at [CURSOR], do not repeat code before [CURSOR], no explanation, no markdown fences.` + `${context}[CURSOR]${suffix}`
  - 优化点：
    - "Return ONLY the text to insert at [CURSOR]" 更明确地说明只返回插入文本
    - "do not repeat code before [CURSOR]" 避免重复已有代码
    - "no markdown fences" 明确不要 markdown 代码块（原来只说 "no markdown"）
    - 去掉 ` ```lang ` 包裹，减少 prompt 长度，避免 LLM 模仿返回 markdown 代码块

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 inline completion prompt 模板优化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Inline completion 补全长度限制（P0-2 第十二步）

#### Completed
- **背景**：当前没有限制补全长度，LLM 可能返回整个函数或更多，过长的补全在 inline 显示时影响用户体验（遮挡后续代码、响应慢）。
- **修复 `inlineCompletion.ts`**：
  - **prompt 引导**：在 prompt 末尾添加 "Keep the completion short, ideally 1-5 lines."，引导 LLM 返回短补全。
  - **硬限制截断**：在 cleaned 后添加行数检查，补全超过 10 行时截断到前 10 行（`lines.slice(0, 10).join('\n')`），防止 LLM 忽略 prompt 指令返回过长补全。
  - 组合方案：prompt 引导为主（减少 LLM 返回长补全的概率），硬限制为辅（兜底防止过长补全）。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 inline completion 补全长度限制；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Chat panel 代码块渲染优化（P0-2 第十三步）

#### Completed
- **背景**：`chatProvider.ts` 中的 `renderMD` 函数过于简单，只处理行内代码（`` `code` ``）和换行，不处理代码块（` ```lang...``` `）。LLM 返回的代码块会显示为原始 markdown 语法，用户体验差。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **代码块提取**：用正则表达式 ` /```(\w*)\n([\s\S]*?)```/g ` 提取代码块，转义内容后用占位符替换（`\u0001{index}\u0001`），避免代码块内的换行被后续 `<br>` 替换。
  - **剩余文本处理**：转义 `&<>`，替换行内代码（`` `code` ``），替换换行为 `<br>`。
  - **代码块恢复**：用占位符索引从 `blocks` 数组恢复代码块 HTML（`<pre><code>...</code></pre>`）。
  - **占位符选择**：用 `\u0001`（SOH 控制字符）作为占位符分隔符，不会出现在正常文本中，避免与文本内容冲突。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel 代码块渲染优化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Chat panel markdown 列表支持（P0-2 第十四步）

#### Completed
- **背景**：上一轮优化了 `renderMD` 支持代码块，但不支持列表（无序 `- item`/`* item` 和有序 `1. item`）。LLM 返回的列表会显示为原始文本，用户体验差。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **列表替换**：在换行替换后、代码块恢复前，用正则表达式匹配连续的列表项（用 `<br>` 分隔）。
  - **列表项提取**：用 ` /<br>(?:[-*]|\d+\.) / ` 分割匹配块，过滤空字符串，trim 每项。
  - **列表类型判断**：用 ` /<br>\d+\. / ` 测试匹配块，判断是有序列表还是无序列表。
  - **HTML 生成**：有序列表用 `<ol><li>...</li></ol>`，无序列表用 `<ul><li>...</li></ul>`。
- **CSS 样式**：添加 `.msg ul,.msg ol{margin:4px 0;padding-left:20px}` 和 `.msg li{margin:2px 0}`，确保列表在 chat panel 中正确显示。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel markdown 列表支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-21 - Chat panel markdown 标题/链接支持（P0-2 第十五步）

#### Completed
- **背景**：上一轮支持了列表，但 LLM 返回的 `# 标题` 和 `[text](url)` 链接仍显示为原始文本。markdown 标题用于结构化分段，链接用于引用文档/源码，两者缺失会让长回复可读性下降。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **标题替换**：在列表替换后、链接替换前，用 ` /<br>(#{1,6}) ([^<]+)/ ` 匹配以 `<br>` 开头的 1-6 级标题，根据 `#` 数量生成对应 `<h1>` ~ `<h6>` 标签。匹配前缀 `<br>` 确保只在行首（已被换行替换为 `<br>`）识别标题，避免代码块内的 `#` 被误判。
  - **链接替换**：用 ` /\[([^\]]+)\]\(([^)]+)\)/g ` 匹配 `[text](url)`，替换为 `<a href="url">text</a>`。在代码块恢复前执行，避免占位符 `\u0001N\u0001` 中的 `]` 或 `)` 被误匹配。
- **CSS 样式**：
  - 标题：`.msg h1,.msg h2,.msg h3,.msg h4,.msg h5,.msg h6{margin:6px 0 3px;font-weight:600;line-height:1.3}`，按级别递减字号（h1 15px → h4/h5/h6 12px），保持 chat panel 紧凑布局。
  - 链接：`.msg a{color:var(--vscode-textLink-foreground,#58a6ff);text-decoration:none}` + `.msg a:hover{text-decoration:underline}`，复用 VS Code 主题变量确保暗色/亮色主题下颜色一致。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（2 个测试文件，63 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel markdown 标题/链接支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Inline completion 缩进对齐（P0-2 第十六步）

#### Completed
- **背景**：inline completion 之前没有缩进对齐处理。LLM 返回的补全可能自带缩进（如 `    console.log(x);`），与光标位置的缩进叠加后变成 8 空格，破坏代码结构。这是高频问题，影响每次补全体验。
- **新增 `alignIndent` 纯函数**（`inlineCompletion.ts` 导出）：
  - **逻辑**：提取当前光标所在行的前导空白 `currentIndent`，对补全的每一行，如果以 `currentIndent` 开头则去掉该前缀，让 VS Code 光标位置缩进自然生效。
  - **规则**：`currentIndent` 为空时直接返回原文本；只处理以 `currentIndent` 开头的行，避免破坏 LLM 故意的更深缩进；空行保持原样。
  - **场景**：光标在 `    |`（4 空格），LLM 返回 `    if (x) {\n        console.log(x);\n    }`，去掉前缀后变成 `if (x) {\n    console.log(x);\n}`，插入后由光标位置自然补上 4 空格，结果正确。
- **集成到 `provideInlineCompletionItems`**：在补全长度限制后、返回 `InlineCompletionItem` 前，用 `prefix.match(/^\s*/)?.[0]` 提取当前行前导空白，调用 `alignIndent(truncated, currentIndent)` 对齐。
- **新增 `inlineCompletion.test.ts`**：14 个测试覆盖 `alignIndent` 的边界场景——`currentIndent` 为空、单行/多行、空行、tab/混合缩进、缩进更深/更浅、完全匹配、真实场景。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过，新增 14 个 alignIndent 测试）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 inline completion 缩进对齐；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel markdown 引用/表格支持（P0-2 第十七步）

#### Completed
- **背景**：上一轮支持了标题/链接，但 LLM 返回的引用（`> quote`）和表格（`| a | b |`）仍显示为原始文本。引用用于强调重要信息或引用文档，表格用于结构化数据对比，两者缺失影响长回复可读性。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **引用替换**：在列表替换后、标题替换前，用 `(<br>)?(&gt; [^<]+(?:<br>&gt; [^<]+)*)` 匹配连续的引用行（转义后 `>` 变成 `&gt;`），合并为 `<blockquote>line1<br>line2</blockquote>`。`(<br>)?` 捕获组保留段落分隔的 `<br>`，避免引用块与前一段落粘连。
  - **表格替换**：用 `(<br>)?(\\|[^<]+(?:<br>\\|[^<]+)+)` 匹配连续的以 `|` 开头的行，检查第二行是否是分隔行（只包含 `-`、`:`、`|`、空格），解析表头和数据行生成 `<table><thead><tr><th>...</th></tr></thead><tbody><tr><td>...</td></tr></tbody></table>`。非表格行（如代码中的 `|`）保持原样。
- **CSS 样式**：
  - 引用：`.msg blockquote` 左边框 3px + 背景色 + 文字色，复用 `--vscode-textBlockQuote-*` 主题变量。
  - 表格：`.msg table` 边框合并 + 11px 字号，`.msg th/td` 1px 边框 + 3px 8px 内边距，`.msg th` 表头背景色 + 加粗，`.msg tbody tr:nth-child(even)` 斑马纹背景。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel markdown 引用/表格支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel markdown 任务列表/分割线支持（P0-2 第十八步）

#### Completed
- **背景**：上一轮支持了引用/表格，但 LLM 返回的任务列表（`- [ ] item`、`- [x] item`）和分割线（`---`、`***`、`___`）仍显示为原始文本。任务列表用于展示计划或步骤完成情况，分割线用于段落分隔，两者缺失影响结构化回复的可读性。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **任务列表替换**：在列表替换前处理（避免被列表正则匹配为普通列表项），用 `(<br>)?([-*] \[[ x]\] [^<]+(?:<br>[-*] \[[ x]\] [^<]+)*)` 匹配连续的任务列表项，逐个解析 `[ ]`（未完成）和 `[x]`（已完成），生成 `<ul class="task-list"><li><input type="checkbox" disabled> text</li></ul>`，已完成的添加 `checked` 属性。
  - **分割线替换**：在标题替换后、链接替换前，用 `/<br>(-{3,}|\*{3,}|_{3,})(<br>|$)/g` 匹配单独一行的 `---`/`***`/`___`（3 个或更多），替换为 `<hr>`。匹配 `<br>` 前缀确保只在行首识别，避免代码中的 `---` 被误判。
- **CSS 样式**：
  - 分割线：`.msg hr` 无边框 + 上边框 1px + 8px 上下外边距，复用 `--vscode-editorWidget-border` 主题变量。
  - 任务列表：`.msg .task-list` 去除列表标记 + 8px 左内边距，`.msg .task-list li` flex 布局 + 4px 间距，`.msg .task-list input[type="checkbox"]` 复用 `--vscode-checkbox-background` 主题色。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel markdown 任务列表/分割线支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel markdown 加粗/斜体/删除线支持（P0-2 第十九步）

#### Completed
- **背景**：上一轮支持了任务列表/分割线，但 LLM 返回的加粗（`**text**`）、斜体（`*text*`）、删除线（`~~text~~`）仍显示为原始符号。这是 markdown 最基础的三种文本格式，缺失会让强调文本无法突出显示。
- **修复 `chatProvider.ts` renderMD 函数**：
  - **删除线替换**：在链接替换后、加粗前，用 `/~~(.+?)~~/g` 非贪婪匹配 `~~text~~` → `<del>text</del>`。先于加粗/斜体处理，避免 `~~` 被误处理。
  - **加粗替换**：用 `/\*\*(.+?)\*\*/g` 非贪婪匹配 `**text**` → `<strong>text</strong>`。先于斜体处理，避免 `**` 被误匹配为两个 `*`。
  - **斜体替换**：用 `/\*(.+?)\*/g` 非贪婪匹配 `*text*` → `<em>text</em>`。只支持 `*` 语法，不支持 `_` 语法，避免与变量名 `my_var_name` 冲突。
- **CSS 样式**：
  - 加粗：`.msg strong` font-weight 600 + 复用 `--vscode-foreground` 主题色。
  - 斜体：`.msg em` font-style italic。
  - 删除线：`.msg del` line-through + opacity 0.7（弱化删除内容）。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel markdown 加粗/斜体/删除线支持；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 消息复制按钮（P0-2 第二十步）

#### Completed
- **背景**：用户经常需要复制 LLM 返回的代码或文本，但 Chat panel 没有复制按钮，需要手动选中文本再 Ctrl+C，体验不佳。特别是长代码块和多段文本，选择容易出错。
- **修复 `chatProvider.ts` addMsg 函数**：
  - 为每条消息（user/asst/error/tool/permission）添加复制按钮，使用 `navigator.clipboard.writeText(text)` 复制原始文本（非渲染后的 HTML），确保复制的代码格式正确。
  - 复制成功后按钮文字从"复制"变为"已复制"，1.5 秒后恢复；失败显示"复制失败"。
  - 复制按钮使用 `position: absolute` 定位在消息右上角，默认隐藏（`display: none`），hover 时显示（`.msg:hover .copy-btn`）。
- **CSS 样式**：
  - `.msg` 添加 `position: relative`，为复制按钮提供定位上下文。
  - `.msg .copy-btn` 10px 字号 + 2px 6px 内边距 + 4px 圆角，复用 `--vscode-button-secondary*` 主题变量。
  - `.msg .copy-btn:hover` 复用 `--vscode-button-secondaryHoverBackground` 主题色。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel 消息复制按钮；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 代码块复制按钮（P0-2 第二十一步）

#### Completed
- **背景**：上一轮添加了消息级复制按钮，但用户经常只需复制 LLM 返回的某个代码块而非整条消息。消息级复制会包含 markdown 符号和多余文本，代码块级复制更精确。
- **修复 `chatProvider.ts` addMsg 函数**：
  - 在设置 innerHTML 后，用 `el.querySelectorAll('pre')` 查询所有代码块，为每个 `<pre>` 添加复制按钮。
  - 点击时复制 `pre.querySelector('code')?.textContent`（优先取 `<code>` 的 textContent，回退到 `pre.textContent`），确保复制的代码格式正确无 HTML 标签。
  - 复制成功显示"已复制"1.5 秒后恢复，失败显示"复制失败"。
- **CSS 样式**：
  - `.msg pre` 添加 `position: relative`，为复制按钮提供定位上下文。
  - `.msg pre code` 添加 `background:none;padding:0`，确保代码块内的 `<code>` 不继承行内代码的背景色和内边距。
  - `.msg pre .code-copy-btn` 10px 字号 + 1px 5px 内边距 + 3px 圆角 + `z-index:1`，复用 `--vscode-button-secondary*` 主题变量，默认隐藏 hover 时显示。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel 代码块复制按钮；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 自动滚动优化（P0-2 第二十二步）

#### Completed
- **背景**：当用户向上滚动查看历史消息时，新消息或流式响应更新会强制滚动到底部，打断阅读。这是常见的 UX 问题，影响长对话体验。
- **修复 `chatProvider.ts`**：
  - 新增 `isNearBottom()` 辅助函数，检查 `#messages` 容器是否滚动到底部附近（`scrollHeight - scrollTop - clientHeight < 50`），50px 阈值容差避免边界抖动。
  - `addMsg` 函数：在 `appendChild` 前检查 `isNearBottom()`，只有用户在底部附近时才 `scrollIntoView`。
  - 流式响应更新（`delta`/`content_delta` 事件）：同样检查 `isNearBottom()`，避免流式输出时强制滚动打断阅读。
  - 权限请求消息保持原滚动逻辑不变，因为权限请求是重要交互，用户必须看到并做出决定。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel 自动滚动优化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - P0-2 核心闭环完善：接受 diff 后自动验证 + 工作流状态栏（第二十三步）

#### Completed
- **背景**：P0-2 验收标准是"选中错误代码 -> 让 Alaric 修复 -> 看 diff -> 接受 -> 跑验证"的闭环，但之前 `diffHandler.accept()` 只是应用变更，用户需要手动触发验证命令，工作流断裂。同时用户无法从状态栏了解当前处于闭环的哪个环节。
- **任务 1：diffHandler.accept() 接受变更后自动运行验证命令**：
  - `DiffHandler` 类新增 `onAccepted(callback)` 方法和 `_onAccepted` 回调字段，保持单一职责（diffHandler 不直接依赖 contextBuilder）。
  - `accept()` 方法在替换内容和关闭 diff editor 后，延迟 100ms 调用 `_onAccepted` 回调，确保编辑器焦点已切换回 targetEditor。
- **任务 2：验证结果反馈到 Chat panel**：
  - `ChatPanelProvider` 新增 `addSystemMessage(text)` 方法，通过 `{type:'system'}` 消息向 webview 发送系统消息，不触发 LLM 请求。
  - webview 消息处理新增 `system` 类型，调用 `addMsg('tool', msg.text, '系统')` 显示。
  - `extension.ts` 注册 `diffHandler.onAccepted` 回调：获取 `buildEditorContext(editor).validationCommands[0]`，在 Alaric 终端运行验证命令，并通过 `chatProvider.addSystemMessage` 反馈"✓ 变更已接受，正在运行验证：{command}"。无验证命令时显示"✓ 变更已接受（当前文件类型无建议验证命令）"。
- **任务 3：状态栏显示工作流状态**：
  - 新增 `workflowBarItem` 状态栏项（优先级 90，在连接状态栏右侧），默认隐藏。
  - `setWorkflowStatus(status, icon)` 函数设置状态文本和图标（使用 VS Code codicon），30 秒后自动隐藏恢复就绪状态。
  - `fixCode` 命令触发时设置为"修复中"（`$(tools) 修复中`）。
  - `diffHandler.onAccepted` 回调中运行验证时设置为"验证中"（`$(check) 验证中`）。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok，包含 Go 测试、前端 lint、二进制构建、Web 启动预检）。

#### Secret handling
- 本轮只处理 P0-2 核心闭环（接受 diff 后自动验证 + 工作流状态栏）；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 本地消息持久化（第二十四步）

#### Completed
- **背景**：用户关闭 Chat panel 后重开，之前的对话历史全部丢失，影响连续工作体验。需要实现消息持久化，让用户重开面板能恢复之前的对话。
- **任务 1：webview 添加 messages 数组和持久化函数**：
  - 新增 `messages` 数组存储所有消息（`{role, text, extra}`），限制最多持久化 200 条（`MAX_PERSISTED_MESSAGES`）避免内存占用过大。
  - `saveMessages()` 函数调用 `vscode.setState({messages})` 持久化消息列表。
  - `loadMessages()` 函数从 `vscode.getState()` 恢复消息，为每条消息重建 DOM 元素（包括复制按钮和代码块复制按钮），跳过未完成的流式消息（`role === 'streaming'`）。
- **任务 2：addMsg 保存消息，加载时恢复历史**：
  - `addMsg` 函数在添加消息后将 `{role, text, extra}` 推入 `messages` 数组并调用 `saveMessages()`。
  - `done`/`content_done` 事件中，更新 `messages` 数组中最后一条 asst 消息的文本为最终流式内容 `streamBuf`，并 `saveMessages()`。
  - `abort()` 函数中，同样更新最后一条 asst 消息的文本为 `streamBuf || '(stopped)'`。
  - webview 加载时在 `</script>` 前调用 `loadMessages()` 恢复历史消息。
- **任务 3：添加"清空对话"按钮**：
  - 工具栏新增"🗑"按钮（title="清空当前对话"），点击调用 `clearMessages()`。
  - `clearMessages()` 函数清空 `messages` 数组、调用 `saveMessages()` 清空持久化状态、清空 `#messages` DOM、重置 `streamingEl` 和 `streamBuf`。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok）。

#### Secret handling
- 本轮只处理 Chat panel 本地消息持久化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 消息跨会话持久化（第二十五步）

#### Completed
- **背景**：上一步实现的 `vscode.getState()`/`setState()` 只在 webview 重建时保留，扩展重载或 VS Code 重启后状态会丢失。需要使用 `workspaceState` 实现跨会话持久化，让用户重启后仍可恢复对话历史。
- **任务 1：ChatPanelProvider 构造函数接收 context**：
  - 构造函数新增第三个参数 `private readonly _context?: vscode.ExtensionContext`。
  - 新增 `STORAGE_KEY = 'alaric.chatMessages'` 常量。
  - `_loadPersistedMessages()` 从 `workspaceState` 读取 JSON 字符串并解析为消息数组。
  - `_savePersistedMessages(messages)` 将消息数组（限制 200 条）序列化为 JSON 保存到 `workspaceState`。
- **任务 2：webview 端添加 loadHistory/saveHistory 消息处理**：
  - `resolveWebviewView` 消息处理新增 `loadHistory` case：调用 `_loadPersistedMessages()` 读取，通过 `{type:'historyLoaded', data}` 发送给 webview。
  - `resolveWebviewView` 消息处理新增 `saveHistory` case：调用 `_savePersistedMessages(message.messages)` 保存。
  - webview 加载时在 `loadMessages()` 后发送 `{type:'loadHistory'}` 请求。
  - webview 新增 `historyLoaded` 消息处理：仅当本地 `messages.length === 0` 时从 extension 端恢复（避免覆盖本地已有的历史），重建 DOM 元素（含复制按钮和代码块复制按钮）。
  - `done`/`content_done`/`abort()` 事件中，更新流式消息后发送 `{type:'saveHistory', messages}` 同步到 extension 端。
  - `clearMessages()` 函数也发送 `{type:'saveHistory', messages: []}` 清空 extension 端存储。
- **任务 3：extension.ts 传递 context**：
  - `new ChatPanelProvider(context.extensionUri, diffHandler, context)` 传入 context。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，77 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok，包含 Go 测试、前端 lint、二进制构建、Web 启动预检）。

#### Secret handling
- 本轮只处理 Chat panel 消息跨会话持久化；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - inline completion 多行补全缩进推断（第二十六步）

#### Completed
- **背景**：当前 `alignIndent` 只做"前缀剥离"——去掉每行与 `currentIndent` 相同的前缀。当 LLM 返回的多行补全缩进与光标位置不一致时（如光标 6 空格，LLM 返回 4 空格基准的代码块），`alignIndent` 无法处理，导致插入后缩进错乱。
- **任务 1：实现 `inferIndent` 函数**：
  - 基于"最小公共缩进"重新对齐，保持补全内部的相对缩进。
  - 算法：1) 提取所有非空行的最小前导空白 `minIndent`；2) 每行去掉 `minIndent` 前缀；3) 第一行不加 `currentIndent`（InlineCompletionItem 第一行追加到光标位置，由光标位置补上缩进）；4) 后续行加上 `currentIndent`（作为新行插入时保持缩进）。
  - 单行补全直接 `trimStart`，由光标位置补上缩进。
  - 空行保持空，全空行文本直接返回。
  - 保留 `alignIndent` 向后兼容（已有 14 个测试）。
- **任务 2：`provideInlineCompletionItems` 改用 `inferIndent`**：
  - 将 `alignIndent(truncated, currentIndent)` 替换为 `inferIndent(truncated, currentIndent)`。
- **任务 3：为 `inferIndent` 添加 15 个单元测试**：
  - 覆盖场景：空文本、单行补全（有/无缩进、currentIndent 为空）、多行补全（LLM 缩进与 currentIndent 相同/不同、第一行无缩进、currentIndent 为空、空行、tab 缩进、混合缩进、全空行）、3 个真实场景。
  - 测试总数从 77 提升到 92。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，92 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok，包含 Go 测试、前端 lint、二进制构建、Web 启动预检）。

#### Secret handling
- 本轮只处理 inline completion 多行补全缩进推断；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-22 - Chat panel 代码块语法高亮（第二十七步）

#### Completed
- **背景**：Chat panel 的代码块只有纯文本显示，没有语法高亮，代码可读性差。需要实现轻量级语法高亮，无需引入外部库，无网络依赖，无需修改 CSP。
- **任务 1：实现 `highlightCode` 函数**：
  - 支持 JS/TS/Python/Go 四种语言的关键字、字符串、注释、数字高亮。
  - 使用占位符方式按优先级处理，避免注释/字符串中的关键字被错误高亮：1) 注释（多行 `/*...*/`、单行 `//...` 或 `#...`）；2) 字符串（双引号、单引号、模板字符串）；3) 关键字；4) 数字。
  - 每种语言有独立的关键字列表（`HL_KEYWORDS` 对象），默认使用 JavaScript 关键字。
  - 模板字符串正则表达式使用 `\x60` 转义反引号，避免与外层 TypeScript 模板字符串冲突。
- **任务 2：`renderMD` 中对代码块应用 `highlightCode`**：
  - 将原来的 `escaped`（纯转义 HTML）替换为 `highlightCode(code, lang)`（语法高亮后的 HTML）。
  - `highlightCode` 内部会先转义 HTML，再应用语法高亮。
- **任务 3：添加 CSS 样式**：
  - 使用 VS Code 主题变量配色：`.hl-keyword`（`--vscode-symbolIcon-keywordForeground`，蓝色加粗）、`.hl-string`（`--vscode-symbolIcon-stringForeground`，橙色）、`.hl-comment`（`--vscode-editor-foreground`，灰色斜体半透明）、`.hl-number`（`--vscode-symbolIcon-numberForeground`，浅绿色）。
  - 每个样式都有 fallback 颜色，确保在非 VS Code 环境也能正常显示。

#### Verification
- `cd vscode-extension && npm run compile` - PASS。
- `cd vscode-extension && npm test` - PASS（3 个测试文件，92 个测试全部通过）。
- `powershell -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1` - PASS（personal-quick-check:ok，包含 Go 测试、前端 lint、二进制构建、Web 启动预检）。

#### Secret handling
- 本轮只处理 Chat panel 代码块语法高亮；未读取、记录或提交真实 API key、token、cookie、Bearer value、密码或 private value。
