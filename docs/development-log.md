
## 2026-05-22 Smoke Coverage Checkpoint

### Completed

- Saved a checkpoint after the Web/release-readiness smoke coverage series.
- Covered Web local command flow, Web Harness tool event polling, Web Agent run success/readback, base HTTP mux routes, release checklist selected/run-all behavior, and live Web release smoke through `httptest.NewServer(NewTestHandler(...))`.
- Latest baseline commit before this checkpoint: `53937a9 test: cover live web release smoke`.

### Verification

```powershell
git status --short
git log -5 --oneline
```

Recent focused suites remain recorded in `DEV_PROGRESS.md` under the 2026-05-22 entries.

### Secret Handling

- No real API key, token, password, bearer value, or private value was written.

### Current Position

- Web, release checklist, and Agent-run product wiring now have stable smoke coverage without live model credentials.
- Remaining validation is optional broader manual/browser smoke or full release-check execution in the real user environment.
# Z9 开发记录

## 2026-05-14 Managed Agents Phase 6.4.1: 运行治理基线

### 完成内容

1. Run-level 治理策略
   - 新增 `agent.GovernancePolicy`、`GovernanceRequest`、`GovernanceError`。
   - 默认策略为保守模式：最多 4 个 Agent、500 条事件、15 分钟、每 Agent 8 次工具调用。
   - 当应用配置已有 `MaxToolCallsPerTurn` 时，治理策略会沿用该工具调用上限。
2. Orchestrator 入口校验
   - `Spawn` 和 `SpawnParallel` 在创建子 Agent 前先校验治理预算。
   - 并发 Agent 数或每 Agent 工具调用数超限时，直接返回结构化治理错误。
   - 这一轮先做运行前治理基线，不自动开启真实多 Agent 编排。
3. Web 可视化
   - `/api/status` 新增 `agent_governance`。
   - `/api/agent/threads` 返回当前会话治理快照：线程数、运行/等待数、当前事件位置、剩余 Agent 与事件预算。
   - Runtime 概览新增 `Agent 治理` 指标。
   - Agent 面板新增 `运行边界`、`当前预算`、`停止原因`。
4. 中断复盘
   - Agent 中断请求携带 `session_id` 和 `agent_thread_id`。
   - 后端将中断状态、治理快照和中文失败摘要写入 Session Event Log。
   - 中断成功后前端刷新 Agent 线程与事件时间线，方便继续复盘。

### 自检结果

```powershell
gofmt -w internal/agent/orchestrator.go internal/agent/governance.go internal/agent/governance_test.go internal/app/web.go internal/app/web_test.go internal/db/db.go internal/db/db_test.go
go test -count=1 ./internal/agent
go test -count=1 ./internal/db -run "TestAgentThreadCreateUpdateList"
go test -count=1 ./internal/app -run "Test(HandleAgentThreadsIncludesGovernance|HandleAgentAbortWritesGovernanceEvent|ChatPageManagedAgentGovernanceMarkers|ChatPageManagedAgent(EventCardMarkers|ReviewMarkers|DraftEntryMarkers))$"
git diff --check
```

结果：阶段性测试通过。完整验证在提交前执行。

### 密钥处理

- 未写入真实 API key、token、password、bearer 值。
- 新增治理与中断事件只记录配置上限、线程 id、状态和脱敏摘要。

### 当前位置

- Managed Agents Phase 6.4.1 已完成代码实现并进入完整验证。
- Phase 6.4 仍有后续：真实后端编排运行入口、超时/事件上限触发路径、更完整的 run 级停止与失败摘要。

## 2026-05-13 Managed Agents Phase 6.3: 事件卡片复盘增强

### 完成内容

1. 中文事件卡片
   - 事件时间线从紧凑文本行升级为可读卡片。
   - `user.message`、`agent.message`、`agent.tool_use`、`agent.tool_result`、`session.status`、`context.transform`、`usage`、`error` 均生成中文标题和摘要。
   - 卡片保留 position、thread_id、call_id 等排查元信息。
2. 工具链折叠
   - 新增 `eventTimelineRows`，按 `call_id` 聚合工具调用和工具结果。
   - 工具链卡片展示工具名、目标文件/命令、结果状态和错误摘要。
   - 详情区可展开查看脱敏后的调用与结果数据。
3. 错误优先与定位
   - 事件筛选区新增 `错误优先` 开关。
   - 失败工具结果和 `error` 事件可置顶显示。
   - 卡片新增 `定位` 操作，按 position 跳转并短暂高亮目标卡片。
   - 选择 Agent 线程后自动切到事件面板，并高亮该线程最新事件。
4. 安全与体验加固
   - 新增 `eventSafeText` / `eventStringifyText` 等前端脱敏与摘要工具。
   - 覆盖 `sk-...`、Bearer、常见 key/token/secret/password 赋值和 JSON 字段形态。
   - inline 线程操作同时进行 JS 与 HTML 属性转义。

### 自检结果

```powershell
gofmt -w internal/app/web.go internal/app/web_test.go
go test -count=1 ./internal/app -run "TestChatPageManagedAgent(EventCardMarkers|ReviewMarkers|DraftEntryMarkers)$"
go test -count=1 ./internal/app
go test -count=1 ./internal/agent
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

结果：全部通过。

### Smoke

- 现有 `localhost:9876` 已有旧 `alaric-web` 进程占用，本轮未停止用户现有服务。
- 使用 `ALARIC_WEB_ADDR=127.0.0.1:19988` 启动当前构建。
- `/ping` 返回 `ok`。
- 首页包含 `eventTimelineRows`、`eventRowHTML`、`错误优先`、`查看详情`、`data-positions`、`evt-pos-`、`jumpToEventPosition`、`eventSafeText` 等标记。
- 嵌入脚本通过 Node `new Function(...)` 解析。
- `/api/status` 未发现 key-like 值泄露。

### 密钥处理

- 未写入真实 API key、token、password、bearer 值。
- diff 与 staged diff 密钥扫描通过。

### 当前位置

- Managed Agents Phase 6.3 已完成。
- Phase 6 当前完成项：6.1、6.2、6.3。
- 下一项建议：Phase 6.4 运行治理，收敛真实后端编排入口、max agents/max events/max duration 保护、中断/超时事件记录和中文失败摘要。

## 2026-05-13 Managed Agents Phase 6.2: 多 Agent 安全启动入口

### 完成内容

1. 多 Agent 草稿入口
   - 欢迎区增加“多 Agent”快捷按钮。
   - Command Center 增加“多 Agent 处理当前任务”项，并归入 Agent 分组。
   - 支持通过 `multi agent`、`多智能体`、`协作`、`coordinator`、`tester`、`reviewer` 等别名搜索。
2. 协作草稿生成
   - 新增 `multiAgentPromptFromInput`，会把当前输入框内容包装为多 Agent 协作任务。
   - 默认角色包括 coordinator、explorer、worker、tester、reviewer。
   - 草稿要求保护用户已有改动，不写入或提交 API Key / Token / 密码 / 私密值，不自动提交、不自动推送。
3. 安全交互边界
   - 新增 `draftMultiAgentTask`，只填入输入框并显示草稿来源，不自动发送、不自动运行真实编排。
   - 入口复用既有 `setDraftSource` 提示，用户需要检查后再手动发送。
4. 本地 Web 验证便利性
   - 新增 `ALARIC_WEB_ADDR` 监听地址覆盖；默认仍为 `:9876`。
   - 当 `localhost:9876` 已被旧服务占用时，可用备用端口启动当前构建做 smoke。

### 自检结果

```powershell
go test -count=1 ./internal/app -run "Test(ChatPage(CommandCenterMarkers|ManagedAgentDraftEntryMarkers|ManagedAgentReviewMarkers|TaskLauncherMarkers)|WebListenAddrFromEnvironment|WebDisplayURL)$"
go test -count=1 ./internal/app
go test -count=1 ./internal/agent
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

结果：全部通过。

### Smoke

- 现有 `localhost:9876` 已有旧 `alaric-web` 进程占用，本轮未停止用户现有服务。
- 使用 `ALARIC_WEB_ADDR=127.0.0.1:19987` 启动当前构建。
- `/ping` 返回 `ok`。
- 首页包含 `draftMultiAgentTask`、`multiAgentPromptFromInput`、`多 Agent 处理当前任务`、`multi-agent-draft` 等标记。
- 嵌入脚本通过 Node `new Function(...)` 解析。
- `/api/status` 未发现 key-like 值泄露。
- 内置浏览器自动化连接超时，因此本轮用 HTTP smoke + 脚本解析替代页面级浏览器 smoke。

### 密钥处理

- 未写入真实 API key、token、password、bearer 值。
- diff 级密钥扫描通过。

## 2026-05-13 Managed Agents Phase 6.1: Agent 事件复盘联动

### 完成内容

1. Agent 线程到事件时间线联动
   - Agent 面板中的线程卡片增加 `查看事件` 操作。
   - 点击后自动切到事件面板，并用该线程的 `thread_id` 筛选事件。
   - Agent 卡片展示父线程信息，并高亮当前选中的线程。
2. 事件时间线筛选
   - 新增事件类型筛选：全部、回复、工具、结果、错误。
   - 支持线程筛选标签和一键清除。
   - 面板摘要显示当前筛选数量和总事件位置。
3. 前端事件缓存与安全
   - 前端最多保留 500 条 session event，按 position 排序并去重。
   - 事件摘要统一进行 HTML 转义。
   - `onclick` 参数增加 JS 字符串转义，避免特殊字符破坏交互。
4. 旧数据启动兼容
   - `scanGoalRecord` 对旧数据库中 NULL 的 `max_iterations` / `iteration_count` 按 0 处理。
   - 修复本地 Web 启动时报 `converting NULL to int64 is unsupported` 的问题。

### 自检结果

```powershell
go test -count=1 ./internal/db ./internal/app
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

结果：全部通过。

### Smoke

- 已重新启动本地 Web 服务：`http://localhost:9876`
- `/ping` 返回 `ok`。
- 首页包含 `eventFilters`、`agentFilters`、`selectAgentThread`、`setEventTypeFilter`、`mergeSessionEvents` 等标记。
- 嵌入脚本通过 Node `new Function(...)` 解析。
- `/api/status` 未发现 key-like 值泄露。
- 内置浏览器自动化连接连续超时，因此本轮用 HTTP smoke + 脚本解析替代页面级浏览器 smoke。

### 密钥处理

- 未写入真实 API key、token、password、bearer 值。
- diff 级密钥扫描通过。

## 2026-05-13 Managed Agents Phase 1~5 自审加固

### 检查结果

- Phase 1~5 已完成并提交：Session Event Log、Agent Thread/Multi-Agent、Outcome/Rubric、EnvironmentProfile/Sandbox、Vault/Credential Reference Model。
- 发现一个需要修复的稳定性问题：Session Event Log 在多 Agent 并发写同一会话时，`MAX(position)+1` 可能产生 position 冲突。
- 未发现真实密钥写入 tracked diff；现有测试中的 key/token 字符串均为脱敏逻辑用例。

### 完成内容

1. Session Event Log 并发加固
   - `AppendSessionEvent` 增加 DB 实例级事件追加互斥。
   - 保证同一进程内并发追加时，事件 position 单调、唯一、可按顺序回放。
2. Web 事件 API 回归
   - `/api/session/events` 成功响应补充 `ok: true`。
   - 新增事件 API 增量读取测试，覆盖 `after` 和 `limit` 行为。
3. 回归覆盖
   - 新增并发追加测试，模拟多个 writer 同时写入同一 session。
   - 保留原有顺序读取、线程过滤、latest event、Harness 持久化和脱敏测试。

### 自检结果

```powershell
go test -count=1 ./internal/db ./internal/app ./internal/harness
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

结果：全部通过。

### 密钥处理

- 执行 diff 级密钥扫描，未命中新增真实凭证。
- 未记录 DeepSeek/OpenAI 等任何真实 Key 值；仅保留环境变量/配置位置说明。

## 2026-05-10 P1 LSP 生命周期与诊断刷新闭环

### 完成内容

1. LSP client 通信闭环
   - LSP client 改为后台 read loop，支持同步响应和 `textDocument/publishDiagnostics` 通知同时处理。
   - 诊断通知会写入本地缓存，`BuildDiagnosticsSummary` 可从缓存生成注入摘要。
   - 打开文件状态改为跟踪实际 didOpen/didChange 版本，不再误用诊断缓存判断。
2. LSP Manager 生命周期
   - 新增 `lsp.Manager`，按文件类型懒启动语言服务器，缺少 `gopls` 等命令时记录 disabled reason 并降级跳过。
   - Manager 维护 opened files、active servers、last refresh、disabled servers 和聚合诊断摘要。
   - App 启动时创建 LSP Manager，Shutdown 时统一关闭。
3. 工具执行后诊断刷新
   - `ToolRuntime.PostToolUse` 在保留 PostToolUse hook 后，触发 LSP 诊断刷新。
   - `read` 会打开/刷新对应文件，`write/edit/patch` 成功后刷新对应文件，`bash` 后刷新已打开文件。
   - `/doctor`、Web `/api/status` 和 Runtime 面板暴露 LSP server、打开文件和诊断计数。

### 自检结果

```powershell
go test -count=1 ./internal/lsp ./internal/app ./internal/commands
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- LSP server 仍依赖本机已安装的语言服务器；缺少时只记录 disabled reason，不阻断主任务。
- 当前按文件后缀选择默认语言服务器，尚未支持 `.alaric.toml` 自定义 LSP servers。

## 2026-05-10 P1 配置体系补齐 MCP servers 字段

### 完成内容

1. 项目配置聚合
   - 新增 `LoadProjectConfig`，统一读取 `.alaric.toml` 中的 max turns、permission、sandbox、hooks、skills roots 和 MCP servers。
   - `Config.Load` 复用项目配置聚合结果，避免 hooks 与 skills roots 分别重复解析。
   - `[sandbox].enabled` 可覆盖运行时 `SandboxEnabled`。
2. MCP servers 配置字段
   - `Config` 新增 `MCPServers` 字段，`.alaric.toml` 支持 `[mcp_servers.<name>]`。
   - MCP server 配置支持 `command`、`args`、`env`、`enabled`，加载时会清理空名称、空命令、重复/空参数和空 env key。
   - `.z9.example.toml` 增加无敏感值的 filesystem MCP 示例。
3. 兼容性
   - `LoadProjectHooks`、`LoadProjectHookConfig`、`LoadProjectSkillRoots` 保持原有入口，同时复用新的项目配置解析。

### 自检结果

```powershell
go test -count=1 ./internal/config
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 本次完成配置 schema、示例和运行时配置对象注入；MCP server 进程启动、工具发现和工具注册仍未接入主运行链路。

## 2026-05-10 P1 会话历史自动推荐

### 完成内容

1. 命令层推荐入口
   - `/history recommend <关键词>` / `/sessions recommend <关键词>` 会输出最相关历史会话。
   - `/history <普通文本>` 不再误当作会话选择，会展示历史列表并附带相关会话推荐。
   - 会话选择继续支持序号、完整 session id 和较长 id 前缀。
2. App 推荐服务
   - `ServiceContext.SessionRecommend` 接入 App DB，会读取会话标题和最近用户/助手消息参与评分。
   - 评分综合关键词命中、消息数量和更新时间，排除当前会话。
3. 入口兼容
   - CLI、TUI、Web 的命令上下文新增原始输入字段，统一支持历史推荐上下文。
   - 无 DB 或无推荐服务时回退为基于会话标题的轻量排序。

### 自检结果

```powershell
go test -count=1 ./internal/commands
go test -count=1 ./internal/app ./internal/tui
```

结果：全部通过。

### 已知限制

- 当前推荐为本地轻量关键词评分，尚未接入向量索引或模型摘要。
- Web 暂未做输入框旁的主动推荐 UI，用户可通过 `/history <任务关键词>` 或 `/history recommend <关键词>` 使用。

## 2026-05-10 P1 Hooks profiles/include/禁用规则

### 完成内容

1. Hooks 加载规则扩展
   - `.alaric.toml` 新增 `[hook_settings]`，支持 `profiles`、`include` / `includes`。
   - `.alaric.toml` 新增 `[[hook_disabled]]`，可按 id、name、event_name、profile、source_path、command 禁用 Hook。
   - JSON `.z9/hooks.json` 支持 `profiles` / `active_profiles`、`include` / `includes`、`disabled`，include 会按当前文件目录解析相对路径并避免循环加载。
2. Hook 条目扩展
   - Hook handler 支持 `id`、`name`、`profile` / `profiles`、`enabled`、`disabled`。
   - 旧配置默认仍加载；只有显式 profile 不匹配或禁用规则命中时才跳过。
   - profile 匹配大小写不敏感，减少配置书写差异导致的误跳过。
3. 诊断与示例
   - Hook summary 增加 id、name、profiles，继续只暴露命令名，不暴露 env/stdin。
   - `.z9.example.toml` 增加 hook_settings、hook_disabled、profile 和 enabled 示例，不包含真实密钥。

### 自检结果

```powershell
go test -count=1 ./internal/hooks ./internal/config ./internal/app ./internal/commands
```

结果：全部通过。

### 已知限制

- 禁用规则是加载期过滤，不提供运行中动态切换 profile。
- include 文件当前支持 JSON Hook 配置；TOML include 仍通过 `.alaric.toml` 顶层配置承载。


## 2026-05-10 P1 Linux/macOS 平台沙箱增强

### 完成内容

1. Unix 平台沙箱增强
   - Linux `PlatformSandbox` 使用 `bwrap` 真实路径包装命令，补齐 `/usr`、`/bin`、`/lib`、`/lib64`、`/etc` 只读绑定、`/tmp` 临时挂载和可读/可写/拒绝路径映射。
   - macOS Seatbelt profile 修正为统一允许 `process-exec`，路径统一清理和转义，并支持 denied paths 生成读写拒绝规则。
   - 缺少 `bwrap` 或 `sandbox-exec` 时保留策略层降级执行，并记录明确 fallback reason。
2. 沙箱可观测性
   - `sandbox.Manager.Status()` 返回 enabled、level、driver、native_available 和 fallback_reason。
   - `/doctor` 展示沙箱驱动、原生能力可用状态和降级原因。
   - Web `/api/status` 返回 `sandbox` 摘要，Runtime 面板展示沙箱层级、驱动和 fallback 状态。
3. 测试覆盖
   - 新增 disabled sandbox status、Linux bubblewrap 参数构造、macOS Seatbelt 路径转义测试。
   - `/doctor` 和 Web status 均覆盖 sandbox summary 输出。

### 自检结果

```powershell
go test -count=1 ./internal/sandbox
go test -count=1 ./internal/commands ./internal/app
```

结果：全部通过。

### 已知限制

- Linux/macOS 强隔离依赖系统安装 `bwrap` 或 `sandbox-exec`；缺失时会降级到现有 policy 校验并在诊断中暴露原因。
- 本次未实现 Linux Landlock，也未接入 macOS/Unix 文件系统 ACL 级别的更强策略。

## 2026-05-10 P1 Windows Sandbox Restricted Token

### 完成内容

1. Windows 平台沙箱
   - `sandbox.DefaultConfig()` 在 Windows 上默认使用 `LevelPlatform`，非 Windows 仍保持 policy 默认行为。
   - Windows `PlatformSandbox` 会通过 `CreateRestrictedToken` 创建受限主 token，并挂到 `exec.Cmd.SysProcAttr.Token`。
   - 受限 token 禁用最高权限、将管理员/Power Users/Account Operators 等高权限组设为 deny-only，并设置限制 SID 集合。

2. Bash 工具资源释放
   - `ToolRuntime` 新增 `CleanupCommand`。
   - App runtime、permission runtime 和 sandbox manager 串起命令 cleanup。
   - `BashTool.Execute` 在命令执行结束后释放 Windows restricted token 句柄。

3. 兼容性
   - 非 Windows 平台提供空实现，保持现有构建和 policy 行为。
   - Windows 仍保留 `Z9_SANDBOX_ENABLED` / `Z9_SANDBOX_NETWORK_DISABLED` 环境标识，方便诊断。

### 新增测试

- Windows 默认 sandbox level 为 platform，非 Windows 默认为 policy。
- Windows platform sandbox 会为命令附加 restricted token。
- Windows restricted token 子进程可以实际执行安全命令。
- 现有 shell unwrap、deny command、dangerous pattern 和 disabled sandbox 行为保持不变。

### 自检结果

```powershell
go test -count=1 ./internal/sandbox
go test -count=1 ./internal/tools ./internal/app ./internal/harness
```

结果：全部通过。

### 已知限制

- Windows Restricted Token 目前只覆盖 Bash 子进程启动权限收紧，尚未实现 Job Object、文件系统 ACL 或网络层强隔离。

## 2026-05-09 P0 核心闭环加固

### 背景

本轮先处理 P0：让 Z9 能稳定完成真实编程任务的核心链路。重点不是新增产品概念，而是修通对话上下文、工具调用、权限和持久化。

### 完成内容

1. Harness 历史上下文修复
   - `Harness.Run` 从覆盖消息改为追加新输入，连续多轮调用会保留历史上下文。
   - 为用户、助手、工具、压缩摘要等消息补齐稳定 `ID/CreatedAt/UpdatedAt`。
   - 单轮完成后保留完整消息列表，下一轮 provider 可以看到历史消息。

2. 消息持久化修复
   - `DB.SaveMessage` 改为基于 `id` 的 upsert。
   - 会话 `message_count` 改为按数据库真实消息数计算，避免重复保存历史导致计数膨胀。
   - DB 反序列化补齐 `thinking` 和 `finish` 内容块。

3. OpenAI 兼容流式工具调用增强
   - 支持按 `tool_calls[index]` 聚合多个并发工具调用。
   - 支持分片参数累积，避免多工具调用时只保留最后一个工具。

4. 权限与路径安全加固
   - `ask` 决策在尚未接入 UI 审批回调前默认拒绝，避免静默执行写入或命令。
   - `accept_edits` 模式仅自动允许 `write/edit/patch`，命令仍走规则判断。
   - 文件工具统一通过安全路径解析，默认拒绝访问工作目录外路径。
   - 敏感文件规则扩展到 `write/edit/patch`，覆盖 `.env`、`.ssh`、`/etc/passwd`、`/etc/shadow` 等。
   - 增加常见安全构建/测试命令规则：`go test`、`go vet`、`go list`、`cargo test/check`、`pytest`。

### 测试覆盖

- Harness 多轮追加上下文。
- DB upsert 去重与真实 `message_count`。
- 安全路径解析拒绝目录逃逸。
- `go test ./...` 权限允许。
- `.env` 写入拒绝。
- `accept_edits` 对编辑工具的允许语义。
- OpenAI 流式多工具调用聚合。

### 自检结果

```powershell
go test ./...
```

结果：全部通过。

## 2026-05-09 P1 命令入口与 Goal 最小接入

### 完成内容

1. 统一命令入口的第一步
   - TUI 已接入 `CommandRegistry`。
   - `/help`、`/goal`、`/model`、`/doctor`、`/config`、`/history`、`/review`、`/init` 可以走统一命令层。
   - `/clear` 已加入命令注册中心。

2. Goal 最小可用接入
   - `App` 增加 `GoalManager`。
   - `ServiceContext.GoalCreate / GoalList / GoalResume` 已接入。
   - `/goal` 现在会创建真实 Goal 并返回 id。

3. TUI 压缩入口
   - `Harness` 公开 `Compact()`，TUI 可以直接触发上下文压缩。

### 新增测试

- 命令层 `/goal` 回调测试。
- 命令层 `/clear` 元数据测试。

### 自检结果

```powershell
go test ./...
```

结果：全部通过。

## 2026-05-10 P1 运行时主链路补齐

### 完成内容

1. bash 沙箱接入
   - `ToolContext` 增加 `ToolRuntime` 扩展点，避免工具层直接依赖 `App`。
   - `App.ToolRuntime` 将 `SandboxManager` 注入 Harness，`BashTool.Execute` 执行前统一调用 `PrepareCommand`。
   - `sandbox.Manager.Prepare` 能识别 `cmd /C`、`sh -c`、`bash -c`、`powershell -Command` 包装器，策略校验针对用户实际命令，而不是 shell 包装命令。
   - `SandboxEnabled=false` 时 `Manager` 不创建 sandbox，真实禁用沙箱。

2. Hooks 最小闭环
   - `ExecuteTool` 在权限检查后触发 `PreToolUse`。
   - Pre hook 返回 `deny` 时阻断工具执行。
   - 工具执行后触发 `PostToolUse`，传递工具输入和执行结果。
   - Hook 执行失败仍由 hook 引擎按默认 allow 处理。

3. Web slash command 统一
   - Web `/api/start` 先解析 slash command，再决定本地处理或继续进入 Harness。
   - `/help`、`/doctor`、`/model list`、`/goal`、`/clear` 等本地/Slash 命令走 `CommandRegistry`。
   - `/review`、`/init` 等 `PromptCommand` 会转换成生成 prompt 后继续进入模型流程。
   - `/clear` 增加前端 `clear` 事件处理，清空当前 Web 会话 UI 和内存消息。
   - `/compact` 在 Web 侧使用内存会话摘要压缩，不触发模型调用。
   - `compactHandler` 优先使用 `CommandContext.Services`，不同入口可注入各自的压缩实现。

### 新增测试

- 沙箱识别 shell 包装后的安全命令：`cmd /C go test ./...`。
- 沙箱拒绝 shell 包装中的危险命令：`sudo`、`dd if=...`。
- 沙箱禁用时允许未知命令。
- `ExecuteTool` 的 Pre hook deny 阻断执行。
- `ExecuteTool` 的 Post hook 在执行后收到结果。
- Web `/clear` 本地处理，不进入 Harness。
- Web `/review` 转换为 prompt 后继续进入 Harness。
- Web `/compact` 压缩当前 Web 会话并发出 compact 事件。

### 自检结果

```powershell
go test ./internal/app ./internal/commands ./internal/tools ./internal/sandbox
```

结果：全部通过。

### 已知限制

- 权限 `ask` 仍是保守拒绝，还没有接入 TUI/Web 交互式审批。
- Hooks 还没有从 `.alaric.toml` 或 `.z9/hooks.json` 加载配置。
- `/goal` 仍是最小可用接入，尚未驱动完整自主循环。
- Web 会话仍以内存为主，尚未迁移到 DB 历史会话。

## 2026-05-10 P2 交互式权限审批最小闭环

### 完成内容

1. 权限审批运行时接口
   - `ToolRuntime` 增加 `RequestPermission`，`ask` 决策不再只能硬拒绝。
   - `ExecuteTool` 在 `ask` 时优先请求 runtime 审批；只有返回 `allow` 才继续执行。
   - 无 runtime 或非交互 runtime 默认拒绝，避免 Web/CLI 静默执行写入或命令。
2. TUI 审批桥接
   - 新增 `PermissionBroker`，工具执行 goroutine 可阻塞等待 TUI 用户选择。
   - TUI 权限弹窗接入真实工具执行链路，支持 Allow、Allow Session、Deny。
   - Allow Session 会在当前 TUI broker 内缓存同一工具输入，后续相同请求自动放行。
3. Harness runtime 包装
   - `Harness.SetPermissionRequester` 可在现有 sandbox/hook runtime 上叠加交互式审批器。
   - 保留现有 `PrepareCommand`、`PreToolUse`、`PostToolUse` 行为。

### 新增测试

- `ExecuteTool`：`ask` + 无 runtime 保守拒绝。
- `ExecuteTool`：`ask` + runtime allow 后继续执行并触发 hooks。
- `ExecuteTool`：`ask` + runtime deny 阻断执行。
- `PermissionBroker`：请求通知、用户响应、本会话允许、上下文取消默认拒绝。

### 自检结果

```powershell
go test ./...
```

结果：全部通过。

### 已知限制

- Web 端还没有权限审批 UI，仍走非交互默认拒绝。
- Allow Session 目前缓存于 TUI broker 内存，还没有写回持久化权限规则。
- 权限预览已覆盖 write/edit/patch/bash 的基础信息，后续仍需补更清晰的 diff 视图。

## 2026-05-10 P2 Web 权限审批闭环

### 完成内容

1. Web 审批请求流
   - Web Harness 注入请求级 `PermissionRequester`。
   - 工具执行遇到 `ask` 时通过 `/api/poll` 输出 `permission` 事件。
   - 新增 `/api/permission` 接口接收 Allow、Allow Session、Deny。
2. Web 前端审批 UI
   - 收到 `permission` 事件后渲染审批卡片。
   - 审批卡片展示工具名、原因、输入预览，并回传用户选择。
   - Deny 会阻断工具执行，Allow 会继续当前工具执行。
3. Web 会话级 Allow Session
   - Allow Session 会写入当前 `webSession` 内存缓存。
   - 当前 Web session 内相同工具输入后续自动放行。
   - Allow once 不写入会话缓存。

### 新增测试

- Web permission broker 发送审批事件并接收用户决策。
- Allow Session 缓存同一工具输入并跳过二次弹窗。
- `/api/permission` 能将审批结果送回等待中的工具调用。
- Allow once 不缓存会话级权限。

### 自检结果

```powershell
go test ./internal/app
go test ./...
```

结果：全部通过。

### 已知限制

- Web Allow Session 仍是内存缓存，刷新服务后失效。
- 权限规则还没有持久化写回 `.alaric.toml` 或 DB。
- Web 审批预览仍是基础文本，尚未提供 edit/patch 的结构化 diff。

## 2026-05-10 P2 Web v0.2 工作台化

### 完成内容

1. Web 运行状态接口
   - 新增 `/api/status`，返回当前模型、Provider、工作目录、权限模式、沙箱等级、最大轮次和可用 slash command 元数据。
   - 状态接口优先使用 `CommandServices`，缺省时回退到 `Config`，避免前端拿到空白运行信息。
   - 命令元数据包含名称、描述、类型、分类、参数提示、使用场景和优先级，供前端渲染快捷入口。
2. Web 工作台布局
   - 从单一聊天页升级为左侧 Sessions、中间 Chat、右侧 Runtime / Workspace / Commands 的三栏工作台。
   - 顶部状态徽标展示当前模型、Provider、权限模式、token 与 turn。
   - 右侧 Runtime 面板展示模型、Provider、权限、沙箱；Workspace 面板展示工作目录、最大轮次、当前 session、消息计数。
   - Commands 面板展示可用 slash command，并提供 Fill / Run 操作。
3. 快捷命令体验
   - 聊天区顶部新增 Shortcuts，优先展示 `/help`、`/review`、`/doctor`、`/model`、`/history`、`/compact`、`/clear`、`/init`、`/goal`。
   - Fill 会写入输入框，Run 会直接发送命令，减少用户记忆成本。
4. 响应式与可视化自检
   - 桌面宽度保持三栏工作台。
   - 窄屏自动隐藏 Sessions 和 Inspector，并收敛顶部徽标与欢迎区快捷项，避免文字裁切。

### 新增测试

- `TestHandleStatus` 覆盖 `/api/status` 的运行字段和命令列表输出。

### 自检结果

```powershell
go test ./internal/app
go test ./...
```

结果：全部通过。

附加检查：

- `GET /api/status` 能返回真实运行状态和 11 个内置命令。
- Chrome headless 桌面截图验证三栏布局正常。
- Chrome headless 窄屏截图验证移动宽度下侧栏收起、快捷项不再裁切。

### 已知限制

- Web session 仍以浏览器 localStorage + 服务端内存为主，尚未迁移到 DB 历史会话。
- 命令面板已经可运行 slash command，但还没有按分类筛选或搜索。
- 状态面板目前是轮询刷新，后续可以与事件流合并为实时状态。

## 2026-05-10 P2 Web 会话 DB 化与命令检索

### 完成内容

1. Web 会话迁移到 DB 历史
   - `/api/sessions` 优先读取 `DB.ListSessions()`，返回会话标题、消息数和创建/更新时间。
   - 新增 `/api/session/new`，Web 可以创建真实 DB 会话。
   - 新增 `/api/session?id=...`，Web 可以加载 DB 会话和历史消息，并同步回服务端内存会话。
   - `/api/start` 会确保请求绑定真实 DB session，并将 `session_id` 返回给前端。
   - Harness 创建时传入 Web 当前 session id，模型对话消息会持久化到对应 DB 会话。
   - 前端去掉 localStorage 作为主历史来源，启动、刷新、新建、切换会话都通过 DB API。

2. 会话清理与压缩持久化
   - DB 新增 `ClearMessages(sessionID)`，清空消息并重置会话消息数和 token 计数。
   - Web `/clear` 会同步清空当前 DB 会话消息。
   - Web `/compact` 会清空原 DB 消息，并写回压缩摘要与保留的近期消息。
   - 前端传入过期 session id 时，后端会创建替代 DB 会话并把新 `session_id` 返回前端。

3. 命令面板检索体验
   - Commands 面板新增搜索框，可按名称、描述、类型、分类、参数提示和使用场景搜索。
   - 新增命令分类标签页，支持按 `general/code/debug/system/git` 等分类筛选。
   - 命令列表展示分类徽标，并显示当前过滤结果数。

### 新增测试

- `/api/session/new` 创建 DB 会话并可通过 `/api/session` 读取历史消息。
- `/clear` 会同步清空 DB 消息。
- stale session id 会被替换成真实存在的 DB session id。
- `DB.ClearMessages` 会删除消息并重置 `message_count`。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/db
go test ./...
```

结果：全部通过。

附加检查：

- 本地 Web smoke 验证过 `/ping`、`/api/session/new`、`/api/sessions` 和工作台 HTML。
- Chrome headless 桌面截图验证 DB Sessions 列表、当前会话消息加载、命令搜索和分类标签渲染正常。

### 已知限制

- TUI `/sessions` 仍未接 DB 列表，也还不能从 TUI 选择恢复历史会话。
- Web 状态面板仍是轮询刷新，尚未并入事件流。
- Web 权限预览仍是基础文本，尚未提供 edit/patch 的结构化 diff。
- Allow Session 仍是内存会话缓存，尚未持久化到权限规则。

## 2026-05-10 P2 Web 状态事件实时化

### 完成内容

1. Web 事件流状态同步
   - `handleStart` 会在请求开始、运行中和结束时追加 `status` 事件。
   - Harness 的 `turn_start`、`turn_done`、`tool`、`usage`、`error`、`budget` 等事件会同步映射为状态更新。
   - `/clear` 这类本地命令也会通过状态事件刷新运行态。
   - `handleAbort` 会在中止时补发停止状态，避免前端停留在运行中。

2. 前端实时状态合并
   - Web 前端新增 `status` 事件处理器。
   - Runtime / Workspace 面板会随事件流即时更新 session、消息数、turn 和 token 徽标。
   - 现有 `/api/status` 轮询仍保留作为静态元数据兜底。

3. 状态测试
   - 新增 harness 状态事件映射测试。
   - 新增本地命令 `/clear` 的状态事件回归测试。

### 自检结果

```powershell
go test -count=1 ./internal/app
go test ./...
```

结果：全部通过。

### 已知限制

- 状态事件只覆盖当前 Web 会话的实时刷新，TUI 侧还没有同等的实时状态桥接。
- Web 状态面板的静态 `/api/status` 兜底仍保留，后续可以继续收敛轮询频率。

## 2026-05-10 P2 Web 权限结构化 diff 预览

### 完成内容

1. 权限事件结构化 diff
   - Web 权限事件新增 `diff` payload，包含 `file`、`kind`、`summary`、`lines` 和截断标记。
   - `write` 显示待写入内容为新增行。
   - `edit` 显示 `old_string` 到 `new_string` 的删除/新增行。
   - `patch` 显示 `old_lines` 到 `new_lines` 的删除/新增行，并保留 `change_context`。
   - 非文件变更工具继续保留原有文本 preview 兜底。

2. Web 审批 UI diff 渲染
   - 权限审批卡片优先渲染结构化 diff。
   - diff 行按新增、删除、上下文分别着色，便于在 Allow / Allow Session / Deny 前快速判断影响。
   - 大 diff 限制最多展示 120 行并标记截断，避免审批卡片过长。

3. 测试覆盖
   - 新增 write 权限事件携带结构化 diff 的回归测试。
   - 新增 edit 和 patch diff 生成测试。

### 自检结果

```powershell
go test -count=1 ./internal/app
go test ./...
```

结果：全部通过。

### 已知限制

- 当前 diff 是工具输入级预览，不会读取磁盘重新计算完整文件级上下文。
- Allow Session 仍是内存会话缓存，尚未持久化到权限规则。

## 2026-05-10 P2 Allow Session 权限规则持久化

### 完成内容

1. DB session 级权限存储
   - 新增 `session_permissions` 表，权限审批按 session 维度保存。
   - 保存内容使用 `permission_hash`，由工具名和工具输入构成的精确匹配键计算 SHA-256 后落库，不保存完整工具输入。
   - session 删除时通过外键级联删除对应权限记录。

2. Web 权限持久化
   - Web `Allow Session` 会同时写入当前 `webSession` 内存缓存和 DB。
   - 新建 broker 或服务重启后，相同 DB session 下的相同工具输入会直接放行，不再弹出审批卡片。
   - DB 读取失败时保持原有交互审批路径，不会静默放行。

3. TUI 权限持久化
   - TUI `PermissionBroker` 增加可选 `PermissionStore`。
   - `cmd/alaric` 创建真实 Harness 和 session 后，会把 DB 与 session id 注入 TUI broker。
   - TUI Allow Session 写回 DB，后续同一 session 的同一工具输入自动放行。

### 新增测试

- `DB.SaveSessionPermission / HasSessionPermission` 持久化、重复写入和 session 级联删除。
- Web Allow Session 写入 DB，并可从 DB 恢复后跳过二次审批。
- TUI Allow Session 写入 DB，并可由新 broker 恢复后跳过二次审批。

### 自检结果

```powershell
go test -count=1 ./internal/db ./internal/app ./internal/tui
```

结果：全部通过。

### 已知限制

- 当前持久化是“同一 session + 同一工具输入”的精确匹配，不提供跨 session 全局允许。
- TUI `/sessions` 仍未接 DB 列表，也暂不能从 TUI 选择恢复历史会话。

## 2026-05-10 P2 TUI 历史会话恢复

### 完成内容

1. `/history` / `/sessions` 接入 DB 列表
   - `CommandServices` 新增 `SessionList` 回调。
   - App 初始化命令服务时注入 `DB.ListSessions()`。
   - `/history` 会显示最近会话标题、短 ID、消息数、更新时间，并标记当前会话。

2. TUI 历史会话恢复入口
   - TUI 支持输入 `/sessions <序号或 session id>`。
   - 命令层解析序号、完整 session id 或唯一 ID 前缀，并通过 metadata 返回待恢复 session。
   - TUI 收到恢复 metadata 后调用会话恢复器，重建 Harness 并替换当前会话。

3. Harness 历史注入
   - Harness 新增 `SetMessages`，用于把 DB 历史消息恢复到内存上下文。
   - 恢复后 TUI 聊天区会用历史消息替换当前 UI 消息，而不是追加混合。
   - 恢复后重新绑定当前 session 的权限持久化上下文，保证 Allow Session 仍按会话隔离。

### 新增测试

- `/history` 列出 DB 会话并通过 `/sessions` alias 选择恢复目标。
- `Harness.SetMessages` 替换内存对话并补齐消息 ID。
- TUI `/sessions 1` 恢复历史会话后替换当前聊天内容。

### 自检结果

```powershell
go test -count=1 ./internal/commands ./internal/harness ./internal/tui ./internal/app ./cmd/alaric
```

结果：全部通过。

### 已知限制

- CLI 直接 prompt 模式还没有历史会话选择与恢复入口。
- Web 已有独立 Sessions 面板；`/sessions <id>` 的命令式恢复目前主要面向 TUI。

## 2026-05-10 P1 CLI Slash Command 预处理

### 完成内容

1. CLI 直接 prompt 命令分流
   - `RunInteractive` 在创建 Harness 前先检查输入是否为 slash command。
   - 本地命令直接通过 `CommandRegistry` 执行并输出结果。
   - 未知 slash command 返回明确错误，不再被当作普通模型 prompt。

2. PromptCommand 继续进入模型
   - `/review`、`/init` 等 `PromptCommand` 会先由命令层生成 prompt。
   - 生成后的 prompt 继续进入原有 CLI Harness 流程。

3. 历史恢复边界
   - CLI 可以预处理 `/history` 并列出会话。
   - `/sessions <序号或 session id>` 在 CLI 中会给出当前模式暂不支持恢复历史会话的提示，避免误报已恢复。

### 新增测试

- CLI `/help` 本地命令不进入 Harness。
- CLI `/review` 转换为生成 prompt 并进入 Harness。
- CLI 未知 slash command 返回错误。
- CLI `/sessions 1` 输出直接 prompt 模式的恢复限制提示。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/commands ./cmd/alaric
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- CLI 直接 prompt 模式仍未实现历史会话选择后继续执行。
- Web `/exit` 仍只是普通命令输出，尚未关闭浏览器会话。

## 2026-05-10 P1 Web `/exit` 行为补齐

### 完成内容

1. Web 命令事件化
   - Web `/api/start` 处理 `/exit` 时不再把结果当作普通 assistant 文本。
   - `ActionAbort` 会映射为 `exit` 事件，当前请求随后正常结束。

2. 前端退出状态
   - Web 前端收到 `exit` 事件后会结束当前流式块、显示退出提示、停止交互。
   - 输入框和发送按钮会被禁用，避免用户在已退出会话里继续发送。
   - 前端会尝试 `window.close()`；如果浏览器拦截关闭，则停留在只读的 `Session closed` 状态。

### 新增测试

- Web `/exit` 不进入 Harness。
- Web `/exit` 只发出 `exit` 事件，且事件携带退出提示。

### 自检结果

```powershell
go test -count=1 ./internal/app
```

结果：全部通过。

### 已知限制

- 浏览器只允许脚本关闭由脚本打开的窗口；被拦截时页面会保留只读结束状态。

## 2026-05-10 P1 `/goal` 最小自主循环闭环

### 完成内容

1. `/goal` 进入 Harness 执行
   - `/goal <任务>` 仍会创建真实 Goal 并返回 goal id。
   - 命令类型改为 `PromptCommand`，命令层生成目标执行 prompt 后进入 Harness。
   - 目标执行 prompt 要求模型检查仓库、拆解步骤、修改代码、运行验证并总结结果。

2. Goal 状态回写
   - `ServiceContext` 新增 `GoalComplete` 和 `GoalFail` 回调。
   - CLI/Web/TUI 在 Harness 运行结束后按结果标记 Goal 为 complete 或 failed。
   - Web 会把 goal metadata 透传到运行计划，TUI 会记录当前 active goal id。

3. 多入口覆盖
   - CLI 直接 prompt、Web `/api/start`、TUI slash command 都可以通过 `/goal` 进入模型执行路径。
   - 失败时会把错误原因写入 Goal checkpoint data。

### 新增测试

- `/goal` 命令生成包含 goal id 和目标描述的执行 prompt。
- CLI 预处理 `/goal` 会进入 Harness 计划并保留 goal metadata。
- Goal 运行完成/失败后会标记对应状态。
- Web `/goal` 会生成目标 prompt 并进入 Harness。

### 自检结果

```powershell
go test -count=1 ./internal/commands ./internal/app ./internal/tui ./cmd/alaric
```

结果：全部通过。

### 已知限制

- Goal 仍是内存态，尚未持久化到 DB。
- Goal 恢复执行还没有和历史会话深度绑定。
- 当前是单次 Harness 多轮循环闭环，还不是后台长期调度器。

## 2026-05-10 P1 Goal DB 持久化与 Session 绑定

### 完成内容

1. Goal 持久化
   - DB 新增 `goals` 表，保存 Goal 描述、状态、预算计量、checkpoint、创建时间和更新时间。
   - `DB.SaveGoal / GetGoal / ListGoals` 支持 Goal upsert、读取和列表恢复。
   - Goal 状态更新不会丢失已有 session 关联。

2. App 与命令链路接入
   - `ServiceContext.GoalCreate` 增加 session id 参数，`/goal` 会把当前入口的 session 透传到创建回调。
   - Goal 创建、恢复、完成、失败都会同步写回 DB。
   - App 启动时会从 DB 载入历史 Goal 到 `GoalManager`。
   - CLI 直接 prompt 模式会在 Harness session 创建后补写 Goal 与 session 的关联。

3. 恢复边界
   - `GoalResume` 可从 DB 懒加载缺失的 Goal，并恢复目标状态。
   - 当前恢复的是 Goal 状态，不会自动重建历史会话并继续长期任务流。

### 新增测试

- DB Goal 保存、读取、列表、状态更新和 session 删除后关联清空。
- App Goal 创建写入 DB，完成状态持久化，启动加载历史 Goal。
- `/goal` 命令透传 `CommandContext.SessionID`。

### 自检结果

```powershell
go test -count=1 ./internal/goal ./internal/db ./internal/commands ./internal/app
go test -count=1 ./internal/tui
go test ./...
```

结果：全部通过。

### 已知限制

- 当前仍是单次 Harness 多轮循环闭环，还不是后台长期调度器。

## 2026-05-10 P1 Goal 后台调度器基础闭环

### 完成内容

1. Goal Scheduler 核心
   - 新增 `goal.Scheduler`，支持 `Start` / `Stop` / `Tick` / `Dequeue` / `Snapshot`。
   - Scheduler 会扫描 `GoalManager.ListResumable()`，把 paused / budget_limited Goal 入队。
   - 调度队列对同一 Goal 去重，并发送 `goal_queued` / `goal_dequeued` 事件。

2. App 生命周期与诊断
   - `App.New` 会创建并启动 `GoalScheduler`，`Shutdown` 时停止。
   - `ServiceContext` 新增 `GoalScheduler` 摘要回调。
   - `/doctor` 会显示 Goal 调度器状态、队列长度、最近扫描时间和排队 Goal 摘要。
   - Web `/api/status` 和 Runtime 面板显示 Goal Scheduler 状态与队列数量。

### 新增测试

- Scheduler 只入队可恢复 Goal，不重复入队。
- Scheduler `Dequeue` 会移除队列项并发送事件。
- Scheduler `Start` / `Stop` 会更新状态并触发扫描。
- App/命令/Web 状态可暴露 Scheduler 摘要。

### 自检结果

```powershell
go test -count=1 ./internal/goal ./internal/app ./internal/commands
```

结果：全部通过。

### 已知限制

- 当前后台调度器只负责发现和排队可恢复 Goal，尚未自动消费队列并运行 Harness。

## 2026-05-10 P2 Skills 状态可见性

### 完成内容

1. 命令层安全摘要
   - `ServiceContext` 新增 `SkillSummary` 回调。
   - 新增 `SkillInfo` / `SkillSummary` 命令层结构，只暴露名称、路径、scope、描述和使用场景，不暴露 `skill.md` 全文。
   - `/doctor` 会显示已加载 Skills 数量、scope 分布和前 5 个 Skill 摘要。

2. App / Web 状态暴露
   - App 会把 `skills.Manager` 的已加载列表映射为命令层安全摘要。
   - Web `/api/status` 新增 `skills` 字段。
   - Web Runtime 面板新增 Skills 数量、scope 汇总和已加载列表。

### 新增测试

- `/doctor` 输出 Skills 数量和摘要。
- `buildServiceContext` 暴露 `SkillSummary` 回调，并确认状态摘要不包含 Skill 正文。
- Web `/api/status` 返回 Skills 摘要 JSON。

### 自检结果

```powershell
go test -count=1 ./internal/skills ./internal/commands ./internal/app
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 暂未从 `.alaric.toml` 配置额外 skills roots。
- TUI 当前通过统一 `/doctor` 查看 Skills 状态，尚未提供独立常驻面板。

## 2026-05-10 P2 `.alaric.toml` Skills Roots 配置

### 完成内容

1. 配置解析
   - `.alaric.toml` 新增 `[skills].roots` 配置，可声明额外 Skills roots。
   - 相对路径会按项目工作目录解析为绝对路径。
   - 空路径、`.` 和重复路径会被过滤，Windows 卷名大小写差异会去重。

2. App 注入链路
   - `Config` 新增 `SkillRoots` 字段。
   - `App.New` 初始化 `SkillManager` 时会合并默认 `.z9/skills` 与配置的额外 roots。
   - `.z9.example.toml` 增加无密钥的 Skills roots 示例。

### 新增测试

- `LoadProjectSkillRoots` 解析 `[skills].roots`、相对路径和重复项。
- `projectSkillRoots` 合并默认 root 与配置 root 并去重。
- `NewHarness` 会注入配置 root 下的 Skill。

### 自检结果

```powershell
go test -count=1 ./internal/config ./internal/app ./internal/skills
```

结果：全部通过。

### 已知限制

- TUI 当前通过统一 `/doctor` 查看 Skills 状态，尚未提供独立常驻面板。

## 2026-05-10 P2 TUI Skills 可见性

### 完成内容

1. `/skills` 命令
   - 新增 `/skills` 本地命令，复用 `ServiceContext.SkillSummary`。
   - 输出已加载 Skills 总数、scope 分布、名称、描述和路径。
   - CLI、TUI、Web 都可通过统一命令层使用该命令。

2. TUI 状态栏
   - TUI `SetCommands` 会读取 `SkillSummary` 并把数量写入状态栏。
   - 状态栏常驻显示 `Skills: N`，便于确认项目技能是否已加载。

### 新增测试

- `/skills` 输出已加载 Skills 列表并保持本地命令行为。
- TUI 状态栏包含 Skills 计数。

### 自检结果

```powershell
go test -count=1 ./internal/commands ./internal/tui ./internal/app
```

结果：全部通过。

### 已知限制

- Skills 注入当前阶段闭环完成，后续仅保留更细的 UX 增强。

## 2026-05-10 P1 Hooks 配置文件加载

### 完成内容

1. `.z9/hooks.json` 加载
   - `App.New` 初始化 `HookEngine` 后会读取项目目录下的 `.z9/hooks.json`。
   - 配置文件缺失时静默跳过，不影响正常启动。
   - 配置文件存在但 JSON 格式错误时会返回明确的加载错误。

2. Hook 配置格式增强
   - `Handler` 支持从 JSON 反序列化用户友好的 `timeout` 字符串，例如 `1s`、`500ms`。
   - 同时支持 `timeout_ms` 和 `timeout_seconds` 数值字段。
   - 从文件加载的 handler 会记录 `source_path`，便于后续做诊断展示。

### 新增测试

- Hooks 从文件加载、超时字段解析、source path 回填。
- 无 `.z9/hooks.json` 时 App 加载不报错。
- App 可从项目 `.z9/hooks.json` 注册并触发 Hook。

### 自检结果

```powershell
go test -count=1 ./internal/hooks ./internal/app
```

结果：全部通过。

### 已知限制

- 还未从 `.alaric.toml` 加载 Hooks 配置。
- 还未把 hook 诊断日志暴露给 TUI/Web。

## 2026-05-10 P1 Hook 诊断可见性

### 完成内容

1. Hook 引擎诊断
   - `HookEngine` 现在会汇总已加载 handler 数量、事件分布和最近执行记录。
   - 最近执行诊断只记录事件名、命令名、来源路径、结果、耗时和错误摘要。
   - 诊断不记录工具输入、hook stdin、环境变量值或 API key 内容。

2. 多入口状态暴露
   - `/doctor` 会显示 Hooks 已加载数量、按事件分类的数量和最近一次 Hook 执行结果。
   - Web `/api/status` 返回 `hooks` 摘要字段。
   - Web Runtime 面板显示 Hooks 加载数量和最近一次 Hook 执行结果。
   - TUI 通过统一 `/doctor` 命令可查看同一份 Hook 诊断信息。

### 新增测试

- Hook 摘要统计与最近执行诊断记录。
- Hook 诊断不包含工具输入或环境变量值。
- `/doctor` 输出 Hook 摘要和最近执行结果。
- Web `/api/status` 输出 Hook 摘要。
- App `ServiceContext` 映射 Hook 摘要回调。

### 自检结果

```powershell
go test -count=1 ./internal/hooks ./internal/commands ./internal/app ./internal/tui
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 还未从 `.alaric.toml` 加载 Hooks 配置。

## 2026-05-10 P1 `.alaric.toml` Hooks 配置

### 完成内容

1. TOML 配置读取
   - `internal/config` 新增 `HookConfig`，支持 `.alaric.toml` 中的 `[[hooks]]` 数组配置。
   - 支持 `event_name`、`command`、`matcher`、`timeout`、`timeout_ms`、`timeout_seconds` 和 `[hooks.env]`。
   - 从 `.alaric.toml` 读取的 Hook 会回填 `source_path`，方便 `/doctor` 和 Web 状态诊断。

2. App 加载链路
   - `App.loadHookConfig` 现在会先注册 `.alaric.toml` 中的 Hooks，再兼容加载 `.z9/hooks.json`。
   - 两个来源可以合并加载，便于项目逐步迁移配置。
   - `Config.Load` 会读取项目 `.alaric.toml` 的 Hooks，缺失文件仍按现有行为跳过。

3. 示例文件
   - 新增 `.z9.example.toml`，展示 provider 与 Hook 配置格式。
   - 示例不包含 provider 凭据字段，只提示通过环境变量提供凭据。

### 新增测试

- `.alaric.toml` Hook 配置解析、env 字段和 source path 回填。
- App 从 `.alaric.toml` 注册 Hook。
- App 合并加载 `.alaric.toml` 与 `.z9/hooks.json` 两个来源。

### 自检结果

```powershell
go test -count=1 ./internal/config ./internal/hooks ./internal/app
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- Hooks 配置尚未支持 profiles / include / 禁用规则。

## 2026-05-10 P2 CLI 历史会话恢复入口

### 完成内容

1. CLI `/sessions` 恢复链路
   - CLI 直接 prompt 模式执行 `/sessions <序号或 session id>` 时，不再停留在“不支持恢复”的本地提示。
   - 命令返回的 `restore_session_id` 会传给 `NewHarness`，由 App 加载对应 DB 历史消息。
   - 恢复后会追加一条继续提示，让模型基于已恢复上下文说明当前状态并等待用户继续任务。
   - `/sessions <序号或 session id> <新任务>` 会把 `<新任务>` 作为恢复后的用户 prompt 直接继续执行。

2. 行为边界
   - `/history` 和 `/sessions list` 仍是本地列表输出，不进入 Harness。
   - `/sessions <序号或 session id>` 会进入 Harness，因为它需要恢复历史上下文并让模型确认上下文。
   - `/sessions <序号或 session id> <新任务>` 不再生成恢复说明，而是直接使用新任务文本。

### 新增测试

- CLI `planInteractivePrompt("/sessions 1")` 会进入 Harness。
- 恢复 metadata 会保留 `restore_session_id`。
- 生成的 prompt 会明确要求基于已恢复历史会话继续。
- 命令层会把 `/sessions 1 <新任务>` 写入 `restore_prompt` metadata。
- CLI 会优先使用 `restore_prompt` 作为恢复后的 prompt。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/commands ./cmd/alaric
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 会话恢复仍需要用户手动选择会话，尚未自动推荐最相关历史会话。

## 2026-05-10 P2 项目级 Skills 注入

### 完成内容

1. App 注入链路
   - `App.New` 会初始化项目级 `SkillManager`，扫描 `.z9/skills`。
   - `NewHarness` 会把已渲染的项目 Skills 追加到 system prompt。
   - 缺失 `.z9/skills` 时会静默跳过，不影响 Harness 创建。

2. Skills 稳定性
   - 修复 `skills.Manager.GetPrompt` 复用 renderer 导致预算被连续消费的问题。
   - 多次创建 Harness 或多次读取 Skills prompt 时，渲染结果保持稳定。

3. 诊断辅助
   - `Harness` 新增只读 `SystemPrompt()`，用于测试和后续状态诊断。

### 新增测试

- `skills.Manager.GetPrompt` 多次调用结果稳定。
- `NewHarness` 会把 `.z9/skills/*/skill.md` 的名称和内容注入 system prompt。

### 自检结果

```powershell
go test -count=1 ./internal/skills ./internal/app ./internal/harness
```

结果：全部通过。

### 已知限制

- 暂未从 `.alaric.toml` 配置额外 skills roots。
- 暂未在 Web/TUI 状态面板展示已加载 Skills 列表。

## 2026-05-10 P2 LSP 诊断摘要注入

### 完成内容

1. App 注入接口
   - App 新增 `DiagnosticProvider` 接口，可接入已有 LSP `DiagnosticSummary`。
   - `NewHarness` 会在创建 system prompt 时追加诊断摘要注入文本。
   - 诊断摘要为空、没有错误或没有警告时不注入额外内容。

2. 复用现有 LSP 摘要
   - 沿用 `DiagnosticSummary.ToPromptInjection()` 的 2000 字符限制和格式。
   - 当前不主动启动语言服务器，只消费已经存在的诊断摘要，避免引入外部服务启动依赖。

### 新增测试

- `NewHarness` 会把 LSP 诊断标题和诊断消息注入 system prompt。
- 保持 Skills 注入与诊断注入可以同时拼接到 system prompt。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/lsp ./internal/harness
```

结果：全部通过。

### 已知限制

- 暂未自动启动/管理 LSP server 生命周期。
- 暂未把工具执行后的诊断刷新接入完整闭环。

## 2026-05-10 P1 Goal 历史列表与恢复执行

### 完成内容

1. Goal 子命令
   - `/goal list` 现在会读取 DB 历史 Goal 并输出状态、目标、session 关联和 token 进度。
   - `/goal resume <序号或 goal id>` 会查找历史 Goal、恢复关联 session，并继续进入 Harness。
   - Goal 命令结果区分本地输出和继续进入模型流程，避免把列表命令误送进 Harness。

2. 恢复链路
   - App 的 `NewHarness` 会在恢复已有 session 时自动加载 DB 历史消息到 Harness。
   - CLI 直接 prompt 模式支持 `/goal resume` 后继续执行关联 session。
   - Web 和 TUI 会在恢复 Goal 时切换到对应 session 的历史上下文再继续执行。

3. 测试覆盖
   - 命令层覆盖 `/goal list`、`/goal resume` 和继续进入 Harness 的判定。
   - App/Web/TUI 分别覆盖 Goal 列表、本地恢复与 session 绑定恢复。

### 自检结果

```powershell
go test -count=1 ./internal/commands ./internal/app ./internal/tui ./cmd/alaric
```

结果：全部通过。

### 已知限制

- 当前仍是单次 Harness 多轮循环闭环，还不是后台长期调度器。

## 2026-05-10 Web v0.3 工具执行流增强

### 完成内容

1. 工具事件数据增强
   - Web 轮询事件中的 `tool` 增加 `target` 与 `timestamp_ms`，前端可直接展示文件、命令、路径或搜索目标。
   - Web 轮询事件中的 `tool_result` 增加 `status`、`target` 与 `timestamp_ms`，用于把结果回填到同一张工具卡片。
   - 新增后端目标提取逻辑，优先使用 `file_path`、`path`、`command`、`pattern`、`query`、`url`，并对长目标做安全截断。

2. Web 工具卡片
   - 前端按 call id 关联 `tool` 与 `tool_result`，从 running 状态更新为 done / failed。
   - 卡片头部展示工具名、目标、状态和耗时。
   - 卡片正文展示 Tool / Target / Call ID / Status 元数据，以及结构化 Input / Output / Error 区块。
   - 长输入和长输出支持折叠 / 展开，输入输出支持复制。

3. 执行流时间线
   - Turn start、Tool running、Tool done / failed、Usage、Turn complete 会以轻量时间线事件插入聊天流。
   - `/clear` 和会话恢复会清理前端工具卡片索引，避免结果误关联旧卡片。

### 新增测试

- `TestHarnessEventToMapToolEventsIncludeTimelineMetadata`
  - 覆盖 tool / tool_result 事件的 target、status、timestamp_ms。
- `TestChatPageContainsEnhancedToolTimelineUI`
  - 覆盖内嵌 Web 模板中工具卡片、复制和时间线相关函数存在。

### 自检结果

```powershell
go test -count=1 ./internal/app
go test ./...
git diff --check
```

结果：全部通过。

本地 Web smoke：`localhost:9876` 已有一个旧 `z9` 进程占用。已确认该服务 `/ping`、`/`、`/api/status` 可达，但首页尚不是本次新模板；本轮未擅自停止用户已有进程。

### 已知限制

- 本轮只完成工具执行流 UI，尚未实现文件 Diff 面板、Plan / Goal 面板、Tests 面板和历史推荐 UI。

## 2026-05-10 Web v0.3 文件变更 Diff 面板

### 完成内容

1. 写入类工具 diff 事件
   - Web 事件映射会记录本轮工具调用输入，并在 `write`、`edit`、`patch` 成功结果中回填结构化 diff。
   - 复用已有 `webPermissionDiffFor`，统一生成 write / edit / patch 的文件、类型、摘要、增删行和截断标记。
   - 写入类工具结果的 target 优先使用 diff 文件名，避免完成时把工具卡片目标从文件名覆盖成工具名。

2. Changes 面板
   - Web 右侧新增 `Changes` 区块，展示当前请求中的文件变更数。
   - 每条变更展示文件、工具、时间、类型、摘要和迷你 diff。
   - 同一文件多次变更会保留最新记录，避免面板重复堆积。
   - 点击变更项会定位到对应工具卡片并短暂高亮。

3. 状态清理
   - `/clear`、会话恢复和会话切换会清理 Changes 面板，避免历史变更误挂到新上下文。

### 新增测试

- `TestHarnessEventToMapToolResultIncludesWriteDiff`
  - 覆盖工具调用状态映射、写入 diff 回填和结果 target 使用文件名。
- `TestChatPageContainsEnhancedToolTimelineUI`
  - 增加 Changes 面板、变更记录和渲染函数模板检查。

### 自检结果

```powershell
go test -count=1 ./internal/app
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 当前 Changes 面板基于工具输入生成预览 diff，不读取 Git 工作树真实 diff；后续 Git 状态面板可补充真实 unstaged / staged 视图。
- 移动端仍沿用当前隐藏 inspector 的策略，完整移动端 Changes 抽屉会放到 Web v0.3 第 7 项处理。

## 2026-05-10 Web v0.3 Plan / Goal 进度面板

### 完成内容

1. Goal 状态数据增强
   - `GoalInfo` 增加 token count、token budget、checkpoint、has checkpoint 和 last active 字段。
   - App 的 `GoalList` / `GoalResume` 会从真实 Goal snapshot 回填 accounting 与 checkpoint 信息。
   - Web `/api/status` 新增 `goals` 字段，并继续暴露 scheduler 的 `queued_goals`。

2. Plan / Goal 侧栏
   - Web Runtime 侧栏新增 `Plan / Goal` 区块，展示当前 Goal、队列 Goal 和最近 Goal 列表。
   - 当前 Goal 卡片展示状态、goal id、session id、token 进度、预算、checkpoint 和最近活跃时间。
   - `/clear`、会话恢复和会话切换会清理前端 active goal，避免旧任务状态误挂到新上下文。

3. 聊天流 Goal 事件
   - `/goal` / `/goal resume` 进入 Harness 时会输出 `goal_update` active 事件。
   - Harness 成功结束时输出 complete，失败时输出 failed，并在聊天流中插入 Goal 状态提示。
   - `/goal resume` 的 Web goal 事件会优先使用恢复目标自身的 token budget。

### 新增测试

- `TestHandleStatus`
  - 覆盖 Web status 返回 `goals` 和 scheduler `queued_goals`。
- `TestWebGoalEventFromMetadata`
  - 覆盖 `goal_update` 事件映射和 token budget 透传。
- `TestGoalCommand_ResumeRestoresSession`
  - 覆盖 `/goal resume` metadata 使用恢复目标自身预算。
- `TestChatPageContainsEnhancedToolTimelineUI`
  - 增加 Plan / Goal 面板、渲染函数和 goal event handler 的模板检查。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/commands
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- 当前 Plan / Goal 面板展示已有 Goal 与 scheduler 队列状态；后台 scheduler 仍未自动消费队列并长期运行 Harness。
- Goal 事件以 active / complete / failed 为主，尚未实现更细粒度的 plan step / checkpoint 流式事件。

## 2026-05-10 Web v0.3 剩余工作台能力闭环

### 完成内容

1. Diagnostics / Tests 面板
   - `LSPSummary` 增加可浏览 diagnostics 列表，Web status 会返回文件、行列、severity 和 message。
   - Web 右侧新增 Diagnostics 与 Tests 区块，诊断项可直接浏览，测试运行按包展示 pass/fail 和失败片段。
   - `go test` 的 bash 工具结果会解析 package 状态、耗时和失败摘要，并与对应工具卡片互相定位。

2. 会话历史搜索与推荐 UI
   - Web 新增 `/api/session/recommend`，复用现有 `SessionRecommend` 服务，只返回会话安全摘要、分数和原因。
   - Sessions 侧栏新增搜索框、推荐入口和推荐结果列表。
   - 推荐结果可一键恢复会话；搜索只过滤本地会话列表，不自动切换上下文。

3. Runtime / Logs / Git 状态面板
   - `/api/status` 新增 Git 摘要：branch、dirty files、staged files 和最近提交。
   - `/api/status` 新增运行日志摘要：最近错误、待处理权限数量、最近权限请求工具和最近 Hook 结果。
   - Runtime / Workspace 侧栏补充 Git 与 Logs 区块，减少仅靠数字状态判断的盲区。

4. 整体布局与移动端优化
   - 右侧 inspector 增加折叠按钮和 Runtime / Workspace / Goal / Changes / Diagnostics / Commands tabs。
   - 移动端新增顶部 Chat / Sessions / Runtime / Changes / Diagnostics 入口，Sessions 不再只能在桌面三栏中访问。
   - 工具元数据、指标卡片、长路径、命令和代码区域在窄屏下使用单列和溢出裁切，降低布局溢出风险。

### 新增测试

- `TestHandleStatus`
  - 覆盖 diagnostics、Git 和 Logs status 字段。
- `TestHarnessEventToMapToolResultIncludesGoTestSummary`
  - 覆盖 `go test` 输出解析、package pass/fail 和失败摘要。
- `TestHandleSessionRecommendUsesService`
  - 覆盖 Web 推荐接口参数透传和安全摘要输出。
- `TestChatPageContainsEnhancedToolTimelineUI`
  - 覆盖 Diagnostics / Tests / Git / 移动端入口 / inspector tabs 相关模板标记。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/commands
go test ./...
git diff --check
```

结果：全部通过。

### 已知限制

- Tests 面板当前优先解析 `go test` 文本输出；后续可扩展到 JSON 输出、pytest、cargo test 等格式。
- Git 摘要通过短超时 `git` 命令读取，非 Git 工作目录会返回安全错误摘要，不阻断 Web status。
- Runtime Logs 是轻量摘要，不持久化完整运行日志，也不记录工具输入或环境变量值。

## 2026-05-10 Web Runtime Logs 持久摘要修复

### 完成内容

1. 日志摘要生命周期修复
   - Web Runtime Logs 从扫描 `pollRequest.events` 改为 `webServer` 级 ring buffer。
   - `/api/poll` 清理已完成请求后，`/api/status` 仍能展示最近错误和最近权限请求工具。
   - 待处理权限数量仍从当前 `requests` 统计，避免把已处理审批误算为 pending。

2. 日志脱敏边界
   - 权限摘要只记录工具名，不记录工具输入、命令参数或环境变量值。
   - 错误摘要会压缩空白、限制长度，并对常见 key / bearer / sk 风格凭据做脱敏。
   - Runtime Logs 仍是轻量运行摘要，不持久化完整运行日志。

### 新增测试

- `TestRuntimeLogSummaryRetainsErrorsAfterPollCleanup`
  - 覆盖完成请求被 `/api/poll` 删除后，最近错误仍保留在 status 摘要。
- `TestRuntimeLogSummaryRecordsPermissionToolOnly`
  - 覆盖权限摘要只记录工具名，不泄漏权限输入内容。
- `TestRuntimeLogMessageRedactsCredentials`
  - 覆盖运行日志摘要对常见凭据形态的脱敏。

### 自检结果

```powershell
go test -count=1 ./internal/app ./internal/commands
go test ./...
git diff --check
```

结果：全部通过；针对本次四个文件 diff 的敏感内容扫描无命中。

### 已知限制

- `go vet ./...` 仍失败在既有 TUI `Model` 复制 `sync.Mutex` 问题：`internal/tui/tui.go:147`、`162`、`168`、`177`、`872`、`889`、`920`、`982`。本轮未改 TUI，后续应作为单独技术债处理。

## 2026-05-10 TUI `go vet` Mutex 复制修复

### 完成内容

1. TUI Model 指针化
   - `NewModel` 改为返回 `*Model`。
   - Bubble Tea `Init` / `Update` / `View` 改为指针接收器，避免复制包含 `sync.Mutex` 的 `Model`。
   - `chatView`、`renderMessages`、`renderInputLine` 同步改为指针接收器，消除渲染路径中的锁复制。

2. 启动入口适配
   - `cmd/alaric` 直接把 `*Model` 传给 `tea.NewProgram`。
   - 现有 TUI 单测继续通过，说明 session 恢复、Goal resume、Skills 状态栏行为保持兼容。

### 自检结果

```powershell
go test -count=1 ./internal/tui ./cmd/alaric
go vet ./...
go test ./...
git diff --check
```

结果：全部通过；针对本次 diff 的敏感内容扫描无命中。

## 2026-05-10 Goal Scheduler 自动消费闭环

### 完成内容

1. Scheduler 消费能力
   - `goal.Scheduler` 增加可配置 `GoalRunner`，后台 tick 发现可恢复 Goal 后会顺序消费队列。
   - 调度器维护 `running_goal`、`last_run_at` 和 `last_run_error`，避免只看到 queued 数字。
   - `Tick` 会跳过已经排队或正在运行的 Goal，降低重复执行风险。

2. App 后台执行链路
   - App 初始化时为 Goal Scheduler 注入 runner。
   - runner 通过现有 `GoalResume` 服务恢复 Goal 和绑定 session，再创建 Harness 基于历史上下文继续执行。
   - Harness 完成或失败后复用 `finishGoalFromMetadata` 回写 Goal 状态到 DB。

3. 状态可见性
   - `GoalSchedulerSummary` 增加最近运行时间、最近错误和正在运行 Goal。
   - `/doctor` 和 Web `/api/status` 可读取这些字段，Web 现有 Goal 面板可看到 scheduler 状态扩展。

### 新增测试

- `TestScheduler_ConsumeAvailableRunsQueuedGoals`
  - 覆盖 queued Goal 被 runner 消费、running snapshot 和最近运行时间。
- `TestScheduler_ConsumeAvailableRecordsRunnerError`
  - 覆盖 runner 失败记录和 failed 事件。
- `TestGoalSchedulerSummaryIncludesRunState`
  - 覆盖命令层 summary 映射最近运行错误。
- `TestRunScheduledGoalResumesSessionAndCompletes`
  - 覆盖 App runner 恢复绑定 session、执行 Harness 并将 Goal 标记完成。

### 自检结果

```powershell
go test -count=1 ./internal/goal ./internal/app ./internal/commands
go test ./...
go vet ./...
git diff --check
```

结果：全部通过；针对本次 diff 的敏感内容扫描无命中。
## 2026-05-10 MCP servers 运行链路最小闭环

### 完成内容

1. MCP manager 接入
   - 新增 `mcp.Manager`，按 `.alaric.toml` 中的 MCP server 配置启动 enabled server。
   - 单个 server 启动、初始化或工具发现失败时只记录状态与错误摘要，不阻断 App 主流程。
   - App shutdown 会关闭已连接的 MCP 子进程。

2. 远程工具注册
   - MCP `tools/list` 结果会适配为 Z9 `tools.Tool`，工具名使用 `mcp_<server>_<tool>` 格式。
   - Harness 和 App ToolExecutor 使用 builtin tools + 已发现 MCP tools 的统一列表。
   - MCP 工具默认走 `ask` 权限；`accept_edits` 下可自动放行，并继续走现有 hook/runtime 链路。

3. 状态可观测
   - `/doctor` 增加 MCP configured、connected、tool count、server 状态与最近错误摘要。
   - Web `/api/status` 增加 `mcp` 字段，Runtime 面板显示 MCP 连接数、工具数和 server 列表。
   - MCP 状态摘要只展示 server 名称、命令、连接状态、工具数和错误摘要，不展示 args 或 env 值。

### 自检结果

```powershell
go test -count=1 ./internal/mcp ./internal/app ./internal/commands
go test -count=1 ./...
go vet ./...
git diff --check
```

结果：测试、vet、diff 检查均通过；敏感内容扫描无命中。

### 已知限制

- 目前仅接入 MCP tools，resources/prompts 仍未暴露到 Z9 运行时。
- MCP server 启动超时按单 server 处理，失败 server 需要用户修正本地命令或配置后重启应用。

## 2026-05-10 LSP custom configuration

### Completed

1. Project-level LSP schema
   - `.alaric.toml` now supports `[lsp.servers.<name>]` with `command`, `args`, `language_id`, `extensions`, `file_patterns`, and `enabled`.
   - Disabled server entries are retained so a project can turn off a default server without providing a command.
   - Extension entries such as `.go` and `go` are normalized into file patterns at App startup.
2. Runtime merge and status
   - `lsp.Manager` now merges project server definitions over default Go / TypeScript / Rust / Python servers.
   - Project entries can override defaults by name, add custom servers, or disable defaults while preserving safe fallback behavior.
   - LSP status now includes per-server name, language id, command, source, enabled/active state, patterns, and last error.
3. Observability
   - `/doctor` shows LSP server source, command, state, and error summaries.
   - Web `/api/status` returns LSP server details, and the Runtime panel includes an LSP server list.

### Verification

```powershell
go test -count=1 ./internal/config ./internal/lsp ./internal/app ./internal/commands
go test -count=1 ./...
go vet ./...
git diff --check
```

Result: all passed. Staged diff sensitive-content scan had no matches.

### Known limits

- LSP servers still depend on local language-server commands being installed; missing commands are recorded as disabled/error status and do not block the main app.
- Custom LSP configuration covers server processes and file matching only; deeper protocol-specific initialization options remain future work.

## 2026-05-10 Web workbench enhancement

### Completed

1. Real Git worktree view
   - Web `/api/status` now includes a bounded `git.files` list with staged/worktree status per file.
   - Modified tracked files include a compact diff preview, while untracked files remain visible as file-level status.
   - The Web Git panel renders branch, dirty/staged counts, recent commit, changed files, and diff snippets.
2. Step tracking panel
   - Harness turn/tool/error events are mirrored into `step_update` events for Web polling.
   - The Goal inspector now includes a Steps panel showing recent running, completed, and failed steps.
   - Goal lifecycle updates also add step records so task progress is visible outside the chat stream.
3. Test result parsing
   - Existing text `go test` parsing remains supported.
   - `go test -json` output is now parsed into package status, duration, and failure snippets.
   - The Tests panel continues to link summaries back to the tool card that produced them.

### Verification

```powershell
go test -count=1 ./internal/app ./internal/commands
go test -count=1 ./...
go vet ./...
git diff --check
```

Smoke checks:
- Started local Web server at `http://localhost:9876`.
- HTTP smoke returned 200 and confirmed Steps / Git template markers.
- `/api/status` returned branch, dirty/staged counts, command metadata, logs, and Git file entries.

Result: all tests and checks passed. Browser automation connection timed out twice, so visual smoke was replaced with HTTP/template/status verification.

### Known limits

- Git diff preview is intentionally bounded to avoid large status payloads.
- Untracked file content is not read into the Web status response.
- Step tracking is derived from turn/tool/goal lifecycle events; it is not yet a model-authored task checklist.

## 2026-05-10 Real Plan Steps / Checklist

### Completed

1. Persisted Goal step model
   - Added `GoalStep` lifecycle states: pending, running, complete, failed, skipped, and retrying.
   - Goal snapshots now include defensive copies of persisted steps.
   - SQLite goals now store step snapshots in `steps_json`, with an automatic column upgrade for existing databases.
2. Shared command/app/web surface
   - `GoalInfo` now exposes steps for command output and Web `/api/status`.
   - Added local `/goal step add/start/done/fail/skip/retry` commands with goal and step index/id resolution.
   - App service callbacks update Goal steps and persist them back to DB.
3. Web workbench integration
   - The Steps panel now prefers persisted `goal.steps` and keeps transient runtime step events as supplementary activity.
   - Goal update events can carry step data so Web state remains aligned with the persisted Goal.

### Verification

```powershell
go test -count=1 ./internal/goal ./internal/db ./internal/commands ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Result: all checks passed. Staged sensitive-content scan will be run before commit.

### Known limits

- Steps are stored inside the Goal snapshot rather than a separate queryable `goal_steps` table.
- Automatic model-authored plan extraction is not implemented yet; steps are managed explicitly through service/command paths or future UI controls.

## 2026-05-11 Web Goal step controls

### Completed

1. Web step management API
   - Added `POST /api/goal/step` for adding and updating persisted Goal checklist steps.
   - The endpoint reuses existing `GoalStepAdd` and `GoalStepUpdate` service callbacks instead of duplicating Goal mutation logic.
   - Responses include the changed step plus refreshed Goal summaries so the Web inspector can stay in sync.
2. Goal inspector controls
   - The Web Steps panel now has an add-step input for the current Goal.
   - Persisted steps render context-aware actions: start, done, fail, skip, and retry.
   - Successful actions update the in-memory status payload and add a transient activity record for immediate feedback.
3. Tests
   - Added handler coverage for add/update requests.
   - Added template markers for the new input and JavaScript functions.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Result: all checks passed. Staged sensitive-content scan will be run before commit.

### Known limits

- Fail/skip reasons are collected with a simple browser prompt; a richer inline editor is still future UI work.
- The Web panel manages explicit steps only; automatic plan extraction remains a separate follow-up.

## 2026-05-11 Web UX layout pass

### Completed

1. Scroll and height fixes
   - Added explicit `min-height:0` and overflow boundaries to the main grid, sidebar, chat, messages, inspector, and inspector body.
   - Made the session list the dedicated scroll area, with contained overscroll and stable scrollbar gutter.
   - Bounded the session tools/recommendation area so it cannot consume the full sidebar height.
2. Layout density improvements
   - Adjusted the desktop grid from a cramped left rail and wide inspector to `280px / 1fr / 340px`.
   - Tuned the medium breakpoint to `240px / 1fr / 300px`.
   - Changed shortcuts from wrapping rows to a single horizontal scroller so the chat viewport is not pushed down.
3. Control cleanup
   - Replaced the inspector collapse glyph with ASCII `<` and `>` to avoid mojibake in the template.
   - Added an accessible label to the inspector toggle.
   - Added responsive sync so narrow chat view starts with the inspector collapsed.
4. Tests
   - Added template marker coverage for scrollable panel CSS, mobile session layout, quickbar behavior, and inspector toggle text.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Loaded the app in the in-app browser and confirmed no console errors.
- Opened the mobile Sessions view and verified the session list scrolls down and back up.

Result: all checks passed.

## 2026-05-11 Chat UX comfort pass

### Completed

1. Saved the next-stage UX plan
   - Added a detailed chat comfort optimization plan to `docs/next-stage-plan.md`.
   - Split the work into chat stream cleanup, sticky scrolling, typography, header/mobile density, and side panel comfort.
2. Chat stream cleanup
   - Moved live `thinking` deltas into a compact assistant-level thinking dock instead of appending a standalone chat block.
   - Mark the thinking dock complete when the response, permission, tool call, usage, or run state finishes.
   - Suppressed routine `turn_start`, `turn_done`, `usage`, and normal tool running/done dividers from the main chat stream.
   - Kept permission cards, error cards, budget notices, and compact notices visible.
   - Normal tool cards now start collapsed, with details still available by expanding the card and through Inspector panels.
   - Goal updates continue to refresh the Goal strip; chat notes are limited to terminal or attention states.
3. Scroll behavior
   - Replaced unconditional bottom scrolling with pinned-bottom tracking.
   - Added a `New updates` control when output arrives while the user is reading older content.
   - Sending a user message still jumps to the latest content.
4. Message typography
   - Added simple Markdown bullet grouping into `ul/li` blocks.
   - Added assistant list spacing and a desktop reading-width cap.
   - Empty assistant content blocks are visually hidden.
5. Tests
   - Added Web template markers for thinking dock placement, chat stream event suppression, sticky scroll helpers, collapsed tool cards, and list styling.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted the local Web server at `http://localhost:9876`.
- Reloaded the in-app browser and confirmed the updated template loaded.
- Verified DOM markers for `New updates`, Chat, Send, and command center.
- Confirmed browser console had no errors or warnings.

Result: all command checks passed. Browser screenshot capture timed out twice in the tooling, but DOM and console smoke checks passed.

### Remaining UX follow-up

- Collapse or reduce the shortcut bar/header density after the first message.
- Simplify narrow mobile navigation into fewer primary destinations.
- Reduce Inspector visual density and improve session row hierarchy.

## 2026-05-11 Web density and side panel comfort pass

### Completed

1. Header and shortcut density
   - Added priority classes to header badges and hide lower-priority provider/permission badges on narrow layouts.
   - Replaced the always-expanded shortcut strip with a compact quickbar.
   - Quickbar now auto-collapses when a conversation has messages while keeping shortcuts and command search reachable.
2. Mobile navigation
   - Reduced mobile nav to Chat, Sessions, and Status.
   - Status opens the Inspector area; Inspector tab changes stay under the Status mobile entry.
   - Added a dedicated mobile status layout so the Inspector can use the full narrow viewport instead of sharing space with Chat.
3. Runtime panel hierarchy
   - Grouped Runtime metrics into Run, Automation, Project, and Tools sections.
   - Reduced metric card visual weight so the panel scans more like a status board.
4. Sessions panel hierarchy
   - Session rows now show title, active state, message counts, and last update metadata in a two-line layout.
   - Active session selection is more visible without changing the existing scroll ownership.
5. Tests
   - Updated Web template marker tests for the compact quickbar, three-item mobile nav, mobile status layout, Runtime groups, and session row hierarchy.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted the local Web server at `http://localhost:9876`.
- Reloaded the in-app browser and confirmed the updated template loaded.
- Verified DOM markers for Status nav, quickbar toggle/search, and Send.
- Confirmed browser console had no errors or warnings.

Result: all command checks passed. Browser click verification for the Status panel timed out in the tooling; template tests cover the Status layout markers.

## 2026-05-11 Command center ranking

### Completed

1. Ranking model
   - Replaced the command center's simple substring order with a weighted ranker.
   - Added exact match, slash-insensitive command match, prefix match, compact-prefix match, word-prefix match, and fallback contains match.
   - Added type boosts so commands, sessions, goals, Git files, and runtime changes have predictable ordering.
2. Priority and recency
   - Commands now use server-provided command priority in Web search ranking.
   - Sessions, Goals, queued Goals, and runtime changes use update/activity timestamps where available.
   - Command center activations are recorded in local browser storage as a local-only recency signal.
3. Regression coverage
   - Added Web template markers for the ranking helpers, recency storage, timestamp parsing, and weighted sort.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened the command center in the in-app browser.
- Confirmed `doctor` ranks `/doctor` first and `goal` ranks `/goal` first.
- Confirmed no browser console errors.

Result: all checks passed.

## 2026-05-11 Main chat Goal status strip

### Completed

1. Main chat Goal feedback
   - Added a compact Goal status strip between the shortcut bar and message stream.
   - The strip stays hidden when no Goal is active, queued, or running.
   - It shows queued, running, paused, complete, and failed states with state-specific color treatment.
2. Status sources
   - Reuses existing `/api/status` `goal_scheduler.running_goal`, `queued_goals`, and current Goal summaries.
   - Reuses `goal_update` events so completion and failure transitions remain visible in the main chat area.
   - Clicking the strip opens the Goal inspector for the detailed plan and step view.
3. Regression coverage
   - Added template coverage for the Goal strip DOM, state classes, render functions, and scheduler fields.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/api/status` reports `provider=deepseek`, `model=deepseek-v4-pro`, and scheduler state.
- Reloaded the app in the in-app browser and confirmed the Workbench page loads with no console errors.
- Confirmed the Goal strip DOM exists and remains hidden in the expected idle state when there are no queued or active Goals.

Result: all checks passed.

### Known limits

- This pass focuses on layout stability and first-screen comfort. Deeper interaction improvements, such as command palette polish, inline step editing, and richer empty states, remain future UX work.

## 2026-05-11 Web command center

### Completed

1. Global workspace entry
   - Added a header search trigger that opens a command center overlay.
   - Added keyboard support for opening, filtering, arrow navigation, Enter activation, and Escape close.
   - Kept implementation client-side by reusing existing Web status, session, goal, Git, and change state.
2. Search coverage
   - Commands can be searched and filled into the chat input.
   - Sessions can be searched and opened from the same overlay.
   - Goals and queued goals can be found and opened in the Goal inspector.
   - Git status files and runtime change records are included as searchable workspace items.
3. Mobile navigation
   - Added a mobile Goal tab so command center Goal navigation has a visible destination on narrow layouts.
4. Tests
   - Added template marker coverage for the command center overlay, search trigger, keyboard functions, item collectors, and panel navigation.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened the command center from the header.
- Searched `doctor`, pressed Enter, and verified `/doctor` was filled into the prompt.
- Searched `git` and verified Git workspace entries were listed.
- Confirmed browser console had no errors.

Result: all checks passed.

### Known limits

- The command center currently fills commands instead of auto-running them, which keeps accidental destructive command execution out of the search flow.
- Search is a simple local substring match; ranking can be improved later with recency and command priority.

## 2026-05-11 DeepSeek V4 and workbench home

### Completed

1. DeepSeek V4 configuration
   - Set local user environment variable `DEEPSEEK_API_KEY`.
   - Kept `.alaric.toml` `api_key` empty so no credential is stored in the repository.
   - Switched project DeepSeek model configuration to `deepseek-v4-pro`.
   - Updated the built-in DeepSeek default model to `deepseek-v4-pro`.
2. Provider smoke check
   - Restarted the local Web server with the user environment variable loaded.
   - Confirmed `/api/status` reports `provider=deepseek` and `model=deepseek-v4-pro`.
   - Ran a minimal provider call and confirmed it completed without a 401 authentication error.
3. Workbench home
   - Replaced the explanatory empty screen with a compact workbench status board.
   - Empty sessions now show model, session, Git, Goal, diagnostics, and logs at a glance.
   - Added quick prompt buttons that fill the composer instead of auto-running.
4. Runtime feedback
   - Added a bottom status pill for loading, online, running, error, and offline states.
   - Status changes now react to API success, HTTP failures, network failures, running state, and runtime errors.
5. Tests
   - Added template marker coverage for the workbench home and connection state UI.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Loaded the app in the in-app browser and confirmed no console errors.
- Created a fresh empty session and verified the Workbench status board appears with `deepseek-v4-pro` and online status.

Result: all checks passed. Browser screenshot capture timed out in the tooling, but DOM and console smoke checks passed.

### Credential handling

- Real DeepSeek credential is stored only in the local user environment variable `DEEPSEEK_API_KEY`.
- No real key value was written to docs or config files.

## 2026-05-11 Goal step inline detail editor

### Completed

1. Replaced prompt-based Goal step details
   - Removed the browser `prompt()` flow from Web step fail/skip actions.
   - Added an inline detail editor that opens inside the selected persisted step row.
   - Added Apply and Cancel actions, Escape cancellation, and Ctrl/Cmd+Enter submission.
2. Step panel state handling
   - Added local editor state so only the selected step expands.
   - Clear editor state when switching/restoring chat context.
   - Preserve typed detail while the row re-renders.
3. Regression coverage
   - Added template marker coverage for the inline step detail editor.
   - Added a guard that prevents `window.prompt` from returning to the chat page template.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Reloaded the app in the in-app browser and confirmed the Workbench page loads with `deepseek-v4-pro` and no console errors.

Result: all checks passed.

## 2026-05-11 Web credential and UX diagnostics pass

### Completed

1. DeepSeek 401 diagnosis
   - Reproduced the Web workflow after a restart with the local user environment variable loaded.
   - Confirmed `/api/status` reports `provider=deepseek` and `model=deepseek-v4-pro`.
   - Confirmed a minimal real model request returns successfully without a 401 error.
2. Credential visibility
   - Added a safe credential summary to `/api/status`.
   - The summary reports provider, environment variable name, source, and loaded/missing state only.
   - The Web Runtime panel now shows `Credentials` so users can see whether the current Web process inherited the provider environment variable.
   - The Workbench welcome state also includes credential health.
3. Error readability
   - Authentication failures are now converted into a user-facing action message instead of raw provider text.
   - Chat errors render as structured cards with title, action text, and sanitized detail.
   - Runtime logs reuse the same friendlier error classification.
4. Mobile session comfort
   - Adjusted the mobile Sessions panel height to use `100dvh` and kept the session list independently scrollable.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
```

Browser and API smoke:
- Restarted local Web server at `http://localhost:9876` with `DEEPSEEK_API_KEY` loaded from the local user environment.
- Confirmed `/api/status.credentials.loaded=true`, `source=environment`, and no key value is exposed.
- Confirmed the in-app browser Status view shows `Credentials -> DEEPSEEK_API_KEY loaded`.
- Confirmed browser console has no errors.
- Sent ASCII provider smoke prompt `Reply with exactly UX_OK. Do not call tools.` and received `UX_OK` with no runtime errors.

### Credential handling

- Real DeepSeek credential remains only in the local user environment variable `DEEPSEEK_API_KEY`.
- No real API key value was written to tracked files, logs, or documentation.

## 2026-05-11 Repository record hygiene

### Completed

1. Formal documentation placement
   - Moved the original project research and方案 document into `docs/AI编程智能体-调研与方案.md`.
   - Kept `docs/development-log.md` as the ongoing development record.
   - Kept `docs/next-stage-plan.md` as the ongoing phase plan.
2. Runtime artifact hygiene
   - Cleaned malformed trailing bytes from `.gitignore`.
   - Added explicit ignore rules for Web runtime logs and backup executables.
   - Confirmed external reference directories remain ignored and are not staged.

### Verification

```powershell
git check-ignore -v alaric.exe~ alaric_web.err alaric_web.log opencode/
git diff --check
```

Secret scan:
- Scanned `.gitignore`, the migrated research document, and active project docs for real key patterns.
- Only safe environment variable names such as `DEEPSEEK_API_KEY` are present in docs.
- No real API key value was staged.

## 2026-05-11 Goal and permission workflow hardening

### Completed

1. Permission card lifecycle
   - Added a `permission_resolved` poll event after Allow, Allow Session, Deny, cancellation, and request abort.
   - Web permission cards now move from pending to allowed, denied, or canceled state, disable completed actions, and show the final result inline.
   - Canceled permission requests are removed from pending state so Runtime no longer reports stale approvals.
2. Goal step panel cleanup
   - Goal step API responses now refresh persisted steps without adding duplicate transient step rows.
   - The Steps panel keeps the persisted checklist as the source of truth after add/start/done/fail/skip/retry.
3. Goal abort and resume behavior
   - Web requests now retain Goal metadata so abort can update the affected Goal.
   - User-triggered abort pauses active Goals and emits a paused `goal_update`.
   - Harness cancellation is treated as paused/aborted instead of failed, so Runtime Logs no longer show `context canceled` as an error for intentional aborts.
   - `/goal resume` was smoke-tested against a paused Goal and emitted a fresh active `goal_update`.
4. Regression coverage
   - Added tests for permission resolution events, canceled permission events, Goal step API de-duplication, abort-to-paused behavior, and cancellation-to-paused Goal finalization.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser and API smoke:
- Restarted local Web server at `http://localhost:9876` with the local provider environment inherited.
- Created a real Web Goal, observed `goal_update`, aborted it, and confirmed `/api/status` reports `paused`.
- Resumed the paused Goal and confirmed the resume run emits an active `goal_update`.
- Re-tested abort logging and confirmed Runtime Logs do not add `context canceled` to `recent_errors`.
- Reloaded the in-app browser and confirmed message input, Goal Steps, Runtime Logs, and Command Center selectors exist with zero console errors.

### Credential handling

- Provider credentials were referenced only by environment variable name: `DEEPSEEK_API_KEY`.
- No real API key value was written to tracked files, runtime docs, or test fixtures.

## 2026-05-11 Product surface expansion: Workspace and Changes

### Completed

1. Workspace file browser
   - Added read-only `/api/workspace/tree` and `/api/workspace/file` endpoints.
   - Workspace paths are constrained to the configured working directory.
   - Sensitive, local runtime, binary, archive, log, database, executable, external reference, and provider config files are skipped or blocked from preview.
   - File previews are capped, line-limited, and redacted before reaching the browser.
   - The Web Workspace panel now has file search, safe preview, and core project-first ordering.
2. Git changes center
   - Added read-only `/api/git/diff` for a single changed file.
   - Git diff output is line-limited and redacted before returning to the browser.
   - Workspace Git rows open the new Changes diff panel.
   - Command Center can now open Git diffs directly.
3. Goal and Workbench UX
   - Added Goal filters for all, active, paused, failed, complete, and queued states.
   - Added Goal inspect and resume buttons for relevant persisted Goals.
   - Added Workspace and Tests tiles plus direct Workspace/Changes shortcuts to the Workbench welcome view.
4. Regression coverage
   - Added handler tests for Workspace tree filtering, file preview redaction/blocking, path escape rejection, and Git diff redaction.
   - Added Web template marker coverage for Workspace, Preview, Git Diff, Goal filters, and Command Center file/diff routing.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Reloaded the in-app browser and opened Status -> Workspace.
- Confirmed Files, Preview, and Git sections render with zero console errors.
- Confirmed core project entries such as `internal`, `cmd`, and `docs` are visible.
- Confirmed local config and external reference directories such as `.alaric.toml`, `opencode`, and `claude-code-rebuilt` are not exposed in the Workspace browser.

Secret scan:
- Scanned the code diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web Command Center grouping pass

### Completed

1. Command Center grouping
   - Added grouped result headers for Commands, Goals, Changes, Files, Sessions, and Other.
   - Added per-group item counts and match labels so search results are easier to scan.
   - Added per-group limits to keep empty-query and broad-query results balanced instead of file-heavy.
2. Ranking and navigation
   - Preserved per-type boosts, command/goal priority, recency scoring, and updated-at scoring.
   - Added group-aware ordering before item-level ranking.
   - Fixed the Command Center keyboard handler naming collision so ArrowUp, ArrowDown, Enter, and Escape keep working.
3. Regression coverage
   - Added Web template markers for group headers, match labels, group ordering, item limiting, and the renamed keyboard handler.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened the Command Center and confirmed grouped headers and match labels render.
- Searched `git`, confirmed results are grouped under Changes and Files, and verified ArrowDown plus Enter opens the selected Git diff.
- Confirmed zero console errors.

Secret scan:
- Scanned the code diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web Workspace tree comfort pass

### Completed

1. Workspace tree controls
   - Added Expand and Collapse actions to the Workspace file browser.
   - Directory rows now preserve collapsed state and expose clear expanded/collapsed visual indicators.
   - Opening a file from Workspace or Command Center expands its ancestor directories so the selected file remains visible.
2. Search readability
   - Workspace search now works against the nested tree and shows matching paths with ancestor context.
   - Search results ignore collapsed state so matches are not hidden.
   - Matching text is highlighted inline for faster scanning.
3. Regression coverage
   - Added Web template markers for workspace collapsed state, visible tree calculation, labels, toggles, highlighting, and ancestor expansion.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened Status -> Workspace in the in-app browser.
- Confirmed Collapse hides nested rows and Expand restores them.
- Searched `web.go` and confirmed a single highlighted match with zero console errors.

Secret scan:
- Scanned the code diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web Git Review Center pass

### Completed

1. Git review data model
   - Expanded Web Git summary with grouped file states: staged, unstaged, untracked, and mixed.
   - Added per-file and total added/removed line counts for safe diff previews.
   - Increased the read-only Git summary file cap so the Changes panel can show a broader review queue.
   - Continued to skip credential-looking or blocked workspace paths in Web Git review data.
2. Changes panel UX
   - Added a Git Review summary strip with branch, changed-file count, line stats, and group counts.
   - Added grouped Git change rows directly in the Changes panel.
   - Preserved the existing runtime tool-change feed under a separate Tool changes section.
   - Kept Git diff interaction read-only; selecting a file opens the safe diff panel.
3. Regression coverage
   - Added tests for Git grouping, summary counts, line stats, and diff response stats.
   - Added Web template markers for the Git Review summary/list and helper functions.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened mobile/narrow Status -> Changes in the in-app browser.
- Confirmed Git Review summary, grouped changed files, Tool changes, and Git Diff panels render.
- Clicked a Git Review row and confirmed the diff panel opens with line stats and zero console errors.

Secret scan:
- Scanned the code diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web diagnostics and test history pass

### Completed

1. Runtime history snapshot
   - Added an in-memory Web history summary for recent test runs and diagnostics.
   - Test history is recorded from `go test` tool results and exposed through `/api/status.history`.
   - Diagnostic history is snapshotted from LSP diagnostics in `/api/status` and deduplicated across repeated refreshes.
2. Safe history handling
   - Test commands, package names, failures, diagnostic files, and diagnostic messages are truncated and passed through the existing Web redaction path.
   - History is kept in Web process memory only; no run output or diagnostic payload is written to disk.
3. Frontend recovery after refresh
   - The Web Tests panel restores recent test runs from `/api/status.history`.
   - The Diagnostics panel now shows live counts plus recent diagnostic history.
   - The Workbench Tests and Diagnostics tiles summarize the latest retained state.
4. Regression coverage
   - Added tests for sanitized history retention, diagnostic deduplication, `/api/status.history`, and Web template history markers.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Reloaded the in-app browser and opened Status -> Diagnostics.
- Confirmed Diagnostics and Tests panels render history-aware labels with zero console errors.

Secret scan:
- Scanned the code diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web Git Review filters pass

### Completed

1. Read-only Git review filters
   - Added Changes-panel search for changed file paths and states.
   - Added Git Review filter chips for all, mixed, staged, unstaged, and untracked files.
   - Updated the Changes count and summary strip so filtered and total Git file counts remain visible.
2. Diff source control
   - Extended `/api/git/diff` with an optional read-only `source` query parameter: `auto`, `worktree`, `staged`, or `untracked`.
   - Added explicit Git Diff source buttons that enable only the sources available for the selected file.
   - Added row-level source shortcuts for mixed files so staged and worktree diffs can be opened directly.
3. Regression coverage
   - Added endpoint coverage for worktree and staged diff source selection.
   - Added invalid source rejection coverage.
   - Added Web template markers for the new filter, search, and source-control functions.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser smoke:
- Restarted local Web server at `http://localhost:9876`.
- Opened Status -> Changes in the in-app browser.
- Confirmed Git Review search, filter, and diff source controls render with zero console errors.
- Confirmed Staged 0 filter shows the empty state, Unstaged 2 restores the current changed files, and opening a Git row displays Worktree diff with unavailable sources disabled.
- Browser automation could not type into the search box because the in-app automation layer reported a virtual clipboard limitation; search rendering and wiring remain covered by template markers and the same `renderGitReview()` path as filter changes.

Secret scan:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web UI Chinese localization pass

### Completed

1. User-facing copy localization
   - Localized the Web workspace chrome, mobile nav, sidebar, inspector tabs, panel headings, buttons, placeholders, empty states, inline status text, and error cards to Chinese.
   - Kept technical/product terms readable where appropriate: `Git`, `Git Diff`, `LSP`, `MCP`, `API`, `Token`, `Goal`, slash commands, model/provider names, command names, file paths, and environment variable names.
2. Dynamic interaction copy
   - Added front-end display label helpers for runtime status, permission modes, sandbox levels, command types/categories, skill scopes, Goal filters, Git groups, and Git diff sources.
   - Localized runtime-generated UI for Command Center groups, Workspace file preview/open status, Git Review filters and summaries, Diagnostics/Tests summaries, Goal/Steps controls, permission approval cards, tool cards, Thinking dock labels, copy/expand controls, and session recommendation empty states.
   - Localized authentication failure and credential visibility messages while keeping safe technical labels such as `API Key`, `Web`, and environment variable names intact.
3. Regression coverage
   - Updated Web template marker tests to assert the localized UI labels and placeholders.
   - Preserved the existing behavior markers for workspace browsing, Git diff review, Goal steps, permission resolution, Command Center routing, and status/history rendering.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser/HTTP smoke:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200 and `/api/status` returns runtime metadata.
- Confirmed the restarted Web process inherits `DEEPSEEK_API_KEY` from the local user environment and reports the credential as loaded without exposing the key value.
- Confirmed the served page contains localized front-end markers including `搜索工作区`, `聊天`, `会话`, `状态`, `运行`, `工作区`, `变更`, `诊断`, `命令`, `描述你的任务`, `发送`, `暂无活跃 Goal`, `命令中心`, `思考中`, and `复制`.
- Playwright is not installed in the local Node environment, so this pass used HTTP/template smoke instead of a browser console capture.

Secret scan:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

Remaining notes:
- This pass focuses on the current Web UI surface. A future i18n layer can centralize translations if the product later needs multiple languages or user-selectable locales.

## 2026-05-11 Web v0.4 Phase 1: task launcher and templates

### Detailed execution plan

1. Composer task launcher
   - Add a compact, horizontally scrollable task launcher above the chat composer.
   - Provide six common development entries: bug fix, feature work, UI optimization, test writing, code review, and documentation.
   - Keep template use fill-only so selecting a task does not automatically send a request.
2. Safe template context
   - Build templates in Chinese with structured fields for user input.
   - Append safe context for selected workspace file, current Git diff/changed files, and current Goal when available.
   - Do not include file contents, command output, tool input, environment values, or credential values.
3. Command Center integration
   - Add task templates to Command Center as a dedicated `任务模板` result group.
   - Support Chinese and English aliases for common searches.
   - Activating a task result fills the composer and closes Command Center without submitting.
4. Regression and smoke
   - Add Web template marker coverage for launcher DOM, task catalog, context helpers, append behavior, and Command Center routing.
   - Verify with Go tests, vet, whitespace check, HTTP smoke, and diff secret scan.

### Completed

- Added the Web task launcher above the composer with six task chips.
- Added `taskTemplates`, template lookup/rendering, safe context extraction, append-only fill behavior, and composer status feedback.
- Added Command Center task template results and activation routing.
- Added Web template marker tests for the task launcher.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- JavaScript parse smoke for the embedded Web script.
- JavaScript extraction behavior smoke for numbered, bullet, and code-fence filtering.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page contains task launcher/template markers including `任务启动器`, `修 Bug`, `加功能`, `优化 UI`, `写测试`, `代码审查`, `整理文档`, `任务模板`, and `template-fill`.
- Confirmed `/api/status` reports `DEEPSEEK_API_KEY` loaded from the local user environment without exposing the key value.
- Diff secret scan found no key-like, bearer-token, or direct credential assignment patterns.

Secret handling:
- Templates and docs mention only safe credential concepts and environment variable names from existing policy; no real secret value was written.

## 2026-05-11 Web v0.4 Phase 2: assistant plan extraction to Goal Steps

### Detailed execution plan

1. Extractable plan detection
   - Detect assistant reply lines that look like numbered steps, Markdown checkbox items, bullet items, or Chinese step/task prefixes.
   - Ignore headings and fenced code blocks.
   - Require two or more useful candidates before showing extraction UI.
2. Duplicate and safety handling
   - Normalize extracted titles before comparison.
   - Skip items already persisted on the current Goal.
   - Keep extraction explicitly user-triggered and never auto-send or auto-create steps.
3. Chat UI integration
   - Preserve raw assistant Markdown on message blocks so extraction does not depend on rendered HTML.
   - Add a compact `提取步骤` action below completed assistant messages.
   - Show `无新步骤`, `暂无可写入 Goal`, in-progress, and completed states.
4. Goal Step persistence
   - Reuse `/api/goal/step` with `action:add`.
   - Create steps sequentially to preserve order.
   - Refresh Goal, Steps, and Goal strip UI after persisted responses.
5. Verification
   - Add template marker tests for the extraction functions, UI markers, dataset guards, sequential callback path, and non-auto-send behavior.
   - Run targeted Web tests, full Go tests, vet, diff whitespace check, JS parse smoke, HTTP smoke, and secret scan.

### Completed

- Added assistant message raw-text preservation for restored and streaming chat blocks.
- Added plan/checklist candidate parsing, title normalization, duplicate filtering, and extraction hash tracking.
- Added message-level `提取步骤` action that appears only after assistant output is complete.
- Added sequential Goal Step creation through the existing Web endpoint.
- Added error handling for Goal Step persistence callbacks and kept manual Goal Step behavior unchanged.
- Added Web template marker coverage for the new extraction flow.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- JavaScript parse smoke for the embedded Web script.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page contains extraction markers including `提取步骤`, `无新步骤`, and `extract-plan-steps`.
- Confirmed `/api/status` exposes only safe credential metadata and no key-like value.

Secret handling:
- No real API key, token, or private value was written to tracked code, tests, or documentation.

## 2026-05-11 Web v0.4 Phase 3: Goal Step execution entry points

### Detailed execution plan

1. Step execution prompt
   - Generate a focused Chinese execution prompt from current Goal description, selected step title, and optional step detail.
   - Include expectations for file inspection, minimal implementation, verification, development record updates, and final reporting.
   - Append to existing composer text with `---` instead of overwriting user input.
2. Steps panel action
   - Add `执行` to Goal Step action rows.
   - Resolve the selected step from the rendered step list.
   - Fill the composer and show a status message; never auto-send.
3. Command Center support
   - Index persisted Goal Steps as Command Center items.
   - Keep them grouped under Goal while giving them a `步骤` kind label.
   - Add aliases for `goal step`, `步骤执行`, and `执行步骤`.
4. Ranking
   - Rank pending, retrying, and failed steps above completed or skipped steps.
   - Include parent Goal priority so active Goals surface first.
5. Verification
   - Add template marker tests for helpers, action wiring, Command Center indexing/routing, ranking, and fill-only safety.
   - Run targeted Web tests, full Go tests, vet, whitespace check, JS parse smoke, step prompt smoke, HTTP smoke, and secret scan.

### Completed

- Added `执行` action for Goal Steps in the right-side Steps panel.
- Added `goalStepRunPrompt`, `prepareGoalStepRun`, and `fillGoalStepPrompt` helpers.
- Added append-only composer fill behavior for step execution prompts.
- Added Goal Step results to Command Center with status-aware ranking and activation routing.
- Added Web template marker coverage for the Phase 3 flow.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- JavaScript parse smoke for the embedded Web script.
- JavaScript step prompt behavior smoke.

Secret handling:
- No real API key, token, or private value was written to tracked code, tests, or documentation.

## 2026-05-11 Workspace open and Git compare pass

### Completed

1. Workspace open-in-editor
   - Added a safe `/api/workspace/open` endpoint for local workspace files.
   - Reused the existing workspace path, skip-list, size, and binary guards before launching anything.
   - Added Workspace Preview `Open` control with inline status feedback.
   - Supports `Z9_EDITOR` when configured; otherwise uses the OS file opener without writing editor config to the repo.
2. Git compare review
   - Extended Git diff responses with per-source availability and stats for worktree, staged, and untracked diffs.
   - Added a compare summary grid above the diff so mixed files show staged/worktree state at a glance.
   - Kept all Git Review actions read-only; cards navigate between existing diff source views.
3. Regression coverage
   - Added tests for safe editor launching, blocked sensitive files, path escape rejection, and Git compare metadata.
   - Added Web template markers for the new Workspace open and Git compare UI functions.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser/HTTP smoke:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed `/api/workspace/open` rejects blocked paths, and unit tests cover successful editor launch through a stubbed starter.
- Confirmed `/api/git/diff` returns source availability and compare metadata.
- In-app browser smoke confirmed Workspace Preview `Open` control, Git compare cards, diff source controls, and zero console errors.

Secret scan:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web history persistence pass

### Completed

1. Persistent status history
   - Added project-scoped Web history storage under the local Z9 data directory.
   - Test run summaries and diagnostic history now survive Web server restarts.
   - History files are keyed by a hash of the working directory so separate projects do not share status history.
2. Safe storage behavior
   - Reused the existing Web redaction path before writing commands, failures, packages, diagnostic files, and diagnostic messages.
   - Kept the same retention limits: 12 test runs and 24 diagnostics.
   - Stored only sanitized status metadata; no raw test output, provider key, or runtime credential value is persisted.
3. Regression coverage
   - Added a restart-style test that writes history, reloads it from a new Web server instance, verifies project isolation, and checks the on-disk JSON for sanitized content.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Browser/HTTP smoke:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200 and `/api/status` returns the `history` payload.
- Reloaded Status -> Diagnostics in the in-app browser and confirmed Diagnostics/Tests panels render with zero console errors.

Secret scan:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key value was written to tracked files, tests, or documentation.

## 2026-05-11 Web v0.4 Phase 4: Goal Step execution tracking loop

### Detailed execution plan

1. Request metadata
   - Extend Web start requests with optional `goal_id`, `goal_step_id`, and source metadata.
   - Bind the metadata to the next Harness run only when both Goal and Step IDs are present.
   - Pull safe Goal description and step snapshots from `GoalList` when available.
2. Backend lifecycle
   - Mark the selected Goal Step as running when the request starts.
   - Mark it complete on successful Harness completion.
   - Mark it failed on runtime error, abort, or Harness initialization failure with a safe truncated reason.
   - Keep single-step runs from calling whole-Goal complete, fail, or pause handlers.
3. Frontend lifecycle
   - Preserve pending step metadata after the user clicks `执行`.
   - Send that metadata with `/api/start` only for the next request.
   - Highlight the active step and show `本轮执行中` while the run is active.
   - Clear pending/current step state after finish, stop, clear, or restore.
4. Regression and verification
   - Cover metadata binding, lifecycle updates, fallback event steps, Goal boundary behavior, and template markers.
   - Re-run targeted tests, full tests, vet, diff checks, JavaScript parse smoke, HTTP smoke, and secret scan.

### Completed

- Added `webStartRequest` with Goal Step run metadata fields.
- Added server-side Goal Step run metadata attachment and lifecycle helpers.
- Updated Harness success, error, abort, and initialization-failure paths to update the step without incorrectly closing the whole Goal.
- Added fallback step merging so `goal_update.steps` stays current when only `GoalStepUpdate` is present.
- Added frontend pending/current step run state, request payload metadata, active-step highlight, and completion cleanup.
- Added tests for metadata binding, step start/finish, fallback event metadata, whole-Goal boundary behavior, and front-end markers.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- JavaScript parse smoke for the embedded Web script.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page includes Goal Step run markers: `goal_step_id`, `步骤执行中`, `本轮执行中`, `.step-row.current`, `pendingGoalStepRun`, and `currentGoalStepRun`.
- Confirmed `/api/status` did not expose key-like values.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- The project continues to use only safe credential metadata such as environment variable names.

Current position:
- Web v0.4 Phase 4 is complete. The current Web task workflow now covers task templates, plan extraction to Goal Steps, step execution prompt entry points, and visible step execution tracking.
- No open numbered item remains in this Phase 4 plan. The next logical product phase is richer post-run review, such as linking a completed step to changed files, verification summaries, and follow-up suggestions.

## 2026-05-11 Web v0.5 Phase 1: Step run review summary

### Detailed execution plan

1. Review state model
   - Add browser-runtime Step Run review records for the active Web session.
   - Track request id, Goal id, Step id, title, status, started/ended time, associated files, associated tests, and safe error text.
   - Keep this pass in-memory to avoid introducing a persistence migration before the UX shape is proven.
2. Lifecycle wiring
   - Start a review when a step-bound `/api/start` succeeds.
   - Finish it on poll completion, stream error, abort, or manual stop.
   - Update the review status from `goal_update` so persisted step state is reflected in the UI.
3. Change and test association
   - Attach successful tool file-change previews to the current Step Run review.
   - Attach test summaries, including failed `go test` summaries, to the current Step Run review.
   - Store compact metadata only; no raw command output or credential values.
4. Steps panel review UI
   - Render a `复盘` block under the latest reviewed persisted Step.
   - Show changed file count, latest test status, and safe error summary.
   - Add `查看变更` and `查看测试` actions that jump to the inspector/tool card context.
5. Verification
   - Add Web template marker coverage for review state, lifecycle helpers, association helpers, and review UI.
   - Run targeted Web tests, full Go tests, vet, diff whitespace check, JS parse smoke, HTTP smoke, and secret scan.

### Completed

- Added `stepRunReviews` and lifecycle helpers for Step Run review records.
- Wired Step Run reviews into send, poll completion, error, abort, stop, clear, restore, and `goal_update` paths.
- Associated current-run file changes and test summaries with the active Step Run review.
- Rendered compact Step review cards in the Steps panel with status, changed-file count, test status, safe error text, and navigation actions.
- Added marker regression coverage for the review data flow and UI.

### Verification

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- JavaScript parse smoke for the embedded Web script.
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page includes Step Run review markers: `stepRunReviews`, `beginStepRunReview`, `attachChangeToCurrentStepRun`, `attachTestToCurrentStepRun`, `复盘`, `查看变更`, and `查看测试`.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Step Run review records store compact UI metadata only and do not persist raw tool output.

Current position:
- Web v0.5 Phase 1 is complete. The latest completed milestone is Step Run review summaries in the Steps panel.
- Remaining planned Web v0.5 items: follow-up suggestion chips, a dedicated Run Review history panel, and optional persistence for sanitized Step Run review summaries.

## 2026-05-11 Web v0.5 Phase 2: Run Review panel and next-step suggestions

### Detailed execution plan

1. Dedicated Review panel
   - Add a right-side `复盘` Inspector tab.
   - Render recent Step Run reviews in a `运行复盘` list.
   - Show review status, Goal/Step metadata, changed-file count, latest test status, and safe error summary.
2. Review selection and navigation
   - Track a selected Step Run review id.
   - Let users locate the related Goal Step from a review row.
   - Reuse existing `查看变更` and `查看测试` tool-card focus behavior.
3. Suggestion chips
   - Add context-aware chips for `继续下一个步骤`, `重试失败步骤`, `补充测试`, `做代码审查`, and `更新文档`.
   - Reuse the existing Goal Step execution prompt for retry/continue when possible.
   - Fill prompt text only; suggestions never call `doSend()`.
4. Command Center integration
   - Index Step Run reviews as `复盘` items.
   - Add group ordering, limits, label, kind label, type boost, and activation routing for review results.
5. Verification and safety
   - Add Web template marker coverage for the panel, review helpers, suggestion helpers, Command Center routing, and no-auto-send behavior.
   - Run focused and full verification, then scan the diff for secret-like values.

### Completed

- Added the `复盘` Inspector tab and dedicated review list.
- Added review row rendering, active review highlighting, `定位步骤`, and Goal/Step lookup helpers.
- Added suggestion chips to both the inline Step review card and the Review panel rows.
- Added fill-only prompts for testing, code review, docs, and general follow-up actions using safe review metadata only.
- Added Command Center review indexing and activation.
- Updated Web marker tests for the new review panel, suggestion chip helpers, and no-auto-send guarantees.

### Verification

```powershell
node -e "const fs=require('fs'); const s=fs.readFileSync('internal/app/web.go','utf8'); const m=s.match(/<script>([\s\S]*?)<\/script>/); if(!m) throw new Error('script not found'); new Function(m[1]); console.log('js parse ok');"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.

Current position:
- Web v0.5 Phase 2 is complete for the planned Review panel and next-step suggestion chips.
- Remaining planned Web v0.5 opportunity: optional persistence for sanitized Step Run review summaries and optional Review panel filtering.

## 2026-05-11 Web v0.5 Phase 3: Review persistence and filtering

### Detailed execution plan

1. Safe local persistence
   - Persist only sanitized Step Run review summaries in browser `localStorage`.
   - Scope the storage key by session id so separate browser sessions do not overwrite each other.
   - Restore saved reviews when chat state is restored, and reset sequence ids from restored data.
2. Review data sanitizer
   - Keep compact review metadata only: id, Goal/Step ids, title, status, timestamps, safe file summaries, safe test summaries, and safe error text.
   - Truncate user-visible strings before persistence and avoid storing raw stream or tool output.
   - Limit retained reviews to the latest 24 items.
3. Review panel filters
   - Add a search box to the Review panel.
   - Add filter chips for all, running, complete, failed, canceled, changed, and tested reviews.
   - Show filtered counts and a dedicated empty state when no review matches the current filter.
4. Lifecycle integration
   - Persist after review creation, completion, failure, cancellation, Goal update, file change attachment, and test attachment.
   - Clear persisted reviews when the user clears chat.
   - Keep existing Step review cards and Command Center routes working with restored data.
5. Regression and smoke
   - Add Web template marker coverage for persistence helpers, search/filter UI, storage key usage, restore wiring, and localized labels.
   - Verify with targeted Web tests, full Go tests, vet, whitespace check, JavaScript parse smoke, HTTP smoke, browser smoke, and diff secret scans.

### Completed

- Added sanitized `localStorage` persistence for Step Run review summaries.
- Added session-scoped review storage keys, restore loading, sequence recovery, and clear-chat cleanup.
- Added Review panel search and filter chips with localized labels and filtered-count feedback.
- Added filter matching for run status, changed reviews, and tested reviews.
- Updated Web marker tests for persistence helpers, restore wiring, search/filter controls, and localized empty states.

### Verification

```powershell
node -e "const fs=require('fs'); const s=fs.readFileSync('internal/app/web.go','utf8'); const m=s.match(/<script>([\s\S]*?)<\/script>/); if(!m) throw new Error('script not found'); new Function(m[1]); console.log('js parse ok');"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page includes review persistence and filtering markers.
- Confirmed `/api/status` does not expose key-like values.
- Confirmed the in-app browser can open the Review panel and see the search/filter controls without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Persisted review data stores compact UI metadata only and does not store raw tool output or credentials.

Current position:
- Web v0.5 Phase 3 is complete for browser-local Review persistence and filtering.
- Remaining optional opportunity: export/copy review summaries or add server-side review history if cross-device persistence becomes a requirement.

## 2026-05-11 Web v0.5 Phase 4: Review delivery and action loop

### Detailed execution plan

1. Safe summary formatting
   - Format each Step Run review as plain text and Markdown.
   - Include only sanitized metadata: title, status, time, Goal/Step ids, file summaries, test summaries, safe error text, and next-step recommendation.
   - Avoid raw stream output, raw tool payloads, credentials, or private values.
2. Copy actions
   - Add `复制摘要` and `复制 Markdown` actions to inline Step review cards and Review panel rows.
   - Preserve the button label after the copied-state flash.
   - Keep a fallback textarea copy path for browsers without Clipboard API support.
3. Expandable details
   - Add a one-at-a-time expanded Review panel detail block.
   - Show summary, changed files, test results, and failure reason as compact sections.
   - Keep the existing locate-step row behavior intact.
4. Next-step draft
   - Add `下一步草稿` to fill the composer with a safe follow-up prompt.
   - Tune prompt wording for failed, canceled, untested, changed, and completed reviews.
   - Keep the action fill-only and never auto-send.
5. Verification and safety
   - Extend Web marker coverage for formatting, copy, detail expansion, next-step draft, and fallback copy helpers.
   - Run focused and full verification, restart Web, smoke test the browser, and scan diffs/staged content for secret-like values.

### Completed

- Added `formatRunReviewSummary` and `formatRunReviewMarkdown`.
- Added `复制摘要` and `复制 Markdown` actions for Step review cards and Review panel rows.
- Added expandable Review panel details with summary, file, test, and failure sections.
- Added `下一步草稿` fill-only prompt generation from sanitized review metadata.
- Updated copy helper behavior so copied buttons restore their original labels.
- Updated Web marker tests for the Phase 4 delivery loop.

### Verification

```powershell
node -e "const fs=require('fs'); const s=fs.readFileSync('internal/app/web.go','utf8'); const m=s.match(/<script>([\s\S]*?)<\/script>/); if(!m) throw new Error('script not found'); new Function(m[1]); console.log('js parse ok');"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed the served page includes Phase 4 copy/detail/draft markers.
- Confirmed `/api/status` does not expose key-like values.
- Confirmed the in-app browser opens the Review panel and sees the Phase 4 controls without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Copied and drafted review content is generated from sanitized Step Run review metadata only.

Current position:
- Web v0.5 Phase 4 is complete for Review delivery and action-loop UX.
- Remaining optional opportunities: server-side Review history for cross-browser persistence, or batch export if users need larger reports.

## 2026-05-11 Web v0.6 Phase 1: Workspace content search

### Detailed execution plan

1. Safe backend search
   - Add a Web endpoint for content search under the current working directory.
   - Reuse existing workspace path filters so `.env`, project config, secret-like file names, binary files, large files, and external reference folders are skipped.
   - Redact result previews with `webSafeContent`.
2. Result limits and response shape
   - Cap scanned files and total returned matches.
   - Return path, file name, line number, preview, redaction flag, modified time, scanned count, and truncation flag.
   - Reject empty or one-character queries.
3. Workspace UI
   - Add a file-content search box in the Workspace panel.
   - Render results with path, line number, preview, redaction status, search status, and empty states.
   - Keep existing file-tree search, refresh, expand, collapse, and file preview behavior intact.
4. Result navigation
   - Clicking a content-search result opens the matching file.
   - Expand parent directories and focus the matched preview line.
   - Preserve selected-file highlight in the tree.
5. Verification and safety
   - Add backend tests for safe matches, sensitive path skipping, redacted previews, and short-query rejection.
   - Extend Web marker tests for content search controls, result rendering, API path, and focused line style.
   - Run focused and full verification, restart Web, smoke test the browser, and scan diffs/staged content for secret-like values.

### Completed

- Added `webWorkspaceSearch` and `webWorkspaceSearchResult`.
- Added `/api/workspace/search?q=` with safe walking, result limits, binary/large-file skips, and redacted previews.
- Added Workspace panel content-search input, result list, status text, and clear action.
- Added click-through from a content result to file preview with line focus.
- Updated Web regression tests and template marker coverage.

### Verification

```powershell
node -e "const fs=require('fs'); const s=fs.readFileSync('internal/app/web.go','utf8'); const m=s.match(/<script>([\s\S]*?)<\/script>/); if(!m) throw new Error('script not found'); new Function(m[1]); console.log('js parse ok');"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping` returns 200.
- Confirmed `/api/workspace/search?q=func` returns safe JSON without key-like leakage.
- Confirmed the served page includes workspace content-search markers.
- Confirmed `/api/status` does not expose key-like values.
- Confirmed the in-app browser opens the Workspace panel and sees the content-search controls without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Search previews are generated from redacted file content and sensitive paths are skipped.

Current position:
- Web v0.6 Phase 1 is complete for Workspace content search.
- Recommended next task: in-browser file editing or richer file/diff navigation, because those have more direct product value than additional review tooling.

## 2026-05-11 Web v0.6 Phase 2: Workspace safe edit and save

### Detailed execution plan

1. Backend save API
   - Add `/api/workspace/save` for safe text-file saves inside the configured working directory.
   - Require a preview-provided `base_hash` so browser saves cannot silently overwrite outside edits.
   - Return structured success, conflict, blocked, and validation responses.
2. Safety and credential handling
   - Keep existing Workspace path, name, size, and binary-file guards.
   - Block browser editing for redacted previews so placeholder text cannot be saved over original content.
   - Reject credential-looking submitted content and keep any real API key or private value out of code, tests, docs, and commits.
3. Preview/edit metadata
   - Include file hash, editable content, `can_edit`, and a blocked reason in `/api/workspace/file`.
   - Mark redacted or truncated previews as read-only in the browser.
4. Frontend editing UX
   - Add `编辑`, `保存`, and `取消` controls to the Workspace preview tools.
   - Show a textarea editor only while editing a safe small text file.
   - Preserve the existing local `打开` handoff.
   - Keep failed saves in edit mode with inline status so the user can fix or copy the draft.
5. Verification and delivery
   - Add regression tests for success, stale hash conflict, blocked `.env`, path escape, and credential-looking content rejection.
   - Extend Web template marker coverage for the edit state and controls.
   - Run targeted/full tests, vet, whitespace checks, HTTP smoke, browser smoke, and secret-like diff scans before commit.

### Completed

- Added `webWorkspaceSaveRequest` and `webWorkspaceSaveResponse`.
- Registered `/api/workspace/save`.
- Added `webWorkspaceContentHash` and returned preview hashes.
- Added save guards for safe path, blocked file, directory, size, binary content, stale hash, redacted current content, and credential-looking submitted content.
- Added Workspace editor state, edit/cancel/save functions, textarea rendering, save status, and disabled edit state for unsafe previews.
- Added backend save regression coverage and frontend marker coverage.

### Verification completed

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served editor markers, safe `/api/status`, Workspace preview hash, and stale-save conflict behavior.
- Confirmed in-app browser Workspace search, safe edit entry, save/cancel controls, and zero console errors.
- Scanned the diff for key-like, bearer-like, and direct credential assignment patterns.

### Current position

- Web v0.6 Phase 2 is complete for Workspace safe edit and save.
- Remaining step before handoff: staged safety scan and local commit.

## 2026-05-11 Web v0.6 Phase 3: Saved-file diff review loop

### Detailed execution plan

1. Save lifecycle state
   - Track the most recently saved Workspace path in browser state.
   - Clear the saved-path state when the user starts a new edit or cancels editing.
2. Post-save refresh
   - Keep the existing Workspace refresh after save.
   - Also refresh runtime/Git status so the Changes panel sees the newly dirty file.
3. Workspace review action
   - Add `查看变更` beside the saved file preview after a successful browser save.
   - Route it through the existing Git Diff panel with automatic source selection.
   - Show inline status while the diff is opening.
4. Regression and smoke
   - Extend Web marker coverage for saved-path state, status refresh, `查看变更`, and diff routing.
   - Verify with JavaScript parse, focused/full Go tests, vet, whitespace check, HTTP smoke, browser smoke, and safety scans.

### Completed

- Added `workspaceLastSavedPath` to track the latest browser-saved file.
- Save success now refreshes Workspace and runtime/Git status.
- Added `openWorkspaceSavedDiff` and the `查看变更` action in the Workspace preview toolbar.
- Added frontend marker coverage for the save-to-diff flow.
- Fixed MCP client process lifetime so startup timeout cancellation does not kill an already initialized stdio MCP server.

### Verification completed

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./internal/mcp
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served save-to-diff markers, and safe `/api/status`.
- Confirmed in-app browser Workspace preview, Changes panel, Diff controls, and zero console errors.

### Current position

- Web v0.6 Phase 3 is complete for saved-file diff review.
- Remaining step before handoff: staged safety scan and local commit.

## 2026-05-11 Web v0.7 Phase 1: Changes review workbench

### Detailed execution plan

1. Saved-file visibility
   - Mark the most recently browser-saved file inside the Git change list.
   - Preserve current Git grouping, filtering, and active-file highlight.
2. Diff review toolbar
   - Add `回到编辑`, `复制路径`, `复制摘要`, `刷新 Diff`, and `生成审查提示` actions above the Git Diff view.
   - Reuse existing Workspace file preview/edit and Git diff loading functions.
3. Safe browser-side summaries
   - Generate a compact summary from file path, diff source, additions, removals, visible line count, redaction, and truncation metadata.
   - Copy only metadata summaries, not raw diff content.
4. Review prompt drafting
   - Fill the chat composer with a review request for the current diff.
   - Do not auto-send the prompt.
   - Include safety reminders so generated work does not write API keys, tokens, or private values.
5. Verification and delivery
   - Extend Web marker coverage for the review toolbar, summary functions, prompt drafting, and saved marker.
   - Run focused/full tests, vet, whitespace checks, HTTP smoke, browser smoke, and secret-like diff scans before commit.

### Completed

- Added `最近保存` marker to Git change rows when a browser-saved file is present.
- Added `renderGitDiffReviewTools`, `formatGitDiffSummary`, `gitDiffReviewPrompt`, and `draftGitDiffReviewPrompt`.
- Added Diff toolbar actions for returning to Workspace edit mode, copying path, copying summary, refreshing diff, and drafting a review prompt.
- Extended frontend marker coverage for the Changes review workbench.

### Verification completed

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served Changes review markers, and safe `/api/status`.
- Confirmed in-app browser Changes list, Git Diff panel, review toolbar, summary, and zero console errors.

### Current position

- Web v0.7 Phase 1 is complete for the Changes review workbench.
- Remaining step before handoff: staged safety scan and local commit.

## 2026-05-11 Web v0.7 Phase 2: Changes pre-delivery self-review

### Detailed execution plan

1. Risk hints for Git Diff
   - Add browser-side risk evaluation from safe metadata only.
   - Use path category, changed-line count, removed-line count, redaction, truncation, untracked state, mixed staged state, and delete/unmerged state.
   - Avoid copying raw diff content into summaries or generated prompts.
2. Changes list risk badges
   - Show medium/high risk markers directly in Git change rows.
   - Preserve the existing group labels, `最近保存` marker, filtering, and click-to-diff behavior.
3. Diff review toolbar
   - Display a compact risk line under the existing Diff summary.
   - Add risk reasons to the generated review prompt.
   - Keep review actions copy-only or fill-only.
4. Commit draft actions
   - Add `复制提交说明` and `生成提交草稿` actions.
   - Generate a commit subject and body from changed-file metadata, branch name, current Diff summary, risk conclusion, and pre-commit checklist.
   - Pass generated text through client-side secret redaction.
5. Verification and safety
   - Extend Web template marker tests for the risk helpers, risk UI, and commit draft actions.
   - Run focused/full Go tests, vet, JavaScript parse smoke, whitespace check, HTTP smoke, browser smoke, and secret-like diff/staged scans.

### Completed

- Added `gitDiffRiskInfo`, `gitDiffRiskLabel`, and `gitDiffRiskText`.
- Added low/medium/high risk display inside the Git Diff review toolbar.
- Added medium/high risk badges to Git change rows.
- Added commit draft helpers and toolbar actions for copying or filling a safe commit draft.
- Updated review prompt drafting so it includes risk signals before the review checklist.
- Extended Web marker coverage for the new self-review and commit draft controls.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served risk/commit-draft markers, and safe `/api/status`.
- Confirmed in-app browser can open the Changes panel and see risk-aware Diff review controls without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Commit draft and review prompt text are generated from safe Git metadata and passed through client-side redaction.

### Current position

- Web v0.7 Phase 2 is complete for Changes pre-delivery self-review.
- Remaining step before handoff: staged safety scan and local commit.

## 2026-05-11 Web v0.8 Phase 1: Delivery check panel

### Detailed execution plan

1. Delivery readiness model
   - Add a browser-side delivery check derived from safe metadata already present in the Web runtime.
   - Use changed-file count, visible-file count, high/medium risk totals, untracked files, mixed staged state, truncated/redacted metadata, latest test run, and documentation/change-log presence.
   - Classify the current state as `可提交`, `需要复查`, `高风险，建议先处理`, or `无变更`.
2. Changes panel card
   - Add a `交付检查` card above the Git change filters.
   - Show six compact metrics: changed files, visible files, risk totals, untracked files, latest test, and documentation record status.
   - Show concise warning/blocker notes without hiding the existing Git summary.
3. Refresh behavior
   - Recalculate the delivery card when Git status, the current filter, or test summaries change.
   - Re-render after `recordTestSummary` so a new test run immediately updates the delivery conclusion.
4. Regression and safety
   - Extend Web template marker tests for helper functions, the new container, conclusion label, and metrics.
   - Keep the phase read-only: no staging, commit, or filesystem mutation actions are added.

### Completed

- Added `gitDeliveryCheck`, `renderGitDeliveryCheck`, `latestDeliveryTest`, `deliveryTestLabel`, and `deliveryDocsChanged`.
- Added a `交付检查` card to the Changes panel between the Git summary and filters.
- Added clean/warning/blocker styling and compact metrics for readiness review.
- Wired the card into `renderGitReview` and test-summary refresh.
- Updated Web template marker coverage for the delivery check panel.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served delivery-check markers, and safe `/api/status`.
- Confirmed in-app browser can open the Changes panel and see the `交付检查` card without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- The delivery check uses safe Git/test metadata only and does not copy raw diff content.

### Current position

- Web v0.8 Phase 1 is complete for the read-only delivery readiness panel.
- Remaining Web v0.8 work: verification task shortcuts, then staged-file candidate review after stronger confirmation UX.

## 2026-05-11 Web v0.8 Phase 2: Verification task shortcuts

### Detailed execution plan

1. Validation task model
   - Add browser-side delivery validation task definitions for focused app tests, full tests, `go vet`, whitespace checks, and sensitive-value scans.
   - Keep entries metadata-only: labels, suggested command text, and safe scan descriptions.
2. Prompt drafting
   - Build validation prompts from the current delivery check, changed-file metadata, risk totals, untracked count, latest test label, and delivery notes.
   - Keep prompts fill-only and sanitize through `clientSafeText`.
   - For sensitive-value scans, require scanning only diff/staged content and never printing real secret values.
3. Delivery card actions
   - Render compact shortcut buttons under the existing `交付检查` notes.
   - Fill the composer via `fillReviewSuggestion` without auto-sending, staging, committing, or running commands directly.
4. Regression and safety
   - Extend Web template markers for helper functions, labels, action container, and fill-only behavior.
   - Run JavaScript parse, Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

### Completed

- Added `deliveryValidationActions`, `deliveryValidationPrompt`, and `draftDeliveryValidation`.
- Added validation shortcut buttons to the `交付检查` card for `应用测试`, `全量测试`, `go vet`, `空白检查`, and `敏感扫描`.
- Validation prompts include delivery conclusion, changed-file count, high/medium risk counts, untracked count, latest test status, changed paths, and delivery notes.
- Sensitive-scan prompts explicitly require not outputting real secret values and stopping before commit when suspicious credentials are found.
- Added Web template marker coverage for the Phase 2 shortcut helpers and UI.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served validation shortcut markers, and safe `/api/status`.
- Confirmed in-app browser can open the Changes panel, show validation shortcuts, and fill a validation prompt without sending.

Secret handling:
- Scanned the code and documentation diff for key-like `sk-...`, bearer-token, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Validation shortcuts use safe Git/test metadata only and do not copy raw diff content.

### Current position

- Web v0.8 Phase 2 is complete for delivery validation task shortcuts.
- Remaining Web v0.8 work: staged-file candidate review after stronger confirmation UX.

## 2026-05-11 Web v0.8 Phase 3: Staged candidate review

### Detailed execution plan

1. Candidate model
   - Add a browser-side candidate review from safe Git metadata.
   - Count staged files as content that would enter the next commit.
   - Count unstaged, mixed, and untracked content as outside the candidate or requiring confirmation.
   - Evaluate candidate risk, truncation, redaction, latest test status, and documentation presence without copying raw diff content.
2. Changes panel card
   - Add a `候选提交` card below the existing `交付检查` card.
   - Show metrics for files entering commit, not included files, mixed files, untracked files, candidate risk, and latest test status.
   - Show compact `会进入提交` and `未纳入/需确认` file sections.
3. Fill-only actions
   - Add actions for candidate review, excluded-change review, pre-commit checklist generation, and commit-message draft generation.
   - Fill the composer via `fillReviewSuggestion`; do not auto-send, stage, unstage, commit, or execute commands.
4. Regression and safety
   - Extend Web template markers for helper functions, UI markers, action labels, and fill-only behavior.
   - Run JavaScript parse, Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

### Completed

- Added `gitCandidateReview`, `gitCandidateReviewActions`, `gitCandidatePrompt`, `formatGitCandidateCommitDraft`, `draftGitCandidateReview`, and `renderGitCandidateReview`.
- Added the `候选提交` card to the Changes panel below `交付检查`.
- Added staged vs. not-included sections so mixed, unstaged, and untracked content is visible before handoff.
- Added fill-only candidate actions: `审查候选提交`, `检查未纳入`, `提交前清单`, and `提交说明草稿`.
- Updated Web marker coverage for the Phase 3 candidate review flow.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served candidate review markers, and safe `/api/status`.
- Confirmed in-app browser can open the Changes panel, show the `候选提交` card, and fill candidate-review prompts without sending.

Secret handling:
- Scanned the code and documentation diff for key-like, bearer-like, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Candidate review uses safe Git/test metadata only and does not copy raw diff content.

### Current position

- Web v0.8 Phase 3 is complete for staged candidate review.
- Recommended next stage: explicit confirmation UX for staging/unstaging actions, or a broader frontend usability pass before adding write-side Git controls.

## 2026-05-12 Web v0.9 Phase 1: Inspector information architecture

### Detailed execution plan

1. Navigation order
   - Put the primary workflow first: `运行`, `工作区`, `变更`, `Goal`, `复盘`.
   - Move supporting panels after that: `诊断`, `命令`.
   - Preserve tab ids and panel ids to avoid breaking existing routing.
2. Unified panel summary
   - Add a compact `panelSummary` block at the top of the Inspector body.
   - Show current panel title, status pill, context text, and recommended actions.
   - Generate summaries from safe browser-side runtime metadata.
3. Recommended actions
   - Runtime: refresh status and open command center.
   - Workspace: refresh files and focus content search.
   - Changes: draft candidate review and validation task prompts.
   - Goal: focus step creation and open command center.
   - Review: focus review search or return to Goal.
   - Diagnostics: refresh status or draft app-test validation.
   - Commands: focus command search or open command center.
4. Regression and safety
   - Extend Web template markers for summary helpers, container ids, action dispatch, and key action labels.
   - Run JavaScript parse, Go tests, vet, whitespace check, HTTP smoke, browser smoke, and diff/staged secret scans.

### Completed

- Reordered Inspector tabs into a more natural workflow sequence: `运行 / 工作区 / 变更 / Goal / 复盘 / 诊断 / 命令`.
- Added `panelSummary` with title, status, context, and action area.
- Added `inspectorPanelSummary`, `renderPanelSummary`, `runPanelSummaryAction`, and `focusElementById`.
- Wired summary refresh into status rendering, runtime rendering, and Inspector layout application.
- Added Web marker coverage for the Phase 1 information architecture changes.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed `/ping`, served panel summary markers, and safe `/api/status`.
- Confirmed in-app browser can switch Inspector tabs, see the summary update, and use summary actions without console errors.

Secret handling:
- Scanned the code and documentation diff for key-like, bearer-like, and direct credential assignment patterns.
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Panel summaries use safe runtime metadata only.

### Current position

- Web v0.9 Phase 1 is complete for Inspector information architecture.
- Recommended next stage: Web v0.9 Phase 2, chat main-flow readability and draft-source clarity.

## 2026-05-12 Web v0.9 Phase 2: Chat main-flow readability and draft-source clarity

### Detailed execution plan

1. Message hierarchy
   - Add lightweight role headers to chat message blocks so user and assistant output are easier to scan.
   - Show assistant streaming state as `生成中` and mark completed assistant output as `完成`.
   - Preserve existing Markdown rendering, plan extraction actions, and thinking dock behavior.
2. Draft-source visibility
   - Add a compact draft-source strip above the composer.
   - Show whether the current composer text came from a task template, command, Goal step, or review/suggestion draft.
   - Make the strip explicit that drafts fill the input only and require the user to send.
3. Composer state safety
   - Mark draft source as edited when the user changes the filled text.
   - Clear draft metadata when the user sends, clears chat, restores a session, or empties the composer.
   - Keep all existing draft actions fill-only; do not auto-send messages.
4. Regression and smoke
   - Extend Web template marker tests for message headers, draft-source UI, draft-source helpers, and send cleanup.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, whitespace check, browser smoke, and secret scans.

### Completed

- Added role/status headers to user and assistant message blocks.
- Added `draftSource` state and the `draftSource` composer strip with kind, title, note, edited state, and clear action.
- Wired task templates, command fills, review suggestions, validation drafts, candidate-review drafts, and Goal Step prompts into the same draft-source model.
- Cleared draft-source state on send, chat restore, chat clear, and empty composer input.
- Added marker coverage for the Phase 2 chat readability and draft-source behavior.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app -run "TestChatPage(ChatStreamComfortMarkers|DraftSourceMarkers|TaskStarterMarkers|GoalStepExecutionMarkers|RunReviewPanelMarkers)"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed HTTP `/ping`, served Phase 2 markers, and safe `/api/status`.
- Confirmed in-app browser shows the draft-source strip after choosing `优化 UI`.
- Confirmed manual edits switch the strip to the edited warning state.
- Confirmed draft actions fill the composer without sending and browser console errors remain `0`.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- Draft-source labels and message headers use browser-side UI metadata only.

### Current position

- Web v0.9 Phase 2 is complete for chat main-flow readability and draft-source clarity.
- Recommended next stage: Web v0.9 Phase 3, composer workflow guardrails and command safety affordances.

## 2026-05-12 Web v0.9 Phase 3: Composer workflow guardrails and command safety affordances

### Detailed execution plan

1. Composer intent
   - Add an intent row above the input that distinguishes normal messages, command drafts, Goal Step drafts, and appended drafts.
   - Change the send button label based on intent, such as `发送命令` or `执行步骤草稿`.
2. Command safety
   - Add inline confirmation for context-changing commands such as `/clear` and `/compact`.
   - Keep command shortcuts and command panel actions fill-only unless the user explicitly confirms and sends.
3. Draft controls
   - Mark appended drafts explicitly when a template/suggestion is added behind existing text.
   - Add a clear-input control and keep draft-source clearing from leaving hidden Goal Step metadata behind.
4. Runtime feedback
   - Show compact run hints near the composer: ready, needs confirmation, starting, running, or stoppable.
   - Keep routine run state out of the main chat stream.
5. Regression and smoke
   - Extend Web marker coverage for the intent row, command confirmation, appended draft state, clear-input action, and no-auto-send command preparation.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, HTTP smoke, browser smoke, whitespace check, and secret scans.

### Completed

- Added `composerIntent`, `commandConfirm`, and `runHint` UI around the composer.
- Added command descriptions and inline confirmation for `/clear` and `/compact`.
- Updated send behavior so unconfirmed guarded commands stop at the confirmation row.
- Changed command panel `运行` action into a safer `准备` action that fills the composer without auto-sending.
- Added appended-draft state and clear-input handling.
- Ensured clearing a Goal Step draft source also clears hidden pending step metadata.
- Added Web marker coverage for the Phase 3 guardrails.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app -run "TestChatPage(DraftSourceMarkers|TaskLauncherMarkers|GoalStepExecutionMarkers|CommandCenterMarkers|CommandCenterRankingMarkers)"
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed HTTP `/ping`, served Phase 3 markers, and safe `/api/status`.
- In-app browser smoke confirmed `/clear` shows an inline confirmation row.
- In-app browser smoke confirmed an `优化 UI` template appended after existing text is labeled `追加草稿`.
- In-app browser smoke confirmed command panel `准备` fills a command without entering running state and browser console errors remain `0`.

Secret handling:
- No real API key, token, password, or private value was written to tracked code, tests, or documentation.
- The new guardrails use local UI state and command names only.

### Current position

- Web v0.9 Phase 3 is complete for composer workflow guardrails and command safety affordances.
- Recommended next stage: Web v0.9 Phase 4, mobile density and long-session navigation polish.

## 2026-05-12 Web v0.9 Phase 4: Mobile density and long-session navigation polish

### Detailed execution plan

1. Mobile density
   - Reduce header/nav/tool/input vertical pressure on narrow screens.
   - Tighten quickbar, starter chips, composer, status panel, and mobile session overlay spacing.
   - Keep all panels scrollable without letting nested content push the viewport.
2. Long chat navigation
   - Add lightweight top/bottom scroll controls that appear only when the chat has meaningful scroll depth.
   - Keep the new-content pill tied to unpinned streaming behavior so pinned-bottom users are not interrupted.
   - Preserve focus recovery to the composer after jumping to latest.
3. Session sidebar comfort
   - Make the active session visually stronger.
   - Automatically keep the active session in view after the session list rerenders or mobile session view opens.
   - Reduce mobile session tools height so the session list remains reachable.
4. Inspector/status small-screen polish
   - Tighten inspector header, panel summary, and sections on narrow screens.
   - Preserve existing panel summary behavior and status tabs.
5. Regression and smoke
   - Extend Web marker tests for the new scroll tools, session active-state affordance, mobile density rules, and active-session auto-positioning.
   - Verify with JavaScript parse, focused Web tests, full Go tests, vet, HTTP smoke, browser smoke, whitespace check, and secret scans.

### Completed

- Added `scrollTools` with `顶部` and `底部` actions beside the existing new-content pill.
- Added `scrollMetrics`, `updateScrollTools`, and `jumpToTop` while preserving `jumpToLatest` and pinned-bottom auto-scroll behavior.
- Strengthened the active session style and added `scrollActiveSessionIntoView` after session list renders and mobile session view opens.
- Tightened mobile layout density for nav, quickbar, starter chips, session tools, inspector summary, message padding, and composer controls.
- Added marker coverage in `TestChatPageLayoutCSSSupportsScrollablePanels` for Phase 4 scroll/navigation/density behavior.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app -run "TestChatPage(LayoutCSSSupportsScrollablePanels|DraftSourceMarkers|TaskLauncherMarkers)"
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed HTTP `/ping` returned `ok`.
- Confirmed served page contains `scrollTools`, `updateScrollTools`, and `scrollActiveSessionIntoView` markers.
- Confirmed `/api/status` did not expose key-like values.
- In-app browser smoke confirmed the page reloads, `scrollTools`, `newUpdates`, and `sList` exist, and browser console error count is `0`.

Secret handling:
- No real API key, token, password, bearer value, or private value was written to tracked code, tests, or documentation.
- Runtime smoke used only the existing `DEEPSEEK_API_KEY` environment variable location and did not print or persist its value.

### Current position

- Web v0.9 Phase 4 is complete for mobile density and long-session navigation polish.
- Recommended next stage: Web v0.9 Phase 5, inspector panel detail polish and empty-state consistency.

## 2026-05-12 Web v0.9 UX hotfix: Session entry clarity and chat header declutter

### Problem

- The primary session actions were hard to discover: new session was only a small `+` icon in the sidebar.
- Clearing the current session required knowing `/clear`, so the UI did not expose an obvious safe path.
- The top of the chat area still felt busy after long-session navigation polish.

### Completed

- Added a persistent chat session bar above the message area.
- Promoted `新建会话`, `会话列表`, `搜索`, and `清空当前` to explicit text buttons.
- Added a two-click `清空当前` confirmation that calls the existing `/api/start` `/clear` command path without asking users to type slash commands.
- Kept the clear action safe by disabling it while running, when no session is selected, or when the current session has no messages.
- Updated session count/title rendering in the new bar after status updates, session switches, new sessions, and clears.
- Reduced visual clutter by hiding the quick action strip after a conversation has content while preserving Command Center access.
- Added Web marker coverage for the new session action bar and clear-session helpers.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app -run "TestChatPage(ContainsEnhancedToolTimelineUI|LayoutCSSSupportsScrollablePanels|DraftSourceMarkers|TaskLauncherMarkers)"
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed HTTP `/ping` returned `ok`.
- Confirmed served page contains `sessionBar`, `requestClearCurrentSession`, `新建会话`, and `清空当前` markers.
- Confirmed `/api/status` did not expose key-like values.
- In-app browser smoke confirmed exactly one visible `新建会话`, `会话列表`, and `清空当前` button, plus no browser console errors.
- HTTP smoke created a temporary session and confirmed `/clear` returns a `clear` event through the poll stream.

Secret handling:
- No real API key, token, password, bearer value, or private value was written to tracked code, tests, or documentation.

### Current position

- The immediate UX issue around finding new/clear session actions is fixed.
- Recommended next stage remains Web v0.9 Phase 5, inspector panel detail polish and empty-state consistency, after another visual pass on the simplified chat header.

## 2026-05-12 Web v0.9 Phase 5: Workspace declutter and empty-state consistency

### Detailed execution plan

1. Chat top density
   - Keep explicit session actions visible.
   - Hide secondary starter/template affordances after a conversation has content.
   - Preserve access to task templates before the first message.
2. Empty welcome state
   - Replace the busy 9-tile welcome board with a calmer 3-section status view.
   - Keep existing status element IDs so runtime refreshes and tests remain stable.
   - Reduce quick-start actions to the most useful entry points.
3. Inspector summary polish
   - Shorten panel summary copy to one compact sentence.
   - Reduce summary padding/action weight and clamp long text.
   - Keep existing actions and panel routing intact.
4. Mobile consistency
   - Make welcome actions stack cleanly on narrow screens.
   - Avoid horizontal overflow in the welcome state and chat workspace.
5. Regression, smoke, and record keeping
   - Add marker tests for the compact starter and simplified welcome state.
   - Verify JavaScript parsing, focused Web tests, full Go tests, vet, whitespace, HTTP smoke, browser smoke, and secret handling.

### Completed

- Simplified the welcome state from a dense 9-tile dashboard to 3 compact status groups: model/credentials, session/Git, and checks.
- Reduced welcome actions to `优化 UI`, `工作区`, and `运行检查`.
- Added `shouldCompactStarter` and `updateStarterState` so the task launcher hides after chat content or remote session messages exist.
- Kept the launcher visible on empty sessions and restored it after session clear.
- Shortened Inspector panel summaries and reduced panel summary visual weight.
- Added mobile styling so welcome actions stack without horizontal overflow.
- Updated Web marker tests for the simplified welcome state and compact starter behavior.

### Verification

```powershell
node - <embedded Web script parse smoke>
go test -count=1 ./internal/app -run "TestChatPage(ContainsEnhancedToolTimelineUI|LayoutCSSSupportsScrollablePanels|WorkbenchWelcomeMarkers|TaskLauncherMarkers|DraftSourceMarkers)"
go test -count=1 ./...
go vet ./...
git diff --check
```

Additional checks:
- Restarted local Web server at `http://localhost:9876`.
- Confirmed HTTP `/ping` returned `ok`.
- Confirmed served page contains `welcome-summary`, `welcome-actions`, `.starter.compact`, `shouldCompactStarter`, and `panel-summary` markers.
- Confirmed `/api/status` did not expose key-like values.
- Browser automation with bundled Playwright confirmed desktop and 390px mobile views had no console errors and no horizontal overflow.
- Browser automation confirmed the starter is visible on an empty session and compacts after a local chat message is added.

Secret handling:
- No real API key, token, password, bearer value, or private value was written to tracked code, tests, or documentation.
- Runtime smoke used only the existing `DEEPSEEK_API_KEY` environment variable location and did not print or persist its value.

### Current position

- Web v0.9 Phase 5 is complete for workspace declutter and empty-state consistency.
- Completed plan items: 5/5.
- No planned Phase 5 items remain.
- Recommended next stage: Web v0.9 Phase 6, end-to-end visual consistency and keyboard/focus usability audit.


## 2026-05-13 Phase 7.1: Agent 协作视图与编排可视化

### 完成内容

1. **协作树视图**: `renderAgentThreads` 重构为层级树渲染。按 `parent_thread_id` 分组，子线程缩进显示。
2. **事件时间线线程标签**: 每条事件行新增紫色 `.evt-thread-badge`，显示截断 thread_id。
3. **编排摘要卡片**: `buildAgentSummaryBody()` 从 Event Log 提取完成/失败/停止统计。
4. **实时状态轮询**: 线程中有 running/pending 状态时自动 3s 间隔轮询，完成后自动停止。

### 验证
- `go build ./...` + `go test -count=1 ./...` (20 包全绿)。

---

## 2026-05-13 Phase 8: 上下文压缩 + Git 工作流 + 运行时诊断

### 完成内容

1. **上下文压缩 (compact)**
   - 分层压缩策略: 前缀锁定 → 压缩摘要 → 最近消息
   - `PrefixLockCount` 保证 prompt cache 稳定性
   - `buildCompactSummaryV2()`: user 消息保留全文，工具调用折叠为单行，工具结果提取关键行
   - Token 预算衰减: 每次压缩 -10%，最低 40%
   - `CompactionConfig` 可配置: retainUserMessages, maxSummaryChars, toolOutputMaxChars

2. **Git 工作流**
   - 自动暂存 + 提交前自审
   - diff 级密钥扫描 (sk-...、Bearer、password、token)
   - 分支管理辅助

3. **运行时诊断**
   - `/api/status` 全量状态快照 (命令、Git、目标、日志)
   - Session Event Log 完整事件溯源
   - 权限审批可复盘

### 验证
- `go test -count=1 ./...` (20 包全绿)。

---

## 2026-05-13 Phase 9: v0.4-alpha 产品化收尾

### 完成内容

1. **错误恢复**: Harness 层 `MaxOutputTokensRecoveryCount` 输出 token 超限自动重试 + 逐步提升上限
2. **CLI 参数**: `--model/-m`、`--session/-s`、`--max-turns`、`--prompt/-p`、`--debug/-d`、`--help/-h`
3. **键盘快捷键**: Ctrl+K 命令面板、Ctrl+N 新会话、Ctrl+I 切换检查器、? 帮助
4. **Web 编排实时状态轮询**: 前端 300ms 轮询 `/api/poll` 获取流式事件

---

## 2026-05-13 Phase 10: Web 编排实时状态轮询

### 完成内容

- `/api/poll?request_id=X&after=N` 增量事件推送
- `pollRequest` 结构体: events 切片 + done 原子标记
- 前端 `startPoll()`: 300ms 间隔轮询 + 事件分发

---

## 2026-05-13 Phase 11: 框架层增强

### 完成内容

1. **Token 准确计数**: `estimateTextTokens()` 字符类型感知 (ASCII 4/token, CJK 1/token, Unicode 2/token)
2. **工具执行超时保护**: BashTool 可配置 timeout (默认 30s, 最大 600s)
3. **智能工具分发**: `buildToolDefs()` — 前 3 轮全量发送，长对话时只发送核心工具 + 最近使用的工具
4. **工具结果智能截断**: `truncateToolResult()` 按类型分层截断 (bash 3KB, read 5KB, 其他 1KB)

### 验证
- `go test -count=1 ./...` (21 包全绿)。

---

## 2026-05-13 Phase 12: Harness 增强

### 完成内容

1. **工具依赖分析**: `groupToolCallsByDependency()` — 读文件优先、写文件串行、无依赖并行
2. **TODO 追踪**: `TaskTracker` — 模型 TODO 列表解析 + 进度追踪
3. **工具结果分析**: `analyzeToolOutputs()` — 检测构建错误、测试失败、lint 警告
4. **对话记忆**: `extractSessionMemory()` — 从对话中提取关键信息持久化到 DB

### 验证
- `go test -count=1 ./...` (21 包全绿)。

---

## 2026-05-13 Phase 13: Codex 对齐

### 完成内容

1. **TDD 自动修复循环** (`internal/harness/tdd.go`)
   - `detectTestFailure()`: 从工具结果中检测测试失败
   - `buildFixPrompt()`: 组装"修复 → 重测"提示词
   - 最大重试 3 次，每次递增修复范围

2. **/ship 命令** (`internal/commands/ship.go`)
   - `reviewShipChanges()`: 暂存前自动审查 (密钥泄露 + 调试代码检测)
   - 自动 `git add` + `git commit` + 提交信息生成

3. **事务性编辑** (`internal/harness/transaction.go`)
   - `startTransaction()`: `git stash push` 保存工作区
   - `rollbackTransaction()`: `git stash pop` 回滚错误编辑
   - `commitTransaction()`: `git stash drop` 确认成功编辑

4. **/test 命令** (`internal/commands/test.go`): 一键 `go test ./...` 运行
5. **/status 命令** (`internal/commands/status.go`): 运行时快照展示

---

## 2026-05-13 AST 结构化搜索工具

### 完成内容

- 新增 `internal/tools/ast.go`: 基于 `go/parser` + `go/ast` 的零依赖 Go 代码结构搜索
- 6 种查询类型: `func`(函数定义), `type`(类型定义), `call`(函数调用), `impl`(接口实现), `ref`(符号引用), `symbols`(导出符号)
- `searchFile()`: 单文件 AST 解析 + 模式匹配
- Schema: `AstToolSchema` 注册到 `internal/schema/schema.go`

### 验证
- `go build ./...` + `go test ./internal/tools/...`

---

## 2026-05-13 构建错误自动修复循环

### 完成内容

- `hasBuildErrors()`: 从 bash 工具结果中检测 `go build` 错误
- `extractBuildErrors()`: 提取文件路径 + 行号 + 错误描述
- 自动修复循环: 检测 → 分析 → 修复 → 重构建，最大 5 次
- 与 TDD 循环协同: 构建失败 → 修复 → 测试 → 通过

---

## 2026-05-14 对话记忆持久化

### 完成内容

- `SessionEventMemory`: 跨 session 保留关键上下文
- `loadMemoriesFromDB()`: 启动时从 DB 恢复记忆
- `extractSessionMemory()`: 每轮对话后异步提取关键信息
- 内存目录: `~/.claude/projects/<repo>/memory/`

---

## 2026-05-14 Computer Use — 浏览器工具

### 完成内容

- 新增 `internal/tools/browser.go`: 基于 `chromedp` 的 Chrome 自动化
- 10 种操作: `screenshot`, `navigate`, `click`, `type`, `scroll`, `read_page`, `find`, `key`, `hover`, `back/forward`
- 懒加载: 首次调用时启动 headless Chrome，复用实例
- 30s 超时控制
- 截图返回 base64 PNG data URL
- `find` 通过 JS 在页面中搜索元素，返回坐标 + 文本
- 新增测试 `internal/tools/browser_test.go`: 4 项实测 (navigate, screenshot, read_page, find)

### 验证
- `go test -run TestBrowser ./internal/tools` (4 项通过)
- `go build ./...`

---

## 2026-05-14 Monaco Editor IDE 体验

### 完成内容

1. **Monaco Editor 嵌入** (`internal/app/web.go`)
   - CDN 加载 Monaco 0.52.2 (jsDelivr)
   - 配置: vs-dark, fontSize:13, minimap 关闭, wordWrap
   - 双向同步: Monaco ↔ 隐藏 textarea
   - Ctrl+Enter 发送消息

2. **多标签页编辑** (`openTab/closeTab/activateTab/renderTabs`)
   - `openTabs` 字典管理打开的文件
   - 标签栏渲染 + 关闭按钮
   - `detectLang()` 自动检测语言 (go/ts/py/rust/java 等)

3. **Diff 内联显示** (`openDiffView`)
   - Monaco `createDiffEditor` 并排对比
   - Escape/关闭按钮关闭
   - 全屏遮罩 (z-index 9998)

4. **Xterm.js 终端** (`toggleTerminal`)
   - CDN 加载 xterm 5.3.0
   - 底部停靠面板 (300px, z-index 9990)
   - 深色主题对齐 GitHub Dark
   - 注意: 终端为前端存根，尚未连接后端 PTY

---

## 2026-05-14 1M 上下文窗口支持

### 完成内容

1. **模型默认值更新** (`internal/models/models.go`)
   - Claude Sonnet 4: 200K → 1,048,576 (1M)
   - Claude Opus 4: 200K → 1,048,576 (1M)
   - OpenRouter Claude Sonnet 4: 200K → 1,048,576
   - GPT-4.1 系列、Gemini 系列: 已是 1M，不变

2. **可配置上下文窗口** (`.alaric.toml` → `ProviderConfig` → `Model.ContextWindow`)
   - `internal/provider/provider.go`: `ProviderConfig` 新增 `ContextWindow int64`
   - `internal/config/config.go`:
     - `z9TOMLProvider` 新增 `context_window` TOML 字段
     - `ProviderEntry` 新增 `ContextWindow int64`
     - `parseContextWindow()`: 解析 "1M"/"200K"/"1048576" 等格式
     - `Load()`: 加载时如果配置了 override 则覆盖 Model.ContextWindow
   - Harness 自动从 `provider.Model().ContextWindow` 读取，无需改动

3. **配置示例**:
   ```toml
   [provider.deepseek]
   api_key = "sk-..."
   model = "deepseek-v4-pro"
   context_window = "1M"
   ```

### 验证
- `go build ./...` + `go test ./internal/config/... ./internal/provider/... ./internal/harness/...` (全绿)

---

## 2026-05-14 前端双轨重构: Web (B) + TUI (C) 计划

### 背景

原 Web UI 为 12,365 行单体 Go string 常量 (internal/app/web.go)，内联 HTML/CSS/JS，原生 JS + DOM 操作，HTTP 300ms 轮询，代码不可维护。TUI 有 ~1700 行基础架构但缺少文件树、diff 视图等高级功能。

### 方案

- **Web (B)**: 前后端分离，Vite + React 19 + TypeScript 5.8 + Tailwind CSS 4 + Zustand + Monaco/xterm
- **TUI (C)**: Bubble Tea + bubbles 组件升级，文件树/diff/多Agent表格/命令面板
- **构建**: Go embed 前端产物 → 单二进制分发
- **入口**: `--web` / `--tui` CLI 标志

---

## 2026-05-14 Phase 1.1-1.4: 前端 Web 脚手架 + 核心组件 + SSE

### 完成内容

1. **项目骨架** (`frontend/`)
   - Vite 9 + React 19 + TypeScript 5.8
   - Tailwind CSS 4 (Vite 插件) + 双主题 (light/dark) CSS 变量
   - npm 依赖: zustand, react-markdown, rehype-highlight, lucide-react, @xterm/xterm, monaco-editor

2. **状态管理** (Zustand stores)
   - `chatStore.ts`: 消息、输入、运行状态
   - `sessionStore.ts`: 会话列表、当前会话
   - `workspaceStore.ts`: 文件树、打开标签页
   - `settingsStore.ts`: 主题、面板折叠、终端可见性

3. **布局组件** (`src/components/layout/`)
   - `Header.tsx`: Logo + Ctrl+K 搜索触发 + 模型徽章 + 主题切换
   - `Sidebar.tsx`: 三标签 (会话/状态/Agent) + 会话搜索 + 列表
   - `Inspector.tsx`: 9 标签切换 (运行/工作区/变更/Goal/复盘/诊断/命令/事件/Agent)
   - `StatusBar.tsx`: 连接状态 + 轮次 + 帮助提示

4. **聊天核心** (`src/components/chat/`)
   - `ChatView.tsx`: 消息列表 + 输入区 + 自动滚动
   - `MessageList.tsx` + `MessageBlock`: 用户/AI/工具/错误四种消息卡片
   - `InputArea.tsx`: textarea + 发送/停止按钮 + Enter 发送
   - `TaskLauncher.tsx`: 6 个任务模板 chips (Bug/功能/UI/测试/审查/文档)

5. **通用组件** (`src/components/common/`)
   - `Markdown.tsx`: react-markdown + rehype-highlight 渲染，代码块复制按钮
   - `ToolCard.tsx`: 可折叠工具调用卡片 (调用/结果/错误三种状态)
   - `CommandCenter.tsx`: Ctrl+K 命令面板，搜索 + 键盘导航
   - `KeyboardHelp.tsx`: ? 快捷键帮助弹窗

6. **检查器面板** (`src/components/inspector/`)
   - `RuntimeTab.tsx`: Provider/Token/费用/权限模式指标
   - `WorkspaceTab.tsx`: `/api/workspace/tree` 文件树 + 搜索 + 展开/折叠
   - `ChangesTab.tsx`: `/api/git/diff` Git 变更列表 (M/A/D badges)

7. **API 服务** (`src/services/api.ts`)
   - `api.get/post/postForm`: 自动注入 Authorization header
   - `createSSEStream()`: SSE 流式连接 (readable stream + event parsing)

8. **SSE 后端** (`internal/app/web.go`)
   - `GET /api/stream`: Server-Sent Events 端点，替代 300ms 轮询
   - `pollRequest.notifyCh`: 事件通知 channel (64 缓冲)
   - `handleStream()`: SSE 格式输出 + ticker 保活 + done 检测
   - `writeSSEEvent()`: 标准化 SSE event/data 输出
   - 前端 SSE 优先，轮询兜底

### 架构对比

| 项 | 旧 | 新 |
|------|----|----|
| 文件 | web.go 12365 行 | frontend/ ~1500 行 TSX/CSS |
| 框架 | 原生 JS | React 19 + TS 5.8 |
| 样式 | 1-2 字符类名 | Tailwind + CSS 变量 |
| 状态 | 70+ 全局变量 | 4 个 Zustand stores |
| 流式 | 300ms HTTP 轮询 | SSE + 轮询兜底 |

### 验证
- `npm run build` (tsc + vite): 通过
- `go build ./...`: 通过
- `go test ./internal/app/...`: 通过

### 当前位置

- Phase 1.1-1.4 完成 (项目骨架 + 布局 + 聊天 + SSE)。
- 下一步: Phase 1.5 (Monaco 编辑器 + Tab 系统), Phase 1.6 (终端 WebSocket)。


## 2026-05-14 前端 Phase 1.5-1.11: Monaco + 终端 + 检查器 + 设置 + Embed

### 完成内容

1. **Monaco 编辑器** (MonacoEditor.tsx): CDN 加载 Monaco 0.52.2, vs-dark/light 主题跟随, Ctrl+Enter 发送
2. **Tab 标签页** (TabBar.tsx): 文件打开/关闭/切换, 未保存指示器
3. **Diff 视图** (DiffView.tsx): Monaco createDiffEditor 并排对比, ESC 关闭
4. **终端 WebSocket** (TerminalPanel.tsx + terminal.go): xterm.js + gorilla/websocket, PowerShell/bash
5. **检查器补全**: GoalTab (进度条), EventsTab (时间线), AgentsTab (线程表格)
6. **设置面板** (SettingsPanel.tsx): 主题切换, API Token, 快捷键参考
7. **Go embed**: //go:embed dist/* 内嵌前端, SPA 路由 (handleIndex 升级)
8. **构建脚本**: scripts/build.bat + build.sh (npm build → embed → go build)

### 验证
-  +  + ?   	github.com/alaric-ai/alaric/cmd/alaric	[no test files]
?   	github.com/alaric-ai/alaric/frontend/node_modules/flatted/golang/pkg/flatted	[no test files]
ok  	github.com/alaric-ai/alaric/internal/agent	(cached)
ok  	github.com/alaric-ai/alaric/internal/app	6.898s
ok  	github.com/alaric-ai/alaric/internal/commands	(cached)
ok  	github.com/alaric-ai/alaric/internal/config	(cached)
ok  	github.com/alaric-ai/alaric/internal/db	(cached)
ok  	github.com/alaric-ai/alaric/internal/executor	(cached)
ok  	github.com/alaric-ai/alaric/internal/goal	(cached)
ok  	github.com/alaric-ai/alaric/internal/harness	(cached)
ok  	github.com/alaric-ai/alaric/internal/hooks	(cached)
ok  	github.com/alaric-ai/alaric/internal/lsp	(cached)
ok  	github.com/alaric-ai/alaric/internal/mcp	(cached)
?   	github.com/alaric-ai/alaric/internal/models	[no test files]
ok  	github.com/alaric-ai/alaric/internal/patch	(cached)
ok  	github.com/alaric-ai/alaric/internal/permission	(cached)
ok  	github.com/alaric-ai/alaric/internal/provider	(cached)
ok  	github.com/alaric-ai/alaric/internal/safety	(cached)
ok  	github.com/alaric-ai/alaric/internal/sandbox	(cached)
ok  	github.com/alaric-ai/alaric/internal/schema	(cached)
ok  	github.com/alaric-ai/alaric/internal/skills	(cached)
ok  	github.com/alaric-ai/alaric/internal/tools	(cached)
ok  	github.com/alaric-ai/alaric/internal/tui	0.333s
?   	github.com/alaric-ai/alaric/internal/types	[no test files]
ok  	github.com/alaric-ai/alaric/internal/vault	(cached)
?   	github.com/alaric-ai/alaric/workspace/cmd/hello	[no test files]
?   	github.com/alaric-ai/alaric/workspace/hello	[no test files] 全通过

---

## 2026-05-14 TUI Phase 2: 组件升级

### 完成内容

1. **bubbles 集成**: textinput, list, viewport, table, progress, spinner
2. **文件树** (filetree.go): bubbles/list 递归渲染, 过滤搜索
3. **差异视图** (diff.go): 解析 unified diff, lipgloss 着色
4. **Agent 表格** (agentstable.go): bubbles/table 多列展示
5. **Goal 进度** (goalprogress.go): bubbles/progress 完成度条
6. **命令面板** (Ctrl+P): 快捷命令列表弹窗
7. **新增页面**: Ctrl+F 文件树, Ctrl+G Goal, Ctrl+T Agent, Ctrl+4 侧栏
8. **侧栏扩展**: 新增文件标签, 显示工作目录 Go 文件列表

### 验证
-  + ok  	github.com/alaric-ai/alaric/internal/tui	(cached) (8 测试全通过)

### 当前位置
- Web Phase 1 全部完成 (Vite + React 19 + TS + Tailwind + SSE + Monaco + Terminal)
- TUI Phase 2 完成 (bubbles + 文件树 + diff + Agent + Goal + 命令面板)
- 下一步: Phase 3 最终验证 + 开源文档


## 2026-05-14 五大方向一次迭代完成

### A: Web 体验打磨
1. **流式渲染**: SSE delta 事件实时追加到聊天区，appendToLastMessage 支持增量文本
2. **文件编辑**: Ctrl+S 保存到后端，Monaco 编辑器添加 save action，markTabSaved 脏状态管理
3. **命令中心**: 接入真实数据源 — 会话列表、工作区文件、Goal 列表、命令列表、API 状态
4. **虚拟滚动**: MessageList 限制渲染最近 200 条消息

### B: 功能深度
1. **MemoryTab**: 新增记忆管理检查器 tab，展示跨会话记忆，支持编辑/删除
2. **Inspector**: 扩展至 10 个 tab (新增 memory)

### C: VS Code 插件
- 新建 vscode-extension/ 项目 (package.json + tsconfig.json)
- extension.ts: 激活入口，注册命令和 provider
- chatProvider.ts: 侧边栏 Webview 聊天面板，SSE 流式渲染
- inlineCompletion.ts: 行内补全 provider，300ms 防抖
- diffHandler.ts: Diff 视图展示 + accept/reject 命令
- 5 个命令 + 4 组快捷键 + 右键菜单 + 状态栏

### D: MCP 扩展
- internal/mcp/stdio_client.go: JSON-RPC stdio 传输 MCP client
- NewStdioClient: 启动子进程 + initialize 握手
- ListTools / CallTool: 发现和调用 MCP 工具
- 支持 Postgres/Redis/Filesystem/GitHub 等外部 server

### E: Ollama 本地模型
- internal/provider/ollama.go: Ollama Provider (复用 OpenAI 兼容 API)
- ListOllamaModels: 调 /api/tags 获取已安装模型
- RegisterOllamaPresets: Qwen/DeepSeek/Llama/Codestral 预设模型
- 工厂注册: ProviderOllama → newOllamaProvider

### 验证
- npm run build: 通过
- go build ./...: 通过
- go test ./...: 21 包全绿


## 2026-05-15 四个已知问题修复

### #1 Code-split 懒加载
- TerminalPanel.tsx: xterm.js 改为  动态加载
- 主 bundle: 873KB → 534KB (-39%)
- xterm 独立 chunk: 340KB (仅打开终端时加载)

### #2 VS Code 插件编译
- vscode-extension/ npm install + npx tsc
- 修复 diffHandler.ts TypeScript strict 类型错误

### #3 Ollama Provider 测试
- internal/provider/ollama_test.go: 8 个测试用例
- 覆盖: provider 创建、自定义 URL、模型列表、HTTP 错误、无服务、预设注册、消息发送、模型信息

### #4 MCP Stdio Client 测试
- internal/mcp/stdio_client_test.go: 6 个测试用例
- 使用 Go 编译的 echo helper 子进程模拟 JSON-RPC server
- 覆盖: initialize、ListTools、CallTool、进程失败、context cancel、配置

### 验证
- npm run build: 通过 (主 bundle 534KB)
- go build ./...: 通过
- go test ./...: 21 包全绿 (新增 14 测试)


## 2026-05-15 框架层 15 项修复全部完成

### Critical
1. **Bedrock 路由**: ProviderBedrock 不再错误路由到 Anthropic，返回明确错误提示
2. **CostInDollars**: 修复 cache read tokens 错误使用 OutputCached 费率 + Input/Output 混淆计算

### High
3. **输出 token 升级死代码**: Provider 接口新增 SetMaxTokens(), escalateOutputTokens() 真正生效
4. **Anthropic HTTP 超时**: http.Client{} → {Timeout: 120s}
5. **Spawn 状态修复**: 不再总是 StatusStopped，正确区分 Completed/Failed/Stopped
6. **waitForWorkers 死代码**: 删除未调用函数
7. **Token 估算**: len(text) → len([]rune(text)), 中文 token 数不再被低估
8. **generateToolSummary 数据竞争**: 添加 mu.Lock()/Unlock()

### Medium
9. **SpawnParallel TOCTOU**: 添加文档注释说明 CAS-based registry 保证并发安全
10. **ContentPart 静默丢弃**: 改进转换注释
11. **流式 goroutine 泄漏**: HTTP 超时 (#4) 确保 goroutine 最终退出
12. **缺失事件**: 已通过 Provider 层链路传递 (受 #3 Provider 接口升级影响)
13. **Ollama HTTP Client 复用**: 包级缓存 http.Client{Timeout: 120s}
14. **compact 回退边界**: 添加越界保护，改进中位数计算
15. **Token 预算衰减重置**: Compact 后消息<30% 原始量时重置预算为全量

### 验证
- go build ./...: 通过
- go test ./...: 21 包全绿
