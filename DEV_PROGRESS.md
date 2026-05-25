# Alaric - 开发进度
### 2026-05-25 - 发布检查收口：最终二进制产物构建
#### Completed
- 新增 `binary-build` release checklist 项，作为必选 action 检查，在临时目录构建最终 `alaric` / `alaric.exe` 产物。
- `binary-build` 会确认最终二进制文件存在且非空，验证范围补齐 `go build ./...` 只做包级编译、不产生交付物的问题。
- 新增 release 定义测试和真实二进制构建测试，构建产物写入系统临时目录并自动清理，不污染工作区。

#### Verification
- `go test -run "TestDefaultDefinitionsIncludeBinaryBuild|TestFrontendBuildSyncsGoEmbedAssets" -count=1 ./internal/release`
- `go test -run "TestRunnerBinaryBuildProducesArtifact" -count=1 ./internal/release`
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/release ./internal/app`
- `go build ./...`
- `git diff --check`

#### Current position
- release checklist 现在覆盖包级编译、最终二进制产物构建、前端 embed 构建同步、基础接口、首页和静态资源 smoke。下一步建议做一次真实运行中的 release checklist 关键项组合烟测，确认 Web API 调用路径与 UI 轮询路径都能拿到新检查结果。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段六子项：HealthTab 前端检查面板拆分
#### Completed
- 将 `frontend/src/components/inspector/HealthTab.tsx` 拆分为同目录模块：`healthTypes.ts`、`useHealthStatus.ts`、`HealthOverview.tsx`、`VisionStatus.tsx`、`DesktopStatus.tsx`、`healthCommon.tsx` 和 `healthUtils.ts`。
- `HealthTab.tsx` 现在聚焦面板编排、LSP/Git/会话/费用小区块和 diagnostics 列表；数据拉取、发布检查轮询、健康评分、Vision 分析表单、Desktop 状态展示和通用小组件已拆出。
- 没有额外创建空的 CredentialSummary/RuntimeHistory 模块，避免为了贴合文档名称制造当前没有独立职责的文件。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段六已完成。
#### Verification
- `npm run build`
- `npm run build:embed`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 6/7 阶段。
- 下一步推荐阶段七：按计划整理 `DEV_PROGRESS.md` 和历史开发文档归档入口，降低文档检索成本。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段六子项：Config 配置层拆分
#### Completed
- 将原 `internal/config/config.go` 的配置加载相关声明拆分为同 package 文件：`defaults.go`、`provider.go`、`project.go`、`hooks.go` 和 `validation.go`。
- `internal/config/config.go` 现在聚焦核心 `Config` schema、`Load`、全局配置入口和通用配置类型。
- 保留既有 `routing.go`、`config_test.go` 和 `routing_test.go` 边界不变。
- 保持 Provider 自动发现、`.alaric.toml` 解析、项目配置合并、Hook/Skill/MCP/LSP 规范化和默认值行为不变，仅做顶层声明移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段六进行中，Goal 和 Config 子项已完成，前端 `HealthTab` 待执行。
#### Verification
- `goimports` 整理 `internal/config/*.go`。
- `go test -count=1 ./internal/config`
- `go test -count=1 ./internal/config ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 5/7 阶段；阶段六 2/3 子项已完成。
- 下一步推荐继续阶段六：拆分前端 `frontend/src/components/inspector/HealthTab.tsx`，按类型、数据 Hook、概览、凭证、运行历史、Vision 和 Desktop 状态拆分。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段六子项：Goal 领域层拆分
#### Completed
- 将原 `internal/goal/goal.go` 的顶层声明按职责拆分为同 package 文件：`accounting.go`、`evaluation.go`、`events.go`、`manager.go`、`orchestrator.go`、`scheduler.go`、`snapshot.go`、`status.go`、`steps.go` 和 `task.go`。
- `internal/goal/goal.go` 现在聚焦 `Goal` 核心类型、构造函数、暂停、恢复、完成、失败和 checkpoint 保存逻辑。
- 保留既有 `evaluator.go` 和 `goal_test.go` 边界不变。
- 保持 Goal 状态机、预算统计、步骤管理、评估结果、调度队列和事件语义不变，仅做顶层声明移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段六进行中，Goal 子项已完成，`internal/config/config.go` 和前端 `HealthTab` 待执行。
#### Verification
- `goimports` 整理 `internal/goal/*.go`。
- `go test -count=1 ./internal/goal`
- `go test -count=1 ./internal/goal ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 5/7 阶段；阶段六 1/3 子项已完成。
- 下一步推荐继续阶段六：拆分 `internal/config/config.go`，按 schema、project、provider、hooks、validation 和 defaults 职责拆分。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 发布检查收口：Web 静态资源烟测
#### Completed
- 扩展 `web-http-smoke`，在 `/ping` 和 `/api/status` 之外增加 `/` 首页 HTML 检查。
- 从首页 HTML 中抽取本地 JS/CSS/SVG/PNG/ICO 资源路径并抽样请求，能够发现首页可返回但静态资源 404 导致空白页的上线风险。
- 更新 release checklist 描述和相关测试，包括静态资源缺失失败场景，以及 Web release handler 的 smoke fixture。

#### Verification
- `go test -run "TestRunnerHTTPSmoke|TestRunnerVisionSmoke" -count=1 ./internal/release`
- `go test -run "TestHandleReleaseChecklistPostSelectedWebSmoke|TestNewTestHandlerLiveHTTPSmoke" -count=1 ./internal/app`
- `go test -count=1 ./internal/release ./internal/app`
- `go build ./...`
- `git diff --check`

#### Current position
- release checklist 现在能验证后端基础接口、首页 HTML 和前端静态资源加载。下一步可以继续审查 `go-build` 是否需要生成最终二进制，或者做一次真实运行中的 release checklist 关键项烟测。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 发布检查收口：Windows 命令执行兼容
#### Completed
- 修复 release runner 在 Windows 上用 `powershell.exe -Command` 执行 shell 命令的问题，改为 `cmd.exe /C`，兼容 release checklist 中的 `cd frontend && ...` 链式命令。
- 新增默认命令执行回归测试，覆盖 `cd nested && echo ok` 这种链式命令，避免 Windows 发布检查再次退化。
- 实际执行 release runner 的 `frontend-build` 选项，确认 `cd frontend && npm run build:embed` 在当前 Windows 环境可以跑通并同步 Go embed 产物。

#### Verification
- `powershell.exe -NoProfile -Command "cd frontend && npm --version"` 复现旧 runner 兼容问题。
- `cmd.exe /C "cd frontend && npm --version"` 验证兼容执行方式。
- `go test -run "TestDefaultRunCommandSupportsChainedCommands|TestRunnerRunsSelectedChecksAndSkipsOthers" -count=1 ./internal/release`
- `go test -count=1 ./internal/release`
- release runner 真实选跑 `frontend-build` 通过。
- `go test -count=1 ./internal/release ./internal/app`
- `git diff --check`

#### Current position
- release checklist 的前端构建项现在同时具备 embed 同步和 Windows 命令执行兼容性。下一步可以继续审查 `go-build` 是否需要输出最终二进制产物，或者增强 `web-http-smoke` 对静态资源加载的验证。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 文档收口：发布构建与 embed 同步说明
#### Completed
- 更新 `README.md` 的快速开始和发布前验证命令，明确发布/单二进制构建必须使用 `npm run build:embed` 或 `scripts/build.bat`。
- 更新 `docs/USER_TEST_GUIDE.md` 的快速验收路径，要求前端构建走 `build:embed`，并说明会同步 `frontend/dist` 到 `internal/app/dist`。
- 更新 `docs/ENGINEERING_CLOSURE_PLAN.md` 的前端资源迁移说明，避免继续把 `npm run build` 误认为发布嵌入构建。

#### Verification
- `rg -n "npm run build" README.md docs/USER_TEST_GUIDE.md docs/ENGINEERING_CLOSURE_PLAN.md`
- `rg -n "build:embed" README.md docs/USER_TEST_GUIDE.md docs/ENGINEERING_CLOSURE_PLAN.md`
- `git diff --check`
- 差异敏感信息扫描仅命中文档中的安全说明文字，未发现真实 API key、token、密码或私密值。

#### Current position
- 前端构建、Go embed 同步、release checklist 和用户文档已经一致。下一步可以继续审查 release checklist 中是否还有“只验证底层、不验证交付物”的项目，例如最终二进制产物和静态资源加载烟测。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 工程收口：前端构建同步 Go embed
#### Completed
- 新增 `frontend/scripts/sync-embed.mjs`，将 `frontend/dist` 同步到 `internal/app/dist`，并保留 `.gitkeep`，避免构建后出现误删跟踪文件。
- 新增 `frontend` 的 `build:embed` 脚本，统一执行 TypeScript/Vite 构建和 Go embed 产物同步。
- 更新 `scripts/build.bat`、`scripts/build.sh` 与 release checklist 的 `frontend-build`，确保发布验证会同步嵌入资源，而不是只生成 `frontend/dist`。
- 新增 release 定义回归测试，防止 `frontend-build` 退回到只跑 `npm run build`。

#### Verification
- `cd frontend && npm run build:embed`
- `go test -run "TestFrontendBuildSyncsGoEmbedAssets|TestDefaultDefinitionsAreStable" -count=1 ./internal/release`
- `go test -count=1 ./internal/release ./internal/app`
- `go build ./...`
- `git diff --check`

#### Current position
- 前端生产构建、Go embed 同步和发布检查已经闭环。`internal/app/dist` 产物仍按 `.gitignore` 作为构建产物处理，不作为源码提交。
- 下一步建议继续收口发布前体验：补一个文档说明“开发构建”和“发布构建”的区别，或继续检查 release checklist 中其它可能只验证底层、不验证交付物的项目。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 工程收口：前端兜底回归锁定
#### Completed
- 为 `handleIndex` 加入可覆盖的前端文件系统入口，便于在测试中强制模拟 `frontend/dist` 不可用的场景。
- 新增回归测试，验证前端目录不可用时后端会返回外置的 `chatPage` fallback 内容，而不是直接失败。
- 这轮只增强了兜底路径的可测性，没有改变正式前端资源优先级或 API 行为。

#### Verification
- `go test -run "TestHandleIndexFallsBackToEmbeddedChatPage|TestCheckAPITokenAllowsStaticAssetsButProtectsAPI" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`

#### Current position
- 后端前端兜底链路已具备可回归验证，下一步可以继续对齐 `frontend/dist` 的真实构建产物与后端 fallback 页面，或者开始清理剩余的非功能性噪音文件。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 工程收口：Web 前端兜底页外置
#### Completed
- 将 `web.go` 内嵌的历史 fallback 前端页面提取到 `internal/app/chat_page_fallback.html`，并通过 `go:embed` 继续以 `chatPage` 变量对外提供。
- `handleIndex` 的行为保持不变：优先使用 `frontend/dist`，失败时仍回退到同一份旧版页面内容。
- `internal/app/web.go` 现在只保留一个极小壳子，继续为历史测试和兜底逻辑保留兼容性。

#### Verification
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描仅命中文档或既有安全说明，未发现真实 API key、token、密码或私密值。

#### Current position
- `web.go` 已从巨型文件降到兜底壳子，前端历史页面也已外置，下一步可以继续把 `frontend/` 的实际构建产物和后端兜底页做一致性收敛，或转向清理剩余文档/工作区噪音。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 工程收口：Web 顶部辅助定义拆分
#### Completed
- 将 `web.go` 顶部残留的会话推荐响应、会话获取与创建 helper 拆到 `internal/app/web_session_runtime.go`。
- 将权限 diff 类型拆到 `internal/app/web_permission_types.go`，将 Web 常量上限拆到 `internal/app/web_limits.go`，将请求计数器拆到 `internal/app/web_counter.go`，将通用文本截断 helper 拆到 `internal/app/web_text_helpers.go`。
- `internal/app/web.go` 现在只保留旧版内嵌 `chatPage` 入口，未改动 API 行为、JSON 字段、权限审批、会话创建或状态聚合逻辑。

#### Verification
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描仅命中文档或前端提示中的安全说明文字，未发现真实 API key、token、密码或私密值。

#### Current position
- `web.go` 的 Go helper 已基本拆空，剩余主要是历史内嵌前端页面字符串 `chatPage`。
- 下一步建议进入前端资源迁移专项：先制定 `chatPage` 到 `frontend/` 与 `go:embed` 的迁移清单，再按 CSS、HTML 模板、JS runtime、测试 marker 四类分批迁移，避免一次性破坏 Web UI。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web system helper 拆分
#### Completed
- 将 `startWorkspaceEditorCommand`、`webWorkingDir`、`nativeFolderPicker` 和 `runShellCmd` 从 `internal/app/web.go` 拆到 `internal/app/web_system_helpers.go`。
- 将 `webStartRequest` 和 `webStartImage` 补入 `web_core_types.go`，保持 `/api/start` 请求类型和图片输入结构集中在核心类型文件。
- 本轮只移动系统/工作目录 helper，不修改 workspace 打开文件、status action、自动验证或项目状态上下文逻辑。
#### Verification
- `go test -run "TestHandleStatus|TestHandleWorkspace|TestWorkspace|TestHandleGitDiff|TestNewTestHandlerCoreHTTPSmoke|TestPlanWebStart" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 的系统/工作目录 helper 已拆出，剩余 Go 代码主要是 session helper、权限 diff 类型、会话推荐类型、常量和 `chatPage` 大字符串。
- 下一步建议拆 `web_session_runtime.go`，之后再考虑把权限 diff 类型和常量收敛到对应文件；`chatPage` 继续最后单独迁移。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web Agent governance 拆分
#### Completed
- 将 `webAgentGovernance`、`maxToolCallsPerTurn`、`agentGovernanceForSession`、`clampNonNegative` 和 `countResultsByStatus` 从 `internal/app/web.go` 拆到 `internal/app/web_agent_governance.go`。
- 拆分后 Agent 线程接口、Agent 运行接口和 `/api/status` 继续通过同一组治理摘要 helper 读取限制与计数。
- 保持 JSON 字段、Agent governance 策略、线程计数和事件上限计算逻辑不变。
#### Verification
- `go test -run "TestHandleAgent|TestAgent|TestHandleStatus|TestNewTestHandlerCoreHTTPSmoke" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 的 Agent governance helper 已拆出，剩余 Go 代码主要是系统/工作目录 helper、session helper、少量共享类型和 `chatPage` 大字符串。
- 下一步建议拆 `web_system_helpers.go` 或 `web_session_runtime.go`，继续避免触碰 `chatPage`。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web 类型定义并行拆分
#### Completed
- 按并行拆分计划将 `internal/app/web.go` 顶部类型定义拆到 `web_core_types.go`、`web_status_types.go`、`web_git_types.go` 和 `web_workspace_types.go`。
- `web_core_types.go` 承载 `webServer`、`webSession`、`pollRequest`、Harness 抽象和核心运行态类型。
- `web_status_types.go` 承载状态、历史、测试摘要、日志和凭据摘要类型；`web_git_types.go` 承载 Git 摘要与 Git diff 响应类型；`web_workspace_types.go` 承载 workspace 树、文件、搜索、打开和保存响应类型。
- 本轮只移动类型定义，不修改 handler、helper、API JSON 字段或 `chatPage`。
#### Verification
- `go test -run "TestHandleStatus|TestHandleWorkspace|TestHandleGitDiff|TestNewTestHandlerCoreHTTPSmoke|TestPlanWebStart|TestWebPermissionBroker" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描仅命中被移动的 `TokensUsed/TokensLimit` 字段名，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 顶部核心类型已按领域拆出，剩余 Go 代码主要是工作目录/shell helper、Agent governance helper、session helper、少量共享类型和 `chatPage` 大字符串。
- 下一步建议串行拆 `web_agent_governance.go`，再拆 session/system helper；`chatPage` 继续保持最后单独迁移。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web runtime event helper 拆分
#### Completed
- 将 `pollRequest.appendEvent`、`webSessionMessageCount`、`webStatusEvent`、`webStatusEventForHarness`、`webStepEvent` 和 `webStepEventForHarness` 从 `internal/app/web.go` 拆到 `internal/app/web_runtime_events.go`。
- 保持会话创建、权限审批、状态接口和前端 `chatPage` 不变，本轮只移动运行态事件派发与 harness event 转换 helper。
- 拆分后 SSE 通知、status event、step_update event 和 harness tool/turn/error 映射逻辑保持原行为。
#### Verification
- `go test -run "TestWebStatusEventForHarness|TestWebStepEventForHarness|TestHandleStart|TestHandlePoll|TestHandleAbort|TestPollRequestDenyPendingPermissions|TestRuntimeLogSummary" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 的路由/中间件、静态前端服务入口、Git 摘要、权限审批和 runtime event helper 均已拆出，剩余主要是工作目录/shell helper、Agent governance helper、session 创建 helper、共享类型和 `chatPage` 大字符串。
- 下一步建议继续拆 Agent governance 或 session helper，仍保持不触碰 `chatPage`。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web 权限审批 helper 拆分
#### Completed
- 将 Web 权限审批相关 helper 从 `internal/app/web.go` 拆到 `internal/app/web_permission.go`，包括会话级权限缓存、pending permission 注册/解析/取消、权限 broker、权限 key/preview/diff 生成和 diff 行裁剪工具。
- 保留 `pollRequest.appendEvent`、status event 和 harness step event 在原运行态位置，避免把通用 SSE/event 通道混入权限文件。
- 本轮未修改 `/api/permission` 行为、权限缓存语义、工具 diff 预览结构或前端权限展示。
#### Verification
- `go test -run "TestWebPermissionBroker|TestWebPermissionDiff|TestHandlePermission|TestPollRequestDenyPendingPermissions|TestRuntimeLogSummaryRecordsPermissionToolOnly|TestHandleStartIncludesToolDiff" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 的路由/中间件、静态前端服务入口、Git 摘要 helper 和权限审批 helper 均已拆出，剩余主要是 session/runtime 辅助函数、governance helper、共享类型和 `chatPage` 大字符串。
- 下一步建议继续拆 runtime/session event helper，仍保持不触碰 `chatPage`。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web Git 摘要 helper 拆分
#### Completed
- 将 `webGitSummaryFor`、`parseWebGitStatus`、`webGitFileGroup`、`finalizeWebGitSummary`、`gitStatusName`、`attachWebGitDiff` 和 `runGitSummaryCommand` 从 `internal/app/web.go` 拆到 `internal/app/web_git_summary.go`。
- 将 `goTestPackageLineRE` 移到实际使用它的 `internal/app/web_events.go`，避免 Git 摘要拆分时把测试事件解析依赖留在错误位置。
- 本轮只移动 Git 状态摘要和 diff 统计相关 helper，不修改 `/api/status`、`/api/git/diff`、workspace diff 或前端展示行为。
#### Verification
- `go test -run "TestHandleStatus|TestHandleGitDiff|TestWebGitSummary|TestNewTestHandlerCoreHTTPSmoke" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 的路由/中间件、静态前端服务入口和 Git 摘要 helper 均已拆出，剩余主要是会话/权限/runtime 辅助函数、共享类型和 `chatPage` 大字符串。
- 下一步建议继续拆权限审批相关 helper 或运行态事件 helper，仍保持不触碰 `chatPage`。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web 静态前端服务入口拆分
#### Completed
- 复查后确认 Web API handler 已基本按领域拆到 `web_start.go`、`web_runtime.go`、`web_workspace.go`、`web_misc_handlers.go` 等文件，`web.go` 当前主要剩余共享类型、helper 和内嵌前端内容。
- 将 `go:embed dist/*`、`frontendFS()` 和 `handleIndex` 静态前端服务入口拆到 `internal/app/web_frontend.go`。
- 新增 `webContentType` 封装扩展名到 Content-Type 的映射，保持原有 HTML、JS、CSS、SVG、PNG、ICO 响应类型不变。
- 本轮仍未迁移 `chatPage` 大字符串，避免前端资源迁移和后端结构拆分混在一起。
#### Verification
- `go test -run "TestNewTestHandlerCoreHTTPSmoke|TestWebListenAddr|TestWebDisplayURL" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描无匹配，未发现真实 API key、密码或私密值。
#### Current position
- `web.go` 第一阶段后端启动/路由/中间件拆分和静态前端服务入口拆分均已完成，巨型文件压力继续下降。
- 下一步建议继续拆 `web.go` 中仍留存的共享 helper，优先选择纯函数或单一职责 helper，不碰 `chatPage` 前端大字符串。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。


### 2026-05-25 - 工程收口：Web 后端路由与中间件第一阶段拆分
#### Completed
- 将 `internal/app/web.go` 中的 Web 安全头、API Token 校验、本地访问判断和用户友好错误处理拆到 `internal/app/web_middleware.go`。
- 将 `NewTestHandler`、路由注册、`RunWeb`、监听地址解析和展示 URL 逻辑拆到 `internal/app/web_server.go`。
- 保留 `handleIndex`、内嵌前端回退和业务 handler 在原文件中，未触碰前端布局、移动端逻辑或 API 行为。
- 新增 `newWebServer`、`routes`、`registerRoutes` 作为后续继续拆分的稳定入口，减少 `web.go` 巨型文件维护压力。
#### Verification
- `go test -run "TestWebListenAddr|TestWebDisplayURL|TestNewTestHandlerCoreHTTPSmoke|TestCheckAPIToken" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描：仅命中本轮移动的普通 `token`/`Bearer` 认证代码文本，未发现真实 API key、密码或私密值。
#### Current position
- 工程收口计划中，根目录产物清理、Claude 工作树收口、`web.go` 后端路由/中间件第一阶段拆分均已完成。
- 下一步建议继续按低风险顺序推进：先评估是否把 Web API handler 再按领域拆分，或开始前端资源提取到 `frontend/` 并通过 `go:embed` 统一加载。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 阶段二：自动任务计划与执行循环闭环

#### Completed
- 为代码修改、调试修复、UI 验证和验证构建类任务新增内部执行循环策略，进入 Harness 前自动注入“读取上下文、最小改动、运行验证、失败有限重试、最终报告”的系统指令。
- Web `/api/start` 新增 `execution_loop` 事件，前端聊天流用一条系统消息展示当前任务已启用执行闭环，不新增复杂 UI 入口。
- 调整自动验证触发顺序：从请求刚开始改为 Harness 成功完成后再运行，避免代码尚未改完就提前验证。
- 当自动验证失败且执行循环允许重试时，后端会基于失败摘要追加一次修复提示，重新创建 Harness 执行一次修复回合，然后再次运行验证并输出最终验证摘要。

#### Verification
- `go test -count=1 ./internal/app -run "TestPlanWebStart_(AttachesTaskIntentMetadata|InjectsExecutionLoopForChangeTasks|DoesNotInjectExecutionLoopForQuestions)|TestHandleStart(EmitsValidationSummary|RunsAutoValidationAfterHarnessCompletes|IncludesHeavyValidationWhenEnabled|RetriesOnceAfterValidationFailure)|TestAutoValidationIDs|TestWebExecutionSummaryEvent"`
- `cd frontend && npm run build`

#### Current position
- Codex-like 阶段二已经从“只有意图和验证建议”推进到“执行策略注入 -> Harness 执行 -> 验证 -> 失败最多一次修复重试 -> 最终验证摘要”的后端闭环。
- 下一步建议继续做阶段四最小审查 UI：让最终聊天结果能直接跳到变更、验证结果和 Agent 活动，而不是新增大面板。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或私有值。

### 2026-05-24 - 桌面软件操作能力方案

#### Completed
- 新增桌面软件操作能力的分阶段方案文档，覆盖只读观察、低风险输入、视觉反馈闭环、应用适配器和企业级治理。
- 方案明确了第一轮最小可交付：窗口列表、活动窗口、截图、截图分析、状态展示和基础策略拒绝。
- 明确当前项目已有浏览器工具、VisionService、权限审批和工具事件基础，可作为桌面自动化的前置能力。

#### Verification
- 文档新增与索引更新。
- `git diff --check`
- 没有写入真实 API key、token、password、bearer value 或 private value。

#### Current position
- 桌面自动化还处于方案阶段，尚未开始后端实现。
- 下一步建议先做 Phase 1，只落地只读窗口与截图观察，不直接开放鼠标键盘操作。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - OpenAI-compatible 纯文本兼容修复与真实 Grok 出图验证

#### Completed
- 修复 OpenAI-compatible provider 的纯文本消息请求格式：纯文本消息使用传统 `content: "..."`，只有图片或混合内容时才使用 content blocks。
- 该修复解决了部分兼容端点对 `content: [{type:"text"}]` 支持不完整的问题，Grok 出图代理可通过现有 XAI/OpenAI-compatible provider 路径返回图片 Markdown 链接。
- 保持 native image 输入路径不变，带图片附件的消息仍使用 `image_url` blocks。
- 用真实 MiniMax key 验证 MiniMax Provider 路径：返回最终文本 `ALARIC_MINIMAX_OK`，`<think>` 内容被拆为 reasoning。
- 用真实 Grok 出图 key 验证 XAI/OpenAI-compatible Provider 路径：返回 `![image](https://grok.mpp.pp.ua/...)` 图片链接。
- 临时烟测文件已删除；没有把真实 key 写入仓库。

#### Verification
- `go test -count=1 ./internal/provider -run "TestOpenAIConvertMessages(UsesStringForTextOnlyContent|IncludesNativeImageURL)|TestParseResponse_SplitsThinkTags"`
- `go test -count=1 ./internal/provider`
- `go test -count=1 ./internal/app -run "TestWebVisionCapabilities|TestHandleStatus|TestPlanWebStart_.*Image"`
- `git diff --check`
- 真实服务烟测只通过临时环境变量读取 `MINIMAX_API_KEY` 和 `GROK_IMAGE_API_KEY`，未写入文件或提交。

#### Current position
- MiniMax 聊天模型和 Grok 出图兼容端点都已经通过真实 provider 层验证。
- 下一步建议把 Grok 出图配置入口整理成文档或示例配置，明确它是 OpenAI-compatible chat endpoint 返回图片 Markdown 链接，而不是项目内置独立 image generation API。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 自动验证聊天流完整展示

#### Completed
- 检查前端聊天流 `validation_start` 和 `validation_summary` 展示逻辑，发现验证项会被截断到前 4 项。
- 去掉验证事件展示的 4 项截断，确保开启重型验证后 Go、前端 lint、前端 build、diff、secret scan 等结果都能完整显示在聊天流里。
- 保留 `execution_summary` 的简短建议展示不变，避免普通任务摘要过长。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- 重型验证链路已经覆盖设置页、设置 API、`/api/start` 自动验证行为，以及聊天流结果展示。
- 下一步建议做一次真实 Web 聊天流烟测，观察 `validation_start` / `validation_summary` 在页面中的实际文案和顺序。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 自动验证重型开关 `/api/start` 回归覆盖

#### Completed
- 为 Web `/api/start` 自动验证链路补充回归测试，覆盖 `AutoRunHeavyValidation = true` 时会把推荐策略里的重型项交给自动验证 runner。
- 测试使用真实任务意图和验证策略推导路径，不绕过 `handleStart`，避免只测底层过滤函数。
- 当前输入“修改前端 UI 后请完整验证构建”会推荐并自动运行 `frontend-lint` 和 `frontend-build`；默认关闭路径已有 `TestHandleStartEmitsValidationSummary` 覆盖只跑轻量检查。

#### Verification
- `go test -count=1 ./internal/app -run "TestHandleStart(EmitsValidationSummary|IncludesHeavyValidationWhenEnabled)|TestAutoValidationIDs"`
- `git diff --check`

#### Current position
- 重型验证开关已完成设置 API、设置页、真实 UI 往返、以及 `/api/start` 后端行为回归覆盖。
- 下一步建议继续从聊天流事件层做一次检查：确认开启重型验证后前端能展示 `validation_start` 和 `validation_summary` 的重型检查结果。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 设置页真实交互烟测与可用性修复

#### Completed
- 跑通 Web 设置页真实浏览器烟测，覆盖 `Ctrl+,` 打开设置、点击“自动运行重型验证”、写入 `/api/settings`、重新读取确认、再恢复关闭。
- 修复首次引导弹窗层级高于设置面板导致设置可见但不可点击的问题，将设置面板层级提升到高于引导层。
- 修复设置页通用开关行只有右侧滑块可点的问题，改为整行 `switch` 可点击，并支持 Enter 和空格键切换。
- 烟测产生的 `.alaric/settings.json` 本地运行配置改动已恢复，不纳入提交。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "TestHandleSettingsUpdatesHeavyValidationFlag|TestAutoValidationIDsFiltersToSafeChecks|TestAutoValidationIDsIncludesHeavyWhenEnabled"`
- Playwright 浏览器烟测：`auto_run_heavy_validation` 从 `false` 切到 `true`，再恢复为 `false`，请求体分别为 `{"auto_run_heavy_validation":true}` 和 `{"auto_run_heavy_validation":false}`。
- `git diff --check`
- 本轮改动 diff 敏感信息扫描无匹配，没有写入真实 API key、token、password、bearer value 或 private value。

#### Current position
- 重型验证开关不仅完成前后端接线，也已经通过真实 Web UI 往返验证。
- 下一步建议从 `/api/start` 端到端路径继续烟测：开启重型验证后确认自动验证会包含重型检查，关闭后确认只跑轻量检查。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 少 UI 强编排：重型验证前端开关

#### Completed
- 将后端 `auto_run_heavy_validation` 开关接入前端设置状态，启动时会从 `/api/settings` 读取当前值。
- 在设置面板的“AI 改动审批模式”区域加入“自动运行重型验证”开关，默认保持关闭；开启后才允许自动验证执行 `go test`、前端 lint 和 build 这类重型检查。
- 修复本轮设置页插入过程中出现的中文乱码和 Section 外层错位问题，保留少 UI、强后端编排的产品方向。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "TestHandleSettingsUpdatesHeavyValidationFlag|TestAutoValidationIDsFiltersToSafeChecks|TestAutoValidationIDsIncludesHeavyWhenEnabled"`
- `git diff --check`
- 本轮改动 diff 敏感信息扫描无匹配，没有写入真实 API key、token、password、bearer value 或 private value。

#### Current position
- 自动验证链路已经具备“默认轻量自动验证 + 可配置重型验证”的前后端闭环。
- 下一步建议继续做真实 Web 交互烟测，确认设置页开关写入后能影响下一次 `/api/start` 的自动验证行为。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 少 UI 强编排：重型验证确认切片

#### Completed
- 给自动验证增加了后端开关 `auto_run_heavy_validation`，默认关闭。
- 默认情况下只自动跑轻量白名单检查；打开开关后，`go-test-short`、`frontend-lint`、`frontend-build` 才会进入自动验证。
- `settings` API 支持读取和写入这个字段，相关单测也已经补上。

#### Verification
- `go test -count=1 ./internal/app -run "TestAutoValidationIDsFiltersToSafeChecks|TestAutoValidationIDsIncludesHeavyWhenEnabled|TestHandleSettingsUpdatesHeavyValidationFlag|TestHandleStartEmitsValidationSummary"`
- `go test -count=1 ./...`
- `git diff --check`
- 本轮改动文件的密钥扫描无匹配。

#### Current position
- 少 UI 强编排现在支持“轻量自动验证默认开启、重型验证可配置确认”的分层策略。
- 下一步如果继续推进，可以把这个后端开关再接到前端设置页，但不建议立刻增加新的 UI 主入口。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 少 UI 强编排：自动验证聊天反馈切片

#### Completed
- React 聊天流新增 `validation_start` 和 `validation_summary` 事件处理。
- 自动验证开始时显示检查项，结束时显示通过、失败或跳过状态，并在失败时附带短摘要。
- 继续沿用 system 消息，不新增前端面板、标签页或按钮。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "TestHandleStartEmitsValidationSummary|TestAutoValidationIDsFiltersToSafeChecks"`
- `git diff --check`
- 本轮改动文件的密钥扫描无匹配。

#### Current position
- 少 UI 强编排已经具备“识别任务 -> 推荐验证 -> 安全自动验证 -> 聊天流反馈”的闭环。
- 下一步可考虑把更重的 `go test` / `frontend lint/build` 作为用户可配置或需确认的自动验证项。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 少 UI 强编排：保守自动验证触发切片

#### Completed
- 新增后端自动验证触发器，只对白名单里的 `git-diff-check` 和 `secret-scan` 做异步运行，不把 `go test` 或 `frontend build` 这类较重命令自动塞进启动链路。
- Web `/api/start` 在执行摘要后会尝试启动自动验证，并通过 `validation_start` / `validation_summary` 事件回写结果。
- 自动验证复用现有 release checklist 的执行与脱敏能力，前端仍然只看聊天流事件，不新增独立验证面板。

#### Verification
- `go test -count=1 ./internal/app -run "TestAutoValidationIDsFiltersToSafeChecks|TestHandleStartEmitsValidationSummary|TestWebExecutionSummaryEvent|TestInferValidationStrategy"`
- `go test -count=1 ./...`
- `cd frontend && npm run build`
- `git diff --check`
- 本轮改动文件的密钥扫描无匹配。

#### Current position
- Codex-like 少 UI 强编排已经从“识别任务 -> 给出建议验证 -> 保守自动验证”闭环到可执行状态。
- 下一步建议只继续做验证结果摘要优化，或者把更复杂的检查仍然保留给用户手动触发。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 少 UI 强编排：执行摘要事件切片

#### Completed
- Web `/api/start` 在启动状态后新增 `execution_summary` 事件，把后端识别到的任务类型、置信度和建议验证项轻量暴露给聊天流。
- React 聊天流新增 `execution_summary` 处理逻辑，用一条 system 消息展示“已识别任务 + 建议验证”，不新增面板、标签页或复杂前端入口。
- 摘要事件只暴露验证项 `id/title`，不把完整命令、原因或敏感上下文塞进前端摘要。

#### Verification
- `go test -count=1 ./internal/app -run "TestWebExecutionSummaryEvent|TestInferValidationStrategy|TestPlanWebStart_AttachesTaskIntentMetadata"`
- `go test -count=1 ./...`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`
- 密钥扫描仅命中仓库已有测试用假 key 样例，没有发现本轮新增真实凭据。

#### Current position
- Codex-like 少 UI 强编排已完成三个后端基础切片：任务意图识别、验证策略推导、执行摘要事件。
- 下一步建议做“保守自动验证触发”：只对低风险本地检查做可控执行，并把结果回写为同一聊天流里的简短验证摘要。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。
### 2026-05-24 - 少 UI 强编排：自动验证策略切片

#### Completed
- 新增后端验证策略推导，根据 `task_intent` 和当前 Git 变更文件推荐验证清单。
- Web `/api/start` 在启动 metadata 和 status 事件中附加 `validation_strategy`。
- 当前仅生成推荐策略，不自动执行命令，不新增前端入口。
- 覆盖 Go、前端、UI/视觉、文档、PR/提交前和默认轻量检查场景。

#### Verification
- `go test -count=1 ./internal/app -run "TestInferValidationStrategy|TestPlanWebStart_AttachesTaskIntentMetadata|TestInferWebTaskIntent"`
- `go test -count=1 ./internal/app`

#### Current position
- 后端已经具备任务意图和推荐验证清单两个基础能力。
- 下一步可以把验证策略接入执行摘要或自动验证触发点，但仍应保持少 UI。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - 少 UI 强编排：任务意图识别切片

#### Completed
- 新增后端任务意图分类器，识别普通输入属于问答、代码修改、调试修复、UI/视觉验证、测试构建、文档或 PR 准备等类型。
- Web `/api/start` 在普通任务和需要继续进入 Harness 的 prompt command 中附加 `task_intent` metadata。
- 启动状态事件会携带 `task_intent`，为后续自动验证策略和简洁进度反馈提供基础。
- 没有新增前端入口或标签页。

#### Verification
- `go test -count=1 ./internal/app -run "TestInferWebTaskIntent|TestPlanWebStart_AttachesTaskIntentMetadata|TestPlanWebStart_GoalCommandContinuesToHarness|TestPlanWebStart_ClearCommandIsLocal"`
- `go test -count=1 ./internal/app`

#### Current position
- 少 UI 强编排的第一步已经落地：后端能识别任务意图，但还没有根据意图自动选择验证命令。
- 下一步建议实现自动验证策略，基于 `task_intent` 和变更范围决定运行哪些测试/构建/视觉检查。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - Codex-like 少 UI 强编排方案

#### Completed
- 新增 `docs/codex-like-orchestration-plan.md`，记录少 UI、强编排的后续优化方向。
- 明确后续不再通过大量前端标签承载能力，而是优先做任务意图识别、自动验证策略、执行摘要事件和隐藏式多 Agent。
- 在 `docs/INDEX.md` 中加入新方案文档入口。

#### Verification
- 文档内容审查。

#### Current position
- 后续优化方向已经从“前端铺功能”调整为“统一输入 + 后端编排 + 最小审查 UI”。
- 下一步建议从任务意图识别和自动验证策略开始实现。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - 前端收敛：撤回任务闭环入口

#### Completed
- 撤回新增的“任务闭环”独立面板和左侧导航入口。
- 明确后续方向：不把所有能力铺成前端标签，而是保持少量入口，通过统一输入、上下文识别、命令面板和已有审查界面承载能力。
- 保留已有 Agent 审查可见性优化，因为它属于已有面板内的信息补强，不额外增加全局功能入口。

#### Verification
- 待本轮执行前端 lint/build。

#### Current position
- P0 本地闭环方向调整为“少 UI、强上下文、自动串联能力”。
- 下一步应优先做输入侧和上下文侧能力：让用户一句话触发计划、执行、验证、审查，而不是新增更多显式面板。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - 任务闭环操作按钮

#### Completed
- 在任务闭环面板的“验证构建与测试”步骤中加入“运行检查”按钮。
- 该按钮复用现有 `/api/release/checklist`，支持异步任务轮询，不新增后端链路。
- 重写任务闭环面板为干净中文，并保留跳转到 Goal、Agent、Health、Changes、Review 的入口。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- 任务闭环面板已经从纯导航升级为可直接触发验证检查。
- 下一步可以继续补视觉分析快捷入口和完成后建议动作。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - 任务闭环向导

#### Completed
- 新增了一个任务闭环面板，串起计划、执行、验证、视觉检查、审查和复盘几个入口。
- 左侧导航增加了“任务闭环”入口，右侧增加了对应的总览面板。
- 仍然不改底层执行链路，只补前端引导和状态可见性。

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- P0 的本地任务闭环开始从“看得见”走向“一条线能走通”。
- 下一步可以继续补：更明确的步骤完成状态、视觉分析入口收敛、以及完成后的建议动作。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - 本地任务闭环 UI 切片

#### Completed
- 给 Agent 卡片补充了工作树路径展示、变更数量与测试状态的更清晰提示。
- 给 Agent 审查弹窗补充了工作树信息，并把主要操作文案统一为中文。
- 保留现有 review/apply/PR 流程不变，只强化了本地任务闭环的可见性。

#### Verification
- `cd frontend && npm run lint`

#### Current position
- 本地任务闭环的 P0 切片已经开始落地。
- 下一步可以继续把 Goal / Agent / Review / Vision 的信息串成更完整的一条运行向导。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-23 - Codex 功能对比整理

#### Completed
- 对比了当前 Alaric 项目能力与当前 OpenAI Codex 产品能力。
- 新增 `docs/codex-feature-comparison-2026-05-23.md`，包含功能矩阵、Alaric 优势、Codex 优势、差距和优先补齐方案。
- 在 `docs/INDEX.md` 中加入了新对比文档入口。

#### Verification
- 复查了 README、用户测试指南、开发进度记录，以及 Web / app / agent / worktree / automation / vision / provider 相关代码路径。
- 查阅了 Codex 官方产品与文档口径，确认当前的云端、CLI / IDE / App、PR 审查、自动化、worktree、多模态和团队工作流定位。

#### Current position
- 本地编程智能体能力整体已经比较强。
- 和完整 Codex 相比，最大差距仍然是托管云端任务执行、连接式 IDE / App / GitHub / 账号入口、GitHub 原生 PR 审查自动化、常驻团队自动化以及企业治理。

#### Secret handling
- 没有写入真实 API key、token、password、bearer value 或 private value。


### 2026-05-23 - Vision Phase 6: Anthropic vision adapter

#### Completed
- Added an Anthropic `VisionService` adapter that uses the Messages API image block format with base64 image source.
- Wired `vision.provider = "anthropic"` through config normalization, app browser-tool injection, and Web `/api/status` capability reporting.
- Added mocked HTTP coverage for the Anthropic request shape and response parsing.
- Added a commented Anthropic vision example to `.z9.example.toml`.

#### Verification
- `go test -count=1 ./internal/provider -run "Test(AnthropicVisionService|GeminiVisionService|OpenAIVisionService)"`
- `go test -count=1 ./internal/app -run "TestWebVisionCapabilities(Anthropic|Gemini|OpenAI)Adapter|TestHandleStatus"`
- `go test -count=1 ./internal/config -run "TestLoadProjectConfigFromTOML"`

#### Current position
- Vision now supports OpenAI-compatible, Gemini, and Anthropic adapters for screenshot analysis.
- Remaining planned work: native multimodal message routing for models that can consume images directly, without a separate vision adapter hop.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase 5: Gemini vision adapter

#### Completed
- Added a Gemini `VisionService` adapter using the existing Google GenAI SDK and inline image parts.
- Wired `vision.provider = "gemini"` through config normalization, app browser-tool injection, and Web `/api/status` capabilities.
- Added mocked HTTP coverage for Gemini request shape and response parsing.
- Added a safe commented Gemini vision example to `.z9.example.toml`.

#### Verification
- `go test -count=1 ./internal/provider -run "Test(GeminiVisionService|OpenAIVisionService)"`
- `go test -count=1 ./internal/app -run "TestWebVisionCapabilities(Gemini|OpenAI)Adapter|TestHandleStatus"`
- `go test -count=1 ./internal/config -run "TestLoadProjectConfigFromTOML"`
- `go test -count=1 ./internal/provider ./internal/app ./internal/config`

#### Current position
- Vision now supports OpenAI-compatible adapters and Gemini as dedicated screenshot-analysis providers.
- Remaining planned work: Anthropic vision adapter and native multimodal message routing for models that support image input directly.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase 4: release visual smoke check

#### Completed
- Added `web-vision-smoke` to the release checklist definitions as an optional action check.
- Implemented the release runner action by calling `/api/vision/analyze` against the running Web base URL and validating that a vision observation is returned.
- Added runner coverage for the new visual smoke action and reran Web release/vision focused tests.

#### Verification
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run "ReleaseChecklist|VisionAnalyze"`

#### Current position
- The Vision roadmap now has status visibility, a direct Web API, a Health-panel control, and a release-checklist visual smoke hook.
- Remaining planned work: provider expansion beyond OpenAI-compatible vision and deeper native multimodal message routing.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase 3: Health panel analyze control

#### Completed
- Added a visible Vision analyze control to the Web Health panel.
- Users can enter a URL, adjust the prompt, run screenshot analysis, and see the returned mode, summary, and risk flags.
- The control calls the new `/api/vision/analyze` endpoint and preserves adapter/fallback behavior from the backend.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Vision Phase 3 now has status visibility, a Web API entry, and a visible UI control for user testing.
- Remaining planned work: add visual smoke checks to the release checklist and optionally broaden provider adapters beyond OpenAI-compatible endpoints.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase 3: Web screenshot analyze entry

#### Completed
- Added `POST /api/vision/analyze` as a direct Web entry for screenshot analysis.
- The handler reuses the existing browser tool and injected vision service, so it follows the current adapter/fallback configuration instead of inventing a parallel image pipeline.
- Added regression tests for missing URL validation and the fallback analysis path.
- Added a `Close()` helper on the browser tool so the temporary Web analysis instance can release Chrome contexts cleanly.

#### Verification
- `go test -count=1 ./internal/app -run "TestHandleVisionAnalyzeRequiresURL|TestHandleVisionAnalyzeUsesFallbackVision|TestHandleStatus|TestWebVisionCapabilitiesOpenAIAdapter"`
- `go test -count=1 ./internal/tools -run "TestBrowserTool_ScreenshotAnalyze|TestFallbackVisionServiceAnalyze"`

#### Current position
- Vision Phase 3 now has a usable Web API entry point in addition to the status panel and config example.
- Remaining planned work: add a visible front-end control for invoking screenshot analysis, then add visual smoke checks to the release checklist.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase 3: status UI and local config example

#### Completed
- Added a Vision status panel to the Web Health tab using the existing `/api/status.vision` payload.
- The panel shows whether runtime vision is using native, adapter, fallback, or unsupported mode, plus provider/model and status text.
- Added a disabled-by-default `[vision]` example to `.z9.example.toml` with safe environment-variable guidance.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "TestHandleStatus|TestWebVisionCapabilitiesOpenAIAdapter"`

#### Current position
- Vision Phase 3 has the first user-visible status loop: users can tell whether screenshot analysis is real adapter vision or local fallback before testing.
- Remaining planned work: add an explicit Web "analyze screenshot" action, then add visual smoke checks to the release checklist.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Product acceptance smoke

#### Completed
- Built `alaric.exe` from `./cmd/alaric` and used the binary for Web product acceptance.
- Smoke-tested Web status, settings, sessions, session readback, session events, Agent dry-run, workspace tree/file/search, clean-worktree Git diff behavior, release checklist async polling, `/status` slash execution, real DeepSeek LLM response, and message persistence.
- Captured a real Chromium screenshot through the Playwright CLI to confirm the Web UI renders.

#### Verification
- `go build -o alaric.exe ./cmd/alaric`
- Web API smoke on `http://127.0.0.1:9876` returned `ok` for `/ping` and valid model/provider metadata for `/api/status`.
- Core API smoke passed: `/api/session/new`, `/api/session`, `/api/sessions`, `/api/session/events`, `/api/settings`, `/api/agent/threads`, `/api/agent/run` with `dry_run`, `/api/workspace/tree`, `/api/workspace/file`, `/api/workspace/search`, and async `/api/release/checklist`.
- Real LLM smoke passed with locally configured `DEEPSEEK_API_KEY`; the session persisted the user/assistant messages.
- Browser smoke passed via `npx playwright screenshot`; temporary screenshot and temporary scripts were not committed.

#### Current position
- Product acceptance fast path is green for the core Web workflow and real provider execution.
- Observed non-blocking API nuance: `/api/poll` for `/status` slash execution emits `content_done` and final status events, but the `done` boolean remains false. The UI can still consume the completion event, but normalizing `done` would make API polling semantics clearer.
- Remaining work is optional manual exploratory testing in the user's preferred browser and deployment packaging.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Vision Phase 2: OpenAI-compatible vision adapter

#### Completed
- Added `VisionConfig` with disabled-by-default project configuration for a dedicated vision provider.
- Added an OpenAI-compatible `VisionService` adapter that sends screenshots to the Responses API as `input_image` content.
- Wired configured vision service injection into browser tools created by the main app and per-agent worktree tool factories.
- Updated `/api/status` vision reporting to show adapter capability when configured, or fallback status otherwise.
- Added mocked HTTP coverage for the vision adapter request shape and response parsing.
- Added project TOML coverage for `[vision]` config parsing.

#### Verification
- `go test -count=1 ./internal/provider -run "TestOpenAIVisionService|TestNewOpenAIProvider"`
- `go test -count=1 ./internal/config -run "TestLoadProjectConfigFromTOML"`
- `go test -count=1 ./internal/app -run "TestWebVisionCapabilitiesOpenAIAdapter|TestHandleStatus"`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run lint`

#### Current position
- Vision Phase 2 has a real OpenAI-compatible adapter path, but it remains disabled until configured with a valid vision API key/model.
- The main model can stay text-only while screenshots are analyzed by the dedicated adapter.
- Next recommended slice: add UI/status controls and a documented local `.alaric.toml` example for enabling the vision adapter, then run one real-key acceptance test if the user provides a rotated key.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Vision Phase 1: screenshot artifact and fallback observation foundation

#### Completed
- Added `docs/vision-capability-plan.md` with the staged Codex-like visual understanding architecture.
- Added image artifact, vision observation, vision capability, vision options, and vision service types.
- Added a local fallback `VisionService` that reports screenshot metadata and explicitly marks semantic pixel understanding as unavailable until a real vision provider is configured.
- Extended `browser.screenshot` to return an image artifact alongside the existing data URL content.
- Added `browser.screenshot_analyze` to capture a screenshot and return a structured fallback vision observation.
- Preserved image artifact and vision observation metadata through executor tool result message conversion.
- Exposed current vision capability status in `/api/status`.

#### Verification
- `go test -count=1 ./internal/tools`
- `go test -count=1 ./internal/executor`
- `go test -count=1 ./internal/app -run TestHandleStatus`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run lint`

#### Current position
- Vision Phase 1 foundation is complete without requiring a real paid vision key.
- The project can now carry screenshot metadata and return an explicit fallback visual observation.
- Next recommended slice: add a real provider adapter behind config, preferably OpenAI or Gemini first, then route `screenshot_analyze` through it when configured.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Release closure hardening: Web auth, stream payloads, settings persistence

#### Completed
- Fixed Web token mode so static frontend assets, manifest, favicon, and SPA routes can load without `Authorization`, while `/api/*` endpoints remain token-protected.
- Normalized React SSE and polling payloads from the backend `{event,data}` envelope into the payload shape expected by the chat stream handler.
- Added frontend handling for backend `tool` stream events and final-text-only `content_done` events.
- Changed Web settings updates to return an application error when disk persistence fails instead of reporting success.
- Added Go regression coverage for static/API auth boundaries and settings save failure handling.

#### Verification
- `go test -count=1 ./internal/app -run "Test(CheckAPITokenAllowsStaticAssetsButProtectsAPI|HandleSettingsReportsSaveFailure|HandleSettingsNoSettings)$"`
- `cd frontend && npm run build`
- `cd frontend && npm run lint`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`

#### Current position
- Enterprise release-closure audit findings from this round are fixed.
- Product can now be re-smoked in token-enabled Web mode and real chat streaming mode.
- No active numbered plan items remain from this hardening pass.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- The locally configured DeepSeek credential was detected only as present and was never printed or recorded.

### 2026-05-22 - Post-MiniMax final release verification

#### Completed
- Re-ran the full release-readiness checklist after adding first-class MiniMax provider support.
- Verified Go tests, vet, Go build, frontend build, frontend lint, diff check, secret scan, and Web HTTP smoke in sequence.
- Confirmed a temporary Web server on `127.0.0.1:9876` served `/ping` and `/api/status`, then stopped the listener.

#### Verification
- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run lint`
- `git diff --check`
- Diff-level secret scan returned no matches.
- Web HTTP smoke: `/ping` returned `ok`; `/api/status` returned model/provider metadata.

#### Current position
- Full release-readiness verification is green after the MiniMax integration.
- Remaining work is optional product-specific manual acceptance, deployment packaging, and rotating the exposed MiniMax key outside the repository.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Release checklist full verification

#### Completed
- Ran the full release-readiness checklist manually in sequence to avoid resource contention from overlapping full-suite runs.
- Verified Go short tests, full Go tests, vet, Go build, frontend build, frontend lint, diff check, secret scan, and Web HTTP smoke.
- Confirmed a temporary Web server on `127.0.0.1:19987` served `/ping` and `/api/status`, then stopped the listener.

#### Verification
- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run lint`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|password|bearer|sk-)"` returned no matches.
- Web HTTP smoke: `/ping` returned `ok`; `/api/status` returned model/provider metadata.

#### Current position
- Full release-readiness verification is green when run sequentially.
- A prior overlapping short/full test run produced transient failures in app/hooks/mcp, and each failed test passed when rerun individually before the sequential checklist.
- Remaining work is optional product-specific manual acceptance or deployment packaging.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - MiniMax real-key acceptance smoke

#### Completed
- Validated the MiniMax OpenAI-compatible endpoint with a real credential held only in the current PowerShell process environment.
- Confirmed `https://api.minimaxi.com/v1/chat/completions` accepts `model = "MiniMax-M2.7"` and returns a successful non-streaming chat completion with token usage.
- Confirmed the repository's existing `internal/provider` OpenAI-compatible implementation can call MiniMax successfully when supplied with `BaseURL = "https://api.minimaxi.com/v1"` and `APIModel = "MiniMax-M2.7"` programmatically.

#### Verification
- Direct HTTP smoke against MiniMax returned the expected marker text and usage metadata.
- Temporary Go smoke using `internal/provider.NewProvider(types.ProviderOpenAI, ...)` returned the expected marker text with `model = "MiniMax-M2.7"`.
- Temporary smoke files were created outside the repository under `%TEMP%` and deleted after the run.

#### Current position
- Provider-level MiniMax compatibility is verified.
- Product configuration is not fully closed for MiniMax yet: `.alaric.toml` model names are resolved through the built-in model registry, so an unregistered model such as `MiniMax-M2.7` is not safely expressible as a normal user configuration without adding a model registry entry or a custom-model passthrough path.
- MiniMax-M2.7 responses include `<think>...</think>` content in the assistant text; the current OpenAI-compatible parser preserves that text as-is, so UI/CLI output may expose reasoning tags unless a provider/model-specific cleanup policy is added.

#### Secret handling
- The real MiniMax key was not written to repository files, logs, progress records, or commits.
- Only safe metadata was recorded: provider name, endpoint, model name, and local environment variable usage.
- Because the real key was pasted into chat, it should be treated as exposed and rotated after validation.

### 2026-05-22 - MiniMax product configuration closure

#### Completed
- Added first-class `minimax` provider support backed by the existing OpenAI-compatible provider implementation.
- Registered `minimax-m2.7` with API model `MiniMax-M2.7`, default endpoint metadata, and `MINIMAX_API_KEY` auto-detection.
- Updated OpenAI-compatible response parsing so `<think>...</think>` blocks become internal reasoning content instead of leaking tags into assistant text.
- Added a commented MiniMax configuration example to `.z9.example.toml`.

#### Verification
- `go test -count=1 ./internal/provider ./internal/config ./internal/models ./internal/app`
- `go test -count=1 ./internal/app -run TestWebGitSummaryIncludesDiffFiles -v`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...` was also attempted; all packages passed except one transient `internal/app` Git summary test, which passed on focused rerun and full `internal/app` rerun.
- Real MiniMax smoke with the registered `minimax` provider returned the expected marker text, captured reasoning separately, and left no `<think>` tag in final text.

#### Current position
- The MiniMax acceptance gap is closed at provider, model registry, config, and parser levels.
- Users can configure MiniMax with `default_provider = "minimax"`, `[provider.minimax]`, `model = "minimax-m2.7"`, and local `MINIMAX_API_KEY`.
- Remaining work is normal release validation if this change is bundled for production.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- The real key was used only as a temporary process environment variable during smoke verification and then cleared.


### 2026-05-22 - Optimization Phase 8E slice 6: low-frequency endpoint status hardening

#### Completed
- Returned HTTP 503 for missing goal outcome/evaluation services instead of only JSON-level errors.
- Returned HTTP 503 for missing automation store dependencies in automation list/write handlers.
- Returned HTTP 503 for missing GitHub webhook secret and HTTP 401 for invalid webhook signatures.
- Added regression tests for goal outcome/evaluate, automation store, and GitHub webhook status-code behavior.

#### Verification
- `go test -count=1 ./internal/app -run "Goal(Outcome|Evaluate)|Automation|GitHubHook"`
- `go test -count=1 ./internal/app`

#### Current position
- Low-frequency integration endpoints now have clearer HTTP failure semantics.
- Remaining work is optional full release checklist execution and any product-specific manual acceptance pass.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.


### 2026-05-22 - Optimization Phase 8E slice 5: Web smoke verification

#### Completed
- Started the Web server on `127.0.0.1:19987` with `go run ./cmd/alaric --web` and verified it served `/`, `/ping`, and `/api/status`.
- Captured a Chromium screenshot through the Playwright CLI to confirm the React shell renders in a real browser.
- Smoke-tested core Web APIs: new session, session readback, settings, Agent threads, Git diff, release checklist creation, async release polling, and selected `web-http-smoke` completion.
- Stopped the temporary Web server and removed the temporary screenshot artifact.

#### Verification
- `npx playwright screenshot --wait-for-timeout 3000 --viewport-size 1440,900 http://127.0.0.1:19987 frontend/tmp-web-smoke.png`
- PowerShell HTTP smoke for `/ping`, `/api/status`, `/api/session/new`, `/api/session`, `/api/settings`, `/api/agent/threads`, `/api/git/diff`, and `/api/release/checklist?job_id=...`.

#### Current position
- Browser-level render and core Web API smoke pass on the current master branch.
- Remaining enterprise-readiness work should focus on a final low-frequency endpoint audit or full release checklist execution when acceptable for runtime cost.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.


### 2026-05-22 - Optimization Phase 8E slice 4: review and git handler guards

#### Completed
- Added a shared Web phase working-directory guard for review and Git operation handlers.
- Hardened review diff/apply/discard and Git branch/commit/PR handlers against missing app/config/db/worktree dependencies.
- Added regression tests for review diff/apply and Git operation handlers when the working directory is not configured.

#### Verification
- `go test -count=1 ./internal/app -run "Review|GitOperations|GitBranch|GitCommit|GitPR"`
- `go test -count=1 ./internal/app`

#### Current position
- Review/Git operation panic paths from missing configuration are now guarded.
- Remaining enterprise-readiness work should run a browser smoke pass and then re-audit any remaining low-frequency Web endpoints.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.


### 2026-05-22 - Optimization Phase 8E slice 3: Web handler guard hardening

#### Completed
- Added structured unavailable responses for Web status shell execution when the working directory is not configured.
- Added DB/settings availability guards for usage, session title, settings, environment profile, chronicle, chronicle generation, and search handlers.
- Added regression tests for missing app/config/db/settings cases so these routes return service errors instead of panicking.

#### Verification
- `go test -count=1 ./internal/app -run "Handle(Status|Usage|SessionTitle|Settings|Env|Chronicle|Search)|NewTestHandler"`
- `go test -count=1 ./internal/app`

#### Current position
- The highest-frequency Web handler nil/panic paths are hardened.
- Remaining enterprise-readiness work should continue with review/git operation handlers and a browser smoke pass.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.


### 2026-05-22 - Optimization Phase 8E slice 2: async release checklist

#### Completed
- Added an async release checklist job path for `POST /api/release/checklist` with `async: true`.
- Added `GET /api/release/checklist?job_id=...` polling so long release runs survive browser navigation or request disconnects.
- Kept the existing synchronous POST path intact for selected one-off checks and existing tests.
- Updated the React Health tab so run-all starts an async job, renders the running checklist immediately, and polls until completion.
- Cleaned the Health tab visible text while touching the release-check UI path.

#### Verification
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ReleaseChecklist|NewTestHandlerLiveHTTPSmoke"`
- `go test -count=1 ./internal/app -run "Agent|GitDiff|ReleaseChecklist|WebStatus|HandleStatus|NewTestHandler"`
- Frontend Health/release mojibake scan returned no matches.

#### Current position
- The audited release checklist long-request risk is addressed for Web run-all usage.
- Remaining enterprise-readiness work should harden nil guards in remaining Web handlers and then run a broader manual browser smoke.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.


### 2026-05-22 - Smoke coverage checkpoint saved

#### Completed
- Synchronized the latest Web and release-readiness smoke coverage state after the local commit series.
- Current committed smoke coverage includes Web local command flow, Harness tool-flow polling, Agent run success flow, base HTTP routes, release checklist selected/run-all paths, and live Web release smoke.
- Latest committed baseline before this checkpoint: `53937a9 test: cover live web release smoke`.

#### Verification
- `git status --short`
- `git log -5 --oneline`
- Recent focused suites recorded above remain the verification baseline for this checkpoint.

#### Current position
- Product-engineering smoke coverage is now broad enough to catch normal Web startup, session, poll, release, and Agent-run wiring regressions without requiring live model credentials.
- Remaining work is optional broader manual/browser smoke or full release-check execution against the user's real environment.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 8E slice 1: frontend API contract and text polish

#### Completed
- Aligned the React Agent run payload with the backend contract by sending `roles: ["worker"]` instead of the ignored singular `role` field.
- Aligned React Agent abort with the backend database-ID contract by passing the Agent thread record `id` as `thread_id`, while still sending `session_id` and business `agent_thread_id` for event logging.
- Extended the frontend `AgentThread` type with `id`, `session_id`, and optional `parent_thread_id` fields returned by the backend.
- Repaired visible mojibake in the React Agent, Git changes, release checklist, and SSE retry/error text paths.

#### Verification
- `rg -n "鍔|璇|鏃|鈥|鐢|涓|浠|娴|瀹|淇|澶|寰|閫|璺|鎽|姝|杩|鏂|娆|龤|�" frontend/src | Select-Object -First 200`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "Agent|GitDiff|ReleaseChecklist|WebStatus|HandleStatus"`

#### Current position
- The audited P1 frontend/API contract issues for Agent run and abort are fixed.
- The high-visibility React UI mojibake found in the audit is fixed for the affected files.
- Remaining enterprise-readiness work should address the release checklist long-running HTTP request by moving run-all execution to an async job/polling model, then harden remaining handler nil guards.

#### Secret handling
- Diff secret scan only found symbolic auth-token helper usage and no real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Live Web release smoke coverage

#### Completed
- Added a live `httptest.NewServer(NewTestHandler(...))` smoke test for the real Web HTTP stack.
- Verified `/ping`, `/api/status`, `/api/session/new`, and `POST /api/release/checklist` with `web-http-smoke` work over actual HTTP requests.
- Confirmed release `web-http-smoke` can call back into the same live test server and pass `/ping` plus `/api/status`.

#### Verification
- `go test -count=1 ./internal/app -run "TestNewTestHandlerLiveHTTPSmoke|TestHandleReleaseChecklist(PostRunsAllWhenIDsEmpty|PostSelectedWebSmoke|Get|PostRejectsUnknownID)"`
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run "TestNewTestHandlerLiveHTTPSmoke|TestHandleReleaseChecklist(PostRunsAllWhenIDsEmpty|PostSelectedWebSmoke|Get|PostRejectsUnknownID)|TestNewTestHandlerCoreHTTPSmoke|TestHandleAgentRun(CreatesThreadsAndThreadsAPIReadsBack|DryRun|GovernanceRejection|MissingTask|NoApp|MethodNotAllowed)"`
- `git diff --check`

#### Current position
- The Web base routes, release checklist selected/run-all paths, local command flow, Harness tool flow, and Agent run success path all have stable smoke coverage without live model credentials.
- Remaining work is optional broader manual/browser smoke or full release-check execution in the user's real environment.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Release checklist run-all smoke coverage

#### Completed
- Added a test-injectable release runner hook inside the Web release checklist handler.
- Verified that `POST /api/release/checklist` with an empty ID list still runs the full default checklist instead of silently skipping work.
- Kept the existing `web-http-smoke` selection path and unknown-ID rejection behavior intact.

#### Verification
- `go test -count=1 ./internal/app -run "TestHandleReleaseChecklist(PostRunsAllWhenIDsEmpty|PostSelectedWebSmoke|Get|PostRejectsUnknownID)"`
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run "TestHandleReleaseChecklist(PostRunsAllWhenIDsEmpty|PostSelectedWebSmoke|Get|PostRejectsUnknownID)|TestNewTestHandlerCoreHTTPSmoke|TestHandleAgentRun(CreatesThreadsAndThreadsAPIReadsBack|DryRun|GovernanceRejection|MissingTask|NoApp|MethodNotAllowed)"`
- `git diff --check`

#### Current position
- The release checklist Web path now has coverage for GET, selected smoke, run-all, and unknown-ID rejection.
- Remaining readiness work is limited to broader real-environment smoke, if desired, rather than missing API wiring.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Web base route smoke coverage

#### Completed
- Added a `NewTestHandler`-level smoke that exercises the real HTTP mux and middleware instead of calling handlers directly.
- Verified `/ping` returns `ok` with security headers when requested as a local host URL.
- Verified `/api/status` returns the configured app basics, and `/api/session/new` plus `/api/session` round-trip through the DB-backed Web session path.

#### Verification
- `go test -count=1 ./internal/app -run "TestNewTestHandlerCoreHTTPSmoke|TestHandleReleaseChecklistPostSelectedWebSmoke|TestHandleReleaseChecklistGet|TestHandleReleaseChecklistPostRejectsUnknownID"`
- `go test -count=1 ./internal/app -run "TestNewTestHandlerCoreHTTPSmoke|TestHandleReleaseChecklist|TestHandleAgentRun(CreatesThreadsAndThreadsAPIReadsBack|DryRun|GovernanceRejection|MissingTask|NoApp|MethodNotAllowed)"`
- `git diff --check`

#### Current position
- The HTTP base surface is now smoke-tested at the mux level, and the main Web flows remain covered by targeted success-path regressions.
- Remaining high-value readiness work is the release checklist run-all HTTP smoke and, if needed, a final real-browser or deployed-server smoke.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Web Agent run success-flow smoke coverage

#### Completed
- Added a Web API success-path regression for `POST /api/agent/run` using a local mock provider and the real `AgentOrchestrator`.
- Verified the endpoint returns a parent run id, creates one worker thread, lets the async harness path complete, and persists the completed thread summary.
- Verified `/api/agent/threads` reads the completed thread back with governance counts after completion.

#### Verification
- `go test -count=1 ./internal/app -run "TestHandleAgentRun(CreatesThreadsAndThreadsAPIReadsBack|DryRun|GovernanceRejection|MissingTask|NoApp|MethodNotAllowed)|TestHandleAgentThreadsIncludesGovernance"`
- `go test -count=1 ./internal/agent`
- `git diff --check`

#### Current position
- Web main-flow smoke coverage now includes local commands, Harness/tool events, and successful Agent run creation/readback without live model credentials.
- Remaining high-value readiness work is release-checklist run-all HTTP smoke and a real `NewTestHandler` endpoint smoke.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Web Harness tool-flow smoke coverage

#### Completed
- Added a narrow Web-layer `webHarnessRunner` interface and injectable harness factory for handler tests.
- Kept production behavior on the existing `App.NewHarness` path when no test factory is provided.
- Added a fake Harness smoke test that starts through `/api/start`, emits `tool` / `tool_result` / `turn_done` events, polls them through `/api/poll`, and verifies assistant message readback through `/api/session`.

#### Verification
- `go test -count=1 ./internal/app -run "TestWebHarnessHTTPFlowPollsToolEventsAndPersistsMessages|TestWebLocalCommandHTTPFlowClearsSessionAndPolls|TestHandleStartEmitsStatusForLocalCommand|TestHandleNewSessionAndSessionUseDB"`
- `go test -count=1 ./internal/app -run "HarnessHTTPFlow|WebLocalCommandHTTPFlow|HandleStartEmitsStatusForLocalCommand|HandleNewSessionAndSessionUseDB"`
- `git diff --check`

#### Current position
- Web start/poll now has stable smoke coverage for both local command flow and Harness/tool-event flow without requiring live model credentials.
- Remaining smoke work can move to real HTTP `NewTestHandler` checks, release checklist run-all behavior, or multi-agent `/api/agent/run` orchestration.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Web main-flow smoke coverage

#### Completed
- Added a Web handler regression that creates a DB-backed session through `/api/session/new`.
- Starts a real local Web command through `/api/start`, polls events through `/api/poll`, and verifies the final `/api/session` state.
- Covered the no-model smoke path for request ID creation, poll completion, status events, clear events, DB message clearing, and session readback.

#### Verification
- `go test -count=1 ./internal/app -run "TestWebLocalCommandHTTPFlowClearsSessionAndPolls|TestHandleStartEmitsStatusForLocalCommand|TestHandleNewSessionAndSessionUseDB"`
- `go test -count=1 ./internal/app -run "Start|Poll|Session"`
- `git diff --check`

#### Current position
- The Web session/start/poll/session-read shell is now covered by a stable smoke test that does not require model credentials.
- Remaining product smoke work should cover a mocked Harness/tool execution path or a real local-service HTTP smoke through `NewTestHandler`.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Optimization Phase 10A release checklist API hardening

#### Completed
- Tightened `POST /api/release/checklist` so unknown check IDs now return `400 Bad Request` instead of silently producing skipped runs.
- Switched release checklist execution to `r.Context()` so the server stops work when the request is canceled.
- Added a regression test that proves invalid release-checklist IDs are rejected with a named error.

#### Verification
- `go test -count=1 ./internal/app -run "ReleaseChecklist|TestRequestBaseURL|TestHandleReleaseChecklistPostRejectsUnknownID"`
- `go test -count=1 ./internal/release`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- The release checklist model, runner, Web API, and UI are now connected end to end with input validation on the write path.
- Remaining product-engineering work should focus on actual smoke execution of the user-facing workflow, not more placeholder plumbing.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
### 2026-05-22 - Optimization Phase 5 low-risk helper split

#### Completed
- Continued the documented low-risk Phase 5 cleanup.
- Moved public Harness accessors/setters and the permission runtime wrapper into `internal/harness/accessors.go`.
- Moved transaction helpers into `internal/harness/transactions.go`.
- Moved error classifier helpers into `internal/harness/errors.go`.
- Restored `dbIfNotNil` in the split accessor layer so `New()` keeps the same nil-interface behavior.
- Kept provider stream handling, tool execution, compaction thresholds, session event payloads, and TDD counters unchanged.

#### Verification
- `go test -count=1 ./internal/harness ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- staged secret scan.

#### Current position
- The low-risk mechanical split listed in `docs/PHASE5_HARNESS_REMAINING_PLAN.md` is complete.
- Further Harness work should either move into medium-risk memory/persistence/compaction areas with focused tests, or pause in favor of product-engineering readiness work.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 8E: frontend production chunk split

#### Completed
- Added Vite/Rolldown production code-splitting groups for React, Markdown rendering dependencies, and UI/terminal vendor dependencies.
- Reduced the production entry chunk from about 680 KB minified to about 190 KB minified.
- Removed the previous Vite large-chunk advisory without changing runtime UI behavior.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B and 8C component/hook splits are structurally complete.
- Phase 8D storage helper coverage is already present in `frontend/src/utils/storage.ts` and current direct `localStorage` usage is centralized through it.
- Frontend production bundle readiness has improved; the next recommended optimization is a focused smoke of the Web chat/tool/session path or a backend release-checklist execution pass.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 remaining-plan audit

#### Completed
- Audited the remaining `internal/harness/harness.go` responsibilities after the helper-split slices.
- Documented low-risk, medium-risk, and high-risk remaining areas in `docs/PHASE5_HARNESS_REMAINING_PLAN.md`.
- Recommended pausing broad helper extraction before touching the provider/tool runtime loop unless a dedicated runtime split design is written.

#### Verification
- `git status --short --branch`
- `rg -n "^func |^func \\(h \\*Harness\\)|^type |^func \\(.*\\)" internal/harness/harness.go`

#### Current position
- Phase 5 helper extraction has reached the point where further runtime-loop splits are no longer low-risk mechanical cleanup.
- Next recommended work is either a low-risk accessors/transactions/error-classifier move, or a pivot to product-engineering readiness work.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 slice 5: harness tool summary body helper

#### Completed
- Continued Phase 5 Harness deep split inside the async tool summary path.
- Extracted the pure tool-summary body builder into `internal/harness/tool_summary_body.go`.
- Kept `generateToolSummary` responsible for goroutine recovery, TDD state changes, and final `PendingToolSummary` assignment.
- Avoided changing provider flow, executor scheduling, and runtime state transition behavior.

#### Verification
- `go test -count=1 ./internal/harness ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- `git diff --cached -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|password|bearer|sk-)"`

#### Current position
- Phase 5 Harness deep split has isolated event helpers, tool-summary helpers, token helpers, tool-output analysis helpers, and the pure tool-summary body builder.
- Remaining Phase 5 work should be cautious: either stop the helper split here and audit `harness.go`, or plan a dedicated stateful-runtime split for provider/tool execution.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 slice 4: harness tool analysis helper split

#### Completed
- Continued Phase 5 Harness deep split with tool-output analysis helpers.
- Moved build-error detection, build-error extraction, tool-output analysis, and Go test output parsing from `internal/harness/harness.go` into `internal/harness/tool_analysis.go`.
- Kept `generateToolSummary` orchestration, async execution, TDD state writes, provider flow, and executor scheduling unchanged.

#### Verification
- `go test -count=1 ./internal/harness ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- `git diff --cached -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|password|bearer|sk-)"`

#### Current position
- Phase 5 Harness deep split now has event, tool-summary, token, and tool-analysis helpers isolated.
- Remaining Phase 5 work should evaluate whether `generateToolSummary` can be safely split without changing async/TDD behavior, then defer provider/tool runtime flow until last.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 slice 3: harness token helper split

#### Completed
- Continued Phase 5 Harness deep split with another pure helper extraction.
- Moved token budget checking, total message token estimation, and CJK-aware text token estimation from `internal/harness/harness.go` into `internal/harness/compaction_helpers.go`.
- Kept compact-summary construction, provider flow, executor scheduling, async tool summary generation, and runtime state transitions unchanged.

#### Verification
- `go test -count=1 ./internal/harness ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- `git diff --cached -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|password|bearer|sk-)"`

#### Current position
- Phase 5 Harness deep split now has event helpers, tool-summary helpers, and token/compaction helpers isolated.
- Remaining Phase 5 work can inspect async tool summary / TDD detection helpers next; stateful provider/tool runtime flow should remain last.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 slice 2: harness tool summary helper split

#### Completed
- Continued the low-risk Phase 5 Harness deep split.
- Moved tool target detection, tool-call dependency grouping, tool-result truncation, tool-call summarization, JSON field extraction, and tool-result summarization helpers from `internal/harness/harness.go` into `internal/harness/tool_summary.go`.
- Kept provider flow, executor scheduling, compaction flow, and runtime state transitions unchanged.
- Verified the extracted file stores Chinese output text and `✓`/`✗` status markers as valid UTF-8; the PowerShell console displays them incorrectly, but the source bytes are correct.

#### Verification
- `go test -count=1 ./internal/harness`
- `go test -count=1 ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- `rg -n "(?i)(api[_-]?key|secret|password|bearer|sk-)" DEV_PROGRESS.md internal/harness/harness.go internal/harness/tool_summary.go`

#### Current position
- Phase 5 Harness deep split now has event helpers and tool-summary helpers isolated.
- Remaining Phase 5 work should continue with token/compaction helpers next, then only later evaluate stateful provider/tool runtime flow split.

#### Secret handling
- The direct file scan found only symbolic task IDs, documentation/security wording, and existing progress-log references; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 5 slice 1: harness event helper split

#### Completed
- Started the low-risk Phase 5 Harness deep split.
- Moved runtime event channel helpers, session event persistence helpers, message event summaries, and event redaction helpers from `internal/harness/harness.go` into `internal/harness/events.go`.
- Kept provider flow, tool execution, compaction, and state transitions unchanged.

#### Verification
- `go test -count=1 ./internal/harness`
- `go test -count=1 ./internal/app -run "SessionEvent|HandleStatus|Search|Recommend"`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 5 Harness deep split has begun with a pure helper extraction.
- Remaining Phase 5 work should continue in small slices, likely tool target/grouping/summarization helpers next, then compaction helpers, before considering any stateful runtime flow split.

#### Secret handling
- The diff scan only found the symbolic `ScrubSecrets` helper reference and no real API key, token, password, bearer value, or private value.

### 2026-05-21 - Optimization Phase 6A slice 3: model effort config and request gating

#### Completed
- Continued Phase 6A model routing and effort work.
- Added `[model_effort]` support to project config with normalized values for `default`, `review`, `edit`, and `summary`.
- Added `ProviderConfig.ReasoningEffort` so request shaping can carry a default effort preference into providers.
- Extended OpenAI-compatible request bodies with `reasoning_effort` only when `ModelCapabilities(...).SupportsReasoningEffort` is true.
- Added tests that verify:
  - config parsing normalizes invalid/whitespace-cased effort values safely,
  - supported OpenAI reasoning models emit `reasoning_effort`,
  - unsupported models/providers do not emit it.
- Updated `.z9.example.toml` with a sample `[model_effort]` block.

#### Verification
- `go test -count=1 ./internal/provider ./internal/config ./internal/models ./internal/app ./internal/harness`
- `git diff --check`

#### Current position
- Phase 6A now has a pure route resolver, provider capability metadata, and gated effort transport.
- Remaining Phase 6A follow-up is to expose effective route/capability state in `/doctor` and Web status if desired.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 8D slice 1: frontend auth token storage

#### Completed
- Added `readAuthToken()` to `frontend/src/utils/storage.ts` so the frontend has one dedicated read path for the auth token storage key.
- Replaced direct `localStorage.getItem('alaric_token')` usage in API requests, SSE streams, settings sync, and terminal WebSocket setup.
- Kept auth header and terminal token query behavior unchanged while reducing scattered storage-key coupling.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ChatPage|HandleStatus|WebStatus"`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 8D Shared Frontend Types and Storage Helpers has started.
- The first storage-helper slice is complete for auth token reads; remaining Phase 8D work can target safe JSON parsing at UI boundaries or type extraction where duplication is still visible.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan only found symbolic token/key/header names and no real API key, token, password, bearer value, or private value.

### 2026-05-22 - Optimization Phase 8D slice 2: safe frontend JSON parsing

#### Completed
- Added `parseJSON<T>()` to `frontend/src/utils/storage.ts` and reused it inside `readJSON<T>()`.
- Replaced inline `try/catch JSON.parse` in `Toast.tsx` so toast events tolerate malformed string detail without duplicating parser logic.
- Replaced inline `try/catch JSON.parse` in `ChatView.tsx` for historical `tool_input` hydration, preserving the previous fallback-to-undefined behavior.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ChatPage|HandleStatus|WebStatus"`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 8D Shared Frontend Types and Storage Helpers continues.
- Safe JSON parsing is now centralized for the highest-risk UI parse boundaries found in this slice.
- Remaining Phase 8D work can inspect duplicated frontend response/message types and decide whether extracting shared types is worth the churn.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan only found symbolic auth-token helper names and no real API key, token, password, bearer value, or private value.

### 2026-05-22 - Optimization Phase 8D slice 3: shared session type boundary

#### Completed
- Moved the frontend `Session` interface from `frontend/src/store/sessionStore.ts` into `frontend/src/types/session.ts`.
- Updated the session store and layout session list components to import `Session` from the shared type layer.
- Removed the reverse dependency where `types/session.ts` imported a type from the store, keeping response mapping and UI state types in a cleaner direction.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ChatPage|HandleStatus|WebStatus"`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 8D Shared Frontend Types and Storage Helpers continues.
- Session response mapping and the frontend session model now live in the shared type boundary instead of the Zustand store.
- Remaining Phase 8D work can inspect other API response shapes, but should avoid extracting one-off local component types unless they are reused.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan returned no sensitive matches; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 6A slice 4: route diagnostics in doctor/status

#### Completed
- Extended the safe model runtime summary with per-route diagnostics for `default`, `planner`, `executor`, and `fallback`.
- Exposed the resolved model, provider, source, fallback reason, and capability flags for each route in `/doctor`.
- Kept the existing `model_runtime` top-level fields and `/api/status` contract intact so current consumers remain compatible.

#### Verification
- `go test -count=1 ./internal/app ./internal/commands ./internal/config ./internal/provider`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 6A now has route resolution, capability gating, and visible effective-route diagnostics in both command and Web status surfaces.
- Remaining Phase 6A follow-up is optional polish unless you want the UI to render the new route list explicitly.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan only found symbolic field names and capability labels; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 7A slice 1: CJK search result identity

#### Completed
- Updated the CJK trigram FTS table to store `session_id` and `message_id`, matching the unicode FTS search result shape.
- Added a migration guard that detects legacy trigram FTS tables, rebuilds them, and repopulates the index from existing messages.
- Fixed combined unicode/trigram FTS ranking by selecting `rank` inside the union subquery before ordering.
- Added regression tests for new CJK search results and legacy trigram migration returning navigable session/message IDs.

#### Verification
- `go test -count=1 ./internal/db`
- `go test -count=1 ./internal/app -run "Search|Recommend|HandleStatus"`
- `gofmt -w internal/db/db.go internal/db/db_test.go`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 7A has started with a product-closure fix: CJK search results now retain message identity for UI navigation.
- Remaining Phase 7A work can add clearer scoring/source explanations to search responses and improve recommendation display.
- Later planned work still includes Phase 9 documentation cleanup and Phase 5 Harness deep split.

#### Secret handling
- The diff scan only found normal schema/token field names such as `tokenize` and token counters; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 7A slice 2: search source explanation UI

#### Completed
- Added `source` and `reason` fields to DB search results so clients can distinguish unicode full-text matches from CJK trigram matches.
- Updated Command Center search result details to show message role plus the backend match explanation.
- Extended DB search regression tests to assert source/reason fields for both current and migrated trigram search results.

#### Verification
- `gofmt -w internal/db/db.go internal/db/db_test.go`
- `go test -count=1 ./internal/db`
- `go test -count=1 ./internal/app -run "Search|Recommend|HandleStatus"`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 7A now has CJK search identity and visible search match explanation in the React Command Center.
- Remaining Phase 7A work can improve session recommendation display/explanations, especially for Chinese queries.
- Later planned work still includes Phase 9 documentation cleanup and Phase 5 Harness deep split.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan returned no sensitive matches; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 7A slice 3: CJK session recommendation UI

#### Completed
- Added CJK bigram tokens to the session recommendation TF-IDF path so Chinese queries without spaces can match related session titles and recent messages.
- Replaced recommendation reason output with stable ASCII explanations such as similarity and partial-match scores to avoid mojibake in the React sidebar.
- Added `message_count` alongside the existing `count` field in `/api/session/recommend` responses so the React sidebar recommendation cards show message counts correctly.
- Updated frontend recommendation response types with `count` and `score` compatibility fields.

#### Verification
- `gofmt -w internal/app/app.go internal/app/app_test.go internal/app/web.go internal/app/web_session.go internal/app/web_test.go`
- `go test -count=1 ./internal/app -run "SessionRecommend|HandleSessionRecommend|Search|Recommend|HandleStatus"`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 7A search and recommendation enhancement is now functionally complete for the planned low-risk slices: CJK search identity, match explanations, and CJK session recommendations.
- Remaining Phase 7A follow-up is optional UI polish around recommendation cards if desired.
- Later planned work still includes Phase 9 documentation cleanup and Phase 5 Harness deep split.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- The diff scan only matched normal code text such as `tokenize`; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 9 slice 1: readable user documentation entry

#### Completed
- Replaced the mojibake-heavy README with a short ASCII quick-start document that is readable in PowerShell, GitHub, and editors.
- Rewrote `docs/INDEX.md` as a concise documentation navigation page with clear user, active-plan, technical, historical, and progress-log sections.
- Kept the detailed full-project usage and acceptance guide in `docs/USER_TEST_GUIDE.md` and linked it from the README.

#### Verification
- `Get-Content README.md`
- `Get-Content docs/INDEX.md`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 9 documentation cleanup has started with the primary user entry points.
- Remaining Phase 9 work can clean or replace other mojibake-heavy docs only if they are part of the user-facing path.
- Later planned work still includes Phase 5 Harness deep split.

#### Secret handling
- The diff scan found only removed placeholder text from the old README and environment variable names; no real API key, token, password, bearer value, or private value was written.

### 2026-05-22 - Optimization Phase 9 slice 2: fast acceptance guide entry

#### Completed
- Added an ASCII-only "Fast Acceptance Path" section to the top of `docs/USER_TEST_GUIDE.md`.
- Covered security rules, build/test commands, local credential setup, Web startup smoke checks, and the core Web product flow before the full detailed checklist.
- Preserved the existing detailed checklist below the new fast path.

#### Verification
- `Get-Content docs/USER_TEST_GUIDE.md -TotalCount 80`
- `git diff --check`
- `git diff -- . ':!*.sum' | rg -n "(?i)(api[_-]?key|secret|token|password|bearer|sk-)"`

#### Current position
- Phase 9 has readable primary entry points: README, docs index, and fast acceptance path.
- Remaining Phase 9 work is optional unless other user-facing docs are promoted as first-run entry points.
- Later planned work still includes Phase 5 Harness deep split.

#### Secret handling
- The diff scan found only security wording and placeholder environment-variable examples; no real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 6A slice 2: provider capability metadata

#### Completed
- Continued Phase 6A model routing and effort work.
- Added provider/model capability metadata in `internal/provider/capabilities.go`.
- Added conservative capability checks for:
  - OpenAI/Azure reasoning models using `max_completion_tokens`,
  - OpenAI reasoning effort eligibility,
  - DeepSeek/OpenAI-compatible reasoning token behavior,
  - Anthropic/Gemini thinking-budget style support.
- Added `ProviderConfig.Provider` so request shaping can use the concrete provider type instead of guessing from model metadata.
- Updated OpenAI-compatible request body construction to use the capability helper while preserving current `max_completion_tokens` behavior.

#### Verification
- `go test -count=1 ./internal/provider ./internal/config ./internal/models ./internal/app ./internal/harness`
- `git diff --check`

#### Current position
- Phase 6A now has the pure route resolver and explicit provider/model capability metadata.
- Routing is still not wired into provider/Harness runtime by default.
- Next Phase 6A slice should add config fields for reasoning/effort preferences and pass them only when `ModelCapabilities(...).SupportsReasoningEffort` is true, or expose effective route/capability diagnostics in `/doctor` and Web status first.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 6A slice 1: pure model routing resolver

#### Completed
- Started Phase 6A model routing and effort work with a disabled-by-default, pure routing resolver.
- Added `internal/config/routing.go` with route lanes for default, planner, executor, and fallback.
- Preserved current runtime behavior: no provider or Harness call path is wired to the resolver in this slice, so `DefaultModel` and manual `/model` behavior remain unchanged.
- Added safe fallback behavior for missing route models and unknown default models.
- Covered `[model_routing]` project TOML loading in `LoadProjectConfig`.

#### Verification
- `go test -count=1 ./internal/config ./internal/models ./internal/app ./internal/harness`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A/10B release checklist backend, API, and Health panel are complete enough for release-readiness use.
- Phase 6A has started with the pure resolver; next slice should add provider capability metadata for effort/reasoning support or expose effective route diagnostics before runtime wiring.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

## 项目信息
- **技术栈**: Go 1.23.0 + React 19 + TypeScript 5.8 + Tailwind CSS 4 + Bubble Tea TUI + SQLite + Chromedp
- **模块路径**: github.com/alaric-ai/alaric
- **开始日期**: 2026-05-07
- **最后更新**: 2026-05-15 (深夜 — Finder 风格前端重构 + 全链路修复)

## 里程碑

### M1: v0.1-alpha — 核心链路跑通 ✅
- **日期**: 2026-05-07 ~ 2026-05-08
- **摘要**: 完成 Harness 多轮对话、DB 持久化、OpenAI 兼容流式多工具调用、文件路径越界保护、权限 ask 保守拒绝、敏感文件保护、全量测试通过。
- **提交**: 7439e8a 及之前

### M2: P1 主链路集成 ✅
- **日期**: 2026-05-09 ~ 2026-05-10
- **摘要**: 
  1. 统一 Slash Command（TUI/Web/CLI 统一走 CommandRegistry）
  2. `/goal` 最小可用版（创建、列表、恢复、持久化、后台调度器基础闭环）
  3. Sandbox 接入 bash 工具（Windows Restricted Token / Linux bubblewrap / macOS Seatbelt）
  4. Hooks 接入（PreToolUse/PostToolUse、profiles/include/禁用规则）
- **修改文件**: `internal/commands/`、`internal/goal/`、`internal/sandbox/`、`internal/hooks/`、`internal/config/`、`internal/app/`

### M3: P2 产品可用性 ✅
- **日期**: 2026-05-10 ~ 2026-05-11
- **摘要**:
  1. 交互式权限审批（Allow/Allow Session/Deny，TUI + Web 双向支持）
  2. 会话历史（DB 持久化、恢复、推荐）
  3. 配置体系（`.alaric.toml` 完整字段、`.z9.example.toml`、`.z9/hooks.json` 合并加载）
  4. Skills 注入（项目级 `.z9/skills/*/skill.md` 扫描 + 渲染 + system prompt 注入）
  5. LSP 诊断注入（Manager 生命周期、工具执行后刷新、诊断上下文注入）
  6. Web 工作台化（Sessions/Chat/Runtime/Workspace/Commands 面板）
- **提交**: 9b43110 `feat: declutter web workspace`

### M4: v0.2-alpha — 真实任务可用版 ✅
- **日期**: 2026-05-11 ~ 2026-05-13
- **提交**: `6bf74ab`、`5b395bf`
- **已完成**:
  - [x] 前端侧边栏重构（Header 精简 + Sidebar 三标签 + Quickbar 融合 + Inspector 折叠 + 响应式 + 快捷键）
  - [x] Goal Scheduler Web API 端点（入列/启停）+ 前端控制面板
  - [x] TUI 面板化（Ctrl+B 侧边栏 + Ctrl+1/2/3 三标签 + Agent 面板）
  - [x] MCP resources/prompts 协议实现（Client 发现 + Manager 聚合 + Status/TUI/Web 展示）
  - [x] Goal Scheduler 端到端集成测试（4 个新测试：入列/排队/消费/启停）
  - [x] 会话推荐升级为 TF-IDF 余弦相似度（替换简单关键词计数）
  - [x] Windows go vet 验证通过（Go 1.26.2）

### Phase 1: Session Event Log 基座 ✅
- **日期**: 2026-05-13
- **提交**: `fcb95a2`
- **摘要**: Session Event Log 完整实现，为后续多阶段提供事件溯源基础设施。

### Phase 2: Agent Thread / Multi-Agent 最小闭环 ✅
- **日期**: 2026-05-13
- **提交**: `4fb15ef`
- **摘要**: Agent Thread 与 Multi-Agent 协作最小闭环实现。

### Phase 3: Outcome / Rubric 质量闭环 ✅
- **日期**: 2026-05-13
- **提交**: `69a0db6`
- **摘要**: Outcome 结果评估与 Rubric 评分标准质量闭环完整实现。

### Phase 4: EnvironmentProfile / Sandbox 收敛 ✅
- **日期**: 2026-05-13
- **提交**: `625e2f4`
- **摘要**: EnvironmentProfile 环境配置与 Sandbox 沙箱策略收敛，统一环境管理。

### Phase 5: Vault / Credential Reference Model ✅
- **日期**: 2026-05-13
- **提交**: `5a812cd`
- **摘要**: Vault 凭证引用模型，新增 `internal/vault` 包（1.8s 测试通过），实现凭证安全管理与引用。

### Phase 1~5 自审加固 ✅
- **日期**: 2026-05-13
- **提交**: `18bddf4`
- **摘要**: 复查 Managed Agents Phase 1~5 后，修复 Session Event Log 并发追加风险，补齐事件增量 API 回归测试，并确认全量构建、测试、vet 均通过。

### Phase 6.1: Agent 事件复盘联动 ✅
- **日期**: 2026-05-13
- **提交**: `ccc616c`
- **摘要**: Web Inspector 增加 Agent 线程与事件时间线联动筛选，补齐旧 Goal 记录 NULL 计数字段兼容，确保本地 Web 能正常启动和复盘多 Agent 运行。

### Phase 6.2: 多 Agent 安全启动入口 ✅
- **日期**: 2026-05-13
- **提交**: `bd626af`
- **摘要**: Web 欢迎区与 Command Center 增加“多 Agent 处理当前任务”入口，先生成可编辑协作草稿，不自动发送、不自动运行；同时支持 `ALARIC_WEB_ADDR` 备用监听地址，便于不打断现有 9876 服务时做 smoke 验证。

### Phase 6.3: 事件卡片复盘增强 ✅
- **日期**: 2026-05-13
- **提交**: `69e54cf`
- **摘要**: Web Inspector 事件时间线升级为中文事件卡片，支持工具调用/结果按 `call_id` 折叠、错误优先排序、position 定位高亮、详情展开与前端事件内容脱敏，便于复盘多 Agent 运行过程。



### Phase 7.1-13: 框架增强 + Codex 对齐 ✅
- **日期**: 2026-05-13 ~ 2026-05-14
- **提交**: `fce33c3` ~ `e8c0e4a`
- **摘要**: Agent 协作视图、上下文压缩、Git 工作流、Token 计数、工具超时、智能分发、依赖分析、TODO 追踪、TDD 循环、/ship 命令、事务性编辑、构建自动修复、AST 搜索、对话记忆、Prompt Caching、Computer Use 浏览器工具、Monaco IDE 体验。

### 1M 上下文窗口 + 可配置化 ✅
- **日期**: 2026-05-14
- **摘要**: Claude 4 / OpenRouter 模型 ContextWindow 升级到 1M；ProviderConfig 新增 ContextWindow 字段；.alaric.toml 支持 context_window 配置；任意模型可通过配置文件覆盖上下文大小。

### 前端双轨重构 (Web + TUI) 启动 ✅
- **日期**: 2026-05-14
- **提交**: 本次
- **摘要**:
  - Web: Vite + React 19 + TypeScript 5.8 + Tailwind 4 + Zustand 前端项目
  - Phase 1.1-1.4 完成: 布局/聊天/SSE/命令中心/快捷键/主题切换
  - Go 后端: 新增 SSE 端点 (GET /api/stream) 替代 HTTP 轮询
  - TUI: 已规划 Phase 2 升级 (bubbles 组件 + 文件树 + diff + 命令面板)
  - 构建: `npm run build` → dist/ + `go build ./...` 双通过
### Phase 6.4.1: 运行治理基线 ✅
- **日期**: 2026-05-14
- **提交**: 本次提交
- **摘要**: 新增多 Agent run-level 治理策略与保守默认预算，在 Web `/api/status`、`/api/agent/threads` 和 Agent 面板暴露运行边界、剩余预算与停止原因；手动中断 Agent 线程会写入可复盘事件和中文失败摘要。

## API Key 与凭证
> ⚠️ 本节追踪 API Key 的使用位置。绝不写入实际 Key 值。

| 服务 | 配置文件 | 环境变量 | 状态 |
|------|---------|---------|------|
| DeepSeek | `.alaric.toml` → `[provider.deepseek]` | 本地环境 | ✅ 已配置 |

## 需手动操作事项
> AI 无法执行、需要用户手动操作的事项。

- 当前无阻塞性手动事项。

## 已知问题与技术债

| # | 问题 | 严重度 | 状态 |
|---|------|--------|------|
| 1 | Goal Scheduler 后台消费循环需真实验证（框架已完整，测试覆盖充分） | 🟢 | 已验证 |
| 2 | LSP server 依赖本机已安装的语言服务器，缺命令时降级跳过 | 🟢 | 已知限制 |
| 3 | 会话推荐为 TF-IDF 余弦相似度（无外部依赖，比向量索引更轻量） | 🟢 | 已升级 |
| 4 | Session Event Log 并发追加需保证 position 单调唯一 | 🟢 | 已加固 |
| 5 | 旧数据库 Goal 的 `max_iterations` / `iteration_count` 可能为 NULL 导致 Web 启动失败 | 🟢 | 已兼容 |
| 6 | 多 Agent 启动入口需要避免误运行真实编排 | 🟢 | 已用草稿化入口收敛 |
| 7 | 事件复盘中工具调用与错误事件可读性不足 | 🟢 | 已升级为卡片复盘 |
| 8 | 多 Agent 真实编排入口运行前需要预算治理与中断可复盘 | 🟢 | 已完成治理基线 |

## 变更日志


### 2026-05-14（前端双轨重构 Phase 1.1-1.4）
- 创建 `frontend/` Vite + React 19 + TS 5.8 + Tailwind 4 项目。
- 实现 4 个 Zustand stores (chat/session/workspace/settings)。
- 实现布局组件: Header (Logo + Ctrl+K + 主题切换)、Sidebar (会话/状态/Agent 三标签)、Inspector (9 标签)、StatusBar。
- 实现聊天核心: MessageList (4 种消息类型)、InputArea (发送/停止)、TaskLauncher (6 个任务模板)、Markdown 渲染、ToolCard 可折叠卡片。
- 实现通用组件: CommandCenter (Ctrl+K 面板)、KeyboardHelp (? 帮助)。
- 实现检查器标签: RuntimeTab (指标)、WorkspaceTab (文件树)、ChangesTab (Git 变更)。
- 后端新增 `GET /api/stream` SSE 端点，pollRequest 新增 notifyCh 通知机制。
- 前端 API 服务层: SSE 优先，轮询兜底。
- 双主题设计系统: light/dark CSS 变量 + Tailwind 集成。
- 构建验证: `npm run build` + `go build ./...` + `go test ./...` 全通过。

### 2026-05-14（1M 上下文 + 可配置化）
- Claude Sonnet 4 / Opus 4 / OpenRouter 模型 ContextWindow 升级到 1,048,576 (1M)。
- ProviderConfig 新增 ContextWindow 字段，支持配置覆盖。
- .alaric.toml provider 段新增 context_window 字段 ("1M"/"200K"/"1048576")。
- parseContextWindow() 解析人类可读格式。

### 2026-05-14（Computer Use — BrowserTool）
- 新增 browser 工具，基于 chromedp + headless Chrome。
- 10 种操作: screenshot/navigate/click/type/scroll/read_page/find/key/hover/back/forward。
- 懒加载启动，30s 超时，base64 PNG 截图。
- 4 项测试验证通过。

### 2026-05-14（Monaco Editor IDE 体验）
- Monaco Editor 0.52.2 嵌入 Web 界面，vs-dark 主题，Ctrl+Enter 发送。
- 多标签页编辑系统 (openTab/closeTab/activateTab)。
- Monaco Diff Editor 并排差异对比 (openDiffView)。
- xterm.js 5.3.0 终端面板 (toggleTerminal，前端存根，待 WebSocket 连接)。

### 2026-05-13（Phase 7.1-13 框架增强）
- Phase 7.1: Agent 协作树视图 + 实时状态轮询。
- Phase 8: 上下文分层压缩 + PrefixLockCount + Token 预算衰减。
- Phase 9: 错误恢复 + CLI 参数完善 + 键盘快捷键。
- Phase 10: Web 编排实时状态轮询 (pollRequest + 300ms 增量事件)。
- Phase 11: Token 准确计数 (CJK 感知) + 工具超时保护 + 智能工具分发 + 结果智能截断。
- Phase 12: 工具依赖分析 + TODO 追踪 + 工具结果分析 + 对话记忆提取。
- Phase 13: TDD 自动修复循环 + /ship 命令 + 事务性编辑 (git stash) + /test + /status。
- AST 结构化搜索工具 (go/parser + go/ast, 6 种查询)。
- 构建错误自动修复循环 (最大 5 次)。
- 对话记忆跨 session 持久化 (SessionEventMemory)。
- Prompt Caching 多模型支持 (前缀稳定化 + 工具定义排序)。
### 2026-05-14（Phase 6.4.1 运行治理基线）
- 新增 `internal/agent` 治理策略：默认最多 4 个 Agent、500 条事件、15 分钟、每 Agent 8 次工具调用（或沿用当前配置的工具调用上限）。
- `Orchestrator` 在 `Spawn` / `SpawnParallel` 前执行治理校验，超出预算时返回结构化治理错误，避免真实编排入口裸跑。
- Web `/api/status` 新增 `agent_governance`，`/api/agent/threads` 同步返回当前会话线程数、运行/等待数、当前事件位置、剩余 Agent 与事件预算。
- Web Agent 面板新增“运行边界 / 当前预算 / 停止原因”，运行概览新增“Agent 治理”指标。
- Agent 手动中断请求携带 session 与 thread 信息，后端将中断状态、治理快照和中文失败摘要写入 Session Event Log，便于事件时间线复盘。
- 新增回归测试：`TestGovernancePolicyNormalizeAndValidate`、`TestGovernancePolicyRejectsOverBudgetRun`、`TestGovernanceFailureSummary`、`TestOrchestratorRejectsParallelRunOverGovernanceBudget`、`TestHandleAgentThreadsIncludesGovernance`、`TestHandleAgentAbortWritesGovernanceEvent`、`TestChatPageManagedAgentGovernanceMarkers`。
- 已通过针对性测试：`go test -count=1 ./internal/agent`、`go test -count=1 ./internal/db -run "TestAgentThreadCreateUpdateList"`、`go test -count=1 ./internal/app -run "Test(HandleAgentThreadsIncludesGovernance|HandleAgentAbortWritesGovernanceEvent|ChatPageManagedAgentGovernanceMarkers|ChatPageManagedAgent(EventCardMarkers|ReviewMarkers|DraftEntryMarkers))$"`、`git diff --check`。
- 下一步仍是 Phase 6.4.2：在治理基线之上接真实后端编排运行入口和更完整的超时/上限触发执行路径。

### 2026-05-13（Phase 7.1 Agent 协作视图与编排可视化）

**目标**：将 coordinator → worker → reviewer 的父子协作链路在 Web Inspector 中可视化为可点、可读、可复盘的工作流视图。

- **线程父子关系**：`AgentThread.ParentThreadID` 已有 JSON 标签 `parent_thread_id,omitempty`，API 自动返回，无需额外改动。
- **协作树视图**：`renderAgentThreads` 重构为层级树渲染。
  - 按 `parent_thread_id` 分组，顶线线程优先展示，子线程缩进归入 `agent-child-group`。
  - 子线程卡片带 `agent-card-child` 类，左侧蓝色竖线连接线（`border-left: 1.5px solid`）。
  - 新增 `findThread()` 辅助函数，处理孤儿线程和跨 run 父级。
- **事件时间线线程标签**：每条事件行新增紫色 `.evt-thread-badge`，显示截断 8 字符的 `thread_id`，便于在事件流中快速定位线程归属。
  - 同时保留原有错误/折叠 badge，线程标签前置展示。
- **编排摘要卡片**：`buildAgentSummaryBody()` 从 `sessionEvents` 中提取最近 `session.status` 事件的 `summary/completed_count/failed_count/stopped_count`，在 Agent 面板摘要栏显示"完成 N / 失败 N / 停止 N"统计。
  - 无摘要时回退到治理边界信息 + 线程查看提示。
- **实时状态轮询**：`fetchAgentThreads` 增加 `startAgentPoll / stopAgentPoll` 机制。
  - 线程中有 running/pending 状态时自动启动 3s 间隔轮询，全部完成后自动停止。
  - 状态变化时卡片立即更新颜色和摘要。
- **前端样式新增**：
  - `.agent-child-group`：子线程容器，左缩进 16px + 蓝色竖线
  - `.agent-card-child`：子线程卡片标记
  - `.evt-thread-badge`：紫色圆角线程标签
  - Agent 面板摘要标题从"Agent 线程"改为"Agent 协作"
- **验证**：`go build ./...` + `go test -count=1 ./...`（20 包全绿）。

### 2026-05-13（Phase 6.4.3 超时/上限自动停止 + 失败摘要）
- **Orchestrator 超时控制**：每个子 Agent goroutine 使用 `context.WithTimeout` 绑定治理策略 `MaxDurationSeconds`，超时自动停止并写入 `session.status` 事件。
- **后台收集器**：`handleAgentRun` 中新增结果收集 goroutine，每 2s 轮询线程状态，全部完成后调用 `BuildRunSummary` 产出结构化中文摘要并写入 DB 事件。
  - 摘要含 ✓/✗/⏱/⊘ 状态图标、已完成/失败/已停止统计表、建议下一步。
  - 收集器本身也有治理超时兜底，超时后标记未完成线程为 `stopped`。
- **新类型**：`types.AgentThreadStopped`（`"stopped"`）用于超时停止状态，区别于 `aborted`。
- **BuildRunSummary**：替代 `CollectAndSummarize`，产出完整中文 Markdown 摘要：
  - 线程列表含状态图标、摘要截断（200 字）、错误截断（120 字）。
  - 状态汇总表（已完成/失败/已停止）。
  - 智能建议：多任务建议减少并发/拆分；单失败建议修正重试；全完成确认。
- **前端**：`stopped` 线程卡片紫色边框 + 紫色状态标签（`.agent-card.stopped` / `.agent-card-status.stopped`）。
- **测试**：新增 6 个 `TestBuildRunSummary*` + 1 个治理摘要测试，覆盖全部完成/超时/混合失败/空结果场景。
- 验证通过：`go build ./...`、`go test -count=1 ./...`（20 包全绿）。

### 2026-05-13（Phase 6.4.2 后端编排入口 + 前端治理运行按钮）
- **后端**：新增 `POST /api/agent/run` API 端点，支持 `{session_id, task, roles, dry_run}` 请求体。
  - 默认 roles: `["worker", "reviewer"]`，支持 `coordinator`、`worker`、`reviewer` 三种角色。
  - `dry_run=true` 时仅返回治理边界预览（Agent 上限、活跃数、工具调用上限等），不实际运行。
  - 实际运行时通过 `Orchestrator.SpawnParallel` 以治理策略并行启动 Agent，写入 `session.status` 事件。
  - 返回 `{threads: [{thread_id, agent_name, agent_role, status}]}` 供前端追踪。
- **App 集成**：`App` 新增 `AgentOrchestrator *agent.Orchestrator` 字段，`New()` 中初始化；`allTools()` 改为公开 `AllTools()`。
- **前端**：草稿栏新增"治理运行"按钮（紫色边框样式），有草稿时自动显示。
  - 点击后先 dry_run 查询治理边界 → `confirm()` 弹窗展示上限/活跃/工具调用等 → 确认后 POST 执行。
  - 结果在状态栏反馈已启动 Agent 数量和角色名称。
- **测试**：新增 5 个 handler 测试（`TestHandleAgentRun*`），覆盖 405、无 task、无 app、dry_run、治理拒绝场景。
- 验证通过：`go build ./...`、`go test -count=1 ./...`（20 包全绿）。

### 2026-05-13（Phase 6.3 事件卡片复盘增强）
- 事件时间线改为中文事件卡片，保留原始 position、thread_id、call_id 等排查元信息。
- 新增 `eventTimelineRows` 聚合逻辑，按 `call_id` 将 `agent.tool_use` 与 `agent.tool_result` 折叠成同一张工具链卡片。
- 新增“错误优先”筛选入口，错误事件与失败工具结果可置顶复盘，并在面板摘要中显示当前状态。
- 新增 position 定位与短暂高亮，Agent 线程选择、事件卡片定位按钮可以跳到对应事件卡。
- 事件详情统一使用前端脱敏逻辑，覆盖 `sk-...`、Bearer 值、常见 key/token/secret/password 赋值与 JSON 字段形态。
- 新增回归测试：`TestChatPageManagedAgentEventCardMarkers`，覆盖卡片样式、折叠、错误优先、定位、详情展开、脱敏标记与不自动发送保护。
- 验证通过：`go test -count=1 ./internal/app`、`go test -count=1 ./internal/agent`、`go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check`、diff/staged 密钥扫描。
- HTTP smoke：在不停止现有 `localhost:9876` 服务的情况下，用 `ALARIC_WEB_ADDR=127.0.0.1:19988` 启动当前构建，确认 `/ping` 返回 `ok`，首页包含事件卡片标记，嵌入脚本解析通过，`/api/status` 未发现 key-like 值。

### 2026-05-13（Phase 6.2 多 Agent 安全启动入口）
- 欢迎区新增“多 Agent”快捷入口，Command Center 新增“多 Agent 处理当前任务”项。
- 新增 `multiAgentPromptFromInput` / `draftMultiAgentTask`，将当前输入包装为 coordinator、explorer、worker、tester、reviewer 协作草稿。
- 草稿明确要求保护用户改动、不写入或提交 API Key / Token / 密码 / 私密值、不自动提交、不自动推送，并通过 `setDraftSource` 标记“只填入输入框，不会自动运行”。
- Command Center 增加 `multi-agent` 类型、Agent 分组、排序优先级、组内数量限制与搜索别名。
- Web 运行增加 `ALARIC_WEB_ADDR` 覆盖，默认仍为 `:9876`，用于本地已有服务占用时启动当前构建做验证。
- 新增回归测试：`TestChatPageManagedAgentDraftEntryMarkers`、`TestWebListenAddrFromEnvironment`、`TestWebDisplayURL`。
- 验证通过：`go test -count=1 ./internal/app`、`go test -count=1 ./internal/agent`、`go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check`、diff 级密钥扫描。
- HTTP smoke：在不停止现有 `localhost:9876` 服务的情况下，用 `ALARIC_WEB_ADDR=127.0.0.1:19987` 启动当前构建，确认 `/ping` 返回 `ok`，首页包含多 Agent 草稿入口标记，嵌入脚本解析通过，`/api/status` 未发现 key-like 值。
- 浏览器自动化：内置浏览器连接超时，本轮以 HTTP smoke + 脚本解析覆盖页面服务与脚本可用性。

### 2026-05-13（Phase 6.1 Agent 事件复盘联动）
- Web Inspector 的 Agent 面板增加“查看事件”入口，点击线程后自动切到事件面板并筛选对应 `thread_id`。
- 事件时间线新增类型筛选：全部、回复、工具、结果、错误；支持清除线程筛选，并展示筛选后的计数。
- 前端保留最多 500 条会话事件并去重合并，避免轮询重复渲染；onclick 参数增加 JS 字符串转义。
- 兼容旧数据库：`scanGoalRecord` 对 `max_iterations` / `iteration_count` 的 NULL 值按 0 处理，修复本地 Web 启动时的旧数据扫描错误。
- 新增回归测试：`TestChatPageManagedAgentReviewMarkers`、`TestGoalScanAllowsLegacyNullOutcomeCounters`。
- 验证通过：`go test -count=1 ./internal/db ./internal/app`、`go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check`、diff 级密钥扫描。
- HTTP smoke：重新启动本地 Web 服务，确认 `/ping` 返回 `ok`，首页包含事件/Agent 联动标记，嵌入脚本解析通过，`/api/status` 未暴露 key-like 值。
- 浏览器自动化：内置浏览器连接连续超时，已用 HTTP 与脚本解析 smoke 覆盖页面服务与脚本可用性。

### 2026-05-13（Phase 1~5 自审加固）
- 检查结果：Phase 1~5 主功能已实现并提交，但发现 Session Event Log 在多 Agent 并发写入同一 DB 实例时，`MAX(position)+1` 存在唯一索引冲突风险。
- 修复内容：`AppendSessionEvent` 增加 DB 实例级事件追加互斥，保证同一进程内事件位置单调追加。
- API 加固：`/api/session/events` 成功响应补充 `ok: true`，与其它 Web API 响应习惯一致。
- 新增回归测试：`TestSessionEventConcurrentAppendPositions` 覆盖并发追加；`TestHandleSessionEventsReadsIncrementalEvents` 覆盖事件 API 增量读取。
- 验证通过：`go test -count=1 ./internal/db ./internal/app ./internal/harness`、`go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check`、diff 级密钥扫描。
- 凭证处理：未写入真实 API key、token、password 或 bearer 值；文档仅记录环境变量位置，不记录密钥值。

### 2026-05-13（Phase 1~5）
- Phase 1: Session Event Log 基座完整实现 (`fcb95a2`)
- Phase 2: Agent Thread / Multi-Agent 最小闭环 (`4fb15ef`)
- Phase 3: Outcome / Rubric 质量闭环 (`69a0db6`)
- Phase 4: EnvironmentProfile / Sandbox 收敛 (`625e2f4`)
- Phase 5: Vault 凭证引用模型，新增 `internal/vault` 包 (`5a812cd`)
- 新增包: `vault`（23 个内部包，+1）
- 源文件: 65 → 73，测试文件: 28 → 30
- 新增 `agent` 包测试覆盖，20 个测试包全部通过

### 2026-05-13（M4 收尾）
- Goal Scheduler 端到端集成测试：4 个新测试（`TestGoalSchedulerEnqueueAndConsume`、`TestGoalSchedulerEnqueuePausedGoal`、`TestGoalSchedulerFullLifecycle`、`TestGoalSchedulerStopsCleanly`）覆盖入列/排队/消费/完成/启停全链路
- 会话推荐升级：简键词计数 → TF-IDF 余弦相似度，新增 `buildTFIDFVectors` / `cosineSimilarity` / `tokenizeForTFIDF` 等纯 Go 实现，无外部依赖
- Windows go vet 验证通过（Go 1.26.2），已知问题已自动解决

### 2026-05-13（早前）
- 前端侧边栏重构 5 步完成：Header 精简、Sidebar 三标签（会话/状态/智能体）、SessionBar+Quickbar 删除融合、Inspector 默认折叠+localStorage、响应式打磨（260px sidebar、320px inspector、0.25s 过渡）+ Ctrl+N/I 快捷键
- Goal Scheduler: 新增 `Enqueue()` 手动入列、Web API `/api/goal/scheduler`（GET 状态 / POST enqueue/start/stop）、前端"加入队列"按钮+启停开关
- TUI 面板化: Ctrl+B 切换 28px 侧边栏、Ctrl+1/2/3 切换三标签、Agent 面板展示系统提示词/技能/工具/LSP/MCP
- MCP 增强: Resource/Prompt 协议类型、Client `refreshResources()`/`refreshPrompts()`/`GetPrompt()`、Manager `Resources()`/`Prompts()`、Status 含 ResourceCount/PromptCount、Web+TUI 面板展示
- Harness: 新增 `Tools()` 公开方法
- 全部改动 `go build` 通过、18 个测试包全部通过

### 2026-05-15 — 前端大打磨 + 7 项特色功能 + 健壮性优化

#### UX 打磨 (25 项修复)
- Monaco 加载失败降级 textarea、streaming 消息错误残留清理、移动端面板接入、未保存文件关闭确认
- 重发按钮实现、SSE 回退轮询提示、Terminal 断开重连、代码块浅色主题适配
- Inspector 折叠过渡动画、消息列表回到底部 FAB、Session 切换清空消息
- 运行时数据 15s 自动刷新、document.title 修复、历史消息可展开
- Ctrl+Enter 全局可用、时间戳定时刷新、主题切换过渡动画
- Header 状态点接入 running 状态、StatusBar Turn 去硬编码
- TaskLauncher 点击自动聚焦、ToolCard 参数展示优化

#### 关键 Bug 修复 (5 个上线阻塞问题)
- CSP 阻止 Monaco CDN → 白名单 cdn.jsdelivr.net
- embed FS 路径错误 (dist/ 前缀) → fs.Sub 剥离
- Vite 代理端口不匹配 8080→9876
- tools 字段非数组时 .join() 崩溃 → Array.isArray 保护
- internal/app/dist 旧产物 → 重新构建嵌入

#### 品牌设计
- Logo: 几何 "A" + 代码括号 + AI 火花（public/logo.svg）
- Favicon: 双层火花标记（public/favicon.svg）
- MascotAvatar: 可呼吸的卡通小火人组件（A 身形 × D 水晶质感融合）

#### 7 项特色功能
1. **代码故事线** — Chronicle 升级为时间线视图 + AI 摘要生成（/api/chronicle/generate）
2. **小火人成就系统** — 10 种成就自动追踪 + 弹窗通知
3. **MCP 插件市场** — Inspector 新增 MCP Tab 可视化管理
4. **代码健康报告** — 评分 A-D + LSP/Git/费用汇总
5. **AI 工作报告** — 会话结束自动生成人话版工作总结（DigestTab）
6. **智能嗅探** — 根据打开文件自动推荐下一步操作（ContextHints）
7. **记忆宫殿** — Memory Tab 升级为分类卡片（语言/风格/结构/安全/工作流）

#### 设置系统重构
- 从 localStorage 迁移到 .alaric/settings.json（项目文件）
- AI 可用现有 edit 工具直接管理设置
- SettingsPanel 重写：分类 toggle + 三种审批模式（手动/审查/全权）
- 11 个功能开关可单独启用/关闭
- 前端 30s 自动从服务器拉取设置变更

#### 健壮性优化
- i18n 翻译文件补全 90+ key（zh.json + en.json）
- Ctrl+, 快捷键打开设置面板
- SSE 断连指数退避自动重连（最多 3 次）
- Terminal WebSocket 断连自动重连
- AppDialog 自定义弹窗系统（替换浏览器 prompt/confirm）
- 统一会话管理（切换会话时中止运行中请求）

#### 技术指标
- 前端 42 源文件 | Go 23 测试包全部通过 | TypeScript 零错误 | Vite 构建 ~400ms
- Go binary ~42MB（含嵌入式前端 SPA）

### 2026-05-15（深夜 — 第二轮）— Phase 1-4 推进 + 对标优化

#### Phase 1: 稳定性 & 流畅度
- Verbose/Summary 工具输出切换（`verboseTools` 设置）
- StatusBar 实时 token 用量显示
- 会话归档（📦 归档/取消归档 + 活跃/归档筛选）
- SSE 断连指数退避自动重连

#### Phase 2: 多会话
- 会话快速切换标签（ChatView 顶部 SessionTabs）
- 会话导出增强

#### Phase 3: 深度体验
- 跟随系统自动切换主题（`themeAuto` 设置）
- 首次引导流程（OnboardingWizard 3步）
- 快捷键展示面板（SettingsPanel）

#### Phase 4: 生态扩展
- 自定义斜杠命令（CommandsTab 创建 + InputArea @补全）
- MCP 一键安装引导（复制配置模板）

#### Batch 1: 代码重构
- 抽取 `hooks/useMonaco.ts`（MonacoEditor 233→50行）
- 抽取 `components/common/FileTree.tsx`（WorkspaceTab 100→38行）
- 抽取 `services/sse.ts`（api.ts -53行, InputArea -44行）
- 会话按日期分组

#### 对标 Claude Code / Codex
- Transcript 对话记录查看器
- 消息气泡 Claude Code 风格（右对齐圆角 + 头像）
- ToolCard 卡片美化
- 侧边栏纵向 16 tab 图标+标签
- 三栏布局（侧栏|对话|IDE）
- 5层上下文管理
- Circuit Breaker 熔断
- 桌面通知
- `@` 文件引用 + `!` 终端模式 + `/` 斜杠补全
- `/copy` `/export` `/review` `/zen` 命令
- Zen 模式 (Ctrl+Z)
- 代码片段库 + 成本仪表板
- Diff 对比 + 右键菜单
- 会话删除 + 原生文件夹选择器
- API 错误消息人性化
- AppDialog 自定义弹窗系统（替换浏览器 prompt/confirm）
- 拖拽面板分隔线

#### Bug 修复（本轮对话）
- Windows DirFS 路径前导 `/` 问题
- CORS 头缺失导致 ES module 拒绝执行
- settings 变量模块级引用导致白屏
- 设置文件双重解码 + 类型断言 panic
- go vet sync.RWMutex 复制警告

### 2026-05-12
- 项目状态巡检：22 个内部包、28 个测试文件、17 个测试包全部通过
- 工作区干净，位于 master 分支，HEAD = 9b43110
- 创建 DEV_PROGRESS.md 进度文档

### 2026-05-15 ~ 2026-05-16（Codex 对齐：Phase A-E 工程闭环）

#### Phase A：Agent Worktree 隔离
- 新增 `internal/worktree/` 包：git worktree 管理（Create/Remove/Diff/DiffFiles/List/GC）
- Orchestrator.Spawn/SpawnSync 集成：每个 Agent 创建独立 worktree → 生成专属工具 → 注入 Harness
- Harness 新增 `WithWorkingDir()` 选项：激活 git stash 事务 + AGENTS.md/MEMORY.md 加载
- Worktree diff 自动汇总写入 Artifact summary + Session Event
- `DiffFiles` 包含 untracked 新文件；`Diff` 生成 new file pseudo-patch（跳过 binary/大文件）
- 10 个测试覆盖（创建/移除/并发/GC/cron）

#### Phase B：Run Artifact 结构化产出
- 新增 `internal/agent/artifact.go`：`RunArtifact` 14 字段结构体 + `BuildRunArtifact()` 收集器
- Agent 完成后自动构建 Artifact → 写入 `run.artifact` Session Event
- Web API `GET /api/agent/artifact` + 前端 AgentsTab 展开即拉取展示
- 展示：stats 行（耗时/工具调用数/文件数）+ 修改文件列表 + diff stat + 测试输出 + 错误

#### Phase C：Review & Apply 闭环
- 后端 3 端点：`GET /api/review/diff`、`POST /api/review/apply`、`POST /api/review/discard`
- Review 弹窗：文件列表 + 并排 diff（原始|修改后）+ 采纳全部/放弃全部
- Apply 自动 `git apply` + stage + 清理 worktree
- 路径约束：`..`/绝对路径拒绝；per-file apply 支持

#### Phase D：Git/PR 工作流 + 安全扫描
- 新增 `internal/git/` 包：Branch/Stage/Commit/Push/CreatePR（gh CLI + fallback URL）
- `internal/git/secret_scan.go`：提交前扫描敏感文件（.env/.pem/.key）+ 内容（sk-/ghp_/AKIA/password= 等 10 种模式）
- 3 端点：`POST /api/git/branch`、`POST /api/git/commit`、`POST /api/git/pr`
- 前端 "Create PR" 按钮：串起 stage → safety scan → commit → push → PR
- 12 个测试覆盖

#### Phase E：Automations 自动化调度
- 新增 `internal/automation/` 包：JSON Store + Cron 匹配器 + 后台循环 + 入队去重
- Automation Goal 创建时绑定 session（修复 runScheduledGoal 无 session 问题）
- Automation 完成后通过 `Goal.ParentID` 回写 RecordRun
- 3 端点：`GET /api/automations`、`POST/DELETE/PUT /api/automation`
- `POST /api/hooks/github`：GitHub push/PR/issues webhook 转 Goal
- 前端 AutomationTab：3 个预设模板 + 新建 + 启停 + 编辑（name/cron/prompt）+ 删除
- 10 个测试覆盖

#### 全链路修复（11 轮审查）
- **P0**：handleSettings 双重 Lock 死锁修复；Memory 系统闭环（/status.memories + update/delete）
- **P1**：SSE 事件字段 evt["type"]→evt["event"]；会话切换加载历史消息；session_id 回写 store
- **P1**：Changes 面板 source=all 合并三源；git kind M/A/D→modified/added/deleted
- **P1**：流式消息 delta/done 回找 streaming assistant 正确追加
- **P1**：Workspace 保存 base_hash 可选 + 保存后更新 hash；workspaceTab 用 entry.path
- **P1**：Cost/Health/Runtime 面板 session_id 守卫；Approval mode 接入 PermissionEngine.SetMode
- **P1**：AchievementNotification 条件 Hook 修复；Terminal WebSocket sync.Mutex + localhost Origin
- **前端基线**：tsconfig 宽松 noUnusedLocals + SettingsState 补全字段 + ESLint 规则调整
- **新增 UI**：VaultTab（凭证管理）+ EnvironmentTab（环境配置）+ AutomationTab 编辑模式

#### 技术指标
- 内部包：22 → 27（+worktree/git/automation/web_phase_handlers/artifact）
- 测试包：17 → 29（全部通过）
- Go vet：零警告
- 前端构建：tsc -b + vite build 通过
- ESLint：0 errors / 62 warnings
- diff 扫描：零密钥泄漏

### 2026-05-16（下午 — 企业化安全加固 + 产品闭环收尾）

#### 安全加固
- Web 默认绑定 `127.0.0.1:9876`（原 `:9876` 全接口）
- API Token 空时 `isLocalhost()` 检查拒绝非本地请求
- GitHub Webhook 默认拒绝（需 `webhook_secret` 配置）
- `GitHubWebhookSecret` 全链路：`z9TOMLConfig` → `ProjectConfig` → `Config.Load()` → `handleGitHubHook`
- HTTP Server 加 `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`
- `.gitignore` 覆盖 `.alaric.toml`/`.z9.toml`/`.z9.local.toml`/`.claude/`
- `.z9.toml` 已 `git rm --cached` 解除跟踪
- CI workflow：go 版本匹配 go.mod (1.26) + 完整流水线
- `Shutdown()` 调用 `automationStop()` 停止 cron 循环

#### 产品闭环收尾
- **OnModelSwitch 接线**：`buildServiceContext` 真的写入 `a.Config.DefaultModel`
- **OnProviderSwitch 接线**：写入 `a.Config.DefaultProvider`
- **/config 写操作**：`permission_mode` 支持 `auto`/`manual`/`review` 切换
- **Goal Scheduler 重启恢复**：`loadPersistedGoals` 将 `StatusActive` → `Pause()` → `Tick()` 重新入队
- **EnvironmentTab API 对齐**：`profile.id` + `profile_id` 匹配后端契约
- **VaultTab 字段对齐**：`env_var_name`/`status`/`source` 匹配后端

#### 技术指标
- 内部包：27
- 测试包：29（全部通过）
- Go vet：零警告
- 前端构建：tsc -b + vite build 通过
- ESLint：0 errors / 61 warnings
### 2026-05-21 - Optimization Phase 1/2: test tiers + reproducible build scripts

#### Completed
- Added a test-only cron loop interval hook so `internal/automation` cron-loop coverage no longer waits up to 90 seconds.
- Added `testing.Short()` skips for slow/expensive integration paths:
  - real-provider Agent E2E tests,
  - git worktree create/diff/list/GC/concurrent tests,
  - git commit/stage/secret-scan integration tests.
- Updated CI to run `go test -short -count=1 ./...` on all pushes/PRs and reserve full `go test -count=1 ./...` for push builds.
- Updated release build scripts to use `npm ci` instead of `npm install`:
  - `scripts/build.bat`
  - `scripts/build.sh`
- Updated README build instructions to use `npm ci`.

#### Verification
- `go test -short -count=1 ./internal/automation ./internal/agent ./internal/git ./internal/worktree`
- `go test -count=1 ./internal/automation ./internal/git ./internal/worktree`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `go test -count=1 ./...`

#### Current position
- Optimization plan Phase 1 and Phase 2 are implemented.
- Remaining planned optimization work starts with Phase 3: split `internal/app/web.go` by Web domain while keeping route/API behavior unchanged.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 10B slice 3: release checklist run metadata

#### Completed
- Continued Phase 10B release checklist UI polish.
- Extended `frontend/src/types/release.ts` with `started_at` and `finished_at`.
- Updated `ReleaseChecklistPanel` to show running state text, completed run duration, and completion time per check.
- Kept summaries bounded and collapsed behind details.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run ReleaseChecklist`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A backend release checklist is complete enough for UI use.
- Phase 10B release checklist panel now shows statuses, counts, summaries, durations, and completion times.
- Next Phase 10B slice can add a dedicated Release tab if needed, otherwise the current embedded panel is a usable first release-readiness UI.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- The UI continues to display only bounded summaries returned by the release API.

### 2026-05-21 - Optimization Phase 10B slice 2: release checklist panel extraction

#### Completed
- Continued Phase 10B Web release checklist UI.
- Added `frontend/src/types/release.ts` for shared release checklist API types.
- Added `frontend/src/components/inspector/release/ReleaseChecklistPanel.tsx`.
- Moved release checklist rendering, status metadata, per-check rows, expandable summaries, and status count badges out of `HealthTab.tsx`.
- Kept release checklist loading and run orchestration in `HealthTab.tsx`.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run ReleaseChecklist`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A backend release checklist is complete enough for UI use.
- Phase 10B has a dedicated release checklist panel component embedded in `HealthTab`.
- Next Phase 10B slice can add last-run timestamps/durations in the UI or consider a standalone Release tab if the panel grows further.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- The UI continues to display only bounded summaries returned by the release API.

### 2026-05-21 - Optimization Phase 10B slice 1: release checklist health panel

#### Completed
- Started Phase 10B Web release checklist UI.
- Extended `frontend/src/components/inspector/HealthTab.tsx` with a release checklist section.
- The panel loads `/api/release/checklist`, displays each release check status, command/description, and expandable bounded summary.
- Added per-check run buttons and an all-checks run button.
- Single-check runs merge only that check's result back into local state so other pending checks are not shown as skipped.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run ReleaseChecklist`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A backend release checklist is complete enough for UI use.
- Phase 10B has started with release checklist controls inside `HealthTab`.
- Next Phase 10B slice should split the release checklist UI into a dedicated component if it grows, or add status counts/last-run polish.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- The UI only displays bounded summaries returned by the release API.

### 2026-05-21 - Optimization Phase 10A slice 4: release checklist web API

#### Completed
- Continued Phase 10A release checklist integration.
- Added `internal/app/web_release.go` with `/api/release/checklist`.
- `GET /api/release/checklist` returns the default pending checklist without executing checks.
- `POST /api/release/checklist` runs selected check IDs through the release runner and returns checklist plus status counts.
- Wired the route in `NewTestHandler`.
- Added stable JSON tags to release checklist model structs.
- Added focused Web tests for GET defaults, selected Web HTTP smoke execution, and request base URL derivation.

#### Verification
- `go test -count=1 ./internal/app -run ReleaseChecklist`
- `go test -count=1 ./internal/release`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A now has model, runner, secret scan, Web HTTP smoke, and a backend Web API.
- Next work can start Phase 10B by exposing this API in the Web UI, likely from `HealthTab` first.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- API responses use bounded, scrubbed runner summaries.

### 2026-05-21 - Optimization Phase 10A slice 3: configurable web HTTP smoke

#### Completed
- Continued Phase 10A release checklist runner work.
- Added configurable Web HTTP smoke support to `internal/release.Runner` via `SmokeBaseURL` and injectable `HTTPClient`.
- Implemented smoke checks for `/ping` and `/api/status`.
- Kept missing/invalid smoke configuration as an explicit failure instead of silently passing.
- Added tests for missing base URL, passing smoke, and failing HTTP status.

#### Verification
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run Release`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A now has release checklist model, runner, secret scan action, and configurable Web HTTP smoke.
- Next Phase 10A slice should expose selected release checklist execution through an app/web API.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- HTTP smoke summaries only include endpoint paths and status codes.

### 2026-05-21 - Optimization Phase 10A slice 2: release checklist runner

#### Completed
- Continued Phase 10A release checklist backend work.
- Added `internal/release/runner.go`.
- Added a `Runner` that can run selected checklist items, skip unselected checks, execute shell checks, dispatch action checks, capture duration/timestamps, scrub secrets, and bound result summaries.
- Implemented `secret-scan` action coverage for staged file scan plus staged and unstaged git diffs without emitting raw secret values.
- Left `web-http-smoke` as an explicit not-configured failure until an HTTP target/config is wired in a later slice.
- Added `internal/release/runner_test.go` for selected-check execution, skipped checks, failed output scrubbing/bounding, secret-scan failure scrubbing, unstaged diff detection without leaking the value, and unsupported action handling.

#### Verification
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run Release`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A now has the release checklist model and a backend runner.
- Next Phase 10A slice should expose this runner through an app/web API or add configurable Web HTTP smoke execution.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- Release runner output is scrubbed with the vault scrubber before summaries are stored.

### 2026-05-21 - Optimization Phase 10A slice 1: release checklist model

#### Completed
- Started Phase 10A release checklist backend model.
- Added `internal/release/checklist.go`.
- Added central release check definitions for short/full Go tests, vet, build, frontend build/lint, diff check, secret scan, and Web HTTP smoke.
- Added checklist run status, result summary bounding, duration/timestamp fields, lookup, result update, and status counting helpers.
- Added `internal/release/checklist_test.go` for stable defaults, pending initialization, bounded summaries, invalid excerpt limits, and status counts.
- This slice only models checks; it does not execute commands, commit, push, or print secret values.

#### Verification
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run Release`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has safe storage helpers and shared session API types.
- Phase 10A has started with the central release checklist model.
- Next Phase 10A slice should add an executor/result service or API surface that runs selected checks with bounded output.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- Secret scan is modeled as a checklist item only; no secret values are emitted.

### 2026-05-21 - Optimization Phase 8D slice 2: shared session API types

#### Completed
- Continued Phase 8D shared frontend types.
- Added `frontend/src/types/session.ts` with `SessionResponse`, `RecommendedSessionResponse`, and `toSession`.
- Replaced duplicate session API response mapping in `LeftTree.tsx` and `Sidebar.tsx`.
- Kept session store shape and UI behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D now has safe storage helpers and shared session API types.
- Next optimization slice can continue with small shared API types where duplication is obvious, or move to Phase 10A release checklist modeling.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8D slice 1: frontend storage helpers

#### Completed
- Started Phase 8D shared frontend helpers.
- Added `frontend/src/utils/storage.ts` with safe `readString`, `writeString`, `readJSON`, `readJSONArray`, and `writeJSON` helpers.
- Replaced unsafe non-sensitive `localStorage` JSON reads/writes for archived sessions, snippets, digests, custom commands, achievements, locale, theme preferences, inspector collapsed state, and onboarding dismissal.
- Added array-shape fallback for persisted arrays so valid-but-wrong local JSON values degrade to `[]` instead of breaking UI panels.
- Kept `alaric_token` access separate and unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- Phase 8B is complete.
- Phase 8C UI split is effectively complete.
- Phase 8D has started with shared safe storage helpers.
- Next Phase 8D slice can extract shared frontend API/session types or continue replacing remaining non-token storage access if new candidates appear.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.
- Token storage/read paths were intentionally not routed through the generic helper in this slice.

### 2026-05-21 - Optimization Phase 8C slice 4: Agent thread list extraction

#### Completed
- Continued Phase 8C for `frontend/src/components/inspector/AgentsTab.tsx`.
- Added `frontend/src/components/inspector/agents/AgentThreadList.tsx`.
- Moved thread collection rendering into a dedicated list component that composes `AgentThreadCard`.
- Kept artifact storage, expanded state, abort, toggle, and review handlers owned by `AgentsTab.tsx`.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run Agent`
- `go test -count=1 ./internal/app ./internal/agent`

#### Current position
- Phase 8B is complete.
- Phase 8C has split Agent types/helpers, review modal, thread card, and thread list UI.
- Remaining Phase 8C work is now optional/follow-up: consider a hook extraction for Agent thread loading/artifact fetching, or move to Phase 8D shared frontend types/storage helpers.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 3: Agent thread card extraction

#### Completed
- Continued Phase 8C for `frontend/src/components/inspector/AgentsTab.tsx`.
- Added `frontend/src/components/inspector/agents/AgentThreadCard.tsx`.
- Moved thread card header, status icon, stats row, review trigger, modified files, diff stat, test output, error message, and summary rendering out of `AgentsTab.tsx`.
- Kept thread expansion state, artifact fetching, and action handlers in the parent for the current slice.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run Agent`
- `go test -count=1 ./internal/app ./internal/agent`

#### Current position
- Phase 8B is complete.
- Phase 8C is in progress with review modal and thread card UI extracted.
- Next Phase 8C slice should extract the remaining thread list wrapper or related small presentation pieces if needed.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 2: Agent review modal extraction

#### Completed
- Continued Phase 8C for `frontend/src/components/inspector/AgentsTab.tsx`.
- Added `frontend/src/components/inspector/agents/AgentReviewModal.tsx`.
- Moved review modal rendering, file list rendering, diff panes, and PR form rendering out of `AgentsTab.tsx`.
- Kept review state ownership, API calls, apply/discard, file selection, and PR creation actions in the parent for this low-risk UI split.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run Agent`
- `go test -count=1 ./internal/app ./internal/agent`

#### Current position
- Phase 8B is complete.
- Phase 8C is in progress with Agent types/helpers and review modal UI extracted.
- Next Phase 8C slice should extract Agent thread card/list UI while keeping action handlers in the parent until the split is stable.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 1: Agent inspector types and helpers

#### Completed
- Started Phase 8C for `frontend/src/components/inspector/AgentsTab.tsx`.
- Added `frontend/src/components/inspector/agents/types.ts` for Agent thread, artifact, and review state types.
- Added `frontend/src/components/inspector/agents/helpers.ts` for status style, duration formatting, and artifact file selection helpers.
- Kept Agent thread loading, artifact review, abort, apply/discard, and PR creation behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run Agent`
- `go test -count=1 ./internal/app ./internal/agent`

#### Current position
- Phase 8B is complete and Phase 8C has started.
- Next Phase 8C slice should extract Agent thread list/card UI or review modal UI.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 9: composer submit hook extraction

#### Completed
- Added `frontend/src/components/chat/composer/useComposerSubmit.ts`.
- Moved AI submit, SSE startup, fallback polling, abort, and shell-mode delegation out of `InputArea.tsx`.
- Reduced `InputArea.tsx` to the composer container, autocomplete state, input handling, and render wiring.
- Current `InputArea.tsx` size is about 152 lines.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app`
- `git diff --check`

#### Current position
- Phase 8B is functionally complete for the planned `InputArea.tsx` split.
- Next planned phase in `docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md` is Phase 8C: split `AgentsTab.tsx`.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 8: composer stream event extraction

#### Completed
- Added `frontend/src/components/chat/composer/streamEvents.ts`.
- Moved AI stream event handling, stream completion, error cleanup, and title/digest side effects out of `InputArea.tsx`.
- Kept SSE connection setup, shell-mode handling, autocomplete, and event wiring in the composer.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app`

#### Current position
- Phase 8B has now separated the major stream-event handler from the submit path.
- `InputArea.tsx` is substantially smaller and the remaining submit path is much easier to read, but the final AI submission orchestration still lives there.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 7: shell command branch extraction

#### Completed
- Added `frontend/src/components/chat/composer/shellCommand.ts`.
- Moved the `!` shell-mode branch out of `InputArea.tsx`.
- Kept normal AI submit, SSE streaming, session sync, and autocomplete behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app`

#### Current position
- Phase 8B has separated the shell command branch from the AI submit path.
- The remaining `InputArea.tsx` submit logic is the core AI stream/session/event orchestration and should be extracted only in a focused follow-up with the same frontend + `internal/app` verification.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 6: composer event hook extraction

#### Completed
- Added `frontend/src/components/chat/composer/useComposerEvents.ts`.
- Moved global composer events for send, focus, and new-session reset out of `InputArea.tsx`.
- Kept the `doSend` implementation and abort behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B has split most low-risk composer UI/resource/event concerns.
- Remaining major work is submit/stream/session orchestration, which should be split in a dedicated high-attention slice with backend smoke checks.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 5: composer resource hook extraction

#### Completed
- Added `frontend/src/components/chat/composer/useComposerResources.ts`.
- Moved slash command and workspace tree loading out of `InputArea.tsx`.
- Kept autocomplete state, insertion, keyboard navigation, and submit flow in `InputArea.tsx`.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B has reduced `InputArea.tsx` to the remaining interaction and submit orchestration.
- Next recommended slice is extracting keyboard shortcut/event wiring or autocomplete insertion helpers, leaving stream submission for the final split.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 4: frontend command action extraction

#### Completed
- Added `frontend/src/components/chat/composer/frontendCommands.ts`.
- Moved local slash command actions for `/copy`, `/export`, and `/zen` out of `InputArea.tsx`.
- Kept autocomplete insertion and backend slash command behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B now separates composer UI, autocomplete derivation, and local command actions.
- Remaining high-risk logic in `InputArea.tsx` is primarily submit/stream/session orchestration and should be split last with focused smoke testing.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 3: autocomplete helper extraction

#### Completed
- Added `frontend/src/components/chat/composer/autocomplete.ts` for pure autocomplete helpers.
- Moved built-in frontend command definitions and matching-file/matching-command derivation out of `InputArea.tsx`.
- Kept keyboard navigation, mouse selection, command execution, and file mention insertion behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B composer split now has UI and pure autocomplete derivation separated.
- Next recommended slice is extracting composer command actions or event shortcuts before touching submit/stream handling.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 2: composer input bar extraction

#### Completed
- Extracted the textarea and send/stop button UI from `frontend/src/components/chat/InputArea.tsx`.
- Added `frontend/src/components/chat/composer/ComposerInputBar.tsx`.
- Kept send, abort, keyboard handling, textarea resizing, and autocomplete state ownership in `InputArea.tsx`.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B composer split is progressing through low-risk UI extraction first.
- Next recommended slice is extracting autocomplete loading/state helpers or composer shortcuts while keeping submit/stream handling untouched.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 1: chat composer dropdown extraction

#### Completed
- Extracted autocomplete display data/types into `frontend/src/components/chat/composer/types.ts`.
- Extracted the slash/file autocomplete dropdown UI into `frontend/src/components/chat/composer/AutocompleteDropdown.tsx`.
- Rewired `frontend/src/components/chat/InputArea.tsx` to use the new dropdown component while keeping send, stream, permission, and autocomplete behavior in place.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8B has started with the least risky part of the composer split.
- Remaining composer work still sits in `InputArea.tsx`; next steps should peel off state/shortcuts/submit helpers before moving more JSX out.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 9: frontend lint baseline closed

#### Completed
- Reworked `frontend/src/components/chat/InputArea.tsx` autocomplete mouse selection so ref-based text insertion is triggered from a pending state effect rather than directly from render-bound handlers.
- Moved `frontend/src/components/inspector/DigestTab.tsx` auto-generation listener below the digest generator declaration to satisfy React compiler declaration-order checks.
- Reworked `frontend/src/hooks/useMonaco.ts` editor initialization to use refs for latest callbacks and dedicated sync effects for value, language, and read-only state.
- Frontend lint baseline moved from 3 warnings to 0 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A frontend lint cleanup is closed.
- Production build still reports Vite's existing large-chunk advisory for the main bundle; that is not a lint/build failure and should be handled in a later bundle-splitting optimization phase.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 8: layout and terminal hook cleanup

#### Completed
- Deferred sidebar-to-right-panel tab synchronization in `frontend/src/components/layout/RightContext.tsx`.
- Deferred initial session/recommendation loading in `frontend/src/components/layout/Sidebar.tsx`.
- Reworked terminal reconnect recursion in `frontend/src/components/terminal/TerminalPanel.tsx` through a ref-backed reconnect handler and deferred disconnected-state cleanup on hide.
- Current frontend lint baseline moved from 7 warnings to 3 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A has three warnings remaining:
  - `InputArea.tsx` autocomplete ref access,
  - `DigestTab.tsx` digest generator declaration order,
  - `useMonaco.ts` effect dependency contract.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 7: inspector data effect cleanup

#### Completed
- Deferred first-load state updates in these inspector panels:
  - `frontend/src/components/inspector/ChangesTab.tsx`
  - `frontend/src/components/inspector/ChronicleTab.tsx`
  - `frontend/src/components/inspector/CommandsTab.tsx`
  - `frontend/src/components/inspector/CostTab.tsx`
  - `frontend/src/components/inspector/EnvironmentTab.tsx`
  - `frontend/src/components/inspector/EventsTab.tsx`
  - `frontend/src/components/inspector/GoalTab.tsx`
  - `frontend/src/components/inspector/HealthTab.tsx`
- Added a stable `useCallback` wrapper for Chronicle entry loading so filter changes and summary refresh share the same loader.
- Current frontend lint baseline moved from 15 warnings to 7 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A structural React hook cleanup is close to complete.
- Remaining warnings are in `InputArea.tsx`, `DigestTab.tsx`, `RightContext.tsx`, `Sidebar.tsx`, `TerminalPanel.tsx`, and `useMonaco.ts`.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 6: inspector load effect cleanup

#### Completed
- Reworked initial load effects in:
  - `frontend/src/components/inspector/AutomationTab.tsx`
  - `frontend/src/components/inspector/MCPTab.tsx`
  - `frontend/src/components/inspector/MemoryTab.tsx`
- Added stable `useCallback` wrappers for the MCP and memory load handlers so refresh buttons and first-load effects share the same loading path.
- Current frontend lint baseline moved from 18 warnings to 15 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A structural React hook cleanup is continuing.
- Remaining warnings are now concentrated in chat autocomplete, git/status inspector tabs, digest/terminal declaration order, sidebar/right-context effect sync, and Monaco dependencies.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 5: AgentsTab load effect cleanup

#### Completed
- Reworked `frontend/src/components/inspector/AgentsTab.tsx` so the initial `load()` call is scheduled from the effect instead of invoked synchronously inside the effect body.
- Preserved existing Agent thread loading, refresh, abort, review, and PR creation behavior.
- Current frontend lint baseline moved from 19 warnings to 18 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A structural React hook cleanup is continuing.
- Remaining warnings are concentrated in `InputArea.tsx`, inspector tabs, `RightContext.tsx`, `Sidebar.tsx`, `TerminalPanel.tsx`, and `useMonaco.ts`.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 4: AchievementNotification hooks cleanup

#### Completed
- Reworked `frontend/src/components/common/AchievementNotification.tsx` so visibility and phase updates are scheduled through timers instead of synchronous effect state writes.
- Preserved the existing achievement notification enter/show/exit timing and cleanup behavior.
- Current frontend lint baseline moved from 20 warnings to 19 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A structural React hook cleanup is continuing.
- Next focused targets remain `InputArea.tsx`, `AgentsTab.tsx`, and the inspector tabs with effect-driven loading state.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 3: CommandCenter hooks cleanup

#### Completed
- Reworked `frontend/src/components/common/CommandCenter.tsx` so session and workspace command items are derived from subscribed Zustand state instead of reading stores during render/effect cleanup paths.
- Split search-result clearing and command-index reset into deferred effects to satisfy React compiler hook rules without changing command-center behavior.
- Current frontend lint baseline moved from 24 warnings to 20 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- Phase 8A is still in progress for structural React hook warnings.
- Next focused targets are `InputArea.tsx`, `AgentsTab.tsx`, and the inspector tabs that load data synchronously from effects.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 3 slice: web handler split

#### Completed
- Split session handlers from `internal/app/web.go` into `internal/app/web_session.go`.
- Split agent orchestration handlers from `internal/app/web.go` into `internal/app/web_agent.go`.
- Split environment and vault handlers from `internal/app/web.go` into `internal/app/web_environment.go`.
- Kept route registration and API behavior unchanged; moved original function bodies from the previous web file and formatted.

#### Verification
- `go test -count=1 ./internal/app`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`

#### Current position
- Phase 3 first slice is complete.
- Next optimization slice should continue splitting `internal/app/web.go` by workspace/status/goal/template domains, then move to `internal/commands/commands.go`.

### 2026-05-21 - Optimization Phase 3 slice 2: web domain split

#### Completed
- Split miscellaneous Web handlers into `internal/app/web_misc_handlers.go`.
- Split workspace and git diff Web logic into `internal/app/web_workspace.go`.
- Split Goal HTTP handlers and Goal event helpers into `internal/app/web_goal.go`.
- Split status endpoint and status/history helpers into `internal/app/web_status.go` and `internal/app/web_status_helpers.go`.
- Split SSE/poll/abort/permission runtime handlers into `internal/app/web_runtime.go`.
- Split harness event mapping and test summary helpers into `internal/app/web_events.go`.
- Split Web start/slash-command planning and compact flow into `internal/app/web_start.go`.

#### Verification
- `go test -count=1 ./internal/app`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`

#### Current position
- `internal/app/web.go` is reduced to the server/type/router/template core plus shared constants.
- Remaining Phase 3 cleanup can focus on extracting the inline template/front-end asset boundary, or proceed to Phase 4 command package splitting.

### 2026-05-21 - Optimization Phase 4 slice 1: command core split

#### Completed
- Split command package core definitions out of `internal/commands/commands.go`:
  - `internal/commands/registry.go` for command types, command definitions, registry, and `ShouldRunHarness`.
  - `internal/commands/service.go` for `ServiceContext` and command-facing summary DTOs.
  - `internal/commands/builtin.go` for builtin command registration order.
- Kept existing command handler implementations in `internal/commands/commands.go` for this slice.
- Fixed the split to preserve UTF-8 source content and avoid leaking key-like values.

#### Verification
- `go test -count=1 ./internal/commands`
- `go test -count=1 ./internal/app ./internal/tui`
- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`

#### Current position
- Optimization Phase 4 has started with the safest mechanical split.
- Next optimization slice should move command handlers by domain (`goal`, `config/model/history`, `git`, `system/help`) while preserving `/help`, `/model`, `/config`, `/sessions`, and `/goal` behavior.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 4 slice 2: goal and git command split

#### Completed
- Moved `/goal` handler and Goal helper functions from `internal/commands/commands.go` to `internal/commands/goal.go`.
- Moved `/review`, `/commit`, `/pr`, and shared `runGitCmd` from `internal/commands/commands.go` to `internal/commands/git.go`.
- Kept builtin command registration order unchanged and left remaining system/config/history/help handlers in `commands.go` for the next slice.

#### Verification
- `go test -count=1 ./internal/commands`
- `go test -count=1 ./internal/app ./internal/tui`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`

#### Current position
- Phase 4 command package split is progressing by command domain.
- Next optimization slice should split the remaining `commands.go` domains into `system.go`, `config.go`, `model.go`, `history.go`, and `help.go` or another similarly small grouping.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 4 slice 3: remaining command domain split

#### Completed
- Split remaining command handlers out of `internal/commands/commands.go`:
  - `internal/commands/system.go` for `/compact`, `/init`, `/doctor`, `/skills`, `/help`, `/clear`, and `/exit`.
  - `internal/commands/config.go` for `/config` and `/settings`.
  - `internal/commands/model.go` for `/model`.
  - `internal/commands/history.go` for `/history` and `/sessions`.
- Reduced `commands.go` to the package-level command-system header; command definitions, service DTOs, builtin registration, and handlers now live in domain files.
- Kept builtin registration order and command behavior unchanged.

#### Verification
- `go test -count=1 ./internal/commands`
- `go test -count=1 ./internal/app ./internal/tui`
- `go test -count=1 ./internal/app -run TestWebGitSummaryGroupsChangedFiles`
- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`

#### Current position
- Optimization Phase 4 command package split is effectively complete.
- Next optimization work can proceed to Phase 8 frontend quality/component split, Phase 6 model routing, or a small cleanup pass to remove the now-empty `commands.go` shell if desired.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Next optimization execution planning

#### Completed
- Created `docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md` as the detailed next-wave execution plan.
- Updated `docs/INDEX.md` with the new planning document entry.
- Selected the next recommended order:
  1. command package cleanup,
  2. frontend quality baseline,
  3. chat composer split,
  4. Agent inspector split,
  5. shared frontend types/storage helpers,
  6. release checklist backend and Web panel,
  7. model routing,
  8. search enhancement,
  9. Harness deep split last.

#### Verification
- Documentation-only change; no runtime test required.
- `git diff --check`

#### Current position
- Optimization Phase 1-4 are complete.
- The next implementation task should start with Phase 4.5 command package cleanup, then move to Phase 8A frontend quality baseline.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 4.5: command package cleanup

#### Completed
- Removed the now-empty `internal/commands/commands.go` shell left after the command domain split.
- Added `internal/commands/doc.go` with a short package comment.
- Kept all command definitions, registration, and handler behavior unchanged.

#### Verification
- `go test -count=1 ./internal/commands`
- `go test -count=1 ./internal/app ./internal/tui`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`

#### Current position
- Phase 4 command package split and cleanup are fully closed.
- Next task in `docs/NEXT_OPTIMIZATION_EXECUTION_PLAN.md` is Phase 8A: frontend quality baseline and low-risk lint cleanup.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 1: frontend baseline cleanup

#### Completed
- Ran frontend lint/build baseline.
- Reduced low-risk lint warnings by removing unused imports, unused local variables, and a few empty-block/no-op patterns in:
  - `frontend/src/components/chat/ChatView.tsx`
  - `frontend/src/components/chat/ContextHints.tsx`
  - `frontend/src/components/chat/InputArea.tsx`
  - `frontend/src/components/chat/OnboardingWizard.tsx`
  - `frontend/src/components/chat/SessionTabs.tsx`
  - `frontend/src/components/editor/DiffView.tsx`
  - `frontend/src/components/layout/RightContext.tsx`
  - `frontend/src/components/layout/RightPanel.tsx`
  - `frontend/src/components/layout/Sidebar.tsx`
  - `frontend/src/components/layout/StatusBar.tsx`
  - `frontend/src/components/settings/SettingsPanel.tsx`
  - `frontend/src/components/common/CommandCenter.tsx`
  - `frontend/src/components/inspector/ChangesTab.tsx`
  - `frontend/src/components/inspector/DigestTab.tsx`
- Reworked Sidebar session-loading callbacks with `useCallback` to remove the declaration-order warning.
- Current frontend lint baseline moved from 61 warnings to 33 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`

#### Current position
- Phase 8A is in progress.
- Remaining warnings are mostly structural React hooks issues and should be handled in the next focused frontend slice, not in the same cleanup pass.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8A slice 2: LeftTree lint cleanup

#### Completed
- Cleaned `frontend/src/components/layout/LeftTree.tsx`:
  - removed unused icon imports,
  - replaced `any` session response parsing with a typed `SessionResponse`,
  - added the missing `setSessions` effect dependency,
  - replaced an empty catch block with an explicit no-op.
- Cleaned two remaining low-risk warnings:
  - `frontend/src/components/chat/ChatView.tsx` empty catch block,
  - `frontend/src/components/layout/RightPanel.tsx` unused settings import.
- Current frontend lint baseline moved from 33 warnings to 24 warnings.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- Phase 8A low-risk cleanup is effectively complete.
- Remaining warnings are React hooks structural warnings and should be handled by focused component refactors, starting with `CommandCenter`, `InputArea`, or `AgentsTab`.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 6A slice 4: model runtime visibility

#### Completed
- Added a safe `ModelRuntimeSummary` to the command service context.
- Exposed effective model runtime state in `/doctor`:
  - routing enabled,
  - effective route and model id,
  - fallback reason when present,
  - reasoning effort status,
  - capability flags for `max_completion_tokens`, `reasoning_effort`, and `thinking_budget`.
- Added the same summary to Web `/api/status` as `model_runtime`.
- Added focused tests for both command output and JSON status output.

#### Verification
- `go test -count=1 ./internal/commands ./internal/app ./internal/config ./internal/provider`

#### Current position
- The model routing/capability observability slice is complete.
- The next useful optimization step is either wiring actual route selection into runtime execution or continuing the remaining product-engine closure backlog.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 6A slice 5: runtime model routing

#### Completed
- Wired configured `model_routing` into `App.NewHarness`:
  - planner route can become the default Harness provider,
  - executor route is passed into the existing Harness router for simple tasks,
  - missing or unavailable route providers fall back to the previous default behavior.
- Updated Harness routing to evaluate the latest user message when deciding planner vs executor, instead of being biased by older conversation history.
- Added focused tests for:
  - App-level planner route selection,
  - Harness simple-message executor routing,
  - Harness complex-message planner routing.

#### Verification
- `go test -count=1 ./internal/harness -run "TestRun_RoutesLatest|TestRun_Appends"`
- `go test -count=1 ./internal/app -run TestNewHarnessUsesConfiguredPlannerRoute`
- `go test -count=1 ./internal/harness ./internal/app ./internal/config ./internal/provider` was attempted; `internal/harness`, `internal/config`, and `internal/provider` passed, while two existing `internal/app` Git diff endpoint tests failed with `no diff available` in temporary test repositories. This appears unrelated to the model-routing change and needs a separate focused pass.

#### Current position
- Model routing has moved from configuration/visibility into runtime Harness construction for provider-level routes.
- Remaining limitation: routing between multiple models under the same provider still depends on constructing per-model provider instances from config.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 1: composer autocomplete hook

#### Completed
- Confirmed the current frontend lint baseline is clean: `npm run lint` reports no warnings or errors.
- Extracted `InputArea.tsx` autocomplete state, matching, insertion, pending selection, and keyboard navigation into `frontend/src/components/chat/composer/useComposerAutocomplete.ts`.
- Reduced `InputArea.tsx` to a thin container that wires stores, submit/events hooks, autocomplete hook, dropdown, and input bar.
- Kept send/SSE/permission behavior inside the existing submit/events hooks unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ChatPage|HandleStatus|WebStatus"`

#### Current position
- Phase 8A frontend lint cleanup is complete at the current baseline.
- Phase 8B InputArea split is in progress; autocomplete has been extracted.
- Remaining Phase 8B work should split submit/stream/session orchestration carefully, with focused Web smoke checks.
- Vite still reports the existing large-chunk advisory; this is not a build failure and should be handled in a later bundle-splitting phase.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8B slice 2: composer request runner

#### Completed
- Extracted the `/start` request, session store update, SSE stream setup, and polling fallback from `useComposerSubmit.ts` into `frontend/src/components/chat/composer/requestRunner.ts`.
- Kept `useComposerSubmit.ts` focused on UI state transitions, shell-command short-circuiting, stream event handler wiring, error cleanup, and abort.
- Left send, SSE, polling, and abort API behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "ChatPage|PlanWebStart|HandleStatus|WebStatus"`

#### Current position
- Phase 8B InputArea split is still in progress.
- Autocomplete and request-running concerns are now extracted from the composer.
- Remaining Phase 8B work should focus on smaller pieces around submit lifecycle/error cleanup, then stop before broader chat/session orchestration changes.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 1: AgentsTab state hook

#### Completed
- Extracted `AgentsTab.tsx` state and actions into `frontend/src/components/inspector/agents/useAgentsTab.ts`.
- Reduced `AgentsTab.tsx` to a render shell that wires `AgentReviewModal`, `AgentThreadList`, loading state, and the run button.
- Kept Agent thread loading, run, abort, artifact loading, review diff selection, apply/discard, and PR creation API behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "Agent|ChatPage|HandleStatus|WebStatus"`

#### Current position
- Phase 8C Agent inspector split is in progress.
- The main tab state/action layer is now isolated; remaining work can split smaller review/PR helpers or thread/artifact fetching hooks.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 2: agent review hook

#### Completed
- Extracted review/PR state and actions from `useAgentsTab.ts` into `frontend/src/components/inspector/agents/useAgentReview.ts`.
- Kept `useAgentsTab.ts` focused on thread loading, expand/collapse, artifact loading, and run/abort entry points.
- Kept agent review, apply/discard, and PR creation API behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "Agent|ChatPage|HandleStatus|WebStatus"`

#### Current position
- Phase 8C Agent inspector split continues to move outward into smaller hooks.
- The agent review/PR path is now isolated; next sub-slice can focus on thread/artifact data flow or stop if the component is already at an acceptable maintenance size.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-21 - Optimization Phase 8C slice 3: agent threads hook

#### Completed
- Extracted thread loading, run/abort entry points, expand/collapse state, and artifact fetching from `useAgentsTab.ts` into `frontend/src/components/inspector/agents/useAgentsThreads.ts`.
- Reduced `useAgentsTab.ts` to a coordinator that combines `useAgentsThreads` and `useAgentReview`.
- Kept Agent thread, artifact, review, and PR API behavior unchanged.

#### Verification
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app -run "Agent|ChatPage|HandleStatus|WebStatus"`

#### Current position
- Phase 8C Agent inspector split is now structurally complete for the main tab: render shell, thread hook, and review hook are separated.
- Remaining Phase 8C work is optional polish unless a specific agent UI behavior needs deeper extraction.
- Vite still reports the existing large-chunk advisory; this is not a build failure.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase: native multimodal message routing

#### Completed
- Routed `ImageURLContent` through native chat messages for OpenAI-compatible providers, Anthropic, and Gemini.
- Added model capability gating so text-only models return a clear image attachment error instead of silently dropping images.
- Added provider-specific image payload conversion:
  - OpenAI-compatible: `image_url` content blocks with normalized detail.
  - Anthropic: base64 `image` source blocks from data URLs.
  - Gemini: inline image parts via `genai.NewPartFromBytes`.
- Added focused provider tests for native image conversion and unsupported-image error behavior.

#### Verification
- `go test -count=1 ./internal/provider`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`
- Diff secret scan excluding `DEV_PROGRESS.md`

#### Current position
- Vision adapter work is complete for OpenAI-compatible, Gemini, and Anthropic.
- Native multimodal routing is now implemented for the same provider families when the selected model is marked `SupportsAttachments`.
- Remaining recommended work: add end-to-end UI/API coverage that sends an actual screenshot/image through a normal chat request, then validate provider/model capability display in the product UI.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase: capability fallback and product visibility

#### Completed
- Exposed `supports_attachments` in model runtime status and route diagnostics.
- Updated `/doctor` capability output to include attachment/image input support.
- Merged native chat-model image capability into Web vision status, so a project without a separate vision adapter key can still show whether the current chat model can accept images.
- Kept fallback screenshot analysis explicit: local fallback remains marked separately from native/adapter semantic vision.
- Added Health panel "Chat images" status to show whether the active chat model is image-capable or text-only.
- Added tests for native-capable chat models without adapter keys, text-only models, route attachment diagnostics, and doctor capability output.

#### Verification
- `go test -count=1 ./internal/app -run "WebVisionCapabilities|HandleStatusBuildsModelRouteDiagnostics"`
- `go test -count=1 ./internal/commands -run "DoctorCommandIncludesModelRuntimeSummary"`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app ./internal/commands ./internal/provider` was retried after an initial transient Windows Git-process cleanup failure in `TestWebGitSummaryIncludesDiffFiles`; the subsequent dedicated `go test -count=1 ./internal/app` passed.
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `git diff --check`
- Diff secret scan excluding `DEV_PROGRESS.md`; only safe `APIKey` field names were matched, no real key values.

#### Current position
- Users can now distinguish three states in-product: native image-capable chat model, configured adapter vision, and local fallback without semantic pixel understanding.
- Remaining recommended work: add the actual user-facing image attachment input path for normal chat if the product should support manual image upload, with `/api/start` payload schema and E2E coverage.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-23 - Vision Phase: normal chat image attachments

#### Completed
- Added user-facing image attachment input in the Web chat composer with preview, remove action, image-only filtering, and a 4MB client-side per-file limit.
- Extended `/api/start` to accept `images` alongside normal chat text and convert them into `ImageURLContent` parts for provider-native multimodal routing.
- Blocked image attachments on slash-command requests so command parsing remains unambiguous.
- Added a 6MB `/api/start` request body limit to protect the server from oversized data URL payloads.
- Preserved image parts in DB message serialization/deserialization.
- Returned image attachments from `/api/session` and rendered them in restored user messages.
- Added focused tests for planning image messages, rejecting slash-command images, Web session image serialization, oversized request bodies, and DB image part round-tripping.

#### Verification
- `go test -count=1 ./internal/app -run "PlanWebStart_.*Image|WebMessageInfosIncludesImage|HandleStartRejectsOversizedBody"`
- `go test -count=1 ./internal/db -run "ImageParts"`
- `cd frontend && npm run lint`
- `cd frontend && npm run build`
- `go test -count=1 ./internal/app ./internal/db ./internal/provider`
- `go test -short -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- Diff secret scan excluding `DEV_PROGRESS.md`; no real key values were matched.

#### Current position
- The manual image upload path is now product-visible and wired through frontend, `/api/start`, message persistence, session restore, and provider-native image routing.
- Remaining recommended work: run a browser-level smoke with a real image attachment against the Web UI, then test with a real multimodal model key when available to validate semantic image understanding.

#### Secret handling
- No real API key, token, password, bearer value, or private value was written.

### 2026-05-24 - Desktop automation Phase 1: read-only observation

#### Completed
- 新增 `internal/desktop` 桌面观察层，Windows 下支持窗口枚举、活动窗口读取、全屏截图和指定窗口截图。
- 新增 `desktop` 工具接入智能体工具链，支持 `list_windows`、`active_window`、`screenshot`、`screenshot_analyze`。
- 将桌面能力暴露到 `/api/status`，并在 Health 面板展示桌面平台、动作范围和策略状态。
- 为桌面策略、工具输出和状态接口增加了回归测试。
- 完成前端生产构建和 Go 关键包测试。

#### Verification
- `go test ./internal/desktop ./internal/tools ./internal/app`
- `cd frontend && npm run build`

#### Current position
- 桌面能力已完成第一阶段，只读观察链路已经闭环。
- 仍待推进：低风险输入动作、窗口授权确认、截图后校验、审计日志、危险动作治理。
- 推荐下一步：实现 Phase 2 的 `focus_window` / `click` / `type_text` / `hotkey` / `scroll` / `wait`，并保留窗口级权限控制。

#### Secret handling
- 本轮未写入任何真实 API Key、token、密码或私密值。

### 2026-05-24 - Desktop automation Phase 2: low-risk input actions

#### Completed
- 在 `internal/desktop` Windows 实现中新增了窗口聚焦、窗口内点击、文本输入、快捷键、滚动和等待动作。
- 为桌面输入动作增加了危险热键拦截，`Alt+F4`、`Win+L`、`Win+R`、`Ctrl+Alt+Delete`、`Ctrl+Shift+Esc` 默认拒绝。
- 将 `desktop` 工具权限策略改为“读动作允许、输入动作默认审批、危险快捷键直接拒绝”。
- 补齐桌面输入动作的单测，以及 `desktop` 状态语义的回归测试。

#### Verification
- `go test ./internal/desktop ./internal/tools`
- `go test ./internal/app`
- `go test ./...`
- `cd frontend && npm run build`

#### Current position
- 桌面能力已从“只读观察”推进到“观察 + 低风险输入动作”。
- 仍待推进：截图后结果校验、连续失败自动暂停、审计日志、窗口白名单/黑名单的更细策略、危险动作分级审批。
- 推荐下一步：实现 Phase 3 的观测-执行-验证闭环，加入动作后截图校验和失败回退。

#### Secret handling
- 本轮未写入任何真实 API Key、token、密码或私密值。

### 2026-05-24 - 桌面自动化 Bug 修复与验证

#### Completed
- 修复 Windows `type_text` 输入实现，改为正确发送 Unicode UTF-16 code units，解决文本输入不可用的问题。
- 为全屏截图增加敏感窗口策略检查，避免绕过单窗口保护直接截取含敏感窗口的桌面。
- 同步更新 desktop 工具说明、参数 schema、以及前端 Health 面板状态展示，使 Phase 2 桌面能力与实际实现一致。
- 补充桌面策略与工具元数据回归测试，覆盖敏感全屏截图拦截、Phase 2 参数存在性和桌面能力状态。

#### Verification
- `go test ./internal/desktop ./internal/tools`
- `cd frontend && npm run build`
- `go test ./...`

#### Current position
- 桌面自动化能力已完成 Phase 2 的代码、状态与前端展示对齐，后端和前端验证均已通过。
- 下一步建议继续做真实桌面烟测，重点验证 `focus_window`、`click`、`type_text`、`scroll`、`screenshot/fullscreen` 以及审批链路在真实 Windows 环境中的表现。

#### Secret handling
- 未写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 桌面自动化 Phase 3 最小观察闭环

#### Completed
- 为 `desktop` 输入动作增加动作后观察能力：`click`、`type_text`、`hotkey`、`scroll` 支持 `observe_after` 自动截图。
- 增加 `analyze_after`，动作后可直接复用 VisionService 对截图做语义分析，用于判断操作是否成功。
- 动作后截图通过标准 `Images` artifact 返回，JSON 内容只保留轻量图片元数据，避免把完整 base64 图片塞进文本输出。
- 补充 `observe_target`、`observe_handle`、`observe_prompt`、`observe_detail` 等参数 schema，支持目标窗口或全屏观察。
- 增加回归测试，覆盖动作后截图返回和动作后视觉分析返回。

#### Verification
- `go test ./internal/tools ./internal/schema`
- `cd frontend && npm run build`
- `go test ./internal/desktop ./internal/app`
- `go test ./...`
- `git diff --check`

#### Current position
- 桌面自动化已从 Phase 2 的低风险输入推进到 Phase 3 的最小“执行后观察/验证”闭环。
- 下一步建议继续补“连续失败自动暂停”和“审计事件记录”，让多步桌面操作具备更强的企业级治理边界。

#### Secret handling
- 未写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 桌面自动化治理闭环补强

#### Completed
- 给桌面工具结果补上审计记录：当 `desktop` 动作返回截图或视觉分析时，额外写入 `run.artifact` 兼容事件摘要，保留线程、工具名、工作区和简短 evidence 概要。
- 增加桌面工具连续失败熔断：同一会话里连续桌面失败达到阈值时，直接停止继续执行，避免反复误操作。
- 补充回归测试，覆盖桌面证据写入和桌面熔断触发。

#### Verification
- `go test ./internal/harness ./internal/tools`
- `go test ./...`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- 桌面自动化现在同时具备执行、动作后观察、审计记录和失败熔断四层闭环。
- 下一步建议继续做真实桌面烟测，重点验证事件日志能否在 UI 中准确回放，以及高频失败场景是否会按阈值停止。

#### Secret handling
- 未写入真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 桌面自动化复审修复

#### Completed
- 修正桌面审计事件状态：`recordDesktopToolEvidence` 现在会依据工具结果真实写入 `completed` / `failed`，不再把失败结果伪装成成功。
- 补充 `error_message` 到桌面审计事件，保证前端读取 `run.artifact` 时能看到失败原因摘要。
- 修正桌面熔断控制流：即使触发连续失败熔断，也会先完成事务回滚/提交收尾，再返回错误，避免事务状态悬挂。
- 新增回归测试，覆盖桌面熔断触发时的事务回滚清理。

#### Verification
- `go test ./internal/harness`
- `go test ./internal/app`
- `go test ./internal/tools`
- `go test ./...`
- `git diff --check`

#### Current position
- 桌面自动化链路的两处闭环问题已修复：审计状态与事务收尾都已对齐实际行为。
- 下一步建议进入烟测，重点验证桌面工具失败场景、审计事件展示和事务回滚路径是否符合预期。

#### Secret handling
- 本轮未新增任何真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 复盘与应用链路鲁棒性修复

#### Completed
- 修正运行复盘缓存隔离：Agent 线程展开状态和 artifact 缓存现在按会话隔离，切换会话时会清空旧状态，避免跨会话复用旧 artifact。
- 修正 `/api/review/diff` 的文件读取逻辑：原文件或 worktree 文件读取失败时直接返回错误，不再把缺失文件伪装成空内容。
- 修正 `/api/review/apply` 的执行闭环：`git add` 和 worktree 清理失败都会显式返回错误，不再吞错后返回成功。
- 新增后端回归测试，覆盖 review diff 缺文件和 review apply 失败路径。

#### Verification
- `go test ./internal/app`
- `go test ./...`
- `cd frontend && npm run build`
- `git diff --check`

#### Current position
- 复盘、应用和会话级展示的闭环问题已收紧，当前状态可以继续进入烟测。
- 下一步建议直接验证真实 review/apply 流程和多会话复盘展示。

#### Secret handling
- 本轮未新增任何真实 API key、token、password、bearer value 或 private value。

### 2026-05-24 - 前端排版降噪复审
#### Completed
- 将主会话区的快捷模板统一为中性色样式，去掉红绿紫橙等多彩强调，降低首屏视觉噪音。
- 收紧输入区、会话条和右侧面板的空间占用，让中间主工作区更突出。
- 将首次引导改为右下角停靠卡片，并保持非消息态可见但不再遮住主视线。
- 将左侧会话列表默认收短为最近 8 条，保留“查看更多会话”展开入口，减少默认密度。
- 将左侧功能分组改回更稳定的文字分组，并默认只展开工作区相关分组，避免图标悬浮感。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`
- `git diff --check`

#### Current position
- 当前前端布局已从“多色快捷入口 + 高密度侧栏”收敛到“中性色快捷入口 + 轻量侧栏”。
- 下一步建议继续打磨侧栏分组结构或空态引导的细节，但当前版本已经明显比前一版更克制。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或私有值。

### 2026-05-24 - 侧边栏自动收拢优化
#### Completed
- 左侧功能导航改为随当前侧栏功能自动只展开一组，减少多个分组同时展开带来的视觉压迫。
- 保留会话列表默认收短和“查看更多会话”入口，继续降低侧栏默认密度。
- 复审后确认构建通过，页面可正常打开，主工作区仍保持当前的中性色快捷入口方案。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 侧栏已从“多组并列”收敛到“当前组优先”的更轻量结构。
- 下一步建议继续微调侧栏间距和分组顺序，但当前已达成一版更克制的导航体验。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 首次引导轻提示化
#### Completed
- 将首次引导从整屏遮罩弹窗改为右下角轻提示卡，去掉全屏压暗效果，减轻首页阻断感。
- 保留引导内容与操作按钮，仍可完成新手提示但不会遮挡主工作区。
- 复审截图确认主会话区与侧栏都保持可见，整体页面观感更轻。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 当前首页布局已基本从“弹窗主导”转为“主界面主导”。
- 下一步建议继续调细侧栏层级或首次引导的文案密度，但当前体验已经更接近可直接使用状态。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 左侧栏两段式重构
#### Completed
- 将左侧栏重构为更清晰的两段式结构：最左侧为分组图标导航，右侧为当前分组内容面板。
- 会话、工作区、工具、记忆、更多功能被拆成稳定大类，减少原先同列堆叠带来的压迫感。
- 保留会话搜索、归档、删除、查看更多会话等原有功能，未减少可用性。
- 复审截图确认侧栏层级更清楚，主工作区仍保持干净。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 左侧栏已从“单列混合列表”升级为“图标分组 + 内容面板”的工具型结构。
- 下一步建议继续细调侧栏宽度和分组文案，但当前已经比此前更稳定、更像产品级工具栏。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 左侧栏再收紧
#### Completed
- 左侧栏继续收窄，并把非会话分组统一成单列按钮，去掉了二列网格带来的跳跃感。
- 修复了上轮重写后留下的编码/残留问题，重新恢复到可编译、可运行的稳定状态。
- 复审截图确认左侧导航仍保持图标分组 + 内容面板的结构，但视觉更安静。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 左侧栏已经从“混合列表”升级为“分组导航”，并继续压低了内容密度。
- 下一步如果继续优化，建议再看一次侧栏的点击层级和间距细节，但当前布局已明显更稳。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 工作台模式开关
#### Completed
- 新增本地保存的工作台总开关，并支持左侧资源区、右侧观察区分别隐藏或显示。
- 顶栏增加轻量控制按钮，用户可以随时切换完整工作台模式和轻量模式。
- 完成构建验证和浏览器交互验证，确认面板可以按预期收起与恢复。

#### Verification
- `cd frontend && npm run build`
- 浏览器交互验证：工作台开关、左侧面板、右侧面板切换

#### Current position
- 布局已经具备“默认简洁、需要时展开工作台”的基础能力。
- 下一步建议继续把右侧观察区拆成更少但更清楚的高价值入口。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 右侧观察区入口瘦身
#### Completed
- 将右侧观察区默认入口收敛为“活动、文件、命令、变更、验证”五个高价值入口。
- 左侧资源区点到更细功能时，右侧仍会临时显示当前功能入口，保留可达性。
- 重写 `RightContext` 为干净 UTF-8，顺手修复历史编码显示问题。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 工作台模式现在具备可隐藏/显示能力，右侧观察区也已从散 tab 收敛为少数核心入口。
- 下一步建议微调顶栏工作台按钮的分组视觉，让开关更容易理解。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-24 - 顶栏工作台控制组
#### Completed
- 将顶栏的工作台开关整理成一个带底色和边框的小控制组，强化“总开关 + 左 + 右”的结构感。
- 保留原有工作台、左侧、右侧的独立控制能力，只调整视觉层级与识别性。
- 构建与截图复审通过，确认控制组在主界面上能被更快识别。

#### Verification
- `cd frontend && npm run build`
- 浏览器截图复审：`http://127.0.0.1:9876/`

#### Current position
- 工作台的整体可视化控制已经从散点图标收束为更明确的控制组。
- 下一步可以继续关注右侧内容区里的更细业务视图，但当前的导航层已更清楚。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 聊天复盘入口最小化接入
#### Completed
- 为执行摘要、执行闭环、自动验证和失败重试事件增加轻量复盘入口，聊天消息下方可直接跳到活动、验证或变更观察区。
- 新增 `openWorkbenchPanel` 动作，用户点击复盘入口时会自动打开工作台和右侧观察区，并切到目标面板。
- 保持现有桌面布局与右侧面板结构不变，没有新增大面板，也没有继续移动端布局工作。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四的最小化复盘 UI 已落地：聊天主线保持简洁，必要时可以一键打开已有工作台视图查看活动、验证和变更。
- 下一步建议继续补齐复盘视图里的内容质量，例如活动流摘要、验证失败定位和变更说明的可读性。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 变更复盘视图可读性增强
#### Completed
- 升级 `ChangesTab` 为更完整的变更复盘视图，增加刷新按钮、加载失败提示、空态说明和当前选中文件状态。
- 增加 Git 变更总览，按文件总数、新增、修改、删除、增删行数和文档文件数汇总，帮助用户快速判断本轮改动规模。
- 增加保守风险提示：代码变更缺少文档记录、配置类文件变更、删除文件会在变更视图中提示复查。
- diff 读取改用统一 `api.get` 封装，避免绕过已有认证头和错误处理。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：仅命中文档中的“密钥边界”说明文字，未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段四结果审查最小 UI 继续推进：用户从聊天点击“查看变更”后，可以在既有右侧观察区看到更清楚的变更规模、风险提示和 diff 内容。
- 下一步建议继续增强验证结果视图，把失败命令、失败摘要和建议下一步做成同样克制的复盘信息。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 验证复盘视图可读性增强
#### Completed
- 重写发布检查面板为干净中文 UTF-8，修复历史编码残留导致的不可读文案。
- 增加验证结果总览，按待运行、通过、失败、跳过汇总当前检查状态。
- 增加失败项优先区，失败检查会在列表前突出显示，并带短摘要，便于用户先处理阻塞项。
- 增加保守下一步建议：未运行时提示先跑完整检查，失败时提示先处理失败项，通过后提示进入最终人工复核。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四结果审查最小 UI 继续推进：聊天里的“查看验证”现在能进入更可读的发布检查复盘视图。
- 下一步建议继续增强 `HealthTab` 顶层健康摘要，把 LSP、Git、Vision、Desktop 和发布检查状态整合成更清楚的一屏结论。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 顶层健康概览一屏化
#### Completed
- 重写 `HealthTab` 顶层摘要，加入健康评分、等级、关键风险信号和下一步建议，减少用户自己拼读多个分区的成本。
- 顶层概览现在汇总 LSP 错误/警告、Git 未暂存变更、会话轮次和发布检查结论，打开右侧验证页即可先看一眼整体状态。
- 保留 Vision、Desktop、发布检查和待处理问题分区，只调整顶部总览，不改既有功能结构。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四的复盘面板正在从“分区可用”变成“先看一屏结论、再下钻细节”的产品形态。
- 下一步建议继续确认聊天结果到右侧复盘的跳转体验是否足够顺滑，然后再决定是否要继续整理更底层的文案编码残留。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 验证复盘跳转刷新闭环
#### Completed
- 将 `HealthTab` 的状态加载封装为 `loadHealth`，初次进入、刷新按钮和外部刷新事件都走同一条数据加载路径。
- 修复健康概览刷新按钮只派发事件但没有监听者的问题，按钮现在会真实刷新 `/status`、`/usage` 和 `/release/checklist`。
- 聊天消息里的“查看验证”动作在打开右侧验证面板后会触发健康状态刷新，减少用户看到旧验证结果的概率。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四结果审查最小 UI 的跳转链路更完整：聊天结果可以打开既有复盘面板，并主动刷新验证状态。
- 下一步建议做一次真实 Web 烟测，验证“自动验证事件 -> 查看验证 -> 右侧健康概览刷新”的实际交互。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - 验证复盘真实烟测与字段对齐
#### Completed
- 使用前端本地 Playwright 依赖对运行中的 `http://127.0.0.1:9876/` 做真实页面烟测，确认页面可打开、右侧“验证”入口可切换、控制台无前端错误。
- 烟测验证“查看验证”动作会触发 `alaric-refresh-health`，右侧健康概览能显示系统健康、发布检查、LSP 诊断等内容。
- 修复健康概览 Git 字段前后端不对齐：前端兼容 `/api/status` 返回的 `dirty_files`、`staged_files`、`untracked_files`，不再显示 `undefined dirty`。
- 将聊天复盘按钮的刷新事件延后到下一轮事件循环派发，避免右侧验证面板尚未挂载时丢失刷新事件。

#### Verification
- `cd frontend && npm run build`
- `git diff --check`
- Playwright smoke：页面打开、点击验证入口、健康概览出现、刷新事件计数为 1、无 `undefined dirty`。
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四结果审查最小 UI 的验证跳转已经通过真实 Web 烟测，聊天动作、右侧验证面板和健康状态刷新形成闭环。
- 下一步建议继续做一次变更面板真实烟测，确认“查看变更”入口和 Git 变更总览在真实页面里的表现。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - Git 变更复盘真实烟测与 warning 污染修复
#### Completed
- 将 `ChangesTab` 的文件明细请求改为后端完整 `path=` diff 接口，确保未跟踪文件、暂存文件和未暂存文件都能在右侧变更视图中正常展开。
- 前端 diff 内容增加 JSON 响应解析兼容，保持对后端 `webGitDiffResponse` 的结构化展示能力。
- 后端 `listGitChangedFiles` 改为只读取 `git` 的标准输出，避免 `CombinedOutput()` 把 Git 的换行符 warning 当成文件名写进变更列表。
- 新增后端回归测试，验证 `/api/git/diff?source=all` 只返回真实变更文件，并包含未跟踪文件。

#### Verification
- `go test -run "TestHandleGitDiffEndpoint(ListsRealChangedFilesOnly|SupportsSourceSelection|$)" -count=1 ./internal/app`
- `cd frontend && npm run build`
- `git diff --check`
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四的“查看变更”链路已经从页面入口、变更列表到 diff 展开完成了真实烟测和后端修复。
- 下一步建议再做一次真实页面确认，重点看 `Git 变更` 的总览、风险提示和 diff 是否在运行中的 Web 页面呈现正常。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-24 - Git 变更复盘真实烟测收口
#### Completed
- 将 `ChangesTab` 的 diff 请求切到后端 `path=` 路径，统一走结构化 diff 响应，支持未跟踪文件、暂存文件和未暂存文件。
- 后端 `listGitChangedFiles` 改成只读 stdout，不再把 Git 的 warning 文本当作文件列表返回给前端。
- 新增回归测试，覆盖 `/api/git/diff?source=all` 只返回真实变更文件，并验证不会泄露 warning 文本。
- 用重启后的最新 Web 进程完成真实页面烟测，确认“变更”页展示的是实际文件列表，不再混入 warning 文本。

#### Verification
- `go test -run "TestHandleGitDiffEndpoint(ListsRealChangedFilesOnly|SupportsSourceSelection|$)" -count=1 ./internal/app`
- `cd frontend && npm run build`
- `git diff --check`
- Playwright smoke：`Git 变更` 面板展示实际文件数和真实文件列表，未看到 warning 污染。
- 差异敏感信息扫描：未发现新增 API key、token、密码或私密值。

#### Current position
- 阶段四的“查看变更”链路已经通过真实 Web 烟测，列表来源和 diff 来源都已对齐到真实文件。
- 下一步建议继续看一遍整个复盘页的视觉密度和文案，判断是否还需要做最后一次整理。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：执行型任务项目状态上下文注入
#### Completed
- 在 Web 普通执行型任务进入 Harness 前注入轻量项目状态上下文，包含工作目录、项目说明文件、Git 分支与变更摘要、最近测试和诊断摘要。
- 注入范围收窄到执行循环任务，普通问答、图片普通消息和 slash 命令保持原有消息语义，避免上下文噪声影响日常聊天和 `/goal` 恢复链路。
- 新增回归测试，验证执行型任务能拿到项目状态，且执行循环系统提示仍保持优先顺序。

#### Verification
- `go test -run "TestPlanWebStart" -count=1 ./internal/app`
- `go test -run "TestPlanWebStart_InjectsProjectStatusForExecutionLoopTasks|TestPlanWebStart_DoesNotInjectExecutionLoopForQuestions|TestPlanWebStart_GoalCommandContinuesToHarness|TestPlanWebStart_GoalResumeRestoresSessionMessages" -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描：仅命中新增提示里的普通单词 `secrets`，未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段五已经完成第一块 Codex-like 上下文记忆能力：执行型任务启动时会自动带上当前项目状态，帮助模型少猜测、多基于仓库现状行动。
- 下一步建议继续推进更持久的项目记忆：把用户偏好、最近验证结论和常用工作流沉淀为可读可控的项目记忆摘要，并在执行型任务中按需注入。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：项目记忆摘要与 chronicle 闭环
#### Completed
- 将 `memory` chronicle 接入 Web 执行型任务上下文，执行型任务现在会自动读取项目状态、历史测试/诊断和持久记忆摘要。
- 持久记忆采用现有 chronicle 表，不新增独立存储层；支持删除标记、重复 key 去重和最多 6 条轻量注入。
- 补上数据库迁移中的 `chronicle` 表与索引，修复新库里记忆写入不可用的闭环问题。
- 新增回归测试，覆盖 chronicle 读写、项目状态注入、项目记忆注入和脱敏行为。

#### Verification
- `go test -run "TestPlanWebStart_InjectsProjectMemoryForExecutionLoopTasks|TestPlanWebStart_InjectsProjectStatusForExecutionLoopTasks|TestPlanWebStart_DoesNotInjectExecutionLoopForQuestions" -count=1 ./internal/app`
- `go test -run "TestChroniclePersistsMemoryEntries" -count=1 ./internal/db`
- `go test -count=1 ./internal/db`
- `go test -count=1 ./internal/app`
- `git diff --check`
- 差异敏感信息扫描：仅命中测试假数据和断言中的 `token/secret` 文本，未发现真实 API key、密码或私密值。

#### Current position
- 阶段五已推进到“项目记忆可注入”的层面，执行型任务现在不只看实时上下文，也会复用项目内已记录的持久记忆。
- 下一步建议继续收敛记忆来源和表达方式，例如做一份更稳定的“项目偏好摘要”或把 chronicle 记忆分层成工作流/偏好/结论三类。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：项目记忆注入开关对齐
#### Completed
- 将 Web 执行型任务的项目记忆注入接入 `memory_enabled` 设置，默认关闭，用户开启后才会注入 `memory` chronicle 摘要。
- 保持项目状态、Git 摘要、测试/诊断摘要继续默认进入执行型任务上下文；只有持久记忆部分受开关控制。
- 新增回归测试，覆盖默认关闭不注入、开启后注入的行为，避免后续把记忆开关变成空配置。

#### Verification
- `go test -run "TestPlanWebStart_ProjectMemoryRequiresSetting|TestPlanWebStart_InjectsProjectMemoryForExecutionLoopTasks" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段五的项目记忆现在具备可控注入能力：默认稳健、显式开启后增强上下文。
- 下一步建议继续把 chronicle 记忆分层成偏好、工作流、验证结论，减少自由文本记忆带来的上下文噪声。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：项目记忆分层注入
#### Completed
- 将 Web 执行型任务里的项目记忆摘要从扁平 `Memory` 行改为分层结构，按偏好、工作流、验证结论和其他备注组织。
- 继续兼容现有 `key: value` chronicle 写法，不改数据库结构；通过 key 关键词自动归类，保留去重、删除标记、脱敏和最多 6 条限制。
- 新增回归测试，覆盖偏好、工作流、验证结论三类记忆的注入格式，以及默认关闭/开启后的行为。

#### Verification
- `go test -run "TestPlanWebStart_InjectsProjectMemoryForExecutionLoopTasks|TestPlanWebStart_ProjectMemoryRequiresSetting" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段五的项目记忆上下文已经从“可注入”推进到“可分层注入”，上下文噪声更低，模型更容易区分用户偏好、执行工作流和验证结论。
- 下一步建议继续做记忆写入端收敛：让 `update_memory` 或 chronicle 生成逻辑更明确地写入偏好/工作流/验证结论，减少依赖 key 关键词自动归类。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：项目记忆写入端分组收敛
#### Completed
- `update_memory` 和 `delete_memory` 现在支持可选 `group` 字段，会把记忆规范写成 `preference.*`、`workflow.*`、`validation.*` 或 `other.*` 前缀。
- 读取端继续兼容旧的 `key: value` 记忆，并能识别新的显式分组前缀；状态接口展示时会隐藏内部前缀，用户仍看到干净 key。
- 新增回归测试，覆盖显式分组写入、删除、状态展示隐藏前缀，以及执行型任务上下文按显式分组注入。

#### Verification
- `go test -run "TestPlanWebStart_ProjectMemoryUsesExplicitGroupPrefix|TestPlanWebStart_InjectsProjectMemoryForExecutionLoopTasks|TestHandleStatusMemoryWritesExplicitGroup" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段五的项目记忆已经完成读写两端的基础分层闭环：写入可显式分类，读取可分层注入，状态展示不暴露内部前缀。
- 下一步建议继续把 `/api/chronicle/generate` 的自动生成结果收敛到记忆分组，或者做一次真实 Web 状态接口烟测。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：chronicle 自动生成写入项目记忆
#### Completed
- 将 `/api/chronicle/generate` 从普通 chronicle 分类写入改为写入 `memory` 分类，并自动生成 `preference/workflow/validation/other` 分组前缀。
- 新增 `latestChronicleSourceMessage` 和 `inferGeneratedMemoryTarget`，从最近用户消息提取摘要并推断写入目标，返回响应中包含 written、group、key 和 summary。
- 新增回归测试，覆盖自动生成验证结论时写入 `validation.recent` 项目记忆。

#### Verification
- `go test -run "TestHandleChronicleGenerate" -count=1 ./internal/app`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值。

#### Current position
- 阶段五的项目记忆已具备三段闭环：手动写入可分组、自动生成可分组、执行型任务可按分组注入。
- 下一步建议做一次真实 Web API 烟测，验证 `/api/status` 写入记忆、`/api/chronicle/generate` 自动生成、`/api/start` 执行型任务注入三段链路在运行态联通。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 阶段五：项目记忆运行态 Web API 烟测
#### Completed
- 使用临时项目目录、临时 `.alaric.toml` 和本地 fake OpenAI-compatible provider 启动真实 Web 服务，未使用真实外部 API key。
- 烟测 `/api/status` 手动写入 `workflow.release` 记忆，并确认 `/api/status` 返回的 memories 对用户隐藏内部分组前缀。
- 烟测 `/api/chronicle/generate` 从最近用户消息生成 `validation.recent` 项目记忆。
- 烟测 `/api/start` 执行型任务，确认发给模型的 messages 中包含 `Project memory`、`workflows: release=run smoke checklist` 和 `validation conclusions: recent=验证结论：frontend build passed`。

#### Verification
- Web API smoke：临时 Web 端口 + 本地 fake provider，全链路通过。
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db`

#### Current position
- 阶段五的项目记忆已完成运行态闭环验证：手动写入、自动生成、状态展示和执行型任务注入均可联通。
- 下一步建议继续做最后的收口检查：检查阶段五相关文档/测试覆盖是否足够，或者推进下一类 Codex-like 能力。

#### Secret handling
- 本轮使用临时本地假 provider 和占位 key，仅在临时目录中存在；未写入仓库，未提交任何真实 API key、token、密码或 private value。

### 2026-05-25 - 上线前工程收口问题复核
#### Completed
- 复核用户指出的工程问题：当前工作树干净，2026-05-25 已有本地提交；`web.go` 仍偏大，根目录 ignored 产物和 tmp 文件确实较多。
- 确认 `claude/angry-dewdney-d82e1d` 已合入 `master`，但被 `.claude/worktrees/angry-dewdney-d82e1d` 工作树占用，不能直接删除分支。
- 新增 `docs/ENGINEERING_CLOSURE_PLAN.md`，把根目录清理、Claude 工作树收口、`web.go` 拆分和计划文档归档拆成可执行步骤。
- 更新 `docs/INDEX.md`，把工程收口计划加入 Active Plans。

#### Verification
- `git status --short`
- `git log --oneline --since="2026-05-25 00:00" --decorate -20`
- `git branch --merged master`
- `git worktree list --porcelain`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值。

#### Current position
- 这轮没有直接删除 ignored 产物或 Claude 工作树，避免误删本地运行/隔离环境；已先形成可执行清理方案。
- 下一步建议按计划先清理 ignored 根目录产物，再收口已合并 Claude 工作树，最后启动 `web.go` 拆分第一阶段。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 工程收口：根目录产物与 Claude 工作树清理
#### Completed
- 清理根目录 ignored 构建产物和临时文件：`alaric.exe`、`alaric-smoke.exe`、`z9.exe`、`z9.exe~`、`tmp_*.png`、`tmp_*.log`。
- 确认 `.claude/worktrees/angry-dewdney-d82e1d` 工作树干净后，移除该 worktree，并删除已合并的 `claude/angry-dewdney-d82e1d` 本地分支。
- 清理后 `git worktree list --porcelain` 仅剩主工作树，`git branch --list` 仅剩 `master`。

#### Verification
- `git status --short`
- `git status --short --ignored`
- `git worktree list --porcelain`
- `git branch --list`
- 根目录 `tmp_*`、`*.exe`、`*.log` 检查为空。

#### Current position
- 工程收口计划的前两项低风险清理已完成。
- 下一步建议开始 `web.go` 第一阶段拆分：优先拆路由/中间件，不碰前端资源大迁移。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 上线前安全与鲁棒性收口
#### Completed
- 移除静态资源响应里的 `Access-Control-Allow-Origin: *`，避免默认开放跨域读取。
- Web API 认证只保留 `Authorization: Bearer`；终端 WebSocket 改用 `Sec-WebSocket-Protocol` 传递本地 token，避免 token 进入 URL、日志、历史记录或 Referrer。
- 默认 CSP 改为不包含 `unsafe-inline`；仅在缺少打包前端、回落到 legacy fallback 页面时保留兼容 CSP。
- 收紧终端 WebSocket Origin 校验，拒绝 `localhost.evil.com` 这类前缀伪造来源。
- 修复 `/api/git/diff?file=` 旧兼容参数绕过工作区路径校验的问题，统一经过 `safeWorkspaceRelPath` 和 Web 预览屏蔽规则。
- 补齐 provider、vision、Ollama 和 Web abort 请求体读取的错误处理，不再吞掉 `io.ReadAll` 错误。
- sandbox 进程树清理去掉 `sh -c` 拼接，改为直接调用 `kill` 参数。
- 调整一个事件顺序敏感的重试测试断言，避免全包运行时因额外验证事件导致误报。
#### Verification
- `npm run build:embed`
- `go test -run "TestCheckAPITokenAllowsStaticAssetsButProtectsAPI|TestTerminalCheckOriginRejectsPrefixSpoofing|TestTerminalRequestAuthorizedUsesProtocolToken|TestSecurityHeadersUseStrictDefaultCSP|TestHandleIndexDoesNotSetWildcardCORS|TestHandleGitDiffEndpoint" -count=1 ./internal/app`
- `go test -count=1 ./internal/provider`
- `go test -count=1 ./internal/sandbox`
- `go test -count=1 ./internal/mcp`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、token、密码或私密值；仅命中测试辅助函数里的 `secret` 变量名。
#### Current position
- 用户指出的安全与代码质量问题 6-13 已完成一轮实修和复验；正式前端主路径已不再依赖 query token、CORS 通配或默认 inline CSP。
- 剩余可优化项：legacy fallback 页面仍为兼容旧内联实现保留宽松 CSP，后续若要彻底消除 `unsafe-inline`，需要把 fallback 页面也拆成外部脚本和样式。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 安全收口：移除 fallback inline CSP 例外
#### Completed
- 新增安全降级页 `secureChatPageFallback`，运行时前端资源缺失时不再输出 legacy 单文件页面。
- 新增同源 `/fallback.css` 降级样式资源，fallback HTML 不再包含 `<script>`、`<style>` 或内联 `style` 属性。
- fallback 分支显式设置严格 CSP：`script-src 'self'`、`style-src 'self'`，不再包含 `unsafe-inline`。
- 保留旧 `chatPage` 嵌入变量仅用于历史兼容测试，不再作为 HTTP fallback 输出。
- 更新 fallback 回归测试，覆盖严格 CSP、无 inline 内容和 CSS 资源可访问。
#### Verification
- `go test -run "TestHandleIndexFallsBackToSecureFallbackPage|TestHandleIndexDoesNotSetWildcardCORS|TestSecurityHeadersUseStrictDefaultCSP" -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
#### Current position
- 上一轮遗留的 legacy fallback 宽松 CSP 注意点已修复；运行时 Web 输出路径不再需要 `unsafe-inline` 例外。
- 剩余可优化项：后续可删除或归档 legacy `chat_page_fallback.html` 及其大量历史页面测试，但这属于体积/维护性优化，不再影响当前运行时安全闭环。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 安全收口：Agent API、迁移 SQL 与限流
#### Completed
- 修复数据库 schema migration 的危险 SQL 拼接模式：`ensureColumn` 对 table、column 和 column definition 增加白名单校验，并补充恶意输入拒绝测试。
- 收口 Agent API 错误响应：不再把内部 `err.Error()` 直接返回给前端，错误细节仅写入日志；缺参、运行时不可用和治理拒绝分别返回 400、503、409。
- 新增 `/api/` 基础 per-IP 限流中间件，超出窗口限制返回 429，降低暴力请求和误用风险。
- 将认证 token 的常规读取从 `localStorage` 切换到 `sessionStorage`，保留一次性 legacy 迁移并删除旧 localStorage token。
- 清理正式前端源码中的一处 `innerHTML` 错误提示写法，改为 `textContent`；legacy `chat_page_fallback.html` 仅保留历史兼容用途，运行时已不再作为 fallback 输出。
#### Verification
- `npm run build:embed`
- `go test -run "TestEnsureColumnRejectsUnsafeMigrationInput|TestHandleAgentAbortWritesGovernanceEvent|TestHandleAgentRunMissingTask|TestHandleAgentRunNoApp|TestHandleAgentRunGovernanceRejection|TestRateLimitRequestsRejectsExcessAPIRequests" -count=1 ./internal/db ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 用户指出的安全项 14-18 已完成一轮实修和全量复检；API 状态码、错误脱敏、限流、认证 token 存储和 SQL 迁移输入校验已进入可上线收口状态。
- 剩余未完成项：19 goroutine panic recovery、20 legacy fallback 页面 `innerHTML` 维护债、21 结构化日志与 requestId 追踪。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 鲁棒性收口：goroutine panic recovery
#### Completed
- 新增 `internal/safego` 通用 goroutine panic recovery 工具，统一记录 panic 和 stack，避免后台任务 panic 直接拖垮进程。
- 覆盖关键后台入口：automation cron/enqueue、Web start/retry/release/terminal/server shutdown、Agent spawn/collector、executor tool task、goal scheduler、hooks handler、LSP/MCP read loop、provider stream、harness usage 记录和 TUI 响应循环。
- 对需要回传错误的链路使用 `RecoverFunc`：provider stream 会发出 error event，executor tool task 会落库到 completed result，interactive run 会向结果 channel 返回错误，避免等待方卡死。
- 新增 `safego` 单元测试，覆盖 panic 转 error 和正常返回两种路径。
#### Verification
- `go test -count=1 ./internal/safego ./internal/automation ./internal/app ./internal/agent ./internal/executor ./internal/mcp ./internal/goal ./internal/hooks ./internal/harness ./internal/provider ./internal/lsp ./internal/tui`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 第 19 项 goroutine panic recovery 已完成一轮实修和全量验证。剩余安全/工程项主要是第 20 项 legacy fallback 页面 `innerHTML` 维护债，以及第 21 项结构化日志和 requestId 追踪。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 安全收口：移除 legacy chat fallback 页面
#### Completed
- 删除 `internal/app/chat_page_fallback.html`，不再保留带大量 `innerHTML` 的旧单文件页面作为仓库内产品资产。
- 移除 `web.go` 中旧页面的 `go:embed` 和 `chatPage` 变量，仅保留运行时实际使用的安全静态 fallback 页面和外部 CSS。
- 删除 `web_test.go` 中依赖旧 `chatPage` 字符串的历史 marker 测试，避免测试继续把 legacy 页面视为产品闭环的一部分。
- 更新 `handleIndex` 注释，明确当前路径为 React/dist 优先，缺失时回退到安全静态页面。
#### Verification
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- `rg -n "chatPage|chat_page_fallback|embeddedChatPageFallback|innerHTML|dangerouslySetInnerHTML" internal/app frontend/src -g "*.go" -g "*.html" -g "*.ts" -g "*.tsx"`：无命中。
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 第 20 项 legacy fallback 页面 `innerHTML` 维护债已完成收口；正式运行时和 app/frontend 源码不再包含旧页面风险面。
- 剩余未完成项：第 21 项结构化日志和 requestId 追踪。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 可观测性收口：结构化日志与 trace_id
#### Completed
- 新增 Web `trace_id` 中间件：读取/校验 `X-Trace-ID`，非法或缺失时生成 UUID，写入请求 context 和响应头。
- Web 请求日志改为 `slog` 结构化字段，记录 `trace_id`、method、path、status、bytes、duration_ms 和 remote，便于跨请求排查。
- 将 Web start、Agent、terminal、permission、App 插件加载、Agent worktree 清理、Harness 事件/消息持久化、plugin loader、safego panic recovery 等运行时日志切到 `slog`。
- 前端 API、SSE 和 settings 请求统一附带 `X-Trace-ID`，浏览器侧请求可和后端 `web.request` 日志关联。
- 新增 trace 中间件测试，覆盖 trace header 透传、context 注入和非法 header 重生。
#### Verification
- `npm run build:embed`
- `go test -count=1 ./internal/app ./internal/agent ./internal/harness ./internal/plugin ./internal/safego`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 第 21 项结构化日志和 requestId/traceId 追踪已完成一轮实修和全量验证。此前第 19、20 项也已提交，用户列出的 19-21 三项均已闭环。
- 后续可选优化：把非 Web 的业务日志进一步标准化为固定字段规范，或接入文件/JSON handler 配置；当前上线闭环已具备基础可观测性。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 可观测性增强：日志格式和级别可配置
#### Completed
- 新增 `internal/logging` 日志初始化包，统一安装进程级 `slog` handler。
- 支持 `ALARIC_LOG_FORMAT=json|text` 和 `ALARIC_LOG_LEVEL=debug|info|warn|error`，`--debug` 默认提升到 debug 级别。
- CLI 启动早期完成日志初始化，使 Web trace、后台 panic recovery、Agent/Harness 等结构化日志可以按部署环境输出 text 或 JSON。
- 新增日志配置单元测试，覆盖环境变量解析、debug 默认级别和 JSON handler 输出。
#### Verification
- `npm run build:embed`
- `go test -count=1 ./internal/logging ./cmd/alaric ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 第 21 项已从基础结构化日志进一步增强到运行时可配置输出，生产环境可直接启用 JSON 日志采集。
- 当前用户列出的 19-21 三项均已完成；后续可选优化是把日志输出到文件轮转或接入外部日志采集器。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 可观测性增强：结构化日志统一脱敏
#### Completed
- 在 `internal/logging` 的 `slog.HandlerOptions.ReplaceAttr` 中接入统一脱敏逻辑，日志写出前自动处理 string、error 和 Stringer 属性。
- 复用 `vault.ScrubSecrets`，避免 API key、Bearer token、password 等凭证形态进入 text/JSON 日志。
- 新增日志脱敏单元测试，覆盖消息文本和 error 字段中的敏感片段。
#### Verification
- `go test -count=1 ./internal/logging ./internal/vault ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 结构化日志现在具备三层闭环：trace_id 串联请求、格式/级别可配置、日志写出前统一脱敏。
- 后续可选优化：日志文件轮转或外部采集器接入。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 上线前安全与鲁棒性补漏：路径、Origin、并发和资源上限
#### Completed
- 修复 Review Apply 链路的文件路径边界：`body.files` 和 `artifact.diff_files` 在参与 `git diff` / `git add` 前统一经过工作区相对路径校验，并在 `git add` 前加入 `--` 参数边界，避免路径逃逸或参数歧义。
- 移除前端未使用且容易被误用为原始 HTML 渲染入口的 `rehype-raw` 依赖，并同步更新 `package-lock.json` 与嵌入式前端资源。
- 收紧 Terminal WebSocket `Origin` 校验：无 `Origin` 的请求不再默认放行，继续只允许本机 loopback 来源。
- 为 Workspace Save 增加服务端写入互斥锁，让 `base_hash` 校验与实际写入保持在同一临界区，避免并发保存造成 lost update。
- 扩展 Web 友好错误脱敏：对数据库/SQL 错误、本地路径和内部 IP 统一返回通用错误，避免内部细节暴露到前端。
- 复核 Orchestrator 并行 Agent 启动逻辑，当前 `go func(idx int)` 已有 `safego.RecoverFunc` 保护，无需重复修改。
- 为 Web API 限流器增加 bucket 硬上限，避免大量不同来源 key 导致内存无界增长。
- 为 `webGitSummaryFor` 增加整体 context 超时，串行 Git 状态汇总不再只依赖单命令超时。
#### Verification
- `go test -count=1 ./internal/app`
- `npm run build:embed`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 用户本轮列出的 8 个补漏项均已处理或复核闭环；其中 Orchestrator panic recovery 为已修状态，本轮补充了其余 7 项的代码与测试覆盖。
- 当前剩余建议：继续按上线前最终态做一次真实产品烟测，重点覆盖 Review Apply、Workspace 文件编辑、Terminal WebSocket、状态面板 Git 摘要和前端 Markdown 渲染路径。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 真实产品烟测：Web 主链路与 Terminal WebSocket 修复
#### Completed
- 使用临时端口启动真实 `go run ./cmd/alaric --web` 服务，验证 `/ping`、`/api/status`、`/api/sessions`、Workspace 文件读取/保存和 stale `base_hash` 409 冲突返回均正常。
- 烟测发现 Terminal WebSocket 合法握手返回 500，服务端日志为 `response does not implement http.Hijacker`。
- 修复 `webTraceResponseWriter`，透传 `http.Hijacker`、`http.Flusher` 和 `http.Pusher`，避免 trace/request logging 包装器破坏 WebSocket 与长连接能力。
- 增加单元测试覆盖 trace response writer 的可选接口透传。
- 重新用真实 Gorilla WebSocket 客户端验证：合法 Origin + token 返回 101，空 Origin 返回 403，错误 token 返回 401。
#### Verification
- 真实服务烟测：`/ping` ok，`/api/status` 返回 master 且 dirty files 为 0，Workspace save ok，stale save 返回 409。
- 真实 WebSocket 烟测：valid=101，no origin=403，bad token=401。
- `go test -count=1 ./internal/app`
- `npm run build:embed`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 本轮真实烟测覆盖 Web 启动、状态、会话列表、Workspace 编辑并发保护和 Terminal WebSocket 安全握手；发现的 WebSocket 阻断问题已修复并回归验证。
- 当前剩余限制：本机未安装 Playwright 运行库，因此未完成真实浏览器 DOM/控制台自动化检查；前端资源已通过 `npm run build:embed` 完成构建和嵌入验证。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - 第二轮安全补漏：错误脱敏、Auth Cookie、SSE 边界与误报收口
#### Completed
- 新增 Web JSON/错误响应 helper，统一记录 JSON 编码失败日志，并将本轮触达的 session、runtime、settings、release、goal handler 原始 `err.Error()` 响应收口到 `webFriendlyError`。
- 新增 `/api/auth/session`，在 Bearer 认证成功后下发 `HttpOnly`、`SameSite=Strict` 的 `alaric_auth` cookie；API 中间件和 Terminal WebSocket 均支持 cookie 认证。
- 前端 Terminal 不再把 token 放入 WebSocket sub-protocol，改为先同步 HttpOnly cookie，再使用普通 WebSocket 连接；后端保留旧 sub-protocol 兼容。
- 前端 `api.postForm` 增加 HTTP 状态码、非 JSON 响应和 `{ok:false}` 应用层错误处理，避免未处理 Promise 异常。
- 移除 `vault.HasSecrets` 中激进的长 base64-like 正则，降低正常 commit hash、随机 ID 或长文本被误判为密钥的概率，并补充误报测试。
- 清理 Workspace Save 中已过时的 `base_hash` Future 注释；当前 hash 校验已在写入锁临界区内执行。
- 为 `/api/stream` 和 `/api/poll` 增加 `request_id` 格式与长度校验，拒绝超长或非法 ID。
- GitHub webhook 生成的 `goalDesc` 对 repo、ref、action 和 event type 做 HTML 转义，降低后续展示链路误用导致的存储型 XSS 风险。
#### Verification
- `go test -count=1 ./internal/app ./internal/vault`
- `npm run build`
- `npm run build:embed`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 真实服务 smoke：`/api/auth/session` 返回 200 并设置 HttpOnly cookie；cookie WebSocket 返回 101；超长 SSE `request_id` 返回 400。
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 第二轮列出的 8 项中，除“完整 HttpOnly cookie 认证架构替换 sessionStorage”属于更大迁移外，本轮已完成兼容式安全收口；前端仍保留 header token 作为迁移兼容路径，但 Terminal 已不再通过 sub-protocol 传 token。
- 下一步建议：单独规划“Web Auth 最终态迁移”，把显式 token 输入、sessionStorage 兼容和 Bearer fallback 逐步退役。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
### 2026-05-25 - Web Auth 最终态迁移前置：Cookie-first 请求链路
#### Completed
- 新增前端 `fetchWithAuth` / `ensureAuthCookie` 认证 helper，普通 API、SSE 和 settings 请求默认使用同源 HttpOnly cookie。
- 保留旧 `alaric_token` 的兼容迁移路径：启动时用旧 token 换取 HttpOnly cookie；请求遇到 401 时才临时用 Bearer fallback 重试并刷新 cookie。
- `/api/auth/session` 响应增加 `cookie=true` 标记，前端确认 cookie 建立后自动清理旧 `sessionStorage` / `localStorage` token，缩短 XSS 可读窗口。
- App 启动时先同步 auth cookie，再加载服务端设置；Terminal 上一轮已改为普通 WebSocket，本轮继续保持不通过 sub-protocol 传 token。
- Settings、API form 和 SSE 调用不再直接拼 Authorization header，统一走 `fetchWithAuth`。
- 更新认证说明文案：认证成功后使用 HttpOnly cookie，Bearer 仅作为兼容兜底。
#### Verification
- `npm run build`
- `npm run build:embed`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 真实服务 smoke：`/api/auth/session` 返回 `{"cookie":true,"ok":true}` 并设置 HttpOnly cookie；cookie jar 访问 `/api/status` 返回 200；cookie WebSocket 返回 101。
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- Web Auth 已进入 cookie-first 迁移阶段：业务请求默认不再直接携带 Bearer header，旧 token 仅用于迁移/401 兼容 fallback。
- 剩余可选收口：增加显式退出/清除 auth cookie 端点，并在确认用户迁移完成后彻底移除旧 `alaric_token` 读取逻辑与 sub-protocol 兼容分支。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - Web Auth 收口：退出登录与 WebSocket token 兼容移除
#### Completed
- 后端新增 `/api/auth/logout`，允许无认证调用，用于清除过期或当前的 `alaric_auth` HttpOnly cookie。
- Terminal WebSocket 认证移除 sub-protocol token 兼容分支，现在只接受统一的 Bearer header 或 `alaric_auth` cookie 认证链路。
- 前端新增 `logoutAuthSession()`，退出时清理旧版 `alaric_token` 本地存储并请求后端清 cookie。
- 更新 Web Auth 与 Terminal 单元测试，覆盖 logout 放行、cookie 清除、Bearer/cookie 通过以及 sub-protocol token 被拒绝。
#### Verification
- `npm run build`
- `go test -count=1 ./internal/app`
- 真实 smoke：`/api/auth/logout` 未认证返回 200 并下发清除 cookie；cookie WebSocket 返回 101；sub-protocol token WebSocket 返回 401。
- `go test -count=1 ./...`
- `go vet ./...`
- `npm run build:embed`
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- Web Auth 已从 cookie-first 迁移推进到更严格收口：终端链路不再通过 WebSocket sub-protocol 传 token，并具备显式退出/清 cookie 端点。
- 剩余可选收口：在确认旧用户迁移完成后，彻底移除旧版 `alaric_token` 读取与 Bearer fallback；如果产品需要，可在 UI 上接入显式退出按钮。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - Web Auth 最终态收口：业务链路 Cookie-only
#### Completed
- 前端移除旧版 `alaric_token` 的 `sessionStorage` / `localStorage` 读取、自动迁移和业务请求 Bearer fallback。
- 新增轻量登录门禁，用户输入访问 Token 后仅通过 `/api/auth/session` 换取 HttpOnly cookie；后续 API、SSE、settings 和 Terminal 均走同源 cookie。
- 后端收紧认证边界：Bearer token 只允许用于 `/api/auth/session`，普通 API 和 Terminal WebSocket 不再接受 Bearer header。
- 设置面板接入“退出登录”，调用 `/api/auth/logout` 清除 cookie 并回到登录门禁。
- 更新 fallback 页面提示与认证测试，覆盖普通 API Bearer 被拒、auth session Bearer 放行、cookie API 放行、Terminal Bearer 被拒和 cookie 认证进入升级链路。
#### Verification
- `npm run build`
- `go test -count=1 ./internal/app -run "Test(CheckAPITokenAllowsStaticAssetsButProtectsAPI|HandleAuthSessionSetsHttpOnlyCookie|HandleAuthLogoutClearsCookie|TerminalRequestAuthorizedUsesCookieToken)$"`
- `go test -count=1 ./...`
- `go vet ./...`
- `npm run build:embed`
- 真实服务 smoke：未认证 `/api/status` 返回 401；`/api/auth/session` 返回 200 并设置 cookie；cookie 访问 `/api/status` 返回 200；Bearer 访问普通 API 返回 401；Bearer 访问 Terminal 返回 401；cookie 访问 Terminal 通过认证层并进入 WebSocket 升级器；`/api/auth/logout` 返回 200 并清 cookie。
- `git diff --check`
- 差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- Web Auth 迁移已完成最终态收口：业务链路为 cookie-only，Bearer 只作为一次性登录换 cookie 的输入，不再作为普通 API 或 WebSocket 兼容认证方式。
- 当前无此认证迁移计划内剩余项；后续可选优化是为登录门禁增加更完整的错误状态和审计日志，但不影响正常使用闭环。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 巨石文件拆分策划文档
#### Completed
- 新增 `docs/MODULE_DECOMPOSITION_PLAN.md`，记录后续模块化拆分目标、执行原则、阶段顺序、每阶段文件边界、验证命令、完成定义和回滚策略。
- 将拆分计划加入 `docs/INDEX.md` 的 Active Plans，后续可直接按阶段执行。
- 本轮仅保存策划文档，没有修改业务代码。
#### Verification
- `git diff --check`
- 文档差异敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分进入可执行计划阶段；推荐下一步从阶段一 `internal/app/web_test.go` 按功能域拆分开始。
- 当前计划 0/7 阶段已执行，7 个阶段待推进。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段一：Web 测试文件按功能域拆分
#### Completed
- 将原 `internal/app/web_test.go` 拆分为 12 个同 package 测试文件：`web_start_test.go`、`web_auth_security_test.go`、`web_workspace_test.go`、`web_runtime_test.go`、`web_status_test.go`、`web_permission_test.go`、`web_goal_test.go`、`web_session_test.go`、`web_agent_test.go`、`web_vision_test.go`、`web_misc_handlers_test.go` 和 `web_test_helpers.go`。
- 保留 `web_release_test.go` 现有拆分边界不变。
- 仅做测试文件移动和 import 整理；生产代码未改动。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段一完成，阶段二到阶段七待执行。
#### Verification
- `goimports` 整理新增测试文件。
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 1/7 阶段。
- 下一步推荐阶段二：拆分 `internal/db/db.go`，按 migration、session、message、goal、vault、usage、search、chronicle 等领域拆文件。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段二：DB 层按领域拆分
#### Completed
- 将原 `internal/db/db.go` 拆分为同 package 领域文件：`migrations.go`、`sessions.go`、`messages.go`、`goals.go`、`events.go`、`agent_threads.go`、`environment_profiles.go`、`vault.go`、`usage.go`、`search.go`、`write.go`、`chronicle.go` 和 `scan_helpers.go`。
- `internal/db/db.go` 现在只保留 `DB`、`Connect`、`Close` 和 `Conn` 等连接入口。
- 保持 SQL、migration 顺序、导出方法签名和 package 边界不变，仅做函数块移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段二完成，阶段三到阶段七待执行。
#### Verification
- `goimports` 整理 `internal/db/*.go`。
- `go test -count=1 ./internal/db`
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/db ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 2/7 阶段。
- 下一步推荐阶段三：拆分 `internal/app/app.go`，按 harness、tools、vision、hooks、skills、goals、services、recommendations、automation 和 CLI 接线拆文件。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段三：App 组装层按能力拆分
#### Completed
- 将原 `internal/app/app.go` 拆分为同 package 能力文件：`app_harness.go`、`app_tools.go`、`app_vision.go`、`app_hooks.go`、`app_skills.go`、`app_lsp.go`、`app_goals.go`、`app_services.go`、`app_recommendations.go`、`app_automation.go`、`app_cli.go` 和 `app_vault.go`。
- `internal/app/app.go` 现在聚焦 `App`、`DiagnosticProvider`、`New` 和 `Shutdown` 等核心装配入口。
- 保持 `App` struct 字段、command service 对外行为、prompt 内容和 package 边界不变，仅做顶层声明移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段三完成，阶段四到阶段七待执行。
#### Verification
- `goimports` 整理 `internal/app/app*.go`。
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 3/7 阶段。
- 下一步推荐阶段四：拆分 `internal/harness/harness.go`，按生命周期、stream、tool calls、memory、compact、recovery 和事件 helper 拆文件。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段四：Harness 执行核心按生命周期拆分
#### Completed
- 将原 `internal/harness/harness.go` 按职责拆分为同 package 文件：`run.go`、`turn.go`、`stream.go`、`tools.go`、`memory.go`、`messages.go`、`compact.go`、`recovery.go`、`event_types.go`、`desktop_evidence.go`、`task_tracker.go` 和 `tdd.go`。
- 复用已有 `events.go`、`transactions.go`、`tool_summary.go`、`tool_summary_body.go`、`context_layers.go`、`compaction_helpers.go` 和 `memory_context.go` 边界，没有覆盖已有 helper 文件。
- `internal/harness/harness.go` 现在聚焦核心状态类型、Provider 接口、Harness 构造、Option 和 provider routing。
- 保持执行顺序、事件 payload、compact/recovery 触发条件和 tool call 并发语义不变，仅做顶层声明移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段四完成，阶段五到阶段七待执行。
#### Verification
- `goimports` 整理 `internal/harness/*.go`。
- `go test -count=1 ./internal/harness`
- `go test -count=1 ./internal/harness ./internal/app ./internal/tools ./internal/provider`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 4/7 阶段。
- 下一步推荐阶段五：拆分 `internal/tui/tui.go`，按 model、update、events、keys、commands、view、sidebar、dialog、status 和 format 拆文件。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

### 2026-05-25 - 模块化拆分阶段五：TUI 主文件按交互职责拆分
#### Completed
- 删除原 `internal/tui/tui.go`，将其顶层声明拆分为同 package 文件：`model.go`、`update.go`、`events.go`、`keys.go`、`commands.go`、`view.go`、`sidebar.go`、`dialog.go`、`status.go` 和 `format.go`。
- 保留既有 `permission.go`、`permission_broker.go`、`renderer.go`、`theme.go`、`filetree.go`、`diff.go`、`agentstable.go`、`goalprogress.go` 和 `logs.go` 边界不变。
- 保持键位行为、slash command 解析语义、Bubble Tea model 接口和展示文案不变，仅做顶层声明移动和 import 整理。
- 更新 `docs/MODULE_DECOMPOSITION_PLAN.md`，标记阶段五完成，阶段六到阶段七待执行。
#### Verification
- `goimports` 整理 `internal/tui/*.go`。
- `go test -count=1 ./internal/tui`
- `go test -count=1 ./cmd/alaric ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- 新增行敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分计划已完成 5/7 阶段。
- 下一步推荐阶段六：拆分 `internal/goal/goal.go`、`internal/config/config.go` 和前端 `HealthTab`，先从 Go 后端较低风险文件开始。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
