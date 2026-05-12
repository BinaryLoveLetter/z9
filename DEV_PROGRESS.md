# Z9 AI 编程智能体 - 开发进度

## 项目信息
- **技术栈**: Go 1.23.0 + Bubble Tea TUI + SQLite + Google GenAI SDK
- **模块路径**: github.com/z9-ai/z9
- **开始日期**: 2026-05-07
- **最后更新**: 2026-05-13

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
  3. 配置体系（`.z9.toml` 完整字段、`.z9.example.toml`、`.z9/hooks.json` 合并加载）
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
- **提交**: 本次提交
- **摘要**: 复查 Managed Agents Phase 1~5 后，修复 Session Event Log 并发追加风险，补齐事件增量 API 回归测试，并确认全量构建、测试、vet 均通过。

## API Key 与凭证
> ⚠️ 本节追踪 API Key 的使用位置。绝不写入实际 Key 值。

| 服务 | 配置文件 | 环境变量 | 状态 |
|------|---------|---------|------|
| DeepSeek | `.z9.toml` → `[provider.deepseek]` | 本地环境 | ✅ 已配置 |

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

## 变更日志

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

### 2026-05-12
- 项目状态巡检：22 个内部包、28 个测试文件、17 个测试包全部通过
- 工作区干净，位于 master 分支，HEAD = 9b43110
- 创建 DEV_PROGRESS.md 进度文档
