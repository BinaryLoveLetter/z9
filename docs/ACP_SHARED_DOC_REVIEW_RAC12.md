# ACP 共享索引、API 和进度文档审查记录（RAC-12）

更新时间：2026-07-03

## 结论

RAC-12 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 6 块完成审查。`DEV_PROGRESS.md`、`docs/API.md`、`docs/INDEX.md` 和 `docs/ACP_REVIEW_SPLIT_PLAN.md` 现在都把当前 ACP / snapshot / revert plan 状态描述为本地只读能力和审查结果，不把 capability draft、session snapshot 或 revert plan 写成生产级 ACP 兼容、真实 runner 激活或执行型恢复能力。

RAC-01 到 RAC-12 的审查链已经覆盖当前大体量 ACP diff 的 6 个提交块。后续应进入最终整体验证和提交前整理，而不是继续增加同形 ACP fixture。

## 审查范围

- `DEV_PROGRESS.md`
- `docs/API.md`
- `docs/INDEX.md`
- `docs/ACP_REVIEW_SPLIT_PLAN.md`
- `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`

## 本轮修正

- `docs/API.md` 增加 RAC-12 ACP 只读边界，明确 `/api/session/snapshot`、`/api/session/revert-plan` 和 `/api/acp/capabilities` 不是 ACP JSON-RPC handshake，不发布 remote ACP endpoint，不声明 ACP-compliant Agent，也不代表真实 runner、自动恢复、文件写入或 destructive restore 已开放。
- `docs/API.md` 将“最近可恢复会话”收紧为“最近可用于生成只读快照的会话”，并把 snapshot 输出用途明确为只读 revert plan 风险判断。
- `docs/INDEX.md` 增加 RAC-12 审查记录入口，保留主索引的当前活跃入口定位，不展开历史长日志。
- `docs/ACP_REVIEW_SPLIT_PLAN.md` 将第 6 块标为已审查，并把下一步改为最终整体验证和提交前整理。
- `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md` 将 RAC-12 纳入已完成审计链。

## 保持不变的边界

- 不声明 ACP-compliant Agent。
- 不声明 baseline `session/prompt` 已生产可用。
- 不发布 remote ACP endpoint。
- 不执行真实 model runner 或 tool runner。
- 不生成恢复、删除、checkout、reset、clean 或其他破坏性命令。
- 不保存真实 API Key、token、cookie、Bearer value、prompt body、message body、event payload、audit input、完整 diff、文件内容、runner payload、tool output 或完整 stdout/stderr。
- 不提交 `.alaric/`、`.env`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告。

## 剩余风险

- 当前工作树仍是大体量 dirty diff，尚未拆分提交。
- 最终整体验证已通过，但尚未执行提交拆分、stage 或 commit。
- 真实 runner、client permission wire、pending response final flush 和 remote transport 仍是后续独立设计，不属于本轮完成范围。

## 验证

- `rg -n "ACP_SHARED_DOC_REVIEW_RAC12|RAC-12|ACP 只读边界|不声明 ACP-compliant Agent|remote ACP endpoint|destructive restore|最终整体验证" ...` 已通过，确认 RAC-12 和只读边界锚点齐全。
- `rg -n "ACP-compliant Agent|JSON-RPC handshake|真实 runner|自动恢复|destructive restore|不返回|不保存|不声明|不发布|只读" docs\API.md docs\ACP_SHARED_DOC_REVIEW_RAC12.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md` 已通过，确认 API 与共享文档保留只读/不执行边界。
- `git diff --check -- DEV_PROGRESS.md docs\API.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_SHARED_DOC_REVIEW_RAC12.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过。
- `go test -timeout 5m -count=1 ./cmd/alaric-acp ./internal/acp ./internal/app` 已通过；`internal/acp` 用时约 160.682 秒，`internal/app` 用时约 50.103 秒。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test -- src/components/inspector/SnapshotTab.test.ts src/components/layout/RightContext.test.ts` 已通过，2 个测试文件、6 个测试通过。
- `cd frontend && npm run build:embed` 已通过，并同步 `frontend/dist` 到 `internal/app/dist`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0 duration_ms=10417`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:19991` 已通过。

## 下一步

进入提交拆分或人工复核。默认仍不新建分支、不 stage、不 commit、不 push。
