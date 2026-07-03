# 本地工作流入口

`scripts/run-local-workflow.ps1` 是给本机 Agent 使用的轻量 workflow runner。它只编排仓库里已有脚本，不引入云端沙箱，不执行推送、发布或外部账号写操作。

## 使用方式

列出可用工作流：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -List
```

输出结构化 catalog，便于 Agent 或脚本发现可触发 workflow、`PlanOnly` 命令和步骤命令：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -List -Json
```

查看某个工作流会执行什么，不实际运行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name change-gate -PlanOnly
```

用模拟文件列表查看变更门禁计划：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name change-gate -PlanOnly -ChangedFiles internal/worktree/worktree.go
```

多个文件可以继续空格追加，脚本会把未绑定的尾随参数归并到 `ChangedFiles`：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name change-gate -PlanOnly -ChangedFiles scripts/run-local-workflow.ps1 docs/LOCAL_WORKFLOWS.md
```

执行轻量醒来摘要：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name wake-summary
```

导出当前 dirty worktree 的本地审查计划：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review
```

导出当前最近会话和 worktree 的只读 snapshot，供后续 revert plan 使用：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name session-snapshot
```

基于 ignored snapshot、worktree summary、worktree review plan 和 review decision summary 导出只读恢复计划预览：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name session-revert-plan
```

导出 ACP provider 只读 capabilities 草案，不实现 handshake：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name acp-readonly-capabilities
```

列出审查计划中的 group，并记录某个 group 的本地决策：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -ListGroups
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\record-worktree-review-decision.ps1 -GroupId group-01-internal-tools -Decision needs_review -ValidationStatus not_run
```

单独检查本地配置健康：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-config.ps1
```

单独检查本地升级健康：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-upgrade.ps1
```

检查 Go race 环境；环境 ready 时执行默认 race 包集合，环境缺失时写入结构化 skip 报告：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name race-check
```

单独探测当前 Provider 的 `/chat/completions` 连通性，并写入 ignored 的本地报告：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name provider-connection
```

单独探测当前 Provider 的 `/models` 模型列表，并写入 ignored 的本地报告：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name provider-models
```

`-List -Json` 是只读 catalog，不执行步骤也不写报告。每次执行或计划都会默认写入结构化报告：

```text
.alaric/workflows/latest.json
.alaric/workflows/latest-subject.json
```

`latest.json` 表示最近一次 workflow 执行或计划；`latest-subject.json` 表示最近一个实际推进 workflow，跳过 `PlanOnly`、`agent-context`、`change-gate`、`quick-check`、`maintenance-health`、`wake-summary`、`worktree-review`、`session-snapshot`、`session-revert-plan` 和 `acp-readonly-capabilities`，避免醒来汇总、安全预览、常规验证、只读快照刷新、只读恢复计划预览或只读能力草案刷新覆盖上一轮工作线索。若旧 subject 文件已经是这些维护类 workflow，`wake-summary` 会在读取时按 `ignored` 处理，不在醒来总览里展示为有效 subject。报告包含 workflow 名称、是否 `PlanOnly`、`ChangedFiles`、每个步骤的命令、状态、退出码、耗时、失败分类和脱敏错误摘要；这些可复制命令文本会 quote 参数，不影响脚本实际执行时使用的参数数组。`worktree-review` 和 `wake-summary` 都会写入 `.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-plan.md`，大目录超过阈值时会按二级路径拆成更小的 review group，并为每个 group 保留 review/diff/validation 命令、文件样本、内容敏感的 `group_fingerprint` 和 accept/discard/manual merge 提示；fingerprint 使用 Git raw metadata 与工作区文件字节 hash，不保存 diff 正文或文件内容，也不依赖 PowerShell 版本对 diff 正文的解码；review/diff 辅助命令会继续使用 `--` 并对 scope 做 shell quoting；不会生成破坏性 discard 命令。`session-snapshot` 会通过本机 loopback `GET /api/session/snapshot` 导出 `.alaric/snapshots/latest.json`，并合并 `.alaric/worktree/latest.json` 的 worktree fingerprint；本地 Web 未启动时写入 `skipped/server_unavailable`，但仍保留当前 worktree 指纹；报告只保存 session 元数据、latest event key、permission audit 摘要、Goal 摘要和 worktree 计数，不保存 event data、audit input、diff、文件内容或完整输出，也不执行 revert。`session-revert-plan` 会先刷新 snapshot 和 worktree review plan，再把 `.alaric/snapshots/revert-plan.json` 与 `.alaric/snapshots/revert-plan.md` 写为 ignored 只读计划；它只判断 fingerprint 是否匹配、敏感路径/未跟踪文件是否阻断、哪些 group 待复核和建议验证命令，不生成破坏性命令、不执行恢复、不保存 diff 或文件内容。`acp-readonly-capabilities` 会从本机 loopback `/api/acp/capabilities` 生成 `.alaric/acp/capabilities-draft.json`，旧 Web 构建没有该 endpoint 时退回 `/api/status` 和 `/api/session/snapshot`；两条路径都只声明 draft，不实现 handshake，不声明未实现的 ACP baseline method、terminal、fs write、session delete 或 destructive restore；报告不保存完整 status、完整 snapshot、diff、文件内容、audit input 或完整输出。`record-worktree-review-decision.ps1` 会把最新 group 决策写入 `.alaric/worktree/review-decisions/latest.json`、追加到 `history.jsonl`，并同步写 `.alaric/worktree/review-decisions/latest-summary.json` 供 wake 热路径读取最近记录和每个 group 的最新记录；完整 `history.jsonl` 仍保留长期审计。决策记录只保存决策、验证状态、备注和 group fingerprint，不执行采纳、丢弃或合并；当全局 worktree fingerprint 已变化但该 group 内容 fingerprint 未变化时，仍允许记录该 group 的本地决策，避免小改动触发全量重审；若该 group 的 Git raw metadata 或工作区文件 hash 已变化，则拒绝复用旧 plan。`wake-summary` 还会通过 `scripts/export-agent-review-summary.ps1` 从本机 loopback `/api/status` 导出 `.alaric/agent-reviews/latest.json`；本地 Web 未启动时写入 `skipped/server_unavailable`，不把缺少常驻服务当成失败；服务可用时只保留 `agent_reviews` 计数、少量脱敏 item、worktree 路径和文件样本，不保存完整 status、diff、stdout/stderr 或文件内容。wake overview 会额外保留最近 AI 变更列表、worktree 变更分布、审查分组、review plan 路径、最新 review decision、当前 fingerprint 或 group fingerprint 下的 review decision 覆盖率、下一组 pending group、subagent review 队列计数和 pending item、建议验证命令、步骤数、失败步骤、最慢步骤、Doctor 关键维护项、Doctor health report 的复用窗口、source 和 age、最慢 Doctor 检查摘要、最近 Agent 回归状态和最慢 Agent 回归检查摘要，醒来后可以直接判断最近几轮做了什么、配置/升级/race/cleanup 是否健康、慢在哪里、失败在哪一步、当前 dirty worktree 集中在哪些区域、审查计划在哪、哪些 group 已有当前指纹下的决策、是否有子 agent worktree 待处理以及下一组该审什么；若最新 review decision 或 agent review 队列仍需处理，`recommended_actions` 会给出下一条本地命令。报告不保存完整 stdout/stderr，不保存真实密钥值。`ReportPath` 位于仓库内时必须被 Git ignore，否则脚本会拒绝写入。

当 worktree review decision coverage 已全部通过时，`recommended_actions` 会直接给出读取 `.alaric/worktree/review-plan.md` 的命令，少绕一层状态摘要。

`summarize-worktree-changes.ps1` 还会同步写 `.alaric/worktree/latest-summary.json`。这个 compact sidecar 只保存状态、数量、status/worktree 指纹、分组数量、area/status 计数和阶段耗时，不保存文件列表、diff 或文件内容；`run-local-workflow.ps1` 的 `wake-summary` 热路径会优先用它判断 worktree summary cache-hit，完整 `.alaric/worktree/latest.json` 仍用于导出 review plan。完整 summary 和 compact sidecar 都会保留 `duration_ms` 与 `phase_timings`，用于定位 input boundary、status 读取、state fingerprint、cache 读取、content fingerprint 和 review grouping 慢项。

`wake-summary` 执行 Doctor 时会间接刷新本地配置健康报告；若 config、upgrade、race 报告在 900 秒内已经刷新过，Doctor 会复用这些 ignored JSON 报告来加快醒来总览，直接运行 `personal-doctor.ps1` 仍默认强制刷新：

```text
.alaric/config/latest.json
```

该报告只记录 `.z9.example.toml`、私有配置忽略状态、provider 环境变量名称是否存在和敏感策略，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实密钥值。

Doctor 也会间接刷新本地升级健康报告：

```text
.alaric/upgrade/latest.json
```

该报告只记录 `go.mod`、本机 Go/Node/npm 版本、前端 engines、`package-lock` 与 `package.json` 的根依赖对齐状态和敏感策略，不执行升级、不修改依赖。

`wake-summary` 执行完成并写入本次 workflow report 后，还会刷新醒来总览：

```text
.alaric/wake/latest.json
```

这份总览合并最近 AI 变更、worktree review plan、最新 worktree review decision、当前 review plan 的 decision 覆盖率、subagent review 队列、Doctor 健康快照、最近 workflow 状态和最近实际推进 workflow 状态，只保留状态、计数、失败分类、最近 AI 变更列表、Doctor 关键维护项、Doctor health report 复用状态、步骤数、失败步骤、最慢步骤、最慢 Doctor 检查、少量脱敏摘要和 `recommended_actions` 本地恢复动作，不保存完整输出或 diff 内容。review decision coverage 会优先按 group fingerprint 复用未变化分组的历史 pass decision，历史记录没有 group fingerprint 时才退回全局 worktree fingerprint；review decision 会优先生成 review、validate、coverage 或 confirm 类本地动作；当最近 decision 已验证通过但仍是 `needs_review` / `defer` 时，会提示 review 已验证 group，而不是误提示还要补验证；当当前 worktree fingerprint 或 group fingerprint 下仍有 group 没有 pass decision 时，会提示下一组 pending group 的 diff 命令；当 dirty worktree 的 review decision coverage 已全量 pass 时，Doctor 仍保留 review 状态，但 `recommended_actions` 会指向已覆盖的 review plan/醒来总览，而不是泛化的 `git status`；当 subagent review 队列有 pending item 时，会提示 `review-agent-worktrees`；随后再补充 Doctor、workflow 和 regression 的恢复动作。

当 dirty worktree 的 review decision coverage 已全量 pass 时，Doctor 仍保留 review 状态，但 `recommended_actions` 会直接给出读取 `.alaric/worktree/review-plan.md` 的命令，而不是泛化的 `git status` 或只回到状态摘要。

直接查看最新醒来总览：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\show-wake-state.ps1
```

## 内置工作流

- `agent-context`：刷新 repo map、context pack，并运行 Agent 回归。
- `change-gate`：运行 `test-impact-plan.ps1` 和 `pre-commit-local.ps1 -PlanOnly`，支持 `-ChangedFiles` 模拟；Snapshot / Revert 展示入口、`RightContext` 入口、snapshot i18n 文案和 `test-impact-plan.ps1` 自身变更都会被归入 agent-boundary，计划中必须包含 Agent 回归。
- `quick-check`：运行本机 Doctor 和 `personal-quick-check.ps1 -FastOnly`。
- `security-boundary`：先运行权限引擎、工具、MCP、status audit、status shell permission audit 和 audit export permission audit 的聚焦 Go 测试，再复核 Agent 边界回归、提交前敏感扫描计划和 Doctor；Agent 回归会写入 ignored 的 `.alaric/regression/latest.json`，保留总耗时、check 耗时和最慢 check 摘要。
- `maintenance-health`：只读检查本地配置、升级/迁移、Go race 环境，并预览可清理的 ignored 本地产物；不会删除文件。清理脚本即使用 `-Apply` 也只允许仓库内、Git ignored、非 symlink/junction 的固定本地产物候选。
- `race-check`：运行 `check-go-race-env.ps1 -Run -OutputPath .alaric/race/latest.json`；环境缺失时以结构化 `skipped` 报告说明 cgo/gcc 缺口并正常结束，环境 ready 时执行默认 `go test -race` 包集合，并在 race 报告的 `race_run` 中记录本次是否执行、exit code、耗时和包列表；非 `-Run` 环境检查会明确写 `race_run.status=not_run`，但会从同一 ignored 报告中保留最近一次真实执行的 `last_race_run`，Doctor 和 wake 展示也会透传该摘要，避免普通环境刷新抹掉 race 实跑证据；workflow report 和 race report 都不保存完整测试输出。
- `performance-baseline`：运行 `perf-baseline.ps1 -BenchTime 1x -Count 1`，刷新 `.alaric/perf/latest.json`；手动提高 `-Count` 时，脚本会按 `package+benchmark` 聚合样本并用 median `ns/op` 做 comparison，避免单次 Windows Git I/O 或缓存项抖动直接制造误报。
- `provider-connection`：运行 `check-provider-connection.ps1 -Json -OutputPath .alaric/provider/latest.json`，探测当前 Provider 的 OpenAI-compatible `/chat/completions`；缺凭据时清晰 block，报告不保存真实 API Key、完整 prompt 或 Provider 原始完整响应。
- `provider-models`：运行 `check-provider-models.ps1 -Json -OutputPath .alaric/provider/models.json`，探测当前 Provider 的 OpenAI-compatible `/models`；缺凭据时清晰 block，服务不支持 `/models` 时 review；报告不保存真实 API Key 或 Provider 原始完整响应。
- `worktree-review`：刷新 `.alaric/worktree/latest.json` 和 compact `.alaric/worktree/latest-summary.json`，再导出 `.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-plan.md`，把 dirty worktree 拆成可审查分组；大目录超过阈值时按二级路径继续拆分，给出 review、diff、validation、accept/discard/manual merge 路径提示，且 review/diff 辅助命令会 quote scope；只写 ignored 本地产物，不执行采纳、丢弃、合并或推送。
- `session-snapshot`：运行 `export-session-snapshot.ps1 -OutputPath .alaric/snapshots/latest.json -WorktreeSummaryPath .alaric/worktree/latest.json`，导出最近或指定 session 的只读 snapshot，并合并 worktree fingerprint；Web 未启动时结构化 skip；不保存 event data、audit input、diff、文件内容或完整输出，不执行 revert。
- `session-revert-plan`：依次运行只读 snapshot、worktree review plan 和 `export-session-revert-plan.ps1`，输出 `.alaric/snapshots/revert-plan.json` 与 `.alaric/snapshots/revert-plan.md`；当前只做计划预览，遇到 stale fingerprint、敏感路径或未跟踪文件删除风险会阻断，不生成恢复命令，不执行文件恢复。
- `acp-readonly-capabilities`：运行 `export-acp-readonly-capabilities.ps1 -OutputPath .alaric/acp/capabilities-draft.json`，导出 ACP provider 只读 capability draft；Web 可用时优先读 `/api/acp/capabilities`，旧 Web 构建退回 `/api/status` 和 `/api/session/snapshot`，Web 未启动时结构化 skip；不声明 ACP-compliant Agent、不声明 baseline `session/prompt`、terminal、fs write、session delete 或 destructive restore；不保存完整 status、完整 snapshot、diff、文件内容、audit input 或完整输出。
- `wake-summary`：聚合 `.alaric/changes/**/*.json`，刷新 `.alaric/changes/latest.json` 和 compact `.alaric/changes/latest-summary.json`；AI change summary 会保留 `duration_ms` 和 `phase_timings`，用于定位文件枚举、cache 读取、record 处理和聚合阶段慢项；`latest.json` / `latest-summary.json` / 当前输出 summary 文件会被排除，`probe` / `probe-*` 验证文件和子目录记录只计入排除计数，不进入 latest/recent timeline；同时刷新 `.alaric/worktree/latest.json` 和 compact `.alaric/worktree/latest-summary.json`，worktree summary 也会保留 `duration_ms` 和 `phase_timings`，用于定位 input boundary、status 读取、state fingerprint、cache 读取、content fingerprint 和 review grouping 慢项；完整 summary 记录当前 dirty worktree 的 area/status 计数、审查分组、大目录二级拆分结果、建议验证命令和少量文件样本，compact sidecar 供 workflow 热路径复用；随后导出 `.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-plan.md`；再从 loopback `/api/status` 导出 `.alaric/agent-reviews/latest.json`，本地 Web 不可用时结构化 skip；再运行 Doctor JSON 报告，刷新 `.alaric/doctor/latest.json` 与 `.alaric/doctor/latest-summary.json`，Doctor 会刷新或复用 900 秒内的 `.alaric/config/latest.json`、`.alaric/upgrade/latest.json` 和 `.alaric/race/latest.json`，并在报告中结构化保留 source、age 和复用窗口；workflow runner 只有在 Doctor state fingerprint、summary sidecar 和请求的 health report 复用窗口都一致时才复用 Doctor cache，避免把 no-reuse Doctor 报告误当成 wake-summary 的 900 秒复用报告；最后优先读取最近 compact summary，包括 `.alaric/changes/latest-summary.json`、`.alaric/regression/latest-summary.json` 和 `.alaric/worktree/review-decisions/latest-summary.json`，并生成 `.alaric/wake/latest.json`，用于醒来后从单一入口查看最近 AI 变更列表、worktree 分布、review plan 路径、最新 review decision、当前 fingerprint 的 decision 覆盖率、下一组 pending group、subagent review 队列、本机健康、Doctor 关键维护项、Doctor health report 复用状态、最近 Agent 回归、最近 workflow、最近实际推进 workflow、失败步骤、最慢步骤、最慢 Doctor 检查、最慢 Agent 回归检查和推荐恢复动作。

## 边界

- workflow runner 不保存真实密钥，不读取 `.env` 或本地私有配置。
- `-List -Json` 只输出 workflow 名称、描述、步骤数、可复制命令和敏感策略，不读取私有配置，不保存报告。
- 结构化输出仍写入 `.alaric/`，包括 `.alaric/workflows/latest.json`、`.alaric/workflows/latest-subject.json`、`.alaric/changes/latest.json`、`.alaric/changes/latest-summary.json`、`.alaric/worktree/latest.json`、`.alaric/worktree/latest-summary.json`、`.alaric/worktree/review-plan.json`、`.alaric/worktree/review-plan.md`、`.alaric/worktree/review-decisions/latest.json`、`.alaric/worktree/review-decisions/latest-summary.json`、`.alaric/worktree/review-decisions/history.jsonl`、`.alaric/agent-reviews/latest.json`、`.alaric/snapshots/latest.json`、`.alaric/snapshots/revert-plan.json`、`.alaric/snapshots/revert-plan.md`、`.alaric/acp/capabilities-draft.json`、`.alaric/doctor/latest.json`、`.alaric/doctor/latest-summary.json`、`.alaric/config/latest.json`、`.alaric/upgrade/latest.json`、`.alaric/race/latest.json`、`.alaric/regression/latest.json`、`.alaric/regression/latest-summary.json` 和 `.alaric/wake/latest.json`；该目录必须保持 Git ignored，仓库内未被 Git ignore 的 `ReportPath` 必须被拒绝。
- 提交、推送、发布和外部账号写操作不放进默认 workflow；需要时必须由用户单独确认。
- 新增 workflow 时优先复用现有脚本，并同步更新 `agent-regression-check.ps1` 的 marker。
