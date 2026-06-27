# 性能优化下一轮执行方案

> 日期：2026-06-21
> 状态：进行中（已补 worktree enabled Orchestrator benchmark、分段 benchmark、clean cleanup 与 no-write 快速路径、status quick/detail split、status 本地工具预热、status Git summary cache 命中 benchmark、workspace 10000 文件 benchmark；窄屏 workspace 尖峰已复跑并通过 idle 预加载压住；下一步优先 worktree pooling / 复用 spike）
> 前置文档：[当前性能基线](PERFORMANCE_BASELINE_CURRENT.md)、[性能与架构稳定性下一阶段方案](PERFORMANCE_ARCHITECTURE_NEXT_STAGE_PLAN.md)
> 维护入口：本文件记录下一轮性能攻坚的四个方向、真实代码依据、分阶段步骤和验证方式。每完成一个方向更新 [DEV_PROGRESS.md](../DEV_PROGRESS.md) 并回写本文件状态。

## 背景与目标

A1-A5 第一轮性能优化已完成（见 `PERFORMANCE_ARCHITECTURE_NEXT_STAGE_PLAN.md`），基线仪表盘、大仓库工作区、会话事件压力、前端交互流畅度和架构边界复核都已形成可复跑入口。当前剩余性能关注点集中在四件事：

1. 基线复跑机制需要固化，避免优化后无法判断是否退化。
2. `open-workspace-panel` 桌面 930ms 仍是最慢交互项，已定位到 `workspace.wait-readme` 323ms。
3. `status` 冷聚合 0.52-0.58s 靠 1 秒缓存兜底，首次冷启动仍慢。
4. 多 Agent 并行编排路径完全无 benchmark 覆盖，是性能盲区。

本轮目标：把这四件事从"有基线"推进到"有优化、有回归保护、有可复跑验证"。所有改动遵循最小改动原则，不破坏既有架构边界，不为了性能数字重写稳定代码。

## 当前性能基线摘要

数据来源：`docs/PERFORMANCE_BASELINE_CURRENT.md`（2026-06-12 repeat=3 median）。

| 指标 | 当前值 | 阈值 | 关注度 |
|---|---:|---:|---|
| 桌面 `open-workspace-panel` | 最新约 161-172ms | 3000ms | 低（已稳定） |
| 桌面 `workspace.wait-readme` 子指标 | 最新约 39-43ms | — | 低（已稳定） |
| 桌面 `open-run-details` | 最新约 268-273ms | 4000ms | 中 |
| 桌面 `open-readme-file` | 59ms | 5000ms | 低（已稳定） |
| 窄屏 `open-workspace-panel` | 最新约 513-517ms | 3000ms | 中 |
| 窄屏 `open-run-details` | 最新约 271-273ms | 4000ms | 中 |
| 后端 status 冷聚合 | 当前样本默认约 0.09-0.11s/op；quick Git 子进程约 0.09-0.11s/op；server Git summary cache 命中约 90ns/op；with-diff git summary 约 0.31s/op | — | 中（默认路径已拆 quick/detail，剩余主要是冷 Git 子进程） |
| 后端 workspace tree | 2000 文件约 16ms/op；10000 文件约 52.5ms/op | — | 中（大目录场景） |
| 后端 workspace search 冷扫描 | 360 文件约 62.7ms/op；10000 文件约 88.9ms/op | — | 中（早停与缓存已覆盖） |

## 执行方向总览

| 方向 | 作用 | 风险 | 预期收益 |
|---|------|------|----------|
| 一、复跑基线测现状 | 拿到当前真实数据，判断是否退化，为后续优化提供对比基准 | 低 | 确认基线漂移，验证 smoke 体系完整 |
| 二、攻坚 open-workspace-panel | 压缩桌面 930ms，重点攻 wait-readme 323ms | 中（前端渲染链路） | 桌面 open-workspace-panel 降到 700ms 以内 |
| 三、攻坚 status 冷聚合 | 拆解 0.52-0.58s 串行聚合，并行化或按需返回 | 中（聚合逻辑复杂） | 冷聚合降到 0.3s 以内 |
| 四、补多 Agent 编排 benchmark | 填补编排路径 benchmark 空白，建立回归保护 | 低（只加测试） | 识别 Registry/Worktree 并发热点 |

---

## 方向一：复跑基线测现状

### 现状（真实代码依据）

- 后端 benchmark 入口：[scripts/perf-baseline.ps1](../scripts/perf-baseline.ps1)，调用 `go test -run '^$' -bench . -benchmem` 覆盖 `./internal/app ./internal/db ./internal/benchmark ./internal/patch`，支持 `-BenchTime` 和 `-Count` 参数。
- 前端交互性能入口：`npm run smoke:interaction-performance`（[frontend/package.json:30](../frontend/package.json)），由 [frontend/scripts/smoke-runner.mjs](../frontend/scripts/smoke-runner.mjs) 的 `interaction-performance` 场景实现。
- 多轮采样：`ALARIC_SMOKE_REPEAT=3` 输出 median（[smoke-runner.mjs:18](../frontend/scripts/smoke-runner.mjs)）。
- 子指标定位：`ALARIC_SMOKE_DETAIL=1` 开启 `workspace.wait-readme` 等子指标（[smoke-runner.mjs:19](../frontend/scripts/smoke-runner.mjs)）。
- long task 监控：`ALARIC_SMOKE_LONG_TASK_MS=300`（默认 300ms）。

### 已识别问题

1. **`smoke:acceptance` 脚本已确认可用**（早期调研误报为缺失，已亲自验证纠正）：[package.json:18](../frontend/package.json) 定义 `smoke:acceptance` → `node scripts/smoke-acceptance.mjs`，文件存在于 [frontend/scripts/smoke-acceptance.mjs](../frontend/scripts/smoke-acceptance.mjs)，按固定顺序跑 6 个 smoke 子项（workspace-save、session-restore、permission-flow、failure-recovery、ui、session-restore:ui）。无需修复。
2. **基线文档日期停留在 2026-05-29**，最近一次前端数据是 2026-06-12，后端 benchmark 数据未在最近一轮并行任务收口后复跑。无法判断 2026-06-21 并行任务链路改动是否引入退化。

### 执行步骤

**步骤 1.1：确认 smoke 体系完整性（已验证，无需修复）**

- `smoke:acceptance` 脚本已确认可用：[frontend/scripts/smoke-acceptance.mjs](../frontend/scripts/smoke-acceptance.mjs) 存在，按固定顺序跑 6 个 smoke 子项。
- 早期调研误报为缺失，已亲自读源码验证纠正。跳过此步骤。

**步骤 1.2：复跑后端 benchmark**

```powershell
.\scripts\perf-baseline.ps1 -Count 1 -BenchTime 1s
```

- 记录关键指标：`BenchmarkHandleWorkspaceTreeLargeDirectory`、`BenchmarkHandleWorkspaceSearchLargeWorkspace`、`BenchmarkHandleStatus`、`BenchmarkSaveMessageLongSession`、`BenchmarkListSessionEventsLargeLog`。
- 与 [PERFORMANCE_BASELINE_CURRENT.md](PERFORMANCE_BASELINE_CURRENT.md) 对比，若任一指标退化 30% 以上，先排查原因再继续。

**步骤 1.3：复跑前端交互性能（三轮 median + 子指标）**

```powershell
cd frontend
$env:ALARIC_SMOKE_REPEAT='3'
$env:ALARIC_SMOKE_DETAIL='1'
npm run smoke:interaction-performance
Remove-Item Env:\ALARIC_SMOKE_REPEAT -ErrorAction SilentlyContinue
Remove-Item Env:\ALARIC_SMOKE_DETAIL -ErrorAction SilentlyContinue
```

- 记录桌面/窄屏的 `initial-load`、`open-workspace-panel`、`workspace.wait-readme`、`open-readme-file`、`open-run-details`。
- 与基线对比，确认无 30% 以上退化。

**步骤 1.4：更新基线文档**

- 在 [PERFORMANCE_BASELINE_CURRENT.md](PERFORMANCE_BASELINE_CURRENT.md) 追加 2026-06-21 复跑结果段落。
- 若数据显著变化，更新摘要表格的"当前基线"列。

### 验证方式

- `.\scripts\personal-quick-check.ps1 -FastOnly` 通过。
- 基线文档新增段落包含日期、环境、命令和关键指标。

### 预期收益

- 确认当前真实性能状态，为方向二/三/四提供对比基准。
- 验证 smoke 体系完整性（smoke:acceptance 已确认可用）。

### 风险与回退

- 风险低。复跑只读，不改业务代码。
- 若发现退化，先排查再决定是否回滚相关改动。

---

## 方向二：攻坚 open-workspace-panel

### 现状（真实代码依据）

**后端 tree handler 无缓存**：
- [internal/app/web_workspace.go:23-73](../internal/app/web_workspace.go) `handleWorkspaceTree` 全程无缓存读写。
- 对比：[web_workspace.go:106-174](../internal/app/web_workspace.go) `handleWorkspaceFile` 有 2 秒 TTL 缓存（`webWorkspaceFileCacheTTL = 2 * time.Second`，key=root+path+size+mtime）；[web_workspace.go:222-261](../internal/app/web_workspace.go) `handleWorkspaceSearch` 有 2 秒 TTL 缓存（key=root+query）。
- [web_core_types.go:36-44](../internal/app/web_core_types.go) `webServer` 结构体有 `workspaceSearchCache`、`workspaceFileCache`、`statusCache`、`sessionEventsCache`，**无 `workspaceTreeCache`**。

**后端 `candidate.dirEntry.Info()` 调用可优化**：
- [web_workspace.go:483](../internal/app/web_workspace.go) 对每个候选项调用 `candidate.dirEntry.Info()` 获取 size/mtime，在 Windows 上每次可能触发额外 syscall。
- 前端 [WorkspaceTab.tsx:24-34](../frontend/src/components/inspector/WorkspaceTab.tsx) `normalizeEntry` 只取 name/path/isDir/children/childrenLoaded/truncated，**不使用 size/mtime**。
- 后端 [web_workspace.go:489-495](../internal/app/web_workspace.go) `webWorkspaceEntry` 填充了 Size/ModifiedAt，但前端不用。

**前端 FileTree 外层 memo 与搜索词标准化已完成，内部可见树派生仍可再优化**：
- [frontend/src/components/common/FileTree.tsx](../frontend/src/components/common/FileTree.tsx) 当前已通过 `memo(FileTreeInner)` 避免 props 引用不变时的重复渲染。
- 内部已把 `search.trim().toLowerCase()` 提前到单次 render；若后续继续攻大目录场景，可只补可见树派生缓存，不需要重写 WorkspaceTab。

**前端预取已立即触发**：
- [RightContext.tsx:55-58](../frontend/src/components/layout/RightContext.tsx) 挂载时立即 `void import('../inspector/WorkspaceTab').then(module => module.preloadWorkspaceTree())`。
- [WorkspaceTab.tsx:22,49-57](../frontend/src/components/inspector/WorkspaceTab.tsx) `rootTreeRequest` 模块级单例 Promise，复用预取结果。

**wait-readme 323ms 在 smoke mock 场景下完全是前端成本**：
- [smoke-runner.mjs:1747-1768](../frontend/scripts/smoke-runner.mjs) `workspaceTreeResponse` 返回固定 2 个 entry（src + README.md），网络瞬时。
- 323ms 主要来自：chunk 加载 + React 渲染 + Playwright `getByText` 轮询（默认 100ms 节奏）。

### 问题分析

1. **smoke mock 场景下后端优化不可见**：tree API 瞬时返回，`workspace.wait-readme` 323ms 是前端渲染 + 测量噪声。攻坚这 323ms 必须从前端渲染链路入手。
2. **真实大目录场景下后端 tree 无缓存是潜在瓶颈**：smoke 无法反映，但真实项目（如本仓库 40000+ 字符的 LS 结果）会触发递归 ReadDir + Info()。
3. **FileTree 外层 memo 和搜索词标准化已完成，但搜索递归仍是可观察点**：smoke 只有 2 个 entry 影响小，真实目录树展开后搜索和展开态变化仍可能触发较多递归渲染。

### 执行步骤（分阶段，每阶段独立可验证）

**阶段 2.1：前端 FileTree memo 化（已完成外层 memo 和搜索词标准化，剩余为可选微调）**

- 当前 [FileTree.tsx](../frontend/src/components/common/FileTree.tsx) 已 `export default memo(FileTreeInner)`，props 比较沿用 React 默认浅比较，匹配 `tree`/`search`/`onSelect`/`onToggleDir` 引用稳定场景。
- 当前 [FileTree.tsx](../frontend/src/components/common/FileTree.tsx) 已把搜索词标准化提前到单次 render，递归渲染时复用 `normalizedSearch`。
- 可选剩余项：内部派生（如搜索过滤后的可见列表）再用 `useMemo`，但需用 smoke/大目录数据证明收益。
- 验证：`npm run lint` + `npm test` + `npm run smoke:interaction-performance`（repeat=3），确认 `open-workspace-panel` 不退化。
- 预期：真实大目录场景收益显著，smoke 场景收益小（因 entry 少）。

**阶段 2.2：后端 tree handler 加短 TTL 缓存（中风险，需谨慎）**

- 在 [web_core_types.go:36-44](../internal/app/web_core_types.go) `webServer` 增加 `workspaceTreeCache` 字段和 `workspaceTreeCacheMu`。
- 缓存 key：`root+path+depth`，TTL 2 秒（与 file/search 一致）。
- 缓存失效：[web_workspace.go](../internal/app/web_workspace.go) 文件保存 handler（`handleWorkspaceFile` POST 分支）已清理 `workspaceFileCache`，需同步清理 `workspaceTreeCache`。
- 验证：新增 `BenchmarkHandleWorkspaceTreeLargeDirectoryCached`，对比冷扫描和缓存命中。
- 风险：tree 递归读子目录，子目录变更的失效逻辑比 file（按 size+mtime）复杂。当前简化处理：保存任意文件即清空整个 tree cache。可接受，因为 tree cache TTL 只有 2 秒。

**阶段 2.3：后端跳过无用 Info() 调用（低风险）**

- 改 [web_workspace.go:483](../internal/app/web_workspace.go)：延迟 `candidate.dirEntry.Info()` 调用。
- 方案：`webWorkspaceEntry` 的 Size/ModifiedAt 字段保留（避免破坏 API 契约），但只在真正需要时填充。由于前端不用，可考虑：
  - 方案 A（最小改动）：保持 Info() 调用，但用 `fs.DirEntry.IsDir()` 代替 `Info().IsDir()`（[web_workspace.go](../internal/app/web_workspace.go) 已用 `dirEntry.IsDir()`，确认是否重复调用 Info）。
  - 方案 B（需确认 API 兼容）：若前端确认不用 size/mtime，后端可省略填充，减少 syscall。
- 验证：`BenchmarkHandleWorkspaceTreeLargeDirectory` 内存分配应下降。
- 风险：需确认没有其他消费者依赖 size/mtime（检查前端 `FileTreeEntry` 类型和 inspector 其他 tab）。

**阶段 2.4：前端 chunk 预取时机前移（可选，需权衡）**

- 当前 [RightContext.tsx:55-58](../frontend/src/components/layout/RightContext.tsx) 在 RightContext 挂载时预取。
- 可考虑在 App `initial-load` 完成后的 idle 时段预取 WorkspaceTab chunk + tree 请求。
- 风险：增加首屏负担，可能影响 `initial-load` 指标。需 A/B 对比。
- 验证：`npm run smoke:interaction-performance`（repeat=3），确认 `initial-load` 不退化且 `open-workspace-panel` 下降。

### 验证方式

- 每阶段：`npm run lint` + `npm test` + `npm run smoke:interaction-performance`（repeat=3，detail=1）。
- 阶段 2.2/2.3：`go test -count=1 ./internal/app` + `.\scripts\perf-baseline.ps1` 对比 tree benchmark。
- 全部完成：`.\scripts\personal-quick-check.ps1 -FastOnly` + `.\scripts\pre-commit-local.ps1 -PlanOnly`。

### 预期收益

- 桌面 `open-workspace-panel` 从 930ms 降到 700ms 以内（主要靠 FileTree memo 减少重渲染）。
- 真实大目录场景下 tree API 响应时间下降（缓存 + 跳过 Info）。
- smoke 场景下 `workspace.wait-readme` 因测量噪声占比大，降幅有限，不作为硬指标。

### 风险与回退

- 阶段 2.1（FileTree memo）：风险低，回退简单（去掉 memo）。
- 阶段 2.2（tree cache）：风险中，回退删除 cache 字段即可。需注意缓存失效边界，避免脏数据。
- 阶段 2.3（跳过 Info）：风险低，但需确认 API 兼容。
- 阶段 2.4（预取前移）：风险中，可能影响 initial-load，需 A/B 对比再决定是否保留。

---

## 方向三：攻坚 status 冷聚合

### 现状（真实代码依据）

**聚合逻辑串行执行**：
- [internal/app/web_status.go:19-310](../internal/app/web_status.go) `handleStatus` GET 分支。
- 缓存：[web_status.go:312-358](../internal/app/web_status.go) `webStatusCacheTTL = time.Second`，单条目缓存（按 sessionID），命中 9-11us。
- 冷聚合路径（[web_status.go:172-300](../internal/app/web_status.go)）串行执行以下聚合：

| 行号 | 聚合项 | 潜在耗时来源 |
|------|--------|-------------|
| L194 | `loadMemoriesForStatus()` | 读 DB chronicle |
| L196 | `webLocalEnvironmentSummaryFor(s.effectiveConfig())` | 配置派生 |
| L197 | `deepSeekLongSessionSummary(sessionID, nil)` | 读 DB |
| L198 | `processHealthSummary()` | 可能跑健康脚本/读进程状态 |
| L271-275 | `lspSummaryForCommands` / `mcpSummaryForCommands` | 调用 LSP/MCP manager |
| L277-288 | `CommandRegistry.List()` 遍历 | 命令注册表遍历 |
| L289 | `webGitSummaryFor(out.WorkingDir)` | **跑 git 命令**（git status/git branch 等） |
| L290 | `runtimeLogSummary(out.Hooks)` | 读日志文件 |
| L291 | `agentGovernanceForSession(sessionID)` | 治理策略派生 |
| L293 | `sessionRuntimeStats(sessionID)` | 读 DB |
| L295 | `deepSeekLongSessionSummary(sessionID, out.SessionStats)` | 读 DB（二次调用） |
| L300 | `historySummary()` | 读 DB |

**关键观察**：
- `webGitSummaryFor`（L289）跑 git 命令是子进程调用，Windows 上 fork+exec 开销大。
- `deepSeekLongSessionSummary` 被调用两次（L197 初始化 + L295 带统计重算），可能重复读 DB。
- 所有聚合项串行，无并行化。
- 缓存 TTL 只有 1 秒，冷启动首次和缓存过期后首次都慢。

### 问题分析

1. **git 子进程调用是冷聚合主要成本**：`webGitSummaryFor` 在 Windows 上 fork git 进程（git status + git branch + git log 等），单次 0.1-0.3s 量级。
2. **DB 多次往返**：memories、deepseek、session stats、history 各读一次 DB，串行往返累加。
3. **无并行化**：聚合项之间多数无依赖，可并行。
4. **缓存 TTL 短**：1 秒 TTL 导致频繁冷聚合。

### 2026-06-23 状态更新

- 阶段 3.1 已完成：`BenchmarkHandleStatusBreakdown` 使用真实临时 git repo + 小型 DB 样本，确认 git summary 是主要热点；DB/process/localEnv 等项均为微秒到亚毫秒级，不是当前优先优化对象。
- 阶段 3.4 已按低复杂度方案推进：`/api/status` 默认改用 quick git summary，只跑 `git status --porcelain=v1 -b`，保留 branch、changed files 和计数；diff 行详情与 last commit 改为 `include_git_diff=1` 时返回。
- status 响应缓存和 git summary 缓存均加入 include-diff 维度，避免默认 quick 响应与详情响应互相复用错误缓存。
- `scripts/perf-baseline.ps1 -BenchTime 1x -Count 1` 样本：默认 `BenchmarkHandleStatus` 约 305ms/op；`BenchmarkHandleStatusWithGitDiff` 约 659ms/op；`gitSummaryQuick` 约 235ms/op；`gitSummaryWithDiff` 约 706ms/op。
- 2026-06-25 补充：本机 `BenchmarkHandleStatusBreakdown` 发现 `localEnv` 首轮会被 PATH 工具探测放大到约百毫秒级，但 steady-state 只有微秒级；`detectLocalTools()` 已改为并发探测，`newWebServer()` 会异步预热本地工具缓存。该优化不改变 `/api/status` 响应结构，只减少前端首次 status 请求撞上冷工具探测的概率。随后 `newWebServer()` 的预热扩展到 quick git summary：启动后若工作目录是 Git 仓库，会异步填充现有 5 秒 quick git summary cache，避免首次 status 请求稳定撞上 `git status --porcelain=v1 -b`。Git quick 仍是主要波动源，后续需要多轮 median 再决定是否做更大的 git summary 异步化。
- 2026-06-27 补充：`BenchmarkHandleStatusBreakdown` 新增 `gitSummaryQuickServerCached`，把裸 quick Git 子进程成本和 server 内 Git summary cache 命中成本拆开。当前样本 `gitSummaryQuick` 约 `113ms/op`，`gitSummaryQuickServerCached` 约 `90ns/op`、`0 allocs/op`，说明运行时 5 秒 Git summary cache 命中路径足够轻，后续若继续优化应聚焦冷 Git 子进程或异步刷新策略。
- 2026-06-27 追加：`include_git_diff=1` 的完整 git summary 已收窄到 status 可见 changed files 的 pathspec，不再解析全仓库 diff。focused 3x 样本中 `gitSummaryWithDiff` 从约 `341ms/op` 降到约 `308ms/op`；默认 status 冷路径不受该改动影响，继续以 quick Git 子进程为主。
- 阶段 3.2 并行化暂缓：当前默认冷聚合已接近 0.3s 目标，剩余主要是单次 git 子进程成本；为了避免引入线程安全风险，暂不并行化整个 status 聚合。
- 阶段 3.3 暂缓：当前 breakdown 未显示 deepSeek/DB 项是热点，先不为微小收益改动稳定路径。

### 执行步骤（分阶段）

**阶段 3.1：测量各聚合项耗时（先量化再优化）**

- 在 `handleStatus` 冷聚合路径加临时 `slog.Debug` 计时（每项聚合记录 start/elapsed）。
- 或新增 `BenchmarkHandleStatusBreakdown` benchmark，逐项测量。
- 目标：确认 git summary、DB 往返、process health 各占多少，避免盲优化。
- 验证：本地跑一次 `.\scripts\perf-baseline.ps1`，记录各项耗时分布。

**阶段 3.2：并行化无依赖的聚合项（中风险）**

- 识别无依赖项：`loadMemoriesForStatus`、`processHealthSummary`、`webGitSummaryFor`、`runtimeLogSummary`、`historySummary`、`webLocalEnvironmentSummaryFor`、`webCredentialSummaryFor`、`webVisionCapabilities`、`webDesktopCapabilities`、`recoverySummary` 之间多数无依赖。
- 用 `sync.WaitGroup` + goroutine 并行执行，结果按字段写回 `out`。
- 有依赖项保留串行：`deepSeekLongSessionSummary`（L295 依赖 `out.SessionStats`）、`sessionRuntimeStats`（L293 依赖 sessionID）。
- 风险：需确认各聚合函数是否线程安全（特别是访问 `s.app` 共享字段的部分）。`s.app.CommandServices`、`s.app.HookEngine` 等的并发访问需审查。
- 验证：`go test -count=1 ./internal/app -race` 确认无数据竞争；`BenchmarkHandleStatus` 耗时应下降。

**阶段 3.3：消除 deepSeekLongSessionSummary 重复调用（低风险）**

- [web_status.go:197](../internal/app/web_status.go) 初始化时调一次（传 nil），[L295](../internal/app/web_status.go) 带 stats 再调一次。
- 若第一次调用结果在第二次被覆盖，第一次可跳过或改为延迟到 stats 就绪后只调一次。
- 验证：`go test -count=1 ./internal/app`，确认 status 响应字段无变化。

**阶段 3.4：git summary 异步化或缓存化（中风险，需权衡）**

- 方案 A：`webGitSummaryFor` 单独加更长 TTL 缓存（如 5 秒），因为 git 状态变化频率低。
- 方案 B：git summary 拆分为"快速字段"（branch 名）和"慢速字段"（files 列表），快速字段同步返回，慢速字段异步刷新。
- 风险：方案 A 可能导致 git 状态感知延迟；方案 B 增加 API 复杂度。
- 建议：先做方案 A（5 秒缓存），观察实际使用是否感知延迟。
- 验证：`BenchmarkHandleStatus` 冷聚合下降；手动测试切换分支后 status 刷新是否及时。

**阶段 3.5：调整缓存 TTL（低风险，可选）**

- 当前 `webStatusCacheTTL = time.Second`。若阶段 3.2-3.4 后冷聚合已降到 0.3s 以内，可保持 1 秒。
- 若仍有感知延迟，可考虑延长到 2-3 秒，但需同步检查 POST 分支的 `clearStatusCache` 调用是否覆盖所有状态变更点（[web_status.go:79,89,99,113](../internal/app/web_status.go) 已在 memory 增删改时清理）。
- 验证：手动测试 memory 修改后 status 是否及时刷新。

### 验证方式

- 每阶段：`go test -count=1 ./internal/app` + `go test -count=1 ./internal/app -race`。
- 阶段 3.1：`.\scripts\perf-baseline.ps1` 记录耗时分布。
- 阶段 3.2-3.4：`BenchmarkHandleStatus` 对比基线。
- 全部完成：`.\scripts\personal-quick-check.ps1 -FastOnly` + 前端 `npm run smoke:interaction-performance`（status 影响首屏）。

### 预期收益

- 冷聚合从 0.52-0.58s 降到 0.3s 以内（主要靠并行化 + git 缓存）。
- 首屏 `initial-load` 间接改善（status 是首屏关键请求之一）。

### 风险与回退

- 阶段 3.1（测量）：风险零，临时日志完成后删除。
- 阶段 3.2（并行化）：风险中，`-race` 测试必须通过。回退改回串行。
- 阶段 3.3（去重）：风险低，回退恢复两次调用。
- 阶段 3.4（git 缓存）：风险中，需观察 git 状态感知延迟。回退删除缓存。
- 阶段 3.5（TTL 调整）：风险低，回退改回 1 秒。

---

## 方向四：补多 Agent 编排 benchmark

### 现状（真实代码依据）

**Orchestrator 编排入口**（[internal/agent/orchestrator.go](../internal/agent/orchestrator.go)）：

| 方法 | 行号 | 模式 | 说明 |
|------|------|------|------|
| `Spawn` | L116 | 异步单个 | 兼容入口，委托 `SpawnContext(context.Background(), ...)` |
| `SpawnContext` | L131 | 异步单个 | `safego.Go` 启动 goroutine |
| `SpawnParallel` | L386 | 并行 fan-out | 兼容入口，委托 `SpawnParallelContext` |
| `SpawnParallelContext` | L401 | 并行 fan-out | goroutine + WaitGroup 并行调 `SpawnContext` |
| `SpawnSync` | L565 | 同步单个 | 兼容入口，委托 `SpawnSyncContext(context.Background(), ...)` |
| `SpawnSyncContext` | L580 | 同步单个 | 阻塞执行 |
| `RunSequential` | L807 | 串行编排 | 兼容入口，委托 `RunSequentialContext` |
| `RunSequentialContext` | L848 | 串行编排 | coordinator → workers → reviewer，取消后停止后续阶段 |

**关键发现**：
- `SpawnParallel`（[L386-449](../internal/agent/orchestrator.go)）只等待"spawn 完成"（注册 + goroutine 启动），**不等待 Agent 执行完成**。Agent 执行异步。
- `RunSequential`（[L807-890](../internal/agent/orchestrator.go)）的 workers 是**串行** for 循环（注释 L848："避免 SQLite 并发写冲突"）。
- 2026-06-22 已修复旧 `context.TODO()` 问题：兼容入口改用 `context.Background()`，新增 context-aware 的 `SpawnParallelContext` 与 `RunSequentialContext`，上层可传入可取消 context。

**Worktree Manager 无池化**（[internal/worktree/worktree.go](../internal/worktree/worktree.go)）：
- `Create`（L51-84）：`git worktree add --detach <path> HEAD`，每次 fork git 进程 + checkout 整个文件树。
- `Remove`（L87-112）：`git worktree remove --force` + fallback `os.RemoveAll` + `git worktree prune`。
- 无复用、无池化。`Manager` 已在本机串行化 create/remove/GC 这类 mutation，避免多个 goroutine 直接争 Git worktree 管理锁；并行 spawn 的 worktree 阶段仍会排队。

**Registry 并发控制**（[internal/agent/registry.go](../internal/agent/registry.go)）：
- `AttemptEntry`（L90-100）：CAS 循环，上限 `MaxAgents=128`，无退避。
- `Unregister`（L138-163）：每次全表扫描 `children` map，O(N*M)。
- 所有 map 操作共用一把 `mu`，读写都互斥。

**现有 benchmark 完全不覆盖编排路径**：
- [internal/agent/benchmark_test.go](../internal/agent/benchmark_test.go) 只覆盖 TaskAnalyzer、DependencyGraph、ConflictDetector、ResultMerger、DiffMerger、ExecutionPlanner 等纯计算组件。
- [internal/benchmark/bench_test.go](../internal/benchmark/bench_test.go) 的 `benchProvider`（L163-182）是现成 mock provider，可复用。
- 无 `BenchmarkOrchestratorSpawn`、`BenchmarkOrchestratorSpawnParallel`、`BenchmarkWorktreeCreate`、`BenchmarkRegistryAttemptEntry`。

**handler 层关键事实**：
- `POST /api/agent/run`（[web_agent.go:152](../internal/app/web_agent.go) `handleAgentRun`）才真正调用 Orchestrator（`RunSequential` 或 `SpawnParallel`）。
- `POST /api/agent/run-parallel`（[web_phase_handlers.go:1177](../internal/app/web_phase_handlers.go) `handleAgentRunParallel`）**不调用 Orchestrator**，只做规划预览。

### 问题分析

1. **编排路径是性能盲区**：SpawnParallel 的 CAS 争用、worktree git 锁、Registry mu 竞争都无数据支撑。
2. `context.TODO()` 问题与用户 abort 硬取消均已在 2026-06-22 修复；后续关注 worktree 文件数/并发维度和 Registry 热点是否需要继续优化。
3. Worktree 无池化在并行场景下可能成为串行瓶颈，但无 benchmark 无法确认。
4. Registry `Unregister` 的 O(N*M) 在 Agent 数量多时是热点，但无 benchmark 无法量化。

### 2026-06-22 / 2026-06-23 状态更新

- 步骤 4.1 已完成：`BenchmarkOrchestratorSpawnParallel` 覆盖 tasks=2/4/8/16。benchmark 刻意不绑定 DB，避免 SQLite 并发写锁把纯 fan-out 成本淹没；关键数据约为 1.44/1.51/1.51/1.59ms/op。
- 步骤 4.3 已完成：`BenchmarkRegistryAttemptEntryParallel` 约 124ns/op；`BenchmarkRegistryUnregister` 在 agents=10/50/100 下约 2.27us/7.61us/14.85us，增长趋势符合当前全表扫描实现。
- 步骤 4.4 已完成：新增 `BenchmarkOrchestratorRunSequential`，覆盖 coordinator → workers → reviewer 串行编排、任务拆解、DB 写入 `agent_threads/session_events` 与结果聚合；本机约 23.3ms/op。
- 步骤 4.6 已完成：`scripts/perf-baseline.ps1` 已包含 `./internal/agent` 和 `./internal/worktree`。
- 步骤 4.2 已补完整：`BenchmarkWorktreeCreateRemove`、`BenchmarkWorktreeCreate`、`BenchmarkWorktreeRemove`、`BenchmarkWorktreeCreateParallel` 和 `BenchmarkWorktreeReuseResetClean` 覆盖 10/100/1000 文件仓库维度，用于判断 worktree pooling 是否值得继续推进。
- 2026-06-23 数据补充：1000 文件维度下，create/remove 约 1.84s/op，create 单项约 1.09s/op，remove 单项约 0.64s/op，并发 create 约 1.63s/op；worktree pooling 有明确评估价值。
- 2026-06-23 端到端数据补充：新增 `BenchmarkOrchestratorSpawnSyncWithWorktree` 和 `BenchmarkOrchestratorSpawnParallelWithWorktree`。`perf-baseline.ps1 -BenchTime 1x` 样本中，sync worktree files=10/100/1000 约 1.38s/3.05s/10.35s；parallel tasks=2/4 files=100 约 2.85s/3.13s。该数据覆盖 create、agent run、tool factory、diff stat/files 和 cleanup，比单独 worktree create/remove 更贴近产品路径。
- 2026-06-23 分段数据补充：新增 `BenchmarkOrchestratorWorktreeSegments`。1000 文件单次样本中，create 约 1.56s/op，remove 约 0.83s/op，tool_factory 约 0.075ms/op，diff_stat_clean 约 1.53s/op，diff_files_clean 约 2.69s/op，cleanup_clean 约 7.22s/op。
- 2026-06-23 clean cleanup 快速路径已完成：Orchestrator 先取 changed files，clean worktree 不再跑 `DiffStat`；`DiffFiles` 改为先用 `git diff-index --quiet HEAD --` 做 tracked clean probe，再收集 reviewable untracked 文件。1000 文件样本中 `cleanup_clean` 从约 7.22s/op 降到约 3.07s/op，`BenchmarkOrchestratorSpawnSyncWithWorktree/files=1000` 从约 10.35s/op 降到约 4.77s/op。
- 2026-06-23 no-write 快速路径已完成：Harness 记录非只读工具调用；如果 agent 未调用潜在写工具，Orchestrator 在构建 run artifact 时跳过 `DiffFiles`，直接清理 worktree。1000 文件 sync 样本继续降到约 2.68s/op。
- 2026-06-27 复用清理对照已补：`BenchmarkWorktreeReuseResetClean` 预先创建 worktree，只测归还前 `git reset --hard HEAD` + `git clean -fdx`。单次样本中 10/100/1000 文件约 0.35s/1.51s/1.64s，同期 create/remove 1000 文件约 1.40s。结论：pooling 不能假设复用清理免费；若每次归还都执行 reset+clean，可能不比直接 create/remove 更快，后续实现应优先围绕 clean/no-write 快速归还或延迟清理策略设计。
- 2026-06-23 Git 子进程边界补强：`worktree.Manager` 的真实 Git 调用统一使用 30 秒本地超时、非交互环境和有限 `WaitDelay`，create/remove/GC 通过 mutex 串行化；`TestConcurrentCreate` 在 Windows 本机通过，约 28 秒。
- 下一轮如果做 worktree pooling，不能只看单次样本；tool factory 基本不是热点，create/remove 仍有池化价值，但有写工具路径下 `DiffFiles` 在 Windows 上波动明显，建议使用 `-count=3` 或 repeat median 判断收益。
- 步骤 4.5 已完成：旧兼容入口不再使用 `context.TODO()`；`SpawnParallelContext` 与 `RunSequentialContext` 已接入 Web `POST /api/agent/run`，并补取消传播回归测试。
- 用户 abort 硬取消已完成：Orchestrator 按 registry state id、runtime `thread_id`、DB `agent_threads.id` 注册运行句柄；Web `POST /api/agent/abort` 会取消对应 `Harness` 与运行 context，并返回 `runtime_canceled`。

### 执行步骤（按优先级，每项独立可验证）

**步骤 4.1：BenchmarkOrchestratorSpawnParallel（优先级 A，最高）**

- 文件：新增 `internal/agent/orchestrator_bench_test.go`。
- 复用 [bench_test.go:163-182](../internal/benchmark/bench_test.go) 的 `benchProvider`（需导出或复制到 agent 包）。
- 构造 `Orchestrator` + `Registry` + mock provider，**不启用 worktree**（隔离 git 开销）。
- benchmark 维度：tasks 数 = 2/4/8/16，测量 spawn 阶段耗时（不含 Agent 执行，因 SpawnParallel 异步返回）。
- 用 `b.RunParallel` 测多批次并发 spawn 的 CAS 争用。
- 验证：`go test -run '^$' -bench BenchmarkOrchestratorSpawnParallel -benchmem ./internal/agent`。

**步骤 4.2：BenchmarkWorktreeCreate/Remove（优先级 C）**

- 已完成于 `internal/worktree/worktree_bench_test.go`。
- 在 tempdir 初始化 git 仓库 + 10/100/1000 文件三档。
- `BenchmarkWorktreeCreateRemove`：端到端 create+remove。
- `BenchmarkWorktreeCreate`：单独测 create，remove 停表后清理。
- `BenchmarkWorktreeRemove`：单独测 remove，create 停表后准备。
- `BenchmarkWorktreeCreateParallel`：`b.RunParallel` 测并发 create 的 git 锁争用，remove 停表后统一清理。
- `BenchmarkWorktreeReuseResetClean`：预先创建 worktree，计时 `git reset --hard HEAD` + `git clean -fdx`，对照 pooling 归还清理成本。
- 注意：依赖真实 git，`testing.Short()` 下跳过。
- 验证：`go test -run '^$' -bench BenchmarkWorktree -benchmem ./internal/worktree`。

**步骤 4.3：BenchmarkRegistryAttemptEntry/Unregister（优先级 D）**

- 文件：新增 `internal/agent/registry_bench_test.go`。
- `BenchmarkRegistryAttemptEntryParallel`：`b.RunParallel` 测 CAS 吞吐。
- `BenchmarkRegistryUnregister`：预注册 N 个 Agent（N=10/50/100），测 Unregister 耗时随 N 增长趋势，验证 O(N*M) 假设。
- 顺便验证 `EntryGuard.Release` 的并发安全性（`-race`）。
- 验证：`go test -run '^$' -bench BenchmarkRegistry -benchmem ./internal/agent`。

**步骤 4.4：BenchmarkOrchestratorRunSequential（优先级 B）**

- 文件：加入 `internal/agent/orchestrator_bench_test.go`。
- mock provider 返回固定 coordinator 输出（如 `"- [worker] 任务1\n- [worker] 任务2"`）。
- 测量端到端耗时（扣除 mock provider 的 StreamResponse 时间）。
- 对比启用/禁用 worktree 的开销。
- 验证：`go test -run '^$' -bench BenchmarkOrchestratorRunSequential -benchmem ./internal/agent`。

**步骤 4.5：修复 context.TODO()（已完成）**

- `Spawn` / `SpawnSync` 兼容入口已改用 `context.Background()`，不再使用 `context.TODO()`。
- 新增 `SpawnParallelContext`，并让 fan-out 内部调用 `SpawnContext`。
- 新增 `RunSequentialContext`，并让 coordinator、worker、reviewer 三阶段调用 `SpawnSyncContext`；context 取消后停止后续阶段。
- `handleAgentRun` 已接入 `RunSequentialContext` / `SpawnParallelContext`，同时保留后台 Agent 不依赖 HTTP 请求 context 的既有生命周期。
- 验证：`go test -count=1 ./internal/agent ./internal/app` + `-race`。

**步骤 4.6：把新 benchmark 纳入 perf-baseline.ps1（低风险）**

- 改 [scripts/perf-baseline.ps1](../scripts/perf-baseline.ps1) 的 `$args` 数组，追加 `./internal/agent` 和 `./internal/worktree`。
- 验证：`.\scripts\perf-baseline.ps1` 输出包含新 benchmark。

**补强：用户 abort 硬取消（已完成）**

- `handleAgentAbort` 已接入 Orchestrator 运行注册表；命中运行中 Agent 时取消 `Harness` 与运行 context。
- `SpawnContext` / `SpawnSyncContext` 在用户 abort 后保持 `aborted` 终态，避免被 timeout/stopped 覆盖。
- 验证：`go test -count=1 ./internal/agent ./internal/app`。

### 验证方式

- 每步骤：`go test -run '^$' -bench <BenchmarkName> -benchmem ./internal/...`。
- 步骤 4.5：`go test -count=1 ./internal/agent ./internal/app -race`。
- 全部完成：`.\scripts\perf-baseline.ps1` 包含新 benchmark，`.\scripts\personal-quick-check.ps1 -FastOnly` 通过。

### 预期收益

- 填补编排路径 benchmark 空白，建立回归保护。
- 识别 Registry CAS 争用、Worktree git 锁、Unregister O(N*M) 等热点的真实数据。
- 为后续编排性能优化（如 worktree 池化、Registry 锁拆分）提供数据依据。
- 修复 `context.TODO()` 提升超时取消传播能力。
- 用户主动 abort 不再只改 DB 状态，而会取消正在运行的 Agent runtime。

### 风险与回退

- 步骤 4.1-4.4（加 benchmark）：风险零，只加测试。
- 步骤 4.5（修 context.TODO）：已完成。风险控制方式是保留兼容入口，新增 context-aware 入口并让内部编排优先使用新入口。
- 用户 abort 硬取消：已完成。风险控制方式是只注册当前运行句柄，完成后按注册 key 清理，并保留原有 DB 状态更新和事件写入。
- 步骤 4.6（纳入 perf-baseline）：风险低，回退删除数组项。

---

## 执行顺序与依赖

```
方向一（复跑基线）── 先做，提供对比基准
    │
    ├── 方向二（open-workspace-panel）── 独立，可并行
    │
    ├── 方向三（status 冷聚合）── 独立，可并行
    │       └─ 阶段 3.1 必须先做（量化再优化）
    │
    └── 方向四（多 Agent benchmark）── 独立，可并行
            └─ 步骤 4.5 与用户 abort 硬取消已完成
```

- 方向一优先，确认基线后再启动方向二/三/四。
- 方向二/三/四相互独立，可并行推进（但建议一次专注一个，避免改动交叉）。
- 方向三的阶段 3.1（测量）必须先于 3.2-3.5（优化），避免盲优化。
- 方向四的 worktree 文件数/并发 benchmark、步骤 4.5（修 context.TODO）与用户 abort 硬取消均已完成；后续若继续增强，优先按现有数据推进 worktree pooling / 复用 spike，或观察 Registry 结构优化是否仍有必要。

## 验证与门禁

每完成一个方向或阶段，运行以下验证：

| 验证项 | 命令 | 适用方向 |
|--------|------|----------|
| Go 聚焦测试 | `go test -count=1 ./internal/<pkg>` | 二、三、四 |
| Go race 测试 | `go test -count=1 ./internal/<pkg> -race` | 三、四 |
| 后端 benchmark | `.\scripts\perf-baseline.ps1` | 一、二、三、四 |
| 前端 lint | `cd frontend && npm run lint` | 二 |
| 前端单测 | `cd frontend && npm test` | 二 |
| 前端交互性能 | `cd frontend && ALARIC_SMOKE_REPEAT=3 npm run smoke:interaction-performance` | 一、二、三 |
| 快速自检 | `.\scripts\personal-quick-check.ps1 -FastOnly` | 全部 |
| 提交前门禁 | `.\scripts\pre-commit-local.ps1 -PlanOnly` | 全部 |

退化判定：同机同命令 30% 以上退化需先解释原因再合并（沿用基线文档约定）。

## 不做什么

- 不在没有数据前重写前端或 DB（方向三的阶段 3.1 必须先做）。
- 不为追求 benchmark 数字重写稳定代码（方向四只加 benchmark，不改业务逻辑，除步骤 4.5 外）。
- 不把 benchmark 作为发布硬阻塞项（沿用基线文档约定）。
- 不在 smoke mock 场景下盲改后端 tree handler 期望 smoke 数据改善（方向二的 smoke 收益有限，真实大目录场景才是目标）。
- 不破坏既有架构边界（沿用 [ARCHITECTURE_BOUNDARY_REVIEW.md](ARCHITECTURE_BOUNDARY_REVIEW.md)）。
- 不引入真实 provider key 跑性能测试（沿用 [PERSONAL_WORKING_RULES.md](PERSONAL_WORKING_RULES.md) 安全边界）。

## 风险与回退总览

| 风险 | 影响范围 | 回退方式 |
|------|----------|----------|
| FileTree memo 引起渲染异常 | 方向二阶段 2.1 | 去掉 memo |
| tree cache 脏数据 | 方向二阶段 2.2 | 删除 cache 字段 |
| status 并行化数据竞争 | 方向三阶段 3.2 | 改回串行（`-race` 必须通过） |
| git 缓存导致状态感知延迟 | 方向三阶段 3.4 | 缩短或删除 git 缓存 |
| context 传播影响调用方 | 方向四步骤 4.5 | 保留兼容入口，必要时恢复 Web 侧调用到旧入口 |
| benchmark 退化 30%+ | 全部 | 先排查再决定是否回滚 |

## 完成判定

每个方向完成后：
1. 在 [DEV_PROGRESS.md](../DEV_PROGRESS.md) 记录当轮完成事项、验证结果和 secret handling。
2. 在 [PERFORMANCE_BASELINE_CURRENT.md](PERFORMANCE_BASELINE_CURRENT.md) 追加新基线数据。
3. 回写本文件对应方向的状态（待执行 → 已完成）。
4. 运行 `.\scripts\personal-quick-check.ps1 -FastOnly` 确认无回归。

全部四个方向完成后：
1. 在本文件顶部把"状态：待执行"改为"状态：已完成"。
2. 总结本轮性能优化收益，写入 [DEV_PROGRESS.md](../DEV_PROGRESS.md)。
3. 评估是否需要启动下一轮（如 worktree 池化、Registry 锁拆分等方向四数据驱动的后续优化）。
