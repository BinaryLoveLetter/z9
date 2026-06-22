# Alaric 文档索引

这个索引用于日常自用维护，只保留当前最常用入口。历史方案、阶段设计和长日志仍保留在仓库里，但不再放进主索引逐项展开。

## 日常入口

- [个人自用维护手册](PERSONAL_SELF_USE_MAINTENANCE.md)：快速自检、备份点、回滚、密钥边界和三档检查模式。
- [个人工作约定](PERSONAL_WORKING_RULES.md)：本项目的语言、安全、修改、验证和提交规则。
- [项目上下文摘要](PROJECT_CONTEXT_SUMMARY.md)：Web 执行型任务会读取的简短项目上下文。
- [Agent 可维护性优化目标](AGENT_MAINTAINABILITY_TARGETS.md)：Agent 规则入口、repo map、变更留痕和回归检查的阶段目标。
- [Agent 上下文工作流](AGENT_CONTEXT_WORKFLOW.md)：生成和使用本地上下文包的规则。
- [MCP 与网络安全策略](MCP_SECURITY_POLICY.md)：MCP server、网络访问和外部写操作的自用安全边界。
- [LSP 上下文策略](LSP_CONTEXT_POLICY.md)：Agent 使用 LSP 诊断和符号信息的流程。
- [GitHub 同类开源项目差距对标](OPEN_SOURCE_PEER_GAPS.md)：对比个人/小团队 AI coding agent 项目，沉淀 Alaric 后续可执行差距。
- [前端视觉与排版调整方案](FRONTEND_REDESIGN_DIRECTION.md)：针对当前工作台信息密度、视觉层级、空状态、移动端和上下文面板的分阶段调整方案。
- [开发进度](../DEV_PROGRESS.md)：当前完成事项、验证记录、剩余建议和最近提交说明。

## 本地验证

- [本机 Doctor 脚本](../scripts/personal-doctor.ps1)：检查本机命令、Git 状态、敏感文件忽略规则、Agent 本地生成物忽略规则、根目录 `alaric` / `*.exe` / `*.test` 构建产物忽略规则、临时产物预览、依赖和常用端口。
- [提交前本地门禁](../scripts/pre-commit-local.ps1)：做空白检查、敏感扫描，并按 diff 类型生成或执行最小验证计划；提交前优先运行 `-PlanOnly`，需要复核计划映射时可配合 `-ChangedFiles` 模拟文件列表。
- [本地 Web 启动预检](../scripts/dev-web.ps1)：检查默认地址端口、按需构建 `alaric.exe`，并用 `-CheckOnly` 做不常驻启动的本机可用性验证。
- [个人快速自检](../scripts/personal-quick-check.ps1)：组合运行 Doctor、Agent 回归、workspace 安全检查、Go 快速测试、Windows binary 构建和 Web startup precheck；小改后优先用 `-FastOnly`，提交前使用默认模式或按需 `-Full`。
- [Go race 环境检查](../scripts/check-go-race-env.ps1)：检查 Windows 本机 `go test -race` 所需的 `CGO_ENABLED=1` 和 C 编译器；环境缺失时清晰 skip，环境 ready 后可用 `-Run` 执行默认 race 包集合。
- [私人仓库推送前门禁](../scripts/personal-push-gate.ps1)：推送前组合运行 Doctor、敏感信息扫描、完整自检、进程健康脚本预检、本地临时产物预览（调用 `scripts/clean-local-artifacts.ps1`）和前端性能 smoke。
- [每周维护脚本](../scripts/personal-weekly-maintenance.ps1)：组合运行 Doctor、secret scan、完整自检、健康脚本预检、本地临时产物预览（调用 `scripts/clean-local-artifacts.ps1`）和前端性能详细 smoke。
- [个人测试分层](PERSONAL_TESTING_TIERS.md)：按变更影响选择日常门禁、模拟影响计划、聚焦 smoke、阶段性门禁和完整门禁。
- [Agent 回归检查](../scripts/agent-regression-check.ps1)：验证 `AGENTS.md`、README 本地维护入口、文档索引、敏感文件忽略、repo map、Agent 上下文包和 `pre-commit-local.ps1` 等本地门禁联动边界。
- [仓库摘要生成](../scripts/update-repo-map.ps1)：生成本地 `.alaric/repo-map.md`，用于快速建立项目上下文，不提交。
- [Agent 上下文包生成](../scripts/update-agent-context-pack.ps1)：组合规则、项目摘要、近期进度和 repo map，生成本地 `.alaric/context/agent-context.md`。
- [Agent 行为 fixture](../scripts/agent-behavior-fixtures.ps1)：验证禁止密钥提交、默认不 push、私有目录忽略、MCP/LSP 策略和上下文包边界。
- [AI 变更记录](../scripts/record-ai-change.ps1)：把目标、验证命令、分支和改动文件写入本地 `.alaric/changes/`，不提交。
- [本地临时产物清理](../scripts/clean-local-artifacts.ps1)：预览或清理 ignored 的临时 QA 目录、进程健康样本、coverage 报告、前端 QA 日志、根目录 `alaric` / `*.exe` / `*.test` 构建产物，以及本地 debug/log 调试产物。
- [当前 release preflight](RELEASE_PREFLIGHT_CURRENT.md)：需要完整守门时使用，包含 Web smoke、local runner smoke 和敏感信息扫描。
- [个人周检清单](PERSONAL_WEEKLY_CHECKLIST.md)：定期检查 Health、维护预览、门禁和下一步计划。
- [个人维护策略](PERSONAL_MAINTENANCE_POLICY.md)：Health 维护入口的数据清理边界、保留规则和确认流程。
- [性能基线](PERFORMANCE_BASELINE_CURRENT.md)：性能复测命令、当前基线、`.alaric/perf/latest.json` 本地结构化输出和建议阈值。

## 用户与接口

- [用户指南](USER_GUIDE.md)：面向使用流程的简要说明。
- [用户测试指南](USER_TEST_GUIDE.md)：完整用户工作流和测试指南，需要做完整验收时再看。
- [API 说明](API.md)：HTTP/API 相关说明。
- [配置示例](../.z9.example.toml)：本地配置模板，不要写入真实密钥。

## 历史资料

历史设计稿、P3 多轮执行记录、旧 roadmap、竞品分析、长期方案和大体量开发日志仍在 `docs/` 目录中。日常不要从主索引逐项翻找，按需搜索：

```powershell
rg "关键词" docs
rg --files docs | rg "P3_|plan|roadmap|baseline|comparison"
```

历史进度归档：

- [2026-06 进度归档](archive/progress-2026-06.md)
- [2026-05 进度归档](archive/progress-2026-05.md)
- [完整开发日志](development-log.md)
