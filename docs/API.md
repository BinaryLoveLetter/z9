# Alaric API 文档

## 基础信息

- 基础 URL: `http://localhost:9876`
- 认证: Bearer Token 或 Query Parameter
- 响应格式: `{ ok: boolean, data?: any, error?: string }`

## RAC-12 ACP 只读边界

截至 2026-07-03，本文档里的 `GET /api/session/snapshot`、`GET /api/session/revert-plan` 和 `GET /api/acp/capabilities` 只描述当前本地只读 HTTP 接口。它们不是 ACP JSON-RPC handshake，不发布 remote ACP endpoint，不声明 ACP-compliant Agent，也不代表真实 runner、自动恢复、文件写入或 destructive restore 已开放。

这些接口和对应导出脚本只输出安全摘要、计数、状态、fingerprint、blocked reason 和能力草案；不会返回真实 API Key、token、cookie、Bearer value、prompt body、message body、event payload、audit input、完整 diff、文件内容、runner payload、tool output 或完整 stdout/stderr。

## 核心 API

### 会话管理

#### 创建会话
```http
POST /api/session/new
Content-Type: application/json

{
  "title": "会话标题"
}
```

#### 获取会话列表
```http
GET /api/sessions
```

#### 获取会话详情
```http
GET /api/session?id={session_id}
```

#### 获取会话事件
```http
GET /api/session/events?session_id={session_id}
```

#### 获取 Run Recovery 只读恢复决策
```http
GET /api/session/recovery?session_id={session_id}&run_id={run_id}
```

`run_id` 可选；为空时返回该会话最新可恢复的中断 run。响应只根据持久 `session_events`、`task.run` 和 `run.report` 生成恢复决策，包含 `can_resume`、`confirm_required`、`mode`、`reason`、`suggested_prompt`、`workspace_state` 和 `goal` 等安全摘要。该接口不启动模型、不执行工具、不恢复旧 SSE / goroutine，也不继承未完成权限请求。`workspace_state` 只包含 git 状态 fingerprint、branch 和 dirty 计数等摘要，不包含 diff、文件内容或工具输出；fingerprint 缺失、当前状态不可用或状态变化时仍允许显式继续，但会要求先复核。若 run 关联的 Goal 已进入 `complete`、`incomplete` 或 `failed` 终态，`can_resume=false`。

#### 显式继续中断 Run
```http
POST /api/session/resume
Content-Type: application/json

{
  "session_id": "session-id",
  "run_id": "run-id",
  "confirm": true,
  "mode": "continue"
}
```

该接口只接受 `confirm=true` 的显式请求。服务端会先重新调用 Run Recovery 决策，只有目标 run 处于可恢复中断状态、没有最终报告且关联 Goal 未处于终态时，才复用 `/api/start` 链路创建新的 continuation run。响应返回新的 `request_id`、`run_id`、原 `session_id` 和 `resumed_from_run_id`；不会恢复旧内存态、旧工具进程、旧 SSE 连接或未完成权限请求。

#### 获取只读会话快照
```http
GET /api/session/snapshot?session_id={session_id}
```

`session_id` 为空时返回最近可用于生成只读快照的会话。响应只包含 session 元数据、runtime 计数、latest event 的 key 摘要、permission audit 摘要和关联 Goal 摘要；不返回消息正文、event data、audit input、diff 或文件内容。脚本入口 `scripts/export-session-snapshot.ps1` 会把该接口结果和 worktree fingerprint 合并写入 ignored 的 `.alaric/snapshots/latest.json`，供后续只读 revert plan 风险判断使用。

#### 获取只读 Session Revert Plan
```http
GET /api/session/revert-plan
```

该接口只读取当前工作目录固定 ignored 报告 `.alaric/snapshots/revert-plan.json`；报告缺失、工作目录缺失或读取失败时仍返回 200，并以 `status=unavailable`、`failure_category=input_missing` 等字段说明原因。响应只返回白名单字段，并强制 `sensitive_policy.read_only=true`、`revert_plan.executes_revert=false`、`revert_plan.destructive_command_generated=false`；不运行脚本、不生成或执行恢复命令、不读取 diff、文件内容、audit input、message body 或完整输出。

#### 获取 ACP 只读能力草案
```http
GET /api/acp/capabilities?session_id={session_id}
```

该接口只返回 Alaric 当前可安全公开的 ACP provider capability draft，不是 ACP JSON-RPC `initialize`，也不接受 JSON-RPC request。响应会明确 `compliantAgent=false`，并把 `session/new`、`session/prompt`、`session/cancel`、`session/update`、`session/delete`、`terminal/*`、`fs/write` 等未实现或危险能力标记为不可用。`statusMapping` 和 `snapshotMapping` 只包含状态可用性、计数、event key 数量、permission audit 数量和 Goal 数量；不返回完整 `/api/status`、完整 snapshot、消息正文、event data、audit input、diff、文件内容或完整输出。

### 聊天交互

#### 发送消息
```http
POST /api/start
Content-Type: application/json

{
  "session_id": "session-id",
  "content": "消息内容",
  "images": []
}
```

#### 流式响应
```http
GET /api/stream?session_id={session_id}
Accept: text/event-stream

# 返回 SSE 事件流
data: {"type":"content_delta","delta":"Hello"}
data: {"type":"content_stop"}
data: {"type":"complete","usage":{...}}
```

#### 中止执行
```http
POST /api/abort
Content-Type: application/json

{
  "session_id": "session-id"
}
```

### Agent 管理

#### 获取 Agent 线程
```http
GET /api/agent/threads?session_id={session_id}
```

#### 查看待处理 Agent Review 摘要
`GET /api/status?session_id={session_id}` 的响应包含 `agent_reviews`。该字段只汇总 run artifact 元数据，不读取 diff 正文：

- `pending_count`：仍需处理的 review 数量。
- `ready_count`：可直接打开本地 review 的数量。
- `manual_review_count`：需要手工合并或丢弃的数量。
- `stale_count`：artifact 仍显示待处理，但本地 worktree 已不存在的数量。
- `resolved_count`：最近扫描范围内已采纳、已丢弃或已标记手工合并的数量。
- `items`：最多返回 10 条待处理项，包含 session、thread、worktree、`worktree_exists`、文件计数和少量文件名预览。

#### 运行 Agent
```http
POST /api/agent/run
Content-Type: application/json

{
  "session_id": "session-id",
  "prompt": "任务描述",
  "max_turns": 50
}
```

#### 并行运行 Agent
```http
POST /api/agent/run-parallel
Content-Type: application/json

{
  "tasks": [
    "任务1",
    "任务2"
  ]
}
```
`tasks` 接收 1 到 10 个非空字符串，服务端会自动去掉每个任务两端的空白字符，并忽略空白任务。

#### 获取并行状态
```http
GET /api/agent/parallel/status?run_id={run_id}
```
`run_id` 必填，服务端会去掉两端空白；空白值返回 400。响应使用统一 envelope，`data.status` 可能为 `running`、`completed`、`failed`、`not_found` 或 `unknown`，`data.threads` 返回匹配到的线程摘要。
`data.threads` 始终是数组；没有匹配线程或后端状态未知时返回空数组。

#### 监听并行进度
```http
GET /api/agent/parallel/stream?run_id={run_id}
Accept: text/event-stream
```
`run_id` 必填，服务端会去掉两端空白；空白值在进入 SSE 前返回统一 JSON 400。正常情况下返回 SSE 事件流，每条 `data` 是 JSON：

```json
{
  "run_id": "run-123",
  "status": "analyzing",
  "progress": 50,
  "message": "Analyzing tasks... 50%"
}
```
进度事件使用 `status=analyzing` 且 `progress` 为 `0` 到 `90`；最终完成事件使用 `status=completed` 且 `progress=100`。

### Git 操作

#### 获取 Git 状态
```http
GET /api/git/status
```

#### 获取分支列表
```http
GET /api/git/branches
```

#### 获取提交历史
```http
GET /api/git/log?limit=10
```

#### 创建分支
```http
POST /api/git/branch
Content-Type: application/json

{
  "action": "create",
  "name": "feature-branch"
}
```

#### 提交代码
```http
POST /api/git/commit
Content-Type: application/json

{
  "message": "commit message"
}
```

#### 推送代码
```http
POST /api/git/push
```

#### 拉取代码
```http
POST /api/git/pull
```

#### 创建 PR
```http
POST /api/git/pr
Content-Type: application/json

{
  "title": "PR 标题",
  "body": "PR 描述",
  "dry_run": false
}
```

### GitHub 集成

#### 获取 GitHub 状态
```http
GET /api/github/status
```

#### 获取 CI 检查
```http
GET /api/github/checks
```

#### 获取评论
```http
GET /api/github/comments
```

#### 处理评论
```http
POST /api/github/comment/start
Content-Type: application/json

{
  "comment_id": "comment-id",
  "session_id": "session-id"
}
```

### 系统状态

#### 获取系统状态
```http
GET /api/status
```

#### 获取当前运行时模型设置
```http
GET /api/model/settings
```

返回当前 Web 进程看到的 provider、`base_url`、模型名、凭据环境变量名和凭据加载状态。响应不会包含真实 API Key。

示例响应：

```json
{
  "ok": true,
  "provider": "deepseek",
  "base_url": "https://api.deepseek.com",
  "model": "deepseek-v4-pro",
  "env_var": "DEEPSEEK_API_KEY",
  "credential_loaded": false,
  "credential_source": "missing",
  "runtime_only": true,
  "provider_defaults": {
    "openai": {
      "base_url": "https://api.openai.com/v1",
      "model": "gpt-4.1",
      "env_var": "OPENAI_API_KEY"
    },
    "azure": {
      "base_url": "",
      "model": "",
      "env_var": "AZURE_OPENAI_API_KEY"
    }
  }
}
```

`provider_defaults` 由后端模型注册表和 provider 默认地址生成，供前端切换 provider 时重置 `base_url` 和模型名；它只包含公开默认值和环境变量名，不包含真实 API Key。

Web 设置接口里的 `model` 是 Alaric 内部模型 ID。已注册模型会在后端映射成 provider 请求里的 `APIModel`；未知模型 ID 会按输入值原样作为 OpenAI-compatible `model` 字段发送。

#### 拉取 Provider 模型列表
```http
POST /api/model/settings/models
Content-Type: application/json

{
  "provider": "deepseek",
  "base_url": "https://your-openai-compatible-endpoint.example/v1",
  "api_key": "<key>",
  "timeout_seconds": 30
}
```

调用 OpenAI-compatible `/models` 读取当前地址支持的模型 ID，`model` 字段可省略。`api_key` 可留空，留空时使用当前进程环境变量或已加载的运行时凭据。响应只返回排序去重后的 `models`、`status`、`reason`、耗时、HTTP 状态和短错误摘要；不会返回真实 API Key 或 Provider 原始完整响应。

部分中转服务不开放 `/models`，这时模型列表可能失败，但不必然代表 `/chat/completions` 不可用；仍可手动填写模型名并执行“测试模型设置”。

#### 测试模型设置
```http
POST /api/model/settings/test
Content-Type: application/json

{
  "provider": "deepseek",
  "base_url": "https://your-openai-compatible-endpoint.example/v1",
  "model": "deepseek-v4-pro",
  "api_key": "<key>",
  "timeout_seconds": 30
}
```

只执行一次短连通性测试，不修改默认模型。`api_key` 可留空，留空时使用当前进程环境变量或已加载的运行时凭据。响应包含 `status`、`reason`、耗时、HTTP 状态和短 preview；不包含真实 API Key 或完整响应。

#### 测试并应用模型设置
```http
POST /api/model/settings/apply
Content-Type: application/json

{
  "provider": "deepseek",
  "base_url": "https://your-openai-compatible-endpoint.example/v1",
  "model": "deepseek-v4-pro",
  "api_key": "<key>",
  "timeout_seconds": 30
}
```

先执行同样的连通性测试；通过后更新当前 Web 进程内存里的默认 provider、模型和 provider 配置，并把本次 API Key 写入当前进程环境变量。不会写入仓库文件或本地报告，重启后是否保留取决于本机环境变量和 ignored 本地配置。

#### 获取能力计划
```http
GET /api/capability/plan
```

#### 审计导出
```http
GET /api/audit/export?session_id={session_id}&run_id={run_id}
```
返回当前 session/run 的本地脱敏审计包。`export.security.permission_audit` 在本进程已有权限审计记录时出现，包含最近脱敏决策、replay 检查和 bash、MCP、network、file_write、git 边界覆盖摘要；不包含原始工具输出、完整 diff 或真实密钥值。

### 自动化

#### 获取自动化列表
```http
GET /api/automations
```

#### 创建自动化
```http
POST /api/automation
Content-Type: application/json

{
  "name": "任务名称",
  "cron_expr": "0 9 * * *",
  "goal_prompt": "任务描述",
  "goal_budget": 100000,
  "enabled": true
}
```

#### 更新自动化
```http
PUT /api/automation
Content-Type: application/json

{
  "id": "automation-id",
  "enabled": false
}
```

#### 删除自动化
```http
DELETE /api/automation?id={automation_id}
```

### MCP 管理

#### 获取 MCP 列表
```http
GET /api/mcp/servers
```

#### 添加 MCP 服务器
```http
POST /api/mcp/add
Content-Type: application/json

{
  "name": "server-name",
  "command": "node",
  "args": ["server.js"],
  "enabled": true
}
```

#### 切换 MCP 状态
```http
POST /api/mcp/toggle
Content-Type: application/json

{
  "name": "server-name",
  "enabled": true
}
```

#### 删除 MCP 服务器
```http
DELETE /api/mcp/remove?name={server_name}
```

### 工作区

#### 获取工作区信息
```http
GET /api/workspace
```

#### 获取文件列表
```http
GET /api/workspace/files?path={path}
```

### 环境配置

#### 获取环境配置
```http
GET /api/environment
```

#### 更新环境配置
```http
PUT /api/environment
Content-Type: application/json

{
  "key": "value"
}
```

## 错误码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## SSE 事件类型

| 类型 | 说明 |
|------|------|
| `content_delta` | 内容增量 |
| `content_stop` | 内容结束 |
| `tool_use_start` | 工具调用开始 |
| `tool_use_stop` | 工具调用结束 |
| `thinking` | 思考过程 |
| `complete` | 完成 |
| `error` | 错误 |

## 示例

### 完整聊天流程

```javascript
// 1. 创建会话
const session = await fetch('/api/session/new', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ title: '新会话' })
}).then(r => r.json())

// 2. 发送消息
const response = await fetch('/api/start', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    session_id: session.data.id,
    content: '帮我写一个 HTTP 服务'
  })
}).then(r => r.json())

// 3. 监听流式响应
const eventSource = new EventSource(
  `/api/stream?session_id=${session.data.id}`
)
eventSource.onmessage = (event) => {
  const data = JSON.parse(event.data)
  if (data.type === 'content_delta') {
    // 处理增量内容
  }
}
```
