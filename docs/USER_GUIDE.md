# Alaric 用户指南

## 快速开始

### 安装

```bash
# 克隆仓库
git clone https://github.com/alaric-ai/alaric.git
cd alaric

# 构建前端
cd frontend && npm ci && npm run build:embed && cd ..

# 构建后端
go build -o alaric ./cmd/alaric
```

### 配置 Provider

创建 `.alaric.toml` 文件或设置环境变量：

```bash
# 方式一：环境变量
export OPENAI_API_KEY="<your-openai-api-key>"
export ANTHROPIC_API_KEY="<your-anthropic-api-key>"
export DEEPSEEK_API_KEY="<your-deepseek-api-key>"

# 方式二：配置文件 (.alaric.toml)
[providers.openai]
api_key = "<your-openai-api-key>"
model = "gpt-4o"

[providers.deepseek]
api_key = "<your-deepseek-api-key>"
base_url = "https://api.deepseek.com"
model = "deepseek-v4-pro"
```

### 启动

```bash
# Web 界面（推荐）
./alaric --web
# → http://127.0.0.1:9876

# TUI 终端界面
./alaric

# 单次执行
./alaric --run "帮我写一个 HTTP 服务"
```

### Web 监听安全

Web 默认只监听 `127.0.0.1:9876`，本机使用时不要改成通配地址。如果必须监听局域网或全部网卡，必须同时配置 `ALARIC_API_TOKEN`，否则 Alaric 会拒绝启动。

```powershell
$env:ALARIC_WEB_ADDR="0.0.0.0:9876"
$env:ALARIC_API_TOKEN="<请使用随机长 token>"
.\alaric.exe --web
```

纯端口写法（例如 `9876`）等价于监听所有网卡，也必须配置 token。空 token 只适用于没有通过反向代理、SSH 隧道或端口转发对外暴露的本机监听。

如果通过反向代理对外提供 Web 界面，必须配置 token，并在代理层配置 TLS 与访问控制。Alaric 自身的 Web 监听不提供 TLS；TLS 在反向代理终止时，还应设置 `ALARIC_SECURE_COOKIE=true`。

## 常用命令

### 斜杠命令

| 命令 | 说明 |
|------|------|
| `/help` | 显示帮助 |
| `/status` | 显示当前状态 |
| `/test` | 运行测试 |
| `/commit` | 提交代码 |
| `/ship` | 发布前检查 |

### 工具

| 工具 | 说明 |
|------|------|
| `bash` | 执行 shell 命令 |
| `read` | 读取文件 |
| `write` | 写入文件 |
| `edit` | 编辑文件 |
| `grep` | 搜索代码 |
| `glob` | 查找文件 |
| `ls` | 列出目录 |

## 配置说明

### 主要配置项

```toml
[settings]
default_model = "deepseek-v4-pro"  # 默认模型
max_turns = 50                      # 最大对话轮次
permission_mode = "default"         # 权限模式

[settings.sandbox]
enabled = true                      # 启用沙箱
network = "local"                   # 网络隔离
```

### 权限模式

| 模式 | 说明 |
|------|------|
| `default` | 需要确认写操作 |
| `accept_edits` | 自动接受文件编辑 |
| `bypass` | 跳过所有确认（危险） |

## 高级功能

### MCP 集成

```toml
[mcp_servers.my_server]
command = "node"
args = ["server.js"]
enabled = true
stdio_framing = "jsonl"
startup_timeout = "10s"
inherit_env = false
```

`stdio_framing` 默认为 `jsonl`，即每行一个 JSON-RPC 消息。
只有旧 MCP server 依赖 `Content-Length` 帧时，才改为
`content_length`。

`startup_timeout` 控制子进程启动和 MCP 握手超时，默认为 `10s`，最大为 `60s`。超出范围或格式无效时会回退到安全默认值。

`inherit_env` 默认为 `false`；只有显式设为 `true` 才继承完整父进程环境。
`inherit_env = false` 仅继承运行必需的系统环境变量，再叠加
`[mcp_servers.<name>.env]` 中的显式配置，可避免把 Provider API Key
等无关凭据传给 MCP 子进程。

#### Windows：Playwright MCP

建议将 Playwright MCP 固定安装在用户的 `.alaric/mcp/playwright`
目录，再让 Alaric 通过 `node` 直接启动其 `cli.js`。这样不会在
每次启动时重新解析远程版本。

需要 Node.js 18 或更高版本。在 PowerShell 中执行：

```powershell
$mcpRoot = Join-Path $env:USERPROFILE ".alaric\mcp\playwright"
New-Item -ItemType Directory -Force -Path $mcpRoot | Out-Null
npm install --prefix $mcpRoot --save-exact --omit=dev --ignore-scripts "@playwright/mcp@0.0.78"
```

然后在本机 `.alaric.toml` 中添加以下配置。请把 `<你的用户名>` 替换为实际 Windows 用户名；配置中的路径不会自动展开环境变量。

```toml
[mcp_servers.playwright]
command = "node"
args = [
  "C:/Users/<你的用户名>/.alaric/mcp/playwright/node_modules/@playwright/mcp/cli.js",
  "--browser",
  "chrome",
  "--user-data-dir",
  "C:/Users/<你的用户名>/.alaric/mcp/playwright/profiles/douyin",
  "--output-dir",
  "C:/Users/<你的用户名>/.alaric/mcp/playwright/artifacts",
  "--output-max-size",
  "52428800",
  "--image-responses",
  "omit",
  "--codegen",
  "none"
]
enabled = true
stdio_framing = "jsonl"
startup_timeout = "30s"
inherit_env = false
```

不要添加 `--headless`。首次触发浏览器工具后，在打开的 Chrome 窗口中手工登录抖音。后续会话会复用专用 `douyin` profile 中的登录状态。

Playwright MCP 默认包含导航、点击、输入、上传文件和执行页面代码等工具。
Alaric 默认会逐次请求权限确认；进行浏览器分析时不要使用 `bypass`
权限模式。

不要把日常 Chrome profile 或正在使用的 Chrome 数据目录配置为 `--user-data-dir`。专用 profile 可减少 Cookie、邮箱、支付与其他个人会话被暴露给浏览器智能体的风险。

### LSP 集成

```toml
[[lsp_servers]]
command = "gopls"
args = ["serve"]
enabled = true
```

### 自动化任务

```bash
# 创建定时任务
curl -X POST http://localhost:9876/api/automation \
  -H "Content-Type: application/json" \
  -d '{"name": "daily-check", "cron_expr": "0 9 * * *", "goal_prompt": "检查代码质量"}'
```

## 故障排除

### 常见问题

1. **API Key 错误**
   ```
   错误：API key 无效
   解决：检查环境变量或 .alaric.toml 配置
   ```

2. **数据库锁定**
   ```
   错误：database is locked
   解决：关闭其他 Alaric 实例
   ```

3. **前端加载失败**
   ```
   错误：Monaco Editor 加载超时
   解决：检查网络连接，或使用 TUI 模式
   ```

## 更多信息

- [README](../README.md) - 项目概述
- [CHANGELOG](../CHANGELOG.md) - 版本历史
- [CONTRIBUTING](../CONTRIBUTING.md) - 贡献指南
