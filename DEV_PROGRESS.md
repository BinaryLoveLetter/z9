# Alaric - 开发进度

## 当前状态

- 当前日期：2026-05-25。
- 当前阶段：模块化拆分与文档归档计划已完成 7/7 阶段。
- 最新完成：阶段七文档归档，DEV_PROGRESS.md 已收敛为日常入口，完整历史已归档到 docs/archive/progress-2026-05.md。
- 最新模块化提交：c790509 refactor: split health inspector panel。
- 下一步建议：做一次最终产品烟测，重点覆盖 Web 启动、登录、聊天、Workspace 编辑、Terminal WebSocket、release checklist、Health 面板和桌面/视觉状态链路。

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