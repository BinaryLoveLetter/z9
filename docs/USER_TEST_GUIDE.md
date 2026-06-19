# Fast Acceptance Path

This section is intentionally ASCII-only so it stays readable in PowerShell, GitHub, and plain terminals.

Current release preflight: use [`RELEASE_PREFLIGHT_CURRENT.md`](RELEASE_PREFLIGHT_CURRENT.md) first when you need the shortest current release-readiness path. It covers the current command gate, release checklist items, Web smoke, local runner smoke, and secret scan.

Use the fast path below when you need to confirm the project is usable end to end. The detailed Chinese checklist below remains the full reference.

## 0. Security Rule

Do not write real API keys, tokens, passwords, bearer values, or private values into repository files. Use local environment variables for provider credentials.

## 1. Build And Test

Run from the repository root:

```powershell
go test -short -count=1 ./...
go vet ./...
go build ./...
go build -o alaric.exe ./cmd/alaric
cd frontend
npm ci
npm run lint
npm run build:embed
cd ..
```

Expected result:

- Go tests pass.
- `go vet` passes.
- Go build passes.
- Frontend lint passes.
- `npm run build:embed` passes and syncs `frontend/dist` into `internal/app/dist` for Go embed.

## 2. Configure Local Credentials

Use local environment variables. Example placeholders:

```powershell
$env:OPENAI_API_KEY="<your-openai-api-key>"
$env:ANTHROPIC_API_KEY="<your-anthropic-api-key>"
```

Expected result:

- `/doctor` or the Web status panel reports provider/credential status.
- No real credential value is printed or committed.

## 3. Start Web

```powershell
.\alaric.exe --web
```

Open:

```text
http://127.0.0.1:9876
```

Smoke checks:

- `http://127.0.0.1:9876/ping` returns `ok`.
- `http://127.0.0.1:9876/api/status` returns JSON.
- The Web UI loads without a blank page.
- `/doctor` works from the chat input.

## 4. Core Product Flow

In the Web UI:

1. Start a new session.
2. Send: `Read README.md and summarize how to start the project.`
3. Confirm tool permission behavior is visible and understandable.
4. Open the session list and confirm the session persists after refresh.
5. Use Command Center search and confirm results show match explanations.
6. Open Health/Status and confirm release checklist/status panels are visible.

## 5. Full Checklist

After the current release preflight and fast path pass, continue with the detailed checklist below only when you need a full product walkthrough.

# Alaric 全项目使用与验收手册

本文档用于上线前逐项测试 Alaric 的主要功能链路。每个模块都包含用途、使用方法和建议验收点。测试时不要把真实 API Key、Token、密码或私密值写入仓库文件；Provider 凭证优先放在本机环境变量里。

## 1. 启动前准备

### 1.1 构建与基础检查

在项目根目录执行：

```powershell
go test -count=1 ./...
go vet ./...
go build ./...
go build -o alaric.exe ./cmd/alaric
```

验收点：

- 全量测试通过。
- `go vet` 无输出错误。
- `go build` 成功。
- 生成的 `alaric.exe` 可以运行。

### 1.2 Provider 凭证

推荐用环境变量配置 Provider，不要把真实密钥写入 `.z9.toml`。

PowerShell 示例：

```powershell
$env:OPENAI_API_KEY="你的本机密钥"
$env:ANTHROPIC_API_KEY="你的本机密钥"
$env:GEMINI_API_KEY="你的本机密钥"
$env:DEEPSEEK_API_KEY="你的本机密钥"
```

常见 Provider 环境变量：

- `OPENAI_API_KEY`
- `ANTHROPIC_API_KEY`
- `GEMINI_API_KEY`
- `GROQ_API_KEY`
- `OPENROUTER_API_KEY`
- `XAI_API_KEY`
- `AZURE_OPENAI_API_KEY`
- `DEEPSEEK_API_KEY`

验收点：

- 启动后 `/doctor` 或 Web 状态页能看到 Provider 已识别。
- 状态页只显示凭证是否 loaded，不显示真实密钥内容。

### 1.3 项目配置文件

项目根目录可放 `.z9.toml`，参考 `.z9.example.toml`：

```toml
default_provider = "openai"
max_turns = 50
max_tool_calls_per_turn = 8
permission_mode = "default"

[sandbox]
enabled = true

[provider.openai]
base_url = "https://api.openai.com/v1"
model = "gpt-4o-mini"

[mcp_servers.filesystem]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem", "."]
enabled = true
```

验收点：

- 修改 `.z9.toml` 后重启应用，`/config` 或 Web 状态页展示新配置。
- `.z9.toml` 中不要写真实 `api_key`。

## 2. CLI / TUI 使用

### 2.1 查看帮助和版本

```powershell
.\alaric.exe --help
.\alaric.exe --version
```

验收点：

- 帮助输出包含 Web、debug、model、session、max-turns、no-sandbox 等参数。
- 版本命令能正常输出版本信息。

### 2.2 启动 TUI

```powershell
.\alaric.exe
```

验收点：

- 进入终端交互界面。
- 状态栏展示模型、权限模式、Token 等状态。
- 可以输入普通自然语言任务。
- Ctrl+C 或 `/exit` 可退出。

### 2.3 直接发送 Prompt

```powershell
.\alaric.exe "帮我检查当前项目结构"
.\alaric.exe --prompt "帮我运行测试并总结结果"
.\alaric.exe --run "列出当前项目的主要模块"
```

验收点：

- 直接 Prompt 会进入执行链路。
- `--run` 以非交互方式输出结果后退出。
- 无 Provider 时应进入受限/Demo 或明确报错提示，不应崩溃。

### 2.4 指定模型、会话和轮次

```powershell
.\alaric.exe --model gpt-4o-mini
.\alaric.exe --max-turns 20
.\alaric.exe --session <session-id>
.\alaric.exe --no-sandbox
```

验收点：

- `--model` 覆盖默认模型。
- `--session` 能恢复指定历史会话。
- `--max-turns` 改变最大对话轮次。
- `--no-sandbox` 会关闭沙箱配置，状态页/诊断能体现。

## 3. Web 界面使用

### 3.1 启动 Web

默认启动：

```powershell
.\alaric.exe --web
```

指定监听地址：

```powershell
$env:ALARIC_WEB_ADDR="127.0.0.1:9876"
.\alaric.exe --web
```

访问：

```text
http://127.0.0.1:9876
```

验收点：

- `/ping` 返回 `ok`。
- 首页可以打开。
- `/api/status` 返回 JSON。
- `/api/sessions` 返回会话列表。

### 3.2 Web 主界面

主要区域：

- 会话侧栏：历史会话、新会话、搜索、推荐。
- 聊天区：输入任务、查看 AI 消息、工具执行卡片、权限确认。
- 检查器/侧栏：工作区、变更、Goal、复盘、命令、事件、Agent、MCP、状态等面板。
- 状态栏：运行状态、Provider、权限、Token、Goal 调度等摘要。

验收点：

- 首次打开页面无控制台错误。
- 新建会话后能发送消息。
- 刷新页面后历史会话仍可见。
- 窄屏/移动视口下会话、聊天、状态面板可切换。

### 3.3 Web 聊天和执行

在输入框输入：

```text
分析这个项目的主要模块
```

再测试一个会触发工具的任务：

```text
读取 README.md 并总结启动方式
```

验收点：

- 消息能正常发送。
- 执行中状态会更新。
- 工具调用以卡片或事件显示。
- 任务完成后会话记录可恢复。

### 3.4 中断任务

执行一个较长任务后点击停止/中断，或调用 Web 的 abort 功能。

验收点：

- 正在运行的请求能停止。
- UI 状态从 running 回到可输入状态。
- 后续还能继续发送新任务。

## 4. Slash 命令

Slash 命令可在 TUI 或 Web 输入框中使用。

### 4.1 `/help`

```text
/help
```

用途：查看可用命令。

验收点：

- 输出命令列表。
- `/help` 和 `/?` 都可用。

### 4.2 `/doctor`

```text
/doctor
```

用途：诊断运行环境、Provider、沙箱、Hooks、Goal、LSP、MCP、Skills。

验收点：

- 输出 Go 版本、系统、工作目录。
- 展示默认模型、Provider、权限、沙箱、数据目录。
- MCP/LSP/Skills/Goal 状态不应报非预期错误。

### 4.3 `/status`

```text
/status
```

用途：查看运行时快照。

验收点：

- 能看到模型、Provider、权限、工作目录等摘要。
- 服务未初始化时给出清晰提示。

### 4.4 `/config`

查看配置：

```text
/config
```

切换模型：

```text
/config model gpt-4o-mini
```

切换权限模式：

```text
/config permission_mode auto
/config permission_mode manual
/config permission_mode review
```

验收点：

- 查看配置能列出模型、Provider、权限、沙箱、轮次、工作目录。
- `model` 能触发运行时模型切换。
- `permission_mode` 能更新当前命令服务上下文。
- 未知 key 或未知权限值有明确错误提示。

### 4.5 `/model`

列出模型：

```text
/model
/model list
```

切换模型：

```text
/model gpt-4o-mini
```

验收点：

- 模型列表按 Provider 分组展示。
- 当前模型有标识。
- 切换后 `/config` 或状态页能看到新模型。
- 无效模型 ID 会提示失败。

### 4.6 `/history` / `/sessions`

查看历史：

```text
/history
/sessions
```

恢复会话：

```text
/sessions 1
/sessions <session-id>
/sessions 1 继续完成刚才的任务
```

推荐历史：

```text
/history recommend webhook retry
/sessions rec 测试失败
```

验收点：

- 能列出最近会话。
- 序号、完整 session id、短前缀均可尝试恢复。
- 带新任务恢复时，会恢复上下文并继续执行。
- 推荐结果按相关性和时间排序。

### 4.7 `/goal`

创建目标驱动任务：

```text
/goal 修复测试失败并确保 go test ./... 通过
```

查看 Goal：

```text
/goal list
```

恢复 Goal：

```text
/goal resume 1
/goal resume <goal-id>
```

管理步骤：

```text
/goal step add 1 检查失败测试
/goal step start 1 1
/goal step done 1 1 已定位问题
/goal step fail 1 2 复现失败
/goal step skip 1 3 暂不需要
/goal step retry 1 2
```

验收点：

- 创建 Goal 后能看到 goal id。
- `/goal list` 能展示状态、session、token 进度和步骤摘要。
- 步骤增删改状态后会持久化。
- 重启应用后 active Goal 会恢复为可调度状态，调度器会重新 Tick。
- `/goal resume` 会恢复关联 session。

### 4.8 `/review`

```text
/review
```

用途：让 AI 审查当前工作区改动。

验收点：

- 输出审查 Prompt 并进入 AI 执行。
- 应优先列出 bug、风险、回归和测试缺口。

### 4.9 `/commit`

先暂存文件：

```powershell
git add <files>
```

再执行：

```text
/commit
```

用途：基于 staged diff 生成中文 Conventional Commit message。

验收点：

- 无 staged changes 时提示先 `git add`。
- 有 staged changes 时生成提交信息草稿。

### 4.10 `/pr`

```text
/pr
```

用途：基于当前分支相对 `main` 的提交和 diff 生成 PR 标题、摘要和测试计划。

验收点：

- 当前分支不是 main 时效果更完整。
- 输出包含 Title、Summary、Test Plan。

### 4.11 `/ship`

```text
/ship
```

用途：自审变更并准备暂存/提交流程。

验收点：

- 能分析当前变更。
- 不应自动推送。
- 遇到高风险或疑似密钥时应阻止继续。

### 4.12 `/test`

```text
/test
/test ./internal/app
```

用途：运行 Go 测试并展示结果。

验收点：

- 默认运行相关测试。
- 指定 package 时只跑目标包。
- 失败时展示失败摘要。

### 4.13 `/skills`

```text
/skills
```

用途：查看已加载 Skills。

验收点：

- 展示 Skill 总数。
- 展示 scope、名称、描述。

### 4.14 `/compact`

```text
/compact
```

用途：压缩当前会话上下文。

验收点：

- 长会话中执行后上下文被摘要替换。
- 压缩失败时有错误提示。

### 4.15 `/init`

```text
/init
/init my-project
```

用途：让 AI 分析当前目录并初始化项目结构/配置。

验收点：

- 不覆盖现有关键文件。
- 能根据语言特征建议或创建基础结构。
- 最后可引导运行 `/doctor`。

### 4.16 `/clear` 和 `/exit`

```text
/clear
/exit
/quit
/q
```

验收点：

- `/clear` 清理当前 UI 消息显示。
- `/exit`、`/quit`、`/q` 能退出。

## 5. 工作区功能

Web 工作区相关 API：

- `/api/workspace/tree`
- `/api/workspace/file`
- `/api/workspace/search`
- `/api/workspace/open`
- `/api/workspace/save`

### 5.1 文件树

在 Web 的工作区面板打开文件树。

验收点：

- 能列出项目文件。
- 忽略 `.git`、外部仓库、大型目录等不适合展示的内容。
- 搜索文件名可过滤。

### 5.2 文件预览

点击普通文本文件，例如：

```text
README.md
go.mod
internal/app/app.go
```

验收点：

- 正常显示文本内容。
- 二进制、大文件或敏感文件不会直接展示明文。
- 红acted 文件不允许直接在网页保存覆盖。

### 5.3 内容搜索

在内容搜索框输入：

```text
OnModelSwitch
GoalScheduler
```

验收点：

- 返回文件路径、行号、预览。
- 结果数量和扫描状态可见。
- 不泄露被拦截敏感文件内容。

### 5.4 网页编辑和保存

选择一个安全测试文件，例如 `workspace/hello` 下的临时文件，尝试编辑保存。

验收点：

- 可编辑文件能保存。
- 受保护文件、敏感文件、二进制文件不能保存。
- 保存后刷新仍是新内容。

### 5.5 系统编辑器打开

设置可选环境变量：

```powershell
$env:Z9_EDITOR="code"
```

在 Web 点击打开文件。

验收点：

- 配置了 `Z9_EDITOR` 时用指定编辑器打开。
- 未配置时使用系统默认打开方式。
- 路径越界或敏感路径会被拒绝。

## 6. Git 与代码审查功能

相关 API：

- `/api/git/diff`
- `/api/review/diff`
- `/api/review/apply`
- `/api/review/discard`
- `/api/git/branch`
- `/api/git/commit`
- `/api/git/pr`

### 6.1 查看变更

修改一个测试文件后打开 Web 的 Changes/变更面板。

验收点：

- 能看到变更文件列表。
- 点击文件能看到 diff。
- 大 diff 有截断或摘要，不应卡死 UI。

### 6.2 Review 应用/丢弃

用一个安全测试文件产生 diff，再测试 review apply/discard。

验收点：

- Apply 只作用于目标变更。
- Discard 不应误删其他用户改动。
- 高风险操作应有确认或明确提示。

### 6.3 Branch / Commit / PR

在 Web 或命令中测试：

- 查看当前分支。
- 生成 commit message。
- 生成 PR 标题和描述。

验收点：

- 无 staged changes 时 commit 给出提示。
- 有 staged changes 时生成消息。
- PR 文案包含摘要和测试计划。

## 7. 权限与沙箱

### 7.1 权限模式

可通过 `.z9.toml`：

```toml
permission_mode = "default"
```

或运行时命令：

```text
/config permission_mode manual
/config permission_mode auto
/config permission_mode review
```

验收点：

- 默认模式下写文件、执行命令等高风险动作需要确认。
- auto/accept 模式下允许范围更宽，但仍应被安全规则约束。
- review 模式用于只审查、不主动执行高风险修改。

### 7.2 Web 权限确认

触发需要权限的操作，例如让 AI 修改文件或运行命令。

验收点：

- Web 出现权限请求。
- 可以 allow、deny 或本会话允许。
- deny 后工具不应继续执行。
- 本会话允许不应跨 session 永久放大权限。

### 7.3 沙箱

配置：

```toml
[sandbox]
enabled = true
```

启动参数禁用：

```powershell
.\alaric.exe --no-sandbox
```

验收点：

- `/doctor` 显示沙箱层级和驱动。
- Windows 下应能看到 platform/restricted token 相关能力或降级原因。
- 禁用沙箱后状态能体现。

## 8. Goal 调度器

相关 API：

- `/api/goal/scheduler`
- `/api/goal/step`
- `/api/goal/outcome`
- `/api/goal/evaluate`

### 8.1 调度器状态

打开 Web 状态或 Goal 面板。

验收点：

- 能看到调度器 running/stopped。
- 能看到 queued 数量和 running goal。
- 能启动/停止调度器。

### 8.2 入队和恢复

创建一个 Goal，暂停或中断后重启应用。

验收点：

- 重启后 active Goal 会变成 paused/resumable。
- 调度器 Tick 后可重新进入队列。
- `/goal resume` 可继续关联会话。

### 8.3 Outcome 与 Evaluate

在 Web Goal 面板设置验收标准和评分 rubric。

验收点：

- Outcome 能保存。
- Evaluate 能给出通过/失败、分数、缺口和建议动作。
- 重启后结果仍可读取。

## 9. 会话与历史

相关 API：

- `/api/sessions`
- `/api/session`
- `/api/session/events`
- `/api/session/new`
- `/api/session/recommend`
- `/api/session/title`

### 9.1 新建和恢复

Web 中新建会话，发送一条消息，刷新页面。

验收点：

- 新会话出现在列表。
- 刷新后消息仍在。
- 切换会话不会混淆消息。

### 9.2 历史推荐

创建多个含不同主题的会话后搜索：

```text
测试失败
webhook retry
workspace save
```

验收点：

- 推荐结果与查询相关。
- 当前会话不会被推荐为自己。
- 无匹配时空状态清晰。

### 9.3 事件时间线

执行一次工具调用后查看事件面板。

验收点：

- Turn start、tool running、tool done/failed、usage、turn complete 等事件可见。
- 敏感内容被脱敏。

## 10. Agent / 多智能体

相关 API：

- `/api/agent/run`
- `/api/agent/threads`
- `/api/agent/abort`
- `/api/agent/artifact`

### 10.1 启动 Agent 任务

在 Web Agent 面板提交一个小任务：

```text
检查 internal/config 的测试覆盖并给出建议
```

验收点：

- 能创建 agent thread。
- 状态从 pending/running 到 completed/failed。
- 能查看结果摘要。

### 10.2 中断 Agent

启动一个长任务后点击中断。

验收点：

- 状态变为 aborted/stopped。
- 不影响主会话继续使用。

### 10.3 Artifact

如果 Agent 产生 artifact，打开 artifact 查看。

验收点：

- artifact 内容可读取。
- 路径受限，不应越界读取。

## 11. Automation 自动化

相关 API：

- `/api/automations`
- `/api/automation`

### 11.1 查看自动化

打开 Web 自动化/状态相关面板。

验收点：

- 能列出现有自动化任务。
- 空列表时展示空状态。

### 11.2 创建/更新/删除

创建一个低风险自动化，例如定期运行状态检查。

验收点：

- 创建后列表出现。
- 更新名称、计划或 prompt 后能保存。
- 删除后列表移除。
- 无效计划表达式有错误提示。

## 12. 环境 Profile 与 Vault

相关 API：

- `/api/environment/profiles`
- `/api/environment/profile`
- `/api/environment/active`
- `/api/environment/activate`
- `/api/vault/entries`
- `/api/vault/health`

### 12.1 环境 Profile

创建或保存一个环境 Profile。

验收点：

- Profile 能保存。
- 激活后状态页显示 active。
- 重启后仍能读取。

### 12.2 Vault 健康检查

查看 Vault 面板。

验收点：

- Provider 对应的环境变量显示 loaded/missing/not required。
- 不显示真实密钥值。
- 缺失 Provider 给出可操作提示。

## 13. Hooks

配置示例：

```toml
[[hooks]]
id = "example-allow"
name = "Example allow hook"
event_name = "PreToolUse"
command = "echo {\"outcome\":\"allow\"}"
timeout = "1s"
matcher = ""
profile = "default"
enabled = true

[hooks.env]
ALARIC_HOOK_EXAMPLE = "1"
```

验收点：

- `/doctor` 显示 Hooks 加载数量。
- 执行匹配工具时 Hook 会运行。
- Hook 超时或失败有诊断记录。
- disabled 规则能禁用对应 Hook。

## 14. MCP

配置示例：

```toml
[mcp_servers.filesystem]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem", "."]
enabled = true

[mcp_servers.filesystem.env]
ALARIC_MCP_SAFE_MODE = "1"
```

验收点：

- `/doctor` 显示 MCP configured/connected/tools 数量。
- MCP 工具进入工具注册表。
- MCP 启动失败时显示 server 名称和错误。
- 禁用 server 后不再连接。

## 15. LSP

可在 `.z9.toml` 中配置 LSP server。

示例：

```toml
[lsp_servers.gopls]
command = "gopls"
args = []
language_id = "go"
extensions = [".go"]
enabled = true
```

验收点：

- `/doctor` 显示 active servers、open files、error/warning 计数。
- Web 状态/诊断面板能看到 LSP 信息。
- 未安装 server 时给出 last error 或 disabled 原因。

## 16. Skills

配置：

```toml
[skills]
roots = [
  ".z9/skills",
  "team/skills",
]
```

验收点：

- `/skills` 显示已加载 Skills。
- `/doctor` 显示按 scope 统计。
- 新增 Skill 后重启可被发现。

## 17. Chronicle / 项目故事线

相关 API：

- `/api/chronicle`
- `/api/chronicle/generate`

使用方式：

- 在 Web 的 Chronicle/故事线面板查看项目演进记录。
- 点击生成或让 AI 总结当前阶段进展。

验收点：

- 能读取已有故事线。
- 生成内容不会包含密钥。
- 多次生成不会破坏历史记录。

## 18. Usage / 成本 / 搜索

相关 API：

- `/api/usage`
- `/api/search`

验收点：

- Usage 面板能显示 token、成本或调用统计。
- Search 能跨会话/文件/命令搜索。
- 搜索结果能跳转到对应会话或文件。

## 19. Settings

相关 API：

- `/api/settings`

验收点：

- Web 设置能读取。
- 修改主题、布局、开关类配置后刷新仍保留。
- 设置文件不写入真实密钥。

## 20. 插件示例

示例目录：

```text
examples/hello-plugin
```

验收步骤：

```powershell
go run ./examples/hello-plugin
```

验收点：

- 示例插件能编译或运行。
- 插件命令定义符合 `commands.CommandDef`。
- 插件不会绕过权限和安全规则。

## 21. API 冒烟测试清单

启动 Web 后手动访问：

```text
GET /ping
GET /
GET /api/status
GET /api/sessions
GET /api/workspace/tree
GET /api/usage
GET /api/chronicle
```

建议用 PowerShell：

```powershell
$base="http://127.0.0.1:9876"
Invoke-WebRequest "$base/ping" -UseBasicParsing
Invoke-WebRequest "$base/api/status" -UseBasicParsing
Invoke-WebRequest "$base/api/sessions" -UseBasicParsing
```

验收点：

- `/ping` 返回 `ok`。
- JSON API 返回 200 或合理的业务错误。
- 不应出现 panic、空白页或服务进程退出。

## 22. 上线前完整验收流程

建议按这个顺序做最终验收：

1. 清理环境：确认没有要误提交的临时文件、日志、可执行文件。
2. 配置 Provider：只使用环境变量放真实密钥。
3. 运行门禁：

```powershell
go test -count=1 ./...
go vet ./...
go build ./...
```

4. 启动 Web：

```powershell
$env:ALARIC_WEB_ADDR="127.0.0.1:9876"
.\alaric.exe --web
```

5. Web 冒烟：打开首页，检查状态页、会话列表、工作区树。
6. 真实任务：发送“读取 README 并总结启动方式”。
7. 工具链路：让 AI 搜索一个符号、读取一个文件、运行一个安全命令。
8. 权限链路：触发一次需要确认的写操作，分别测试 allow/deny。
9. 会话链路：刷新页面，恢复刚才的会话继续对话。
10. Goal 链路：创建 Goal、添加步骤、暂停/重启、resume。
11. Git 链路：制造一个安全测试变更，检查 diff、review、commit message。
12. MCP/LSP/Skills：通过 `/doctor` 查看状态。
13. 敏感信息：确认状态、日志、事件、diff 中没有真实密钥。

## 23. 常见问题排查

### Provider 初始化失败

检查：

- 环境变量是否存在。
- `.z9.toml` 的 `default_provider` 是否和 Provider 配置一致。
- 模型 ID 是否在内置模型表中。

可运行：

```text
/doctor
/model list
/config
```

### Web 无法访问

检查：

- 端口是否被占用。
- `ALARIC_WEB_ADDR` 是否正确。
- 控制台是否有启动错误。

可尝试：

```powershell
$env:ALARIC_WEB_ADDR="127.0.0.1:19999"
.\alaric.exe --web
```

### 工具不执行或被拒绝

检查：

- 权限模式。
- Web 是否弹出了权限请求。
- 沙箱是否拒绝了命令。
- Hook 是否返回 deny。

可运行：

```text
/config permission_mode manual
/doctor
```

### Goal 没有继续

检查：

- `/goal list` 中 Goal 是否处于 paused/active/budget_limited。
- Goal 调度器是否 running。
- 是否有 `LastRunErr`。

可尝试：

```text
/goal resume 1
```

### 会话找不到

检查：

- `/sessions` 是否能列出历史。
- 数据目录是否变了。
- 是否使用了不同工作目录启动。

## 24. 不应上线的情况

出现以下情况时建议先停止上线：

- `go test ./...`、`go vet ./...`、`go build ./...` 任一失败。
- Web 首页打不开或 `/api/status` 失败。
- 真实密钥出现在 Git diff、日志、事件或前端页面中。
- 写文件权限可以绕过确认直接修改敏感文件。
- `/model` 切换后实际请求仍走旧模型。
- Goal 重启后无法恢复可继续状态。
- 会话刷新后丢失消息。
- Git discard/apply 误伤无关文件。
