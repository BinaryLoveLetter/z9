# Release Candidate 上线验收矩阵

## 目标

本文档作为 Alaric 进入 Release Candidate 阶段后的主控验收表。它不替代 `USER_TEST_GUIDE.md` 的完整使用说明，而是把上线前必须闭环的产品、工程、鲁棒性和安全检查收敛成可逐项执行的门禁矩阵。

当前阶段的最小复跑入口见 [`RELEASE_PREFLIGHT_CURRENT.md`](RELEASE_PREFLIGHT_CURRENT.md)。需要完整历史门禁和验收记录时再阅读本文档。

## 当前基线

- 模块化拆分计划：7/7 阶段已完成。
- 真实运行 smoke：Web 主链路、认证、Workspace 保存冲突保护、release checklist、Terminal WebSocket 和默认工作台渲染已通过一轮本地验证。
- 当前策略：冻结大功能和大拆分，只处理影响正常使用、安全、数据一致性、发布可复现性的事项。
- RC 自动化门禁进度：2026-05-25 已通过 RC-P0-01 到 RC-P0-09。
- RC 运行时门禁进度：2026-05-25 已通过 RC-P0-10 到 RC-P0-30。
- RC P0 总进度：2026-05-25 已完成 30/30 项，当前没有 P0 发布阻断项。
- RC-P1-07 桌面能力：基础闭环、真实 Windows 只读 smoke 和发布前文字留档均已完成；真实低风险输入保留为用户明确授权下的现场演示步骤。
- 凭据规则：真实 API key、token、密码、cookie、Bearer value 不写入仓库、截图、日志或提交记录。

## 状态标记

- `待执行`：尚未在本轮 RC 验收中执行。
- `通过`：本轮已验证通过，并有命令、日志或人工记录作为证据。
- `失败`：本轮验证失败，必须记录原因和修复入口。
- `条件通过`：能力依赖外部环境或可选配置，缺失时必须有明确降级提示。
- `延期`：不阻断本次发布，但必须记录风险和后续任务。

## 门禁规则

- P0：发布阻断。任何 P0 失败都不能进入上线交付。
- P1：上线前建议处理。若延期，必须明确用户影响和规避方式。
- P2：后续优化。不能用 P2 任务阻塞发布，但应进入后续 backlog。

## 验收环境要求

- Windows 本机环境。
- 本仓库工作树干净，`git status --short` 为空。
- Provider 凭据只通过本机环境变量或本机忽略配置注入。
- Web 默认监听本机地址，例如 `127.0.0.1:9876`。
- 执行 release checklist 或构建脚本前确认没有真实凭据写入仓库文件。

## P0 上线门禁矩阵

| ID | 领域 | 验收动作 | 通过标准 | 证据 | 状态 |
|---|---|---|---|---|---|
| RC-P0-01 | 工作树 | 执行 `git status --short` | 没有未提交源码、文档、构建产物或临时文件 | 命令输出 | 通过 |
| RC-P0-02 | Go 测试 | 执行 `go test -short -count=1 ./...` | 全部通过，无 panic、data race 提示或包级失败 | 命令输出 | 通过 |
| RC-P0-03 | Go 全量测试 | 执行 `go test -count=1 ./...` | 全部通过 | 命令输出 | 通过 |
| RC-P0-04 | Go 静态检查 | 执行 `go vet ./...` | 无错误输出 | 命令输出 | 通过 |
| RC-P0-05 | Go 构建 | 执行 `go build ./...` | 所有包可编译 | 命令输出 | 通过 |
| RC-P0-06 | 最终二进制 | 执行 `go build -o alaric.exe ./cmd/alaric` 或发布构建脚本 | 产物存在、非空、可启动 | 命令输出与启动结果 | 通过 |
| RC-P0-07 | 前端依赖 | 在 `frontend/` 执行 `npm ci` | 依赖可复现安装 | 命令输出 | 通过 |
| RC-P0-08 | 前端 lint | 执行 `npm run lint` | 无阻断错误；若仍有 warning，记录数量和类型 | 命令输出 | 通过（2 warnings，非阻断） |
| RC-P0-09 | 前端 embed 构建 | 执行 `npm run build:embed` | `frontend/dist` 与 Go embed 资源同步成功 | 命令输出 | 通过 |
| RC-P0-10 | Web 启动 | 启动 `alaric.exe --web` | 服务在本机地址启动，`/ping` 返回 200 | 浏览器或 HTTP 输出 | 通过 |
| RC-P0-11 | 认证门禁 | 未认证访问受保护 API | 返回 401，不允许 query token 绕过 | HTTP 输出 | 通过 |
| RC-P0-12 | 登录会话 | 使用本机 token 登录 Web | 设置 HttpOnly cookie，cookie 认证可访问 `/api/status` | HTTP 输出 | 通过 |
| RC-P0-13 | 退出登录 | 执行 Web 退出登录 | cookie 清除，受保护 API 再次返回 401 | HTTP 输出 | 通过 |
| RC-P0-14 | 默认工作台 | 登录后打开 Web UI | 会话侧栏、主输入区、右侧观察区、左侧功能轨可见，无白屏 | 浏览器截图或人工记录 | 通过 |
| RC-P0-15 | 会话持久化 | 新建会话、刷新页面、重新打开 | 会话仍可恢复，消息不丢失 | UI 记录 | 通过 |
| RC-P0-16 | 普通对话 | 使用真实 Provider 发送普通问题 | 有稳定响应，流式输出不崩溃，错误提示可读 | 真实 DeepSeek Web `/api/start` + `/api/poll`，返回正确文本且事件完整 | 通过 |
| RC-P0-17 | Provider 缺失 | 移除或禁用 Provider 凭据后启动 | UI 或 `/doctor` 明确提示缺少配置，不泄露路径和密钥 | 清空 Provider 环境和临时 HOME 后启动负向用例，返回缺少 Provider 的可读配置提示 | 通过 |
| RC-P0-18 | Provider 错误 | 使用错误凭据或错误 base URL | 返回可理解错误，不暴露内部堆栈或真实请求头 | 无效 Provider 凭据 Web smoke：事件包含可读错误，未泄露真实或测试凭据 | 通过 |
| RC-P0-19 | Workspace 读取 | 打开仓库文件 | 文件树和文件内容可读取，敏感文件不被直接展示 | UI/HTTP 输出 | 通过 |
| RC-P0-20 | Workspace 保存 | 修改普通文本文件并保存 | 保存成功，hash 更新 | UI/HTTP 输出 | 通过 |
| RC-P0-21 | Workspace 冲突 | 用旧 `base_hash` 保存 | 返回 409，前端给用户明确冲突提示 | UI/HTTP 输出 | 通过（后端 409 已验证，前端提示归入 RC-P1-02） |
| RC-P0-22 | 工具权限 | 触发需要确认的工具动作 | 权限提示可理解，允许/拒绝路径均可闭环 | `TestWebPermissionBroker`、`TestHandlePermission` 和 Web harness 工具事件测试 | 通过 |
| RC-P0-23 | 命令执行 | 执行低风险命令，例如 `git status` | 输出可见，失败时错误可读 | UI 记录 | 通过 |
| RC-P0-24 | Terminal WebSocket | 合法 Origin + cookie 连接终端 | 能连接；空 Origin 或错误 cookie 被拒绝 | WebSocket smoke | 通过 |
| RC-P0-25 | 自动任务闭环 | 提交一个小型代码或文档任务 | 能完成“读上下文 -> 修改 -> 验证 -> 最终报告” | `TestHandleStartEmitsValidationSummary` 和 `TestWebHarnessHTTPFlowPollsToolEventsAndPersistsMessages` | 通过 |
| RC-P0-26 | 自动任务失败 | 人为制造验证失败 | 能有限重试或明确失败原因，不无限循环 | `TestHandleStartRunsAutoValidationAfterHarnessCompletes` 覆盖失败后一次重试和最终收口 | 通过 |
| RC-P0-27 | release checklist | 在 UI 或 API 执行 release checklist | 必选项能运行并返回状态 | UI/API 输出 | 通过 |
| RC-P0-28 | 错误脱敏 | 触发 API/Provider/Workspace 错误 | 前端不显示真实密钥、请求头、内部私密路径 | Provider 错误凭据 smoke、`TestWebFriendlyErrorHidesSensitiveDetails` 和请求 ID 校验测试 | 通过 |
| RC-P0-29 | 日志检查 | 查看本轮服务日志 | 无 panic、fatal、未恢复 goroutine 崩溃或密钥泄露 | 日志片段 | 通过 |
| RC-P0-30 | 敏感信息扫描 | 扫描 staged diff 和工作树关键文件 | 未发现真实 API key、token、密码、cookie、Bearer value | release `secret-scan`、staged diff 扫描和工作树关键文件扫描 | 通过 |

## P1 上线前建议矩阵

| ID | 领域 | 验收动作 | 通过标准 | 风险 | 状态 |
|---|---|---|---|---|---|
| RC-P1-01 | Agent Review | 对包含二进制或大文件的 diff 做 review/apply | 二进制和大文件被跳过或安全提示，不尝试当文本应用 | 避免损坏文件 | 通过：Review 预览和采纳前均会拦截二进制、大文件或疑似敏感文件 |
| RC-P1-02 | 编辑器冲突提示 | 后端返回 409 时观察前端行为 | 用户能看到冲突提示，并可选择刷新或保留内容 | 避免覆盖用户修改 | 通过：前端保存已发送 `base_hash`，409 时可重新加载外部版本或保留当前未保存内容 |
| RC-P1-03 | Model Effort | 切换 effort 配置并调用支持模型 | 支持时传参生效，不支持时有兼容降级 | 模型行为不符合用户预期 | 通过：`default/review/edit` effort 已按默认、planner、executor 路由注入；OpenAI reasoning 模型会发送 `reasoning_effort`，不支持模型自动忽略并在状态诊断中显示降级 |
| RC-P1-04 | 前端 warning | 执行 `npm run lint` 并统计 warning | warning 数量清楚，确认不包含潜在运行时 bug | 技术债继续累积 | 通过：`react-hooks/set-state-in-effect` 2 个 warning 已清零，`npm run lint` 无 warning |
| RC-P1-05 | 构建脚本 | 检查发布脚本是否使用 `npm ci` | 发布构建依赖安装可复现 | 本地和发布环境不一致 | 通过：`scripts/build.bat` 和 `scripts/build.sh` 均使用 `npm ci`，且不再吞掉依赖安装错误输出；Windows 构建脚本已真实跑通 |
| RC-P1-06 | 视觉能力 | 上传截图或使用截图分析能力 | 有视觉模型时能分析；无视觉模型时明确降级 | 用户误以为图片一定可理解 | 条件通过：native 图片模型保留原图输入；文本模型上传图片会转成 adapter/fallback 文本观察，无真实视觉模型时明确标记低置信降级 |
| RC-P1-07 | 桌面能力 | 检查 Desktop 状态、只读观察、审批和敏感策略 | 能力可用时有审计记录；不可用时不误导用户；真实输入动作必须经用户审批 | 桌面自动化安全边界不清 | 通过：基础闭环、真实 Windows 只读 smoke、工具级审批/动作链路和发布前文字留档均已完成；真实低风险输入仅作为用户明确授权下的现场演示步骤 |
| RC-P1-08 | 真实长任务 | 执行一次 3 步以上复杂任务 | 状态、事件、验证摘要和最终报告完整 | 长任务中断后难以恢复 | 通过：真实 DeepSeek Web smoke 已完成多步 Go 项目修改，事件、权限、session replay、最终报告和外部 `go test ./...` 均通过；非 Git 工作区 Git 校验已改为 skipped |

## P2 后续优化矩阵

| ID | 领域 | 任务 | 价值 | 状态 |
|---|---|---|---|---|
| RC-P2-01 | 测试维护 | 拆分 `internal/app/app_test.go` | 降低测试定位成本 | 延期：后续测试维护优化，不阻断发布 |
| RC-P2-02 | 测试维护 | 拆分 `internal/app/web_start_test.go` | 降低 Web 启动链路测试维护成本 | 延期：后续测试维护优化，不阻断发布 |
| RC-P2-03 | 测试维护 | 拆分 `internal/db/db_test.go` | 降低数据库测试维护成本 | 延期：后续测试维护优化，不阻断发布 |
| RC-P2-04 | i18n | 逐组件替换已准备的翻译 key | 降低后续国际化成本 | 通过：高频入口、运行观测、证据、发布检查、记忆/MCP/自动化/环境、Agent/终端/工作区、共享提示、侧边栏、旧面板、Digest 和 Health 均已接入语言切换 |
| RC-P2-05 | 快捷键 | 增加快捷键自定义面板 | 改善高级用户体验 | 通过：设置面板支持录制、重置、冲突检测、持久化，并联动全局快捷键、帮助面板和可见提示 |

## 推荐执行顺序

1. 上线前先复跑构建、测试、lint、embed 构建、二进制产物和 release checklist。
2. 启动 Web，复核认证、默认工作台、Workspace、Terminal、Release 面板和关键静态资源。
3. 用真实 Provider 做普通对话和小型真实任务回归；凭据只允许来自本机环境变量或本机忽略配置。
4. 查看服务日志、最终报告、Run Details、错误脱敏和敏感信息扫描结果。
5. 若发现 P0/P1 回归失败，先按缺陷单独收口；P2 测试维护项不阻断发布。
6. 最终验收通过后，更新 `DEV_PROGRESS.md` 并准备 release commit/tag。

## 失败处理规则

- P0 失败：停止发布推进，先修复，再只重跑相关链路和必要回归。
- P1 失败：评估是否阻断当前发布；如果延期，必须在 `DEV_PROGRESS.md` 写明影响和规避方式。
- P2 未完成：不阻断发布，只进入后续优化计划。

## 验收记录

### 2026-05-25 - RC P0 真实 Provider 与剩余门禁收口

- 执行人：Codex。
- 环境：Windows 本机，本地 Web 服务和临时负向测试服务。
- Provider：DeepSeek，真实凭据仅通过本机环境变量 `DEEPSEEK_API_KEY` 注入；无效凭据测试使用 dummy 值。
- P0 结果：通过，RC-P0-01 到 RC-P0-30 全部闭环。
- P1 决策：P1 项仍按上线前建议处理或明确延期，不阻断 P0 结论。
- 失败项：无。
- 修复提交：本轮为验收记录更新，无代码修复。
- 剩余风险：P1 的视觉能力、桌面能力和真实长任务仍需按后续计划复核。
- 是否允许进入发布：P0 视角允许进入下一步发布前 P1 决策。

### 2026-05-25 - RC-P1-02 编辑器冲突提示收口

- 执行人：Codex。
- 环境：Windows 本机，前端构建和后端 Workspace 定向测试。
- Provider：本项不需要真实 Provider。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-02 已通过；保存请求携带 `base_hash`，后端返回 `409 Conflict` 时前端显示冲突对话框，用户可选择重新加载外部版本或保留当前未保存内容。
- 失败项：无。
- 修复提交：`151de1f fix: handle workspace save conflicts in frontend`。
- 剩余风险：RC-P1-01、RC-P1-03 到 RC-P1-08 仍需继续处理或决策。
- 验证：`npm run build`、`npm run build:embed`、`npm run lint`、`go test -count=1 ./internal/app -run "Test.*Workspace"`、`git diff --check`。

### 2026-05-25 - RC-P1-01 Agent Review 大文件与二进制安全收口

- 执行人：Codex。
- 环境：Windows 本机，后端 Review handler 定向测试和前端构建。
- Provider：本项不需要真实 Provider。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-01 已通过；`/api/review/diff` 不再把二进制、大文件或疑似敏感文件当文本返回，`/api/review/apply` 在采纳前统一拦截这些文件，前端 Review 弹窗展示明确不可预览/不可采纳原因。
- 失败项：无。
- 修复提交：本轮提交记录 Agent Review 大文件与二进制安全修复。
- 剩余风险：RC-P1-03 到 RC-P1-08 仍需继续处理或决策。
- 验证：`go test -count=1 ./internal/app -run "TestHandleReview"`、`go test -count=1 ./internal/app -run "TestHandleReview|TestWebGitSummary|TestHandleGitDiff"`、`npm run build`、`npm run lint`、`npm run build:embed`、`git diff --check`。

### 2026-05-25 - RC-P1-03 Model Effort 收口

- 执行人：Codex。
- 环境：Windows 本机，后端配置、Provider、Web 状态和命令层定向测试。
- Provider：本项使用本地测试 HTTP server 验证 OpenAI-compatible 请求体，不需要真实 Provider 凭据。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-03 已通过；`[model_effort] default/review/edit` 现在分别进入默认、planner、executor 路由，支持 OpenAI `reasoning_effort` 的 reasoning 模型会发送对应参数，不支持的模型继续安全忽略，并在 `/api/status` 和 `/doctor` 中暴露 configured/effective 诊断。
- 失败项：无。
- 修复提交：本轮提交记录 Model Effort 路由传参与诊断收口。
- 剩余风险：RC-P1-04 到 RC-P1-08 仍需继续处理或决策。
- 验证：`go test -count=1 ./internal/config -run "TestModelEffort|TestLoadProjectConfig|TestResolveModelRoute"`、`go test -count=1 ./internal/provider -run "TestBuildRequestBody_.*ReasoningEffort|TestEffectiveReasoningEffort|TestNormalizeReasoningEffort|TestModelCapabilities"`、`go test -count=1 ./internal/app -run "TestProviderForModelRouteAppliesRouteSpecificReasoningEffort|TestHandleStatusReportsRouteSpecificModelEffort|TestHandleStatusBuildsModelRouteDiagnosticsFromConfig|TestNewHarnessUsesConfiguredPlannerRoute"`、`go test -count=1 ./internal/commands -run "TestDoctorCommandIncludesModelRuntimeSummary"`。

### 2026-05-25 - RC-P1-04 前端 lint warning 清零

- 执行人：Codex。
- 环境：Windows 本机，前端 lint、构建和 embed 构建。
- Provider：本项不需要真实 Provider。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-04 已通过；`useAgentsThreads` 不再通过 effect 同步清空状态，改为 session-aware cache key；`LeftTree` 不再用 effect 从 `sidebarTab` 反推 state，改为渲染期派生当前分组。
- 失败项：无。
- 修复提交：本轮提交记录前端 lint warning 清零。
- 剩余风险：RC-P1-05 到 RC-P1-08 仍需继续处理或决策。
- 验证：`npm run lint`、`npm run build`、`npm run build:embed`。

### 2026-05-25 - RC-P1-05 构建脚本可复现依赖安装收口

- 执行人：Codex。
- 环境：Windows 本机，release 脚本回归测试和真实 Windows 构建脚本。
- Provider：本项不需要真实 Provider。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-05 已通过；`scripts/build.bat` 和 `scripts/build.sh` 均使用 `npm ci`，不再静默吞掉依赖安装错误输出；`build.bat` 在 `npm ci` 失败时会立即中断并给出明确错误。
- 失败项：无。
- 修复提交：本轮提交记录构建脚本可复现依赖安装收口。
- 剩余风险：RC-P1-06 到 RC-P1-08 仍需继续处理或决策。
- 验证：`go test -count=1 ./internal/release`、`cmd /c scripts\build.bat`、`git diff --check`。

### 2026-05-25 - RC-P1-06 视觉能力收口

- 执行人：Codex。
- 环境：Windows 本机，后端视觉能力、截图分析、普通聊天图片上传和 Provider 图片转换定向测试。
- Provider：本项不写入真实 Provider 凭据；native/adapter 路径使用能力门禁和本地/模拟测试复核，真实语义理解取决于用户配置可用的多模态模型或 vision adapter。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-06 条件通过；普通聊天上传图片时，native 图片模型继续接收原图，文本模型不再把原图直接交给不支持图片的模型，而是先转换为 adapter/fallback 文本观察；没有可用视觉模型时明确提示 local fallback 不是语义级像素理解。
- 失败项：无。
- 修复提交：本轮提交记录视觉上传降级闭环。
- 剩余风险：截至本记录当时，RC-P1-07 桌面能力和 RC-P1-08 真实长任务仍待恢复验收；后续 RC-P1-08 已通过，RC-P1-07 基础闭环和真实 Windows 只读 smoke 已通过，仅剩人工演示留档。若用户需要真实图片语义理解，仍需配置可用的多模态模型或 vision adapter 凭据。
- 验证：`go test -count=1 ./internal/harness -run "TestRun_Routes(ImageMessage|Latest|Complex)"`、`go test -count=1 ./internal/app -run "Test(HandleVisionAnalyze|PrepareWebStartImageRequest|WebVisionCapabilities|HandleStatus.*Vision|PlanWebStart_.*Image)"`、`go test -count=1 ./internal/tools -run "Test(BrowserTool_ScreenshotAnalyze|FallbackVisionServiceAnalyze)"`、`go test -count=1 ./internal/provider -run "Test(AnthropicVisionService|GeminiVisionService|OpenAIVisionService|Build.*Image|.*Image.*)"`、`go test -count=1 ./internal/app ./internal/harness ./internal/tools ./internal/provider`、`git diff --check`。

### 2026-05-26 - RC-P1-08 真实长任务收口

- 执行人：Codex。
- 环境：Windows 本机，临时 Go 项目，本地 Web 服务，真实 DeepSeek Provider。
- Provider：真实凭据仅作为子进程环境变量注入，没有写入仓库、文档、日志或提交记录。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-08 通过；真实任务完成读取上下文、修改代码、触发权限、记录工具事件、持久化 session events、生成 `final_report`，并通过外部 `go test ./...` 验证临时项目。
- 失败项：无。历史发现的非 Git 工作区 `git diff --check` 误判失败已修复为 skipped，并补充 release runner 测试。
- 修复提交：本轮提交记录默认模型路由、CLI 参数解析和非 Git release 校验边界修复。
- 剩余风险：RC-P1-07 桌面能力基础闭环和真实 Windows 只读 smoke 已在后续记录中收口；系统自动重型验证默认关闭时，真实任务仍依赖模型按执行循环主动运行建议验证，后续可继续优化验证策略。
- 验证：`go test -count=1 ./cmd/alaric ./internal/app ./internal/release`、真实 DeepSeek Web smoke、临时项目外部 `go test ./...`、`git diff --check` 和敏感信息扫描。

### 2026-05-26 - RC-P1-07 桌面能力基础验收

- 执行人：Codex。
- 环境：Windows 本机，真实桌面只读 smoke，未持久化截图文件。
- Provider：本项不需要真实 Provider。
- P0 结果：不变，RC-P0-01 到 RC-P0-30 仍为通过。
- P1 决策：RC-P1-07 条件通过；桌面能力声明、窗口枚举、当前窗口读取、活动窗口截图、PNG 解码、危险快捷键拒绝、空输入拒绝、审批策略、敏感目标拒绝、不可用降级和审计断路器均已闭环。
- 失败项：无。
- 修复提交：`2f4f6a0 test: add desktop read-only smoke`。
- 剩余风险：审批后低风险输入演示和敏感窗口拒绝场景仍需发布前人工留档；不会作为基础工程闭环待办。
- 验证：`go test -count=1 ./internal/desktop`、`$env:ALARIC_DESKTOP_SMOKE='1'; go test -count=1 ./internal/desktop -run TestDesktopSmokeReadOnlyWindows -v`、`go test -count=1 ./internal/desktop ./internal/tools ./internal/app ./internal/harness`。

## 验收记录模板

```markdown
### YYYY-MM-DD - RC 验收记录

- 执行人：
- 环境：
- Provider：
- P0 结果：通过 / 失败
- P1 决策：
- 失败项：
- 修复提交：
- 剩余风险：
- 是否允许进入发布：
```
