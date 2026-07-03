# ACP 外部对标与路线文档审查记录（RAC-11）

日期：2026-07-03

## 结论

RAC-11 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 5 块完成审查。`COMPETITOR_UPDATE_RADAR.md`、`ACP_PROVIDER_READONLY_CAPABILITIES.md` 和 `SESSION_SNAPSHOT_REVERT_PLAN.md` 现在都明确区分“外部路线依据 / 只读草案 / non-destructive preview”和“已经开放的生产能力”。

本轮没有新增外部竞品事实，也没有刷新 2026-06-29 的外部信号。原因是 RAC-11 的目标是审查当前文档承诺边界，而不是重新做市场研究。所有新增文字只用于说明当前本地实现状态、只读边界和未开放能力。

## 审查范围

- `docs/COMPETITOR_UPDATE_RADAR.md`
- `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`
- `docs/SESSION_SNAPSHOT_REVERT_PLAN.md`

## 本轮修正

- `COMPETITOR_UPDATE_RADAR.md` 增加 RAC-11 复核边界，明确该文档的外部信号截止到 2026-06-29，只作为路线依据，不代表 Alaric 已实现公开 remote、ACP-compliant Agent、自动 restore 或跨设备同步。
- `COMPETITOR_UPDATE_RADAR.md` 将“ACP 兼容性不明确”改成“ACP 兼容性仍未完整实现”，避免忽略 RAC-01 到 RAC-10 已补的 ACP skeleton、只读 capability draft、snapshot / revert plan 和 workflow 门禁。
- `COMPETITOR_UPDATE_RADAR.md` 将“Session snapshot / revert 不完整”改成“仍是只读预览”，明确当前已有只读 export、revert plan 和 Snapshot tab 展示，但没有自动回滚。
- `COMPETITOR_UPDATE_RADAR.md` 的建议路线改成已完成/仍不做自动 revert 的状态描述，避免把早期路线误读成下一步必须直接做执行型 restore。
- `ACP_PROVIDER_READONLY_CAPABILITIES.md` 增加 RAC-11 复核状态，明确 RAC-01 到 RAC-10 不改变只读 draft 结论：不能声明 ACP-compliant Agent，不能声明 baseline `session/prompt`，不能发布 remote ACP endpoint。
- `SESSION_SNAPSHOT_REVERT_PLAN.md` 增加 RAC-11 复核状态，并把后续建议收紧为“人工复核后进入后续设计流程”，不提供命令按钮；执行型 endpoint 必须单独设计。

## 保持不变的边界

- 不声明 ACP-compliant Agent。
- 不实现 JSON-RPC remote ACP handshake。
- 不发布 `/acp` remote endpoint。
- 不声明 baseline `session/prompt` 可用。
- 不执行 model/tool runner。
- 不做自动 restore、跨设备同步或 ACP remote restore。
- 不生成 `git checkout`、`git reset`、`Remove-Item`、`Move-Item` 等破坏性命令。
- 不保存 diff 正文、文件内容、完整 stdout/stderr、audit input、message body、真实 API Key、token、cookie、Bearer value、密码或 private value。

## 剩余风险

- `COMPETITOR_UPDATE_RADAR.md` 的外部信号仍停留在 2026-06-29；后续如果要更新“最新竞品状态”，必须重新查源并记录来源日期。
- 本轮只审查路线文档，不改变代码能力，也不推进真实 runner、remote transport 或执行型 restore。

## 验证记录

本轮已执行：

- `rg -n "ACP_ROUTE_DOC_REVIEW_RAC11|RAC-11|RAC-12|只读草案|生产承诺|non-destructive preview|ACP-compliant Agent|自动 restore|执行型 endpoint|2026-06-29" ...` 已通过，确认 RAC-11 / RAC-12 和承诺边界锚点齐全。
- `rg -n "只读|不执行|blocked|capability|revert plan|ACP|不声明|不发布|不做|不生成" docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md` 已通过，确认三份路线文档仍保留只读和不执行边界。
- `git diff --check -- docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md docs\ACP_ROUTE_DOC_REVIEW_RAC11.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0 duration_ms=10532`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

## 下一步

RAC-12：按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 6 块收尾共享索引、API 和进度文档，重点确认 `DEV_PROGRESS.md`、`docs/API.md`、`docs/INDEX.md` 和拆分计划只记录当前只读接口与审查状态，不把草案能力写成生产承诺。
