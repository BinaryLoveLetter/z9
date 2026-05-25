# 模块化拆分执行方案

## 目标

当前项目已经完成多轮功能闭环和安全收口，但仍存在若干高行数、高职责密度文件。后续继续扩展时，如果不拆分，会提高定位、审查、测试和回滚成本。

本方案目标是用低风险方式降低维护成本：

- 先拆文件边界，不拆 package。
- 先移动代码，不改行为。
- 每个阶段单独验证、单独提交。
- 保持现有公开函数、结构体、接口和 SQL 行为不变。
- 拆分后再考虑是否需要抽象，不在第一轮引入新架构。

## 当前主要膨胀点

| 优先级 | 文件 | 当前规模 | 主要问题 |
| --- | --- | ---: | --- |
| P0 | `internal/app/web_test.go` | 约 4878 行 | 测试覆盖面广但全部集中，定位和审查成本高 |
| P0 | `internal/db/db.go` | 约 1699 行 | migration、session、message、goal、vault、usage、search 等职责混杂 |
| P1 | `internal/app/app.go` | 约 1695 行 | App 组装层承载 tools、vision、hooks、skills、goals、automation、CLI 等接线 |
| P1 | `internal/harness/harness.go` | 约 1592 行 | 执行循环、stream、tool calls、memory、compact、recovery 混在一起 |
| P2 | `internal/tui/tui.go` | 约 1564 行 | TUI state、key handling、command、view、dialog、sidebar 混在一起 |
| P2 | `internal/goal/goal.go` | 约 938 行 | goal state、steps、evaluation、scheduler 继续增长会变重 |
| P2 | `internal/config/config.go` | 约 804 行 | schema、加载、合并、校验集中 |
| P3 | `frontend/src/components/inspector/HealthTab.tsx` | 约 495 行 | 前端单组件偏大，但暂未构成主风险 |
| P3 | `DEV_PROGRESS.md` / `docs/development-log.md` | 约 2753 / 3214 行 | 文档检索和维护成本上升 |

## 执行原则

1. 每阶段只处理一个大文件或一个主题，不混入功能变更。
2. 优先同目录、同 package 拆分，避免 import 循环和外部 API 变化。
3. 对 Go 文件先按现有函数块移动；除必要的私有 helper 顺序调整外，不改逻辑。
4. 对测试文件优先按业务域拆分；共享 helper 放入 `*_test_helpers.go`。
5. 每阶段完成后运行对应最小测试，再运行必要的全量测试。
6. 每阶段提交前运行 `git diff --check` 和敏感信息扫描。
7. 如果拆分中发现行为问题，先停止拆分并修复验证，不继续扩大改动。

## 阶段一：拆分 `internal/app/web_test.go`

状态：已完成。

### 目标

把最大测试文件拆成按 Web 功能域组织的多个测试文件，降低后续修改 Web API、认证、工作区、Goal、Agent、Runtime 时的定位成本。

### 建议文件

- `internal/app/web_auth_test.go`
- `internal/app/web_workspace_test.go`
- `internal/app/web_goal_test.go`
- `internal/app/web_agent_test.go`
- `internal/app/web_runtime_test.go`
- `internal/app/web_permission_test.go`
- `internal/app/web_git_test.go`
- `internal/app/web_vision_test.go`
- `internal/app/web_release_test.go`
- `internal/app/web_test_helpers.go`

### 约束

- 不改测试断言语义。
- 不删除测试。
- 只移动 helper，不改 helper 行为。
- 第一阶段不拆生产代码。

### 验证

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

## 阶段二：拆分 `internal/db/db.go`

状态：已完成。

### 目标

把数据库层按表/领域拆分，降低 DB 变更时误伤其他领域的概率。

### 建议文件

- `internal/db/db.go`：`DB`、`Connect`、`Close`、`Conn`、基础入口。
- `internal/db/migrations.go`：`migrate`、`ensureColumn`、SQL identifier 校验、FTS migration。
- `internal/db/sessions.go`：session CRUD、session permission。
- `internal/db/messages.go`：message CRUD、message parts 编解码。
- `internal/db/goals.go`：goal 持久化、goal scan、steps/rubric/evaluation 编解码。
- `internal/db/events.go`：session event 写入和读取。
- `internal/db/agent_threads.go`：agent thread CRUD。
- `internal/db/environment_profiles.go`：environment profile CRUD。
- `internal/db/vault.go`：vault entry CRUD 和 scan。
- `internal/db/usage.go`：usage/cost 统计。
- `internal/db/search.go`：FTS/search、search result helper。
- `internal/db/chronicle.go`：chronicle 写入和读取。
- `internal/db/scan_helpers.go`：通用 scanner、nullable、uuid、hash 等 helper。

### 约束

- SQL 文本不做语义调整。
- 所有导出方法签名保持不变。
- migration 顺序保持不变。
- 不把 DB 子域拆成新 package。

### 验证

```powershell
go test -count=1 ./internal/db
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

## 阶段三：拆分 `internal/app/app.go`

状态：已完成。

### 目标

让 App 组装层按能力分文件，避免新增能力时继续堆到 `app.go`。

### 建议文件

- `internal/app/app.go`：`App`、核心初始化入口、`Shutdown`。
- `internal/app/app_harness.go`：`NewHarness` 和 harness 组装。
- `internal/app/app_tools.go`：tool 列表、tool runtime、tool 注入。
- `internal/app/app_vision.go`：vision service 选择和注入。
- `internal/app/app_hooks.go`：hook config 加载和转换。
- `internal/app/app_skills.go`：skill roots、skill prompt。
- `internal/app/app_lsp.go`：LSP 配置转换和诊断 prompt。
- `internal/app/app_goals.go`：goal restore、goal info、goal metadata 绑定和完成。
- `internal/app/app_services.go`：command service context 组装。
- `internal/app/app_recommendations.go`：session recommendation、TF-IDF helper。
- `internal/app/app_automation.go`：automation goal enqueue/run。
- `internal/app/app_cli.go`：non-interactive / interactive run 和 CLI command context。
- `internal/app/app_vault.go`：Provider 凭证元数据同步到 Vault。

### 约束

- 不改 `App` struct 字段。
- 不改 command service 对外行为。
- 不改 prompt 内容，除非移动时必须修复明显错别字。
- 不拆 package。

### 验证

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

## 阶段四：拆分 `internal/harness/harness.go`

状态：已完成。

### 目标

把执行核心按生命周期拆开，降低修改 tool call、stream、compact、recovery 时的风险。

### 建议文件

- `internal/harness/harness.go`：核心类型、构造、Option 和 provider routing。
- `internal/harness/run.go`：`Run` 主循环。
- `internal/harness/turn.go`：单轮执行逻辑。
- `internal/harness/stream.go`：provider stream 处理。
- `internal/harness/tools.go`：tool calls、tool defs、tool summary。
- `internal/harness/memory.go`：memory/AGENTS/skills 提取和加载。
- `internal/harness/messages.go`：message copy、append、identity 和 persistence。
- `internal/harness/compact.go`：compact 和 summary。
- `internal/harness/recovery.go`：错误恢复、output token escalation。
- `internal/harness/event_types.go`：event 类型、payload 和常量。
- `internal/harness/events.go`：event 发送和 session event 记录 helper。
- `internal/harness/desktop_evidence.go`：desktop tool evidence。
- `internal/harness/task_tracker.go`：内部 task tracker。
- `internal/harness/tdd.go`：TDD 自动修复循环状态。

### 约束

- 不改执行顺序。
- 不改事件 payload。
- 不改 compact 和 recovery 的触发条件。
- 不改 tool call 并发语义。

### 验证

```powershell
go test -count=1 ./internal/harness
go test -count=1 ./internal/app ./internal/tools ./internal/provider
go test -count=1 ./...
go vet ./...
git diff --check
```

## 阶段五：拆分 `internal/tui/tui.go`

状态：已完成。

### 目标

把 TUI 输入、事件、渲染和 dialog 分离，降低 CLI/TUI 后续扩展成本。

### 建议文件

- `internal/tui/model.go`
- `internal/tui/update.go`
- `internal/tui/events.go`
- `internal/tui/keys.go`
- `internal/tui/commands.go`
- `internal/tui/view.go`
- `internal/tui/sidebar.go`
- `internal/tui/dialog.go`
- `internal/tui/status.go`
- `internal/tui/format.go`

实际执行时删除原 `internal/tui/tui.go`，由上述同 package 文件承接原有顶层声明；既有 `permission.go`、`permission_broker.go`、`renderer.go`、`theme.go`、`filetree.go`、`diff.go`、`agentstable.go`、`goalprogress.go` 和 `logs.go` 边界保持不变。

### 约束

- 不改键位行为。
- 不改 slash command 解析语义。
- 不改 Bubble Tea model 接口。
- 不改展示文案，除非修复明显乱码或错别字需要单独说明。

### 验证

```powershell
go test -count=1 ./internal/tui
go test -count=1 ./cmd/alaric ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

## 阶段六：中低优先级拆分

状态：已完成。

### `internal/goal/goal.go`

建议拆成：

- `goal.go`
- `accounting.go`
- `steps.go`
- `evaluation.go`
- `events.go`
- `manager.go`
- `orchestrator.go`
- `scheduler.go`
- `snapshot.go`
- `status.go`
- `task.go`

实际执行时保留已有 `evaluator.go` 和 `goal_test.go` 边界不变，仅移动 `goal.go` 内原有顶层声明，不改目标状态、步骤、评估、调度、事件和预算行为。

### `internal/config/config.go`

建议拆成：

- `config.go`
- `project.go`
- `provider.go`
- `hooks.go`
- `validation.go`
- `defaults.go`

实际执行时 `config.go` 保留核心 `Config` schema、`Load` 和全局配置入口；新增 `defaults.go`、`provider.go`、`project.go`、`hooks.go` 和 `validation.go` 承接默认值、Provider 自动发现、项目配置、Hook 配置与规范化逻辑。既有 `routing.go` 和测试文件边界保持不变。

### `frontend/src/components/inspector/HealthTab.tsx`

建议拆成：

- `HealthTab.tsx`
- `healthTypes.ts`
- `useHealthStatus.ts`
- `HealthOverview.tsx`
- `CredentialSummary.tsx`
- `RuntimeHistory.tsx`
- `VisionStatus.tsx`
- `DesktopStatus.tsx`

实际执行时按当前真实职责拆为 `HealthTab.tsx`、`healthTypes.ts`、`useHealthStatus.ts`、`HealthOverview.tsx`、`VisionStatus.tsx`、`DesktopStatus.tsx`、`healthCommon.tsx` 和 `healthUtils.ts`。当前组件没有独立 CredentialSummary/RuntimeHistory 领域状态，因此没有额外造空模块；费用、Git、LSP、会话统计仍由主编排层组合现有小组件展示。

## 阶段七：文档归档

状态：已完成。

### 目标

降低进度文档和历史文档的检索成本。

### 建议动作

- `DEV_PROGRESS.md` 保留当前状态、最近若干轮记录和下一步任务。
- 旧记录移动到 `docs/archive/progress-2026-05.md`。
- `docs/development-log.md` 继续作为完整历史日志，但不作为日常入口。
- `docs/INDEX.md` 明确哪些是 active plan，哪些是 historical plan。

实际执行时新增 `docs/archive/progress-2026-05.md` 保存归档前完整 `DEV_PROGRESS.md` 历史内容；根目录 `DEV_PROGRESS.md` 收敛为当前状态、阶段进度、历史入口和最近记录；`docs/INDEX.md` 更新为中文文档入口，并区分当前计划、已完成计划、技术资料和项目日志。

### 约束

- 不删除历史信息。
- 不把真实 API key、token、密码或私密值写入归档。
- 文档内容除专业术语外使用中文。

## 推荐执行顺序

1. 阶段一：拆 `web_test.go`。已完成。
2. 阶段二：拆 `db.go`。已完成。
3. 阶段三：拆 `app.go`。已完成。
4. 阶段四：拆 `harness.go`。已完成。
5. 阶段五：拆 `tui.go`。已完成。
6. 阶段六：拆 goal/config/前端 HealthTab。已完成。
7. 阶段七：归档文档。已完成。

## 每阶段完成定义

每个阶段必须同时满足：

- 文件已按计划拆分。
- 没有功能性改动，或功能性改动已单独说明。
- 相关最小测试通过。
- 必要全量测试通过。
- `go vet ./...` 通过。
- `git diff --check` 通过。
- diff 和 staged diff 敏感信息扫描通过。
- `DEV_PROGRESS.md` 已更新。
- 已本地提交。

## 风险和回滚策略

- 风险主要来自移动函数时遗漏 helper、测试顺序依赖、未暴露的包内初始化顺序假设。
- 每阶段只做一个主题，提交粒度保持小，失败时可直接回滚单个提交。
- 若某阶段拆分触发非预期行为，先恢复到最近通过状态，再缩小拆分范围。
- 如果拆分后出现 import cycle，优先保持同 package 拆分，不引入新 package 解决。
