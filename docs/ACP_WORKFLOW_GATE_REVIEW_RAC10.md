# ACP 本地 Workflow 与门禁审查记录（RAC-10）

日期：2026-07-03

## 结论

RAC-10 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 4 块完成审查。本地 workflow catalog 已包含 `worktree-review`、`session-snapshot`、`session-revert-plan` 和 `acp-readonly-capabilities`，这些 workflow 只写 ignored 的 `.alaric/` 本地报告，不执行恢复、不生成破坏性命令、不推送、不发布远程 endpoint。

本轮修复了两个门禁映射缺口：

- `SnapshotTab.tsx`、`RightContext.tsx` 和 snapshot 相关 i18n 文案变更现在会触发 `agent-regression-check.ps1`。这些文件承载只读 UI、恢复计划展示入口和“不执行”文案，不能只按普通前端 lint/test/build 处理。
- `test-impact-plan.ps1` 自身变更现在也会触发 `agent-regression-check.ps1`。影响范围脚本被改动时，必须让回归检查验证计划输出没有退化。

## 审查范围

- `scripts/run-local-workflow.ps1`
- `scripts/personal-doctor.ps1`
- `scripts/pre-commit-local.ps1`
- `scripts/test-impact-plan.ps1`
- `scripts/agent-regression-check.ps1`
- `docs/LOCAL_WORKFLOWS.md`

## 本轮修正

- `test-impact-plan.ps1` 的 agent-boundary 影响范围增加：
  - `frontend/src/components/inspector/SnapshotTab.tsx`
  - `frontend/src/components/inspector/SnapshotTab.test.ts`
  - `frontend/src/components/layout/RightContext.tsx`
  - `frontend/src/components/layout/RightContext.test.ts`
  - `frontend/src/i18n/en.json`
  - `frontend/src/i18n/zh.json`
  - `scripts/test-impact-plan.ps1`
- `pre-commit-local.ps1` 同步增加相同的 agent-boundary 影响范围。
- `agent-regression-check.ps1` 增加静态 marker，要求 impact plan 和 pre-commit plan 对上述路径输出 agent regression。
- `agent-regression-check.ps1` 增加真实输出探针，直接调用：
  - `scripts/test-impact-plan.ps1 -ChangedFiles frontend/src/components/inspector/SnapshotTab.tsx`
  - `scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles frontend/src/components/inspector/SnapshotTab.tsx`
  - `scripts/test-impact-plan.ps1 -ChangedFiles scripts/test-impact-plan.ps1`
  - `scripts/pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles scripts/test-impact-plan.ps1`

## Workflow 边界

- `run-local-workflow.ps1 -List -Json` 能列出 `change-gate`、`session-snapshot`、`session-revert-plan` 和 `acp-readonly-capabilities`。
- `change-gate -PlanOnly -ChangedFiles ...` 会把模拟文件传给 `test-impact-plan.ps1` 和 `pre-commit-local.ps1 -PlanOnly`，便于本地复核影响范围。
- `session-snapshot` 只访问 loopback `GET /api/session/snapshot` 并写入 `.alaric/snapshots/latest.json`。
- `session-revert-plan` 只串联 snapshot、worktree review plan 和只读 revert plan 导出；遇到 stale fingerprint、敏感路径或 untracked 删除风险时保持 blocked，不执行恢复。
- `acp-readonly-capabilities` 只导出 capability draft，不声明 ACP-compliant Agent，不声明 baseline `session/prompt`、terminal、fs write、session delete 或 destructive restore。
- `dev-web.ps1 -CheckOnly` 默认端口被当前本地后端占用时会清晰失败并提示替代端口；换到空闲 `127.0.0.1:19991` 后通过。

## 验证记录

本轮已执行：

- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/src/components/inspector/SnapshotTab.tsx` 已通过，输出包含 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles frontend/src/components/inspector/SnapshotTab.tsx` 已通过，输出包含 `scripts/agent-regression-check.ps1 -Quiet`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/src/components/layout/RightContext.tsx` 已通过，输出包含 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles frontend/src/components/layout/RightContext.tsx` 已通过，输出包含 `scripts/agent-regression-check.ps1 -Quiet`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles frontend/src/i18n/zh.json` 已通过，输出包含 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles frontend/src/i18n/zh.json` 已通过，输出包含 `scripts/agent-regression-check.ps1 -Quiet`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles scripts/test-impact-plan.ps1` 已通过，输出包含 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -PlanOnlyNoScan -ChangedFiles scripts/test-impact-plan.ps1` 已通过，输出包含 `scripts/agent-regression-check.ps1 -Quiet`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name change-gate -PlanOnly -ChangedFiles frontend/src/components/inspector/SnapshotTab.tsx` 已通过，确认 `ChangedFiles` 参数传递到内部两步。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name acp-readonly-capabilities` 已通过，报告 `status=pass`、`compliant=False`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name session-snapshot` 已通过，报告 `status=pass`、`worktree=review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name session-revert-plan` 已通过，报告 `status=blocked_untracked_deletion`、`failure=untracked_deletion_risk`、`groups=6`，符合只读计划预览边界。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:19991` 已通过；默认 `9876` 因当前本地后端已在监听而按预期失败。
- `rg -n "ACP_WORKFLOW_GATE_REVIEW_RAC10|RAC-10|RAC-11|impact_frontend_snapshot|precommit_frontend_snapshot|impact_self_agent|precommit_impact_self|SnapshotTab|RightContext|test-impact-plan|agent-regression" ...` 已通过，确认代码和文档锚点齐全。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_WORKFLOW_GATE_REVIEW_RAC10.md docs\LOCAL_WORKFLOWS.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md scripts\test-impact-plan.ps1 scripts\pre-commit-local.ps1 scripts\agent-regression-check.ps1` 已通过，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，完整 dirty worktree 计划包含 Go、Frontend、Local automation、Documentation/progress、Agent 回归和 pre-commit plan。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0 duration_ms=10722`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

## 剩余风险

- 本轮只审查本地 workflow 和门禁映射，不把 `session-revert-plan` 升级为真实 restore。
- 本轮没有执行 `personal-weekly-maintenance.ps1 -Quick` 或 push gate；这些仍属于更高档阶段性门禁。
- 默认 `dev-web.ps1 -CheckOnly` 在已有本地服务占用 `9876` 时会失败；这是端口占用信号，不是本轮门禁脚本缺陷。

## 下一步

RAC-11：按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 5 块审查外部对标和路线文档，重点确认竞品雷达、ACP provider capability draft 和 session snapshot / revert plan 文档没有把只读草案写成生产承诺。
