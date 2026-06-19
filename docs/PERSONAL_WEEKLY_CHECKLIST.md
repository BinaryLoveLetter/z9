# 个人本地周检清单

## 使用方式

建议每周或连续开发数天后执行一次。目标不是做发布验收，而是用低成本确认当前仓库还处在可继续推进的状态。

每项都可以跳过，但跳过时最好在 `DEV_PROGRESS.md` 写一句原因，避免下次重复判断。

推荐入口：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1
```

时间紧时使用快速模式：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick
```

下面的拆解项主要用于排障：当周检脚本失败时，按对应步骤单独复跑。

## 1. 看当前进度

作用：确认现在真正该做什么，避免从旧计划或旧会话继续错误方向。

执行：

```powershell
Get-Content -Encoding utf8 DEV_PROGRESS.md -Head 20
```

检查：
- `当前剩余` 是否仍准确。
- `下一步建议` 是否包含“作用”。
- 最近完成项是否已经提交。

何时跳过：刚完成并提交一个小闭环，且 `DEV_PROGRESS.md` 已经在本轮更新。

## 2. 跑提交前本地守门

作用：快速发现空白错误、明显敏感信息和当前 diff 对应的最小验证建议，不重复执行完整验证。

执行：

```powershell
.\scripts\pre-commit-local.ps1 -PlanOnly
```

检查：
- `Whitespace check` 通过。
- `Secret scan` 没有真实 API key、token、cookie、Bearer value、密码或 private value。
- 验证计划和当前 diff 类型匹配。
- 输出没有误导性地要求执行与本次周检无关的重型命令。

何时跳过：工作区完全干净，且本周没有代码或文档改动。

## 3. 看 Health 面板

作用：确认本机运行状态、恢复状态、配置体检和维护预览没有明显异常。

执行：

```powershell
.\scripts\dev-web.ps1 -CheckOnly
```

然后打开 Web Health 面板，重点看：
- process health：uptime、goroutine、Heap 趋势和 recent error count。
- recovery summary：是否有未处理的中断运行或可恢复 Goal。
- local environment：Go、Node、npm、git、gh 和 provider 环境变量是否只是显示变量名和配置状态。
- maintenance preview：是否有大量旧事件、低重要度记忆或数据库压缩建议。

何时跳过：当前没有启动 Web，且只做纯文档整理；但如果连续一周没有看过 Health，建议不要跳过。

## 4. 可选快速进程观察

作用：用 10 分钟样本确认常驻进程没有明显 goroutine 或内存异常增长。

执行：

```powershell
.\scripts\watch-process-health.ps1 -DurationMinutes 10 -IntervalSeconds 60
```

检查：
- 有效样本数量是否符合预期。
- goroutine delta 是否持续增长。
- Heap delta 是否异常放大。
- recent error count 是否增加。

何时跳过：没有长时间运行 Web，或本周没有改动后端、Health、runtime、SSE、automation、agent loop 相关代码。

## 5. 看维护预览但不默认执行

作用：确认是否需要清理旧低价值事件、低重要度记忆或压缩 SQLite，同时避免误删可复盘数据。

执行：
- 先阅读 `docs/PERSONAL_MAINTENANCE_POLICY.md`。
- 在 Health 面板查看本地维护区。
- 先看 preview，再决定是否执行。
- 不要在没有预览的情况下执行清理或压缩。

检查：
- 默认保留天数是否仍是 30 天，或是否有明确理由调整。
- 清理对象是否只是旧低价值事件或低重要度记忆。
- 会话正文、用户明确保留的记忆和当前任务记录不会被清理。
- 审计导出只保留计数、事件类型和大小摘要，不暴露本地数据库路径。

何时跳过：数据库很小、没有旧事件积累、或本周需要保留完整历史做排障。

## 6. 预览本地临时产物

作用：发现长期打磨过程中遗留的 ignored QA 截图、临时进程健康样本和前端 QA 日志，避免仓库根目录越来越嘈杂。

周检脚本会自动执行这个预览；当需要单独排查或清理时，再手动运行下面的命令。

执行：

```powershell
.\scripts\clean-local-artifacts.ps1
```

检查：
- 输出只包含 `tmp_*` 目录、`tmp_process_health_*.json` 或 `frontend/.tmp-vite-changes-qa.log`。
- 不包含 `.alaric/`、配置文件、依赖目录、构建二进制或数据库数据。
- 如果需要清理，再显式运行 `.\scripts\clean-local-artifacts.ps1 -Apply`。

何时跳过：本周没有跑视觉 QA、进程健康观察或前端临时 smoke。

## 7. 复核下一阶段计划

作用：确认个人优化主线没有偏离“本地稳定、少重复、可恢复、低打扰”。

执行：

```powershell
Get-Content -Encoding utf8 docs/PERSONAL_USE_OPTIMIZATION_PLAN.md -Tail 40
Get-Content -Encoding utf8 docs/PERSONAL_USE_OPTIMIZATION_ROUND4_PLAN.md -Head 80
```

检查：
- 当前下一步是否仍是最小可验证切片。
- 是否有已经完成但文档未标记的任务。
- 是否有不再适合个人使用目标的计划需要降级。

何时跳过：刚完成方案更新并已提交。

## 8. 记录周检结果

作用：让下次接手时知道哪些检查已经做过，哪些是主动跳过。

建议记录到 `DEV_PROGRESS.md` 的最新条目中：

```markdown
#### Weekly check
- 进度复核：PASS/跳过，原因：...
- 本地门禁：PASS/FAIL/跳过，命令：...
- Health：正常/需关注/跳过，摘要：...
- 维护预览：无需执行/建议执行/跳过，摘要：...
- 下一步：...
```

记录边界：
- 只写命令、状态、计数和脱敏摘要。
- 不写真实 API key、token、cookie、Bearer value、密码或 private value。
- 不写完整私密路径；必要时只写文件名或相对路径。

## 最小周检

时间不够时，只做这三项：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1 -Quick
```

最小周检的作用：确认当前方向、基础门禁、工作区状态、快速构建和健康脚本入口，不展开前端性能详细 smoke。
