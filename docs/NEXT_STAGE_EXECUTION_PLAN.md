# 下一阶段执行方案

## 目标

当前阶段一真实长任务、阶段二 GitHub / PR 基础闭环、阶段三桌面能力基础闭环和真实 Windows 只读 smoke 已经收口。下一阶段不再扩散新入口，重点把“已经能做”变成“用户能看清、能复验、能发布”的产品工程闭环。

本方案用于后续逐项执行，优先级从高到低：

1. 阶段四任务可视化增强。
2. 阶段六项目接入 smoke / 发布包验收。
3. 桌面能力发布前人工留档。

## 总体原则

- 少 UI，强编排：不新增大入口，优先复用聊天结果、Inspector、Run Details、Review、Changes 和 Release 面板。
- 证据优先：每个任务结束后能看到改动文件、验证命令、结果、失败重试、截图或发布证据。
- 可重复：验收动作要能通过命令、脚本或固定手册重复执行。
- 不写入真实凭据：文档、日志、提交记录只能记录环境变量名和安全元信息。
- 先复审再补缺口：已实现的能力不重复造，先确认真实状态，再补短板。

## 阶段四：任务可视化增强

### 目标

让用户不用翻多个面板，也能清楚看到一次任务“动了哪些文件、怎么动的、验证了什么、还有什么风险”。界面仍保持轻量，用户可以打开或隐藏详情。

### 当前基础

- 已有 `task.run`、`run.report`、`final_report` 和 session events。
- 已有前端轻量 Run Details。
- 已有 Changes、Review、Events、Release/Validation 相关面板。
- 历史记录显示“查看变更”“查看验证”等链路已经做过多轮，但需要复审当前工作树里的真实闭环。

### 执行切片

#### 4.1 复审当前任务证据链

状态：2026-05-26 已完成第一轮复审，并修复主会话未展示结构化最终报告的问题；随后已澄清 Changes 面板证据边界。

- 检查后端事件：`task.run`、`run.report`、`final_report`、tool events、validation events、permission events。
- 检查前端展示：Run Details、Events、Changes、Review、Validation 跳转。
- 输出缺口清单：哪些证据已有但没展示，哪些展示了但数据不稳定，哪些需要统一命名。

验收：

- 能用一条真实或模拟任务复盘出 run id、目标、状态、改动文件、验证命令、最终报告。
- 缺口以可执行列表写入 `DEV_PROGRESS.md` 或本方案的后续记录。

建议验证：

- `go test -count=1 ./internal/app -run "TestHandleSessionEvents|TestHandleStart|TestFinalReport|TestRun"`
- `npm run lint`
- `npm run build`

复审结果：

- 已确认后端会为 Web run 生成稳定 `run_id`，并通过 `task_run` 和 `final_report` 事件写入 session events；`/api/session/events` 可在刷新后恢复 `task.run` 和 `run.report`。
- 已确认 `final_report` 当前包含状态、摘要、验证结果、重试次数、剩余风险、下一步、意图/Goal、耗时和最多 12 个变更文件摘要。
- 已确认 Events 面板会基于 `task.run` / `run.report` 构建 Run Details，并展示状态、验证概览、文件、风险和下一步。
- 已确认聊天消息 action 能打开对应工作台面板，`openWorkbenchPanel` 会切到 Changes、Diagnostics、Events、Agents 等已有面板。
- 已修复主会话未处理 `final_report` 事件的问题：前端现在会把最终报告格式化为系统消息，并提供工作台跳转动作。
- 已将最终报告动作改为“查看任务证据 / 查看验证 / 查看当前变更”：任务级文件、验证结果和风险优先进入 Events / Run Details，当前工作树状态进入 Changes。

缺口处理状态：

- Run Details 验证区已在 4.3 补齐命令、摘要、计数和降级状态展示。
- Run Details 文件区已在 4.3 补齐文件类型、摘要和截断状态展示。
- `Changes` 面板现在已明确标注为当前 Git diff；完整 run-scoped diff 持久化仍是后续可选增强，不作为当前阶段阻塞项。
- session events 已持久化 run 状态和最终报告，但原始 tool / validation 时间线主要依赖实时 poll/SSE 和最终报告摘要，后续若要完整复盘需要扩展持久化范围或在 `run.report` 中带更完整摘要。

#### 4.2 统一最终报告数据契约

- 确认最终报告包含目标、状态、改动文件、验证命令、验证结果、失败重试、剩余风险、建议下一步。
- 如果同一字段在不同事件中命名不一致，优先在后端做兼容归一，不直接破坏旧事件。
- 前端只消费稳定字段，缺字段时显示明确降级。

验收：

- 成功任务、验证失败任务、用户中止任务都能生成结构一致的报告。
- 刷新页面后仍能从 session events 恢复同一份报告。

建议验证：

- `go test -count=1 ./internal/app -run "Test.*FinalReport|Test.*SessionEvents|Test.*Validation"`

#### 4.3 强化 Run Details 展示

状态：2026-05-26 已完成主要展示增强；Run Details 现在能展示验证命令/摘要、验证计数、文件类型/摘要和截断状态；Changes 当前 Git diff 边界已在 UI 中明确。

- 在现有 Run Details 中聚合：文件变更、验证结果、失败重试、工具摘要和风险提示。
- 默认折叠，不占主聊天空间。
- 从聊天最终结果提供“查看任务证据”“查看验证”“查看当前变更”轻量跳转。

验收：

- 用户可以从一次任务结果一跳看到文件变更和验证结果。
- 没有文件变更时不显示空洞的变更区。
- 错误、跳过、失败验证有可读说明。

建议验证：

- `npm run lint`
- `npm run build`
- Playwright smoke：启动任务、查看 Run Details、刷新页面、再次查看。

执行结果：

- `frontend/src/components/inspector/EventsTab.tsx` 已消费后端 `run.report.validation.counts`、`validation.message`、单项 `command` / `summary`、`changed_files.kind` / `summary` / `truncated`。
- 验证结果和变更文件仍默认折叠在 Events 面板内，不新增主导航或大面积标签。
- 长验证列表和长文件列表会显示剩余数量提示，避免侧栏被长任务输出撑开。
- 本轮没有改后端协议；刷新后仍依赖 session events 中的 `run.report` 恢复同一份报告。
- `Changes` 面板标题已调整为“当前 Git 变更”，并说明它展示当前工作树和暂存区，不等同于单次任务证据；`validation_summary` 和 `final_report` 的动作文案也同步改为“查看当前变更”。

剩余边界：

- `Changes` 面板仍展示当前 Git diff，不是严格 run-scoped diff；本周期已选择先通过 UI 标注澄清边界。后续如需要精确复盘每次任务的完整 diff，可再把 run-scoped diff 摘要写入 `run.report` 或独立 artifact。
- 完整 raw tool / validation timeline 尚未作为可回放 run-scoped artifact 持久化；当前优先依赖最终报告摘要和 session events。

#### 4.4 证据安全与脱敏

状态：2026-05-26 已完成运行时证据流脱敏第一轮；工具事件、权限审批事件、步骤标题、任务状态和 Goal 描述进入 Web 事件流前会统一脱敏；Changes 证据归属边界已澄清。

- 确认 Run Details、Events、Review、Release 面板不会展示真实 API key、Bearer value、cookie、完整私密路径。
- 对截图、桌面观察、Provider 错误、GitHub 输出保持脱敏和摘要化。
- 对大文件、二进制、疑似敏感文件继续只展示安全摘要。

验收：

- staged diff 和关键 UI 输出扫描不命中真实凭据模式。
- 错误信息保留可读原因，但不泄露请求头、密钥或内部堆栈。

建议验证：

- `git diff --check`
- staged diff 敏感信息扫描。
- `go test -count=1 ./internal/app ./internal/harness ./internal/tools`

执行结果：

- 新增统一 Web event 脱敏 helper，递归处理字符串、map、slice、`webPermissionDiff` 和 `webTestSummary`。
- `pollRequest.appendEvent` 增加出口兜底脱敏，事件进入内存队列和 session event recorder 前会再经过一次清洗。
- 工具事件进入 poll/SSE 前会脱敏工具输入、工具结果、target、diff 和测试摘要。
- 权限审批事件会脱敏 `reason`、`rule`、`input`、`preview` 和 `diff`；审批结果原因也会脱敏。
- `task_run` 消息、步骤标题和 Goal 描述进入事件流前会脱敏并截断。
- 已补回归测试覆盖假 `sk-...`、Bearer 和 token 样例不会出现在前端事件证据中。

剩余边界：

- Review、Release、Workspace 等面板已有各自的安全摘要和 `webSafeContent` 链路，但仍建议在进入阶段六前再做一次跨面板抽样 smoke。
- `Changes` 面板仍是当前 Git diff，不是 run-scoped diff；本周期已通过标题和说明明确它是工作树现状，任务证据入口以 Events / Run Details 为准。

## 阶段六：项目接入 smoke / 发布包验收

### 目标

降低换项目、换机器、打包发布时的失败成本，让项目接入和发布包验收都有固定、可重复的流程。

### 当前基础

- 已有 release checklist。
- 已有构建脚本，前端依赖使用 `npm ci`。
- 已有 Provider 状态、模型状态、Health、Workspace、Terminal、认证等 P0 验收记录。
- 缺少“项目接入 smoke”和“发布包验收”的统一脚本或清单。

### 执行切片

#### 6.1 项目接入 smoke 规格

状态：2026-05-26 已完成第一版，已接入 release checklist。

- 定义一个只读优先的项目接入检查：Git、工作树、配置、Provider、构建命令、测试命令、敏感文件保护、权限模式。
- 输出机器可读结果，便于前端或 CLI 展示。
- 不自动修改新项目文件，不自动写入凭据。

验收：

- 在当前仓库运行能给出通过、跳过、警告和失败项。
- 在非 Git 临时目录运行不会崩溃，能明确说明降级原因。

建议验证：

- `go test -count=1 ./internal/app ./internal/release`
- 临时目录 smoke。

执行结果：

- 新增 release checklist 必选 action：`project-onboarding-smoke`。
- 新增 `internal/release/onboarding.go`，保持 `runner.go` 只负责通用调度和 action 分发。
- 检查项覆盖工作目录可访问性、Git 是否可用、工作树变更数量、项目说明文件、`.alaric.toml` / `.z9.toml` / 示例配置、本地凭据忽略规则、本地凭据文件跟踪状态、Provider 环境变量名、常见构建/测试命令、权限模式和沙箱默认边界。
- 输出稳定的 `summary: pass=N warn=N skip=N fail=N` 和 `pass` / `warn` / `skip` / `fail` 行，便于 Web release 面板、CLI 或后续脚本解析。
- 不输出完整本地工作目录路径，只输出目录名；Provider 只输出环境变量名，不输出真实值。
- `.env`、`.alaric.toml`、`.z9.toml` 等本地凭据文件被 Git 跟踪会失败；`.alaric/` 运行目录里历史已跟踪的非密钥设置只作为 warning，避免误阻断当前仓库。

验证结果：

- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run "TestHandleReleaseChecklist|TestNewTestHandlerLiveHTTPSmoke|TestHandleStatus|TestAutoValidationIDs"`
- `go test -count=1 ./internal/release ./internal/app`
- `$env:ANTHROPIC_API_KEY=''; $env:DEEPSEEK_API_KEY=''; go test -count=1 ./...`

验证说明：

- 直接运行 `go test -count=1 ./...` 会因为当前机器存在无效真实 Provider 凭据而触发 `internal/agent` 真实 E2E 失败；清空 `ANTHROPIC_API_KEY` 和 `DEEPSEEK_API_KEY` 后，真实外部 E2E 按设计跳过，全量本地测试通过。

剩余边界：

- 6.1 当前只做只读推断和 release checklist 输出，不保存项目 profile。
- 6.2 需要把这些推断结果沉淀为可由用户确认的环境 profile，并避免臆造不存在的命令。

#### 6.2 环境 profile

状态：2026-05-26 已完成第一版端到端闭环；推断模型、只读 API、用户确认保存后端和前端确认入口均已接通。

- 记录每个项目的建议命令：依赖安装、启动、测试、构建、lint、发布检查。
- 支持默认推断，也允许用户确认后保存到项目忽略配置。
- 文档只记录变量名，不记录真实值。

验收：

- 缺失命令时有明确提示，不臆造命令。
- 已确认命令能被后续任务和 release checklist 复用。

建议验证：

- 配置加载测试。
- release checklist 测试。

执行结果：

- 新增 `internal/release/profile.go`，将命令推断沉淀为 `release.InferEnvironmentProfile`，输出项目类型、包管理器、命令分类、相对工作目录、来源和缺失类别。
- 命令分类覆盖 `install`、`start`、`test`、`build`、`lint`、`release`，支持 Go、Node/前端、Makefile、Python、Cargo 和仓库构建脚本的保守推断。
- `project-onboarding-smoke` 已改为复用同一套 profile 推断，避免 onboarding 和后续环境能力各自维护一套命令识别逻辑。
- 新增 `GET /api/environment/inferred` 只读接口，供后续 UI、自动任务或保存流程读取推断结果；本轮不会自动写入项目文件。
- NPM script 只读取 script 名称，不输出 script body；profile 输出不包含完整本地工作目录路径。
- 扩展 `types.EnvironmentProfile` 和 `environment_profiles` 表，新增用户确认后的建议命令列表 `commands`，避免把测试/构建/发布命令混进沙箱 allowlist。
- `POST /api/environment/inferred` 必须携带 `confirm: true` 才会保存推断 profile；未确认请求返回 `400`，不会写入数据库。
- 保存时会持久化命令类别、标签、命令、相对工作目录、来源和置信度，并生成沙箱所需的基础可执行命令 allowlist。
- 支持 `activate: true` 时保存后立即复用现有 `ApplyEnvironmentProfile` 激活链路；默认只保存，不自动启用。
- `EnvironmentTab` 已接入推断预览，展示项目类型、包管理器、建议命令和缺失类别，并提供显式“保存”按钮。
- 保存成功后前端会把新 profile 插入列表；启用已有 profile 后会同步本地 active 状态。

验证结果：

- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/app -run "TestHandleEnvInferred|TestHandleEnvProfilesNoDB|TestHandleReleaseChecklist|TestAutoValidationIDs"`
- `go test -count=1 ./internal/db`
- `go test -count=1 ./internal/release ./internal/app`
- `go test -count=1 ./internal/db ./internal/release ./internal/app`
- `$env:ANTHROPIC_API_KEY=''; $env:DEEPSEEK_API_KEY=''; go test -count=1 ./...`
- `npm run lint`
- `npm run build`
- `npm run build:embed`
- `git diff --check`

剩余边界：

- 当前 API 不自动执行命令，也不自动修改 `.alaric.toml`、`.z9.toml` 或 `.alaric/` 下的文件；保存目标是现有 DB profile。
- 前端当前只提供“保存”入口，不自动启用；如后续产品需要，可再补“保存并启用”但不作为 6.2 阻塞项。

#### 6.3 发布包验收

状态：2026-05-27 已完成第一版可重复闭环；release checklist 已接入发布包启动 smoke。

- Windows 可执行文件：构建、启动、`/ping`、`/api/status`。
- 前端 embed：确认静态资源来自最新 `frontend/dist`。
- 配置和日志目录：首次启动不崩溃，缺配置有可读提示。
- 升级路径：旧配置仍能加载，废弃字段不导致启动失败。

验收：

- 干净临时目录能启动发布包。
- 缺 Provider 凭据时明确提示，不崩溃、不泄密。
- release checklist 输出可作为发布记录。

建议验证：

- `cmd /c scripts\build.bat`
- `go test -count=1 ./internal/release ./internal/app`
- 本地 Web smoke：`/ping`、`/api/status`、登录、普通对话负向降级。

执行结果：

- 新增 release checklist 必选 action：`release-package-smoke`。
- `release-package-smoke` 会在系统临时目录构建最终 `alaric` / `alaric.exe`，再用隔离 HOME 和干净工作目录启动 Web 服务。
- 启动前先验证缺 Provider 配置时能返回可读配置提示，且不会泄露真实凭据；随后写入临时 dummy provider 配置，只验证启动和 Web 基础接口，不调用真实模型。
- 子进程环境会移除常见 Provider API Key 环境变量，避免本机真实凭据污染发布包验收。
- Web smoke 覆盖 `/ping`、登录 cookie、`/api/status`、首页 HTML 和抽样静态资源 200。
- `cmd /c scripts\build.bat` 已在 Windows 环境通过；脚本生成的根目录 `alaric.exe` 为忽略产物，验收后已清理。

验证结果：

- `go test -count=1 ./internal/release -run "TestDefaultDefinitionsIncludeReleasePackageSmoke|TestRunnerReleasePackageSmokeStartsCleanWeb|TestReleasePackage"`
- `go test -count=1 ./internal/release`
- `go test -count=1 ./internal/release ./internal/app`
- `cmd /c scripts\build.bat`

剩余边界：

- 本轮不做真实模型对话 smoke，避免发布包验收依赖外部账号、费用和网络质量；真实 Provider 验收仍按单独的人工/凭据验收流程执行。
- “旧配置兼容”当前由现有配置加载测试和临时 dummy provider 启动覆盖基础路径，后续若出现具体历史配置样本，可补 fixture 回归。

## 桌面能力发布前人工留档

状态：2026-05-27 已完成发布前文字留档；详见 `docs/DESKTOP_RELEASE_PREFLIGHT.md`。真实只读 smoke 和工具级审批/动作/敏感策略回归均已通过，真实桌面写入动作只保留为用户明确授权下的现场演示步骤。

### 目标

桌面能力基础闭环和真实 Windows 只读 smoke 已通过，剩余只做发布前人工留档，不再当作底层能力待办。

### 执行动作

1. 打开一个低风险测试窗口，例如记事本或专用测试输入框。
2. 验证未审批输入动作会进入审批链路，不直接执行。
3. 审批后执行低风险输入或点击，并通过动作后截图确认结果。
4. 打开或模拟命中敏感策略的窗口标题/进程名，验证策略拒绝。
5. 保存文字记录，不保存包含隐私的截图原图。

### 验收标准

- 未审批输入不会执行。
- 审批后低风险输入可以完成并有审计事件。
- 敏感窗口或进程会被拒绝。
- 失败时不会连续盲操作，断路器能停止桌面工具链路。

建议验证：

- `$env:ALARIC_DESKTOP_SMOKE='1'; go test -count=1 ./internal/desktop -run TestDesktopSmokeReadOnlyWindows -v`
- `go test -count=1 ./internal/desktop ./internal/tools ./internal/app ./internal/harness`
- `go test -count=1 ./internal/goal`

本轮结果：

- `internal/desktop`、`internal/tools`、`internal/app`、`internal/harness` 均通过。
- 真实 Windows 只读 smoke 通过；截图只在测试内存中验证，未保存截图文件。
- 验证中发现并修复 Goal 调度器重复入队窗口，补充 `TestScheduler_ConsumeAvailableDoesNotRequeueRunningGoal` 回归。

## 推荐推进顺序

1. 阶段四任务可视化增强本周期已收口，完整 run-scoped diff 持久化保留为后续可选增强。
2. 进入阶段六 6.1：项目接入 smoke 规格。
3. 再做 6.2 环境 profile 和 6.3 发布包验收。
4. 桌面能力发布前人工留档已完成。
5. 下一步处理 i18n 逐组件替换和快捷键自定义面板。

## 当前未计划立即做的事

- 不新增复杂桌面控制台。
- 不新增大量主导航标签。
- 不做云端托管任务平台。
- 不做账号体系或团队后台。
- 不自动执行真实远端写操作。
- 不把真实 API key、token、cookie、Bearer value 写入任何仓库文档或日志。
