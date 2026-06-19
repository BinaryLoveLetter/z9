# 可选真实 Provider 验收指南（B5）

本指南帮助确认有真实 API key 时模型链路是否正常工作。默认不自动运行，需要显式开启。

## 适用场景

- 发布前想确认模型链路端到端通畅。
- 切换了 provider 或模型版本后想验证兼容性。
- 排查"本地 fixture 都正常但真实任务不工作"的问题。

## 前置条件

- 已配置环境变量（二选一）：
  - `ANTHROPIC_API_KEY` — 使用 Claude 模型。
  - `DEEPSEEK_API_KEY` — 使用 DeepSeek 模型。
- 显式设置 `ALARIC_RUN_REAL_PROVIDER_E2E=1` 开启真实 E2E。

**安全提醒**：不要把 API key 写入文档、代码、测试 fixture、截图或 git 提交。

## 手工验收步骤

### 方式一：Web UI 手工验收

1. 启动 Alaric 应用，确认 provider 状态显示已连接。
2. 输入一个低风险任务，例如：
   - `"检查 README.md 是否有拼写错误"`
   - `"列出当前目录下的文件"`
3. 观察任务是否产生 run id、执行摘要、最终报告和 Run Details。
4. 确认最终报告的摘要、验证状态、风险和下一步都有合理内容。

### 方式二：Go E2E 测试（自动化）

```bash
# 设置环境变量（PowerShell）
$env:ALARIC_RUN_REAL_PROVIDER_E2E = "1"
$env:DEEPSEEK_API_KEY = "<your-deepseek-api-key>"  # 或 ANTHROPIC_API_KEY

# 运行真实 provider E2E 测试
go test -count=1 -v ./internal/agent -run "TestE2E"

# 清理
Remove-Item Env:ALARIC_RUN_REAL_PROVIDER_E2E
Remove-Item Env:DEEPSEEK_API_KEY
```

### 方式三：综合回归（带真实 provider）

```bash
$env:ALARIC_RUN_REAL_PROVIDER_E2E = "1"
$env:DEEPSEEK_API_KEY = "<your-deepseek-api-key>"

# 运行回归预检（包含真实 provider 测试）
.\scripts\regression-preflight.ps1
```

## 预期结果

### 成功

- Go E2E 测试输出 `PASS`。
- Web UI 任务产生完整的 final report（status、validation、risks、next_steps）。
- 日志中不出现真实 key 值（已被脱敏）。

### 常见失败类型

| 失败类型 | 表现 | 排查方向 |
|---------|------|---------|
| 网络 | 超时或连接拒绝 | 检查网络代理、防火墙、DNS |
| 认证 | 401/403 错误 | 检查 key 是否正确、是否过期 |
| 模型响应 | 模型返回错误或空响应 | 检查模型名称、token 额度、rate limit |
| 工具执行 | 模型调用了工具但执行失败 | 检查工作目录权限、沙箱配置 |
| 验证失败 | 任务完成但自动验证不通过 | 查看 Run Details 中的验证详情 |

## 安全边界

- 测试代码中不硬编码任何 key。
- 环境变量名记录在文档中，真实值不记录。
- Go E2E 测试通过 `t.Skip()` 在无 key 时跳过，不阻断本地基线。
- 日志和 session events 中的 key 已被脱敏（由 `TestSessionEventsRedactSecrets` 保障）。

## 后续决策

如果手工验收通过且需要常态化：
- 可将真实 provider E2E 纳入 CI 的 gated job（需要 CI secrets 管理）。
- 当前建议保持手动触发，不作为日常回归依赖。
