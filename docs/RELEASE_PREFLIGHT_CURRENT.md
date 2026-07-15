# 当前发布前最小验收入口

## 适用范围

本文档是当前阶段发布前复跑入口。它不替代完整的 [`RELEASE_CANDIDATE_ACCEPTANCE_MATRIX.md`](RELEASE_CANDIDATE_ACCEPTANCE_MATRIX.md) 和 [`USER_TEST_GUIDE.md`](USER_TEST_GUIDE.md)，只列出现在最值得先跑、能覆盖主要风险的最小检查集。

本入口只做本地验收，不创建 release tag、不 push、不发布二进制、不创建 PR，也不要求真实 Provider 凭据才能完成基础门禁。

## 前置规则

- 真实 API key、token、cookie、Bearer value、密码或私密值不能写入仓库、文档、日志、测试 fixture 或提交记录。
- Provider 凭据只通过本机环境变量或本机忽略配置注入。
- 开始前先确认工作树状态，避免把临时文件、构建产物或本机配置误提交。
- local runner 面向当前私人自用场景默认开启；它复用既有 local harness、权限确认和策略边界。配置为 `local_runner_enabled=false` 时仍可回退到 legacy Web harness，但该值可能是主动降级或旧配置遗留，需要人工复核。

## 最小命令门禁

从仓库根目录执行：

```powershell
git status --short
go test -short -count=1 ./...
go vet ./...
go build ./...
go build -o alaric.exe ./cmd/alaric
```

前端门禁：

```powershell
cd frontend
npm ci
npm run lint
npm run build:embed
cd ..
```

收尾检查：

```powershell
git diff --check
```

## Release Checklist 建议项

优先通过 Web Health 面板运行 release checklist；如果只做最小复跑，至少覆盖以下项：

| 检查项 | 作用 | 期望 |
|---|---|---|
| `go-test-short` | 快速 Go 测试信号 | passed |
| `go-vet` | Go 静态检查 | passed |
| `go-build` | Go 包编译 | passed |
| `binary-build` | 最终二进制产物构建 | passed |
| `frontend-build` | 前端生产构建和 Go embed 同步 | passed |
| `frontend-lint` | 前端 lint | passed |
| `git-diff-check` | patch 和空白字符检查 | passed |
| `secret-scan` | staged/unstaged diff 敏感信息检查 | passed |
| `web-http-smoke` | `/ping`、`/api/status`、首页和静态资源 smoke | passed |
| `local-runner-preflight` | local runner 默认执行链路的只读前置检查 | 默认配置下 passed；配置为 `false` 时允许 skipped，但必须复核主动降级或旧配置遗留 |

`local-runner-smoke` 和 `web-vision-smoke` 仍是可选项。默认开启不等于每次 preflight 都运行真实任务，因此发布前需要验证 local runner 实际执行链路时应显式选择 `local-runner-smoke`；`web-vision-smoke` 只有在当前机器配置了可用视觉能力时才需要作为附加检查。

## Preflight Summary

`/api/release/checklist` 现在会在 GET、同步 POST、异步 job 启动和 job 轮询响应中返回 `preflight` 摘要。它只汇总本地状态，不会执行额外检查，不会连接 cloud provider，也不会上传代码、diff、shell 输出、审计包或凭据。

关键字段：

| 字段 | 含义 | 判断方式 |
|---|---|---|
| `overall_status` | 当前是否适合进入下一步复核 | `ready` 可进入人工复核；`review` 表示还需要运行或查看检查项；`running` 表示异步检查未完成；`blocked` 表示存在失败或明确阻塞 |
| `checklist_status` | 全部 checklist 项的聚合状态 | 包含 optional 项；用于判断整体覆盖情况 |
| `required_status` | 必需 checklist 项的聚合状态 | 发布前主要看这个字段；必需项失败或缺失时不能交付 |
| `failed` | 失败检查项摘要 | 只包含检查 ID、标题、required、状态和脱敏摘要 |
| `local_runner` | `local-runner-preflight` 摘要 | 默认应为 `passed`；`pending` / `missing` 表示尚未验证，`skipped` 表示配置为 `false` 且来源需要 review |
| `cloud_runner` | cloud runner dry-run 摘要 | 当前只用于说明配置和阻塞原因；`remote_write` 必须保持 `false` |
| `secret_scan` | `secret-scan` 摘要 | 失败时必须停止提交并先清理真实敏感值 |
| `recommended_next_action` | 推荐下一步 | 只作为复盘提示，不自动发布、不自动 push |

基础验收阻塞规则：

- `required_status=failed` 或 `required_status=missing`：先修复必需项，再重新运行 preflight。
- `required_status=pending`：说明只读取了默认 checklist 或尚未运行检查，不能当作通过。
- `overall_status=review` 且 `cloud_runner.status=blocked`：当前仍可继续本地验收；这只表示 cloud runner 真实远端执行还不能启用。
- `local_runner.status=pending` 或 `missing`：运行 `local-runner-preflight`，确认默认开启的本地执行链路。
- `local_runner.status=skipped`：说明配置当前为 `local_runner_enabled=false`；它不阻塞 required preflight，但必须确认这是有意降级还是旧配置遗留，并在健康矩阵中保持 review。
- `secret_scan.status=failed`：阻塞提交和发布前验收，必须先清理敏感信息。

## Web Smoke

构建二进制后启动 Web：

```powershell
$env:ALARIC_WEB_ADDR="127.0.0.1:9876"
.\alaric.exe --web
```

基础检查：

- `/ping` 返回 `ok`。
- 首页可以打开，没有白屏。
- 登录后 `/api/status` 返回 JSON。
- Health/Status 面板能看到 release checklist。
- 新建会话、发送一条只读任务、刷新后会话仍可恢复。
- Run Details 能显示 final report、validation、runner context 和 audit download 入口。

真实 Provider 只作为发布前增强 smoke 使用；缺少 Provider 时，系统应给出可读配置提示，不应泄露凭据或崩溃。

## Local Runner Smoke

先读 [`LOCAL_RUNNER_RELEASE_NOTE.md`](LOCAL_RUNNER_RELEASE_NOTE.md)。当前 local runner 默认启用，显式 smoke 用于验证实际执行链路，不负责打开功能开关。

基础检查：

```powershell
go test -count=1 ./internal/app ./internal/release -run "Test.*LocalRunner|Test.*Checklist"
```

显式 smoke：

```powershell
$env:ALARIC_LOCAL_RUNNER_SMOKE="1"
go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v
Remove-Item Env:\ALARIC_LOCAL_RUNNER_SMOKE
```

也可以在 Web Health 面板或 `/api/release/checklist` 中显式选择可选项 `local-runner-smoke`。该项内部会设置 `ALARIC_LOCAL_RUNNER_SMOKE=1` 并运行同一个 gated smoke；它失败时只影响 optional checklist 状态，不会把 required preflight 判为失败。

判定：

- 默认配置或旧版设置未包含该字段时，`local-runner-preflight` 应按 `local_runner_enabled=true` 通过。
- 配置为 `false` 时，`local-runner-preflight` 可以 skipped，但必须说明 `local runner disabled by current settings`、提示复核主动配置或旧配置遗留，并进入 review。
- 显式 smoke 通过后，Run Details 和 audit export 应能复盘 `execution_mode=local_runner`。
- 只有配置为 `false` 时才应记录 `execution_mode=legacy_harness`、`fallback_to=web_harness` 和 `fallback_reason=runner_execution_not_enabled`。

## 敏感信息扫描

提交前至少执行：

```powershell
git diff --unified=0 | Select-String -Pattern '^\+.*(sk-[A-Za-z0-9_-]+|Bearer\s+[A-Za-z0-9._-]+|api[_-]?key\s*[:=]\s*[^\s`]+|token\s*[:=]\s*[^\s`]+|password\s*[:=]\s*[^\s`]+)' -CaseSensitive
```

如果已经暂存，追加检查：

```powershell
git diff --cached --unified=0 | Select-String -Pattern '^\+.*(sk-[A-Za-z0-9_-]+|Bearer\s+[A-Za-z0-9._-]+|api[_-]?key\s*[:=]\s*[^\s`]+|token\s*[:=]\s*[^\s`]+|password\s*[:=]\s*[^\s`]+)' -CaseSensitive
```

只命中“不要记录 API key/token”这类安全说明文字可以记录为误报；命中真实值必须停止提交并先清理。

## 失败处理

- 最小命令门禁失败：先修复失败项，再只重跑相关命令和必要回归。
- Web smoke 失败：先检查认证、静态资源、服务日志和 release checklist 输出。
- local runner smoke 失败：停止本次发布判断并记录失败原因；如需临时恢复任务执行，可显式设置 `local_runner_enabled=false` 使用 legacy fallback，但不要把排障降级误写成默认策略。
- 敏感信息扫描失败：停止提交，清理真实凭据并确认历史未污染。
