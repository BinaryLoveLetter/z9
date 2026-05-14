# Z9 下一阶段开发方案

## 2026-05-14 Managed Agents 当前状态与下一阶段

### 已完成

- Phase 1: Session Event Log 基座。
- Phase 2: Agent Thread / Multi-Agent 最小闭环。
- Phase 3: Outcome / Rubric 质量闭环。
- Phase 4: EnvironmentProfile / Sandbox 收敛。
- Phase 5: Vault / Credential Reference Model。
- 自审加固：事件日志并发追加与事件 API 增量读取测试已补齐。
- Phase 6.1: Agent 线程与事件时间线联动筛选，旧 Goal NULL 计数字段启动兼容。
- Phase 6.2: 多 Agent 安全启动入口，欢迎区与 Command Center 可生成协作草稿，不自动发送、不自动运行。
- Phase 6.3: 事件卡片复盘增强，事件时间线已支持中文卡片、工具链折叠、错误优先、position 跳转和脱敏详情。
- Phase 6.4.1: 运行治理基线，新增保守预算、治理 API/UI 暴露，以及中断事件中文失败摘要。

### 当前结论

- Managed Agents 的第一轮架构落地已完成，可以进入下一轮产品化阶段。
- 现阶段不建议继续堆底层表结构；下一步应优先把多 Agent 能力做成用户能看懂、能控制、能复盘的工作流。

### 推荐下一阶段：Managed Agents Phase 6 — 可视化编排与复盘

1. Agent 协作视图
   - 在 Web Inspector 中展示 coordinator / worker / reviewer 之间的父子关系。
   - 将 Agent Thread 状态、最近事件、结果摘要合并到同一视图。
   - 支持按线程筛选事件时间线。（Phase 6.1 已完成基础联动）
2. 事件复盘体验
   - 把 `user.message`、`agent.message`、`agent.tool_use`、`agent.tool_result`、`error` 转成中文可读事件卡。
   - 支持错误优先筛选、工具调用折叠、按 position 跳转。（Phase 6.3 已完成）
   - 保持敏感字段脱敏。
3. 多 Agent 启动入口
   - 在 Command Center 增加“多 Agent 处理当前任务”入口。
   - 提供保守默认编排：主 Agent 拆解，worker 执行，reviewer 自审。
   - 前端安全草稿入口已完成；真实后端编排入口与并发/权限限制待 Phase 6.4 收敛。
4. 运行治理
   - 为多 Agent run 增加 max thread、max event、max duration 保护。
   - 失败时生成简短中文失败摘要，并保留可复盘事件。
5. 验证
   - 增加 Web marker/API 测试、agent orchestration 测试、事件筛选测试。
   - 继续执行 `go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check` 和密钥扫描。

### Phase 6 剩余建议顺序

1. Phase 6.2: 多 Agent 启动入口 ✅
   - Command Center 增加“多 Agent 处理当前任务”。
   - 欢迎区增加“多 Agent”快捷入口。
   - 前端填入可编辑草稿，不自动发送。
   - 当前阶段暂不自动运行真实编排，避免入口未治理前产生不可控自动化。
2. Phase 6.3: 事件卡片复盘增强 ✅
   - 工具调用/结果按 call_id 成对折叠。
   - 错误事件置顶入口与 position 跳转。
   - 将 usage/context/status 事件压缩为中文摘要卡片。
3. Phase 6.4: 运行治理
   - Phase 6.4.1 已完成：增加 max agents、max events、max duration、max tool calls 的 run-level 治理基线。
   - 下一步 Phase 6.4.2：后端暴露保守默认编排入口：coordinator 拆解、worker 执行、reviewer 自审。
   - 后续 Phase 6.4.3：超时/上限触发写入事件日志，并生成更完整的中文失败摘要。

### Phase 6.3 完成记录：事件卡片复盘增强

1. 事件类型中文化
   - 为 `agent.message`、`agent.tool_use`、`agent.tool_result`、`error`、`status`、`usage` 增加稳定的中文标题和摘要规则。
   - 保留原始事件类型作为轻量 metadata，避免排查时丢失技术信息。
2. 工具调用折叠
   - 按 `call_id` 将 tool_use 与 tool_result 成对聚合。
   - 默认折叠长输入、长输出和重复状态，只展示工具名、目标文件/命令、状态、耗时或错误摘要。
3. 错误优先复盘
   - 增加“只看错误”或“错误优先”入口。
   - 错误卡展示线程、position、工具名、原因摘要和跳转操作。
4. position 跳转
   - 事件列表支持按 position 定位，Agent 线程卡和错误入口可跳转到对应事件。
   - 跳转后短暂高亮目标卡片。
5. 验证与安全
   - 增加 Web marker 测试覆盖中文化、折叠、错误入口、position 跳转。
   - HTTP smoke 检查页面标记、脚本解析、`/api/status` 无 key-like 泄露。

### Phase 6.4 执行计划：运行治理与真实编排入口

目标：
- 在 Phase 6.2 的安全草稿入口和 Phase 6.3 的复盘能力之上，开始收敛真实多 Agent 编排入口。
- 入口必须默认保守、可中断、可复盘，不允许无上限并发或无上限事件写入。

1. Run-level 治理模型 ✅
   - 新增运行配置：`max_agents`、`max_events`、`max_duration`、`max_tool_calls_per_agent`。
   - 默认值使用保守配置，优先保证本地项目不会被长时间或高并发任务拖住。
   - 将实际限制写入运行事件，便于复盘时知道本轮 run 的边界。
2. 后端编排入口
   - 暴露保守默认编排入口，先支持 coordinator 拆解、worker 执行、reviewer 自审的最小链路。
   - 入口接收明确任务文本，不直接读取或提交 API Key、Token、密码、私密值。
   - 与现有 Agent Thread / Session Event Log 绑定，每个子 Agent 都有 thread_id 与父子关系。
3. 中断、超时与失败摘要
   - 已完成手动中断写入 `session.status` 事件与治理快照。
   - 待完成：运行超时或触达事件/Agent 上限时写入 `session.status` 或 `error` 事件。
   - 待完成：生成包含已完成线程、失败线程和建议下一步的完整中文失败摘要。
   - 保证中断后事件时间线仍能复盘到最后一条稳定事件。
4. Web 控制面 ✅ / 继续增强
   - 已完成：在 Inspector Agent 面板展示 run 级限制、剩余预算和中断原因。
   - 多 Agent 入口继续保持“草稿优先”，真实运行按钮需要明确标识运行边界。
   - 运行中展示可停止状态，停止后跳转到事件复盘。
5. 验证与安全
   - 已增加治理策略、API 和 Web marker 测试。
   - 待补齐真实编排入口后覆盖上限触发、超时、完整失败摘要、事件写入和线程父子关系。
   - 继续执行 `go test -count=1 ./...`、`go vet ./...`、`go build ./...`、`git diff --check`、HTTP smoke 与密钥扫描。

### Phase 6.4.2 建议下一步：真实后端编排入口

1. 新增 Web API
   - `POST /api/agent/run` 或复用 `/api/start` 的明确 `source=multi-agent-run`。
   - 请求体包含 `session_id`、任务文本、可选角色列表和是否 dry-run。
   - 后端先执行治理校验，返回本轮 run 的治理边界。
2. 最小编排链路
   - 创建 root/coordinator thread，写入 `session.status` 事件。
   - 由 coordinator 生成 worker/reviewer 任务，先限制在 2-3 个子 Agent 内。
   - 使用现有 Agent Thread / Orchestrator / Harness 组合，不引入新表结构。
3. 前端入口
   - 保留草稿入口为默认。
   - 在草稿来源条或 Agent 面板提供明确的“按治理边界运行”按钮。
   - 运行前展示 max agents / max events / max duration / max tool calls。
4. 验证
   - 覆盖 dry-run、治理拒绝、成功创建线程、事件写入、手动中断。
   - HTTP smoke 检查 `/api/status`、`/api/agent/threads` 和事件时间线标记。

## 阶段目标

下一阶段继续围绕 `v0.2-alpha：真实任务可用版` 推进。核心目标是：

> 能安全、连续、可恢复地让 Z9 帮用户修改一个真实 Go 项目，并运行测试验证。

## 已完成基线

P0 已完成：

- Harness 多轮上下文追加。
- DB 消息 upsert 与真实计数。
- OpenAI 兼容流式多工具调用聚合。
- 文件路径越界保护。
- 权限 ask 保守拒绝。
- 敏感文件保护和常见测试命令 allow 规则。
- 全量 `go test ./...` 通过。

## P1：主链路集成

### 1. 统一 Slash Command

目标：

- TUI、Web、CLI 都通过 `CommandRegistry` 执行 slash command。
- 移除入口层硬编码命令分支。

交付状态：

- TUI 已接入 `CommandRegistry`。
- Web `/api/start` 已接入 `CommandRegistry`。
- `/help`、`/doctor`、`/model list`、`/goal`、`/clear` 在 Web/TUI 中走统一命令层。
- `/review`、`/init` 等 `PromptCommand` 会生成 prompt 后继续进入模型流程。
- `/compact` 支持入口级服务注入，TUI 压缩 Harness，Web 压缩内存会话。
- CLI 直接 prompt 模式已支持 slash command 预处理，本地命令直接输出，`PromptCommand` 转换后继续进入模型流程。
- Web `/exit` 已映射为退出事件，前端收到后停止轮询、禁用输入并尝试关闭窗口。

剩余工作：

- 统一 Slash Command 当前阶段闭环完成，后续仅保留具体命令增强。

### 2. 接入 `/goal` 最小可用版

目标：

- 将 `internal/goal` 接入 `App`。
- 实现 `ServiceContext.GoalCreate/GoalList/GoalResume/GoalComplete/GoalFail`。
- `/goal <任务>` 能创建目标并驱动多步 agent 循环。

交付状态：

- 已接入 `GoalManager` 和 `ServiceContext` 回调。
- `/goal` 已能创建目标并返回真实 id。
- `/goal` 已生成目标执行 prompt 并进入 Harness 多轮工具循环。
- CLI/Web/TUI 会在 Harness 运行结束后将 goal 标记为 complete 或 failed。
- Goal 已持久化到 DB，创建、恢复、完成、失败都会写回状态。
- Goal 会记录创建它的 session；CLI 直接 prompt 会在 Harness 创建 session 后补写关联。
- App 启动时会从 DB 载入历史 Goal，避免服务重启后丢失目标状态。
- `/goal list` 可以查看 DB 历史目标，`/goal resume <id>` 会恢复关联 session 并继续执行。
- 已完成：后台 Goal Scheduler 基础闭环，App 启动后会定期扫描可恢复 Goal，维护待恢复队列，并在 `/doctor` 与 Web Runtime 状态中展示调度器状态。

剩余工作：

- 后台调度器当前只负责发现和排队可恢复 Goal，尚未自动消费队列并运行 Harness。

### 3. 接入 Sandbox 到 bash 工具

目标：

- `BashTool.Execute` 在执行命令前通过 `SandboxManager.Prepare`。
- Windows 至少启用 policy 层，Linux/macOS 后续增强平台沙箱。

交付状态：

- 已通过 `ToolRuntime` 注入 `SandboxManager`。
- bash 执行前已统一走 `PrepareCommand`。
- `Manager.Prepare` 已识别 shell 包装器，校验用户实际命令。
- `SandboxEnabled=false` 可真实禁用 sandbox。
- 已完成：Windows 默认 sandbox level 升级到 `platform`，Bash 子进程会通过 Restricted Token 启动，并保留 `Z9_SANDBOX_ENABLED` 诊断环境标识。
- 已完成：`ToolRuntime.CleanupCommand` 会在 Bash 命令结束后释放平台沙箱资源，避免 Windows token 句柄泄漏。
- 已完成：Linux `bubblewrap` 参数补齐系统只读绑定、`/tmp` 临时挂载、可读/可写/拒绝路径映射与网络隔离开关。
- 已完成：macOS Seatbelt profile 支持安全路径转义、可写路径读写授权和 denied paths 读写拒绝规则。
- 已完成：`/doctor` 和 Web `/api/status` 展示 sandbox driver、native available 与 fallback reason。

已覆盖测试：

- 允许 `cmd /C go test ./...`。
- 拒绝 shell 包装中的 `sudo`。
- 拒绝 `dd if=...` 危险模式。
- 禁用沙箱时允许未知命令。
- Windows 平台会为命令附加 Restricted Token。
- Windows Restricted Token 可以实际启动安全命令。
- Linux bubblewrap 参数构造覆盖系统绑定、项目路径、拒绝路径、网络隔离和原命令分隔符。
- macOS Seatbelt profile 覆盖路径转义、process exec、可写路径和 denied paths。
- `/doctor` 与 Web status 覆盖 sandbox summary 输出。

剩余工作：

- Sandbox 当前阶段闭环完成；后续如需更强隔离，再接入 Linux Landlock、Windows Job Object 或平台 ACL 级策略。

### 4. 接入 Hooks

目标：

- `PreToolUse` 在工具执行前触发，可 deny。
- `PostToolUse` 在工具执行后触发，用于日志与审计。

交付状态：

- `ExecuteTool` 已触发 `PreToolUse` 和 `PostToolUse`。
- Pre hook deny 可阻断工具执行。
- Post hook 可收到工具结果。
- hook 失败默认不阻断。
- Hook 引擎已记录已加载处理器摘要和最近执行诊断，诊断不记录工具输入、stdin 或 env 值。
- `/doctor` 已显示 Hooks 加载数量、事件分布和最近执行结果。
- Web `/api/status` 与 Runtime 面板已显示 Hooks 状态。
- `.alaric.toml` 已支持 `[[hooks]]` 配置，并会与 `.z9/hooks.json` 一起加载。

已覆盖测试：

- Pre hook deny 阻断执行。
- Post hook 在工具执行后触发并收到结果。
- Hook 摘要统计、执行诊断记录与 Web/命令层状态暴露。
- `.alaric.toml` Hook 配置解析、source path 回填和 App 注册。

剩余工作：

- Hook 当前仍以项目级配置为主，尚未接入更完整的 profiles / include / 禁用规则。

## P2：产品可用性

### 1. 交互式权限审批

目标：

- 将 `ask` 从保守拒绝升级为可交互审批。
- TUI/Web 支持 allow once、allow session、deny。
- 审批结果写入 session 级规则。

优先级：最高。

理由：当前保守拒绝是安全的，但会限制真实写入和命令执行体验。

### 2. 会话历史

目标：

- TUI `/sessions` 接 DB 列表。
- 支持恢复历史会话。
- Web session 从内存迁移到 DB。

交付状态：

- Web session 已迁移到 DB 历史：会话列表、创建、切换和历史消息加载都走 `/api/sessions`、`/api/session/new`、`/api/session`。
- Web `/api/start` 已绑定真实 DB session id，Harness 对话消息会写入对应 DB 会话。
- Web `/clear` 和 `/compact` 会同步更新 DB 消息。
- TUI `/history` 和 `/sessions` 已接入 DB 会话列表。
- TUI 支持通过 `/sessions <序号或 session id>` 选择并恢复历史会话。
- CLI 直接 prompt 模式支持 `/sessions <序号或 session id>` 恢复 DB 历史会话，并基于恢复上下文继续进入 Harness。
- CLI `/sessions <序号或 session id> <新任务>` 支持恢复历史会话后直接执行新任务。

剩余工作：

- 会话历史当前仍是手动选择恢复，尚未支持自动推荐最相关历史会话。

### 3. 配置体系

目标：

- 扩展 `.alaric.toml` 字段：permission、sandbox、max turns、hooks、skills roots、mcp servers。
- 提供 `.z9.example.toml`。
- 加载 `.z9/hooks.json`。

交付状态：

- 已完成：`.alaric.toml` 支持 `permission_mode`、`max_turns`、`max_tool_calls_per_turn`、`[sandbox].enabled`、hooks、hook settings、hook disabled、skills roots 和 MCP servers。
- 已完成：`Config.Load` 会统一合并项目级非 Provider 配置，避免 hooks 与 skills roots 重复解析。
- 已完成：`.z9.example.toml` 提供无真实密钥的 sandbox、hooks、skills roots 和 MCP servers 示例。

剩余工作：

- MCP servers 已完成配置读取、进程启动、工具发现、工具注册和状态展示的最小闭环；后续 resources/prompts 可作为增强项单独规划。

### 4. Skills 注入

目标：

- 支持项目级 `.z9/skills/*/skill.md`。
- 将技能渲染结果注入 system prompt。

交付状态：

- 已完成：`internal/skills` 可扫描项目级 `.z9/skills/*/skill.md`。
- 已完成：`App.NewHarness` 会把项目级 Skills 渲染文本追加到 system prompt。
- 已完成：Skills prompt 多次获取保持稳定，不会因 renderer 预算复用导致后续注入为空。
- 已完成：`/doctor` 会显示已加载 Skills 数量、scope 分布和前 5 个 Skill 摘要。
- 已完成：Web `/api/status` 返回 `skills` 摘要字段，Runtime 面板展示 Skills 数量、scope 和已加载列表。
- 已完成：`.alaric.toml` 支持 `[skills].roots` 配置额外 Skills roots，相对路径会按项目根目录解析，并与默认 `.z9/skills` 合并去重。
- 已完成：新增 `/skills` 本地命令，TUI/Web/CLI 可通过统一命令层查看已加载 Skills 列表。
- 已完成：TUI 状态栏常驻展示 Skills 已加载数量。

剩余工作：

- Skills 注入当前阶段闭环完成，后续仅保留更细的 UX 增强。

### 5. LSP 诊断注入

目标：

- 将已有 LSP diagnostic summary 作为可选上下文注入模型。

交付状态：

- 已完成：App 支持接入 LSP 诊断摘要提供器。
- 已完成：`NewHarness` 会把已有 `DiagnosticSummary.ToPromptInjection()` 追加到 system prompt。
- 已完成：诊断摘要为空或没有错误/警告时不会注入额外文本。
- 已完成：新增 LSP Manager，按文件类型懒启动语言服务器并在 App Shutdown 时关闭。
- 已完成：工具执行后会刷新 LSP 诊断；`read` 打开/刷新文件，`write/edit/patch` 成功后刷新对应文件，`bash` 后刷新已打开文件。
- 已完成：`/doctor`、Web `/api/status` 和 Runtime 面板展示 LSP server、打开文件与诊断计数。

剩余工作：

- LSP server 依赖本机命令可用，缺少时记录 disabled reason 并降级跳过。
- 暂未支持从 `.alaric.toml` 自定义 LSP server 配置。

## 暂不优先

以下能力先排到 P3：

- 桌面应用。
- VS Code / JetBrains 插件。
- 插件市场。
- Triggers / Automations。
- Computer Use。

理由：这些能力价值高，但依赖稳定的 agent runtime。当前更需要先把核心链路做可靠。

## 2026-05-10 P2 状态更新

- 已完成：交互式权限审批最小闭环，TUI 已可对 `ask` 进行 Allow / Allow Session / Deny。
- 已完成：Web 已可通过轮询事件和 `/api/permission` 对 `ask` 进行 Allow / Allow Session / Deny。
- 已完成：非交互入口继续保守拒绝，不会静默放行。
- 已完成：Allow Session 持久化到 session 级权限规则。
- 已完成：权限预览结构化 diff 细化。

## 2026-05-10 Web v0.2 状态更新

- 已完成：`/api/status` 运行状态接口，Web 前端可以读取模型、Provider、权限、沙箱、工作目录、最大轮次和命令元数据。
- 已完成：Web 工作台化第一版，包含 Sessions / Chat / Runtime / Workspace / Commands 三块核心区域。
- 已完成：命令快捷入口，支持 Fill 和 Run，降低 slash command 使用门槛。
- 已完成：桌面与窄屏 Chrome headless 截图自检。
- 已完成：Web 会话迁移到 DB 历史，支持创建、列表、加载、清空和压缩后写回。
- 已完成：命令面板分类筛选和搜索。
- 已完成：Web 状态事件实时化，运行中 turn、usage、工具事件、结束和中止会同步刷新 Runtime / Workspace 面板。
- 已完成：权限预览结构化 diff，Web 审批卡片可以显示 write/edit/patch 的新增、删除和上下文行。
- 已完成：Allow Session 权限规则持久化。
- 已完成：TUI 历史会话恢复。

## 2026-05-10 Allow Session 持久化状态更新

- 已完成：DB 新增 `session_permissions` 表，按 `session_id + permission_hash` 保存 Allow Session 审批结果。
- 已完成：权限键只以 SHA-256 哈希落库，不保存完整工具输入，降低写入内容或命令参数泄露风险。
- 已完成：Web 和 TUI 的权限 broker 会先查内存缓存，再查 DB；命中后不再弹出审批。
- 已完成：Web `/api/permission` 的 `allow_session` 和 TUI Allow Session 均会写回 DB。
- 已完成：TUI 历史会话恢复。

## 2026-05-10 TUI 历史会话恢复状态更新

- 已完成：`/history` 和 `/sessions` 命令通过 `SessionList` 服务读取 DB 会话列表。
- 已完成：TUI 支持 `/sessions <序号或 session id>` 恢复历史会话。
- 已完成：恢复时会重建 Harness，加载 DB 历史消息，并替换当前 TUI 聊天区上下文。
- 已完成：恢复后会重新绑定当前 session 的 Allow Session 权限持久化上下文。
- 已完成：CLI 直接 prompt 模式支持 `/sessions <序号或 session id>` 恢复历史会话并继续进入 Harness。
- 已完成：CLI `/sessions <序号或 session id> <新任务>` 支持恢复后直接把新任务作为用户 prompt 继续执行。

## 2026-05-10 CLI Slash Command 预处理状态更新

- 已完成：CLI 直接 prompt 模式会先通过 `CommandRegistry` 解析 slash command。
- 已完成：`/help`、`/doctor`、`/history` 等本地命令在 CLI 中直接输出结果，不再进入模型。
- 已完成：`/review`、`/init` 等 `PromptCommand` 会生成 prompt 后继续进入 Harness。
- 已完成：未知 slash command 会返回明确错误。
- 已完成：Web `/exit` 会关闭当前 Web 会话交互。
- 已完成：CLI `/sessions <序号或 session id>` 会恢复历史会话并进入 Harness，让模型基于历史上下文继续响应。
- 已完成：CLI `/sessions <序号或 session id> <新任务>` 会恢复历史会话并直接执行新任务文本。

## 2026-05-10 Web `/exit` 状态更新

- 已完成：Web 本地命令规划将 `ActionAbort` 映射为 `exit` 事件，不再作为普通 assistant 文本输出。
- 已完成：Web 前端收到 `exit` 后停止交互、禁用输入和发送按钮，并尝试 `window.close()`。
- 已完成：如果浏览器拦截窗口关闭，页面会保留只读的 Session closed 状态。

## 2026-05-10 Goal DB 持久化状态更新

- 已完成：DB 新增 `goals` 表，保存 Goal 描述、状态、预算计量、checkpoint 和创建/更新时间。
- 已完成：Goal 创建时会写入 DB 并绑定创建它的 session；CLI 直接 prompt 会在 Harness session 创建后补写关联。
- 已完成：Goal 完成、失败、恢复都会同步更新 DB，App 启动时会把历史 Goal 载入 `GoalManager`。
- 已完成：`/goal list` 显示历史 Goal，`/goal resume <序号或 goal id>` 会恢复关联 session 历史并继续 Harness 执行。
- 待完成：后台长期调度器仍未实现。

## 2026-05-10 Hooks 配置加载状态更新

- 已完成：`App.New` 会从项目目录 `.z9/hooks.json` 加载 Hooks 配置。
- 已完成：Hooks 配置支持 JSON 里的 `timeout` 字符串或 `timeout_ms` / `timeout_seconds` 数值字段。
- 已完成：缺失 `.z9/hooks.json` 时会静默跳过，不影响应用启动。
- 已完成：Hook 摘要和最近执行诊断已暴露到 `/doctor`、Web `/api/status` 与 Web Runtime 面板。
- 已完成：`.alaric.toml` 支持 `[[hooks]]` 配置，App 初始化时会与 `.z9/hooks.json` 合并加载。
- 已完成：新增 `.z9.example.toml`，提供无真实密钥的 provider 与 Hook 示例。
- 待完成：Hooks 配置尚未支持 profiles / include / 禁用规则。

## 2026-05-10 Hooks profiles/include/禁用规则状态更新
- 已完成：`.alaric.toml` 支持 `[hook_settings]` profiles、include/includes 和 `[[hook_disabled]]` 禁用规则。
- 已完成：`.z9/hooks.json` 支持 profiles/active_profiles、include/includes、disabled，并按文件目录解析相对 include，避免循环加载。
- 已完成：Hook 条目支持 id、name、profile/profiles、enabled、disabled；旧配置默认兼容。
- 已完成：Hook summary 暴露 id/name/profiles 以便诊断，同时继续不暴露 env/stdin。
- 剩余工作：Hooks profiles/include/禁用规则当前阶段闭环完成，后续仅保留运行时动态切换 profile 等增强。

## 2026-05-10 会话历史推荐状态更新
- 已完成：`/history recommend <关键词>` 和 `/sessions recommend <关键词>` 输出最相关历史会话。
- 已完成：`/history <普通文本>` 会保留历史列表并附带推荐，不再误当作短 session id 选择。
- 已完成：App `SessionRecommend` 会读取 DB 会话标题和最近消息内容参与评分。
- 已完成：CLI/TUI/Web 命令上下文携带原始输入，统一支持推荐上下文。
- 剩余工作：当前为轻量关键词评分，后续可升级为摘要/向量索引和 Web 主动推荐 UI。

## 2026-05-10 Web v0.3：真实开发工作台

目标：把当前 Web 从“能聊天和看状态”推进到“能观察一次真实开发任务全过程”的工作台。优先补用户在编码代理前端中最常需要看的执行流、文件变化、计划进度、诊断测试、历史上下文和运行状态。

### 1. 工具调用卡片与执行流增强

状态：已完成。

交付内容：
- 工具调用卡片展示工具名、目标、状态、耗时、输入和输出。
- `tool` / `tool_result` 事件按 call id 关联，同一张卡片从 running 更新为 done / failed。
- 长输入 / 输出支持折叠、展开和复制。
- Turn start、Tool running、Tool done / failed、Usage、Turn complete 进入轻量时间线。

验证：
- `go test -count=1 ./internal/app`
- `go test ./...`
- `git diff --check`

限制：
- `localhost:9876` 已有旧 `z9` 进程占用，本轮未擅自停止；新模板通过 Go 测试和模板字符串检查验证。

### 2. 文件变更 Diff 面板

状态：已完成。

交付内容：
- Web 事件映射维护本轮工具调用输入，`write`、`edit`、`patch` 成功结果会带结构化 diff。
- 前端新增 Changes 面板，按文件展示工具、时间、类型、摘要和迷你 diff。
- 同一文件多次变更只展示最新记录，避免重复堆积。
- 点击变更项可定位并高亮对应工具卡片。
- 已增加 Web 事件映射和页面模板测试。

验证：
- `go test -count=1 ./internal/app`
- `go test ./...`
- `git diff --check`

限制：
- 当前基于工具输入生成预览 diff，不读取 Git 工作树真实 diff；真实 Git diff 归入第 6 项 Runtime / Logs / Git 状态面板。
- 移动端仍暂时隐藏 inspector，完整移动端 Changes 入口归入第 7 项整体布局优化。

### 3. Plan / Goal 进度面板

状态：已完成。

交付内容：
- Web Runtime 侧栏新增 Plan / Goal 区块，展示当前 goal id、状态、预算、checkpoint 和最近更新时间。
- `/api/status` 新增 `goals` 字段，并复用后台 scheduler 的 `queued_goals`，Web 侧可同时看到当前、队列和历史 Goal。
- `/goal` / `/goal resume` 运行期间会向聊天流发送 `goal_update` 事件，展示 active / complete / failed 状态。
- `GoalInfo` 补充 token count、token budget、checkpoint 和 last active 字段，前端进度条可基于真实 goal accounting 渲染。

验证：
- `go test -count=1 ./internal/app ./internal/commands`
- `go test ./...`
- `git diff --check`

### 4. Diagnostics / Tests 面板

状态：已完成。

交付内容：
- 将 LSP diagnostics 从 Runtime 数字升级为可浏览列表。
- 增加测试运行摘要区域，优先解析 `go test` 工具输出中的 package、pass/fail 和错误片段。
- 工具结果与 diagnostics / tests 面板互相定位。

验证：
- `go test -count=1 ./internal/app ./internal/commands`
- `go test ./...`
- `git diff --check`

### 5. 会话历史搜索与推荐 UI

状态：已完成。

交付内容：
- Sessions 侧栏增加搜索框和推荐入口。
- Web 直接调用现有 `SessionRecommend` 服务，展示匹配分、标题、最近消息和恢复按钮。
- 新任务输入时根据关键词提示相关历史会话，但不自动切换。

验证：
- `go test -count=1 ./internal/app ./internal/commands`
- `go test ./...`
- `git diff --check`

### 6. Runtime / Logs / Git 状态面板

状态：已完成。

交付内容：
- Runtime 面板拆分为模型、权限、沙箱、Hooks、LSP、Goal、Git 七类状态。
- 新增 Git 摘要：当前分支、dirty 文件数、staged 文件数、最近提交。
- 新增运行日志摘要：最近错误、最近权限请求、最近 hook 结果。

验证：
- `go test -count=1 ./internal/app ./internal/commands`
- `go test ./...`
- `git diff --check`

### 7. 整体布局与移动端优化

状态：已完成。

交付内容：
- 桌面端保留三栏，但让右侧 inspector 可折叠。
- 移动端把 Sessions / Runtime / Changes 改为顶部 tab 或底部抽屉。
- 检查按钮、工具卡、长路径、长命令和代码块在窄屏不溢出。

验证：
- `go test -count=1 ./internal/app ./internal/commands`
- `go test ./...`
- `git diff --check`

当前剩余：0 项，Web v0.3 计划内 7 项已完成。

补充质量修复：
- 已完成：Web Runtime Logs 改为 server 级脱敏 ring buffer，完成请求被 `/api/poll` 清理后，最近错误和最近权限请求工具仍可通过 `/api/status` 查看。
- 已完成：运行日志摘要增加长度限制和常见凭据脱敏，权限摘要只记录工具名，不记录工具输入。
- 待后续专项：`go vet ./...` 仍受 TUI `Model` 复制 `sync.Mutex` 既有问题影响，需单独重构 TUI model 传值方式。

## 2026-05-10 下一阶段五项执行规划

总体顺序：先修质量门禁，再补后台自动化能力，随后扩展外部工具生态和语言服务配置，最后继续增强 Web 工作台体验。每一项按“小闭环实现 -> 针对性测试 -> 全量回归 -> 更新记录 -> 提交”的节奏推进。

### 1. TUI `go vet` 技术债修复

目标：让 `go vet ./...` 不再因为 TUI `Model` 复制 `sync.Mutex` 失败，恢复基础质量门禁。

执行步骤：
- 定位 `internal/tui/tui.go` 中所有 `Model` 值接收器和返回值复制点。
- 将 Bubble Tea `Init` / `Update` / `View` 以及内部渲染方法改为指针接收器，避免复制包含 `sync.Mutex` 的结构体。
- 检查 `cmd/alaric/main.go` 和 TUI 单测中 `NewModel` / `tea.NewProgram` 的使用方式，保证指针模型仍实现 `tea.Model`。
- 验证 `go test -count=1 ./internal/tui ./cmd/alaric`、`go vet ./...`、`go test ./...`。

### 2. Goal Scheduler 自动消费队列

目标：把当前“发现并排队可恢复 Goal”的 scheduler 推进到“可自动消费队列并运行 Harness”的后台执行闭环。

状态：已完成。

执行步骤：
- 阅读 `internal/goal`、`internal/app` 中 scheduler、Goal manager、Goal DB 持久化和 `finishGoalFromMetadata` 的现有边界。
- 设计单 worker 消费模型：防止同一个 Goal 重复运行，支持 context 取消、失败回写和运行状态诊断。
- 从队列中恢复 session、创建 Harness、执行恢复 prompt，并在完成/失败后更新 Goal 状态和 checkpoint。
- 将 scheduler 当前状态、正在运行的 Goal、最近错误暴露到 `/doctor` 和 Web `/api/status`。
- 增加单元测试覆盖排队、消费、成功、失败、重复运行保护和关闭流程。

交付结果：
- `goal.Scheduler` 支持配置 `GoalRunner`，后台 tick 后按单 worker 顺序消费队列。
- Scheduler snapshot 增加 `running_goal`、`last_run_at`、`last_run_error`，命令层和 Web status 可直接展示运行状态。
- App runner 会恢复 Goal 绑定 session，创建 Harness 继续执行，并通过现有完成/失败服务回写 DB。
- 已覆盖 scheduler 消费成功、runner 失败记录、App 自动恢复执行和 summary 状态映射测试。

### 3. MCP servers 运行链路接入

目标：让 `.alaric.toml` 中已解析的 MCP server 配置进入运行时，完成进程启动、工具发现和工具注册的最小闭环。

状态：已完成。

执行步骤：
- 阅读 `internal/mcp`、`internal/config` 和工具注册接口，确认现有 MCP client 能力和缺口。
- 为 App 初始化增加 MCP manager：按配置启动 enabled server，记录启动失败但不阻断主流程。
- 实现工具发现到 Z9 tool registry 的适配层，统一权限、sandbox/hook runtime 和错误摘要。
- 在 App shutdown 时关闭 MCP 进程，并在 `/doctor` / Web status 暴露 server 状态、工具数量和最近错误。
- 增加测试覆盖配置禁用、启动失败降级、工具发现映射和诊断输出。

交付结果：
- `mcp.Manager` 已接入 App 初始化和 shutdown，enabled server 会按配置启动，失败只记录状态不阻断主流程。
- MCP `tools/list` 结果已适配为 Z9 工具，Harness 和 ToolExecutor 会同时拿到 builtin tools 与已发现 MCP tools。
- MCP 工具默认走 `ask` 权限，`accept_edits` 下可放行，并继续经过现有 hook/runtime 处理。
- `/doctor` 和 Web `/api/status` 已暴露 MCP configured、connected、tool count、server 状态和最近错误摘要。
- Web Runtime 面板已增加 MCP 连接数、工具数和 server 列表。
- 已覆盖 fake MCP server 工具发现与调用、disabled/failed server 降级、状态脱敏、Web status 和 App service summary 测试。

### 4. LSP 自定义配置

目标：允许用户通过 `.alaric.toml` 自定义 LSP server 命令、参数和文件匹配规则，同时保留默认懒启动行为。

执行步骤：
- 扩展 config schema，支持 `[lsp.servers.<name>]` 的 command、args、extensions、enabled 等字段。
- 将配置注入 LSP Manager，优先使用项目配置，缺失时回退默认 server。
- 在 `/doctor` 和 Web Runtime 中显示自定义 server 来源、禁用原因和启动失败摘要。
- 增加解析测试、默认兼容测试、自定义扩展匹配测试和缺失命令降级测试。

### 5. Web 工作台继续增强

目标：在 Web v0.3 已完成基础工作台后，补齐更贴近真实开发任务的 Git diff、计划步骤和测试视图。

执行步骤：
- Git：新增真实工作树 diff 摘要接口或 status 字段，展示 unstaged / staged 文件和可浏览 diff 片段。
- Plan steps：把 Goal/plan 运行过程拆成 step event，前端展示当前步骤、完成步骤和失败点。
- Tests：优先支持 `go test -json` 解析，同时保留现有文本解析；预留 pytest / cargo test 扩展点。
- 前端增加对应面板和空态/失败态，避免只显示数字状态。
- 增加事件映射、API status、模板字符串和解析器测试；必要时用本地 Web smoke 检查布局。

## 2026-05-10 Five-item plan progress update

- Item 1 TUI `go vet` debt: completed and committed.
- Item 2 Goal Scheduler queue consumption: completed and committed.
- Item 3 MCP server runtime integration: completed and committed.
- Item 4 LSP custom configuration: completed and committed locally after verification.
- Item 5 Web workbench enhancement: next remaining item.

Item 4 delivery:
- `.alaric.toml` supports `[lsp.servers.<name>]` with command, args, language id, extensions, file patterns, and enabled state.
- LSP runtime merges project server definitions over defaults, keeps default fallback behavior, and supports disabling default servers by name.
- `/doctor` and Web `/api/status` expose per-server source, command, state, patterns, and error summaries.
- Verified with targeted package tests, full test suite, `go vet ./...`, and `git diff --check`.

## 2026-05-10 Five-item plan completion update

- Item 1 TUI `go vet` debt: completed and committed.
- Item 2 Goal Scheduler queue consumption: completed and committed.
- Item 3 MCP server runtime integration: completed and committed.
- Item 4 LSP custom configuration: completed and committed.
- Item 5 Web workbench enhancement: completed and ready to commit.

Item 5 delivery:
- Web status now exposes real Git worktree files with staged/worktree state and compact tracked-file diff snippets.
- The Goal inspector has a Steps panel fed by turn/tool/error/goal lifecycle events.
- Test summaries support both traditional `go test` text output and `go test -json` events.
- Verified with targeted Web tests, full test suite, `go vet ./...`, `git diff --check`, and HTTP smoke against `http://localhost:9876`.

Current planned five-item batch remaining work: none.

## 2026-05-10 Next stage execution update: Real Plan Steps / Checklist

Status: completed and ready to commit.

Execution plan completed:
- Goal model: persisted checklist items with pending/running/complete/failed/skipped/retrying lifecycle.
- Storage: Goal snapshots now carry step data through SQLite `steps_json`, including existing DB upgrade support.
- Commands: `/goal step add/start/done/fail/skip/retry` manages steps locally without invoking the harness.
- App services: Goal list/resume/status paths return shared step summaries and persist updates.
- Web: Steps panel now prioritizes persisted Goal steps and keeps runtime step events as supplementary activity.
- Tests: added coverage across `internal/goal`, `internal/db`, `internal/commands`, `internal/app`, and Web status/template behavior.

Verification completed:
- `go test -count=1 ./internal/goal ./internal/db ./internal/commands ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`

Remaining follow-up candidates:
- Add Web controls for creating/updating persisted steps directly from the Goal panel.
- Add automatic plan extraction from assistant-authored task plans into persisted Goal steps.
- Split steps into a normalized DB table if cross-goal querying or analytics becomes necessary.

## 2026-05-11 Follow-up execution update: Web Goal step controls

Status: completed and ready to commit.

Completed:
- Added `POST /api/goal/step` for Web-driven persisted step creation and lifecycle updates.
- Added Steps panel controls for adding steps and applying start/done/fail/skip/retry actions.
- Synced successful Web mutations back into the local status payload so Goal and Steps panels update immediately.
- Added Web handler and template marker tests.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`

Remaining follow-up candidates:
- Add automatic plan extraction from assistant-authored task plans into persisted Goal steps.
- Split steps into a normalized DB table if cross-goal querying or analytics becomes necessary.
- Replace the fail/skip prompt with an inline detail editor if Goal step editing becomes a common workflow.

## 2026-05-11 Web UX optimization plan

Status: first pass completed and ready to commit.

Execution order:
- Priority 1: fix blocking layout defects that users feel immediately after opening the app.
- Priority 2: remove obvious low-quality UI artifacts such as mojibake controls.
- Priority 3: reduce first-screen crowding without changing the underlying Web workbench feature set.
- Priority 4: verify the browser behavior directly, then lock the important CSS decisions with tests.

Completed in this pass:
- Sidebar/session scrolling: the sidebar, session list, chat, message list, inspector, and inspector body now have explicit flex/grid shrink boundaries and owned scroll areas.
- Mobile session view: the fixed mobile Sessions panel now preserves a scrollable list and no longer depends on page-level scrolling.
- Quick shortcuts: shortcut buttons are a single horizontal scroller instead of wrapping into extra rows.
- Three-column proportions: desktop and medium breakpoints now give more space to sessions and slightly less to the inspector.
- Inspector toggle: collapse/expand text uses ASCII `<` and `>` with an accessible label.
- Regression coverage: Web template tests now assert the scroll, quickbar, mobile, and toggle markers.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser smoke against `http://localhost:9876`, including scrolling the Sessions view down and back up.

Recommended next UX batch:
- Improve first-run empty states and shorten the welcome copy so the app feels more like a working console than a landing page.
- Replace prompt-based step fail/skip details with inline editing controls.
- Add user-facing visual states for loading, offline/reconnect, and long-running background Goal execution.

## 2026-05-11 Web command center execution update

Status: completed and ready to commit.

Completed:
- Added a global command center trigger in the Web header.
- Search now covers commands, sessions, active/recent/queued goals, Git status files, and runtime change records.
- Activation behavior:
  - Commands fill the chat prompt for review before running.
  - Sessions switch the active conversation.
  - Goals open the Goal inspector.
  - Git files open the Workspace/Git inspector.
  - Runtime changes open the Changes inspector and focus the related tool card when available.
- Added a mobile Goal tab so search navigation has a stable destination on narrow screens.
- Added template tests for the overlay, keyboard handling, search collectors, and inspector routing.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser smoke against `http://localhost:9876`, including searching `doctor` and `git`.

Recommended next UX batch:
- Replace prompt-based step fail/skip details with inline editing controls.
- Add user-facing visual states for loading, offline/reconnect, and long-running background Goal execution.
- Improve command center ranking with recency, command priority, and exact-prefix weighting across Chinese/English labels.

## 2026-05-11 DeepSeek V4 and workbench home execution update

Status: completed and ready to commit.

Completed:
- Configured DeepSeek credentials through local environment variable `DEEPSEEK_API_KEY`; no real key was written to tracked files.
- Switched project and built-in DeepSeek default model to `deepseek-v4-pro`.
- Restarted Web and confirmed `/api/status` reports DeepSeek V4.
- Ran a minimal provider smoke call and confirmed there was no 401 authentication failure.
- Replaced the empty welcome copy with a workbench status board for model, session, Git, Goal, diagnostics, and logs.
- Added bottom connection state feedback for online, running, offline, and error states.
- Added template tests for the new workbench and connection state UI.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser DOM/console smoke against `http://localhost:9876`.

Recommended next UX batch:
- No remaining items in this UX batch. Next recommended phase: end-to-end workflow hardening with real Goal runs, issue triage, and focused fixes from observed user workflows.

## 2026-05-11 Command center ranking execution update

Status: completed and ready to commit.

Completed:
- Replaced simple command center substring sorting with a weighted ranking model.
- Added exact, slash-insensitive command, prefix, compact-prefix, word-prefix, and contains match tiers.
- Added command priority weighting from `/api/status`.
- Added local-only activation recency via browser `localStorage`.
- Added timestamp recency for sessions, Goals, queued Goals, and runtime changes.
- Added template coverage for the new ranking helpers and weighted sort.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser smoke against `http://localhost:9876`, including `doctor` and `goal` searches.

Recommended next phase:
- The current UX batch is complete.
- Run real end-to-end development workflows through the Web UI, capture any friction or failures, then prioritize fixes from those observed issues.

## 2026-05-11 Main chat Goal status strip execution update

Status: completed and ready to commit.

Completed:
- Added a compact Goal status strip between the Web shortcut bar and message stream.
- The strip is hidden when idle and displays queued, running, paused, complete, and failed states when Goal activity exists.
- The strip reads existing scheduler and Goal data from `/api/status`, including `running_goal` and `queued_goals`.
- `goal_update` events refresh the strip so completion and failure remain visible in the main chat area.
- Clicking the strip opens the Goal inspector for detailed plan and step controls.
- Added template coverage for the strip DOM, render functions, state classes, and scheduler fields.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser smoke against `http://localhost:9876`.

Recommended next UX batch:
- Improve command center ranking with recency, command priority, and exact-prefix weighting across Chinese/English labels.

## 2026-05-11 Goal step inline detail editor execution update

Status: completed and ready to commit.

Completed:
- Replaced `Fail` / `Skip` browser prompts in the Web Steps panel with an inline detail editor.
- The editor opens inside the selected persisted step row and supports Apply, Cancel, Escape, and Ctrl/Cmd+Enter.
- Step editor state is cleared when restoring or clearing chat context.
- Added template coverage for the editor and a regression guard against reintroducing `window.prompt`.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- In-app browser smoke against `http://localhost:9876`.

Recommended next UX batch:
- Add richer long-running Goal feedback, including queued/running/completed state transitions in the main chat area.
- Improve command center ranking with recency, command priority, and exact-prefix weighting across Chinese/English labels.

## 2026-05-11 Chat UX comfort optimization plan

Goal: make the Web UI read like a focused chat product instead of a mixed runtime log, while keeping detailed execution data available in side panels.

### 1. Chat stream cleanup

Problem:
- `thinking`, turn markers, usage events, tool running/done events, and frequent Goal updates are appended into the main message stream.
- The conversation becomes visually noisy and routine runtime events interrupt the user's reading flow.

Execution steps:
1. Move live `thinking` output into a compact dock attached to the current assistant message.
2. Keep the dock collapsed by default and mark it complete when the assistant response or usage event finishes.
3. Stop adding routine `turn_start`, `turn_done`, and `usage` separators to the chat stream.
4. Keep permission cards and errors visible because they require user attention or explain failures.
5. Make normal tool cards collapsed by default; detailed input/output remains available on click and in the Inspector panels.
6. Show active Goal state through the existing Goal strip; only terminal or attention states should create a chat note.

Acceptance checks:
- Sending a message no longer places `Thinking...` as a separate block below the user message.
- Routine runtime events no longer create repeated divider rows in the chat stream.
- Permission and error states are still visible.

### 2. Scroll behavior

Problem:
- The current scroll helper always forces the message area to the bottom.
- When the user scrolls up to read history, any new runtime event pulls them away from the content they were reading.

Execution steps:
1. Track whether the user is currently pinned near the bottom of the message stream.
2. Auto-scroll only when pinned, or when the user sends a new message.
3. Add a compact "New updates" control when new output arrives while the user is reading older content.
4. Clicking the control jumps to the latest message and restores pinned scrolling.

Acceptance checks:
- New output keeps following the bottom when the user is already at the bottom.
- New output does not steal scroll position when the user has scrolled upward.
- The user has a visible way to return to the latest output.

### 3. Message typography and Markdown rhythm

Problem:
- Markdown lists are rendered as bare `li` nodes without a parent list, causing bullets to hug the left edge.
- Assistant content has no stable reading width and can feel uneven across screen sizes.

Execution steps:
1. Render simple Markdown bullet groups as valid `ul/li` blocks.
2. Add list spacing, indentation, and paragraph rhythm inside assistant messages.
3. Cap assistant message reading width on wide layouts while keeping mobile width flexible.
4. Keep user message bubbles compact and visually secondary to the assistant response.

Acceptance checks:
- Bulleted assistant messages no longer touch the viewport edge.
- Long assistant answers stay readable on desktop and do not overflow on mobile.

### 4. Header, quickbar, and mobile density

Problem:
- On narrow layouts the header badges, mobile nav, quickbar, and Goal strip stack too heavily.
- The chat viewport loses vertical space before the user reaches messages.

Execution steps:
1. Collapse the shortcut bar after the first message or when a non-empty session is loaded.
2. Keep shortcuts accessible through the command center and a compact shortcut entry.
3. Reduce mobile nav to primary destinations first, then route secondary panels through Status/Inspector.
4. Hide lower-priority header badges at narrower breakpoints and keep the status visible.

Acceptance checks:
- First screen has more room for messages.
- Command shortcuts remain reachable.
- Mobile header/nav no longer dominates the viewport.

### 5. Side panels and session comfort

Problem:
- Inspector panels are useful but visually dense.
- Sessions and runtime cards need stronger hierarchy for scanning.

Execution steps:
1. Group Runtime metrics into status, project, tools, and diagnostics clusters.
2. Reduce repeated borders where data is already grouped.
3. Improve session rows with stronger active/recent states and compact metadata.
4. Keep side panels independently scrollable and verify session list scrolling after changes.

Acceptance checks:
- Runtime and session panels are easier to scan.
- Side panel scrolling remains stable on desktop and mobile.

### Execution order

1. Implement chat stream cleanup.
2. Implement sticky scroll and the new updates control.
3. Fix Markdown/list typography.
4. Run Web template tests and browser smoke.
5. Update `docs/development-log.md`.
6. Commit the verified change set locally without pushing.

Current execution status:
- Completed steps 1-3 in the first implementation pass: chat stream cleanup, sticky scroll control, and message/list typography.
- Completed steps 4-5 in the second implementation pass: header/quickbar/mobile density and side panel/session hierarchy polish.
- Completed the first real workflow follow-up: DeepSeek credential inheritance was verified after Web restart, `/api/status` now exposes safe credential health, authentication errors are translated into actionable UI messages, and mobile Sessions scrolling was tightened.
- Completed the real workflow hardening follow-up: ran real Web Goal create, abort, step, and resume smoke checks; fixed permission card lifecycle feedback; removed duplicate Goal step rows; paused Goals on abort; and stopped intentional cancellation from appearing as runtime errors.
- Verification completed with `go test -count=1 ./internal/app`, `go test -count=1 ./...`, `go vet ./...`, `git diff --check`, API smoke, and in-app browser DOM/console smoke.
- Current status: no open item remains in this UX workflow batch. Next recommended phase is a broader product-surface pass for richer project/workspace features, not another fix for this batch.

## 2026-05-11 Product surface expansion execution update

Status: completed and ready to commit.

Completed:
- Added read-only Workspace tree and safe file preview APIs.
- Added browser-side Workspace search and preview panels.
- Added Git single-file diff API and Changes panel rendering.
- Routed Command Center file items to Workspace preview and Git items to diff preview.
- Added Goal filters and resume/inspect actions.
- Added Workbench Workspace and Tests summary tiles plus direct Workspace/Changes shortcuts.
- Hardened Workspace filtering so local config, runtime artifacts, binaries, logs, archives, external reference directories, and credential-looking files are not exposed.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including Workspace panel rendering, core project file visibility, filtered config/external directory visibility, and console error check.

Remaining product opportunities:
- Add project diagnostics history persistence beyond the current in-memory test/run summaries.
- Add richer Git actions later only after explicit permission and safety design; the current implementation is intentionally read-only.
- Add optional file open-in-editor integration if the desktop environment exposes a safe local action.

## 2026-05-11 Diagnostics and test history execution update

Status: completed and ready to commit.

Completed:
- Added in-memory Web history for recent `go test` runs and LSP diagnostics.
- Returned history through `/api/status.history`.
- Restored Tests panel entries from status history after browser refresh.
- Added recent diagnostic history to the Diagnostics panel.
- Updated Workbench Tests and Diagnostics tiles to summarize retained state.
- Added sanitization, truncation, and diagnostic deduplication before history is exposed.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including Status -> Diagnostics and console error check.

Remaining product opportunities:
- Git Review Center grouping and stats completed in the follow-up pass.
- Add collapsible Workspace tree behavior and match highlighting.
- Add Command Center category grouping and richer ranking.

## 2026-05-11 Git Review Center execution update

Status: completed and ready to commit.

Completed:
- Added grouped Git review metadata for staged, unstaged, untracked, and mixed files.
- Added added/removed line stats to Git summary and single-file diff responses.
- Added a Changes-panel Git Review summary and grouped file queue.
- Kept runtime Tool changes visible as a separate section under Git review.
- Preserved read-only behavior for Git review and diff inspection.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including Status -> Changes, grouped Git rows, diff opening, and console error check.

Remaining product opportunities:
- Workspace tree collapse/expand and match highlighting completed in the follow-up pass.
- Add Command Center category grouping and richer ranking.
- Add optional compare/filter controls for Git Review once read-only review workflows are stable.

## 2026-05-11 Workspace tree comfort execution update

Status: completed and ready to commit.

Completed:
- Added Expand and Collapse controls for the Workspace file tree.
- Preserved collapsed directory state while keeping file preview selection visible through ancestor expansion.
- Reworked Workspace search to render nested matches with ancestor context.
- Added inline match highlighting for Workspace search results.
- Kept Command Center indexing backed by the full flattened workspace list.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including Workspace Collapse, Expand, `web.go` search highlighting, and console error check.

Remaining product opportunities:
- Command Center category grouping and richer ranking completed in the follow-up pass.
- Add optional compare/filter controls for Git Review once read-only review workflows are stable.
- Consider project diagnostics history persistence beyond the current in-memory run summaries.

## 2026-05-11 Command Center grouping execution update

Status: completed and ready to commit.

Completed:
- Added Command Center grouped result headers for Commands, Goals, Changes, Files, Sessions, and Other.
- Added per-group result counts and row-level match labels.
- Added group-aware result ordering and per-group limits for balanced empty-query results.
- Preserved existing command priority, goal priority, updated-at, and recency ranking.
- Fixed the Command Center keyboard handler naming collision so keyboard navigation works reliably.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including grouped Command Center results, `git` search, ArrowDown navigation, Enter activation, and console error check.

Remaining product opportunities:
- Git Review compare/filter controls completed in the follow-up pass.
- Consider project diagnostics history persistence beyond the current in-memory run summaries.
- Add optional file open-in-editor integration if the desktop environment exposes a safe local action.

## 2026-05-11 Git Review filters execution update

Status: completed and ready to commit.

Completed:
- Added changed-file search in the Changes panel.
- Added Git Review filter chips for all, mixed, staged, unstaged, and untracked files.
- Extended `/api/git/diff` with read-only source selection for auto, worktree, staged, and untracked diffs.
- Added Git Diff source buttons that disable unavailable sources for the selected file.
- Added direct source shortcuts for mixed Git rows.
- Added regression coverage for source selection and invalid source rejection.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- In-app browser smoke against `http://localhost:9876`, including Status -> Changes, Git Review filters, Git Diff source controls, disabled unavailable sources, and console error check.

Remaining product opportunities:
- Project diagnostics and test history persistence completed in the follow-up pass.
- Add optional file open-in-editor integration if the desktop environment exposes a safe local action.
- Add deeper Git comparison views later only if the read-only UX needs it.

## 2026-05-11 Web history persistence execution update

Status: completed and ready to commit.

Completed:
- Added project-scoped local JSON persistence for Web test and diagnostic history.
- Reused the existing sanitized Web history shape and retention limits.
- Restored persisted history automatically when `/api/status` or history summary is read after Web restart.
- Added regression coverage for persistence, restart restoration, project isolation, and sanitized on-disk content.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- HTTP smoke against `http://localhost:9876`, including `/ping` and the `/api/status` history payload.
- In-app browser smoke against Status -> Diagnostics with zero console errors.

Remaining product opportunities:
- Workspace open-in-editor integration completed in the follow-up pass.
- Deeper read-only Git comparison views completed in the follow-up pass.

## 2026-05-11 Workspace open and Git compare execution update

Status: completed and ready to commit.

Completed:
- Added safe local Workspace file open endpoint and Preview `Open` control.
- Kept sensitive paths, binary files, oversized files, directories, and path escapes blocked before launch.
- Added `Z9_EDITOR` support while falling back to the OS file opener when no editor is configured.
- Added Git diff source availability metadata and a compare summary grid for worktree/staged/untracked review.
- Added regression coverage for open safety and Git compare metadata.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- HTTP smoke against `http://localhost:9876`, including `/ping`, `/api/workspace/open` blocked-path behavior, and `/api/git/diff` compare metadata.
- In-app browser smoke against Status -> Workspace and Status -> Changes with zero console errors.

Remaining product opportunities:
- No open planned product-surface items remain in the current batch.

## 2026-05-11 Web UI Chinese localization execution update

Status: completed and ready to commit.

Completed:
- Localized user-facing Web UI copy across header search, mobile navigation, sessions, chat composer, inspector tabs, runtime metrics, workspace tree/preview, Goal/Steps, Git Review/Changes, Diagnostics/Tests, logs, Command Center, permission cards, tool cards, thinking dock, and copy/expand controls.
- Preserved technical terms and identifiers where changing them would reduce clarity or risk behavior: `Git`, `Git Diff`, `LSP`, `MCP`, `API`, `Token`, `Goal`, slash commands, model/provider names, environment variables, file paths, and endpoint/code identifiers.
- Added display label helpers for common status, permission mode, sandbox level, command type/category, skill scope, Goal filter, Git group, and diff source values so runtime values remain stable while UI text is Chinese.
- Localized authentication failure and credential visibility messages while keeping safe technical labels such as `API Key`, `Web`, and environment variable names intact.
- Updated Web template tests to assert the localized labels and placeholders.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- Restarted local Web server at `http://localhost:9876`, confirmed `/ping`, `/api/status`, and served-page localized markers.
- Confirmed the Web process inherits `DEEPSEEK_API_KEY` from the local user environment and only reports safe credential metadata.

Remaining product opportunities:
- If multi-language support becomes a goal, extract the localized strings into a small i18n dictionary instead of keeping them inline in the embedded Web template.

## 2026-05-11 Web v0.4 Phase 1 detailed plan: Task launcher and templates

Status: completed and ready to commit.

Goal:
- Let users start common development tasks from the Web UI without remembering slash commands or manually writing structured prompts.
- Keep the action safe by filling the composer only; templates never auto-send.

Execution plan:
1. Composer task launcher
   - Add a compact horizontal task launcher above the chat composer.
   - Provide six first-batch task types: bug fix, feature work, UI optimization, test writing, code review, and documentation.
   - Keep the layout single-row and horizontally scrollable so it does not crowd mobile chat space.
2. Prompt templates
   - Define Chinese templates with structured fields and acceptance hints.
   - Preserve technical terms where useful, such as `Bug`, `UI`, `HTTP`, and slash commands.
   - Use append behavior when the composer already has content, separated by `---`, so user text is not overwritten.
3. Context injection
   - Add safe context lines for the currently selected workspace file, current Git diff/changed files, and current Goal.
   - Avoid including file contents, tool input, command output, environment values, or secrets.
4. Command Center integration
   - Add task templates as a first-class Command Center result group.
   - Support search aliases such as `bug`, `fix`, `UI`, `测试`, `审查`, and `文档`.
   - Activating a task result fills the composer and closes Command Center without sending.
5. Regression coverage and verification
   - Add Web template marker tests for launcher DOM, template catalog, context helpers, append behavior, and Command Center routing.
   - Run targeted Web tests, full Go tests, vet, diff whitespace check, HTTP smoke, and diff secret scan.

Completed:
- Added `taskLauncher` to the Web chat surface with six Chinese task chips.
- Added `taskTemplates`, template lookup/rendering, safe context extraction, append-only fill behavior, and no-auto-send routing.
- Added Command Center `任务模板` grouping and activation support.
- Updated Web template tests for the new launcher and routing markers.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like and direct credential assignment patterns.
- JavaScript parse smoke for the embedded Web script.
- Restarted local Web server at `http://localhost:9876` and confirmed `/ping`, served task template markers, and safe credential metadata from `/api/status`.

## 2026-05-11 Web v0.4 Phase 2 detailed plan: Plan extraction to Goal Steps

Status: completed and ready to commit.

Goal:
- Let users turn assistant-authored plans and checklists into persisted Goal Steps from the chat surface.
- Keep extraction explicit and user-triggered; assistant messages never auto-create steps.

Execution plan:
1. Candidate detection
   - Detect numbered items, Markdown checkboxes, bullet items, and common Chinese step/task prefixes in assistant text.
   - Ignore headings and fenced code blocks.
   - Require at least two useful candidates to avoid noisy single-line suggestions.
2. Normalization and duplicate control
   - Strip list markers and step/task prefixes before persisting titles.
   - Normalize title keys for case, spacing, and punctuation.
   - Skip candidates already present in the current Goal's persisted steps.
3. Message-level action UI
   - Add a compact `提取步骤` action under assistant messages that contain candidates.
   - Disable the action while streaming and only expose it after the assistant block is complete.
   - Show `无新步骤` when all candidates already exist, and show a clear no-Goal status when no writable Goal is active.
4. Persist to Goal Steps
   - Reuse the existing `/api/goal/step` endpoint with `action:add`.
   - Submit extracted titles sequentially to preserve order and avoid request bursts.
   - Refresh Goal and Steps panels after each persisted response.
5. Regression and smoke
   - Add Web template marker coverage for extraction functions, dataset guards, action UI, callback-driven persistence, and non-auto-send behavior.
   - Verify with targeted Web tests, full Go tests, vet, whitespace check, JavaScript parse smoke, HTTP smoke, and diff secret scan.

Completed:
- Added raw assistant message preservation so extraction uses Markdown source instead of rendered HTML.
- Added conservative plan/checklist extraction, title normalization, duplicate filtering, and extraction hashes.
- Added message-level `提取步骤` / `无新步骤` UI with in-progress and completed feedback.
- Wired extraction to the existing Goal Step persistence flow and kept the right-side Steps panel synchronized.
- Added Web template marker coverage for the Phase 2 behavior.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- JavaScript parse smoke for the embedded Web script.

## 2026-05-12 Web v0.9 Phase 5 detailed plan: Workspace declutter and empty-state consistency

Status: completed and ready to commit.

Goal:
- Make the Web workspace feel calmer without removing core functionality.
- Keep the obvious session controls added in the prior UX hotfix.
- Reduce first-screen and Inspector copy density so users can find the next action faster.

Execution plan:
1. Chat top density
   - Preserve the explicit `新建会话`, `会话列表`, `搜索`, and `清空当前` controls.
   - Keep task templates visible only before the session has chat content.
   - Recompute starter visibility after status events, session restore, runtime render, quickbar toggles, and clear-session reset.
2. Empty state simplification
   - Replace the dense 9-tile welcome board with 3 compact groups.
   - Keep legacy status IDs such as `welModel`, `welGit`, `welDiag`, and `welCredentials` so existing refresh logic remains stable.
   - Limit welcome actions to `优化 UI`, `工作区`, and `运行检查`.
3. Inspector summary polish
   - Shorten each panel summary body to one compact sentence.
   - Reduce panel summary padding and action button weight.
   - Clamp long summary text to keep the panel header from dominating the Inspector.
4. Mobile polish
   - Stack welcome actions on narrow screens.
   - Confirm the welcome state does not create horizontal overflow on mobile.
5. Regression and smoke
   - Extend Web marker tests for simplified welcome state and compact starter behavior.
   - Verify with JS parse, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser automation, and diff/staged secret scans.

Completed:
- Simplified the welcome state to 3 status groups and 3 action buttons.
- Added compact starter behavior through `shouldCompactStarter` and `updateStarterState`.
- Shortened Inspector summary text and reduced its visual weight.
- Preserved empty-session task template access and restored it after clear-session reset.
- Added regression markers for welcome structure and starter compaction.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app -run "TestChatPage(ContainsEnhancedToolTimelineUI|LayoutCSSSupportsScrollablePanels|WorkbenchWelcomeMarkers|TaskLauncherMarkers|DraftSourceMarkers)"`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served page markers, and safe `/api/status`.
- Browser automation with bundled Playwright for desktop/mobile overflow and console-error checks.

## 2026-05-12 Web v0.9 Phase 6 recommended plan: Visual consistency and focus usability audit

Status: planned.

Goal:
- Move from isolated UX fixes to a full interaction pass across the Web workspace.
- Catch remaining small issues in spacing, keyboard focus, scroll containment, and action discoverability before adding more product surface.

Execution plan:
1. Visual consistency audit
   - Review chat, sidebar, Inspector, command center, workspace, changes, diagnostics, and composer surfaces as one system.
   - Normalize repeated button sizes, panel paddings, empty states, status pills, and action group spacing.
2. Keyboard and focus usability
   - Verify Command Center, composer, session controls, Inspector actions, and workspace search have predictable focus return.
   - Add or adjust focus styles where mouse-only affordances still exist.
3. Scroll containment and small screens
   - Re-check sidebar, chat, Inspector, workspace tree, diff viewer, and overlays at desktop, tablet, and mobile widths.
   - Ensure no critical control is hidden behind fixed bars or unreachable nested scroll areas.
4. User-facing wording
   - Scan non-professional UI text for consistent Chinese wording.
   - Keep developer terms only where they are accurate and useful.
5. Verification
   - Add focused marker or behavioral tests for any changed contract.
   - Run JS parse, targeted Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser automation, and secret scans.

## 2026-05-12 Web v0.9 Phase 4 detailed plan: Mobile density and long-session navigation polish

Status: completed and ready to commit.

Goal:
- Improve the daily-use feel of the Web UI on small screens and long-running sessions.
- Make long chat history and long session lists easier to navigate without adding backend scope.
- Preserve the existing chat, inspector, command, and Goal workflows.

Execution plan:
1. Mobile density
   - Reduce mobile header/nav/tool/input vertical pressure.
   - Tighten quickbar, starter chips, composer, panel summary, and status-section spacing.
   - Keep sidebar, chat, and inspector panels scroll-contained.
2. Long chat navigation
   - Add a small top/bottom scroll tool group near the chat viewport controls.
   - Show it only when the message area has meaningful scroll depth and the user is away from the top.
   - Keep the new-content pill for unpinned incoming content and preserve jump-to-latest focus behavior.
3. Session navigation
   - Strengthen active-session styling.
   - Keep the active session scrolled into view after rerendering and after opening mobile session view.
   - Reduce mobile session-tools height so the list remains usable.
4. Inspector/status small-screen polish
   - Tighten inspector top bar, panel summary, and section padding on narrow screens.
   - Avoid changing backend status payloads or panel data models.
5. Regression and smoke
   - Add Web template markers for the scroll tools, scroll helpers, active-session auto-positioning, and mobile density overrides.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, HTTP smoke, browser smoke, whitespace check, and secret scans.

Completed:
- Added `scrollTools` with `顶部` and `底部` actions.
- Added `scrollMetrics`, `updateScrollTools`, `jumpToTop`, and active-session auto-positioning.
- Tightened mobile CSS for header/nav/session tools/quickbar/starter/messages/inspector/composer.
- Strengthened `.si.active` visual feedback.
- Updated `TestChatPageLayoutCSSSupportsScrollablePanels` marker coverage.

Verification completed:
- `node - <embedded Web script parse smoke>`
- `go test -count=1 ./internal/app -run "TestChatPage(LayoutCSSSupportsScrollablePanels|DraftSourceMarkers|TaskLauncherMarkers)"`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, `/`, and `/api/status`.
- In-app browser smoke for page reload, required nodes, and console errors.

Secret handling:
- No real API key, token, password, bearer value, or private value was written to tracked files.
- Credential notes remain limited to environment variable names only.

Current position:
- Web v0.9 Phase 4 is complete for mobile density and long-session navigation polish.
- Recommended next stage: Web v0.9 Phase 5, inspector panel detail polish and empty-state consistency.

## 2026-05-12 Web v0.9 UX hotfix plan: Session entry clarity and chat header declutter

Status: completed and ready to commit.

Goal:
- Make the most common session actions discoverable without requiring sidebar hunting or slash-command knowledge.
- Reduce the clutter the user sees at the top of the chat while preserving quick access to search and command workflows.

Execution plan:
1. Primary session bar
   - Add a persistent chat-level session bar.
   - Show current session title and local/remote message counts.
   - Add explicit `新建会话`, `会话列表`, `搜索`, and `清空当前` actions.
2. Clear-session safety
   - Add a two-click confirmation state for `清空当前`.
   - Reuse the existing `/api/start` `/clear` command path so backend behavior stays consistent.
   - Disable clearing while a run is active or when the session is already empty.
3. Header declutter
   - Keep Command Center available from the session bar and header search.
   - Hide the quick action strip after chat content exists so it does not compete with session controls.
4. Mobile behavior
   - Make `会话列表` switch to the mobile session view on narrow screens.
   - Keep the session bar horizontally scrollable instead of wrapping into the message area.
5. Regression and smoke
   - Add Web template markers for the session bar, clear-session helper, and mobile density.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, HTTP smoke, browser smoke, whitespace check, and secret scans.

Completed:
- Added the `sessionBar` UI and direct text buttons for session actions.
- Added `renderSessionBar`, `openSessionList`, `resetClearSessionConfirm`, and `requestClearCurrentSession`.
- Wired `清空当前` through the existing `/clear` command over `/api/start`.
- Updated quickbar compaction to hide the extra shortcut strip after chat content exists.
- Added marker coverage for the new session controls.

Verification completed:
- `node - <embedded Web script parse smoke>`
- `go test -count=1 ./internal/app -run "TestChatPage(ContainsEnhancedToolTimelineUI|LayoutCSSSupportsScrollablePanels|DraftSourceMarkers|TaskLauncherMarkers)"`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, `/`, `/api/status`, and `/clear` poll event.
- In-app browser smoke for the visible session controls and console errors.

Secret handling:
- No real API key, token, password, bearer value, or private value was written to tracked files.

Current position:
- The session discovery hotfix is complete.
- Recommended next stage: Web v0.9 Phase 5, inspector panel detail polish and empty-state consistency, with another small visual review of the new session bar after use.

## 2026-05-11 Web v0.8 Phase 1 detailed plan: Delivery check panel

Status: completed and ready to commit.

Goal:
- Start the Web v0.8 delivery loop by making the Changes panel answer one question quickly: is the current working tree ready to hand off?
- Summarize risk, test, documentation, and Git state before the user opens individual diffs.
- Keep this phase read-only and browser-side; do not add staging or commit side effects yet.

Execution plan:
1. Delivery check model
   - Add a browser-side `gitDeliveryCheck` calculation from existing safe metadata.
   - Use Git file count, risk hints, untracked files, mixed staged state, truncated/redacted metadata, latest test summary, and documentation-change presence.
   - Return one of `可提交`, `需要复查`, `高风险，建议先处理`, or `无变更`.
2. Changes panel UI
   - Add a `交付检查` card between Git summary and Git filters.
   - Show compact metrics: changed files, visible files, high/medium risk count, untracked files, latest test, and documentation-record status.
   - Show concise notes for blockers and warnings.
3. State refresh integration
   - Re-render the delivery card when Git status, filters, or test summaries change.
   - Keep the existing Git summary, filters, change grouping, and Diff workbench behavior unchanged.
4. Regression and smoke
   - Extend Web template marker coverage for the delivery check container, helper functions, metrics, and conclusion label.
   - Verify with JavaScript parse smoke, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Added `gitDeliveryCheck`, `renderGitDeliveryCheck`, `latestDeliveryTest`, `deliveryTestLabel`, and `deliveryDocsChanged`.
- Added the `gitDeliveryCheck` card to the Changes panel.
- Added delivery metrics and conclusion styling for clean, warning, and blocker states.
- Updated test-summary recording so the delivery check refreshes after a new test run.
- Extended Web template marker coverage for the new delivery panel.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`

Remaining Web v0.8 work:
- Phase 2: add verification task shortcuts that generate safe run/check prompts.
- Phase 3: add a staged-file candidate view after the confirmation UX is strong enough.

## 2026-05-11 Web v0.8 Phase 2 detailed plan: Verification task shortcuts

Status: completed and ready to commit.

Goal:
- Turn the delivery check panel from a passive readiness view into a guided pre-delivery validation entry point.
- Let users quickly ask Z9 to run the right verification task without memorizing commands or manually restating current Git risk context.
- Keep the workflow explicit and safe: shortcut actions fill the composer only and never auto-run commands or auto-send messages.

Execution plan:
1. Validation task model
   - Add a browser-side list of delivery validation tasks for app tests, full tests, `go vet`, whitespace checks, and sensitive-value scans.
   - Store only safe labels and suggested commands or scan descriptions.
   - Avoid embedding raw diff contents, tool output, or private values in shortcut metadata.
2. Prompt drafting
   - Generate a compact Chinese validation prompt from the delivery check result, changed-file count, risk totals, untracked count, latest test label, changed file paths, and delivery notes.
   - Include per-task requirements, especially for sensitive-value scans: scan diff and staged diff only, do not output real secret values, and stop before committing if suspicious values are found.
   - Pass the generated prompt through the existing client-side safe text sanitizer.
3. Delivery card UX
   - Add validation shortcut buttons below the existing delivery check notes.
   - Keep each action fill-only through `fillReviewSuggestion`; do not call `doSend`, shell APIs, staging, or commit actions.
   - Use compact wrapping buttons so the card remains readable on narrow layouts.
4. Regression and safety
   - Extend Web template marker coverage for the new helpers, action container, labels, and fill-only behavior.
   - Verify with JavaScript parse smoke, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Added `deliveryValidationActions`, `deliveryValidationPrompt`, and `draftDeliveryValidation`.
- Added fill-only validation shortcuts to the `交付检查` card: `应用测试`, `全量测试`, `go vet`, `空白检查`, and `敏感扫描`.
- Validation prompts now include current delivery conclusion, risk counts, untracked count, latest test status, changed-file metadata, and delivery notes.
- Sensitive scan prompts explicitly forbid printing real secret values and require stopping before commit if API Key, token, password, or bearer-like values are found.
- Extended Web template marker coverage for the new validation shortcut helpers and UI markers.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served Web markers, and safe `/api/status`.
- In-app browser smoke for the Changes panel validation shortcuts.
- Diff and staged secret scans for key-like `sk-...`, bearer-token, and direct credential assignment patterns.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Validation shortcuts are prompt drafts only and use safe Git/test metadata instead of raw diff content.

Current position:
- Web v0.8 Phase 2 is complete for delivery validation task shortcuts.
- Remaining Web v0.8 work: staged-file candidate review after stronger confirmation UX.

## 2026-05-11 Web v0.8 Phase 3 detailed plan: Staged candidate review

Status: completed and ready to commit.

Goal:
- Make the Changes panel explain what would enter the next commit and what remains outside it.
- Reduce confusion around mixed staged/worktree files, untracked files, missing test evidence, and missing documentation records.
- Keep the workflow review-first: no automatic staging, unstaging, committing, command execution, or message sending.

Execution plan:
1. Candidate model
   - Add a browser-side candidate review derived from safe Git metadata.
   - Count files that will enter the next commit from staged metadata.
   - Count mixed, untracked, and unstaged worktree changes as not included or needing confirmation.
   - Evaluate candidate risk, truncation, redaction, latest test status, and documentation presence from safe metadata only.
2. Changes panel card
   - Add a `候选提交` card below the delivery check.
   - Show compact metrics for files entering commit, files not included, mixed files, untracked files, candidate risk, and latest test status.
   - Show two short file lists: `会进入提交` and `未纳入/需确认`.
3. Fill-only review actions
   - Add shortcut actions for candidate review, excluded-change review, pre-commit checklist generation, and commit-message draft generation.
   - Keep all actions fill-only through `fillReviewSuggestion`.
   - Avoid raw diff content in prompts and drafts.
4. Regression and safety
   - Extend Web template marker coverage for the candidate model, card, actions, and fill-only behavior.
   - Verify with JavaScript parse smoke, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Added `gitCandidateReview`, `renderGitCandidateReview`, candidate prompt helpers, and candidate commit draft formatting.
- Added the `候选提交` card to the Changes panel below `交付检查`.
- Added separate `会进入提交` and `未纳入/需确认` sections for staged vs. outside-worktree changes.
- Added fill-only actions: `审查候选提交`, `检查未纳入`, `提交前清单`, and `提交说明草稿`.
- Extended Web template marker coverage for the new candidate review flow.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served candidate review markers, and safe `/api/status`.
- In-app browser smoke for the Changes panel candidate card and fill-only actions.
- Diff and staged secret scans for key-like, bearer-like, and direct credential assignment patterns.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Candidate review prompts and drafts use safe Git/test metadata only and do not copy raw diff content.

Current position:
- Web v0.8 Phase 3 is complete for staged candidate review.
- Recommended next stage: explicit confirmation UX for staging/unstaging actions, or a broader frontend usability pass if we want to avoid write-side Git controls for now.

## 2026-05-12 Web v0.9 Phase 1 detailed plan: Inspector information architecture

Status: completed and ready to commit.

Goal:
- Start the broader usability pass by making the right-side Inspector easier to understand before adding more features.
- Give every major panel a consistent "where am I, what matters, what can I do next" summary.
- Keep this phase presentation-only: no backend behavior changes and no new write-side Git operations.

Execution plan:
1. Navigation order
   - Keep high-frequency panels first: `运行`, `工作区`, `变更`, `Goal`, `复盘`.
   - Move support panels after the primary workflow: `诊断`, `命令`.
   - Preserve existing tab ids and panel ids so deep links and existing code paths still work.
2. Unified panel summary
   - Add a compact summary block at the top of the Inspector body.
   - Show panel title, status pill, short context text, and one or two recommended actions.
   - Derive summary from safe runtime metadata already present in the browser.
3. Recommended actions
   - Runtime: refresh status and open command center.
   - Workspace: refresh files and focus content search.
   - Changes: draft candidate review and validation task prompts.
   - Goal: focus step creation and open command center.
   - Review: focus review search or return to Goal.
   - Diagnostics: refresh status or draft app-test validation.
   - Commands: focus command search or open command center.
4. Regression and safety
   - Extend Web template marker coverage for the panel summary helpers, container ids, tab order markers, and action dispatch.
   - Verify with JavaScript parse smoke, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Reordered Inspector tabs so the primary workflow reads `运行 / 工作区 / 变更 / Goal / 复盘 / 诊断 / 命令`.
- Added `panelSummary` with title, status, context, and action slots.
- Added `inspectorPanelSummary`, `renderPanelSummary`, `runPanelSummaryAction`, and `focusElementById`.
- Wired summary refresh into status/render/layout updates.
- Added marker coverage for the summary UI and action dispatch.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served panel summary markers, and safe `/api/status`.
- In-app browser smoke for the Inspector summary across primary tabs and summary actions.
- Diff and staged secret scans for key-like, bearer-like, and direct credential assignment patterns.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- The summary block uses safe runtime/Git/test metadata only.

Current position:
- Web v0.9 Phase 1 is complete for Inspector information architecture.
- Recommended next stage: Web v0.9 Phase 2, chat main-flow readability and draft-source clarity.

## 2026-05-12 Web v0.9 Phase 2 detailed plan: Chat main-flow readability and draft-source clarity

Status: completed and ready to commit.

Goal:
- Make the center chat flow easier to scan during long work sessions.
- Make every generated/prefilled composer draft explain where it came from and whether the user edited it.
- Preserve the safe fill-only workflow: shortcut actions never auto-send, auto-run commands, stage files, commit, or push.

Execution plan:
1. Message hierarchy
   - Add compact role headers for user and assistant messages.
   - Show assistant streaming state as `生成中`.
   - Mark finished assistant messages as `完成`.
   - Preserve the existing thinking dock, Markdown rendering, and message-level plan extraction.
2. Draft-source strip
   - Add a `draftSource` strip above the composer with kind, title, note, and clear action.
   - Support sources from task templates, command fills, review suggestions, validation drafts, candidate-review drafts, and Goal Step prompts.
   - Keep source text short enough for mobile and desktop layouts.
3. Edited-state and cleanup
   - Track the original draft text and mark the strip as edited when the composer differs.
   - Clear draft-source state after sending.
   - Clear draft-source state when restoring a session, clearing chat, or deleting composer content.
4. Regression and safety
   - Extend Web template marker tests for message headers, draft-source markup, helper functions, source registrations, edited-state text, and send cleanup.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, whitespace check, browser smoke, and diff/staged secret scans.

Completed:
- Added message headers with role and status labels for user/assistant blocks.
- Added `draftSource` UI above the composer and responsive styling for narrow layouts.
- Added `setDraftSource`, `clearDraftSource`, `onComposerInput`, and `renderDraftSource`.
- Wired all existing fill-only draft paths into the same visible draft-source model.
- Cleared draft-source metadata on send, chat clear, session restore, and empty composer input.
- Added Web marker coverage for the new chat readability and draft-source behavior.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- Focused Web marker tests for chat comfort, draft source, task starter, Goal Step execution, and Run Review panels.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Restarted local Web server at `http://localhost:9876`.
- HTTP smoke confirmed `/ping`, served Phase 2 markers, and safe `/api/status`.
- In-app browser smoke confirmed the `优化 UI` task template shows the draft-source strip, manual edits show the edited warning, and console errors remain `0`.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- The new UI uses local browser state and safe source labels only.

Current position:
- Web v0.9 Phase 2 is complete for chat main-flow readability and draft-source clarity.
- Recommended next stage: Web v0.9 Phase 3, composer workflow guardrails and command safety affordances.

## 2026-05-12 Web v0.9 Phase 3 detailed plan: Composer workflow guardrails and command safety affordances

Status: completed and ready to commit.

Goal:
- Make the send area explain what will happen before the user clicks send.
- Prevent command shortcuts and command panel actions from silently entering a running state.
- Preserve explicit user control for context-changing commands and Goal Step execution metadata.

Execution plan:
1. Intent row
   - Add a compact `composerIntent` row above the textarea.
   - Classify composer content as ordinary message, command, draft, appended draft, or Goal Step draft.
   - Change the send button label based on the current intent.
2. Command confirmation
   - Add `commandConfirm` inline confirmation for guarded commands.
   - Treat `/clear` and `/compact` as guarded because they change conversation context.
   - Keep safer commands descriptive without requiring extra confirmation.
3. Fill-only command preparation
   - Change the command panel's run affordance into `准备`.
   - Make `runCmd` fill the composer and show status without calling `doSend`.
   - Make legacy quick-send helper `qs` fill the composer rather than auto-send.
4. Draft and metadata cleanup
   - Mark appended drafts when filling behind existing text.
   - Add a clear-input action near the draft source strip.
   - When clearing a Goal Step draft source, also clear pending Goal Step metadata.
5. Regression and safety
   - Extend Web marker tests for intent UI, confirmation UI, command guardrails, appended draft labels, and no-auto-send markers.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Added `composerIntent`, `commandConfirm`, `runHint`, and clear-input controls.
- Added `commandDescription`, `composerIntent`, `updateComposerIntent`, `renderCommandConfirm`, `confirmCommandIntent`, and `renderRunHint`.
- Guarded `/clear` and `/compact` with inline confirmation.
- Reworked command preparation so command panel actions fill the composer without auto-sending.
- Added appended-draft styling and source copy.
- Cleared hidden Goal Step metadata when the Goal Step draft source is cleared.
- Added Web marker coverage for Phase 3 behavior.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- Focused Web marker tests for draft source, task launcher, Goal Step execution, Command Center, and ranking markers.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Restarted local Web server at `http://localhost:9876`.
- HTTP smoke confirmed `/ping`, served Phase 3 markers, and safe `/api/status`.
- In-app browser smoke confirmed `/clear` requires confirmation, appended task templates are labeled `追加草稿`, command preparation does not auto-send, and console errors remain `0`.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Command guardrails use safe command names and local UI state only.

Current position:
- Web v0.9 Phase 3 is complete for composer workflow guardrails and command safety affordances.
- Recommended next stage: Web v0.9 Phase 4, mobile density and long-session navigation polish.

## 2026-05-11 Web v0.7 Phase 2 detailed plan: Changes pre-delivery self-review

Status: completed and ready to commit.

Goal:
- Move the Changes workbench from "can inspect a diff" toward "can prepare a safe delivery".
- Surface browser-side risk hints before the user asks the model to review a change.
- Generate commit-message drafts from safe Git metadata only, without copying raw diff text or secrets.

Execution plan:
1. Diff risk hints
   - Add a browser-side risk classifier for the currently selected Git Diff.
   - Use safe metadata only: path, source, added/removed line counts, truncation, redaction, staged state, and file group.
   - Highlight high-impact paths such as `internal/`, `cmd/`, provider, MCP, sandbox, permission, hook, config, and credential-adjacent files.
2. Changes list visibility
   - Add medium/high risk badges to Git change rows.
   - Keep the existing group badges, saved-file marker, filtering, and active-row behavior unchanged.
3. Review toolbar improvement
   - Show the selected Diff risk level and concise reasons under the existing summary.
   - Include risk details in the generated review prompt.
   - Keep all actions fill-only or copy-only; no action auto-sends a prompt.
4. Commit draft support
   - Add `复制提交说明` and `生成提交草稿` actions to the Diff toolbar.
   - Build a concise commit subject and body from changed file metadata, branch, current Diff summary, risk conclusion, and pre-commit checklist.
   - Redact secret-like text through the existing client-safe redaction path.
5. Regression and smoke
   - Extend Web template marker coverage for risk helpers, risk UI, and commit-draft actions.
   - Verify with JavaScript parse smoke, focused Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

Completed:
- Added `gitDiffRiskInfo`, `gitDiffRiskLabel`, and `gitDiffRiskText`.
- Added Diff risk display with low/medium/high labels and concise reasons.
- Added medium/high risk badges to Git change rows.
- Added `formatGitCommitDraft`, `gitCommitSubject`, changed-file collection helpers, and `draftGitCommitMessage`.
- Added Diff toolbar actions for `复制提交说明` and `生成提交草稿`.
- Updated review prompt generation so risk signals are included before the checklist.
- Updated Web marker coverage for the new self-review and commit-draft UI.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`

Remaining product opportunities:
- Add direct staged/unstaged batch actions only after a stronger permission and confirmation UX exists.
- Add a dedicated "release checklist" panel later if users want cross-file delivery gating beyond per-diff hints.

## 2026-05-11 Web v0.7 Phase 1 detailed plan: Changes review workbench

Status: completed and ready to commit.

Goal:
- Upgrade the Changes panel from passive diff viewing into a practical review workbench.
- Keep raw diff viewing in the existing Git Diff panel while adding safe metadata summaries and action shortcuts.
- Make the edit-review loop faster: saved files should be easy to identify, reopen, summarize, refresh, and turn into a review prompt.

Execution plan:
1. Saved-file visibility
   - Mark the most recently browser-saved file in the Git change list.
   - Keep existing grouping and filtering behavior intact.
2. Diff review toolbar
   - Add `回到编辑`, `复制路径`, `复制摘要`, `刷新 Diff`, and `生成审查提示` actions above the current diff.
   - Reuse existing Workspace preview/edit and Git diff APIs instead of adding backend scope.
3. Safe summary and prompt drafting
   - Generate a browser-side summary from path, source, line counts, additions, removals, redaction, and truncation metadata.
   - Draft a review prompt into the chat composer without auto-sending.
   - Avoid copying raw diff content into the prompt so secret-handling stays conservative.
4. Regression and smoke
   - Extend Web template marker coverage for the new toolbar, summary, prompt, and saved-file marker.
   - Verify with JavaScript parse, focused/full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and safety scans.

Completed so far:
- Added saved-file marker rendering in Git change rows.
- Added Diff review toolbar and summary block.
- Added copy path, copy summary, refresh, back-to-edit, and review-prompt draft actions.
- Extended Web marker coverage for the Changes workbench controls.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served Changes review markers, and safe `/api/status`.
- In-app browser smoke for Changes list, Git Diff panel, review toolbar, summary, and console errors.

## 2026-05-11 Web v0.6 Phase 3 detailed plan: Saved-file diff review loop

Status: completed and ready to commit.

Goal:
- Close the browser editing loop after Phase 2 by making saved file changes immediately reviewable.
- Keep the Workspace preview as the editing surface and the Changes panel as the verification surface.
- Avoid adding backend scope; reuse existing Git diff and status endpoints.

Execution plan:
1. Save lifecycle state
   - Track the most recently saved workspace path in the browser.
   - Clear that state when a new edit begins or is canceled.
2. Post-save refresh
   - Refresh Workspace metadata after a successful save.
   - Refresh runtime/Git status so the Changes panel can pick up the new dirty file.
3. Review action
   - Add a `查看变更` action beside the saved file preview.
   - Route the action to the existing Git Diff panel with automatic source selection.
   - Keep inline status feedback while opening the diff.
4. Regression coverage
   - Extend Web template markers for saved-path state, post-save status refresh, review action, and diff routing.
5. Verification and delivery
   - Run embedded JavaScript parse, targeted Web tests, full Go tests, vet, diff whitespace check, HTTP smoke, browser smoke, and safety scans.

Completed so far:
- Added browser-side saved-path state.
- Save success now refreshes Git/status data and keeps a post-save review affordance.
- Added `openWorkspaceSavedDiff` to jump from Workspace preview to Changes/Git Diff.
- Added Web marker coverage for the new save-to-diff flow.
- Fixed an MCP client process lifetime issue uncovered by full verification.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./internal/mcp`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served save-to-diff markers, and safe `/api/status`.
- In-app browser smoke for Workspace preview, Changes panel, Diff controls, and console errors.

## 2026-05-11 Web v0.6 Phase 2 detailed plan: Workspace safe edit and save

Status: completed and ready to commit.

Goal:
- Turn the Workspace preview from read-only inspection into a practical small-file editing surface.
- Avoid overwriting external changes by tying every browser save to the previewed file hash.
- Keep the browser path conservative for credential-looking files and redacted previews.

Execution plan:
1. Backend save contract
   - Add `/api/workspace/save` for POST-only text saves.
   - Require `base_hash` from the preview response before writing.
   - Return updated file hash, size, path, message, and structured errors.
2. Workspace safety boundaries
   - Reuse the existing safe path normalization and blocked-name rules.
   - Reject directories, blocked config paths, binary files, and oversized files.
   - Reject browser saves when current content or submitted content looks credential-like.
3. Preview metadata
   - Add content hash, editable content, `can_edit`, and a blocked reason to `/api/workspace/file`.
   - Allow Web editing only when the preview is not redacted and not truncated.
4. Frontend editor flow
   - Add `编辑`, `保存`, and `取消` controls to Workspace preview.
   - Render an in-panel textarea only while editing.
   - Keep `打开` available for local editor handoff.
   - Show conflict or blocked-save feedback inline without discarding the draft.
5. Regression and delivery
   - Cover successful save, stale hash conflict, blocked `.env`, path escape, and credential-looking content rejection.
   - Extend Web marker coverage for editor state, save endpoint, and controls.
   - Run focused and full checks, HTTP smoke, in-app browser smoke, diff/staged safety scans, then commit.

Completed:
- Added safe save models and `/api/workspace/save`.
- Added file preview hash and editability metadata.
- Added Workspace browser edit state, textarea editor, save/cancel actions, and status feedback.
- Added save regression tests and frontend marker coverage.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- HTTP smoke for `/ping`, served editor markers, safe `/api/status`, preview hash, and stale-save conflict.
- In-app browser smoke for Workspace search, safe edit entry, save/cancel controls, and console errors.
- Diff safety scan for key-like, bearer-like, and direct credential assignment patterns.

## 2026-05-11 Web v0.5 Phase 2 detailed plan: Run Review panel and next-step suggestions

Status: completed and ready to commit.

Goal:
- Make Step Run review history available from a dedicated right-side Inspector panel instead of only inside the current Step row.
- Let the user turn a completed, failed, or canceled Step Run review into a safe next action without manually rewriting context.
- Keep all suggestion actions fill-only; they never auto-send a model request.

Execution plan:
1. Dedicated Run Review panel
   - Add a `复盘` Inspector tab and a `运行复盘` list.
   - Render recent Step Run review records with status, Goal/Step metadata, changed-file/test summary, and error summary.
   - Support selecting a review and locating the related Goal Step.
2. Review navigation
   - Keep `查看变更` and `查看测试` actions available from review rows.
   - Reuse existing tool-card focus behavior instead of duplicating diff/test rendering.
   - Preserve the selected review highlight while the review list updates.
3. Next-step suggestion chips
   - Add context-aware chips: `继续下一个步骤`, `重试失败步骤`, `补充测试`, `做代码审查`, and `更新文档`.
   - For retry/continue, reuse the existing Goal Step execution prompt path when a matching Step exists.
   - For tests/review/docs, fill a Chinese prompt with safe metadata only.
4. Command Center integration
   - Index recent Step Run reviews as searchable `复盘` items.
   - Activating a review opens the Review panel and selects the matching record.
   - Keep group limits and ranking balanced with existing Commands, Goals, Changes, Files, and Sessions.
5. Regression and safety
   - Extend Web template marker coverage for the Review panel, suggestion helpers, Command Center review items, and fill-only behavior.
   - Run targeted Web tests, full Go tests, vet, JavaScript parse smoke, whitespace check, HTTP smoke, and diff secret scan.

Completed:
- Added the `复盘` Inspector tab, `reviewList`, `reviewCount`, and review row rendering.
- Added Step Run review selection, Goal/Step lookup, active review highlighting, and `定位步骤`.
- Added suggestion chips under Step review cards and review history rows.
- Added fill-only suggestion prompts that include only safe metadata: Goal/Step title/id, changed file paths, test status summaries, and safe error text.
- Added Command Center `复盘` grouping and activation path.
- Updated Web template marker tests for the new UI and no-auto-send guarantees.

Verification completed:
- `node -e "... new Function(script) ..."` JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like `sk-...`, bearer-token, and direct credential assignment patterns.

Remaining product opportunities:
- Optional persistence for sanitized Step Run review summaries beyond the current browser runtime.
- Optional filtering for the Review panel once enough review history accumulates.
- JavaScript extraction behavior smoke for numbered, bullet, and code-fence filtering.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served extraction markers, and safe `/api/status` credential metadata.

## 2026-05-11 Web v0.5 Phase 3 detailed plan: Review persistence and filtering

Status: completed and ready to commit.

Goal:
- Preserve Step Run review summaries across Web reloads and session switches.
- Make the Review panel useful once more than a few reviews exist by adding search and focused filters.
- Keep persisted content limited to sanitized UI metadata, not raw tool output or credential values.

Execution plan:
1. Session-scoped persistence
   - Store Step Run reviews under a localStorage key derived from the current Web session id.
   - Load the current session's reviews during chat/session restoration.
   - Clear the current session's stored reviews when the chat is cleared.
2. Safe review sanitization
   - Persist only compact review metadata: ids, title, status, timestamps, changed file path summaries, test status summaries, and safe error text.
   - Redact secret-like text through the existing client-safe text path before saving.
   - Retain the existing 24-review runtime limit.
3. Review panel filtering
   - Add a search input for title, Goal id, Step id, status, files, test summaries, and error text.
   - Add filter chips for all, running, complete, failed, canceled, changed, and tested reviews.
   - Show filtered counts without mutating the underlying review list.
4. Regression and safety
   - Extend Web template marker coverage for persistence helpers, search/filter controls, and restore/clear hooks.
   - Run targeted Web tests, full Go tests, vet, JavaScript parse smoke, whitespace check, HTTP smoke, browser smoke, and diff secret scan.

Completed:
- Added `stepRunReviewStorageKey`, `sanitizeStepRunReview`, `persistStepRunReviews`, and `loadStepRunReviews`.
- Wired persistence into review creation, completion, failure, change/test attachment, Goal status updates, session restoration, and chat clearing.
- Added Review panel search and filter chips with live counts.
- Added marker coverage for storage, filtering, restore, and no raw secret persistence expectations.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff secret scan for key-like `sk-...`, bearer-token, and direct credential assignment patterns.

Remaining product opportunities:
- Add a small Review export/copy summary action if users start sharing run outcomes outside the app.
- Consider server-side persistence later if review history needs to follow users across browsers.

## 2026-05-11 Web v0.5 Phase 4 detailed plan: Review delivery and action loop

Status: completed and ready to commit.

Goal:
- Turn Step Run reviews from passive history into shareable, actionable work summaries.
- Let users copy a safe plain-text or Markdown review summary directly from the Steps panel or Review panel.
- Make review details scannable without expanding the whole chat stream, and generate a safe next-step draft without auto-sending.

Execution plan:
1. Review summary formatting
   - Add plain-text and Markdown formatters for sanitized Step Run review metadata.
   - Include status, time, Goal/Step ids, changed files, test summaries, failure reason, and next-step recommendation.
   - Avoid raw tool output and pass copied content through the existing safe review sanitizer.
2. Copy actions
   - Add `复制摘要` and `复制 Markdown` actions to Step review cards and Review panel rows.
   - Preserve each button's original label after the copied-state flash.
   - Keep fallback copy behavior for browsers without Clipboard API support.
3. Expandable review details
   - Add one-review-at-a-time expanded details in the Review panel.
   - Show summary, changed files, test results, and failure reason in compact sections.
   - Keep the existing row click behavior for locating the related Goal Step.
4. Next-step draft
   - Add a `下一步草稿` action that fills the composer with a safe prompt based on the review state.
   - Prefer repair wording for failed/canceled reviews, test wording for untested reviews, and review/docs wording for changed reviews.
   - Keep the action fill-only; it never calls `doSend()`.
5. Regression and smoke
   - Extend Web marker coverage for formatting, copy, detail expansion, next-step draft, and copy fallback helpers.
   - Verify with JavaScript parse smoke, targeted Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff secret scans.

Completed:
- Added plain-text and Markdown Step Run review summary formatting.
- Added copy actions for both inline Step reviews and Review panel rows.
- Added expandable Review panel detail sections.
- Added `下一步草稿` fill-only prompt generation from sanitized review metadata.
- Updated copy helper behavior so buttons restore their original labels.
- Added marker coverage for the new delivery and action-loop helpers.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff and staged secret scans for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served Phase 4 markers, safe `/api/status`, and in-app browser Review panel controls without console errors.

Remaining product opportunities:
- Consider server-side Review history only if cross-browser review persistence becomes important.
- Consider a dedicated export file action later if users need batch review reports.

## 2026-05-11 Web v0.6 Phase 1 detailed plan: Workspace content search

Status: completed and ready to commit.

Goal:
- Move from a basic file tree toward a useful project workspace center.
- Let users search file contents safely from the Web UI and jump directly to matching lines in file preview.
- Reuse the existing workspace safety rules so sensitive files and secret-like values are not exposed.

Execution plan:
1. Safe search API
   - Add `/api/workspace/search?q=` with minimum query length validation.
   - Walk the current working directory while skipping the existing blocked names and sensitive paths.
   - Ignore large and binary files, cap scanned files and returned results, and redact preview content through `webSafeContent`.
2. Search result model
   - Return path, file name, line number, redacted preview, modified time, scanned count, and truncation status.
   - Keep result payload compact enough for repeated interactive use.
3. Workspace UI
   - Add a content-search input below the file tree.
   - Render result rows with path, line number, preview, redaction marker, empty state, and status text.
   - Keep file-name search and tree expand/collapse behavior unchanged.
4. Jump to file preview
   - Clicking a result opens the file preview and focuses the matched line.
   - Expand ancestor directories and keep the selected file highlighted in the file tree.
5. Regression and smoke
   - Add backend coverage for safe matches, sensitive path skipping, redacted previews, and short-query rejection.
   - Extend Web template marker coverage for the new API, controls, result rendering, and focused line style.
   - Verify with JavaScript parse smoke, targeted Web tests, full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff secret scans.

Completed:
- Added `webWorkspaceSearch` and `webWorkspaceSearchResult` response models.
- Added `/api/workspace/search` and safe workspace content scanning.
- Added content-search controls, result rendering, status text, and clear behavior to the Workspace panel.
- Added search result click-through to file preview with focused line highlighting.
- Added regression coverage for safe search results and UI markers.

Verification completed:
- JavaScript parse smoke for the embedded Web script.
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- Diff and staged secret scans for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, `/api/workspace/search`, served workspace search markers, safe `/api/status`, and in-app browser Workspace controls without console errors.

Remaining product opportunities:
- Add in-browser editing as the next high-value workspace feature.
- Add cross-file symbol navigation later if LSP data is exposed to the Web UI.

## 2026-05-11 Web v0.4 Phase 3 detailed plan: Goal Step execution entry points

Status: completed and ready to commit.

Goal:
- Close the Web workflow loop from task templates to extracted steps to executable next prompts.
- Let a user run a persisted Goal Step without hand-copying its title or surrounding Goal context.
- Keep execution safe and explicit: Step actions fill the composer only and never auto-send.

Execution plan:
1. Step execution prompt
   - Build a focused Chinese prompt from current Goal description, step title, and optional step detail.
   - Include execution expectations: inspect needed files, make minimal changes, run relevant verification, update development records, and report outcome.
   - Append to existing composer text with `---` instead of overwriting user input.
2. Steps panel integration
   - Add an `执行` action to persisted step rows.
   - Resolve the clicked step from the currently displayed step list.
   - Fill the composer and show a clear status message.
3. Command Center integration
   - Index persisted Goal Steps as searchable Command Center items under the existing Goal group.
   - Include aliases such as `goal step`, `步骤执行`, and `执行步骤`.
   - Activating a step result selects the Goal, opens the Goal panel, and fills the composer without sending.
4. Ranking and labels
   - Prioritize pending/retrying/failed steps above completed or skipped steps.
   - Add a `步骤` kind label while preserving the existing Goal grouping.
5. Regression and smoke
   - Add Web template marker coverage for step execution helpers, fill-only behavior, Command Center indexing, ranking, and activation.
   - Verify with targeted Web tests, full Go tests, vet, whitespace check, JavaScript parse smoke, step prompt behavior smoke, HTTP smoke, and diff secret scan.

Completed:
- Added `执行` action to Goal Step rows.
- Added `goalStepRunPrompt`, `prepareGoalStepRun`, and fill-only composer behavior for step execution.
- Indexed Goal Steps in Command Center with status-aware ranking.
- Added Command Center activation routing for `goal-step` items.
- Added Web template marker coverage for the Phase 3 behavior.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- JavaScript parse smoke for the embedded Web script.
- JavaScript step prompt behavior smoke.

## 2026-05-11 Web v0.4 Phase 4 detailed plan: Goal Step execution tracking loop

Status: completed and ready to commit.

Goal:
- Close the visible execution loop for Goal Steps after Phase 3's fill-only entry points.
- When a user sends a prepared step execution prompt, keep the selected Goal Step synchronized with the actual run lifecycle.
- Preserve the broader Goal state: running one step should not automatically complete, fail, or pause the entire Goal.

Execution plan:
1. Request metadata binding
   - Extend `/api/start` to accept optional `goal_id`, `goal_step_id`, and safe source metadata.
   - Attach this metadata only to plain prompt or generated-prompt Harness runs.
   - Backfill safe Goal description and steps from `GoalList` when available.
2. Step lifecycle updates
   - Mark the selected step as `running` when the run starts.
   - Mark the selected step as `complete` when the Harness run succeeds.
   - Mark the selected step as `failed` with a safe, truncated reason when the Harness run errors, aborts, or cannot initialize.
3. Goal boundary handling
   - Keep `goal_step_run` separate from normal Goal runs.
   - Do not call whole-Goal complete/fail/pause handlers for a single step run.
   - Continue to complete, fail, or pause whole Goals for normal `/goal` and `/goal resume` Harness runs.
4. Frontend run state
   - Store pending step execution metadata when the user clicks `执行`.
   - Send step metadata with the next `/api/start` request.
   - Highlight the currently running step and show `本轮执行中`.
   - Clear the highlight when the request finishes, stops, clears, or restores.
5. Regression and smoke
   - Cover metadata binding, step start/finish actions, Goal boundary behavior, fallback step event metadata, and frontend markers.
   - Verify with targeted Web tests, full Go tests, vet, whitespace check, JavaScript parse smoke, HTTP smoke, and diff secret scan.

Completed:
- Added `webStartRequest` and `/api/start` metadata handling for Goal Step runs.
- Added backend helpers for `startGoalStepRun`, `finishGoalStepRun`, and Goal-vs-step run state finalization.
- Added a fallback so `goal_update.steps` reflects the updated step even if only `GoalStepUpdate` is available.
- Updated abort and Harness initialization failure paths so a running step does not remain stuck.
- Updated the Web UI to send step metadata, show `步骤执行中...`, highlight the current step, and clear run state after completion or stop.
- Added regression coverage for backend lifecycle updates, whole-Goal boundary behavior, fallback metadata, and frontend markers.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- JavaScript parse smoke for the embedded Web script.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served Goal Step run markers, and `/api/status` without key-like value leakage.

## 2026-05-11 Web v0.5 Phase 1 detailed plan: Step run review summary

Status: completed and ready to commit.

Goal:
- Make a completed Goal Step run understandable immediately from the Steps panel.
- Show what the step run changed and whether it produced a test summary without requiring the user to inspect the whole chat stream.
- Keep this first pass lightweight and browser-runtime scoped; no database migration or new persistent schema yet.

Execution plan:
1. Runtime review model
   - Add a browser-side `stepRunReviews` collection keyed by Goal and Step.
   - Create a review when a step-bound `/api/start` request succeeds.
   - Track request id, title, status, started/ended time, files, tests, and safe error text.
2. Lifecycle integration
   - Finish the review as complete when polling reports done.
   - Mark it failed on stream error and canceled on abort/stop.
   - Update the review from `goal_update` so persisted step status can drive the visible result.
3. Change and test association
   - Attach tool-generated file changes to the current Step Run review.
   - Attach `go test` summaries, including failing test summaries, to the current Step Run review.
   - Keep only compact metadata: file path, kind, summary, call id, command, status, package/failure counts, and time.
4. Steps panel UX
   - Render a compact `复盘` block under the latest reviewed step.
   - Show changed file count, latest test status, and error summary when present.
   - Add `查看变更` and `查看测试` buttons that jump to the relevant inspector/tool card.
5. Regression and smoke
   - Add Web template marker coverage for review state, lifecycle helpers, change/test attachment, and review UI.
   - Verify with targeted Web tests, full Go tests, vet, whitespace check, JavaScript parse smoke, HTTP smoke, and diff secret scan.

Completed:
- Added runtime Step Run review state and lifecycle helpers.
- Attached current run file changes and test summaries to the active Step Run review.
- Rendered Step Run review cards inside persisted Steps rows.
- Added quick actions to jump from a step review to Changes or Tests context.
- Added marker coverage for the review data flow and UI.

Verification completed:
- `go test -count=1 ./internal/app`
- `go test -count=1 ./...`
- `go vet ./...`
- `git diff --check`
- JavaScript parse smoke for the embedded Web script.
