# Alaric - 开发进度

## 当前状态

- 当前日期：2026-05-25。
- 当前阶段：Release Candidate 上线验收阶段。
- 最新完成：RC 运行时非真实 Provider 门禁通过，并修复 release checklist 在登录态下执行 `web-http-smoke` 仍访问 `/api/status` 401 的闭环问题。
- 最新模块化提交：c790509 refactor: split health inspector panel。
- 下一步建议：继续执行剩余 RC-P0 门禁，重点是真实 Provider 对话、Provider 缺失/错误、工具权限、自动任务成功/失败闭环和错误脱敏。

## 当前计划进度

- 阶段一：internal/app/web_test.go 拆分，已完成。
- 阶段二：internal/db/db.go 拆分，已完成。
- 阶段三：internal/app/app.go 拆分，已完成。
- 阶段四：internal/harness/harness.go 拆分，已完成。
- 阶段五：internal/tui/tui.go 拆分，已完成。
- 阶段六：internal/goal/goal.go、internal/config/config.go、前端 HealthTab 拆分，已完成。
- 阶段七：进度文档归档，已完成。

## 历史入口

- 完整 2026-05 开发进度归档：docs/archive/progress-2026-05.md。
- 完整历史开发日志：docs/development-log.md。
- 文档索引：docs/INDEX.md。

## 最近记录

### 2026-05-25 - RC P0 运行时门禁：Web、认证、Workspace、Terminal 与 release checklist
#### Completed
- 启动本地 Web 服务并使用本地 dummy 凭据执行 RC 运行时验收，未写入仓库。
- 验证 Web 启动、未认证 API 401、query token 不可绕过、登录 HttpOnly cookie、cookie 认证 `/api/status`、退出登录后恢复 401。
- 使用真实浏览器验证认证门禁、默认工作台、主输入区、右侧观察区标签、左侧功能轨和刷新后的登录态保持，登录后没有 console error 或 pageerror。
- 验证 `/api/session/new` 和 `/api/session` 会话持久化链路。
- 验证 Workspace 文件读取、保存、旧 `base_hash` 保存返回 409，以及路径穿越请求返回 400。
- 验证低风险命令执行接口可返回输出字段。
- 验证 Terminal WebSocket 合法 Origin + cookie 可连接，空 Origin 和错误 cookie 被拒绝。
- 验证 release checklist `web-http-smoke` 在登录态下可通过，并覆盖首页与静态资源 200。
- 修复 release checklist 内部 HTTP smoke 未透传登录 cookie 导致 `/api/status` 401 的问题；修复后不放宽外部 API 认证，只在内部 smoke 请求中复制当前请求的 `alaric_auth` cookie。
- 服务日志未发现 panic、fatal 或密钥泄露；本轮临时服务和临时目录已清理。

#### Verification
- HTTP/API smoke：`/ping` 200，首页 200，未认证 `/api/status` 401，query token 401，登录 200，cookie 认证 `/api/status` 200，退出登录后 401。
- Workspace smoke：读取 200，保存 200，旧 hash 保存 409，路径穿越 400。
- Browser smoke：默认工作台、主输入区、右侧 5 个标签、左侧功能轨、刷新后登录态通过。
- Session smoke：`/api/session/new` 200，`/api/session` 200，标题 round-trip 成功。
- Terminal WebSocket smoke：合法 cookie 握手成功，空 Origin 和错误 cookie 拒绝。
- Release checklist smoke：`web-http-smoke` 通过，`/ping`、`/api/status`、首页和前端静态资源均返回 200。
- `go test -count=1 ./internal/release -run "TestRunnerHTTPSmoke|TestRunnerVisionSmoke"`
- `go test -count=1 ./internal/app -run "TestNewTestHandlerLiveHTTPSmoke|TestHandleReleaseChecklistPostSelectedWebSmoke|TestHandleAuthSessionSetsHttpOnlyCookie|TestCheckAPITokenAllowsStaticAssetsButProtectsAPI"`
- `go test -count=1 ./internal/release ./internal/app`
- `git diff --check`
- staged diff 敏感信息扫描：未发现真实 API key、token、密码、cookie 或 Bearer value。

#### Current position
- RC-P0 已通过：01-15、19-21、23-24、27、29。
- 剩余 RC-P0：16-18、22、25-26、28、30。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码、cookie 或 private value。

### 2026-05-25 - RC P0 自动化门禁：构建、测试和前端 embed
#### Completed
- 执行 RC-P0-01 到 RC-P0-09 自动化门禁。
- Go short test、Go full test、`go vet ./...` 和 `go build ./...` 均通过。
- 使用系统临时目录构建最终 `alaric.exe`，产物存在且非空，未污染仓库根目录。
- `frontend/` 下 `npm ci`、`npm run lint` 和 `npm run build:embed` 均通过；`build:embed` 后工作树无资源差异。
- 更新 `docs/RELEASE_CANDIDATE_ACCEPTANCE_MATRIX.md`，标记 RC-P0-01 到 RC-P0-09 通过。
- 更新 `docs/REMAINING.md`，将前端 lint warning 从历史 61 个修正为当前 2 个。

#### Verification
- `git status --short`
- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `go build -o <系统临时目录>/alaric.exe ./cmd/alaric`
- `npm ci`
- `npm run lint`：0 errors，2 warnings。
- `npm run build:embed`
- `git diff --check`
- staged diff 敏感信息扫描：未发现真实 API key、token、密码、cookie 或 Bearer value。

#### Current position
- RC-P0-01 到 RC-P0-09 已完成，P0 自动化构建与测试门禁通过。
- 下一步继续 RC-P0-10 到 RC-P0-30：真实 Web 启动、认证、Provider、Workspace、Terminal、自动任务、release checklist、日志和敏感信息扫描。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码、cookie 或 private value。

### 2026-05-25 - RC 上线验收矩阵建立
#### Completed
- 新增 `docs/RELEASE_CANDIDATE_ACCEPTANCE_MATRIX.md`，作为 Release Candidate 阶段的主控验收表。
- 将验收项按 P0/P1/P2 分级：P0 作为发布阻断门禁，P1 作为上线前建议处理或明确延期项，P2 作为后续优化项。
- 覆盖构建、测试、前端 embed、Web 启动、认证、默认工作台、真实 Provider、Workspace、工具权限、Terminal WebSocket、自动任务闭环、release checklist、日志和敏感信息扫描。
- 将现有 `docs/REMAINING.md` 中的 Model Effort、编辑器冲突提示、Agent Review 大文件、lint warning、构建脚本和 i18n 等任务纳入 RC 风险分层。
- 更新 `docs/INDEX.md`，把 RC 验收矩阵接入当前计划入口。

#### Verification
- `git diff --check`
- staged diff 敏感信息扫描：未发现真实 API key、token、密码、cookie 或 Bearer value。

#### Current position
- 项目已从模块化拆分和烟测阶段进入 RC 上线验收阶段。
- 下一步是按 RC 矩阵执行 P0 门禁；P0 全部通过后再处理或延期 P1。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码、cookie 或 private value。

### 2026-05-25 - 最终产品烟测：Web 主链路、认证、Workspace 与 Terminal
#### Completed
- 启动本地 Web 服务并使用本地 dummy 凭据完成真实运行烟测；凭据仅通过环境变量和临时请求注入，未写入仓库。
- 验证 `/ping`、首页、未认证 `/api/status`、登录会话、cookie 认证后的 `/api/status`、`/api/sessions`、`/api/release/checklist` 和退出登录链路。
- 验证 release checklist 能返回 11 个检查项定义。
- 验证 Workspace 文件读取、带 `base_hash` 保存成功，以及旧 `base_hash` 二次保存返回 `409 Conflict`，确认并发覆盖保护生效。
- 使用真实浏览器完成登录后默认工作台烟测：认证门禁、会话侧栏、主输入区、右侧观察区标签和左侧功能轨均可见/可点击，登录后没有 console error 或 pageerror。
- 验证 Terminal WebSocket：合法 Origin + cookie 可握手成功；空 Origin 或错误 cookie 被拒绝。
- 查看服务日志，未发现 panic、fatal 或运行时崩溃；日志中的 terminal upgrade failed 为负向握手用例的预期拒绝。
- 清理本轮 `output/`、`test-results/` 和系统临时目录烟测产物，未留下工作区临时文件。

#### Verification
- `go test -count=1 ./internal/app -run "Test(CheckAPITokenAllowsStaticAssetsButProtectsAPI|HandleAuthSessionSetsHttpOnlyCookie|TerminalRequestAuthorizedUsesCookieToken)"`
- HTTP/API smoke：`/ping` 200，首页 200，未认证 `/api/status` 401，登录 200，cookie 认证 `/api/status` 200，`/api/sessions` 200，`/api/release/checklist` 200，退出登录 200。
- Workspace smoke：文件读取 200，保存 200，旧 hash 保存 409。
- Browser smoke：认证门禁、默认工作台、主输入区、右侧 5 个标签、左侧功能轨通过。
- Terminal WebSocket smoke：合法 cookie 握手成功，空 Origin 和错误 cookie 拒绝。

#### Current position
- 模块化拆分执行方案 7/7 阶段已完成，最终产品烟测主链路通过。
- 后续建议只做上线前人工验收、真实模型配置复测和必要的问题修复；当前没有新的计划内拆分任务。

#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。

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

### 2026-05-25 - 模块化拆分阶段七：进度文档归档
#### Completed
- 新增 docs/archive/progress-2026-05.md，完整保留归档前的 DEV_PROGRESS.md 历史内容。
- 将根目录 DEV_PROGRESS.md 收敛为当前状态、计划进度、历史入口和最近记录，降低日常检索成本。
- 更新 docs/INDEX.md，明确 active plan、historical plan 和 project log 入口。
- 更新 docs/MODULE_DECOMPOSITION_PLAN.md，标记阶段七完成。
#### Verification
- git diff --check
- Select-String 敏感信息扫描：未发现真实 API key、Bearer token、密码或私密值。
#### Current position
- 模块化拆分执行方案 7/7 阶段已完成。
- 后续建议进入最终产品烟测和上线前人工复核，不再继续做大规模拆分。
#### Secret handling
- 本轮未写入任何真实 API key、token、密码或 private value。
