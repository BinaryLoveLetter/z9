# 个人测试分层

本文档用于自用开发时选择验证强度，不用于公开发布流程。

## 影响计划

需要先快速判断影响面时，运行只读影响计划：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1
```

需要验证某类文件变更会触发哪些计划，但不想制造真实 git diff 时，可以传入模拟文件列表：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/package.json
```

它会根据当前 staged、unstaged 和 untracked 文件输出：

- 影响面：Go、前端、脚本、文档。
- 日常门禁：当前 diff 对应的最小验证命令。
- 聚焦脚本检查：维护脚本、Agent 规则入口和敏感忽略边界变更时，对应的最小自测命令。
- 推荐 smoke：Run Details、daily workflow、LeftTree 或 Workspace 等聚焦浏览器 smoke。
- 完整门禁：适合阶段性复核或推送私人仓库前执行。

## 日常门禁

小改动优先执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly
```

需要复核提交前计划映射本身时，也可以传入模拟文件列表：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend/package.json
```

`pre-commit-local.ps1 -PlanOnly` 会做空白检查、敏感扫描，并把 `scripts\test-impact-plan.ps1` 纳入验证计划；如果已经单独运行过影响计划，可以把它作为同一份计划复核，不需要为了文档流程重复执行。`-PlanOnlyNoScan` 只用于 Agent 回归脚本快速读取计划输出，日常本地门禁不要使用它。

如果计划合理，再执行计划中的聚焦命令。前端组件有同名测试时，优先跑 targeted Vitest；没有同名测试或影响面较宽时，回退到全量 `npm test`。

## 阶段性门禁

较大改动或完成一组任务后执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick
```

它覆盖 Doctor、敏感信息检查、Agent 回归、FastOnly Go 测试、Windows binary 构建、Web startup precheck、进程健康脚本预检和本地临时产物预览。

需要确认 Go race detector 环境时执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1
```

Windows 下 `-race` 需要 `CGO_ENABLED=1` 和可用 C 编译器。环境 ready 后可加 `-Run` 实际执行默认 race 包集合；环境缺失时脚本输出 skip 原因并以 0 退出。

## 完整门禁

准备推送私人仓库、做大重构或怀疑基础能力被影响时执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -Full
```

完整门禁会扩大到全项目 Go short tests、`go vet ./...`、可用时的 `golangci-lint`、前端 lint、Windows binary 构建和 Web startup precheck。

如果已经准备推送私人仓库，使用 `scripts\personal-push-gate.ps1` 作为最后一层本地守门；它会要求工作区干净，并额外覆盖进程健康脚本预检、本地临时产物预览和前端交互性能 smoke。

## 边界

- 不为了省时间跳过 secret scan。
- 不把真实 API Key、token、cookie、Bearer value、密码或 private value 写入测试 fixture。
- 不用 smoke 替代必要的单元测试；smoke 只验证用户可见路径不空白、不报错。
- 不发布时也保留完整门禁入口，作为本地长期演进的回归基线。
