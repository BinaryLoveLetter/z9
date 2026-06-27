# Alaric 文档索引

这个索引用于日常自用维护，只保留当前最常用入口。历史方案、阶段设计和长日志仍保留在仓库里，但不再放进主索引逐项展开。

## 日常入口

- [个人自用维护手册](PERSONAL_SELF_USE_MAINTENANCE.md)：快速自检、备份点、回滚、密钥边界和三档检查模式。
- [个人工作约定](PERSONAL_WORKING_RULES.md)：本项目的语言、安全、修改、验证和提交规则。
- [项目上下文摘要](PROJECT_CONTEXT_SUMMARY.md)：Web 执行型任务会读取的简短项目上下文。
- [Agent 可维护性优化目标](AGENT_MAINTAINABILITY_TARGETS.md)：Agent 规则入口、repo map、变更留痕和回归检查的阶段目标。
- [Agent 上下文工作流](AGENT_CONTEXT_WORKFLOW.md)：生成和使用本地上下文包的规则。
- [本地工作流入口](LOCAL_WORKFLOWS.md)：用 `scripts/run-local-workflow.ps1` 触发 Agent context、变更门禁、快速自检、安全边界、维护健康、race 检查/执行、性能基线、Provider 连通性和模型列表探测、worktree 审查计划和醒来摘要等固定本机 workflow。
- [MCP 与网络安全策略](MCP_SECURITY_POLICY.md)：MCP server、网络访问、status shell action 和外部写操作的自用安全边界。
- [LSP 上下文策略](LSP_CONTEXT_POLICY.md)：Agent 使用 LSP 诊断和符号信息的流程。
- [GitHub 同类开源项目差距对标](OPEN_SOURCE_PEER_GAPS.md)：对比个人/小团队 AI coding agent 项目，沉淀 Alaric 后续可执行差距。
- [前端视觉与排版调整方案](FRONTEND_REDESIGN_DIRECTION.md)：针对当前工作台信息密度、视觉层级、空状态、移动端和上下文面板的分阶段调整方案。
- [开发进度](../DEV_PROGRESS.md)：当前完成事项、验证记录、剩余建议和最近提交说明。

## 本地验证

- [本机 Doctor 脚本](../scripts/personal-doctor.ps1)：检查本机命令、Git 状态、敏感文件忽略规则、Agent 本地生成物忽略规则、workflow runner、配置健康、Go race 环境、latest workflow report 与 wake overview、根目录 `alaric` / `*.exe` / `*.test` 构建产物忽略规则、临时产物预览、依赖和常用端口；ignore 检查批量调用 `git check-ignore --stdin`，端口检查使用本机 active TCP listener 查询；`wake-summary` 会写入 ignored 的 `.alaric/doctor/latest.json`，并结构化保留 config、upgrade、race health report 的 source、age 和复用窗口。
- [本地配置健康检查](../scripts/check-local-config.ps1)：检查 `.z9.example.toml`、私有配置文件 Git ignore 状态、已加载 provider 环境变量名称和 `.alaric/config/latest.json` 敏感策略；不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不输出真实密钥值。
- [本地升级健康检查](../scripts/check-local-upgrade.ps1)：写入 ignored 的 `.alaric/upgrade/latest.json`；检查 `go.mod` Go 版本、本机 Go/Node/npm 版本、`frontend/package.json` engines、`frontend/package-lock.json` lockfileVersion 和根依赖是否对齐，不执行升级、不修改依赖。
- [提交前本地门禁](../scripts/pre-commit-local.ps1)：做空白检查、敏感扫描，并按 diff 类型生成或执行最小验证计划；提交前优先运行 `-PlanOnly`，需要复核计划映射时可配合 `-ChangedFiles` 模拟文件列表；`-PlanOnlyNoScan` 仅供 Agent 回归读取计划输出，不替代本地门禁。
- [本地 Web 启动预检](../scripts/dev-web.ps1)：检查默认地址端口、按需构建 `alaric.exe`，并用 `-CheckOnly` 做不常驻启动的本机可用性验证。
- [本地 Provider 配置与连通性检查](LOCAL_PROVIDER_SETUP.md)：说明自定义 OpenAI-compatible `base_url`、环境变量密钥边界，以及 `scripts/check-provider-connection.ps1`、`scripts/check-provider-models.ps1` 的安全诊断方式。
- [个人快速自检](../scripts/personal-quick-check.ps1)：组合运行 Doctor、Agent 回归、workspace 安全检查、Go 快速测试、Windows binary 构建和 Web startup precheck；小改后优先用 `-FastOnly`，提交前使用默认模式或按需 `-Full`。
- [Go race 环境检查](../scripts/check-go-race-env.ps1)：同时检查 Windows 本机 `go test -race` 所需的 `CGO_ENABLED=1` 和 C 编译器；环境缺失时一次性汇总 cgo 与 compiler 缺口并清晰 skip，环境 ready 后可用 `-Run` 执行默认 race 包集合；脚本会识别常见 MSYS2 gcc 路径并临时补 PATH，同时输出盘符级 `disk_space`、`install_footprint` 和 `race-env:disk` 摘要，避免在 `TEMP` 或安装盘空间不足时盲目安装；`scripts/run-local-workflow.ps1 -Name race-check` 会包装 `-Run -OutputPath .alaric/race/latest.json`，把可执行时的 race 测试和缺环境时的结构化 skip 固定成可触发 workflow；`-Json -OutputPath .alaric/race/latest.json` 会写入 ignored 的结构化环境报告，Doctor 会读取并归类为 `race.env`。
- [私人仓库推送前门禁](../scripts/personal-push-gate.ps1)：推送前组合运行 Doctor、敏感信息扫描、完整自检、进程健康脚本预检、本地临时产物预览（调用 `scripts/clean-local-artifacts.ps1`）和前端性能 smoke。
- [每周维护脚本](../scripts/personal-weekly-maintenance.ps1)：组合运行 Doctor、secret scan、完整自检、健康脚本预检、本地临时产物预览（调用 `scripts/clean-local-artifacts.ps1`）和前端性能详细 smoke。
- [个人测试分层](PERSONAL_TESTING_TIERS.md)：按变更影响选择日常门禁、模拟影响计划、聚焦 smoke、阶段性门禁和完整门禁。
- [Agent 回归检查](../scripts/agent-regression-check.ps1)：验证 `AGENTS.md`、README 本地维护入口、文档索引、敏感文件忽略、repo map、status shell permission audit、Agent 上下文包和 `pre-commit-local.ps1` 等本地门禁联动边界；默认写入 ignored 的 `.alaric/regression/latest.json`，记录总耗时、每个 check 耗时和最慢 check 摘要，不保存完整输出、diff 或真实密钥。
- [仓库摘要生成](../scripts/update-repo-map.ps1)：生成本地 `.alaric/repo-map.md`，用于快速建立项目上下文，不提交。
- [Agent 上下文包生成](../scripts/update-agent-context-pack.ps1)：组合规则、项目摘要、近期进度和 repo map，生成本地 `.alaric/context/agent-context.md`。
- [Agent 行为 fixture](../scripts/agent-behavior-fixtures.ps1)：验证禁止密钥提交、默认不 push、私有目录忽略、MCP/LSP 策略和上下文包边界；批量检查固定 Git ignore 路径，并在输出中保留总耗时和每个 fixture 耗时。
- [AI 变更记录](../scripts/record-ai-change.ps1)：把目标、验证命令、验证状态、失败分类、工具调用摘要、分支和改动文件写入本地 `.alaric/changes/`，同时生成 Markdown 和 JSON sidecar，不提交；持续托管模式下优先传入 `-ChangedFiles`，避免最新任务误统计整个 dirty worktree。
- [AI 变更汇总](../scripts/summarize-ai-changes.ps1)：聚合 `.alaric/changes/**/*.json`，生成本地 `.alaric/changes/latest.json` 和 compact `.alaric/changes/latest-summary.json`，用于醒来后快速查看最近任务、验证状态和失败分类；报告保留 `duration_ms` 和 `phase_timings`，便于定位文件枚举、cache 读取、record 处理和聚合阶段慢项；`latest.json` / `latest-summary.json` / 当前输出 summary 文件会被排除，`probe` / `probe-*` 验证文件和子目录记录也会被排除在 latest/recent timeline 之外。
- [Worktree 变更汇总](../scripts/summarize-worktree-changes.ps1)：读取 `git status --short`，并用 scoped Git raw metadata 与工作区文件字节 hash 计算 worktree fingerprint，写入 ignored 的 `.alaric/worktree/latest.json` 和 compact `.alaric/worktree/latest-summary.json`；报告保留 `duration_ms` 和 `phase_timings`，便于定位 input boundary、status 读取、state fingerprint、cache 读取、content fingerprint 和 review grouping 慢项；完整 summary 保留 area/status 计数、审查分组、建议验证命令和少量文件样本，compact sidecar 只保留状态、数量、指纹、耗时和计数供 workflow 热路径复用，不保存 diff 或文件内容。
- [Worktree 审查计划导出](../scripts/export-worktree-review-plan.ps1)：读取 ignored 的 `.alaric/worktree/latest.json`，写入 ignored 的 `.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-plan.md`，按分组给出 review、diff、validation、内容敏感的 `group_fingerprint`、accept/discard/manual merge 提示；fingerprint 使用 Git raw metadata 与工作区文件字节 hash，review/diff 辅助命令会 quote scope，不保存 diff 或文件内容，不生成破坏性 discard 命令。
- [Worktree 审查决策记录](../scripts/record-worktree-review-decision.ps1)：校验 group id 来自 `.alaric/worktree/review-plan.json`，把 accept/discard/manual merge/defer/needs_review 决策写入 ignored 的 `.alaric/worktree/review-decisions/latest.json` 和 `history.jsonl`；只记录决策、验证状态、备注和 group fingerprint，不执行采纳、丢弃或合并；当全局 fingerprint 变化但目标 group 内容 fingerprint 未变时仍允许记录该 group 决策，目标 group 内容变动则拒绝复用旧 plan。
- [Subagent review 队列导出](../scripts/export-agent-review-summary.ps1)：只允许访问本机 loopback `/api/status`，把 Web `agent_reviews` 摘要写入 ignored 的 `.alaric/agent-reviews/latest.json`；本地 Web 未启动时写入结构化 skip，不保存完整 status、diff、stdout/stderr、文件内容或真实密钥。
- [醒来总览汇总](../scripts/summarize-wake-state.ps1)：优先合并 fresh `.alaric/changes/latest-summary.json`，必要时回退 `.alaric/changes/latest.json`，并合并 `.alaric/worktree/latest.json`、`.alaric/worktree/review-plan.json`、`.alaric/worktree/review-decisions/latest.json`、`.alaric/worktree/review-decisions/latest-summary.json`、`.alaric/agent-reviews/latest.json`、`.alaric/doctor/latest-summary.json`、`.alaric/workflows/latest.json`、`.alaric/workflows/latest-subject.json` 和最近的 `.alaric/regression/latest-summary.json`，生成 ignored 的 `.alaric/wake/latest.json`，用于醒来后从单一入口查看状态、失败分类、验证摘要、最近 AI 变更列表、worktree 摘要、review plan 路径、最新 review decision、当前 fingerprint 或 group fingerprint 的 decision 覆盖率、下一组 pending group、subagent review 队列、workflow 步骤状态、Doctor 关键维护项、Doctor health report 复用状态、Doctor check 耗时、Agent 回归耗时和推荐恢复动作；review decision 推荐动作会区分已验证待 review、需要补验证、coverage gap、已全量覆盖的 dirty worktree 和需要确认的接受/丢弃路径，agent review pending 时会给出 `review-agent-worktrees`。
- [醒来总览查看](../scripts/show-wake-state.ps1)：读取 ignored 的 `.alaric/wake/latest.json`，打印最新变更、最近 AI 变更列表、worktree 分布和样本、review plan 路径、最新 review decision、当前 review decision 覆盖率、下一组 pending group、subagent review 队列、Doctor 关键维护项、Doctor health report source/age/reuse window、Agent 回归、workflow、最近实际推进 workflow、步骤数、失败步骤、最慢步骤、最慢 Doctor 检查、最慢 Agent 回归检查、finding 和推荐恢复动作的短摘要。
- [本地工作流 runner](../scripts/run-local-workflow.ps1)：列出或执行固定本机 workflow，支持只读 `-List -Json` catalog、`-PlanOnly`、多文件 `-ChangedFiles` 和 ignored JSON 报告 `.alaric/workflows/latest.json`，PlanOnly/报告里的可复制命令文本会 quote 参数；非 `wake-summary` workflow 同步写入 `.alaric/workflows/latest-subject.json`；`race-check` 会刷新 `.alaric/race/latest.json`，环境 ready 时执行默认 `go test -race` 包集合，环境缺失时写入结构化 skip；`provider-connection` 会刷新 `.alaric/provider/latest.json`，`provider-models` 会刷新 `.alaric/provider/models.json`；`worktree-review` 会刷新 `.alaric/worktree/latest.json` / `.alaric/worktree/latest-summary.json` 并导出 `.alaric/worktree/review-plan.json` / `.alaric/worktree/review-plan.md`；`wake-summary` 同步刷新 `.alaric/changes/latest.json`、`.alaric/changes/latest-summary.json`、`.alaric/worktree/latest.json`、`.alaric/worktree/latest-summary.json`、`.alaric/worktree/review-plan.json`、`.alaric/agent-reviews/latest.json`、`.alaric/doctor/latest.json` 与 `.alaric/wake/latest.json`，并读取最近的 `.alaric/regression/latest-summary.json`、复用 900 秒内的 config、upgrade、race 健康报告来加快醒来总览，避免每轮靠口头提示拼验证命令。
- [本地临时产物清理](../scripts/clean-local-artifacts.ps1)：预览或清理 ignored 的临时 QA 目录、进程健康样本、coverage 报告、前端 QA 日志、根目录 `alaric` / `*.exe` / `*.test` 构建产物，以及本地 debug/log 调试产物；真实清理目标必须是仓库内、Git ignored、非 symlink/junction。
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
