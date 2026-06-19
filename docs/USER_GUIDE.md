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
```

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
