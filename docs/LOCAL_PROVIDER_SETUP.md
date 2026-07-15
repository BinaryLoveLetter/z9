# 本地 Provider 配置与连通性检查

本文档只记录本机自用配置方式，不保存真实 API Key、token 或私有凭据值。

## 配置原则

- 真实 API Key 只放在本机环境变量里，不写入仓库文件。
- 当前项目配置加载器只读取仓库根目录的 `.alaric.toml`；`.z9.toml` 和 `.z9.local.toml` 即使处于 Git ignore，也不是当前运行时配置入口。
- `.alaric.toml` 是本机私有配置文件，但仍只记录非密钥配置，不写真实 API Key。
- 提交到仓库的示例只能写 provider、`base_url`、模型名和环境变量名，不能写真实密钥。
- 如果使用第三方 OpenAI-compatible 地址，必须显式配置 `base_url`，否则自动检测会使用内置默认地址。

## 推荐本机配置

把下面内容放到仓库根目录的 `.alaric.toml`。不要把真实 key 写进这个文件。

```toml
default_provider = "deepseek"
max_turns = 50
max_tool_calls_per_turn = 8

[provider.deepseek]
base_url = "https://your-openai-compatible-endpoint.example/v1"
model = "deepseek-v4-pro"
```

然后在当前 PowerShell 会话里设置环境变量：

```powershell
$env:DEEPSEEK_API_KEY = "<your-provider-api-key>"
```

需要长期保存在当前 Windows 用户环境时，用：

```powershell
[Environment]::SetEnvironmentVariable("DEEPSEEK_API_KEY", "<your-provider-api-key>", "User")
```

设置后重新打开终端或重启应用，让进程读取到新的环境变量。

### 小米 MiMo Token Plan

MiMo Token Plan 中国区可以使用下面的非密钥配置：

```toml
default_provider = "mimo"

[provider.mimo]
base_url = "https://token-plan-cn.xiaomimimo.com/v1"
model = "mimo-v2.5-pro"
```

密钥只放到 `MIMO_API_KEY`：

```powershell
$env:MIMO_API_KEY = "<your-mimo-token-plan-key>"
```

`mimo-v2.5-pro` 是文本模型。当前 MiMo 连接检查使用 `max_completion_tokens`，并显式发送 `thinking.type=disabled`，避免短探针或工具调用只返回 reasoning 而没有最终正文。协议字段可参考 [MiMo OpenAI-compatible API](https://mimo.mi.com/docs/en-US/api/chat/openai-api) 和 [MiMo Token Plan Codex 配置](https://mimo.mi.com/docs/en-US/tokenplan/integration/codex-configuration)。

## Web 设置面板运行时切换

Web 设置里的“本地模型”区域可以直接填写：

- `Provider`
- `Base URL`
- 模型名
- API Key

切换 `Provider` 时，面板会使用 `/api/model/settings` 返回的 `provider_defaults`，把 `Base URL` 和模型名重置为后端模型注册表里的默认值；没有安全默认值的 `azure` / `local` 会清空这两项，避免继续沿用上一个 provider 的地址或模型。旧 API Key 也会被清空，防止误发到新的 provider。使用第三方中转时，直接覆盖 `Base URL`、模型名和 API Key 即可。

Web 设置面板里的模型名是 Alaric 内部模型 ID。对已注册模型，后端会把它映射为 provider 请求里的 `APIModel`；Web 运行时手填的未知模型 ID 会按输入值原样发送。`.alaric.toml` 中的未知模型仍可能回退到 Provider 默认模型，跨重启使用前应先注册模型。`scripts/check-provider-connection.ps1 -Model` 则是脚本直接发给 provider 的原始模型名，不经过 Alaric 模型注册表映射。

模型输入框旁边的“拉取模型”按钮会用当前 `Provider`、`Base URL` 和 API Key 调用 OpenAI-compatible `/models`，把返回的模型 ID 作为候选列表。这个操作只读列表，不应用配置，不保存 API Key，也不返回 Provider 原始完整响应。部分中转服务不开放 `/models`，失败时仍可手动填写模型名，再用“测试连接”验证 `/chat/completions`。

点击“测试连接”只验证当前输入，不改变运行时默认模型。点击“测试并应用”会先调用同一个 OpenAI-compatible `/chat/completions` 短测试；通过后只更新当前 Web 进程内存里的默认 provider、模型和 provider 配置，并把本次 API Key 写入当前进程环境变量，供后续同进程请求复用。

这个入口不会把 API Key 写入仓库文件、示例配置、文档或 `.alaric/` 结构化报告。前端不会把 API Key 保存到 localStorage、settings store 或构建产物；应用成功后输入框会清空。需要重启后仍然生效时，仍按上面的“推荐本机配置”把 `base_url` 和模型写到本地 ignored 配置文件，并把真实 key 放到本机环境变量。

## 安全连通性检查

使用脚本检查 OpenAI-compatible `/chat/completions` 是否可用：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-connection.ps1 `
  -Provider deepseek `
  -BaseUrl "https://your-openai-compatible-endpoint.example/v1" `
  -Model "deepseek-v4-pro" `
  -EnvVar "DEEPSEEK_API_KEY"
```

MiMo 已内置 Token Plan 中国区默认地址、模型和环境变量名；设置 `MIMO_API_KEY` 后可以直接运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-connection.ps1 `
  -Provider mimo
```

如果需要结构化报告，写入 ignored 的本地产物目录：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-connection.ps1 `
  -Provider deepseek `
  -BaseUrl "https://your-openai-compatible-endpoint.example/v1" `
  -Model "deepseek-v4-pro" `
  -EnvVar "DEEPSEEK_API_KEY" `
  -Json `
  -OutputPath ".alaric/provider/latest.json"
```

使用脚本单独检查 OpenAI-compatible `/models` 是否可用：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-models.ps1 `
  -Provider deepseek `
  -BaseUrl "https://your-openai-compatible-endpoint.example/v1" `
  -EnvVar "DEEPSEEK_API_KEY"
```

MiMo 模型列表探针也会复用同一默认地址和 `MIMO_API_KEY`：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-models.ps1 `
  -Provider mimo
```

部分 Provider 不开放 `/models`。模型列表探针失败不代表 `/chat/completions` 一定不可用，应以连接检查为准。

如果需要结构化模型列表，写入 ignored 的本地产物目录：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-provider-models.ps1 `
  -Provider deepseek `
  -BaseUrl "https://your-openai-compatible-endpoint.example/v1" `
  -EnvVar "DEEPSEEK_API_KEY" `
  -Json `
  -OutputPath ".alaric/provider/models.json"
```

脚本会报告：

- provider 名称、环境变量名、是否检测到凭据。
- 脱敏后的 `base_url` 和 endpoint。
- HTTP 状态、耗时、短错误摘要、短回复预览或模型 ID 数量。
- 报告敏感策略，明确不保存密钥、不保存完整 prompt、不保存 Provider 原始完整响应、不读取私有配置文件内容。
- `sk-`、`tp-` 等已知密钥前缀会在短错误摘要和预览中脱敏。

## 常见结果

- `pass reason=ok`：凭据、地址、模型和 `/chat/completions` 兼容性可用。
- `block reason=auth_failed`：环境变量存在，但 provider 返回 401/403，通常是 key 错误、key 与地址不匹配或账号权限不足。
- `block provider.credential`：环境变量缺失，先设置对应环境变量。
- `review reason=endpoint_not_found`：地址路径或模型名不被该 provider 接受。
- `review reason=provider_unavailable`：限流、容量不足或 provider 5xx，稍后重试或换模型。
- `review reason=empty_models`：`/models` 返回成功但没有模型 ID，可继续手动填写模型名测试 `/chat/completions`。

## 前端验证顺序

1. 先运行 `scripts/check-provider-connection.ps1`，确认模型接口通。
2. 再运行 `go run ./cmd/alaric --run "请只回复 OK"`，确认 Alaric CLI 使用同一配置能拿到模型回复。
3. 最后启动 Web 和前端截图，确认 UI 会话里能看到真实模型回答。
