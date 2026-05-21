# Alaric 项目优化执行方案

本文档用于后续按阶段推进项目优化。目标不是继续堆功能，而是降低维护成本、提升验证速度、增强上线稳定性，并为后续产品能力扩展留出清晰边界。

## 1. 总目标

优化目标分为四类：

- 工程效率：缩短日常验证时间，降低 CI 和本地测试成本。
- 可维护性：拆分过大的核心文件，减少单点修改风险。
- 产品体验：增强模型路由、搜索、前端交互、发布检查等真实用户链路。
- 发布质量：统一构建流程、文档编码、敏感信息防护和验收流程。

当前基线：

- `go test -count=1 ./...` 已通过，但全量测试耗时偏长。
- `go vet ./...` 已通过。
- `go build ./...` 已通过。
- Web 核心链路已可用。
- 主要待优化点集中在测试分层、大文件拆分、前端 lint/组件拆分、发布脚本、模型路由和搜索增强。

## 2. 执行原则

每个优化项都必须遵守：

- 先保持行为不变，再做结构优化。
- 每次只优化一个明确边界，避免大范围并发改动。
- 不提交真实 API Key、Token、密码或私密值。
- 每个阶段完成后必须跑对应验证命令。
- 能用测试锁住行为的，先加或保留测试。
- 涉及 Web UI 的优化，至少做 HTTP 冒烟；有明显界面变化时做浏览器验证。

## 3. 优先级总览

| 优先级 | 模块 | 优化项 | 目标收益 |
|---|---|---|---|
| P0 | 测试 | 测试分层与慢测试治理 | 缩短日常反馈时间 |
| P0 | 发布 | 构建脚本改用 `npm ci` | 保证可复现构建 |
| P1 | 后端 | 拆分 `internal/app/web.go` | 降低 Web 层维护风险 |
| P1 | 后端 | 拆分 `internal/commands/commands.go` | 降低命令系统耦合 |
| P1 | 后端 | 拆分 `internal/harness/harness.go` | 稳定核心 Agent 循环 |
| P1 | 产品 | Model Effort / 模型路由 | 降成本、提升任务质量 |
| P1 | 搜索 | FTS5 trigram / 混合召回 | 提升中文搜索和历史推荐 |
| P2 | 前端 | lint warning 清零 | 提升前端质量门禁 |
| P2 | 前端 | 大组件拆分 | 降低前端维护成本 |
| P2 | 文档 | README 编码与使用文档统一 | 降低用户上手成本 |

## 4. Phase 0：基线冻结与验证脚本

### 目标

建立后续优化的稳定基线，避免优化过程中无法判断是旧问题还是新问题。

### 任务

1. 记录当前验证耗时。
2. 确认当前未跟踪文件和忽略规则。
3. 固化常用验证命令。
4. 明确 fast/full 两套验证入口。

### 建议命令

```powershell
git status --short --ignored
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

Web 冒烟：

```powershell
$env:ALARIC_WEB_ADDR="127.0.0.1:9876"
.\alaric.exe --web
```

然后访问：

```text
http://127.0.0.1:9876/ping
http://127.0.0.1:9876/api/status
http://127.0.0.1:9876/api/sessions
```

### 验收标准

- 基线命令全部通过。
- 记录慢包列表。
- 明确哪些测试属于 fast，哪些属于 full/e2e。

## 5. Phase 1：测试分层与慢测试治理

### 背景

当前全量测试耗时偏长，慢包主要集中在：

- `internal/agent`
- `internal/automation`
- `internal/git`
- `internal/worktree`
- `internal/app`
- `internal/mcp`
- `internal/tools`

其中一部分测试涉及真实 git worktree、cron loop、E2E、多 Agent、MCP 进程或等待逻辑，不适合每次小改都全量跑。

### 目标

建立快速验证路径：

- fast：本地日常开发用，目标 20-40 秒内。
- full：上线前用，保留完整覆盖。

### 任务

1. 标记慢测试。
   - 对真实 worktree、cron loop、E2E、多 Agent 编排类测试加 `if testing.Short() { t.Skip(...) }`。
   - 保留核心纯函数和 handler 单测在 fast 集合。

2. 调整 CI。
   - PR 阶段跑 fast。
   - main/nightly/release 跑 full。

3. 减少固定 `time.Sleep`。
   - 用 channel、context、event 或 polling helper 替代裸 `time.Sleep`。
   - 重点位置：`internal/automation`、`internal/worktree`、`internal/e2e`、`internal/app`。

4. 增加测试耗时记录。
   - CI 中输出 `go test -json` 或 `go test -v` 耗时摘要。
   - 后续可做慢测试排行榜。

### 建议验证

```powershell
go test -short -count=1 ./...
go test -count=1 ./...
go vet ./...
go build ./...
```

### 验收标准

- `go test -short -count=1 ./...` 明显快于 full。
- full 测试仍全部通过。
- 慢测试不会在 short 模式下误跑。
- CI 文档或 workflow 明确 fast/full 区别。

### 风险

- 过度 skip 会降低 PR 检查有效性。
- 需要保证关键业务闭环仍在 fast 中有基础覆盖。

## 6. Phase 2：发布构建可复现

### 背景

CI 已使用 `npm ci`，但本地构建脚本仍使用 `npm install`：

- `scripts/build.bat`
- `scripts/build.sh`

这会导致本地构建与 CI 锁文件行为不一致。

### 目标

统一发布构建行为，保证基于 lockfile 的可复现安装。

### 任务

1. 将 build 脚本中的 `npm install` 改为 `npm ci`。
2. 检查脚本在无 `node_modules` 时可成功。
3. 检查脚本在依赖已存在时可重复运行。
4. README 中构建命令同步改为 `npm ci`。

### 建议验证

```powershell
cd frontend
npm ci
npm run build
cd ..
go build -o alaric.exe ./cmd/alaric
```

Windows 脚本：

```powershell
.\scripts\build.bat
```

类 Unix 脚本：

```bash
./scripts/build.sh
```

### 验收标准

- CI、本地脚本、README 构建方式一致。
- `package-lock.json` 是唯一依赖解析来源。
- 构建失败时错误信息清晰。

## 7. Phase 3：拆分 `internal/app/web.go`

### 背景

`internal/app/web.go` 体量约 500KB 以上，包含：

- HTTP 路由注册。
- API handler。
- Web 状态聚合。
- workspace/git/goal/agent/environment/vault 等业务接口。
- 内联 HTML/CSS/JS 模板。

这会导致：

- 单文件冲突概率高。
- Review 成本高。
- Web 行为变更难定位。
- 前后端边界混杂。

### 目标

先做行为不变的机械拆分，不改变 API。

### 推荐拆分

第一轮拆分：

```text
internal/app/web.go                  # server 类型、路由注册、公共 helper
internal/app/web_status.go           # /api/status、usage、health summary
internal/app/web_session.go          # sessions、session events、title、recommend
internal/app/web_workspace.go        # workspace tree/file/search/open/save
internal/app/web_goal.go             # goal step/scheduler/outcome/evaluate
internal/app/web_git.go              # git diff/branch/commit/pr/review apply/discard
internal/app/web_agent.go            # agent run/threads/abort/artifact
internal/app/web_environment.go      # environment/vault/settings/chronicle
internal/app/web_template.go         # HTML/CSS/JS 模板入口
```

第二轮再考虑：

```text
internal/app/web_assets/
frontend embedded build output
```

### 执行步骤

1. 只移动函数，不改函数体。
2. 每移动一个领域，跑对应测试。
3. 保持路由注册集中，避免入口分散。
4. 公共 helper 单独归类，避免循环依赖。

### 建议验证

```powershell
go test -count=1 ./internal/app
go test -count=1 ./...
go vet ./...
go build ./...
```

Web 冒烟：

```text
GET /ping
GET /
GET /api/status
GET /api/sessions
GET /api/workspace/tree
```

### 验收标准

- API 路由不变。
- `internal/app` 测试通过。
- 全量测试通过。
- Web 首页和主要 API 冒烟通过。
- `web.go` 文件体量明显下降。

### 风险

- 机械移动容易漏 import。
- 模板测试依赖字符串 marker，移动时不要改内容。

## 8. Phase 4：拆分 `internal/commands/commands.go`

### 背景

`internal/commands/commands.go` 包含命令注册、类型定义、多个命令实现和格式化逻辑。随着 Slash 命令增长，继续放在一个文件会影响维护。

### 目标

按命令领域拆分，保持命令行为不变。

### 推荐结构

```text
internal/commands/registry.go        # Registry、Command、CommandDef
internal/commands/service.go         # ServiceContext、Summary 类型
internal/commands/builtin.go         # BuiltinCommands 注册
internal/commands/goal.go            # /goal
internal/commands/config.go          # /config
internal/commands/model.go           # /model
internal/commands/history.go         # /history /sessions
internal/commands/git.go             # /review /commit /pr /ship
internal/commands/system.go          # /doctor /status /skills /compact /init
internal/commands/help.go            # /help /clear /exit
```

### 执行步骤

1. 先拆类型和 registry。
2. 再按命令移动 handler。
3. 保持 `BuiltinCommands` 注册顺序不变。
4. 保持 help 输出和命令优先级不变。

### 建议验证

```powershell
go test -count=1 ./internal/commands
go test -count=1 ./internal/app ./internal/tui
go test -count=1 ./...
go vet ./...
```

### 验收标准

- `/help` 命令列表不变。
- `/model`、`/config`、`/sessions`、`/goal` 行为不变。
- 命令测试通过。
- app/tui 集成测试通过。

## 9. Phase 5：拆分 `internal/harness/harness.go`

### 背景

Harness 是核心 Agent 循环，承担 Provider 调用、上下文管理、工具调用、压缩、Goal/Step 绑定、结果分析等逻辑。随着能力增加，单文件复杂度会成为主要风险。

### 目标

拆出可单测的子模块，降低核心循环复杂度。

### 推荐拆分

```text
internal/harness/harness.go          # 主循环和公开 API
internal/harness/context.go          # 上下文预算、裁剪、压缩
internal/harness/tools.go            # 工具选择、工具调用结果处理
internal/harness/analysis.go         # 工具结果分析、测试/构建失败摘要
internal/harness/goal.go             # Goal/Step metadata 绑定
internal/harness/memory.go           # Chronicle/Memory/summary 注入
internal/harness/events.go           # Harness event 构造和发布
```

### 执行策略

先提纯工具函数，再移动状态相关逻辑：

1. 移动无状态 helper。
2. 移动只依赖 `State` 的函数。
3. 最后移动会调用 Provider/DB/ToolRuntime 的逻辑。

### 建议验证

```powershell
go test -count=1 ./internal/harness
go test -count=1 ./internal/app ./internal/goal
go test -count=1 ./...
go vet ./...
```

### 验收标准

- Harness 行为不变。
- 上下文压缩测试通过。
- 工具调用和失败摘要测试通过。
- Goal/Step 绑定不回退。

## 10. Phase 6：Model Effort 与模型路由

### 背景

当前已经支持模型切换，但没有充分利用不同任务使用不同模型的策略。例如规划、审查和复杂调试可以用强模型，文件搜索、简单编辑和摘要可以用低成本模型。

### 目标

建立可配置的模型路由：

- planner：规划、复杂推理、代码审查。
- executor：编辑、常规实现、低成本任务。
- summarizer：压缩、摘要、历史推荐。
- fallback：限流或失败时回退。

### 配置草案

```toml
[model_routing]
enabled = true
planner = "claude-sonnet-4-20250514"
executor = "deepseek-v4-flash"
summarizer = "gpt-4o-mini"
fallback = "gemini-2.5-flash"

[model_effort]
default = "medium"
review = "high"
edit = "medium"
summary = "low"
```

### 任务

1. 扩展 config schema。
2. 扩展 Provider 请求参数，支持 effort/reasoning 参数透传。
3. 在 Harness 中定义 task type。
4. 给 `/model` 保留手动覆盖优先级。
5. 在 `/doctor` 和 Web 状态页展示路由配置。

### 验收标准

- 未配置路由时行为完全兼容旧逻辑。
- 配置路由后不同任务能使用不同模型。
- Provider 不支持 effort 时安全忽略。
- 错误信息能指出具体路由和 Provider。

### 风险

- 多模型状态容易让用户困惑，需要 UI 展示当前请求实际使用模型。
- Provider 参数差异较大，必须做能力检测。

## 11. Phase 7：搜索与历史推荐增强

### 背景

当前历史推荐和搜索已可用，但中文/CJK、长历史、项目 Chronicle 的召回质量还有提升空间。

### 目标

提升搜索准确度和推荐质量：

- FTS5 unicode61 + trigram 双索引。
- 会话标题、最近消息、Chronicle、文件路径统一检索。
- 支持搜索结果解释和跳转。

### 任务

1. DB migration 新增 trigram FTS 表。
2. 写入消息时同步 unicode61 和 trigram。
3. 搜索时合并、去重、排序。
4. 对 CJK 查询优先使用 trigram 得分。
5. Web 搜索结果展示来源和命中片段。

### 验收标准

- 英文搜索不退化。
- 中文关键词能命中更多相关历史。
- 查询性能在可接受范围。
- migration 对旧数据库无破坏。

## 12. Phase 8：前端质量与组件拆分

### 背景

前端已有独立 React 工程，但仍有 lint warning 和大组件：

- `frontend/src/components/chat/InputArea.tsx`
- `frontend/src/components/inspector/AgentsTab.tsx`
- `frontend/src/components/inspector/DigestTab.tsx`
- 部分 store 和类型定义重复。

### 目标

提升前端可维护性，保证 lint/typecheck 可作为质量门禁。

### 任务

1. 跑 lint 并记录 warning。

```powershell
cd frontend
npm run lint
npm run build
```

2. 先清理无风险 warning。
3. 将重复类型提取到 `src/types/`。
4. InputArea 拆分：

```text
useComposerState
useSSEStream
usePermissionFlow
useDraftSource
ComposerToolbar
ComposerTextarea
```

5. AgentsTab 拆分：

```text
AgentThreadList
AgentGovernancePanel
AgentRunForm
AgentArtifactView
```

### 验收标准

- `npm run lint` 通过或 warning 清零。
- `npm run build` 通过。
- Web 主流程不变。
- 移动端布局不回退。

## 13. Phase 9：文档与用户体验统一

### 背景

README 在部分终端读取时出现乱码，说明文档编码或历史内容需要整理。同时已有多份路线/开发记录，用户入口不够集中。

### 目标

建立清晰用户文档入口：

- README：快速开始。
- USER_TEST_GUIDE：完整验收。
- OPTIMIZATION_EXECUTION_PLAN：优化执行。
- docs/INDEX.md：文档导航。

### 任务

1. 重写 README 核心部分，确保 UTF-8。
2. 删除或标注过期路线内容。
3. docs/INDEX.md 纳入新文档。
4. 保留开发日志，但不要让用户从日志找使用方法。

### 验收标准

- README 在 PowerShell、GitHub、编辑器中显示正常。
- 新用户 5 分钟内能完成启动。
- 文档中不包含真实密钥。

## 14. Phase 10：发布检查面板

### 背景

Web 已有测试历史、Git diff、状态面板和交付检查提示。下一步可以把上线前检查做成明确的 Release Checklist。

### 目标

在 Web 中提供一键式发布前检查入口。

### 建议检查项

- `go test -short -count=1 ./...`
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`
- `npm run build`
- `npm run lint`
- `git diff --check`
- 敏感信息扫描
- Web HTTP smoke

### 验收标准

- 每项检查有状态：pending/running/pass/fail/skipped。
- 失败项能展开摘要。
- 不自动提交、不自动推送。
- 敏感扫描不输出真实 secret 内容。

## 15. 推荐执行顺序

建议按以下顺序开工：

1. Phase 1：测试分层与慢测试治理。
2. Phase 2：发布构建可复现。
3. Phase 3：拆分 `web.go` 第一轮。
4. Phase 4：拆分 `commands.go`。
5. Phase 8：前端 lint 和大组件拆分。
6. Phase 6：模型路由和 effort。
7. Phase 7：搜索增强。
8. Phase 9：文档统一。
9. Phase 10：发布检查面板。
10. Phase 5：Harness 深拆。

Harness 深拆放得较后，是因为它风险最高；应先通过测试分层和 Web/命令拆分降低周边复杂度，再动核心循环。

## 16. 每阶段通用完成定义

每个阶段完成时至少满足：

- 相关测试通过。
- 全量 `go test -count=1 ./...` 在阶段结束时通过。
- `go vet ./...` 通过。
- `go build ./...` 通过。
- 如果涉及前端，`npm run build` 通过。
- 如果涉及 UI，完成 Web 冒烟。
- `git diff --check` 通过。
- 没有真实 API Key、Token、密码或私密值进入 diff。

## 17. 阶段记录模板

每完成一个阶段，在开发记录中追加：

```markdown
## YYYY-MM-DD Phase X: <阶段名>

### 完成内容
- ...

### 验证
- `go test -count=1 ./...`
- `go vet ./...`
- `go build ./...`

### 风险与后续
- ...

### Secret handling
- 未写入真实 API Key、Token、密码或私密值。
```

## 18. 暂不建议现在做的事

以下事项有价值，但不适合在第一轮优化中优先做：

- 大规模重写前端架构。
- 替换数据库存储方案。
- 一次性重做 Harness 主循环。
- 引入复杂插件市场或远程部署体系。
- 自动修改用户系统级配置。
- 自动提交或自动推送代码。

原因：这些改动风险高，且会干扰当前已闭环的核心产品能力。
