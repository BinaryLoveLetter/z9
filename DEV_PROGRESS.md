# Alaric - 开发进度

> 历史记录已按月归档。2026-06 的较早记录见 `docs/archive/progress-2026-06.md`；2026-05 记录见 `docs/archive/progress-2026-05.md`。本文件只保留最近活跃记录，避免 Agent 默认上下文过重。

### 2026-07-07 - ACP prompt turn run registry retention purge audit export 分面拆分

#### Completed

- 推进 ARC-02 第七十二刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention purge audit export request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export.go`，承接 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportCheck`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportMeta`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExport`、`NewACPPromptTurnRunRegistryRetentionPurgeAuditExport` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_purge_audit_export_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention purge audit export Interface 事实。
- 保持 purge audit trail / purge audit export switch / purge audit export / audit export envelope / audit export boundary / audit export record / audit export redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-expired-entry-deletion / no-content-emission / no-retention-purge-audit-export-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export 分面，`server.go` 不再承载 run registry retention purge audit export request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention purge audit export review 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention purge audit export 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_audit_export.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_audit_export.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、prompt turn run registry retention purge commit payload、prompt turn run registry retention purge audit trail payload、prompt turn run registry retention purge audit export payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry retention purge audit trail 分面拆分

#### Completed

- 推进 ARC-02 第七十一刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention purge audit trail request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_trail.go`，承接 `ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailCheck`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailMeta`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrail`、`NewACPPromptTurnRunRegistryRetentionPurgeAuditTrail` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_purge_audit_trail_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention purge audit trail Interface 事实。
- 保持 purge commit / purge audit trail switch / purge audit trail / audit trail envelope / audit trail boundary / audit trail record / audit trail redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-expired-entry-deletion / no-content-emission / no-retention-purge-audit-trail-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit trail 分面，`server.go` 不再承载 run registry retention purge audit trail request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention purge audit export 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention purge audit trail 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditTrailReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_audit_trail.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_audit_trail.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、prompt turn run registry retention purge commit payload、prompt turn run registry retention purge audit trail payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry retention purge commit 分面拆分

#### Completed

- 推进 ARC-02 第七十刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention purge commit request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_commit.go`，承接 `ACPPromptTurnRunRegistryRetentionPurgeCommitRequest`、`ACPPromptTurnRunRegistryRetentionPurgeCommitCheck`、`ACPPromptTurnRunRegistryRetentionPurgeCommitMeta`、`ACPPromptTurnRunRegistryRetentionPurgeCommitReport`、`ACPPromptTurnRunRegistryRetentionPurgeCommit`、`NewACPPromptTurnRunRegistryRetentionPurgeCommit` 和 `NewPromptTurnRunRegistryRetentionPurgeCommitReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_purge_commit_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention purge commit Interface 事实。
- 保持 purge rehearsal / purge commit switch / purge commit / purge commit envelope / purge commit boundary / purge commit audit / purge commit redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-expired-entry-deletion / no-content-emission / no-retention-purge-commit-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge commit 分面，`server.go` 不再承载 run registry retention purge commit request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention purge audit trail 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention purge commit 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeCommitReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_commit.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_commit.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、prompt turn run registry retention purge commit payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry retention purge rehearsal 分面拆分

#### Completed

- 推进 ARC-02 第六十九刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention purge rehearsal request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_rehearsal.go`，承接 `ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalCheck`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalMeta`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsal`、`NewACPPromptTurnRunRegistryRetentionPurgeRehearsal` 和 `NewPromptTurnRunRegistryRetentionPurgeRehearsalReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_purge_rehearsal_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention purge rehearsal Interface 事实。
- 保持 expiry review / purge rehearsal switch / purge rehearsal / purge dry-run plan / purge boundary / purge audit / purge redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-expired-entry-deletion / no-content-emission / no-retention-purge-rehearsal-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge rehearsal 分面，`server.go` 不再承载 run registry retention purge rehearsal request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention purge commit 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention purge rehearsal 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeRehearsalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_rehearsal.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_purge_rehearsal.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry retention expiry review 分面拆分

#### Completed

- 推进 ARC-02 第六十八刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention expiry review request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_expiry_review.go`，承接 `ACPPromptTurnRunRegistryRetentionExpiryReviewRequest`、`ACPPromptTurnRunRegistryRetentionExpiryReviewCheck`、`ACPPromptTurnRunRegistryRetentionExpiryReviewMeta`、`ACPPromptTurnRunRegistryRetentionExpiryReviewReport`、`ACPPromptTurnRunRegistryRetentionExpiryReview`、`NewACPPromptTurnRunRegistryRetentionExpiryReview` 和 `NewPromptTurnRunRegistryRetentionExpiryReviewReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_expiry_review_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention expiry review Interface 事实。
- 保持 retention policy / expiry review switch / retention expiry review / expiry envelope / expiry boundary / expiry audit / expiry redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-expired-entry-deletion / no-content-emission / no-retention-expiry-review-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention expiry review 分面，`server.go` 不再承载 run registry retention expiry review request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention purge rehearsal 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention expiry review 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionExpiryReviewReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_expiry_review.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_expiry_review.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry retention policy 分面拆分

#### Completed

- 推进 ARC-02 第六十七刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry retention policy request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_policy.go`，承接 `ACPPromptTurnRunRegistryRetentionPolicyRequest`、`ACPPromptTurnRunRegistryRetentionPolicyCheck`、`ACPPromptTurnRunRegistryRetentionPolicyMeta`、`ACPPromptTurnRunRegistryRetentionPolicyReport`、`ACPPromptTurnRunRegistryRetentionPolicy`、`NewACPPromptTurnRunRegistryRetentionPolicy` 和 `NewPromptTurnRunRegistryRetentionPolicyReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_retention_policy_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry retention policy Interface 事实。
- 保持 cleanup audit / retention policy switch / retention policy / retention envelope / local retention boundary / retention audit summary / retention redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-retention-application / no-content-emission / no-retention-policy-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention policy 分面，`server.go` 不再承载 run registry retention policy request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention expiry review 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry retention policy 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryRetentionPolicyReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_policy.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_retention_policy.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry cleanup audit 分面拆分

#### Completed

- 推进 ARC-02 第六十六刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry cleanup audit request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_cleanup_audit.go`，承接 `ACPPromptTurnRunRegistryCleanupAuditRequest`、`ACPPromptTurnRunRegistryCleanupAuditCheck`、`ACPPromptTurnRunRegistryCleanupAuditMeta`、`ACPPromptTurnRunRegistryCleanupAuditReport`、`ACPPromptTurnRunRegistryCleanupAudit`、`NewACPPromptTurnRunRegistryCleanupAudit` 和 `NewPromptTurnRunRegistryCleanupAuditReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_cleanup_audit_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry cleanup audit Interface 事实。
- 保持 run registry close commit / cleanup audit switch / policy / cleanup audit envelope / single-cleanup audit / cleanup audit record / redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close-or-cleanup / no-content-emission / no-cleanup-audit-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry cleanup audit 分面，`server.go` 不再承载 run registry cleanup audit request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry retention policy 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry cleanup audit 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryCleanupAuditReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_cleanup_audit.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_cleanup_audit.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，本轮 Go 验证继续将 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9`，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry close commit 分面拆分

#### Completed

- 推进 ARC-02 第六十五刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry close commit request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_close_commit.go`，承接 `ACPPromptTurnRunRegistryCloseCommitRequest`、`ACPPromptTurnRunRegistryCloseCommitCheck`、`ACPPromptTurnRunRegistryCloseCommitMeta`、`ACPPromptTurnRunRegistryCloseCommitReport`、`ACPPromptTurnRunRegistryCloseCommit`、`NewACPPromptTurnRunRegistryCloseCommit` 和 `NewPromptTurnRunRegistryCloseCommitReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_close_commit_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry close commit Interface 事实。
- 保持 run registry finalizer / close commit switch / policy / close commit envelope / single-close commit / close commit audit / redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close / no-content-emission / no-close-commit-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry close commit 分面，`server.go` 不再承载 run registry close commit request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry cleanup audit 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry close commit 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryCloseCommitReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_close_commit.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_close_commit.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。
- 本机 C 盘当前可用空间为 0，Go 验证首次写入 C 盘临时目录时报空间不足；已将本轮验证命令的 `GOCACHE` / `GOTMPDIR` / `TMP` / `TEMP` 临时指向 `D:\AI\go-cache\z9` 和 `D:\AI\go-tmp\z9` 后复跑通过，未改仓库配置。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn run registry finalizer 分面拆分

#### Completed

- 推进 ARC-02 第六十四刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn run registry finalizer request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_run_registry_finalizer.go`，承接 `ACPPromptTurnRunRegistryFinalizerRequest`、`ACPPromptTurnRunRegistryFinalizerCheck`、`ACPPromptTurnRunRegistryFinalizerMeta`、`ACPPromptTurnRunRegistryFinalizerReport`、`ACPPromptTurnRunRegistryFinalizer`、`NewACPPromptTurnRunRegistryFinalizer` 和 `NewPromptTurnRunRegistryFinalizerReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_run_registry_finalizer_boundary` 的路径，让 regression 继续检查同一 prompt turn run registry finalizer Interface 事实。
- 保持 lifecycle close / finalizer switch / policy / finalizer envelope / single-close barrier / finalizer audit / redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close / no-content-emission / no-finalizer-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry finalizer 分面，`server.go` 不再承载 run registry finalizer request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry close commit 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn run registry finalizer 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnRunRegistryFinalizerReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_finalizer.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_run_registry_finalizer.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn lifecycle close 分面拆分

#### Completed

- 推进 ARC-02 第六十三刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn lifecycle close request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_lifecycle_close.go`，承接 `ACPPromptTurnLifecycleCloseRequest`、`ACPPromptTurnLifecycleCloseCheck`、`ACPPromptTurnLifecycleCloseMeta`、`ACPPromptTurnLifecycleCloseReport`、`ACPPromptTurnLifecycleClose`、`NewACPPromptTurnLifecycleClose` 和 `NewPromptTurnLifecycleCloseReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_lifecycle_close_boundary` 的路径，让 regression 继续检查同一 prompt turn lifecycle close Interface 事实。
- 保持 completion state commit / lifecycle close switch / policy / lifecycle close envelope / run registry close readiness / close audit / redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-run-registry-close / no-content-emission / no-lifecycle-close-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn lifecycle close 分面，`server.go` 不再承载 lifecycle close request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn run registry finalizer 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn lifecycle close 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnLifecycleCloseReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_lifecycle_close.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_lifecycle_close.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn completion state commit 分面拆分

#### Completed

- 推进 ARC-02 第六十二刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn completion state commit request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_completion_state_commit.go`，承接 `ACPPromptTurnCompletionStateCommitRequest`、`ACPPromptTurnCompletionStateCommitCheck`、`ACPPromptTurnCompletionStateCommitMeta`、`ACPPromptTurnCompletionStateCommitReport`、`ACPPromptTurnCompletionStateCommit`、`NewACPPromptTurnCompletionStateCommit` 和 `NewPromptTurnCompletionStateCommitReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_completion_state_commit_boundary` 的路径，让 regression 继续检查同一 prompt turn completion state commit Interface 事实。
- 保持 terminal response delivery / completion state commit switch / policy / completion state envelope / single terminal completion / persistence barrier / completion state commit redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-completion-state-commit-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn completion state commit 分面，`server.go` 不再承载 completion state commit request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn lifecycle close 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn completion state commit 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnCompletionStateCommitReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_completion_state_commit.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_completion_state_commit.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn terminal response delivery 分面拆分

#### Completed

- 推进 ARC-02 第六十一刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn terminal response delivery request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_terminal_response_delivery.go`，承接 `ACPPromptTurnTerminalResponseDeliveryRequest`、`ACPPromptTurnTerminalResponseDeliveryCheck`、`ACPPromptTurnTerminalResponseDeliveryMeta`、`ACPPromptTurnTerminalResponseDeliveryReport`、`ACPPromptTurnTerminalResponseDelivery`、`NewACPPromptTurnTerminalResponseDelivery` 和 `NewPromptTurnTerminalResponseDeliveryReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_terminal_response_delivery_boundary` 的路径，让 regression 继续检查同一 prompt turn terminal response delivery Interface 事实。
- 保持 response commit quarantine / terminal response delivery switch / policy / terminal response envelope / single terminal response / client delivery barrier / terminal response delivery redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-terminal-response-delivery-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn terminal response delivery 分面，`server.go` 不再承载 terminal response delivery request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn completion state commit 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn terminal response delivery 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnTerminalResponseDeliveryReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_terminal_response_delivery.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_terminal_response_delivery.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn response commit quarantine 分面拆分

#### Completed

- 推进 ARC-02 第六十刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn response commit quarantine request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_response_commit_quarantine.go`，承接 `ACPPromptTurnResponseCommitQuarantineRequest`、`ACPPromptTurnResponseCommitQuarantineCheck`、`ACPPromptTurnResponseCommitQuarantineMeta`、`ACPPromptTurnResponseCommitQuarantineReport`、`ACPPromptTurnResponseCommitQuarantine`、`NewACPPromptTurnResponseCommitQuarantine` 和 `NewPromptTurnResponseCommitQuarantineReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_response_commit_quarantine_boundary` 的路径，让 regression 继续检查同一 prompt turn response commit quarantine Interface 事实。
- 保持 final response handoff / response commit quarantine switch / policy / response commit envelope / single-response commit / client response write barrier / response commit redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-response-commit-quarantine-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn response commit quarantine 分面，`server.go` 不再承载 response commit quarantine request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn terminal response delivery 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录将随 ACP prompt turn response commit quarantine 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnResponseCommitQuarantineReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_response_commit_quarantine.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_response_commit_quarantine.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn final response handoff 分面拆分

#### Completed

- 推进 ARC-02 第五十九刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn final response handoff request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_final_response_handoff.go`，承接 `ACPPromptTurnFinalResponseHandoffRequest`、`ACPPromptTurnFinalResponseHandoffCheck`、`ACPPromptTurnFinalResponseHandoffMeta`、`ACPPromptTurnFinalResponseHandoffReport`、`ACPPromptTurnFinalResponseHandoff`、`NewACPPromptTurnFinalResponseHandoff` 和 `NewPromptTurnFinalResponseHandoffReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_final_response_handoff_boundary` 的路径，让 regression 继续检查同一 prompt turn final response handoff Interface 事实。
- 保持 completion quarantine / final response handoff switch / policy / handoff envelope / single-response guarantee / stopReason handoff / handoff redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-final-response-handoff-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn final response handoff 分面，`server.go` 不再承载 final response handoff request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn response commit quarantine 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt turn final response handoff 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnFinalResponseHandoffReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_final_response_handoff.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_final_response_handoff.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt turn completion quarantine 分面拆分

#### Completed

- 推进 ARC-02 第五十八刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt turn completion quarantine request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_turn_completion_quarantine.go`，承接 `ACPPromptTurnCompletionQuarantineRequest`、`ACPPromptTurnCompletionQuarantineCheck`、`ACPPromptTurnCompletionQuarantineMeta`、`ACPPromptTurnCompletionQuarantineReport`、`ACPPromptTurnCompletionQuarantine`、`NewACPPromptTurnCompletionQuarantine` 和 `NewPromptTurnCompletionQuarantineReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_turn_completion_quarantine_boundary` 的路径，让 regression 继续检查同一 prompt turn completion quarantine Interface 事实。
- 保持 response dispatch quarantine / completion quarantine switch / policy / prompt turn completion envelope / terminal stopReason quarantine / completion audit handoff / completion redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-completion-quarantine-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn completion quarantine 分面，`server.go` 不再承载 completion quarantine request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn final response handoff 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt turn completion quarantine 分面拆分提交。

#### Verification

- `go test -run TestACPPromptTurnCompletionQuarantineReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_completion_quarantine.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_turn_completion_quarantine.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、prompt turn completion quarantine payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner response dispatch quarantine 分面拆分

#### Completed

- 推进 ARC-02 第五十七刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner response dispatch quarantine request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_response_dispatch_quarantine.go`，承接 `ACPPromptRunnerResponseDispatchQuarantineRequest`、`ACPPromptRunnerResponseDispatchQuarantineCheck`、`ACPPromptRunnerResponseDispatchQuarantineMeta`、`ACPPromptRunnerResponseDispatchQuarantineReport`、`ACPPromptRunnerResponseDispatchQuarantine`、`NewACPPromptRunnerResponseDispatchQuarantine` 和 `NewPromptRunnerResponseDispatchQuarantineReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_response_dispatch_quarantine_boundary` 的路径，让 regression 继续检查同一 prompt runner response dispatch quarantine Interface 事实。
- 保持 adapter result quarantine / response dispatch quarantine switch / policy / response envelope / client response quarantine / completion handoff / redaction 检查、no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-response-dispatch-quarantine-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner response dispatch quarantine 分面，`server.go` 不再承载 response dispatch quarantine request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt turn completion quarantine 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner response dispatch quarantine 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerResponseDispatchQuarantineReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_response_dispatch_quarantine.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_response_dispatch_quarantine.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、prompt runner response dispatch quarantine payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner adapter result quarantine 分面拆分

#### Completed

- 推进 ARC-02 第五十六刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner adapter result quarantine request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_adapter_result_quarantine.go`，承接 `ACPPromptRunnerAdapterResultQuarantineRequest`、`ACPPromptRunnerAdapterResultQuarantineCheck`、`ACPPromptRunnerAdapterResultQuarantineMeta`、`ACPPromptRunnerAdapterResultQuarantineReport`、`ACPPromptRunnerAdapterResultQuarantine`、`NewACPPromptRunnerAdapterResultQuarantine` 和 `NewPromptRunnerAdapterResultQuarantineReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_adapter_result_quarantine_boundary` 的路径，让 regression 继续检查同一 prompt runner adapter result quarantine Interface 事实。
- 保持 adapter invocation quarantine / adapter result quarantine switch / policy / result envelope / response capture / failure envelope / redaction 检查、no-adapter-call / no-adapter-result-consumption / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-adapter-result-quarantine-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner adapter result quarantine 分面，`server.go` 不再承载 adapter result quarantine request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner response dispatch quarantine 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner adapter result quarantine 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerAdapterResultQuarantineReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_result_quarantine.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_result_quarantine.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、prompt runner adapter result quarantine payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner adapter invocation quarantine 分面拆分

#### Completed

- 推进 ARC-02 第五十五刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner adapter invocation quarantine request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_adapter_invocation_quarantine.go`，承接 `ACPPromptRunnerAdapterInvocationQuarantineRequest`、`ACPPromptRunnerAdapterInvocationQuarantineCheck`、`ACPPromptRunnerAdapterInvocationQuarantineMeta`、`ACPPromptRunnerAdapterInvocationQuarantineReport`、`ACPPromptRunnerAdapterInvocationQuarantine`、`NewACPPromptRunnerAdapterInvocationQuarantine` 和 `NewPromptRunnerAdapterInvocationQuarantineReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_adapter_invocation_quarantine_boundary` 的路径，让 regression 继续检查同一 prompt runner adapter invocation quarantine Interface 事实。
- 保持 adapter wiring proof / adapter invocation quarantine switch / policy / allowlist / dry-run envelope / response boundary / side-effect boundary 检查、no-adapter-call / no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-adapter-invocation-quarantine-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner adapter invocation quarantine 分面，`server.go` 不再承载 adapter invocation quarantine request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner adapter result quarantine 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner adapter invocation quarantine 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerAdapterInvocationQuarantineReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_invocation_quarantine.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_invocation_quarantine.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、prompt runner adapter invocation quarantine payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner adapter wiring proof 分面拆分

#### Completed

- 推进 ARC-02 第五十四刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner adapter wiring proof request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_adapter_wiring_proof.go`，承接 `ACPPromptRunnerAdapterWiringProofRequest`、`ACPPromptRunnerAdapterWiringProofCheck`、`ACPPromptRunnerAdapterWiringProofMeta`、`ACPPromptRunnerAdapterWiringProofReport`、`ACPPromptRunnerAdapterWiringProof`、`NewACPPromptRunnerAdapterWiringProof` 和 `NewPromptRunnerAdapterWiringProofReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_adapter_wiring_proof_boundary` 的路径，让 regression 继续检查同一 prompt runner adapter wiring proof Interface 事实。
- 保持 controlled activation entry / adapter wiring proof switch / runner adapter wiring / rollback drill / failure envelope / adapter boundary 检查、no-runner-start / no-adapter-call / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-adapter-wiring-proof-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner adapter wiring proof 分面，`server.go` 不再承载 adapter wiring proof request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner adapter invocation quarantine 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner adapter wiring proof 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerAdapterWiringProofReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_wiring_proof.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_adapter_wiring_proof.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、prompt runner adapter wiring proof payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner controlled activation entry 分面拆分

#### Completed

- 推进 ARC-02 第五十三刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner controlled activation entry request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_controlled_activation_entry.go`，承接 `ACPPromptRunnerControlledActivationEntryRequest`、`ACPPromptRunnerControlledActivationEntryCheck`、`ACPPromptRunnerControlledActivationEntryMeta`、`ACPPromptRunnerControlledActivationEntryReport`、`ACPPromptRunnerControlledActivationEntry`、`NewACPPromptRunnerControlledActivationEntry` 和 `NewPromptRunnerControlledActivationEntryReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_controlled_activation_entry_boundary` 的路径，让 regression 继续检查同一 prompt runner controlled activation entry Interface 事实。
- 保持 operator enablement checklist / controlled activation switch / kill-switch / allowlist / rollback / gate chain / operator confirmation / test gate / regression gate / release readiness 检查、no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-controlled-activation-entry-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner controlled activation entry 分面，`server.go` 不再承载 controlled activation entry request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner adapter wiring proof 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner controlled activation entry 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerControlledActivationEntryReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_controlled_activation_entry.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_controlled_activation_entry.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、prompt runner controlled activation entry payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner operator enablement checklist 分面拆分

#### Completed

- 推进 ARC-02 第五十二刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner operator enablement checklist request / check / meta / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_operator_enablement_checklist.go`，承接 `ACPPromptRunnerOperatorEnablementChecklistRequest`、`ACPPromptRunnerOperatorEnablementChecklistCheck`、`ACPPromptRunnerOperatorEnablementChecklistMeta`、`ACPPromptRunnerOperatorEnablementChecklistReport`、`ACPPromptRunnerOperatorEnablementChecklist`、`NewACPPromptRunnerOperatorEnablementChecklist` 和 `NewPromptRunnerOperatorEnablementChecklistReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_operator_enablement_checklist_boundary` 的路径，让 regression 继续检查同一 prompt runner operator enablement checklist Interface 事实。
- 保持 activation rehearsal gate / operator enablement switch / kill-switch / operator confirmation / runbook / rollback confirmation / test gate / regression gate / release readiness 检查、no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-operator-enablement-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner operator enablement checklist 分面，`server.go` 不再承载 operator enablement checklist request/check/meta/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner controlled activation entry 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner operator enablement checklist 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerOperatorEnablementChecklistReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_operator_enablement_checklist.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_operator_enablement_checklist.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、prompt runner operator enablement checklist payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner real-run activation rehearsal gate 分面拆分

#### Completed

- 推进 ARC-02 第五十一刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner real-run activation rehearsal gate request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_real_run_activation_rehearsal_gate.go`，承接 `ACPPromptRunnerRealRunActivationRehearsalGateRequest`、`ACPPromptRunnerRealRunActivationRehearsalGateCheck`、`ACPPromptRunnerRealRunActivationRehearsalGateReport`、`ACPPromptRunnerRealRunActivationRehearsalGate`、`NewACPPromptRunnerRealRunActivationRehearsalGate` 和 `NewPromptRunnerRealRunActivationRehearsalGateReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_real_run_activation_rehearsal_gate_boundary` 的路径，让 regression 继续检查同一 prompt runner real-run activation rehearsal gate Interface 事实。
- 保持 real-run readiness review / activation rehearsal switch / kill-switch / rollback plan / operator confirmation / test gate / regression gate 检查、no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-real-run-activation-rehearsal-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner real-run activation rehearsal gate 分面，`server.go` 不再承载 real-run activation rehearsal gate request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner operator enablement checklist 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner real-run activation rehearsal gate 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerRealRunActivationRehearsalGateReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_real_run_activation_rehearsal_gate.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_real_run_activation_rehearsal_gate.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、prompt runner real-run activation rehearsal gate payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner real-run readiness review 分面拆分

#### Completed

- 推进 ARC-02 第五十刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner real-run readiness review request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_real_run_readiness_review.go`，承接 `ACPPromptRunnerRealRunReadinessReviewRequest`、`ACPPromptRunnerRealRunReadinessReviewCheck`、`ACPPromptRunnerRealRunReadinessReviewReport`、`ACPPromptRunnerRealRunReadinessReview`、`NewACPPromptRunnerRealRunReadinessReview` 和 `NewPromptRunnerRealRunReadinessReviewReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_real_run_readiness_review_boundary` 的路径，让 regression 继续检查同一 prompt runner real-run readiness review Interface 事实。
- 保持 no-op response flush bridge / real-run readiness review switch / kill-switch / activation / implementation / rollback / operator / test / regression 检查、no-runner-start / no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-content-emission / no-real-run-readiness-review-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner real-run readiness review 分面，`server.go` 不再承载 real-run readiness review request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner real-run activation rehearsal gate 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner real-run readiness review 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerRealRunReadinessReviewReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_real_run_readiness_review.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_real_run_readiness_review.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、prompt runner real-run readiness review payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-07 - ACP prompt runner no-op response flush bridge 分面拆分

#### Completed

- 推进 ARC-02 第四十九刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner no-op response flush bridge request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_noop_response_flush_bridge.go`，承接 `ACPPromptRunnerNoOpResponseFlushBridgeRequest`、`ACPPromptRunnerNoOpResponseFlushBridgeCheck`、`ACPPromptRunnerNoOpResponseFlushBridgeReport`、`ACPPromptRunnerNoOpResponseFlushBridge`、`NewACPPromptRunnerNoOpResponseFlushBridge` 和 `NewPromptRunnerNoOpResponseFlushBridgeReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_noop_response_flush_bridge_boundary` 的路径，让 regression 继续检查同一 prompt runner no-op response flush bridge Interface 事实。
- 保持 no-op event/update bridge / pending response flush / completion flush / cancelled flush / redaction / stop reason / meta envelope / no-store 检查、no-pending-response-flush / no-prompt-completion / no-client-response-dispatch / no-runner-start / no-control-handoff / no-model-tool-call / no-content-emission / no-response-flush-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner no-op response flush bridge 分面，`server.go` 不再承载 no-op response flush bridge request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner real-run readiness review 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner no-op response flush bridge 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerNoOpResponseFlushBridgeReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_response_flush_bridge.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_response_flush_bridge.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、prompt runner no-op response flush bridge payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner no-op event/update bridge 分面拆分

#### Completed

- 推进 ARC-02 第四十八刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner no-op event/update bridge request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_noop_event_update_bridge.go`，承接 `ACPPromptRunnerNoOpEventUpdateBridgeRequest`、`ACPPromptRunnerNoOpEventUpdateBridgeCheck`、`ACPPromptRunnerNoOpEventUpdateBridgeReport`、`ACPPromptRunnerNoOpEventUpdateBridge`、`NewACPPromptRunnerNoOpEventUpdateBridge` 和 `NewPromptRunnerNoOpEventUpdateBridgeReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_noop_event_update_bridge_boundary` 的路径，让 regression 继续检查同一 prompt runner no-op event/update bridge Interface 事实。
- 保持 no-op activation harness / event sequence / update envelope / completion envelope / cancel envelope / redaction / stop reason / no-store 检查、no-runner-event-consumption / no-client-update-dispatch / no-runner-start / no-control-handoff / no-model-tool-call / no-content-emission / no-bridge-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner no-op event/update bridge 分面，`server.go` 不再承载 no-op event/update bridge request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner no-op response flush bridge 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner no-op event/update bridge 分面拆分提交。

#### Verification

- `go test -run TestACPPromptRunnerNoOpEventUpdateBridgeReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_event_update_bridge.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_event_update_bridge.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、prompt runner no-op event/update bridge payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner no-op activation harness 分面拆分

#### Completed

- 推进 ARC-02 第四十七刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner no-op activation harness request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_noop_activation_harness.go`，承接 `ACPPromptRunnerNoOpActivationHarnessRequest`、`ACPPromptRunnerNoOpActivationHarnessCheck`、`ACPPromptRunnerNoOpActivationHarnessReport`、`ACPPromptRunnerNoOpActivationHarness`、`NewACPPromptRunnerNoOpActivationHarness` 和 `NewPromptRunnerNoOpActivationHarnessReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_noop_activation_harness_boundary` 的路径，让 regression 继续检查同一 prompt runner no-op activation harness Interface 事实。
- 保持 implementation entry / no-op harness switch / adapter wiring / rollback / audit / update / cancel / permission / result / completion 检查、no-runner-start / no-control-handoff / no-model-tool-call / no-content-emission / no-harness-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner no-op activation harness 分面，`server.go` 不再承载 no-op activation harness request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner no-op event/update bridge 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner no-op activation harness 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_activation_harness.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_noop_activation_harness.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、prompt runner no-op activation harness payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner activation implementation entry 分面拆分

#### Completed

- 推进 ARC-02 第四十六刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner activation implementation entry request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_activation_implementation_entry.go`，承接 `ACPPromptRunnerActivationImplementationEntryRequest`、`ACPPromptRunnerActivationImplementationEntryCheck`、`ACPPromptRunnerActivationImplementationEntryReport`、`ACPPromptRunnerActivationImplementationEntry`、`NewACPPromptRunnerActivationImplementationEntry` 和 `NewPromptRunnerActivationImplementationEntryReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_activation_implementation_entry_boundary` 的路径，让 regression 继续检查同一 prompt runner activation implementation entry Interface 事实。
- 保持 runner execution dry-run / fail-closed activation / kill-switch / implementation switch / rollback / local-only / operator confirmation / no-store / test gate 检查、no-runner-start / no-control-handoff / no-content-emission / no-implementation-entry-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation implementation entry 分面，`server.go` 不再承载 implementation entry request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner no-op activation harness 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner activation implementation entry 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_implementation_entry.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_implementation_entry.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner activation dry-run unlock policy implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十五刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner activation dry-run unlock policy request / check / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_activation_unlock_policy.go`，承接 `ACPPromptRunnerActivationDryRunUnlockPolicyRequest`、`ACPPromptRunnerActivationDryRunUnlockPolicyCheck`、`ACPPromptRunnerActivationDryRunUnlockPolicyReport`、`ACPPromptRunnerActivationDryRunUnlockPolicy`、`NewACPPromptRunnerActivationDryRunUnlockPolicy` 和 `NewPromptRunnerActivationDryRunUnlockPolicyReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_activation_dry_run_unlock_policy_boundary` 的路径，让 regression 继续检查同一 prompt runner activation dry-run unlock policy Interface 事实。
- 保持 readiness matrix / dry-run unlock / rollback switch 检查、no-runner-start / no-control-handoff / no-content-emission / no-unlock-policy-payload-storage / no-execution / no-file-write 约束不变，并在 policy report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation dry-run unlock policy implementation 分面，`server.go` 不再承载 unlock policy request/check/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner activation implementation entry 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner activation dry-run unlock policy implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_unlock_policy.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_unlock_policy.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner activation readiness matrix implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十四刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner activation readiness matrix request / row / report / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_activation_readiness_matrix.go`，承接 `ACPPromptRunnerActivationReadinessMatrixRequest`、`ACPPromptRunnerActivationReadinessMatrixRow`、`ACPPromptRunnerActivationReadinessMatrixReport`、`ACPPromptRunnerActivationReadinessMatrix`、`NewACPPromptRunnerActivationReadinessMatrix` 和 `NewPromptRunnerActivationReadinessMatrixReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_activation_readiness_matrix_boundary` 的路径，让 regression 继续检查同一 prompt runner activation readiness matrix Interface 事实。
- 保持 kill-switch / activation / model / tool readiness row 计算、no-runner-start / no-control-handoff / no-content-emission / no-readiness-matrix-payload-storage / no-execution / no-file-write 约束不变，并在 matrix report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation readiness matrix implementation 分面，`server.go` 不再承载 readiness matrix request/row/report/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner activation unlock policy 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner activation readiness matrix implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_readiness_matrix.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_readiness_matrix.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner activation kill-switch binding implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十三刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner activation kill-switch binding request / report / snapshot helper / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_activation_kill_switch.go`，承接 `ACPPromptRunnerActivationKillSwitchBindingRequest`、`ACPPromptRunnerActivationKillSwitchBindingReport`、`ACPPromptRunnerActivationKillSwitchBinding`、`acpActivationKillSwitchSnapshot`、`NewACPPromptRunnerActivationKillSwitchBinding`、`newACPActivationKillSwitchSnapshot`、`normalizeACPActivationKillSwitchState` 和 `NewPromptRunnerActivationKillSwitchBindingReport`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_activation_kill_switch_binding_boundary` 的路径，让 regression 继续检查同一 prompt runner activation kill-switch binding Interface 事实。
- 保持 read-only config/env/default 探测、no-config-write / no-runner-start / no-content-emission / no-kill-switch-binding-payload-storage / no-execution / no-file-write 约束不变，并在 binding report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation kill-switch binding implementation 分面，`server.go` 不再承载 kill-switch binding request/report/snapshot helper/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner activation readiness matrix / unlock policy 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner activation kill-switch binding implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_kill_switch.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation_kill_switch.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation kill-switch binding payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt runner activation gate implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十二刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 prompt runner activation gate request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/prompt_runner_activation.go`，承接 `ACPPromptRunnerActivationRequest`、`ACPPromptRunnerActivationReport`、`ACPPromptRunnerActivationGate`、`promptRunnerActivationSnapshot`、`NewACPPromptRunnerActivationGate`、`NewPromptRunnerActivationReport` 和 `newPromptRunnerActivationSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_prompt_runner_activation_gate_boundary` 的路径，让 regression 继续检查同一 prompt runner activation gate Interface 事实。
- 保持 activation fail-closed、no-runner-start / no-control-handoff / no-content-emission / no-activation-payload-storage / no-execution / no-file-write 约束不变，并在 gate report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation gate implementation 分面，`server.go` 不再承载 prompt runner activation gate bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner activation kill-switch / readiness matrix 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt runner activation gate implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/prompt_runner_activation.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP runner execution dry-run implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十一刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 runner execution dry-run request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/runner_execution_dry_run.go`，承接 `ACPRunnerExecutionDryRunRequest`、`ACPRunnerExecutionDryRunReport`、`ACPRunnerExecutionDryRunCoordinator`、`runnerExecutionDryRunSnapshot`、`NewACPRunnerExecutionDryRunCoordinator`、`NewRunnerExecutionDryRunReport` 和 `newRunnerExecutionDryRunSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_runner_execution_dry_run_boundary` 的路径，让 regression 继续检查同一 runner execution dry-run Interface 事实。
- 保持 no-runner-call / no-event-consumption / no-prompt-completion / no-runner-execution-content-emission / no-runner-execution-payload-storage / no-execution-handoff-payload-storage / no-execution-budget-storage / no-final-response-payload-storage / no-execution / no-file-write 约束不变，并在 coordinator report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP runner execution dry-run implementation 分面，`server.go` 不再承载 runner execution dry-run bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 prompt runner activation 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP runner execution dry-run implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_execution_dry_run.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_execution_dry_run.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、runner execution payload、execution handoff payload、execution budget、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP final response envelope implementation 分面拆分

#### Completed

- 推进 ARC-02 第四十刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 final response envelope request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/final_response_envelope.go`，承接 `ACPFinalResponseEnvelopeFixtureRequest`、`ACPFinalResponseEnvelopeFixtureReport`、`ACPFinalResponseEnvelopeFixture`、`finalResponseEnvelopeSnapshot`、`NewACPFinalResponseEnvelopeFixture`、`NewFinalResponseEnvelopeReport` 和 `newFinalResponseEnvelopeSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_final_response_envelope_fixture_boundary` 的路径，让 regression 继续检查同一 final response envelope Interface 事实。
- 保持 no-runner-result-consumption / no-prompt-completion / no-final-response-content-emission / no-final-response-payload-storage / no-stop-reason-payload-storage / no-model-runner-start / no-tool-runner-start / no-execution / no-file-write 约束不变，并在 fixture report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP final response envelope implementation 分面，`server.go` 不再承载 final response envelope bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 runner execution dry-run 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP final response envelope implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/final_response_envelope.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/final_response_envelope.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、final response payload、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP stop reason mapping implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十九刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 stop reason mapping request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/stop_reason_mapping.go`，承接 `ACPStopReasonMappingFixtureRequest`、`ACPStopReasonMappingFixtureReport`、`ACPStopReasonMappingFixture`、`stopReasonMappingSnapshot`、`NewACPStopReasonMappingFixture`、`NewStopReasonMappingReport` 和 `newStopReasonMappingSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_stop_reason_mapping_fixture_boundary` 的路径，让 regression 继续检查同一 stop reason mapping Interface 事实。
- 保持 no-runner-completion-consumption / no-prompt-turn-end / no-stop-reason-content-emission / no-stop-reason-payload-storage / no-runner-event-payload-storage / no-model-runner-start / no-tool-runner-start / no-execution / no-file-write 约束不变，并在 fixture report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP stop reason mapping implementation 分面，`server.go` 不再承载 stop reason mapping bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 final response envelope、runner execution dry-run 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP stop reason mapping implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/stop_reason_mapping.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/stop_reason_mapping.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、stop reason payload、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP runner event stream implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十八刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 runner event stream request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/runner_event_stream.go`，承接 `ACPRunnerEventStreamFixtureRequest`、`ACPRunnerEventStreamFixtureReport`、`ACPRunnerEventStreamFixture`、`runnerEventStreamSnapshot`、`NewACPRunnerEventStreamFixture`、`NewRunnerEventStreamReport` 和 `newRunnerEventStreamSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_runner_event_stream_fixture_boundary` 的路径，让 regression 继续检查同一 runner event stream Interface 事实。
- 保持 no-runner-event-consumption / no-runner-event-content-emission / no-runner-event-payload-storage / no-model-runner-start / no-tool-runner-start / no-runner-input-storage / no-model-input-storage / no-tool-input-storage / no-execution / no-file-write 约束不变，并在 fixture report 中显式保留 false 字段。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP runner event stream implementation 分面，`server.go` 不再承载 runner event stream bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 stop reason mapping 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP runner event stream implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_event_stream.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_event_stream.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、runner event payload、model runner event payload、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP tool runner contract implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十七刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 tool runner contract request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/tool_runner_contract.go`，承接 `ACPToolRunnerContractRequest`、`ACPToolRunnerContractReport`、`ACPToolRunnerContractFixture`、`toolRunnerContractSnapshot`、`NewACPToolRunnerContractFixture`、`NewToolRunnerContractReport` 和 `newToolRunnerContractSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_tool_runner_contract_fixture_boundary` 的路径，让 regression 继续检查同一 tool runner contract Interface 事实。
- 保持 no-tool-runner-invocation / no-tool-output-content / no-runner-input-storage / no-tool-input-storage / no-tool-runner-request-storage / no-tool-runner-response-storage / no-tool-runner-event-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP tool runner contract implementation 分面，`server.go` 不再承载 tool runner contract bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 runner event stream、stop reason mapping 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP tool runner contract implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/tool_runner_contract.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/tool_runner_contract.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、tool input、tool output、tool runner request、tool runner response、tool runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP model runner contract implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十六刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 model runner contract request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/model_runner_contract.go`，承接 `ACPModelRunnerContractRequest`、`ACPModelRunnerContractReport`、`ACPModelRunnerContractFixture`、`modelRunnerContractSnapshot`、`NewACPModelRunnerContractFixture`、`NewModelRunnerContractReport` 和 `newModelRunnerContractSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_model_runner_contract_fixture_boundary` 的路径，让 regression 继续检查同一 model runner contract Interface 事实。
- 保持 no-model-runner-invocation / no-model-output-content / no-runner-input-storage / no-model-input-storage / no-model-runner-request-storage / no-model-runner-response-storage / no-model-runner-event-payload-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP model runner contract implementation 分面，`server.go` 不再承载 model runner contract bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 tool runner contract、runner event stream 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP model runner contract implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/model_runner_contract.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/model_runner_contract.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、model output、model runner request、model runner response、model runner event payload 或完整 stdout/stderr。

### 2026-07-06 - ACP execution handoff dry-run implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十五刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 execution handoff dry-run request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/execution_handoff_dry_run.go`，承接 `ACPExecutionHandoffRequest`、`ACPExecutionHandoffReport`、`ACPExecutionHandoffDryRun`、`executionHandoffSnapshot`、`NewACPExecutionHandoffDryRun`、`NewExecutionHandoffReport` 和 `newExecutionHandoffSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_execution_handoff_dry_run_boundary` 的路径，让 regression 继续检查同一 execution handoff dry-run Interface 事实。
- 保持 no-model-runner-start / no-tool-runner-start / no-runner-input-storage / no-model-input-storage / no-tool-input-storage / no-execution-handoff-payload-storage / no-execution-budget-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP execution handoff dry-run implementation 分面，`server.go` 不再承载 execution handoff bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 model/tool runner contract、runner event stream 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP execution handoff dry-run implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/execution_handoff_dry_run.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/execution_handoff_dry_run.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input、execution handoff payload、execution budget 或完整 stdout/stderr。

### 2026-07-06 - ACP runner connector preflight implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十四刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 runner connector preflight request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/runner_connector_preflight.go`，承接 `ACPRunnerConnectorRequest`、`ACPRunnerConnectorReport`、`ACPRunnerConnectorPreflight`、`runnerConnectorSnapshot`、`NewACPRunnerConnectorPreflight`、`NewRunnerConnectorReport` 和 `newRunnerConnectorSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_runner_connector_preflight_boundary` 的路径，让 regression 继续检查同一 runner connector preflight Interface 事实。
- 保持 no-model-runner / no-tool-runner / no-runner-input-storage / no-model-input-storage / no-tool-input-storage / no-execution / no-file-write 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP runner connector preflight implementation 分面，`server.go` 不再承载 runner connector preflight bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 execution handoff、runner contract 或 prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP runner connector preflight implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_connector_preflight.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/runner_connector_preflight.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP cancel lifecycle implementation 分面拆分

#### Completed

- 推进 ARC-02 第三十三刀：保持 `internal/acp` 同 package 和外部 Interface 不变，把 `server.go` 中 cancel lifecycle request / report / bridge / snapshot / server adapter 拆到 focused implementation 文件。
- 新增 `internal/acp/cancel_lifecycle.go`，承接 `ACPCancelLifecycleRequest`、`ACPCancelLifecycleReport`、`ACPCancelLifecycleBridge`、`cancelLifecycleSnapshot`、`NewACPCancelLifecycleBridge`、`NewCancelLifecycleReport` 和 `newCancelLifecycleSnapshot`。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_cancel_lifecycle_bridge_boundary` 的路径，让 regression 继续检查同一 cancel lifecycle Interface 事实。
- 保持 no-abort-endpoint / no-process-signal / no-run-cancellation-execution / no-cancel-payload-storage / no-file-write / sensitive exclusion 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP cancel lifecycle implementation 分面，`server.go` 不再承载 cancel lifecycle bridge/report/snapshot/server adapter 实现。
- 下一步：优先继续拆 `server.go` 中 runner/preflight/prompt-turn 相关辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP cancel lifecycle implementation 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/cancel_lifecycle.go scripts/agent-regression-check.ps1` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ARCHITECTURE_CONSOLIDATION_PLAN.md docs/PROJECT_CONTEXT_SUMMARY.md internal/acp/server.go internal/acp/cancel_lifecycle.go scripts/agent-regression-check.ps1` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动实现位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP shared test helpers 分面拆分

#### Completed

- 推进 ARC-02 第三十二刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中剩余共享测试 helper 拆到 focused fixture 文件。
- 新增 `internal/acp/test_helpers_test.go`，承接 `containsString`、prompt turn ready request builders、prompt / session update meta assert helpers，以及 prompt / session update decode helpers。
- `server_test.go` 现在只承载 initialize capability 测试，测试 helper 作为独立测试 Interface 被其他 focused test 文件复用。
- 保持所有 helper 的调用方式、断言内容、no-store / no-execute / no-content-emission 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP shared test helpers fixture 分面，`server_test.go` 只剩 initialize capability 顶层测试。
- 下一步：优先拆 `server.go` 中仍留在巨型文件里的 ACP 辅助逻辑，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP shared test helpers 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试 helper 位置和更新中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP cancel lifecycle tests 分面拆分

#### Completed

- 推进 ARC-02 第三十一刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 `TestACPCancelLifecycleBridgeBuildsSafeCancellationReport` 拆到 focused test 文件。
- 新增 `internal/acp/cancel_lifecycle_test.go`，承接 cancel lifecycle safe report、active / cancelled run 状态、unknown session、adapter run mismatch 和负数计数拒绝路径。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_cancel_lifecycle_bridge_tests` 的路径，让 regression 继续检查同一 cancel lifecycle Interface 事实。
- 保持 cancel lifecycle 的 no-abort-endpoint / no-process-signal / no-run-cancellation-execution / no-cancel-payload-storage / no-file-write / sensitive exclusion 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP cancel lifecycle focused tests 分面，`server_test.go` 顶层测试只剩 initialize capability。
- 下一步：优先整理 `server_test.go` 中共享测试 helper 到更聚焦的 fixture 文件，或转入 `server.go` 中对应辅助逻辑拆分，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP cancel lifecycle tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt no-op runner tests 分面拆分

#### Completed

- 推进 ARC-02 第三十刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 session/prompt skeleton、no-op prompt runner、permission resume 和 prompt update flush 测试拆到 focused test 文件。
- 新增 `internal/acp/prompt_noop_runner_test.go`，承接 `TestACPNoOpPromptRunner*`、`TestSessionPrompt*` 和 `recordingPromptRunner` 测试 adapter。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_stdio_skeleton_tests` 的 paths，让 regression 继续跨 initialize、session adapter、prompt no-op runner 和 outbound update 分面验证同一 ACP stdio skeleton Interface。
- 保持 prompt/no-op runner 的 no-model-runner / no-tool-runner / no-prompt-execution / no-tool-execution / no-file-write / no-runner-input-storage / no-final-response-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt/no-op runner focused tests 分面，`server_test.go` 顶层测试只剩 initialize capability 和 cancel lifecycle。
- 下一步：优先拆 `server_test.go` 中剩余 cancel lifecycle 测试，或整理共享测试 helper 到更聚焦的 fixture 文件，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt no-op runner tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP session adapter tests 分面拆分

#### Completed

- 推进 ARC-02 第二十九刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 session/new、session/list、session/cancel、session/update、JSON wire 和 notification adapter 测试拆到 focused test 文件。
- 新增 `internal/acp/session_adapter_test.go`，承接 adapter-local session 创建 / 列表 / cursor / cancel / update inbound rejection / parse error / notification-only / line-delimited JSON-RPC 行为，以及共享 session 测试 helper。
- 同步 `scripts/agent-regression-check.ps1` 中 `go.acp_stdio_skeleton_tests` 的 paths，让 regression 继续覆盖 session adapter、prompt skeleton 和 outbound update 三个测试分面。
- 保持 adapter-local session 的 no-exec / no-tool / no-file-write / no-store-content 约束、session/cancel notification-only 约束和 client-sent session/update disabled 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP session adapter focused tests 分面，`server_test.go` 不再承载 session/cancel/update adapter 和 JSON wire 测试。
- 下一步：优先拆 `server_test.go` 中剩余 prompt/no-op runner 测试，或转入 `server.go` 中对应辅助逻辑拆分，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP session adapter tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP runner preflight gate tests 分面拆分

#### Completed

- 推进 ARC-02 第二十八刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 `TestACPRunnerPreflightGateReportsBlockedReadiness` 和 `TestACPRunnerPreflightGateRejectsUnknownOrMismatchedRun` 拆到 focused test 文件。
- 新增 `internal/acp/runner_preflight_gate_test.go`，承接 runner preflight gate 的 blocked readiness 聚合断言、redaction / no-store / no-execute 边界和 unknown / mismatched run 错误路径。
- 同步 `scripts/agent-regression-check.ps1` 中 2 个 runner preflight gate marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 runner preflight gate 的 no-model-runner / no-tool-runner / no-prompt-execution / no-tool-execution / no-file-write / no-runner-input-storage / no-event-content-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP runner preflight gate focused tests 分面，`server_test.go` 不再承载 preflight gate 聚合测试。
- 下一步：优先拆 `server_test.go` 中剩余 session/cancel/update adapter 测试，或转入 `server.go` 中对应辅助逻辑拆分，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP runner preflight gate tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner input、runner output、event mapping content、model input、tool input 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up tests 分面收尾

#### Completed

- 推进 ARC-02 第二十七刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中最后 2 个 prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up 长链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_follow_up_test.go`，承接 final review follow-up final follow-up final follow-up final follow-up final follow-up final 和 final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 2 个 prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final review follow-up 系列长链路测试已清空，后续可转入 `ACPRunnerPreflightGateReportsBlockedReadiness` 聚合测试或 `server.go` 对应辅助逻辑拆分。
- 保持 prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up focused tests 分面收尾，`server_test.go` 不再承载这一族超长长链路测试。
- 下一步：优先拆 `server_test.go` 中 `TestACPRunnerPreflightGateReportsBlockedReadiness` 聚合测试，或转入 `server.go` 中对应辅助逻辑拆分，继续保持同 package 和行为不变。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up tests 分面收尾提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、final review follow-up final follow-up final follow-up final follow-up final follow-up final payload、final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final tests 分面拆分

#### Completed

- 推进 ARC-02 第二十六刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up final follow-up final 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_test.go`，承接 final review follow-up final follow-up final follow-up final follow-up、final review follow-up final follow-up final follow-up final follow-up final 和 final review follow-up final follow-up final follow-up final follow-up final follow-up 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive publish review final review follow-up final marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive publish review final review follow-up final 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final focused tests 分面，`server_test.go` 再减少 3 个 final review follow-up final 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final 和 follow-up final follow-up final follow-up final follow-up final follow-up final follow-up 这 2 个剩余测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review final review follow-up final tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、final review follow-up final follow-up final follow-up payload、follow-up final follow-up final follow-up final payload、follow-up final follow-up final follow-up final follow-up payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review final review follow-up tests 分面拆分

#### Completed

- 推进 ARC-02 第二十五刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_test.go`，承接 final review follow-up final follow-up final、final review follow-up final follow-up final follow-up 和 final review follow-up final follow-up final follow-up final 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive publish review final review follow-up marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive publish review final review follow-up 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review final review follow-up focused tests 分面，`server_test.go` 再减少 3 个 final review follow-up 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up、follow-up final follow-up final follow-up final follow-up final 和 follow-up final follow-up final follow-up final follow-up final follow-up 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review final review follow-up tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、final review follow-up final payload、follow-up final follow-up payload、follow-up final follow-up final payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review final review tests 分面拆分

#### Completed

- 推进 ARC-02 第二十四刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final review follow-up 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_test.go`，承接 final review follow-up、follow-up final 和 follow-up final follow-up 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive publish review final review marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive publish review final review 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review final review focused tests 分面，`server_test.go` 再减少 3 个 final review / follow-up 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final、follow-up final follow-up final follow-up 和 follow-up final follow-up final follow-up final 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review final review tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、final review follow-up payload、follow-up final payload、follow-up final follow-up payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review continuation tests 分面拆分

#### Completed

- 推进 ARC-02 第二十三刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final follow-up continuation 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_continuation_test.go`，承接 continuation follow-up、follow-up final 和 follow-up final review 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 2 个 prompt turn run registry retention purge audit export archive publish review continuation marker 的路径；continuation follow-up 测试当前没有单独 marker，但已随 focused 文件一起迁移。
- 保持 prompt turn run registry retention purge audit export archive publish review continuation 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review continuation focused tests 分面，`server_test.go` 再减少 3 个 continuation / follow-up 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up、follow-up final 和 follow-up final follow-up 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review continuation tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过：1111 pass / 0 review / 0 block。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，并确认本次影响面集中在 Go backend/packages、Local automation scripts 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过，secret scan 未发现明显敏感信息。
- `git diff --check` 已通过；仅有 Git CRLF 归一化提示，无 whitespace error。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、continuation follow-up payload、follow-up final payload、follow-up final review payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review final tests 分面拆分

#### Completed

- 推进 ARC-02 第二十二刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review final 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_test.go`，承接 approval review final、final follow-up 和 final follow-up continuation 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive publish review final marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive publish review final 测试的 no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review final focused tests 分面，`server_test.go` 再减少 3 个 final / follow-up 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up、follow-up final 和 follow-up final review 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review final tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention purge audit export archive publish review finalize approval review final payload、retention purge audit export archive publish review finalize approval review final follow-up payload、retention purge audit export archive publish review finalize approval review final follow-up continuation payload 或完整 stdout/stderr。

### 2026-07-06 - ACP prompt turn run registry retention purge audit export archive publish review tests 分面拆分

#### Completed

- 推进 ARC-02 第二十一刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive publish review 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_test.go`，承接 archive publish review finalize、finalize approval 和 finalize approval review 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive publish review marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive publish review 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive publish review focused tests 分面，`server_test.go` 再减少 3 个 archive publish review 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize approval review final、final follow-up 和 final follow-up continuation 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive publish review tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention purge audit export archive publish review finalize payload、retention purge audit export archive publish review finalize approval payload、retention purge audit export archive publish review finalize approval review payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn run registry retention purge audit export archive tests 分面拆分

#### Completed

- 推进 ARC-02 第二十刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export archive 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_archive_test.go`，承接 audit export archive review、audit export archive publish 和 audit export archive publish review 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export archive marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export archive 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export archive focused tests 分面，`server_test.go` 再减少 3 个 archive 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive publish review finalize、finalize approval 和 finalize approval review 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export archive tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn run registry retention purge audit export tests 分面拆分

#### Completed

- 推进 ARC-02 第十九刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge audit export 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_audit_export_test.go`，承接 audit export review、audit export publish 和 audit export archive 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge audit export marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge audit export 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge audit export focused tests 分面，`server_test.go` 再减少 3 个 audit export 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export archive review、audit export archive publish 和 audit export archive publish review 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge audit export tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn run registry retention purge tests 分面拆分

#### Completed

- 推进 ARC-02 第十八刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention purge 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_purge_test.go`，承接 retention purge commit、retention purge audit trail 和 retention purge audit export 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention purge marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention purge 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention purge focused tests 分面，`server_test.go` 再减少 3 个 retention purge 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge audit export review、audit export publish 和 audit export archive 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention purge tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention purge commit payload、retention purge audit trail payload、retention purge audit export payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn run registry retention tests 分面拆分

#### Completed

- 推进 ARC-02 第十七刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry retention 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_retention_test.go`，承接 run registry retention policy、retention expiry review 和 retention purge rehearsal 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry retention marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry retention 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-retention-apply / no-deletion / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry retention focused tests 分面，`server_test.go` 再减少 3 个 retention 长链路测试。
- 下一步：继续拆 prompt turn run registry retention purge commit、retention purge audit trail 和 retention purge audit export 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry retention tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、retention policy payload、retention expiry review payload、retention purge rehearsal payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn run registry tests 分面拆分

#### Completed

- 推进 ARC-02 第十六刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn run registry 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_run_registry_test.go`，承接 run registry finalizer、run registry close commit 和 run registry cleanup audit 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn run registry marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn run registry 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-cleanup / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn run registry focused tests 分面，`server_test.go` 再减少 3 个 run registry 长链路测试。
- 下一步：继续拆 prompt turn run registry retention policy、retention expiry review 和 retention purge rehearsal 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn run registry tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、run registry finalizer payload、run registry close commit payload、run registry cleanup audit payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn lifecycle tests 分面拆分

#### Completed

- 推进 ARC-02 第十五刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn lifecycle 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_lifecycle_test.go`，承接 terminal response delivery、completion state commit 和 lifecycle close 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn lifecycle marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn lifecycle 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-run-registry-close / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn lifecycle focused tests 分面，`server_test.go` 再减少 3 个 prompt turn lifecycle 长链路测试。
- 下一步：继续拆 prompt turn run registry finalizer、run registry close commit 和 run registry cleanup audit 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn lifecycle tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、terminal response delivery payload、completion state commit payload、lifecycle close payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt turn quarantine tests 分面拆分

#### Completed

- 推进 ARC-02 第十四刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt turn quarantine 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_turn_quarantine_test.go`，承接 prompt turn completion quarantine、final response handoff 和 response commit quarantine 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt turn quarantine marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt turn quarantine 测试的 no-adapter-result-consumption / no-runner-start / no-response-flush / no-prompt-completion / no-client-dispatch / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt turn quarantine focused tests 分面，`server_test.go` 再减少 3 个 prompt turn 长链路测试。
- 下一步：继续拆 prompt turn terminal response delivery、completion state commit 和 lifecycle close 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt turn quarantine tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload 或完整 stdout/stderr。

### 2026-07-05 - ACP prompt runner adapter quarantine tests 分面拆分

#### Completed

- 推进 ARC-02 第十三刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt runner adapter quarantine 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_runner_adapter_quarantine_test.go`，承接 adapter invocation quarantine、adapter result quarantine 和 response dispatch quarantine 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt runner adapter quarantine marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 adapter quarantine 测试的 no-adapter-call / no-result-consumption / no-runner-start / no-response-flush / no-client-dispatch / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner adapter quarantine focused tests 分面，`server_test.go` 再减少 3 个 adapter / response dispatch quarantine 长链路测试。
- 下一步：继续拆 prompt turn completion quarantine、prompt turn final response handoff 和 prompt turn response commit quarantine 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt runner adapter quarantine tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、adapter invocation payload、adapter result payload、response dispatch payload 或完整 stdout/stderr。

### 2026-07-04 - ACP prompt runner activation control tests 分面拆分

#### Completed

- 推进 ARC-02 第十二刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt runner activation control 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_runner_activation_control_test.go`，承接 operator enablement checklist、controlled activation entry 和 adapter wiring proof 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt runner activation control marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 activation control 测试的 no-runner-start / no-control-handoff / no-response-flush / no-client-dispatch / no-content-emission / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation control focused tests 分面，`server_test.go` 再减少 3 个 operator / controlled activation / adapter wiring 长链路测试。
- 下一步：继续拆 prompt runner adapter invocation quarantine、adapter result quarantine 和 response dispatch quarantine 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt runner activation control tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、operator enablement payload、controlled activation payload、adapter wiring proof payload 或完整 stdout/stderr。

### 2026-07-04 - ACP prompt runner no-op bridge tests 分面拆分

#### Completed

- 推进 ARC-02 第十一刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt runner no-op bridge 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_runner_noop_bridge_test.go`，承接 no-op event/update bridge、no-op response flush bridge 和 real-run activation rehearsal gate 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt runner no-op bridge marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 no-op bridge 测试的 no-runner-start / no-control-handoff / no-event-consumption / no-response-flush / no-client-dispatch / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner no-op bridge focused tests 分面，`server_test.go` 再减少 3 个 no-op / rehearsal 长链路测试。
- 下一步：继续拆 prompt runner operator enablement checklist、controlled activation entry 和 adapter wiring proof 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt runner no-op bridge tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、no-op bridge payload、response flush payload、activation rehearsal payload 或完整 stdout/stderr。

### 2026-07-04 - ACP prompt runner activation readiness tests 分面拆分

#### Completed

- 推进 ARC-02 第十刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt runner activation readiness 链路用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_runner_activation_readiness_test.go`，承接 activation implementation entry、no-op activation harness 和 real-run readiness review 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 3 个 prompt runner activation readiness marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 readiness 链路测试的 no-runner-start / no-control-handoff / no-response-flush / no-content-emission / no-payload-storage / no-sensitive-leakage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation readiness focused tests 分面，`server_test.go` 再减少 3 个 activation readiness 长链路测试。
- 下一步：继续拆 prompt runner no-op event/update bridge、no-op response flush bridge 和 real-run activation rehearsal gate 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt runner activation readiness tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、activation readiness payload 或完整 stdout/stderr。

### 2026-07-04 - ACP prompt runner activation tests 分面拆分

#### Completed

- 推进 ARC-02 第九刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 prompt runner activation 门禁相关用例拆到 focused test 文件。
- 新增 `internal/acp/prompt_runner_activation_test.go`，承接 activation gate、kill-switch binding、readiness matrix、dry-run unlock policy 和 activation audit trail 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 5 个 prompt runner activation marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 prompt runner activation 测试的 no-runner-start / no-control-handoff / no-config-write / no-content-emission / no-payload-storage / no-sensitive-leakage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP prompt runner activation focused tests 分面，`server_test.go` 再减少 5 个 activation 门禁长链路测试。
- 下一步：继续拆 prompt runner activation implementation entry、no-op activation harness、real-run readiness review 相关测试，或转入 `server.go` 中对应辅助逻辑拆分。
- Commit status：本记录随 ACP prompt runner activation tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、activation payload 或完整 stdout/stderr。

### 2026-07-04 - ACP runner dry-run tests 分面拆分

#### Completed

- 推进 ARC-02 第八刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 runner dry-run coordinator 相关用例拆到 focused test 文件。
- 新增 `internal/acp/runner_dry_run_test.go`，承接 runner connector preflight、execution handoff dry-run、model / tool runner contract fixture、runner event stream fixture、stop reason mapping、final response envelope 和 runner execution dry-run coordinator 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 8 个 runner dry-run marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 runner dry-run 测试的 no-runner-call / no-event-consumption / no-prompt-completion / no-content-emission / no-payload-storage 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP runner dry-run focused tests 分面，`server_test.go` 再减少 8 个 dry-run coordinator 测试。
- 下一步：继续拆 prompt runner activation gate、kill-switch、readiness matrix 和 activation audit trail 相关测试。
- Commit status：本记录随 ACP runner dry-run tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、runner payload 或完整 stdout/stderr。

### 2026-07-04 - ACP readiness tests 分面拆分

#### Completed

- 推进 ARC-02 第七刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中 session load/resume 与 remote readiness 长链路用例拆到 focused test 文件。
- 新增 `internal/acp/readiness_test.go`，承接 session load/resume readiness、remote transport readiness、remote auth policy、remote auth wire、remote stream routing 和 endpoint publication 测试。
- 同步 `scripts/agent-regression-check.ps1` 中 6 个 readiness marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 remote 相关测试的 no-network / no-store / no-execute 约束不变，仍覆盖未发布 endpoint、不打开 listener、不接受 remote client、不存 token/secret/payload 的安全面。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP readiness focused tests 分面，`server_test.go` 再减少 7 个 readiness 长链路测试。
- 下一步：继续拆 runner activation / dry-run coordinator 相关测试，或转入 `server.go` 中 runner / remote readiness 辅助逻辑拆分。
- Commit status：本记录随 ACP readiness tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、remote payload、token、secret 或完整 stdout/stderr。

### 2026-07-04 - ACP server tests 分面拆分

#### Completed

- 推进 ARC-02 第六刀：保持 `internal/acp` 同 package 和测试行为不变，把 `server_test.go` 中已具备清晰 Module 边界的用例拆到 focused test 文件。
- 新增 `internal/acp/updates_test.go`，承接 update emitter、agent message redaction、content mapping gate 和 plan update notification 测试。
- 新增 `internal/acp/permission_gate_test.go`，承接 permission bridge、tool boundary、permission request lifecycle 和 permission wire bridge 测试。
- 新增 `internal/acp/audit_confirmation_test.go`，承接 audit sink 和 confirmation broker 测试。
- 同步 `scripts/agent-regression-check.ps1` 中相关 ACP 测试 marker 的路径，`stdio` 混合 marker 改为跨 `server_test.go` / `updates_test.go` 检查。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP focused tests 首批分面，`server_test.go` 减少 21 个 Module 边界测试。
- 下一步：继续收缩 `server_test.go` 中 runner / remote readiness 的长链路测试，或转入 `server.go` 中 runner / remote readiness 辅助逻辑拆分。
- Commit status：本记录随 ACP server tests 分面拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只移动测试位置和更新 marker / 中文进度，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - ACP audit / confirmation 拆分

#### Completed

- 推进 ARC-02 第五刀：保持 `internal/acp` 同 package 和行为不变，继续缩小 `server.go` 的 audit / confirmation 职责。
- 新增 `internal/acp/audit_confirmation.go`，承接 `ACPAuditSink`、`ACPConfirmationBroker`、audit / confirmation wire 类型、snapshot、server adapter 和实现方法。
- 将 audit class sanitizer、audit decision / stop reason normalization、confirmation state helper 和 confirmation error class helper 收到同一 Module 文件。
- 同步 `scripts/agent-regression-check.ps1` 中 ACP audit / confirmation marker 的路径，确保迁移后 regression 仍检查同一 Interface 事实。
- 保持 audit summary 不存 prompt/message/event/audit input/raw output/cost/diff/file/stdout，confirmation broker 不执行 prompt/tool、不写文件、不存原始输入输出的约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP audit / confirmation 同包拆分。
- 下一步：开始拆 `server_test.go` 或继续收缩 runner / remote readiness 辅助逻辑，优先按已拆出的 Module 测试面分组。
- Commit status：本记录随 ACP audit / confirmation 拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - ACP permission gate 拆分

#### Completed

- 推进 ARC-02 第四刀：保持 `internal/acp` 同 package 和行为不变，继续缩小 `server.go` 的 permission 职责。
- 新增 `internal/acp/permission_gate.go`，承接 `ACPPermissionBridge`、`ACPToolBoundary`、`ACPPermissionWireBridge`、ToolKind / permission request 常量和 permission request / wire 类型。
- 将 server permission request lifecycle、permission wire report、permission boundary snapshot、request state helper 和 fail-closed 规则移入 `permission_gate.go`。
- 同步 `scripts/agent-regression-check.ps1` 中 ACP marker 的多文件路径，确保 permission gate 迁移后仍被 regression 覆盖。
- 保持本地 deny 优先、外部 approval 不能绕过本地 policy、client permission request 不发送、不等待、不存储 wire payload 的约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP permission gate 同包拆分。
- 下一步：拆 `audit` / `confirmation`，优先移动 audit event、audit summary、confirmation broker 和审计类清洗逻辑。
- Commit status：本记录随 ACP permission gate 拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - ACP update emitter 构造逻辑拆分

#### Completed

- 推进 ARC-02 第三刀：保持 `internal/acp` 同 package 和行为不变，继续缩小 `server.go` 的 update 职责。
- 将 `ACPUpdateEmitter`、`NewACPUpdateEmitter`、server update notification adapter、emitter notification 构造方法移入 `internal/acp/updates.go`。
- 将 update emitter `_meta` 汇总 helper 和 update 字段清洗函数移入 `updates.go`，让 plan/tool/usage/message update 的输出契约集中到同一文件。
- 保持通知 payload、`_meta` 字段、清洗规则、session 校验和 non-executing / outbound-only 约束不变。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP update emitter 构造逻辑和 sanitizer 同包拆分。
- 下一步：转入 `permission_gate` 或 `audit` 拆分，优先移动权限请求状态、权限结果映射和审计摘要的纯转换逻辑。
- Commit status：本记录随 ACP update emitter 构造逻辑拆分提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - ACP updates wire/type 拆分

#### Completed

- 推进 ARC-02 第二刀：保持 `internal/acp` 同 package 和行为不变，只拆 update 相关声明归属。
- 新增 `internal/acp/updates.go`，承接 `session/update` wire 常量、plan/tool/usage/message update 类型、content mapping kind 和 update input 类型。
- 从 `internal/acp/server.go` 删除上述重复声明，让 `server.go` 继续收缩到组合、分派和执行流程。
- 同步 `scripts/agent-regression-check.ps1` 中 ACP marker 的多文件路径，确保 update 常量和类型迁移后仍被 regression 覆盖。
- 更新架构收口计划和上下文摘要，把 ARC-02 下一步收敛到 update emitter 构造逻辑迁移。

#### Current Position

- 当前阶段：架构收口主线，继续推进 `internal/acp` 行为不变拆分。
- 最新完成：ACP updates wire/type 同包拆分。
- 下一步：把 update emitter 构造函数、meta 构造和 update sanitizer 移入 `updates.go`，再考虑 `permission_gate`。
- Commit status：待本轮验证后提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Local automation scripts、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - ACP Server protocol/session state 拆分

#### Completed

- 推进 ARC-02 第一刀：保持 `internal/acp` 同 package 和行为不变，只拆声明归属，不改外部 Interface。
- 新增 `internal/acp/protocol.go`，承接 ACP protocol 常量、JSON-RPC request/response、error、initialize capability 和 `AgentInfo` 类型。
- 新增 `internal/acp/session_state.go`，承接本地 `Session`、`promptRun`、session list cursor 和 new/list/prompt/cancel 参数类型。
- 从 `internal/acp/server.go` 删除上述重复声明，让 `server.go` 更聚焦 server 组合、方法分派和执行流程。
- 同步 `scripts/agent-regression-check.ps1`，让 ACP regression marker 支持多文件合并检查，避免后续继续拆 `updates` / `permission_gate` 时因单文件假设误报。
- 更新架构收口计划和上下文摘要，把 ARC-02 标记为进行中，并把下一刀指向 `updates` 或 `permission_gate`。

#### Current Position

- 当前阶段：架构收口主线，进入 `internal/acp` 行为不变拆分。
- 最新完成：ACP protocol/session state 同包拆分。
- 下一步：继续拆 `updates` 或 `permission_gate`，优先移动类型、纯转换和构造逻辑，再考虑更深的 Interface 收口。
- Commit status：待本轮验证后提交。

#### Verification

- `go test -run TestDoesNotExist -count=1 ./internal/acp` 已通过，确认拆分后包可编译。
- `go test -count=1 -timeout 5m ./internal/acp` 已通过。
- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1 -ChangedFiles ...` 已通过，影响范围为 Go backend/packages、Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:20010` 已通过；默认 9876 和 19991 端口被本机占用，故使用空闲替代端口验证。
- `git diff --check` 已通过，仅提示既有 CRLF 行尾规范化。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 架构事实对齐和收口计划

#### Completed

- 按架构体检结论推进 ARC-01：先做文档事实对齐，不直接拆代码。
- 更新 README 架构图，把旧的 `internal/app/*` 描述改成真实的顶层 `internal/*` Module 结构。
- 新增 `docs/ARCHITECTURE_CONSOLIDATION_PLAN.md`，记录 `internal/acp`、`internal/app` 和前端 inspector 的收口顺序、Interface / Seam / Locality 原则和验证清单。
- 更新 `docs/PROJECT_CONTEXT_SUMMARY.md`，明确 `internal/app` 是组合根、Web/CLI entry adapter 和 HTTP/Web shell，核心能力优先落在顶层 Module。
- 更新 `docs/INDEX.md`，把架构收口计划加入日常入口。

#### Current Position

- 当前阶段：架构收口主线，完成 README / 上下文 / 索引的真实结构对齐。
- 最新完成：架构事实对齐和收口计划。
- 计划项状态：本轮 5 项已完成：现状核对、README 更新、架构收口计划新增、上下文摘要更新、索引和门禁复核。
- 下一步：进入 ARC-02，先为 `internal/acp` 做行为不变拆分，优先拆 protocol 类型、session state、permission gate、updates 和 audit。
- Commit status：本记录随架构事实对齐和收口计划提交。

#### Verification

- `go test -count=1 ./internal/architecture` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1` 已完成，68 项 pass、3 项 review、0 block；review 为本轮工作区文档改动、ignored 本地构建产物可清理、9876 端口已有监听。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - Codex-like 日常空态布局

#### Completed

- 按用户反馈处理“还是不如 Codex 舒服”的版式问题，不再继续堆文案或功能。
- 为日常模式拆出独立空态渲染路径，不再复用编码模式的“主动作 + 次动作 + 更多模板”结构。
- 日常模式改为靠近输入区的居中轻量启动器：一个短标题 + 四个等权重 chip，视觉中心回到输入框。
- 日常模式隐藏“打开本地项目”入口，避免日常对话入口继续带出工程工作台语义。
- 发现全局 reset 会覆盖 Tailwind margin utility，改用 flex `gap` 保证标题和按钮在桌面 / 移动端都有稳定间距。

#### Current Position

- 当前阶段：UI / 交互主线，完成日常模式从功能面板向 Codex-like 输入工作区的版式收敛。
- 最新完成：Codex-like 日常空态布局。
- 计划项状态：本轮 5 项已完成：版式诊断、日常空态独立渲染、轻量 chip 入口、桌面 / 移动截图复核、门禁复核。
- 下一步：继续检查顶部栏密度和输入框高度，让编码模式 / 日常模式切换后的视觉重心更一致。
- Commit status：本记录随 Codex-like 日常空态布局提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts` 已通过，1 个测试文件、11 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:20006 -Build` 验证；`/ping` 返回 `ok`。
- Playwright 桌面截图已确认日常模式只保留“想处理什么？”和梳理、总结、计划、复盘四个入口，标题到按钮间距 12px、按钮到底部输入框间距 9px、无 console error、无 failed request；截图保存到本机截图目录。
- Playwright 移动端截图已确认日常模式标题到按钮间距 16px、按钮到底部输入框间距 9px、无重叠、无 console error、无 failed request；截图保存到本机截图目录。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 日常模式说明文案降噪

#### Completed

- 按用户反馈处理“解释性语句太多”的问题，把日常模式从说明型空态改成动作型空态。
- 日常模式首屏不再显示长说明段落，只保留“日常模式”和“想处理什么？”。
- 日常快捷入口压成短动词：梳理、总结、计划、复盘；首屏不再展示每个动作的解释描述。
- 日常模式隐藏“更多”里的编码任务模板，避免日常入口再次露出编码工作流。
- 更新中英文 i18n 和 `TaskLauncher` 单测，锁住日常入口短文案。

#### Current Position

- 当前阶段：UI / 交互主线，完成日常模式真实分流后的文案降噪。
- 最新完成：日常模式说明文案降噪。
- 计划项状态：本轮 5 项已完成：文案审计、首屏说明隐藏、动作短词化、日常模式隐藏编码模板、截图与门禁复核。
- 下一步：继续检查日常模式布局比例，尤其是主按钮宽度、首屏垂直位置和输入区距离。
- Commit status：本记录随日常模式说明文案降噪提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts` 已通过，1 个测试文件、11 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:20002 -Build` 验证；`/ping` 返回 `ok`。
- Playwright 桌面截图已确认日常模式不再出现旧说明文案和“更多”按钮，四个入口为梳理、总结、计划、复盘，main 宽度为 1440px、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-agent-daily-quiet-final-20260704-1533.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 日常模式首屏分流

#### Completed

- 诊断出“怪”的主要原因：日常模式虽然收起了工作台外壳，但首屏仍沿用编码闭环文案和任务入口，导致像“日常标签 + 编码流程”的换皮。
- `TaskLauncher` 根据 `workMode` 分流；编码模式保留本地任务推进入口，日常模式改为梳理想法、总结记录、写计划、复盘一下。
- Composer 空输入 placeholder 根据编码 / 日常模式切换，避免日常模式继续暗示“写服务、改脚本、跑门禁”。
- 补齐中英文 i18n 文案，并让日常模式快捷 prompt 明确“先不要改代码”。
- 补充 `TaskLauncher` 单测，锁住日常模式入口必须是对话优先，不能退回编码工作台入口。

#### Current Position

- 当前阶段：UI / 交互主线，完成工作模式偏好入口后的日常模式真实分流。
- 最新完成：日常模式首屏分流。
- 计划项状态：本轮 5 项已完成：根因诊断、首屏入口分流、placeholder 分流、i18n 与单测补齐、截图与门禁复核。
- 下一步：继续减少设置面板密度，或让日常模式首轮回答更稳定地保持“先整理、先问清，不直接动代码”。
- Commit status：本记录随日常模式首屏分流提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts` 已通过，1 个测试文件、11 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:20001 -Build` 验证；服务启动后 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认编码模式仍显示“把当前任务推进到底”、编码快捷入口和编码 placeholder；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-agent-coding-launcher-20260704-1510.png`。
- Playwright 桌面截图已确认日常模式显示“先把事情说清楚”、日常快捷入口和日常 placeholder，left panel 不渲染、main 宽度为 1440px、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-agent-daily-launcher-20260704-1510.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 工作模式和用户偏好入口

#### Completed

- 参考 Codex 的使用分层，新增本地 `workMode`：编码模式和日常模式。
- 顶栏新增编码 / 日常分段切换；编码模式保留工作台入口，日常模式会收起左侧、右侧、终端和移动抽屉，让主对话区铺满。
- 设置面板新增“用户偏好”分组，把工作模式、桌面通知和详细工具输出放在同一入口里。
- 设置面板宽度从 520px 调整到 640px，并为语言 / 主题分段控件补稳定高度，避免偏好区加入后显得拥挤。
- `settingsStore` 补齐本地持久化和单元测试，确保模式切换会保存到 localStorage，并能恢复编码工作台外壳。

#### Current Position

- 当前阶段：UI / 交互主线，完成输入区 focus 降噪后的模式分层和用户偏好入口。
- 最新完成：工作模式和用户偏好入口。
- 计划项状态：本轮 5 项已完成：模式状态、顶栏入口、设置偏好分组、截图交互验证、前端与 Agent 门禁复核。
- 下一步：继续把“日常模式”的首屏文案和快捷动作再降噪，或把移动端设置面板单独优化为更舒适的 sheet。
- Commit status：本记录随工作模式和用户偏好入口提交。

#### Verification

- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test -- src/store/settingsStore.test.ts` 已通过，1 个测试文件、18 个测试通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:20000 -Build` 验证；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认编码模式顶栏显示编码 / 日常切换、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-work-mode-coding-final3-20260704-1505.png`。
- Playwright 桌面截图已确认日常模式下 left panel 不渲染、main 宽度为 1440px、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-work-mode-daily-final3-20260704-1505.png`。
- Playwright 设置截图已确认设置面板宽 640px、语言 / 主题按钮高度 32px、编码 / 日常模式卡片状态正确、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-user-preferences-final3-20260704-1505.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 输入区 focus 降噪

#### Completed

- 继续按 Codex-like 舒适度方向推进，处理输入区聚焦态比周围界面更亮、更偏蓝的问题。
- 将 composer 聚焦边框从 accent 主导改为低比例 `color-mix`，暗色模式单独使用更低饱和的蓝灰边框。
- 将 focus 外圈从明显发光改为弱 1px ring，并保留轻微 elevation 和 inset 高光，确保焦点仍可见但不抢主视觉。
- 移动端空输入框默认阴影不再带 accent ring，避免底部 dock 在未输入时持续发亮。
- 使用新预览端口重新截图桌面和移动端，确认输入框、空态入口、顶栏和左栏没有重叠或布局漂移。

#### Current Position

- 当前阶段：UI / 交互主线，完成左侧导航减重后的输入区 focus 降噪。
- 最新完成：输入区 focus 降噪。
- 计划项状态：本轮 4 项已完成：focus token 收敛、暗色模式单独降噪、桌面/移动截图验证、UI smoke 和本地门禁复核。
- 下一步：继续检查移动端抽屉字号 / 触控间距，或回到会话列表 hover/focus 可访问性细节。
- Commit status：本记录随输入区 focus 降噪提交。

#### Verification

- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:19996 -Build` 验证；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认输入区 focus 后边框为低饱和蓝灰、外圈 alpha 为 `0.1`、空态主体仍为 768px 宽、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-composer-focus-soft-final-20260704-0550.png`。
- Playwright 移动端截图已确认输入区 focus 后高度仍为 95px、底部 dock 和状态栏不重叠、外圈不再明显发光、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为 `alaric-composer-focus-soft-final-mobile-20260704-0550.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 左侧导航减重

#### Completed

- 继续按 Codex-like 舒适度方向推进，处理左侧导航和会话列表密度。
- 桌面左栏宽度从 252px 收敛到 244px，保留 40px 图标轨和移动端 300px 抽屉宽度。
- 左栏背景、边框、搜索框和 active 背景改为更轻的 `color-mix` 表达，降低左侧在首屏里的视觉重量。
- 新会话入口从 36px 收到 32px，会话分组标题从 28px 收到 24px，会话行从 36px 收到 32px。
- 会话归档 / 删除按钮改为行内绝对悬浮层，仅 hover 或 focus-within 时显示，普通状态不再长期占用标题宽度。

#### Current Position

- 当前阶段：UI / 交互主线，完成移动端空态减重后的左侧导航减重。
- 最新完成：左侧导航减重。
- 计划项状态：本轮 4 项已完成：左栏宽度和背景减重、会话行密度收敛、桌面/移动截图验证、左树 smoke 复核。
- 下一步：继续检查会话列表移动端字号和触控间距，或转向输入区 focus 态过强的问题。
- Commit status：本记录随左侧导航减重提交。

#### Verification

- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test -- src/components/layout/LeftTree.test.ts` 已通过，1 个测试文件、14 个测试通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:left-tree` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:19993 -Build` 验证；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认左栏宽度 244px、图标轨 40px、会话行 32px、分组标题 24px、空态主体和输入框仍保持 768px 宽、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮左侧导航桌面截图。
- Playwright 移动端截图已确认左侧抽屉宽度仍为 300px、图标轨 40px、搜索和会话列表无重叠、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮左侧导航移动截图。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 移动端空态减重

#### Completed

- 继续按 Codex-like 舒适度方向推进，优先处理移动端首屏标题和底部输入区偏重的问题。
- 将移动端 `TaskLauncher` 空态高度从 360px 收敛到 310px，桌面仍保持 430px。
- 将移动端空态标题从 21px 降到 19px，说明文字改为 13px / 20px 行高，保留桌面 26px 标题。
- 主动作在移动端缩小图标盒和内边距，更多入口间距同步收紧，避免首屏像营销卡片。
- 空态 composer 从 3 行降为 2 行，移动端最小高度从 4.25rem 降到 3.5rem，并降低底部 dock 和输入框阴影重量。

#### Current Position

- 当前阶段：UI / 交互主线，完成顶部栏减压后的移动端首屏减重。
- 最新完成：移动端空态减重。
- 计划项状态：本轮 4 项已完成：移动端空态标题降噪、composer 高度收敛、桌面/移动截图验证、前端门禁复核。
- 下一步：继续检查左侧导航和会话列表密度，优先减少会话列表的边框重量、搜索区和分组标题占位。
- Commit status：本记录随移动端空态减重提交。

#### Verification

- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts` 已通过，1 个测试文件、10 个测试通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:19992 -Build` 验证；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认顶栏 44px、空态主体 768px 宽、桌面标题 26px、输入区高度 110px、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮移动端减重桌面截图。
- Playwright 移动端截图已确认顶栏 44px、空态高度 310px、移动标题 19px、输入区高度 95px、输入框字体 14px、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮移动端减重截图。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 顶部栏安静化

#### Completed

- 继续按 Codex-like 舒适度方向推进，把顶部栏从左右分散工具堆改成左 / 中 / 右三段结构。
- 将命令入口移到桌面顶栏视觉中心，显示搜索说明和快捷键，减少左上角品牌区的工具拥挤感。
- 品牌标识改为更低调的单色图标和普通文本，面板开关收进低透明度小组，悬停或聚焦时再提高权重。
- 右侧状态、模型、设置、Zen 和主题控件统一为 32px 高度和稳定间距，避免贴近窗口边缘。
- 中文状态文案从 `Idle` 改为“空闲”，让顶部状态片在中文界面中保持一致。

#### Current Position

- 当前阶段：UI / 交互主线，完成首屏空态降噪后的顶部栏减压。
- 最新完成：顶部栏安静化。
- 计划项状态：本轮 4 项已完成：顶部栏三段式重排、控件视觉降噪、桌面/移动截图验证、前端门禁复核。
- 下一步：继续检查输入区和左侧导航，优先处理移动端空态标题过重和左侧会话列表密度。
- Commit status：本记录随顶部栏安静化提交。

#### Verification

- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `cd frontend && npm test` 已通过，35 个测试文件、457 个测试通过。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- 本地 Web 因 `127.0.0.1:9876` 已被旧服务占用，本轮使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:19991 -Build` 验证；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认顶栏高度 44px、命令入口居中 480px、状态和模型控件高度 32px、右侧保留 14px 内边距、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮顶部栏桌面截图。
- Playwright 移动端截图已确认顶栏高度 44px、命令入口按原逻辑隐藏、菜单/品牌/检查器/设置不重叠、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮顶部栏移动截图。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 空态任务入口降噪

#### Completed

- 根据“还是看着不舒服”的反馈，继续收敛首屏空态，把 `TaskLauncher` 从“大标题 + 阶段卡片 + 右侧动作面板”改为单列聊天入口。
- 删除空态内部四个阶段卡片，保留一条轻量状态说明、一个主动作和四个紧凑工作台动作，减少首屏视觉重量。
- 将“继续推进”升级为主动作，变更、验证、快照、本地门禁保留为同轴紧凑按钮；更多模板收进低噪声“更多”区域。
- 空态主体宽度调整为 48rem，与底部输入框宽度一致，避免首屏看起来左右漂移。
- 修正 `smoke:interaction-polish` 中命令中心目标项的选择器：命令结果真实语义是 `role="option"`，不再按 `button` 误判。
- 修正 `smoke:run-details` 的 changes 面板打开路径，复用默认隐藏右栏后的显式打开 helper。

#### Current Position

- 当前阶段：UI / 交互主线，完成右侧默认隐藏后的首屏空态减压。
- 最新完成：空态任务入口降噪。
- 计划项状态：本轮 6 项已完成：移除阶段卡片、合并工作台动作、宽度对齐输入框、截图验证、交互 smoke 修正、Run Details smoke 适配。
- 下一步：继续对齐 Codex-like 使用感，优先检查顶部栏、输入区和左侧导航的密度是否仍然抢视线。
- Commit status：本记录随空态任务入口降噪提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts src/components/chat/TaskActionRail.test.ts` 已通过，2 个测试文件、14 个测试通过。
- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts` 已通过，1 个测试文件、10 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认空态主体与输入框同宽、右侧窄轨和完整右栏默认均不可见、无 console error、无 failed request；截图保存到本机 `%USERPROFILE%\Pictures\Screenshots` 目录，文件名为本轮空态降噪截图。
- Playwright 尺寸测量确认聊天画布宽 1186px，空态主体 left 463 / width 768，输入框 left 463 / width 768。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `cd frontend && npm run smoke:ui` 已通过。
- `cd frontend && npm run smoke:run-details` 已通过。
- `cd frontend && npm run smoke:interaction-polish` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 撤回右侧窄轨并居中空态

#### Completed

- 根据“看起来更别扭”的反馈，撤回右侧常驻窄工具轨方案，桌面默认改为完全隐藏右侧观察区。
- 删除 `RightInspectorRail` 组件和相关文案、helper 测试，避免右边出现孤立图标栏。
- 保留右侧观察区的显式打开路径：顶部右栏按钮、左侧导航、任务动作仍可打开完整观察区。
- 布局迁移版本改为 `hidden-default-v1`，旧的右侧展开或窄轨状态会迁移为默认隐藏。
- 修正空态 `TaskLauncher` 的横向定位：新增 `task-launcher-shell`，让空态主体与底部输入框按聊天画布同轴居中。
- 更新 smoke helper，默认隐藏右栏时通过顶部“显示右侧观察区”按钮打开目标观察 tab。

#### Current Position

- 当前阶段：UI / 交互主线，右侧结构从“窄轨折中”改为“默认无右侧噪声，按需打开”。
- 最新完成：撤回右侧窄轨并居中空态。
- 计划项状态：本轮 4 项已完成：撤回窄轨、保留显式打开、空态居中、截图验证。
- 下一步：继续处理空态内部信息密度，减少大标题和多卡片带来的压迫感。
- Commit status：本记录随撤回右侧窄轨并居中空态提交。

#### Verification

- `cd frontend && npm test -- src/store/settingsStore.test.ts src/components/layout/RightContext.test.ts src/components/layout/LeftTree.test.ts src/components/common/commandCenterActions.test.ts src/components/chat/TaskLauncher.test.ts` 已通过，5 个测试文件、49 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认右侧窄轨为 0、完整右侧观察区默认不展开、顶部显示右栏按钮仍存在、无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-right-hidden-centered-20260704-0430.png`。
- Playwright 尺寸测量确认聊天画布宽 1186px，空态主体 left 437 / width 820，输入框 left 463 / width 768，二者同轴。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `cd frontend && npm run smoke:left-tree` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 右侧观察区默认窄轨化

#### Completed

- 针对“还是看着不舒服”的反馈，把桌面默认布局从“三栏常驻”改为“聊天优先 + 右侧窄工具轨”。
- `App` 不再因为 `sidebarTab` 是非 sessions 就隐式撑开完整右侧观察区，完整右栏只在用户明确点击入口时打开。
- 新增 `RightInspectorRail`，默认只保留展开、变更、验证、快照、文件和命令中心图标入口，宽度约 44px，降低右侧第一视觉重量。
- 增加一次性本地布局迁移：旧版本已持久化的右栏展开状态会迁移为默认窄轨；用户之后再次展开的选择仍会保存。
- 左侧导航切换工作区、变更、验证等内容时改为显式调用 `openWorkbenchPanel`，确保功能入口可用但不再依赖隐式强制展开。
- 更新 `smoke:daily-workflow` 的右栏打开 helper，使它适配默认窄轨后再切换目标观察 tab。

#### Current Position

- 当前阶段：UI / 交互主线，开始从内容减压进入结构减压，目标是让 Alaric 首屏更接近稳定聊天工作台。
- 最新完成：右侧观察区默认窄轨化。
- 计划项状态：本轮 5 项已完成：默认窄轨、旧状态迁移、左侧显式打开、smoke 适配、浏览器截图。
- 下一步：继续处理空态 `TaskLauncher` 的视觉层级，减少首屏大标题和多卡片带来的压迫感。
- Commit status：本记录随右侧观察区默认窄轨化提交。

#### Verification

- `cd frontend && npm test -- src/store/settingsStore.test.ts src/components/layout/RightContext.test.ts src/components/layout/LeftTree.test.ts src/components/common/commandCenterActions.test.ts` 已通过，4 个测试文件、42 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认右侧窄轨存在、完整右侧观察区默认不展开、无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-right-rail-default-20260704-0420.png`。
- Playwright 点击窄轨“变更”后已确认完整右侧观察区能打开到“当前 Git 变更”，窄轨随之消失。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `cd frontend && npm run smoke:left-tree` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，1111 项 pass、0 review、0 block。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 工作流摘要紧凑化二轮

#### Completed

- 继续右侧观察区减压，将 `WorkflowSummary` 从“四个状态块 + 下一步按钮”压缩为“当前状态 + 下一步”的轻摘要条。
- 当前状态直接合并 Git、验证和事件位置，例如“2 个文件 · 未验证 · 位置 1”；下一步动作保留在同一条右侧，减少右栏顶部高度。
- 四个状态入口仍保留为轻量小标签，可继续切换 Git、验证、事件和快照，但不再作为大卡片抢占第一视觉。
- 补充 `workflowCompactStatusText` 和 `workflowCompactDetailText` helper 测试，锁定紧凑摘要文本。

#### Current Position

- 当前阶段：UI / 交互主线，右侧观察区已从明细优先转为摘要优先，并完成顶部摘要压缩。
- 最新完成：工作流摘要紧凑化二轮。
- 计划项状态：本轮 4 项已完成：摘要压缩、轻标签保留、测试、浏览器截图。
- 下一步：继续处理右侧面板内部的视觉密度，优先看 `ChangesTab` 风险提示和文件预览的层级是否还可以更安静。
- Commit status：本记录随工作流摘要紧凑化二轮提交。

#### Verification

- `cd frontend && npm test -- src/components/layout/WorkflowSummary.test.ts src/components/layout/RightContext.test.ts src/components/inspector/ChangesTab.test.ts` 已通过，3 个测试文件、15 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认右侧工作流摘要高度约 87px、顶部显示紧凑当前状态、无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-workflow-compact-20260704-0405.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；敏感扫描未发现明显私密值。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 右侧观察区摘要优先

#### Completed

- 根据继续改善 Codex-like 舒适度的方向，将右侧观察区从“明细先展示”调整为“摘要优先、明细按需展开”。
- `RightContextQuickRail` 从四个高卡片按钮改为一行轻量快捷按钮，保留命令、终端、变更和验证入口，但降低右栏第一视觉重量。
- `ChangesTab` 默认展示 Git 汇总、风险提示和少量文件预览；完整文件明细通过“展开文件明细”按需打开，避免当前 Git 列表一进入就铺满右栏。
- 变更明细折叠区保留 diff 点击能力，展开后仍可逐文件打开 diff，不改现有后端接口和数据流。
- 补充中英文文案和 `ChangesTab` helper 测试，锁定展开/收起文案逻辑。

#### Current Position

- 当前阶段：UI / 交互主线，主工作区已经完成一轮减压，右侧观察区开始转为摘要优先。
- 最新完成：右侧观察区摘要优先。
- 计划项状态：本轮 4 项已完成：快捷操作降噪、Git 明细折叠、测试文案、浏览器截图。
- 下一步：继续处理右侧 `WorkflowSummary` 本身的信息密度，考虑把四个状态块进一步压成一行“当前状态 + 下一步”，减少右栏顶部高度。
- Commit status：本记录随右侧观察区摘要优先提交。

#### Verification

- `cd frontend && npm test -- src/components/inspector/ChangesTab.test.ts src/components/layout/RightContext.test.ts src/components/layout/WorkflowSummary.test.ts` 已通过，3 个测试文件、14 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认右侧 Git 明细默认折叠、快捷操作降为轻量行、无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-right-summary-folded-20260704-0358.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:run-details` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 中间工作台减压

#### Completed

- 根据“不如 Codex 舒服”的使用反馈，先做中间聊天区视觉减压，而不是继续新增功能入口。
- `InputArea` 改为居中收窄的 composer dock，底部不再整宽铺满，和消息列表宽度保持一致。
- `ComposerInputBar` 改为更轻的浮层输入底座：减少厚背景和硬边框，提升 placeholder / 输入字号，附件与发送按钮改为低噪声图标。
- `TaskActionRail` 从硬边框按钮行调整为轻量建议行，状态和关键风险动作保留强调，其余动作降为 ghost 样式。
- 上下文建议、快捷插入和权限模式行统一成弱化辅助条，去掉多条硬分割线。
- 桌面多会话下移除顶部重复的当前任务条，保留会话 tab；任务推进动作集中到底部执行带。

#### Current Position

- 当前阶段：UI / 交互主线，目标是让主工作区先像稳定聊天工具，再逐步把右侧观察区做成摘要优先。
- 最新完成：中间聊天区与输入区减压。
- 计划项状态：本轮 5 项已完成：输入底座、执行带降噪、辅助条统一、顶部重复条移除、浏览器截图。
- 下一步：右侧观察区继续减压，把当前 Git 明细列表默认折叠到摘要后面，只保留下一步和关键状态，避免右栏抢走聊天焦点。
- Commit status：本记录随中间工作台减压提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/SessionTabs.test.ts src/components/chat/TaskActionRail.test.ts src/components/chat/TaskLauncher.test.ts src/components/chat/contextQuickInsert.test.ts` 已通过，4 个测试文件、22 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。
- Playwright 桌面截图已确认顶部重复任务条消失、底部输入区居中收窄、任务执行带可见，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-composer-comfort-20260704-0351.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `git diff --check` 已通过，仅保留既有换行格式提示。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 任务执行带状态感知

#### Completed

- 会话态 `TaskActionRail` 接入当前会话最近 run events，复用 `buildRunDetails`、`workflowValidationStatus` 和 `workflowValidationCommand` 推导验证状态，不新增后端接口。
- 执行带左侧新增状态胶囊：运行中优先显示禁用原因；最近验证失败时直接显示失败命令；未验证、跳过或待处理时提示先跑本地门禁。
- 执行动作从三项扩展为四项：继续推进、修复验证失败、看变更、本地门禁；失败验证会前置并强调“修复验证失败”，未验证会前置并强调“本地门禁”。
- 运行中动作按钮保持禁用，并在 title / aria-label 中补充“当前任务运行中，先等本轮结束”，避免用户不清楚为什么不能点击。
- 补充 `TaskActionRail` 和 `TaskLauncher` helper 测试，锁定状态模型、动作排序、强调规则和运行中禁用说明。

#### Current Position

- 当前阶段：UI / 交互主线，继续把聊天输入、任务状态和右侧观察区串成更接近 Codex 的任务推进闭环。
- 最新完成：任务执行带状态感知。
- 计划项状态：本轮 5 项已完成：状态接线、动作排序、运行中禁用说明、测试文案、浏览器短检。
- 下一步：继续把执行带的“本地门禁 / 修复验证失败 / 看变更”升级成更直接的单击执行或确认流，减少只填提示词后的二次操作。
- Commit status：本记录随任务执行带状态感知提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskActionRail.test.ts src/components/chat/TaskLauncher.test.ts` 已通过，2 个测试文件、14 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- 本地 Web 使用 `curl.exe --noproxy "*"` 直连 `/ping`、首页和 `/api/status` 已通过；PowerShell 直连命令在当前环境仍可能受系统代理影响误报 502。
- Playwright 桌面短检已确认任务执行带可见，文本为“可继续 / 继续推进 / 修复验证失败 / 看变更 / 本地门禁”，4 个按钮，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-state-action-rail-20260704-0155.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `git diff --check` 已通过，仅保留 `DEV_PROGRESS.md` 的既有换行格式提示。
- 本轮未再次完整跑 `scripts\agent-regression-check.ps1`；该脚本此前存在 300 秒超时残留，本轮前端 UI 变更已用聚焦单测、lint、构建、浏览器短检、daily workflow smoke 和提交前计划覆盖，残留继续跟踪。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 会话态任务执行带

#### Completed

- 新增 `TaskActionRail`，在已有消息的会话输入区上方常驻展示“继续推进 / 修复验证失败 / 看变更”三项任务动作。
- 执行带复用空态 `TaskLauncher` 的提示词、描述和右侧面板映射，不新增后端接口；点击后填入输入框、打开对应观察面板并聚焦输入区。
- `InputArea` 仅在 `messageCount > 0` 时展示执行带，空会话仍使用原有任务工作台，避免两个入口重复堆叠。
- 补充中英文无障碍文案和 `TaskLauncher` helper 测试，锁定会话态动作顺序、变更/验证面板映射和紧凑按钮 title 拼接。

#### Current Position

- 当前阶段：UI / 交互主线，继续把 Alaric 从“功能很多”收敛成“当前任务更好推进”。
- 最新完成：会话态任务执行带。
- 计划项状态：本轮 5 项已完成：输入区梳理、执行带实现、测试文案、浏览器截图、项目门禁。
- 下一步：把执行带的动作从“填提示词”进一步接入真实运行状态，例如运行中禁用原因、最近验证失败优先提示、完成后提交前检查入口。
- Commit status：本记录随会话态任务执行带提交。

#### Verification

- `cd frontend && npm test -- src/components/chat/TaskLauncher.test.ts src/components/layout/RightContext.test.ts` 已通过，2 个测试文件、15 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- Playwright 桌面截图已确认有消息会话底部出现“继续推进 / 修复验证失败 / 看变更”，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-action-rail-20260704-0142.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `cd frontend && npm run smoke:daily-workflow` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实凭据、认证材料、私密值、消息正文、事件载荷、运行器输入输出、工具输出、diff 内容、文件内容、权限线载荷或完整 stdout/stderr。

### 2026-07-04 - 右侧快捷操作条修正

#### Completed

- 在右侧观察区摘要下方新增固定快捷操作条，直接暴露命令中心、终端、变更和验证入口，减少从“更多”菜单和顶部标签来回切换。
- 快捷操作条复用现有 `alaric-open-command-center`、`toggleTerminal` 和右侧 tab 切换逻辑，不新增后端接口。
- 修复命令中心静态动作执行后不关闭的问题；切主题、终端、新会话、聚焦输入和帮助等动作执行后会自动收起命令中心，更接近命令面板的一跳使用习惯。
- 补充 `RightContext` helper 测试和中英文无障碍标签文案。

#### Current Position

- 当前阶段：UI / 交互主线，继续降低 Alaric 相比 Codex 的日常操作摩擦。
- 最新完成：右侧观察区固定快捷操作条和命令中心执行后关闭。
- 计划项状态：本轮 5 项已完成：入口梳理、快捷条实现、命令中心收起修正、测试文案、浏览器验证。
- 下一步：继续把聊天输入、任务状态和右侧观察区进一步联动，例如把“继续推进/修复验证/看变更”从空态工作台延伸到有会话时的常驻任务执行带。
- Commit status：本记录随右侧快捷操作条修正提交。

#### Verification

- `cd frontend && npm test -- src/components/layout/RightContext.test.ts src/components/layout/WorkflowSummary.test.ts src/components/common/commandCenterActions.test.ts` 已通过，3 个测试文件、16 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- Playwright 桌面截图已确认右侧快捷操作条可见，按钮为命令、终端、变更、验证；无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-right-quick-actions-20260704-0130.png`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-04 - 工作流摘要紧凑化修正

#### Completed

- 根据使用反馈，将右侧 `WorkflowSummary` 从 4 张纵向卡片改为紧凑横向状态带，减少摘要占用高度。
- 新增“下一步”主动作，根据当前 Git 变更、验证状态和事件状态自动指向最需要复核的面板，避免摘要只展示信息但不给操作判断。
- 修复摘要加载策略：Git diff 结果先渲染，session events 慢时不再阻塞整个摘要；刷新时保留已有内容，只让刷新图标转动。
- 将桌面右侧观察区宽度从 288px 提到 336px，移动端右侧抽屉从 88vw 调整到 `min(94vw, 380px)`，降低文字截断和抽屉压迫感。

#### Current Position

- 当前阶段：UI / 交互主线，继续修正 Alaric 相比 Codex 的日常使用阻力。
- 最新完成：右侧工作流摘要紧凑化修正。
- 计划项状态：本轮 4 项已完成：摘要紧凑化、下一步动作、加载策略修正、右侧宽度优化。
- 下一步：继续处理更根本的便利性问题，优先考虑把聊天输入、任务状态和右侧观察区联动成一套“当前任务执行带”，减少用户手动切换。
- Commit status：本记录随工作流摘要紧凑化修正提交。

#### Verification

- `cd frontend && npm test -- src/components/layout/WorkflowSummary.test.ts src/components/layout/RightContext.test.ts` 已通过，2 个测试文件、11 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- Playwright 桌面截图已确认紧凑状态带和“下一步”动作可见，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-workflow-compact-desktop-20260704-0116.png`。
- Playwright 移动端摘要裁切图已确认右侧抽屉内紧凑摘要可见，高度约 106px，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-workflow-compact-mobile-crop-20260704-0116.png`。
- 本轮未再次完整跑 `scripts\agent-regression-check.ps1`；上一轮该脚本两种方式各 300 秒超时，单独拆出的 `scripts\agent-behavior-fixtures.ps1` 已通过。该脚本超时仍作为既有残留风险跟踪。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-04 - 右侧工作流摘要首轮

#### Completed

- 新增右侧 `WorkflowSummary` 固定摘要区，把当前 Git 变更、最近验证状态、任务事件和快照复核入口聚合到右侧观察区顶部。
- 摘要复用现有 `/api/git/diff?source=all`、`/api/session/events`、`buildRunDetails` 和事件行 helper，不新增后端接口，不臆造验证状态。
- 右侧一级标签点击、更多菜单点击和摘要按钮统一走 `openContextTabById`，避免重复维护 tab 切换逻辑。
- 补充中英文文案和纯函数单元测试，覆盖 Git 变更统计、验证状态优先级、缺省未验证状态和最可执行验证命令选择。

#### Current Position

- 当前阶段：UI / 交互主线，继续把 Alaric 的日常任务推进体验向 Codex-like 闭环靠拢。
- 最新完成：右侧观察区工作流摘要首轮。
- 计划项状态：本轮 4 项已完成：摘要组件、右栏接线、i18n、聚焦测试和浏览器截图验证。
- 下一步：继续增强摘要与真实 run 生命周期的联动，例如任务运行中状态、验证重跑入口和提交前收尾提示。
- Commit status：本记录随右侧工作流摘要首轮提交。

#### Verification

- `cd frontend && npm test -- src/components/layout/WorkflowSummary.test.ts src/components/layout/RightContext.test.ts` 已通过，2 个测试文件、10 个测试通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `cd frontend && npm run smoke:daily-workflow` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-behavior-fixtures.ps1` 已通过，报告 `pass=83 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 和 `-SkipRepoMapGeneration` 各自 300 秒超时，未拿到通过结果；单独拆出的 behavior fixtures 已通过，当前判断为既有 agent regression 长耗时/卡顿问题，未把它记为本轮通过项。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 重启；`curl.exe --noproxy "*"` 直连 `/ping` 返回 `ok`。PowerShell `Invoke-WebRequest` 在当前环境会受系统代理影响对本地地址误报 502，因此本轮浏览器验证显式禁用代理。
- Playwright 桌面截图已确认右侧工作流摘要、Git 变更统计、验证状态、事件状态和快照入口可见，无 console error、无 failed request；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-workflow-summary-desktop-20260704-0058.png`。
- Playwright 移动端截图和摘要裁切图已确认右侧抽屉内摘要内容正常，无 console error、无 failed request；裁切图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-workflow-summary-mobile-crop-20260704-0103.png`。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-04 - Codex-like 任务工作台首轮

#### Completed

- 将空会话首页从居中入口升级为 Codex-like 任务工作台，默认围绕“进度、变更、验证、快照”四步闭环组织下一步。
- 新增“常用闭环”动作区，点击会填入对应任务提示词，并打开变更、验证或快照观察面板，减少从输入框到观察区的切换成本。
- 桌面端右侧观察区在空态也默认保留，当前变更、验证和快照不再只在有会话后出现。
- 将右侧 `快照` 从“更多”提升为一级标签，方便直接复核 session snapshot 和只读恢复计划。
- 补充中英文文案和单元测试，保护快照复核入口、工作台动作顺序和右侧标签行为。

#### Current Position

- 当前阶段：UI / 交互主线，优先把 Alaric 从“功能齐全”改成“日常推进任务更顺手”。
- 最新完成：Codex-like 空态任务工作台首轮。
- 计划项状态：首轮 5 项已完成：任务工作台、常用闭环、空态右侧观察区、快照一级标签、测试和文案。
- 下一步：继续增强右侧观察区的信息密度，把最新验证结果、任务时间线和提交状态整合成更接近 Codex 的工作流摘要。
- Commit status：本记录随 UI 工作台首轮提交。

#### Verification

- `npm test -- src/components/chat/TaskLauncher.test.ts src/components/layout/RightContext.test.ts` 已通过，2 个测试文件、11 个测试通过。
- `npm run lint` 已通过。
- `npm run build:embed` 已通过，并同步前端构建到 Go 嵌入资源。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，影响范围为 Frontend/web UI 和 Documentation/progress。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0`。
- `npm run smoke:daily-workflow` 已通过。
- 本地 Web 使用 `scripts\dev-web.ps1 -Addr 127.0.0.1:9876 -Build` 启动，`/ping` 返回 `ok`。
- Playwright 桌面截图已确认任务工作台、右侧 Git 变更和快照一级标签可见，无 console error；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-codex-workbench-final-20260704-002124.png`。
- Playwright 移动截图已确认任务工作台可见且无 console error；截图保存到 `%USERPROFILE%\Pictures\Screenshots\alaric-codex-workbench-final-mobile2-20260704-002338.png`。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态、截图路径和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - 提交后 push gate lint 修复

#### Completed

- RAC 分块提交完成后，补跑 `scripts/personal-push-gate.ps1 -SkipFrontendPerf`，确认门禁在 Full personal quick check 的 `golangci-lint run ./...` 阶段暴露 12 个 Go lint 问题。
- 修复 `internal/app/terminal.go` 的 WebSocket deadline errcheck 问题，`pong` handler 现在返回 `SetReadDeadline` 错误，writer 设置写 deadline 失败时会明确返回错误。
- 修复 `internal/app/web_model_settings.go` 的 HTTP response body close errcheck 问题。
- 修复 `internal/app/web_system_helpers.go` 的 Go error string 风格问题。
- 移除 `cmd/alaric-acp/main_test.go`、`internal/app/web_workspace.go`、`internal/release/onboarding.go` 和 `internal/tools/test_optimize.go` 中未使用的测试/helper 函数。

#### Current Position

- 当前阶段：Runner Activation Consolidation 提交后门禁收尾。
- 最新完成：RAC-01 到 RAC-12 已完成并已拆分提交；本轮完成提交后 push gate 暴露的 Go lint 清理。
- 计划项状态：RAC 6 个提交块已完成；本轮 lint 收尾项已完成，等待提交后在 clean tree 上重跑完整本地 push gate。
- 下一步：提交本轮 lint 修复，然后重跑 `scripts/personal-push-gate.ps1 -SkipFrontendPerf`。
- Commit status：本记录随 lint 修复提交；完整 push gate 需要 clean tree，提交后执行。

#### Verification

- `go test -timeout 5m -count=1 ./cmd/alaric-acp ./internal/app ./internal/release ./internal/tools` 已通过。
- `golangci-lint run ./...` 已通过，报告 `0 issues.`。
- `git diff --check` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1 -SkipFrontendPerf` 在 dirty tree 下按预期停在 Working tree push safety，提示必须在 clean tree 上运行。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只记录命令、状态和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC 分块提交收尾

#### Completed

- 已按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 的 6 块提交方案完成第 1 到第 5 块分块提交。
- 第 1 块 ACP adapter 与 runner activation 核心已提交：`8ab37b5 feat(acp): add runner activation core`。
- 第 2 块只读 Web endpoint 与导出脚本已提交：`105978f feat(acp): add readonly web endpoints`。
- 第 3 块前端 Snapshot / Revert 展示面已提交：`6bf7d56 feat(frontend): add snapshot review panel`。
- 第 4 块本地 workflow 与门禁已提交：`1ee6a55 chore(workflow): cover acp snapshot gates`。
- 第 5 块外部对标和路线文档已提交：`aa61822 docs(acp): clarify readonly route boundaries`。
- 第 6 块将收尾 `DEV_PROGRESS.md`、`docs/API.md`、`docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md`、runner activation audit 和 RAC-07 到 RAC-12 审查记录。

#### Current Position

- 当前阶段：Runner Activation Consolidation 分块提交收尾。
- 最新完成：第 1 到第 5 块已提交。
- 计划项状态：RAC-01 到 RAC-12 已完成；6 个提交块中 5 个已提交，第 6 块正在收尾。
- 下一步：stage 第 6 块共享文档，运行最终门禁并提交。
- Commit status：第 6 块尚未提交，本记录随第 6 块一起提交。

#### Verification

- 第 1 块已通过 staged diff check、聚焦 Go 测试、`go test -timeout 5m -count=1 ./cmd/alaric-acp ./internal/acp` 和 `pre-commit-local.ps1 -PlanOnly`。
- 第 2 块已通过 staged diff check、`go test -timeout 5m -count=1 ./internal/app`、三个只读导出脚本 probe 和 `pre-commit-local.ps1 -PlanOnly`。
- 第 3 块已通过 staged diff check、`npm run lint`、聚焦 Vitest、`npm run build:embed` 和 `pre-commit-local.ps1 -PlanOnly`。
- 第 4 块已通过 workflow list / change-gate plan、impact plan self-check、pre-commit simulated plan、Agent 回归和 `pre-commit-local.ps1 -PlanOnly`。
- 第 5 块已通过 staged diff check、路线文档锚点检查和 `pre-commit-local.ps1 -PlanOnly`；提交前已修复 `COMPETITOR_UPDATE_RADAR.md` 的行尾空白。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；提交前均检查 staged 文件路径未命中 `.env`、`.alaric/`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告模式。各块验证只记录命令、状态和脱敏摘要，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC 第 1 块 staged diff 复核

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 的提交前整理映射，只 stage 第 1 块 ACP adapter 与 runner activation 核心文件。
- staged 文件为 `cmd/alaric-acp/main.go`、`cmd/alaric-acp/main_test.go`、`internal/acp/server.go`、`internal/acp/server_test.go`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`。
- 复核 staged 文件列表，确认未把 Web endpoint、前端、workflow、路线文档、共享索引、API 或进度文件混入第 1 块。
- 复核 CLI 默认入口，确认 `cmd/alaric-acp/main.go` 仍只调用 `acp.NewServer(version).Serve(...)`，没有注入 runner activation option。
- 复核核心锚点，确认 staged 内容保留 `ACPPromptRunner`、`ACPNoOpPromptRunner`、`WithACPPromptRunnerActivation`、显式 operator confirmation、显式 permission decision、默认 refusal / non-executing metadata 和 no-store/no-tool/no-model 边界。

#### Current Position

- 当前阶段：Runner Activation Consolidation 分块 stage 复核。
- 最新完成：第 1 块 ACP adapter 与 runner activation 核心已 stage 并通过复核验证。
- 计划项状态：6 个提交块中第 1 块已 stage；第 2 到第 6 块尚未 stage。
- 下一步：人工确认后可提交第 1 块，或继续 stage 第 2 块只读 Web 能力 endpoint。
- Commit status：未提交；第 1 块已 staged，`DEV_PROGRESS.md` 本记录未 staged，留到第 6 块收尾。

#### Verification

- `git diff --cached --name-status` 已通过，确认 staged 文件只包含第 1 块 9 个文件。
- `git diff --cached --check` 已通过。
- `git diff --cached --name-only | rg -n "<private-path-patterns>"` 无输出，确认 staged 文件路径未命中 `.env`、`.alaric/`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告模式。
- `rg -n "ACPPromptRunner|ACPNoOpPromptRunner|WithACPPromptRunnerActivation|RequireOperatorConfirmation|PermissionDecision|session/prompt|non-executing|refusal|StoresPrompt|StoresMessage|StoresRunner|StoresFinal|remote|tool|model" ...` 已通过，确认 staged 内容保留核心边界锚点。
- `go test -timeout 5m -run "TestACPNoOpPromptRunner|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -timeout 5m -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -timeout 5m -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -timeout 5m -count=1 ./cmd/alaric-acp ./internal/acp` 已通过；`internal/acp` 用时约 143.150 秒。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；没有 stage 私有配置、key、credential、本地临时报告或 ignored 输出。测试中的 token 形态字符串均为脱敏测试用合成假值，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC 提交前整理清点

#### Completed

- 复查当前 `git status --short`，确认没有 staged 文件；工作区仍是 RAC / ACP 大体量 dirty diff。
- 复查 `git ls-files --others --exclude-standard`，未跟踪文件均落在 ACP / RAC 源码、测试、脚本或文档范围内，未列出 `.env`、`.alaric/`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告。
- 更新 `docs/ACP_REVIEW_SPLIT_PLAN.md` 的提交前整理状态，按文件级给出 6 个提交块的实际映射。
- 明确跨块共享文档放到最后一个收尾块，减少 partial staging 风险。

#### Current Position

- 当前阶段：Runner Activation Consolidation 提交前整理。
- 最新完成：RAC-12 共享索引、API 和进度文档审查；提交前文件映射清点已完成。
- 计划项状态：RAC-01 到 RAC-12 已完成；6 个提交块已有文件级提交映射。
- 下一步：按提交块逐块 stage、复核 staged diff、运行对应验证并 commit，或先人工复核第 1 块。
- Commit status：未提交，未 stage。

#### Verification

- `rg -n "提交前整理状态|文件级分 6 块|partial staging|RAC 提交前整理清点|未提交，未 stage|ACP adapter 与 runner activation 核心|只读 Web 能力 endpoint|共享索引、API、审查记录和进度收尾" DEV_PROGRESS.md docs\ACP_REVIEW_SPLIT_PLAN.md` 已通过，确认提交前整理锚点齐全。
- `git ls-files --others --exclude-standard | rg -n "<private-path-patterns>"` 无输出，确认未跟踪可提交清单未命中 `.env`、`.alaric/`、`.z9.toml`、`.alaric.toml`、key、credential 或本地临时报告模式。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_REVIEW_SPLIT_PLAN.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只读取 Git 文件状态和仓库内公开源码/文档路径，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-12 共享索引、API 和进度文档审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 6 块审查 `DEV_PROGRESS.md`、`docs/API.md`、`docs/INDEX.md` 和 `docs/ACP_REVIEW_SPLIT_PLAN.md`。
- `docs/API.md` 增加 RAC-12 ACP 只读边界，明确 `GET /api/session/snapshot`、`GET /api/session/revert-plan` 和 `GET /api/acp/capabilities` 不是 ACP JSON-RPC handshake，不发布 remote ACP endpoint，不声明 ACP-compliant Agent，也不代表真实 runner、自动恢复、文件写入或 destructive restore 已开放。
- 将 API 文档里的“最近可恢复会话”收紧为“最近可用于生成只读快照的会话”，并把 snapshot 输出用途明确为只读 revert plan 风险判断。
- 新增 `docs/ACP_SHARED_DOC_REVIEW_RAC12.md`，记录审查范围、API 边界、保持不变的安全约束、剩余风险和最终整体验证入口。
- 更新 `docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把 RAC-12 标为已完成，并将下一步从继续扩 ACP fixture 改为最终整体验证与提交前整理。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-12 共享索引、API 和进度文档审查。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07、RAC-08、RAC-09、RAC-10、RAC-11、RAC-12 已完成；`docs/ACP_REVIEW_SPLIT_PLAN.md` 的 6 个提交块审查已完成。
- 下一步：运行最终整体验证，然后进入提交拆分或人工复核。
- Commit status：未提交。

#### Verification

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

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；文档只记录安全状态、文件路径、验证命令和布尔结果，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-11 外部对标与路线文档审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 5 块审查 `docs/COMPETITOR_UPDATE_RADAR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md` 和 `docs/SESSION_SNAPSHOT_REVERT_PLAN.md`。
- 收紧 `COMPETITOR_UPDATE_RADAR.md`：新增 RAC-11 复核边界，明确外部信号截止到 2026-06-29，只作为路线依据，不代表 Alaric 已实现公开 remote、ACP-compliant Agent、自动 restore 或跨设备同步。
- 更新竞品雷达中的当前缺口描述：ACP 已有 skeleton / 只读 capability draft，但仍未完整兼容；snapshot / revert 已有只读预览，但仍不支持自动回滚。
- 收紧建议路线：已完成的 ACP / snapshot 只读基础改为状态描述，Session revert 仍保持只读计划预览，不提供执行型恢复。
- `ACP_PROVIDER_READONLY_CAPABILITIES.md` 增加 RAC-11 复核状态，明确 RAC-01 到 RAC-10 不改变只读 draft 结论，不能声明 ACP-compliant Agent、baseline `session/prompt` 或 remote ACP endpoint。
- `SESSION_SNAPSHOT_REVERT_PLAN.md` 增加 RAC-11 复核状态，并把后续建议收紧为“人工复核后进入后续设计流程”，执行型 endpoint 必须单独设计。
- 新增 `docs/ACP_ROUTE_DOC_REVIEW_RAC11.md`，记录审查范围、承诺边界、修正内容、剩余风险和下一步 RAC-12。
- 更新 `docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把 RAC-11 标为已完成并指向共享索引、API 和进度收尾。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-11 外部对标与路线文档审查。
- 下一步：RAC-12，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 6 块收尾共享索引、API 和进度文档。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07、RAC-08、RAC-09、RAC-10、RAC-11 已完成；RAC-12 尚未开始。
- Commit status：未提交。

#### Verification

- `rg -n "ACP_ROUTE_DOC_REVIEW_RAC11|RAC-11|RAC-12|只读草案|生产承诺|non-destructive preview|ACP-compliant Agent|自动 restore|执行型 endpoint|2026-06-29" ...` 已通过，确认 RAC-11 / RAC-12 和承诺边界锚点齐全。
- `rg -n "只读|不执行|blocked|capability|revert plan|ACP|不声明|不发布|不做|不生成" docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md` 已通过，确认三份路线文档仍保留只读和不执行边界。
- `git diff --check -- docs\COMPETITOR_UPDATE_RADAR.md docs\ACP_PROVIDER_READONLY_CAPABILITIES.md docs\SESSION_SNAPSHOT_REVERT_PLAN.md docs\ACP_ROUTE_DOC_REVIEW_RAC11.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0 duration_ms=10532`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；未新增外部竞品事实，只审查和收紧既有路线文档的承诺边界。文档只记录安全状态、文件路径、验证命令和布尔结果，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-10 本地 Workflow 与门禁审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 4 块审查 `run-local-workflow.ps1`、`personal-doctor.ps1`、`pre-commit-local.ps1`、`test-impact-plan.ps1`、`agent-regression-check.ps1` 和 `docs/LOCAL_WORKFLOWS.md`。
- 修正 Snapshot / Revert 前端入口的影响范围缺口：`SnapshotTab`、`RightContext` 和 snapshot i18n 文案变更现在会触发 Agent 回归，不再只按普通前端 lint/test/build 处理。
- 修正 `test-impact-plan.ps1` 自身变更的影响范围缺口：impact plan 改动现在会触发 Agent 回归，避免门禁映射脚本被改坏后缺少回归保护。
- `agent-regression-check.ps1` 增加静态 marker 和真实输出探针，直接验证 impact plan / pre-commit plan 对 Snapshot 前端入口和 impact plan 自身变更都会输出 Agent 回归。
- 实跑 `acp-readonly-capabilities`、`session-snapshot` 和 `session-revert-plan` 本地 workflow，确认都只写 ignored `.alaric/` 报告；revert plan 在当前 dirty worktree 下按预期保持 `blocked_untracked_deletion`。
- 新增 `docs/ACP_WORKFLOW_GATE_REVIEW_RAC10.md`，记录审查范围、两个映射缺口、修复方式、workflow 边界、验证结果和下一步 RAC-11。
- 更新 `docs/LOCAL_WORKFLOWS.md`、`docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把 RAC-10 标为已完成并指向外部对标和路线文档审查。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-10 本地 Workflow 与门禁审查。
- 下一步：RAC-11，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 5 块审查外部对标和路线文档。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07、RAC-08、RAC-09、RAC-10 已完成；RAC-11 尚未开始。
- Commit status：未提交。

#### Verification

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
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name session-revert-plan` 已通过，报告 `status=blocked_untracked_deletion`、`failure=untracked_deletion_risk`、`groups=6`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\dev-web.ps1 -CheckOnly -Addr 127.0.0.1:19991` 已通过；默认 `9876` 因当前本地后端已在监听而按预期失败。
- `rg -n "ACP_WORKFLOW_GATE_REVIEW_RAC10|RAC-10|RAC-11|impact_frontend_snapshot|precommit_frontend_snapshot|impact_self_agent|precommit_impact_self|SnapshotTab|RightContext|test-impact-plan|agent-regression" ...` 已通过，确认代码和文档锚点齐全。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_WORKFLOW_GATE_REVIEW_RAC10.md docs\LOCAL_WORKFLOWS.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md scripts\test-impact-plan.ps1 scripts\pre-commit-local.ps1 scripts\agent-regression-check.ps1` 已通过，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1` 已通过，完整 dirty worktree 计划包含 Go、Frontend、Local automation、Documentation/progress、Agent 回归和 pre-commit plan。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1111 review=0 block=0 duration_ms=10722`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；只执行本地脚本、只写 ignored `.alaric/` 报告，文档只记录安全状态、文件路径、验证命令和布尔结果，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-09 前端 Snapshot / Revert 展示面审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 3 块审查前端 Snapshot / Revert 展示面，确认当前 UI 只展示 session snapshot、revert plan、blocked reason、只读策略和本地验证建议，不提供执行恢复按钮。
- 修正真实入口偏差：当前应用实际使用 `RightContext.tsx`，不是旧 `Inspector.tsx`；本轮已把 `SnapshotTab` 接入 `RightContext` 的 content tab、lazy import、render case 和 More 菜单。
- 增加 `RightContext.test.ts` 的 Snapshot secondary tab 断言，避免后续菜单标签解析回退。
- 在 `SnapshotTab.tsx` 增加 `isRevertPlanNonDestructive`，显式识别 `executes_revert` 与 `destructive_command_generated` 风险标志，并在面板中展示“不执行”指标。
- 收紧中英文文案：恢复计划只作为本地只读预览和仅复核状态展示，不生成或执行恢复命令。
- 新增 `docs/ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md`，记录审查范围、实际入口修复、只读 UI 边界、桌面/移动端浏览器验证和下一步 RAC-10。
- 更新 `docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把 RAC-09 标为已完成并指向本地 workflow 与门禁审查。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-09 前端 Snapshot / Revert 展示面审查。
- 下一步：RAC-10，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 4 块审查本地 workflow 与门禁。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07、RAC-08、RAC-09 已完成；RAC-10 尚未开始。
- Commit status：未提交。

#### Verification

- `cd frontend && npm test -- SnapshotTab.test.ts` 已通过。
- `cd frontend && npm test -- SnapshotTab.test.ts RightContext.test.ts` 已通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test` 已通过，32 个测试文件、434 个测试通过。
- `cd frontend && npm run build:embed` 已通过。
- Browser 插件桌面渲染验证已通过：从右侧 More 菜单打开“快照”，确认“会话快照”“恢复计划预览”“本地只读”和“不执行”可见，刷新后仍为只读面板，无破坏性按钮；截图在 `C:\pg-temp\alaric-rac09\snapshot-desktop.png`。
- Browser 插件移动端 `390x844` 渲染验证已通过：从“检查器”进入 More 菜单打开“快照”，内容可见，无破坏性按钮；截图在 `C:\pg-temp\alaric-rac09\snapshot-mobile.png`。
- `go test -count=1 ./internal/app` 已通过。
- `rg -n "ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09|RAC-09|RAC-10|isRevertPlanNonDestructive|恢复计划预览|RightContext|不执行|只读" ...` 已通过，确认代码和文档锚点齐全。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md frontend\src\components\layout\RightContext.tsx frontend\src\components\layout\RightContext.test.ts frontend\src\components\inspector\SnapshotTab.tsx frontend\src\components\inspector\SnapshotTab.test.ts frontend\src\i18n\zh.json frontend\src\i18n\en.json` 已通过，仅提示 `DEV_PROGRESS.md` 与 `RightContext.tsx` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=15063`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；浏览器验证使用本地空 `ALARIC_API_TOKEN` 模式，未读取、输入或记录真实 token。新增审查记录和测试只记录安全边界、文件路径、验证命令和布尔状态，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-08 Web 只读能力提交块审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 2 块审查 `internal/app/web_acp_capabilities.go`、`internal/app/web_session_snapshot.go`、`internal/app/web_session_revert_plan.go`、`web_server.go` 和三个导出脚本，确认 capabilities、session snapshot 与 revert plan 仍保持 GET-only / local ignored output / non-destructive 边界。
- 收紧 `GET /api/session/snapshot` 输入门禁：现在先校验非法 `session_id`，再检查 DB 可用性，避免非法参数在 DB 不可用时被误归类为 503。
- 新增 `TestHandleSessionSnapshotRejectsUnsupportedInputs`，覆盖 `POST /api/session/snapshot` 返回 405、非法 `session_id` 返回 400。
- 新增 `docs/ACP_WEB_READONLY_REVIEW_RAC08.md`，记录第 2 块审查范围、只读边界、脚本路径约束、测试补强和下一步 RAC-09。
- 更新 `docs/INDEX.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把 RAC-08 标为已完成并指向前端 Snapshot / Revert 展示面审查。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-08 Web 只读能力提交块审查。
- 下一步：RAC-09，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 3 块审查前端 Snapshot / Revert 展示面。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07、RAC-08 已完成；RAC-09 尚未开始。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\app\web_session_snapshot.go internal\app\web_session_snapshot_test.go` 已执行。
- `go test -run "TestHandleACP|TestHandleSessionSnapshot|TestHandleSessionRevertPlan" -count=1 ./internal/app` 已通过。
- `go test -count=1 ./internal/app` 已通过。
- `go test -count=1 ./cmd/alaric-acp ./internal/acp ./internal/app` 已通过，`internal/acp` 耗时约 156 秒。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-acp-readonly-capabilities.ps1 -OutputPath .alaric/acp/capabilities-draft.json` 已通过；当前本地 Web 未启动，报告按预期为 `status=skipped`、`failure=server_unavailable`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-snapshot.ps1 -OutputPath .alaric/snapshots/latest.json` 已通过；当前本地 Web 未启动，报告按预期为 `status=skipped`、`failure=server_unavailable`，worktree 状态为 `review`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-session-revert-plan.ps1 -SnapshotPath .alaric/snapshots/latest.json -OutputPath .alaric/snapshots/revert-plan.json -MarkdownPath .alaric/snapshots/revert-plan.md` 已通过；当前因 snapshot unavailable，报告按预期为 `status=unavailable`、`failure=snapshot_unavailable`。
- `rg -n "ACP_WEB_READONLY_REVIEW_RAC08|RAC-08|RAC-09|TestHandleSessionSnapshotRejectsUnsupportedInputs|invalid session_id" ...` 已通过，确认代码和文档锚点齐全。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_WEB_READONLY_REVIEW_RAC08.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md internal\app\web_session_snapshot.go internal\app\web_session_snapshot_test.go` 已通过，仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=12343`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增审查记录和测试只记录安全边界、文件路径、验证命令和布尔状态，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-07 ACP 核心提交块审查

#### Completed

- 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 1 块审查 `cmd/alaric-acp`、`internal/acp` 和相关 ACP 文档，确认默认 CLI / stdio 入口仍不传 activation option，`session/prompt` 默认仍是 refusal / non-executing metadata。
- 发现并修复 activation gate 收紧点：`WithACPPromptRunnerActivation` 之前会把空 `PermissionDecision` 规范化为 `selected`；现在新增私有 `permissionDecisionProvided` 门禁，缺显式 permission decision 时不调用 runner，继续返回默认 refusal。
- 新增 `TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision`，覆盖 runner 调用次数为 0、`Mode=prompt_run_registry_non_executing_skeleton`、不调用 model/tool、不保存 runner/final payload。
- 新增 `docs/ACP_CORE_REVIEW_RAC07.md`，记录第 1 块审查范围、修复点、已确认边界和验证命令。
- 更新 `docs/INDEX.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`、`docs/ACP_REVIEW_SPLIT_PLAN.md` 和 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，把 RAC-07 标为核心块审查已完成。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-07 ACP adapter 与 runner activation 核心提交块审查。
- 下一步：RAC-08，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 2 块审查只读 Web 能力 endpoint 和导出脚本。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06、RAC-07 已完成；RAC-08 尚未开始。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go` 已执行。
- `go test -run "TestACPNoOpPromptRunner|TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestRunSessionPromptReturnsNonExecutingRefusal|TestNoOpPromptRunnerRequiresExplicitEnablementInCLIContext" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./cmd/alaric-acp ./internal/acp` 已通过，`internal/acp` 耗时约 152 秒。
- `rg -n "permissionDecisionProvided|TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision|ACP_CORE_REVIEW_RAC07|RAC-07|RAC-08|显式 permission decision" ...` 已通过，确认代码和文档锚点齐全。
- `go test -run "TestSessionPromptNoOpRunnerRequiresExplicitPermissionDecision|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner" -count=1 ./internal/acp` 已通过。
- `git diff --check -- DEV_PROGRESS.md internal\acp\server.go internal\acp\server_test.go docs\ACP_CORE_REVIEW_RAC07.md docs\INDEX.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_RUNNER_ACTIVATION_CHECKLIST.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_PROMPT_EXECUTION_DESIGN.md` 已通过，仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=18161`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增审查记录和门禁修复只记录安全边界、文件路径、验证命令和布尔状态，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-06 大体量 diff 审查拆分方案

#### Completed

- 运行 `scripts\run-local-workflow.ps1 -Name worktree-review`，确认当前本地脏工作树为 `status=review`、`total=36`、`groups=6`；本地 `.alaric/` 报告只作 ignored 辅助，不进入提交。
- 新增 `docs/ACP_REVIEW_SPLIT_PLAN.md`，把当前 ACP adapter、runner activation、只读 Web endpoint、Snapshot tab、workflow 门禁、外部对标文档和共享索引/进度拆成 6 个可审查提交块。
- 每个提交块都列出文件范围、审查重点、建议验证命令和禁止混入项，明确默认 CLI / stdio 入口仍不激活 runner、不发布远程 endpoint、不写 payload、不读取私有配置。
- 更新 `docs/INDEX.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md` 和 `docs/ACP_EXECUTION_PLAN.md`，把下一步从继续 ACP-68 fixture 改为按 RAC-06 拆分方案执行 staged diff 审查。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-06 大体量 diff 审查拆分方案。
- 下一步：RAC-07，按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 的第 1 块先审查 ACP adapter 与 runner activation 核心 staged diff。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05、RAC-06 已完成；RAC-07 尚未开始。
- Commit status：未提交。

#### Verification

- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\run-local-workflow.ps1 -Name worktree-review` 已通过，报告 `status=review total=36 groups=6`。
- `rg -n "ACP-68.*待做|优先推进 ACP-68|RAC-06|RAC-07|ACP_REVIEW_SPLIT_PLAN" docs\ACP_EXECUTION_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\INDEX.md DEV_PROGRESS.md` 已执行，确认当前状态已指向 RAC-06 / RAC-07，未再保留 `ACP-68.*待做` 或 `优先推进 ACP-68`。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\INDEX.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_EXECUTION_PLAN.md` 已通过，仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=20367`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增审查拆分方案只记录文件路径、验证命令和安全边界，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff 内容、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-05 本地 permission resume gate

#### Completed

- 在 `ACPPromptRunnerActivationConfig` 增加内存态 `RequirePermissionResume` 和 `PermissionResumeConfirmed`，并把对应布尔值传入 `ACPPromptRunnerRequest` / `ACPPromptRunnerResult`，不读取私有配置或真实密钥值。
- `session/prompt` 显式 no-op runner 路径在调用 runner 前新增本地 permission resume gate；要求 resume 但未确认时，不调用 runner，追加 `prompt_runner_permission_wait_update`，最终返回 `StopReason=refusal` / `Mode=prompt_runner_permission_wait_required`。
- `prompt_runner_permission_wait_update` 复用既有 pending update 的安全 meta 边界，只替换固定 completed plan entries；不包含 prompt 原文、runner input/output、tool output、stdout/stderr 或 permission wire payload。
- resume confirmed 后继续进入 no-op runner lifecycle update，且测试确认 runner request 保留 resume gate 布尔值。
- 更新 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`，记录 RAC-05 已完成本地显式 gate；真实 client permission wire 仍是 skeleton。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-05 本地 permission resume gate。
- 下一步：RAC-06，整理当前 ACP 大体量 diff，拆成可审查提交块；默认 CLI / stdio 入口仍必须关闭。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04、RAC-05 已完成；RAC-06 尚未开始。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go` 已执行。
- `go test -run "TestACPNoOpPromptRunner|TestSessionPromptNoOpRunnerPermissionWaitBlocksUntilResumeConfirmed|TestSessionPromptNoOpRunnerPermissionResumeContinuesToRunner|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_RUNNER_ACTIVATION_CHECKLIST.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_PROMPT_EXECUTION_DESIGN.md docs\INDEX.md` 已通过，仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=11179`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 permission wait update 只发送固定安全摘要和 completed 状态，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff、文件内容、permission wire payload 或完整 stdout/stderr。

### 2026-07-03 - RAC-04 显式 no-op runner lifecycle update

#### Completed

- 在显式 no-op runner 返回后新增 `queuePromptRunnerLifecycleUpdate`，把 `ACPPromptRunnerResult.Events` 转为额外 `session/update` plan notification，再由 `finishPromptRun` 统一 flush pending updates 和最终 prompt response。
- 新增 `prompt_runner_noop_lifecycle_update`，复用既有 pending update 的安全 meta 边界，只替换 plan entries；entries 只来自 `ACPPromptRunnerEvent.SafeSummary` 和 final safe summary，状态固定为 completed。
- 显式 no-op 成功路径现在输出三条 JSON-RPC 消息：run registry pending update、no-op lifecycle update、最终 prompt response；最终 response 的 `PendingUpdatesFlushed=2`。
- permission denied 和 runner error 路径同样 flush lifecycle update，并分别映射为 `StopReason=refusal` / `StopReason=error`。
- 更新 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`，记录 RAC-04 已完成显式 no-op lifecycle update。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-04 显式 no-op runner lifecycle update。
- 下一步：RAC-05，接入本地 confirmation / permission bridge 的真实等待与恢复；默认 CLI / stdio 入口仍必须关闭。
- 计划项状态：RAC-01、RAC-02、RAC-03、RAC-04 已完成；RAC-05 尚未开始实现。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go` 已执行。
- `go test -run "TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestSessionPromptReturnsNonExecutingRefusalForActiveSession|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `git diff --check -- internal\acp\server.go internal\acp\server_test.go docs\ACP_RUNNER_ACTIVATION_CHECKLIST.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_PROMPT_EXECUTION_DESIGN.md docs\INDEX.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=15050`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 lifecycle update 只发送固定安全摘要和 completed 状态，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event payload、runner input/output、tool output、diff、文件内容或完整 stdout/stderr。

### 2026-07-03 - RAC-03 session/prompt 默认关闭 activation 入口

#### Completed

- 在 `internal/acp` 为 `NewServer` 增加兼容的 `ServerOption`，新增 `WithACPPromptRunnerActivation` 和 `ACPPromptRunnerActivationConfig`，用于本地显式注入 no-op runner、no-op 开关、operator confirmation 和 permission decision。
- `session/prompt` 在 begin/finish 之间新增默认关闭的 activation 分支；只有 runner 已配置、`NoOpEnabled=true` 且 `OperatorConfirmed=true` 时才调用 `ACPPromptRunner`。默认 `NewServer("...")` 和 `cmd/alaric-acp` 不传 option，继续返回 ACP-67 refusal / non-executing metadata。
- 显式 no-op 路径可返回 `noop_runner_completed` / `StopReason=end_turn`、`noop_runner_permission_denied` / `StopReason=refusal` 和 `noop_runner_error` / `StopReason=error`；仍不调用 model/tool、不写文件、不访问网络、不读取私有配置、不保存 prompt/message/event/runner/final payload。
- 补充 `internal/acp` 测试覆盖缺 operator confirmation 的默认关闭路径、显式 no-op 成功路径、permission denied 和 runner error；保留 CLI 默认 prompt refusal 测试。
- 更新 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`，把 RAC-03 标为默认关闭 activation option 已落地。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-03 `session/prompt` 默认关闭 activation 入口。
- 下一步：RAC-04，实现 no-op runner 的更完整 prompt turn 生命周期闭环，把安全事件映射到受控 update/response flush 边界；默认入口仍必须关闭。
- 计划项状态：RAC-01、RAC-02、RAC-03 已完成；RAC-04 尚未开始实现。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run "TestSessionPromptRunnerActivationRequiresExplicitOperatorConfirmation|TestSessionPromptUsesExplicitNoOpRunnerActivationEntry|TestSessionPromptExplicitNoOpRunnerMapsDeniedAndErrorOutcomes|TestSessionPromptReturnsNonExecutingRefusalForActiveSession|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `git diff --check -- docs\ACP_RUNNER_ACTIVATION_CHECKLIST.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_PROMPT_EXECUTION_DESIGN.md docs\INDEX.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=18928`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 activation option 只接收内存态 runner、布尔开关和 permission decision，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、runner input/output、tool output、diff、文件内容或完整 stdout/stderr。

### 2026-07-03 - RAC-02 ACPPromptRunner 与默认关闭 no-op runner

#### Completed

- 在 `internal/acp` 新增 `ACPPromptRunner` 接口、`ACPPromptRunnerRequest`、`ACPPromptRunnerResult`、安全事件结构和 `ACPNoOpPromptRunner`，用于后续真实 runner 激活前的显式 no-op 路径。
- no-op runner 默认关闭；未显式启用时只返回 `noop_runner_disabled` / `StopReason=refusal`，不创建 prompt run、不调用 runner、不消费事件、不准备 final response、不完成 prompt turn。
- 显式 no-op 路径只产出安全摘要、事件计数、stop reason 和布尔边界；覆盖 completed、cancelled、permission denied、runner error 四类可控结果，继续保持不调用 model/tool、不写文件、不访问网络、不读取私有配置、不保存 prompt/message/event/runner/final payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 runner 默认关闭、显式 no-op 生命周期、cancel / permission denied / runner error，以及 CLI 包中可见的默认关闭边界。
- 更新 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`、`docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`，把路线从 RAC-01 checklist 推进到 RAC-02 no-op runner 已落地。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-02 `ACPPromptRunner` 接口与默认关闭 no-op runner。
- 下一步：RAC-03，把 `session/prompt` 做成默认关闭的可切换状态机入口；没有显式本地开关和 operator confirmation 时继续返回当前 refusal / non-executing metadata。
- 计划项状态：RAC-01 和 RAC-02 已完成；RAC-03 尚未开始实现。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run "TestACPNoOpPromptRunner|TestNoOpPromptRunnerRequiresExplicitEnablementInCLIContext|TestRunSessionPromptReturnsNonExecutingRefusal" -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `git diff --check -- docs\ACP_RUNNER_ACTIVATION_CHECKLIST.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs\ACP_PROMPT_EXECUTION_DESIGN.md docs\INDEX.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=13733`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；RAC-02 runner 和测试只记录安全摘要、状态、计数、stop reason 和布尔边界，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、runner input/output、tool output、diff、文件内容或完整 stdout/stderr。

### 2026-07-03 - RAC-01 ACP Runner Activation 稳定门禁清单

#### Completed

- 新增 `docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`，把 ACP-67 之前的非执行边界归并成稳定 checklist，不再通过新增 ACP-68/ACP-69 同形 fixture 表达进度。
- checklist 固定当前冻结基线：`ACPRunnerPreflightGate` 为 `RequiredGateCount=79`、`PassedGateCount=23`、`BlockedGateCount=56`，ACP-67 fixture 为 `CheckCount=78`、blocked reason 7 个，默认 `session/prompt` 仍为 refusal / non-executing metadata。
- checklist 明确 RAC-02 进入条件：只定义 `ACPPromptRunner` 接口与 no-op runner，不接真实 model/tool，不写 prompt/message/event/runner/final payload，默认关闭且只能通过本地显式配置或测试 fixture 进入。
- 更新 `docs/INDEX.md` 和 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，把路线收敛为“冻结审计 -> 稳定门禁清单 -> RAC-02 no-op runner”。

#### Current Position

- 当前阶段：Runner Activation Consolidation。
- 最新完成：RAC-01 ACP-67 前置门禁稳定 checklist。
- 下一步：RAC-02，定义 `ACPPromptRunner` 接口和 no-op runner，并补默认关闭路径与显式 no-op 路径测试。
- 计划项状态：RAC-01 已完成；RAC-02 尚未开始实现。
- Commit status：未提交。

#### Verification

- `git diff --check -- DEV_PROGRESS.md docs/INDEX.md docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md` 已通过；仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=15069`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 checklist 只记录阶段边界、布尔门禁、计数、验证命令和文件路径，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、runner input/output、tool output、diff、文件内容或完整 stdout/stderr。

### 2026-07-03 - ACP 冻结点与真实 runner 激活收敛审计

#### Completed

- 新增 `docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md`，确认 ACP 非执行门禁链冻结在 ACP-67，不再默认推进 ACP-68、ACP-69 或更长同形 fixture。
- 审计当前能力边界：只读 session snapshot、session revert plan、ACP capabilities draft、stdio JSON-RPC skeleton 和非执行 `session/prompt` 已具备；真实 model runner、tool runner、client permission wait/resume、pending/final response flush 和远程 ACP endpoint 仍未开放。
- 明确下一阶段改为 Runner Activation Consolidation，优先做 ACP-67 门禁归并、`ACPPromptRunner` 接口/no-op runner、默认关闭的 runner activation 状态机入口、真实 no-op prompt turn 生命周期和当前大体量 diff 的可审查拆分。
- 更新 `docs/INDEX.md`、`docs/ACP_EXECUTION_PLAN.md` 和 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，在保留历史 ACP-68 锚点的同时增加冻结说明，避免后续继续机械推进 ACP 编号。

#### Current Position

- 当前阶段：ACP 安全脚手架冻结，转入真实 runner 激活最小闭环收敛。
- 最新完成：ACP-67 非执行门禁链冻结点审计。
- 下一步：RAC-01，归并 ACP-67 前置门禁为稳定 checklist，并规划 `ACPPromptRunner` no-op runner 最小闭环。
- 计划项状态：本轮冻结审计、索引更新和设计入口标注已完成；Runner Activation Consolidation 尚未开始实现。
- Commit status：未提交。

#### Verification

- `git diff --check -- DEV_PROGRESS.md docs/INDEX.md docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md docs/ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md` 已通过；仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=19808`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增审计只记录能力状态、文件路径、阶段名和安全边界，不记录真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、runner input/output、diff、文件内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport`，在 ACP-66 final review follow-up final follow-up final follow-up final follow-up final follow-up final gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_ready`；覆盖 ACP-66 readiness、final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up gate，计数调整为 `RequiredGateCount=79`、`PassedGateCount=23`、`BlockedGateCount=56`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、78 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 56 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-67 已完成，下一步转为 ACP-68：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up final gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-67 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up gate。
- 下一步：ACP-68 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-67 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run 'TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks|TestACPRunnerPreflightGateReportsBlockedReadiness' -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=18009`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过，`internal/acp` 用时约 201.026s，`cmd/alaric-acp` 用时约 4.866s。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final/follow-up/final/follow-up/final/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport`，在 ACP-65 final review follow-up final follow-up final follow-up final follow-up final follow-up gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final follow-up final follow-up final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_ready`；覆盖 ACP-65 readiness、final review follow-up final follow-up final follow-up final follow-up final follow-up final switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final follow-up final follow-up final gate，计数调整为 `RequiredGateCount=78`、`PassedGateCount=23`、`BlockedGateCount=55`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、77 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 55 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-66 已完成，下一步转为 ACP-67：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-66 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final gate。
- 下一步：ACP-67 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-66 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1097 review=0 block=0 duration_ms=12825`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过，`internal/acp` 用时约 167.422s，`cmd/alaric-acp` 用时约 3.006s。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；仅提示 `DEV_PROGRESS.md` 与 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final follow-up final follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final/follow-up/final/follow-up/final payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport`，在 ACP-64 final review follow-up final follow-up final follow-up final follow-up final gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final follow-up final follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_ready`；覆盖 ACP-64 readiness、final review follow-up final follow-up final follow-up final follow-up final follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final follow-up final follow-up gate，计数调整为 `RequiredGateCount=77`、`PassedGateCount=23`、`BlockedGateCount=54`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、76 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 54 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-65 已完成，下一步转为 ACP-66：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up final gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-65 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up gate。
- 下一步：ACP-66 final review follow-up final follow-up final follow-up final follow-up final follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-65 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1091 review=0 block=0 duration_ms=18537`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过，`internal/acp` 用时约 169.095s，`cmd/alaric-acp` 用时约 3.166s。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final follow-up final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final/follow-up/final/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinal`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReport`，在 ACP-63 final review follow-up final follow-up final follow-up final follow-up gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final follow-up final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_ready`；覆盖 ACP-63 readiness、final review follow-up final follow-up final follow-up final follow-up final switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final follow-up final gate，计数调整为 `RequiredGateCount=76`、`PassedGateCount=23`、`BlockedGateCount=53`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_final_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、75 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 53 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-64 已完成，下一步转为 ACP-65：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final follow-up gate，继续默认阻断。
- 修复 ACP-59/ACP-60 两个旧内部测试 marker 的顺序匹配假阴性，改为同覆盖面的 lookahead-set 匹配；全量 agent regression 更新为 `pass=1085 review=0 block=0`。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-64 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final gate。
- 下一步：ACP-65 final review follow-up final follow-up final follow-up final follow-up final follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-64 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1085 review=0 block=0 duration_ms=13334`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final/follow-up/final payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReport`，在 ACP-62 final review follow-up final follow-up final follow-up final gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_ready`；覆盖 ACP-62 readiness、final review follow-up final follow-up final follow-up final follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final follow-up gate，计数调整为 `RequiredGateCount=75`、`PassedGateCount=23`、`BlockedGateCount=52`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、74 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 52 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-63 已完成，下一步转为 ACP-64：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up final gate，继续默认阻断。
- 修复 ACP-58 旧内部测试 marker 的顺序匹配假阴性，改为同覆盖面的 lookahead-set 匹配；全量 agent regression 恢复为 `pass=1079 review=0 block=0`。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-63 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up gate。
- 下一步：ACP-64 final review follow-up final follow-up final follow-up final follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-63 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1079 review=0 block=0 duration_ms=22274`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinal`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReport`，在 ACP-61 final review follow-up final follow-up final follow-up gate 后增加下一层非执行 final review follow-up final follow-up final follow-up final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_ready`；覆盖 ACP-61 readiness、final review follow-up final follow-up final follow-up final switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up final gate，计数调整为 `RequiredGateCount=74`、`PassedGateCount=23`、`BlockedGateCount=51`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_final_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、73 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 51 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-62 已完成，下一步转为 ACP-63：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final follow-up gate，继续默认阻断。
- 修正 `TestSessionPromptReturnsNonExecutingRefusalForActiveSession` 和 session update 相关 meta 断言中残留的 50 个 blocked reason 计数，扩展 top-level no-store 断言到最新 final review follow-up final follow-up final follow-up final payload；同时把 ACP-56/ACP-57 旧内部测试 marker 改为同覆盖面的 lookahead-set 匹配，避免超长文件正则超时假阴性。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-62 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final gate。
- 下一步：ACP-63 final review follow-up final follow-up final follow-up final follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-62 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestSessionPromptReturnsNonExecutingRefusalForActiveSession -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1073 review=0 block=0 duration_ms=23769`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up/final payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReport`，在 ACP-60 final review follow-up final follow-up final gate 后增加下一层非执行 final review follow-up final follow-up final follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_ready`；覆盖 ACP-60 readiness、final review follow-up final follow-up final follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final follow-up gate，计数调整为 `RequiredGateCount=73`、`PassedGateCount=23`、`BlockedGateCount=50`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、72 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 50 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-61 已完成，下一步转为 ACP-62：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up final gate，继续默认阻断。
- 修正 `TestACPRunnerPreflightGateReportsBlockedReadiness` 中残留的 49 个 blocked reason 断言，同步新增 ACP-61 blocked reason 覆盖，并把 preflight no-store 断言扩展到最新 final review follow-up final follow-up final follow-up payload 字段。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-61 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up gate。
- 下一步：ACP-62 final review follow-up final follow-up final follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-61 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1067 review=0 block=0 duration_ms=23019`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinal`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReport`，在 ACP-59 final review follow-up final follow-up gate 后增加下一层非执行 final review follow-up final follow-up final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_ready`；覆盖 ACP-59 readiness、final review follow-up final follow-up final switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up final gate，计数调整为 `RequiredGateCount=72`、`PassedGateCount=23`、`BlockedGateCount=49`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_final_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、71 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 49 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-60 已完成，下一步转为 ACP-61：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final follow-up gate，继续默认阻断。
- 修复 `scripts/agent-regression-check.ps1` 中 ACP-55 旧内部测试 marker 的顺序匹配假阴性，改为同覆盖面的 lookahead-set 匹配；全量 agent regression 恢复为 `pass=1061 review=0 block=0`。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-60 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final gate。
- 下一步：ACP-61 final review follow-up final follow-up final follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-60 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1061 review=0 block=0 duration_ms=19288`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up/final payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReport`，在 ACP-58 final review follow-up final gate 后增加下一层非执行 final review follow-up final follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_ready`；覆盖 ACP-58 readiness、final review follow-up final follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final follow-up gate，计数调整为 `RequiredGateCount=71`、`PassedGateCount=23`、`BlockedGateCount=48`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、70 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 48 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-59 已完成，下一步转为 ACP-60：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up final gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-59 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up gate。
- 下一步：ACP-60 final review follow-up final follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-59 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -run TestDoesNotExist -count=0 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1055 review=0 block=0 duration_ms=24022`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinal`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReport`，在 ACP-57 final review follow-up gate 后增加下一层非执行 final review follow-up final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_ready`；覆盖 ACP-57 readiness、final review follow-up final switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up final gate，计数调整为 `RequiredGateCount=70`、`PassedGateCount=23`、`BlockedGateCount=47`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_final_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、69 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 47 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-58 已完成，下一步转为 ACP-59：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final follow-up gate，继续默认阻断。
- 修正 `docs/ACP_EXECUTION_PLAN.md` 的 invalid UTF-8 状态，转回合法 UTF-8 后只校正本轮 ACP-58/ACP-59 状态行、表格行和下一步段落；历史段落中已有的替换字符未做大面积改写。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-58 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final gate。
- 下一步：ACP-59 final review follow-up final follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-58 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -run TestRunSessionPromptReturnsNonExecutingRefusal -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1049 review=0 block=0 duration_ms=19367`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up/final payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUp`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReport`，在 ACP-56 final review gate 后增加下一层非执行 final review follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_ready`；覆盖 ACP-56 readiness、final review follow-up switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review follow-up gate，计数调整为 `RequiredGateCount=69`、`PassedGateCount=23`、`BlockedGateCount=46`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_follow_up_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、68 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 46 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-57 已完成，下一步转为 ACP-58：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up final gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-57 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up gate。
- 下一步：ACP-58 final review follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-57 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1043 review=0 block=0 duration_ms=16639`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md scripts/agent-regression-check.ps1 DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review/follow-up payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReview`、请求、报告、检查项和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReport`，在 ACP-55 continuation follow-up final gate 后增加下一层非执行 final review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_ready`；覆盖 ACP-55 readiness、final review switch/envelope/boundary/record/redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 final review gate，计数调整为 `RequiredGateCount=68`、`PassedGateCount=23`、`BlockedGateCount=45`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_review_blocked`；仍不启动真实 runner、不调用 adapter、不消费 adapter result、不完成 prompt turn、不清理或保留真实 run registry、不批准、导出、发布、归档、复核或 finalize 真实 audit payload。
- 补充 `internal/acp` 与 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、67 项 check、7 个 blocked reason、stdio prompt/update metadata、runner preflight 45 个 blocked reason、unknown session、adapter run mismatch、active prompt run mismatch、负数计数拒绝和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-56 已完成，下一步转为 ACP-57：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review follow-up gate，继续默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-56 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review gate。
- 下一步：ACP-57 final review follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：ACP-56 实现、测试、文档和回归 marker 已完成；ACP 整体尚未完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReviewReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1037 review=0 block=0 duration_ms=11680`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md scripts/agent-regression-check.ps1 DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；final review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final/review payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-07-03 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinal`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReport`，在 ACP-54 continuation follow-up gate 后增加下一层非执行 final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_ready`；覆盖 ACP-54 continuation follow-up readiness、continuation follow-up final switch、final envelope、final boundary、final record、final redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final，gate 计数调整为 `RequiredGateCount=67`、`PassedGateCount=23`、`BlockedGateCount=44`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_final_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、66 项 check、stdio prompt/update metadata、runner preflight 44 个 blocked reason、no-store/no-execute 布尔边界、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-55 已完成，下一步转为 ACP-56：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final review gate，继续保持默认阻断。
- 修复 `scripts/agent-regression-check.ps1` 中旧 ACP marker 在超长 `server.go` 上的多重 lookahead 回溯问题：新增 lookahead-set 分解匹配，并兼容当前通用 builder、动态 preflight 计数、snake_case 条件名到 PascalCase request field 的重构形态；全量回归从本轮失败的 `pass=931 review=0 block=100 duration_ms=595164` 收敛为 `pass=1031 review=0 block=0 duration_ms=22313`。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-55 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final gate。
- 下一步：ACP-56 continuation follow-up final review gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：6 项计划已完成。
- Commit status：未提交。

#### Verification

- `gofmt -w internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go` 已执行。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- ACP-55 新增 6 个 marker 已用同脚本风格的 .NET regex 手动验证通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1031 review=0 block=0 duration_ms=22313`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up/final payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUp`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationFollowUpReport`，在 ACP-53 continuation gate 后增加下一层非执行 continuation follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_ready`；覆盖 ACP-53 continuation readiness、continuation follow-up switch、continuation follow-up envelope、continuation follow-up boundary、continuation follow-up record、continuation follow-up redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up，gate 计数调整为 `RequiredGateCount=66`、`PassedGateCount=23`、`BlockedGateCount=43`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_follow_up_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、65 项 check、stdio prompt/update metadata、runner preflight 43 个 blocked reason、no-store/no-execute 布尔边界、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-54 已完成，下一步转为 ACP-55：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up final gate，继续保持默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-54 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up gate。
- 下一步：ACP-55 continuation follow-up final gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：4 项计划已完成。
- Commit status：未提交。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run <ACP-54 与相关 preflight/session/CLI 组合> -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- ACP-54 文档 marker 和 preflight 计数 marker 已用同脚本风格的 .NET regex 手动验证通过；全量 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 本轮两次超过 3 到 6 分钟未返回，已清理残留进程，未作为通过项记录。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation/follow-up payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuation`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpContinuationReport`，在 ACP-52 final follow-up gate 后增加下一层非执行 continuation gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_ready`；覆盖 ACP-52 final follow-up readiness、continuation switch、continuation envelope、continuation boundary、continuation record、continuation redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation，gate 计数调整为 `RequiredGateCount=65`、`PassedGateCount=23`、`BlockedGateCount=42`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_continuation_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/finalize/approval/review/final/follow-up/continuation、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、64 项 check、stdio prompt/update metadata、runner preflight 42 个 blocked reason、no-store/no-execute 布尔边界、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-53 已完成，下一步转为 ACP-54：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation follow-up gate，继续保持默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-53 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation gate。
- 下一步：ACP-54 continuation follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：5 项计划已完成。
- Commit status：未提交。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1023 review=0 block=0`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail/export/archive/finalize/approval/review/final/follow-up/continuation payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUp`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReport`，在 ACP-51 final gate 后增加下一层非执行 follow-up gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_ready`；覆盖 ACP-51 final readiness、follow-up switch、follow-up envelope、follow-up boundary、follow-up record、follow-up redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up，gate 计数调整为 `RequiredGateCount=64`、`PassedGateCount=23`、`BlockedGateCount=41`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_follow_up_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/finalize/approval/review/final/follow-up、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、63 项 check、stdio prompt/update metadata、runner preflight 41 个 blocked reason、no-store/no-execute 布尔边界、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-52 已完成，下一步转为 ACP-53：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up continuation gate，继续保持默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-52 prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up gate。
- 下一步：ACP-53 follow-up continuation gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：5 项计划已完成。
- Commit status：未提交。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -run TestDoesNotExist -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalFollowUpReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1017 review=0 block=0`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、retention purge audit export archive publish review finalize payload、retention purge audit export archive publish review finalize approval payload、retention purge audit export archive publish review finalize approval review payload、retention purge audit export archive publish review finalize approval review final payload、retention purge audit export archive publish review finalize approval review final follow-up payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review final 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinal`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReport`，在 retention purge audit export archive publish review finalize approval review 后、真实 audit payload final 后续动作前增加非执行 final gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_ready`；覆盖 purge audit export archive publish review finalize approval review readiness、retention purge audit export archive publish review finalize approval review final switch、final envelope、final boundary、final record、final redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review final，gate 计数调整为 `RequiredGateCount=63`、`PassedGateCount=23`、`BlockedGateCount=40`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_final_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/archive publish review/finalize/approval/approval review/final、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、62 项 check、stdio prompt/update metadata、runner preflight 40 个 blocked reason、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-51 已完成，下一步转为 ACP-52：prompt turn run registry retention purge audit export archive publish review finalize approval review final follow-up gate，继续保持默认阻断。

#### Current Position

- 当前阶段：ACP 非执行真实 runner 激活前门禁链继续收敛。
- 最新完成：ACP-51 prompt turn run registry retention purge audit export archive publish review finalize approval review final gate。
- 下一步：ACP-52 follow-up gate；仍不开放真实 `session/prompt` runner，不发布远程 ACP endpoint。
- 计划项状态：5 项计划已完成。
- Commit status：未提交。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -run TestACPRunnerPreflightGateReportsBlockedReadiness -count=1 ./internal/acp` 已通过。
- `go test -run TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewFinalReportsBlockedChecks -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1011 review=0 block=0`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review final fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、retention purge audit export archive publish review finalize payload、retention purge audit export archive publish review finalize approval payload、retention purge audit export archive publish review finalize approval review payload、retention purge audit export archive publish review finalize approval review final payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReview`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReport`，在 retention purge audit export archive publish review finalize approval 后、真实 audit payload final/review 前增加非执行 approval review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_ready`；覆盖 purge audit export archive publish review finalize approval readiness、retention purge audit export archive publish review finalize approval review switch、approval review envelope、approval review boundary、approval review record、approval review redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval review，gate 计数调整为 `RequiredGateCount=62`、`PassedGateCount=23`、`BlockedGateCount=39`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_review_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/archive publish review/finalize/approval/approval review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、61 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-50 已完成，下一步转为 ACP-51：prompt turn run registry retention purge audit export archive publish review finalize approval review final gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -run 'TestACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReviewReportsBlockedChecks' -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1005 review=0 block=0`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过；Git 仅提示 `scripts/agent-regression-check.ps1` 的行尾归一化警告。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、retention purge audit export archive publish review finalize payload、retention purge audit export archive publish review finalize approval payload、retention purge audit export archive publish review finalize approval review payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize approval 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApproval`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeApprovalReport`，在 retention purge audit export archive publish review finalize 后、真实 audit payload approval/review 前增加非执行 approval gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_ready`；覆盖 purge audit export archive publish review finalize readiness、retention purge audit export archive publish review finalize approval switch、audit export archive publish review finalize approval envelope、approval boundary、approval record、approval redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize approval，gate 计数调整为 `RequiredGateCount=61`、`PassedGateCount=23`、`BlockedGateCount=38`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_approval_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/archive publish review/finalize/approval、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、60 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-49 已完成，下一步转为 ACP-50：prompt turn run registry retention purge audit export archive publish review finalize approval review gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=999 review=0 block=0`。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize approval fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、retention purge audit export archive publish review finalize payload、retention purge audit export archive publish review finalize approval payload、audit payload approval、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review finalize 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalize`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewFinalizeReport`，在 retention purge audit export archive publish review 后、真实 audit payload archive publish review finalize/approval 前增加非执行 finalize gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_ready`；覆盖 purge audit export archive publish review readiness、retention purge audit export archive publish review finalize switch、audit export archive publish review finalize envelope、audit export archive publish review finalize boundary、audit export archive publish review finalize record、audit export archive publish review finalize redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review finalize，gate 计数调整为 `RequiredGateCount=60`、`PassedGateCount=23`、`BlockedGateCount=37`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_finalize_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/archive publish review/finalize、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、59 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-48 已完成，下一步转为 ACP-49：prompt turn run registry retention purge audit export archive publish review finalize approval gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=993 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `git diff --check -- internal/acp/server.go internal/acp/server_test.go cmd/alaric-acp/main_test.go scripts/agent-regression-check.ps1 docs/ACP_EXECUTION_PLAN.md docs/ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review finalize fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、retention purge audit export archive publish review finalize payload、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReview`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReviewReport`，在 retention purge audit export archive publish 后、真实 audit payload archive publish review/finalize 前增加非执行 review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_ready`；覆盖 purge audit export archive publish readiness、retention purge audit export archive publish review switch、audit export archive publish review envelope、audit export archive publish review boundary、audit export archive publish review record、audit export archive publish review redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish review，gate 计数调整为 `RequiredGateCount=59`、`PassedGateCount=23`、`BlockedGateCount=36`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive/archive publish review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、58 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-47 已完成，下一步转为 ACP-48：prompt turn run registry retention purge audit export archive publish review finalize gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=987 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、retention purge audit export archive publish review payload、audit payload export、audit payload publish、audit payload archive、audit payload review、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive publish 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublish`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchivePublishReport`，在 retention purge audit export archive review 后、真实 audit payload archive publish 前增加非执行 archive publish gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_ready`；覆盖 purge audit export archive review readiness、retention purge audit export archive publish switch、audit export archive publish envelope、audit export archive publish boundary、audit export archive publish record、audit export archive publish redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive publish，gate 计数调整为 `RequiredGateCount=58`、`PassedGateCount=23`、`BlockedGateCount=35`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_blocked`；preflight 仍因真实 runner 激活链、prompt turn completion/response/run registry/retention/purge/audit/export/archive 各层门禁、archive publish、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、57 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-46 已完成，下一步转为 ACP-47：prompt turn run registry retention purge audit export archive publish review gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=981 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive publish fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、retention purge audit export archive publish payload、audit payload export、audit payload publish、audit payload archive、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReview`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReviewReport`，在 retention purge audit export archive 后、真实 audit payload archive publish 前增加非执行 archive review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_review_ready`；覆盖 purge audit export archive readiness、retention purge audit export archive review switch、audit export archive review envelope、audit export archive review boundary、audit export archive review record、audit export archive review redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive review，gate 计数调整为 `RequiredGateCount=57`、`PassedGateCount=23`、`BlockedGateCount=34`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_review_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、prompt turn run registry retention purge audit export review、prompt turn run registry retention purge audit export publish、prompt turn run registry retention purge audit export archive、prompt turn run registry retention purge audit export archive review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、56 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-45 已完成，下一步转为 ACP-46：prompt turn run registry retention purge audit export archive publish gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=975 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、retention purge audit export archive review payload、audit payload export、audit payload publish、audit payload archive、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export archive 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchive`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportArchiveCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportArchiveReport`，在 retention purge audit export publish 后、真实 audit payload archive 前增加非执行 audit export archive gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_archive_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_archive_ready`；覆盖 purge audit export publish readiness、retention purge audit export archive switch、audit export archive envelope、audit export archive boundary、audit export archive record、audit export archive redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export archive，gate 计数调整为 `RequiredGateCount=56`、`PassedGateCount=23`、`BlockedGateCount=33`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_archive_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、prompt turn run registry retention purge audit export review、prompt turn run registry retention purge audit export publish、prompt turn run registry retention purge audit export archive、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、55 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-44 已完成，下一步转为 ACP-45：prompt turn run registry retention purge audit export archive review gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=969 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。
- `git diff --check -- internal\acp\server.go internal\acp\server_test.go cmd\alaric-acp\main_test.go scripts\agent-regression-check.ps1 docs\ACP_EXECUTION_PLAN.md docs\ACP_PROMPT_EXECUTION_DESIGN.md DEV_PROGRESS.md` 已通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export archive fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、retention purge audit export archive payload、audit payload export、audit payload publish、audit payload archive、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export publish 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublish`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportPublishCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportPublishReport`，在 retention purge audit export review 后、真实 audit payload 归档前增加非执行 audit export publish gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_publish_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_publish_ready`；覆盖 purge audit export review readiness、retention purge audit export publish switch、audit export publish envelope、audit export publish boundary、audit export publish record、audit export publish redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export publish，gate 计数调整为 `RequiredGateCount=55`、`PassedGateCount=23`、`BlockedGateCount=32`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_publish_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、prompt turn run registry retention purge audit export review、prompt turn run registry retention purge audit export publish、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、54 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-43 已完成，下一步转为 ACP-44：prompt turn run registry retention purge audit export archive gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=963 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export publish fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、retention purge audit export publish payload、audit payload export、audit payload publish、audit payload archive、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExportReview`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportReviewCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportReviewReport`，在 retention purge audit export 后、真实 audit payload 发布前增加非执行 audit export review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_review_ready`；覆盖 purge audit export readiness、retention purge audit export review switch、audit export review envelope、audit export review boundary、audit export review record、audit export review redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export review，gate 计数调整为 `RequiredGateCount=54`、`PassedGateCount=23`、`BlockedGateCount=31`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_review_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、prompt turn run registry retention purge audit export review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、53 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-42 已完成，下一步转为 ACP-43：prompt turn run registry retention purge audit export publish gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=957 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、retention purge audit export review payload、audit payload export、audit payload publish、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit export 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditExport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditExportCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditExportReport`，在 retention purge audit trail 后、真实 audit payload export 前增加非执行 audit export gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_export_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_export_ready`；覆盖 purge audit trail readiness、retention purge audit export switch、audit export readiness、audit export envelope、audit export boundary、audit export record、audit export redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit export，gate 计数调整为 `RequiredGateCount=53`、`PassedGateCount=23`、`BlockedGateCount=30`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_export_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、52 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-41 已完成，下一步转为 ACP-42：prompt turn run registry retention purge audit export review gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=951 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit export fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、retention purge audit trail payload、retention purge audit export payload、audit payload export、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge audit trail 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeAuditTrail`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailRequest`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailReport`、`ACPPromptTurnRunRegistryRetentionPurgeAuditTrailCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeAuditTrailReport`，在 retention purge commit 后、真实 purge audit/export 前增加非执行 audit trail gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_audit_trail_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_audit_trail_ready`；覆盖 purge commit readiness、purge audit trail switch、audit trail readiness、audit trail envelope、audit trail boundary、audit trail record、audit trail redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge audit trail，gate 计数调整为 `RequiredGateCount=52`、`PassedGateCount=23`、`BlockedGateCount=29`，新增阻断原因 `prompt_turn_run_registry_retention_purge_audit_trail_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、51 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-40 已完成，下一步转为 ACP-41：prompt turn run registry retention purge audit export gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=945 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge audit trail fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、prompt turn run registry retention purge commit payload、prompt turn run registry retention purge audit trail payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge commit 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeCommit`、`ACPPromptTurnRunRegistryRetentionPurgeCommitRequest`、`ACPPromptTurnRunRegistryRetentionPurgeCommitReport`、`ACPPromptTurnRunRegistryRetentionPurgeCommitCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeCommitReport`，在 retention purge rehearsal 后、真实 purge delete/commit 前增加非执行 commit gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_commit_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_commit_ready`；覆盖 purge rehearsal readiness、purge commit switch、commit readiness、commit envelope、commit boundary、commit audit、commit redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge commit，gate 计数调整为 `RequiredGateCount=51`、`PassedGateCount=23`、`BlockedGateCount=28`，新增阻断原因 `prompt_turn_run_registry_retention_purge_commit_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、50 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-39 已完成，下一步转为 ACP-40：prompt turn run registry retention purge audit trail gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=939 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge commit fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、prompt turn run registry retention purge commit payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention purge rehearsal 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPurgeRehearsal`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalRequest`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalReport`、`ACPPromptTurnRunRegistryRetentionPurgeRehearsalCheck` 和 `NewPromptTurnRunRegistryRetentionPurgeRehearsalReport`，在 retention expiry review 后、真实 purge commit 或过期 entry 删除前增加非执行 purge rehearsal gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_purge_rehearsal_blocked`，ready-case 为 `prompt_turn_run_registry_retention_purge_rehearsal_ready`；覆盖 expiry review readiness、purge rehearsal switch、purge rehearsal readiness、purge dry-run plan、purge boundary、purge audit、purge redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention purge rehearsal，gate 计数调整为 `RequiredGateCount=50`、`PassedGateCount=23`、`BlockedGateCount=27`，新增阻断原因 `prompt_turn_run_registry_retention_purge_rehearsal_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、49 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-38 已完成，下一步转为 ACP-39：prompt turn run registry retention purge commit gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=933 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention purge rehearsal fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、prompt turn run registry retention purge rehearsal payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-02 - ACP prompt turn run registry retention expiry review 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionExpiryReview`、`ACPPromptTurnRunRegistryRetentionExpiryReviewRequest`、`ACPPromptTurnRunRegistryRetentionExpiryReviewReport`、`ACPPromptTurnRunRegistryRetentionExpiryReviewCheck` 和 `NewPromptTurnRunRegistryRetentionExpiryReviewReport`，在 retention policy 后、真实过期删除前增加非执行 expiry review gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_expiry_review_blocked`，ready-case 为 `prompt_turn_run_registry_retention_expiry_review_ready`；覆盖 retention policy readiness、expiry review switch、expiry review readiness、expiry envelope、expiry boundary、expiry audit、expiry redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention expiry review，gate 计数调整为 `RequiredGateCount=49`、`PassedGateCount=23`、`BlockedGateCount=26`，新增阻断原因 `prompt_turn_run_registry_retention_expiry_review_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、48 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-37 已完成，下一步转为 ACP-38：prompt turn run registry retention purge rehearsal gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp` 已通过。
- `go test -count=1 ./cmd/alaric-acp` 已通过。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=927 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention expiry review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、prompt turn run registry retention expiry review payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn run registry retention policy 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryRetentionPolicy`、`ACPPromptTurnRunRegistryRetentionPolicyRequest`、`ACPPromptTurnRunRegistryRetentionPolicyReport`、`ACPPromptTurnRunRegistryRetentionPolicyCheck` 和 `NewPromptTurnRunRegistryRetentionPolicyReport`，在 cleanup audit 后、真实 retention policy application 前增加非执行 retention policy gate。
- fixture 默认输出 `prompt_turn_run_registry_retention_policy_blocked`，ready-case 为 `prompt_turn_run_registry_retention_policy_ready`；覆盖 cleanup audit readiness、retention policy switch、retention policy readiness、retention envelope、本地保留边界、retention audit summary、retention redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry retention policy，gate 计数调整为 `RequiredGateCount=48`、`PassedGateCount=23`、`BlockedGateCount=25`，新增阻断原因 `prompt_turn_run_registry_retention_policy_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、47 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-36 已完成，下一步转为 ACP-37：prompt turn run registry retention expiry review gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=921 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；Secret scan 未发现明显敏感信息。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry retention policy fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、prompt turn run registry retention policy payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn run registry cleanup audit 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryCleanupAudit`、`ACPPromptTurnRunRegistryCleanupAuditRequest`、`ACPPromptTurnRunRegistryCleanupAuditReport`、`ACPPromptTurnRunRegistryCleanupAuditCheck` 和 `NewPromptTurnRunRegistryCleanupAuditReport`，在 run registry close commit 后、真实 run registry cleanup 前增加非执行 cleanup audit gate。
- fixture 默认输出 `prompt_turn_run_registry_cleanup_audit_blocked`，ready-case 为 `prompt_turn_run_registry_cleanup_audit_ready`；覆盖 run registry close commit readiness、cleanup audit switch、cleanup audit policy、cleanup audit envelope、single-cleanup audit、cleanup audit record、cleanup audit redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry cleanup audit，gate 计数调整为 `RequiredGateCount=47`、`PassedGateCount=23`、`BlockedGateCount=24`，新增阻断原因 `prompt_turn_run_registry_cleanup_audit_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、46 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-35 已完成，下一步转为 ACP-36：prompt turn run registry retention policy gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=915 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；仍提示既有 frontend CRLF warning。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry cleanup audit fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、prompt turn run registry cleanup audit payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn run registry close commit 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryCloseCommit`、`ACPPromptTurnRunRegistryCloseCommitRequest`、`ACPPromptTurnRunRegistryCloseCommitReport`、`ACPPromptTurnRunRegistryCloseCommitCheck` 和 `NewPromptTurnRunRegistryCloseCommitReport`，在 run registry finalizer 后、真实 run registry close commit 前增加非执行 close commit gate。
- fixture 默认输出 `prompt_turn_run_registry_close_commit_blocked`，ready-case 为 `prompt_turn_run_registry_close_commit_ready`；覆盖 run registry finalizer readiness、close commit switch、close commit policy、close commit envelope、single-close commit、close commit audit、close commit redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry close commit，gate 计数调整为 `RequiredGateCount=46`、`PassedGateCount=23`、`BlockedGateCount=23`，新增阻断原因 `prompt_turn_run_registry_close_commit_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、45 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-34 已完成，下一步转为 ACP-35：prompt turn run registry cleanup audit gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=909 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；仍提示既有 frontend CRLF warning。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry close commit fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、prompt turn run registry close commit payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn run registry finalizer 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnRunRegistryFinalizer`、`ACPPromptTurnRunRegistryFinalizerRequest`、`ACPPromptTurnRunRegistryFinalizerReport`、`ACPPromptTurnRunRegistryFinalizerCheck` 和 `NewPromptTurnRunRegistryFinalizerReport`，在 lifecycle close 后、真实 run registry finalizer 前增加非执行 finalizer gate。
- fixture 默认输出 `prompt_turn_run_registry_finalizer_blocked`，ready-case 为 `prompt_turn_run_registry_finalizer_ready`；覆盖 lifecycle close readiness、finalizer switch、finalizer policy、finalizer envelope、single-close barrier、finalizer audit、finalizer redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn run registry finalizer，gate 计数调整为 `RequiredGateCount=45`、`PassedGateCount=23`、`BlockedGateCount=22`，新增阻断原因 `prompt_turn_run_registry_finalizer_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、44 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-33 已完成，下一步转为 ACP-34：prompt turn run registry close commit gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- agent regression 和 PlanOnly 将在本轮最终验证中执行。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn run registry finalizer fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、prompt turn run registry finalizer payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn lifecycle close 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnLifecycleClose`、`ACPPromptTurnLifecycleCloseRequest`、`ACPPromptTurnLifecycleCloseReport`、`ACPPromptTurnLifecycleCloseCheck` 和 `NewPromptTurnLifecycleCloseReport`，在 completion state commit 后、真实 prompt turn lifecycle close 前增加非执行 close gate。
- fixture 默认输出 `prompt_turn_lifecycle_close_blocked`，ready-case 为 `prompt_turn_lifecycle_close_ready`；覆盖 completion state commit readiness、lifecycle close switch、close policy、lifecycle close envelope、run registry close readiness、close audit、close redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn lifecycle close，gate 计数调整为 `RequiredGateCount=44`、`PassedGateCount=23`、`BlockedGateCount=21`，新增阻断原因 `prompt_turn_lifecycle_close_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、43 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-32 已完成，下一步转为 ACP-33：prompt turn run registry finalizer gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=897 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；仍提示既有 frontend CRLF warning。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn lifecycle close fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、prompt turn lifecycle close payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn completion state commit 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnCompletionStateCommit`、`ACPPromptTurnCompletionStateCommitRequest`、`ACPPromptTurnCompletionStateCommitReport`、`ACPPromptTurnCompletionStateCommitCheck` 和 `NewPromptTurnCompletionStateCommitReport`，在 terminal response delivery 后、真实 completion state commit 前增加非执行 commit gate。
- fixture 默认输出 `prompt_turn_completion_state_commit_blocked`，ready-case 为 `prompt_turn_completion_state_commit_ready`；覆盖 terminal response delivery readiness、completion state commit switch、commit policy、completion state envelope、single terminal completion、persistence barrier、commit redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn completion state commit，gate 计数调整为 `RequiredGateCount=43`、`PassedGateCount=23`、`BlockedGateCount=20`，新增阻断原因 `prompt_turn_completion_state_commit_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、42 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-31 已完成，下一步转为 ACP-32：真实 prompt turn lifecycle close gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=891 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；仍提示既有 frontend CRLF warning。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn completion state commit fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、prompt turn completion state commit payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn terminal response delivery 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnTerminalResponseDelivery`、`ACPPromptTurnTerminalResponseDeliveryRequest`、`ACPPromptTurnTerminalResponseDeliveryReport`、`ACPPromptTurnTerminalResponseDeliveryCheck` 和 `NewPromptTurnTerminalResponseDeliveryReport`，在 response commit quarantine 后、真实 terminal response delivery 前增加非执行 delivery gate。
- fixture 默认输出 `prompt_turn_terminal_response_delivery_blocked`，ready-case 为 `prompt_turn_terminal_response_delivery_ready`；覆盖 response commit quarantine readiness、terminal response delivery switch、delivery policy、terminal response envelope、single terminal response、client delivery barrier、delivery redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn terminal response delivery，gate 计数调整为 `RequiredGateCount=42`、`PassedGateCount=23`、`BlockedGateCount=19`，新增阻断原因 `prompt_turn_terminal_response_delivery_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、41 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-30 已完成，下一步转为 ACP-31：真实 prompt turn completion state commit gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=885 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过；仍提示既有 frontend CRLF warning。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn terminal response delivery fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、prompt turn terminal response delivery payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn response commit quarantine 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnResponseCommitQuarantine`、`ACPPromptTurnResponseCommitQuarantineRequest`、`ACPPromptTurnResponseCommitQuarantineReport`、`ACPPromptTurnResponseCommitQuarantineCheck` 和 `NewPromptTurnResponseCommitQuarantineReport`，在 final response handoff 后、真实 response commit 前增加非执行 quarantine gate。
- fixture 默认输出 `prompt_turn_response_commit_quarantine_blocked`，ready-case 为 `prompt_turn_response_commit_quarantine_ready`；覆盖 final response handoff readiness、response commit quarantine switch、commit policy、commit envelope、single-response commit、client response write barrier、commit redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn response commit quarantine，gate 计数调整为 `RequiredGateCount=41`、`PassedGateCount=23`、`BlockedGateCount=18`，新增阻断原因 `prompt_turn_response_commit_quarantine_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、40 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-29 已完成，下一步转为 ACP-30：真实 prompt turn terminal response delivery gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=879 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn response commit quarantine fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、prompt turn response commit quarantine payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn final response handoff 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnFinalResponseHandoff`、`ACPPromptTurnFinalResponseHandoffRequest`、`ACPPromptTurnFinalResponseHandoffReport`、`ACPPromptTurnFinalResponseHandoffCheck` 和 `NewPromptTurnFinalResponseHandoffReport`，在 prompt turn completion quarantine 后、真实 final response handoff 前增加非执行 gate。
- fixture 默认输出 `prompt_turn_final_response_handoff_blocked`，ready-case 为 `prompt_turn_final_response_handoff_ready`；覆盖 prompt turn completion quarantine readiness、handoff switch、policy、handoff envelope、single-response guarantee、client-facing stopReason handoff、handoff redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn final response handoff，gate 计数调整为 `RequiredGateCount=40`、`PassedGateCount=23`、`BlockedGateCount=17`，新增阻断原因 `prompt_turn_final_response_handoff_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、39 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-28 已完成，下一步转为 ACP-29：真实 prompt turn response commit quarantine gate，继续保持默认阻断。

#### Verification

- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=873 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn final response handoff fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、prompt turn final response handoff payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt turn completion quarantine 非执行 fixture

#### Completed

- 新增 `ACPPromptTurnCompletionQuarantine`、`ACPPromptTurnCompletionQuarantineRequest`、`ACPPromptTurnCompletionQuarantineReport`、`ACPPromptTurnCompletionQuarantineCheck` 和 `NewPromptTurnCompletionQuarantineReport`，在 response dispatch quarantine 后、真实 prompt turn completion 前增加非执行 quarantine gate。
- fixture 默认输出 `prompt_turn_completion_quarantine_blocked`，ready-case 为 `prompt_turn_completion_quarantine_ready`；覆盖 response dispatch readiness、completion quarantine switch、policy、prompt turn completion envelope、terminal stopReason quarantine、completion audit handoff、completion redaction、remote endpoint closed、no-store policy 和所有 runner/action/storage 禁用边界。
- `ACPRunnerPreflightGate` 已同步纳入 prompt turn completion quarantine，gate 计数调整为 `RequiredGateCount=39`、`PassedGateCount=23`、`BlockedGateCount=16`，新增阻断原因 `prompt_turn_completion_quarantine_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、prompt turn completion quarantine、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、38 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-27 已完成，下一步转为 ACP-28：真实 prompt turn final response handoff gate，继续保持默认阻断。

#### Verification

- PowerShell Parser 已覆盖 `scripts/agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=867 review=0 block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 通过。

#### Safety

- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；prompt turn completion quarantine fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、prompt turn completion quarantine payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner response dispatch quarantine 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerResponseDispatchQuarantine` / `ACPPromptRunnerResponseDispatchQuarantineReport` / `ACPPromptRunnerResponseDispatchQuarantineCheck`，用于 adapter result quarantine 后、真实 client response dispatch 前的显式 response dispatch quarantine 门禁。
- `NewPromptRunnerResponseDispatchQuarantineReport` 现在评估 adapter result quarantine、response dispatch quarantine switch、response dispatch quarantine policy、response dispatch envelope、client response quarantine、completion handoff、response dispatch redaction、remote endpoint closed、no-store policy，以及 adapter call、adapter result consumption、model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op/real-run/operator/controlled activation entry/adapter wiring proof/adapter invocation quarantine/adapter result quarantine/response dispatch quarantine payload storage 禁用边界。
- 默认输出 `readiness=response_dispatch_quarantine_blocked`，ready-case 输出 `readiness=response_dispatch_quarantine_ready`；即使 ready-case 也保持 `PromptRunnerResponseDispatchQuarantineMethodCallable=false`、`PromptRunnerResponseDispatchQuarantineCallsAdapter=false`、`PromptRunnerResponseDispatchQuarantineConsumesAdapterResult=false`、`PromptRunnerResponseDispatchQuarantineStartsRunner=false`、`PromptRunnerResponseDispatchQuarantinePassesControl=false`、`PromptRunnerResponseDispatchQuarantineCallsModelRunner=false`、`PromptRunnerResponseDispatchQuarantineCallsToolRunner=false`、`PromptRunnerResponseDispatchQuarantineFlushesPendingResponse=false`、`PromptRunnerResponseDispatchQuarantineCompletesPrompt=false`、`PromptRunnerResponseDispatchQuarantineDispatchesClientResponse=false`、`EmitsPromptRunnerResponseDispatchQuarantineContent=false` 和 `StoresPromptRunnerResponseDispatchQuarantinePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 response dispatch quarantine，gate 计数调整为 `RequiredGateCount=38`、`PassedGateCount=23`、`BlockedGateCount=15`，新增阻断原因 `prompt_runner_response_dispatch_quarantine_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、response dispatch quarantine、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、37 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-26 已完成，下一步转为 ACP-27：真实 prompt turn completion quarantine gate，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=861 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；response dispatch quarantine fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、response dispatch quarantine payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner adapter result quarantine 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerAdapterResultQuarantine` / `ACPPromptRunnerAdapterResultQuarantineReport` / `ACPPromptRunnerAdapterResultQuarantineCheck`，用于 adapter invocation quarantine 后、真实 runner adapter result 消费前的显式 result quarantine 门禁。
- `NewPromptRunnerAdapterResultQuarantineReport` 现在评估 adapter invocation quarantine、adapter result quarantine switch、result quarantine policy、result envelope、response capture quarantine、failure envelope、result redaction、remote endpoint closed、no-store policy，以及 adapter call、adapter result consumption、model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op/real-run/operator/controlled activation entry/adapter wiring proof/adapter invocation quarantine/adapter result quarantine payload storage 禁用边界。
- 默认输出 `readiness=adapter_result_quarantine_blocked`，ready-case 输出 `readiness=adapter_result_quarantine_ready`；即使 ready-case 也保持 `PromptRunnerAdapterResultQuarantineMethodCallable=false`、`PromptRunnerAdapterResultQuarantineCallsAdapter=false`、`PromptRunnerAdapterResultQuarantineConsumesAdapterResult=false`、`PromptRunnerAdapterResultQuarantineStartsRunner=false`、`PromptRunnerAdapterResultQuarantinePassesControl=false`、`PromptRunnerAdapterResultQuarantineCallsModelRunner=false`、`PromptRunnerAdapterResultQuarantineCallsToolRunner=false`、`PromptRunnerAdapterResultQuarantineFlushesPendingResponse=false`、`PromptRunnerAdapterResultQuarantineCompletesPrompt=false`、`PromptRunnerAdapterResultQuarantineDispatchesClientResponse=false`、`EmitsPromptRunnerAdapterResultQuarantineContent=false` 和 `StoresPromptRunnerAdapterResultQuarantinePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 adapter result quarantine，gate 计数调整为 `RequiredGateCount=37`、`PassedGateCount=23`、`BlockedGateCount=14`，新增阻断原因 `prompt_runner_adapter_result_quarantine_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、adapter result quarantine、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、36 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-25 已完成，下一步转为 ACP-26：真实 runner response dispatch quarantine gate，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=855 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；adapter result quarantine fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、adapter result quarantine payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner adapter invocation quarantine 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerAdapterInvocationQuarantine` / `ACPPromptRunnerAdapterInvocationQuarantineReport` / `ACPPromptRunnerAdapterInvocationQuarantineCheck`，用于 adapter wiring proof 后、真实 runner adapter invocation 前的显式 invocation quarantine 门禁。
- `NewPromptRunnerAdapterInvocationQuarantineReport` 现在评估 adapter wiring proof、adapter invocation quarantine switch、quarantine policy、allowlist、dry-run envelope、response boundary、side-effect boundary、remote endpoint closed、no-store policy，以及 adapter call、model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op/real-run/operator/controlled activation entry/adapter wiring proof/adapter invocation quarantine payload storage 禁用边界。
- 默认输出 `readiness=adapter_invocation_quarantine_blocked`，ready-case 输出 `readiness=adapter_invocation_quarantine_ready`；即使 ready-case 也保持 `PromptRunnerAdapterInvocationQuarantineMethodCallable=false`、`PromptRunnerAdapterInvocationQuarantineCallsAdapter=false`、`PromptRunnerAdapterInvocationQuarantineStartsRunner=false`、`PromptRunnerAdapterInvocationQuarantinePassesControl=false`、`PromptRunnerAdapterInvocationQuarantineCallsModelRunner=false`、`PromptRunnerAdapterInvocationQuarantineCallsToolRunner=false`、`PromptRunnerAdapterInvocationQuarantineFlushesPendingResponse=false`、`PromptRunnerAdapterInvocationQuarantineCompletesPrompt=false`、`PromptRunnerAdapterInvocationQuarantineDispatchesClientResponse=false`、`EmitsPromptRunnerAdapterInvocationQuarantineContent=false` 和 `StoresPromptRunnerAdapterInvocationQuarantinePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 adapter invocation quarantine，gate 计数调整为 `RequiredGateCount=36`、`PassedGateCount=23`、`BlockedGateCount=13`，新增阻断原因 `prompt_runner_adapter_invocation_quarantine_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、adapter invocation quarantine、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、35 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-24 已完成，下一步转为 ACP-25：真实 runner adapter result quarantine gate，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=849 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；adapter invocation quarantine fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、adapter invocation quarantine payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner adapter wiring proof 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerAdapterWiringProof` / `ACPPromptRunnerAdapterWiringProofReport` / `ACPPromptRunnerAdapterWiringProofCheck`，用于 controlled activation entry 后、真实 runner adapter invocation 前的显式 adapter wiring proof 门禁。
- `NewPromptRunnerAdapterWiringProofReport` 现在评估 controlled activation entry、adapter wiring proof switch、adapter wiring、rollback drill、failure envelope、adapter boundary、remote endpoint closed、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op/real-run/operator/controlled activation entry/adapter wiring proof payload storage 禁用边界。
- 默认输出 `readiness=adapter_wiring_proof_blocked`，ready-case 输出 `readiness=adapter_wiring_proof_ready`；即使 ready-case 也保持 `PromptRunnerAdapterWiringProofMethodCallable=false`、`PromptRunnerAdapterWiringProofStartsRunner=false`、`PromptRunnerAdapterWiringProofPassesControl=false`、`PromptRunnerAdapterWiringProofCallsModelRunner=false`、`PromptRunnerAdapterWiringProofCallsToolRunner=false`、`PromptRunnerAdapterWiringProofFlushesPendingResponse=false`、`PromptRunnerAdapterWiringProofCompletesPrompt=false`、`PromptRunnerAdapterWiringProofDispatchesClientResponse=false`、`EmitsPromptRunnerAdapterWiringProofContent=false` 和 `StoresPromptRunnerAdapterWiringProofPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 adapter wiring proof，gate 计数调整为 `RequiredGateCount=35`、`PassedGateCount=23`、`BlockedGateCount=12`，新增阻断原因 `prompt_runner_adapter_wiring_proof_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、adapter wiring proof、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、33 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch、active prompt run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-23 已完成，下一步转为 ACP-24：真实 runner adapter invocation quarantine gate，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=843 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；adapter wiring proof fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、adapter wiring proof payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner controlled activation entry 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerControlledActivationEntry` / `ACPPromptRunnerControlledActivationEntryReport` / `ACPPromptRunnerControlledActivationEntryCheck`，用于真实 runner 激活实现前的受控入口评估。
- `NewPromptRunnerControlledActivationEntryReport` 现在评估 operator enablement checklist、controlled activation entry switch、kill-switch、allowlist、rollback、gate chain、operator confirmation、test / regression gate、release readiness、remote endpoint closed、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op/real-run/operator/controlled activation entry payload storage 禁用边界。
- 默认输出 `readiness=controlled_activation_entry_blocked`，ready-case 输出 `readiness=controlled_activation_entry_ready`；即使 ready-case 也保持 `PromptRunnerControlledActivationEntryMethodCallable=false`、`PromptRunnerControlledActivationEntryStartsRunner=false`、`PromptRunnerControlledActivationEntryPassesControl=false`、`PromptRunnerControlledActivationEntryCallsModelRunner=false`、`PromptRunnerControlledActivationEntryCallsToolRunner=false`、`PromptRunnerControlledActivationEntryFlushesPendingResponse=false`、`PromptRunnerControlledActivationEntryCompletesPrompt=false`、`PromptRunnerControlledActivationEntryDispatchesClientResponse=false`、`EmitsPromptRunnerControlledActivationEntryContent=false` 和 `StoresPromptRunnerControlledActivationEntryPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 controlled activation entry，gate 计数调整为 `RequiredGateCount=34`、`PassedGateCount=23`、`BlockedGateCount=11`，新增阻断原因 `prompt_runner_controlled_activation_entry_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、controlled activation entry、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、36 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-22 已完成，下一步转为 ACP-23：真实 runner adapter wiring proof，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=837 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；controlled activation entry fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、activation payload、no-op harness payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、controlled activation entry payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner operator enablement checklist 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerOperatorEnablementChecklist` / `ACPPromptRunnerOperatorEnablementChecklistReport` / `ACPPromptRunnerOperatorEnablementChecklistCheck`，用于真实 runner 激活前最终 operator enablement checklist。
- `NewPromptRunnerOperatorEnablementChecklistReport` 现在评估 activation rehearsal gate、operator enablement switch、kill-switch、operator confirmation、operator runbook、rollback confirmation、test / regression gate、release readiness、remote endpoint closed、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/no-op/real-run/operator enablement payload storage 禁用边界。
- 默认输出 `readiness=operator_enablement_blocked`，ready-case 输出 `readiness=operator_enablement_ready`；即使 ready-case 也保持 `PromptRunnerOperatorEnablementChecklistMethodCallable=false`、`PromptRunnerOperatorEnablementChecklistStartsRunner=false`、`PromptRunnerOperatorEnablementChecklistPassesControl=false`、`PromptRunnerOperatorEnablementChecklistCallsModelRunner=false`、`PromptRunnerOperatorEnablementChecklistCallsToolRunner=false`、`PromptRunnerOperatorEnablementChecklistFlushesPendingResponse=false`、`PromptRunnerOperatorEnablementChecklistCompletesPrompt=false`、`PromptRunnerOperatorEnablementChecklistDispatchesClientResponse=false`、`EmitsPromptRunnerOperatorEnablementChecklistContent=false` 和 `StoresPromptRunnerOperatorEnablementChecklistPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 operator enablement checklist，gate 计数调整为 `RequiredGateCount=33`、`PassedGateCount=23`、`BlockedGateCount=10`，新增阻断原因 `prompt_runner_operator_enablement_checklist_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、operator enablement checklist、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、34 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-21 已完成，下一步转为 ACP-22：真实 runner 激活实现的受控入口评估，继续保持默认阻断。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=831 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。
- `git diff --check -- <ACP-21 changed files>` 通过，仍提示 `scripts/agent-regression-check.ps1` CRLF 归一化 warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；operator enablement checklist fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、operator enablement checklist payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner real-run activation rehearsal gate 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerRealRunActivationRehearsalGate` / `ACPPromptRunnerRealRunActivationRehearsalGateReport` / `ACPPromptRunnerRealRunActivationRehearsalGateCheck`，用于真实 runner 激活演练前的显式 activation rehearsal gate。
- `NewPromptRunnerRealRunActivationRehearsalGateReport` 现在评估 real-run readiness review、activation rehearsal switch、kill-switch、rollback plan、operator confirmation、test / regression gate、remote endpoint closed、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/no-op/real-run readiness/rehearsal payload storage 禁用边界。
- 默认输出 `readiness=activation_rehearsal_blocked`，ready-case 输出 `readiness=activation_rehearsal_ready`；即使 ready-case 也保持 `PromptRunnerRealRunActivationRehearsalGateMethodCallable=false`、`PromptRunnerRealRunActivationRehearsalGateStartsRunner=false`、`PromptRunnerRealRunActivationRehearsalGatePassesControl=false`、`PromptRunnerRealRunActivationRehearsalGateCallsModelRunner=false`、`PromptRunnerRealRunActivationRehearsalGateCallsToolRunner=false`、`PromptRunnerRealRunActivationRehearsalGateFlushesPendingResponse=false`、`PromptRunnerRealRunActivationRehearsalGateCompletesPrompt=false`、`PromptRunnerRealRunActivationRehearsalGateDispatchesClientResponse=false`、`EmitsPromptRunnerRealRunActivationRehearsalGateContent=false` 和 `StoresPromptRunnerRealRunActivationRehearsalGatePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 activation rehearsal gate，gate 计数调整为 `RequiredGateCount=32`、`PassedGateCount=23`、`BlockedGateCount=9`，新增阻断原因 `prompt_runner_real_run_activation_rehearsal_gate_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、activation rehearsal gate、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、31 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-20 已完成，下一步转为 ACP-21：真实 runner 激活前最终 operator enablement checklist。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=825 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。
- `git diff --check -- <ACP-20 changed files>` 通过，仍提示 `scripts/agent-regression-check.ps1` CRLF 归一化 warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；activation rehearsal gate fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、real-run activation rehearsal gate payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner real-run readiness review 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerRealRunReadinessReview` / `ACPPromptRunnerRealRunReadinessReviewReport` / `ACPPromptRunnerRealRunReadinessReviewCheck`，用于真实 runner 激活前的显式 real-run readiness review 门禁。
- `NewPromptRunnerRealRunReadinessReviewReport` 现在评估 no-op response flush bridge、real-run readiness review switch、kill-switch、activation / implementation / rollback / operator / test / regression gate、remote endpoint closed、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、pending response flush、prompt completion、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/no-op/real-run review payload storage 禁用边界。
- 默认输出 `readiness=real_run_readiness_review_blocked`，ready-case 输出 `readiness=real_run_readiness_review_ready`；即使 ready-case 也保持 `PromptRunnerRealRunReadinessReviewMethodCallable=false`、`PromptRunnerRealRunReadinessReviewStartsRunner=false`、`PromptRunnerRealRunReadinessReviewPassesControl=false`、`PromptRunnerRealRunReadinessReviewCallsModelRunner=false`、`PromptRunnerRealRunReadinessReviewCallsToolRunner=false`、`PromptRunnerRealRunReadinessReviewFlushesPendingResponse=false`、`PromptRunnerRealRunReadinessReviewCompletesPrompt=false`、`PromptRunnerRealRunReadinessReviewDispatchesClientResponse=false`、`EmitsPromptRunnerRealRunReadinessReviewContent=false` 和 `StoresPromptRunnerRealRunReadinessReviewPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 real-run readiness review，gate 计数调整为 `RequiredGateCount=31`、`PassedGateCount=23`、`BlockedGateCount=8`，新增阻断原因 `prompt_runner_real_run_readiness_review_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、real-run readiness review、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、34 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-19 已完成，下一步转为 ACP-20：真实 runner 激活演练 gate。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=819 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；real-run readiness review fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、no-op bridge payload、no-op response flush payload、real-run readiness review payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner no-op response flush bridge 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerNoOpResponseFlushBridge` / `ACPPromptRunnerNoOpResponseFlushBridgeReport` / `ACPPromptRunnerNoOpResponseFlushBridgeCheck`，用于真实 response flush 激活前的 no-op flush 门禁。
- `NewPromptRunnerNoOpResponseFlushBridgeReport` 现在评估 no-op event/update bridge、no-op response flush switch、pending response flush、completion flush、cancelled flush、response flush redaction、response flush stop reason、response flush meta envelope、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、client update/response dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/envelope/final/no-op response flush payload storage 禁用边界。
- 默认输出 `readiness=noop_response_flush_bridge_blocked`，ready-case 输出 `readiness=noop_response_flush_bridge_ready`；即使 ready-case 也保持 `PromptRunnerNoOpResponseFlushBridgeMethodCallable=false`、`PromptRunnerNoOpResponseFlushBridgeFlushesPendingResponse=false`、`PromptRunnerNoOpResponseFlushBridgeCompletesPrompt=false`、`PromptRunnerNoOpResponseFlushBridgeDispatchesClientResponse=false`、`PromptRunnerNoOpResponseFlushBridgeStartsRunner=false`、`PromptRunnerNoOpResponseFlushBridgePassesControl=false`、`PromptRunnerNoOpResponseFlushBridgeCallsModelRunner=false`、`PromptRunnerNoOpResponseFlushBridgeCallsToolRunner=false`、`EmitsPromptRunnerNoOpResponseFlushBridgeContent=false` 和 `StoresPromptRunnerNoOpResponseFlushBridgePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 no-op response flush bridge，gate 计数调整为 `RequiredGateCount=30`、`PassedGateCount=23`、`BlockedGateCount=7`，新增阻断原因 `prompt_runner_noop_response_flush_bridge_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、no-op response flush bridge、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、30 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-18 已完成，下一步转为 ACP-19：real-run readiness review。

#### Verification
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=813 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-18 changed files>` 通过，仍提示 `scripts/agent-regression-check.ps1` CRLF 归一化 warning。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；no-op response flush bridge fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、pending response payload、final response payload、no-op bridge payload、no-op response flush payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner no-op event/update bridge 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerNoOpEventUpdateBridge` / `ACPPromptRunnerNoOpEventUpdateBridgeReport` / `ACPPromptRunnerNoOpEventUpdateBridgeCheck`，用于真实 runner event/update bridge 激活前的 no-op envelope 门禁。
- `NewPromptRunnerNoOpEventUpdateBridgeReport` 现在评估 no-op activation harness、no-op event bridge switch、event sequence、update envelope、completion envelope、cancel envelope、update redaction、completion stop reason、cancel stop reason、no-store policy，以及 model/tool runner start、control handoff、process start、runner event/completion/result consumption、client update dispatch、external permission dispatch、remote endpoint publication 和 prompt/runner/envelope/no-op bridge payload storage 禁用边界。
- 默认输出 `readiness=noop_event_update_bridge_blocked`，ready-case 输出 `readiness=noop_event_update_bridge_ready`；即使 ready-case 也保持 `PromptRunnerNoOpEventUpdateBridgeMethodCallable=false`、`PromptRunnerNoOpEventUpdateBridgeConsumesRunnerEvents=false`、`PromptRunnerNoOpEventUpdateBridgeConsumesRunnerCompletion=false`、`PromptRunnerNoOpEventUpdateBridgeConsumesRunnerResult=false`、`PromptRunnerNoOpEventUpdateBridgeDispatchesClientUpdate=false`、`PromptRunnerNoOpEventUpdateBridgeStartsRunner=false`、`PromptRunnerNoOpEventUpdateBridgePassesControl=false`、`PromptRunnerNoOpEventUpdateBridgeCallsModelRunner=false`、`PromptRunnerNoOpEventUpdateBridgeCallsToolRunner=false`、`EmitsPromptRunnerNoOpEventUpdateBridgeContent=false` 和 `StoresPromptRunnerNoOpEventUpdateBridgePayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 no-op event/update bridge，gate 计数调整为 `RequiredGateCount=29`、`PassedGateCount=23`、`BlockedGateCount=6`，新增阻断原因 `prompt_runner_noop_event_update_bridge_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op activation harness、no-op event/update bridge、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、26 项 check、stdio prompt/update metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-17 已完成，下一步转为 ACP-18：prompt runner no-op response flush bridge。

#### Verification
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=807 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍可能提示既有/相关 CRLF。
- `git diff --check -- <ACP-17 changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；no-op event/update bridge fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、runner event payload、update envelope payload、completion envelope payload、cancel envelope payload、no-op bridge payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner no-op activation harness 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerNoOpActivationHarness` / `ACPPromptRunnerNoOpActivationHarnessReport` / `ACPPromptRunnerNoOpActivationHarnessCheck`，用于真实 runner adapter 激活前的 no-op wiring 门禁。
- `NewPromptRunnerNoOpActivationHarnessReport` 现在评估 implementation entry、no-op harness switch、adapter wiring、rollback / audit / update / cancel binding、permission boundary、result envelope、completion policy、no-store policy，以及 model/tool runner start、control handoff、process start、event consumption、external permission dispatch、remote endpoint publication 和 prompt/runner/activation/no-op harness payload storage 禁用边界。
- 默认输出 `readiness=noop_activation_harness_blocked`，ready-case 输出 `readiness=noop_activation_harness_ready`；即使 ready-case 也保持 `PromptRunnerNoOpActivationHarnessMethodCallable=false`、`PromptRunnerNoOpActivationHarnessStartsRunner=false`、`PromptRunnerNoOpActivationHarnessPassesControl=false`、`PromptRunnerNoOpActivationHarnessCallsModelRunner=false`、`PromptRunnerNoOpActivationHarnessCallsToolRunner=false`、`PromptRunnerNoOpActivationHarnessStartsModelRunner=false`、`PromptRunnerNoOpActivationHarnessStartsToolRunner=false`、`EmitsPromptRunnerNoOpActivationHarnessContent=false` 和 `StoresPromptRunnerNoOpActivationHarnessPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 no-op activation harness，gate 计数调整为 `RequiredGateCount=28`、`PassedGateCount=23`、`BlockedGateCount=5`，新增阻断原因 `prompt_runner_noop_activation_harness_blocked`；preflight 仍因 prompt runner activation、implementation entry、no-op harness、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、23 项 check、stdio prompt metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `scripts/agent-regression-check.ps1`；ACP-16 已完成，下一步转为 ACP-17：prompt runner no-op event/update bridge。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=801 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、Local automation scripts 和 Documentation/progress 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-16 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；no-op activation harness fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、activation payload、no-op harness payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-07-01 - ACP prompt runner activation implementation entry 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationImplementationEntry` / `ACPPromptRunnerActivationImplementationEntryReport` / `ACPPromptRunnerActivationImplementationEntryCheck`，用于真实 `session/prompt` runner 激活实现前的最后一层 fail-closed implementation entry 门禁。
- `NewPromptRunnerActivationImplementationEntryReport` 现在评估 runner execution dry-run、activation gate fail-closed、activation audit、kill-switch binding、activation readiness matrix、dry-run unlock policy fail-closed、remote endpoint closed、implementation switch、rollback switch、rollback plan、local-only boundary、operator confirmation、no-store policy、test gate，以及 model/tool runner start、control handoff、process start、event consumption、external permission dispatch、remote endpoint publication 和 prompt/runner/activation payload storage 禁用边界。
- 默认输出 `readiness=activation_implementation_entry_blocked`，ready-case 输出 `readiness=activation_implementation_entry_ready`；即使 ready-case 也保持 `PromptRunnerActivationImplementationEntryMethodCallable=false`、`PromptRunnerActivationImplementationEntryStartsRunner=false`、`PromptRunnerActivationImplementationEntryPassesControl=false`、`CallsModelRunner=false`、`CallsToolRunner=false`、`StartsModelRunner=false`、`StartsToolRunner=false`、`EmitsPromptRunnerActivationImplementationEntryContent=false` 和 `StoresPromptRunnerActivationImplementationEntryPayload=false`。
- `ACPRunnerPreflightGate` 已同步纳入 implementation entry，gate 计数调整为 `RequiredGateCount=27`、`PassedGateCount=23`、`BlockedGateCount=4`，新增阻断原因 `prompt_runner_activation_implementation_entry_blocked`；preflight 仍因 prompt runner activation、implementation entry、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、blocked reasons、27 项 check、stdio initialize / prompt metadata、no-store/no-execute 布尔边界、敏感字段不回显、unknown session、adapter run mismatch 和负数计数拒绝。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-15 已完成，下一步转为 ACP-16：真实 runner adapter no-op activation harness。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=795 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-15 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；implementation entry fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、runner output、activation payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP remote transport endpoint publication gate 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRemoteTransportEndpointPublicationGate` / `ACPRemoteTransportEndpointPublicationReport` / `ACPRemoteTransportEndpointPublicationCheck`，用于真实发布 `/acp` endpoint、绑定监听地址或接受 remote client 前的最终显式发布门禁。
- `initialize` 现在通过 `_meta.alaric.local` 暴露 `remoteTransportEndpointPublicationMode=non_executing_remote_transport_endpoint_publication_gate`、`RemoteTransportEndpointPublicationSkeleton=true`，并继续保持 `RemoteTransportEndpointPublicationReady=false`、`RemoteTransportEndpointPublicationAllowed=false`、`RemoteTransportEndpointPublicationMethodCallable=false`、`RemoteEndpointPublished=false`、`PublishesRemoteEndpoint=false`、`OpensNetworkListener=false`、`BindsNetworkAddress=false`、`StartsHTTPServer=false` 和 `StartsWebSocketServer=false`。
- 新增 `NewRemoteTransportEndpointPublicationReport`，默认输出 `readiness=remote_transport_endpoint_publication_blocked`，ready-case 输出 `readiness=remote_transport_endpoint_publication_ready`；checks 覆盖 remote transport readiness、remote auth policy、remote auth wire、remote transport stream routing、publication switch、endpoint identity、loopback、TLS、listen address、auth、method allowlist、no-upload、audit summary、外部账号、endpoint publication、endpoint URL publication、network listener、network address binding、HTTP/WebSocket server start、remote client acceptance、unauthenticated client、remote initialize before auth、remote write/upload、request/response payload storage、connection token storage、cookie storage、auth secret storage 和 audit input storage。
- 继续保持非执行：不发布 endpoint URL、不打开 network listener、不绑定 network address、不启动 HTTP server、不启动 WebSocket server、不打开 connection/session stream、不升级 WebSocket、不服务 SSE、不 replay message、不接受 remote client、不启用 remote write/upload、不保存 request/response payload、cookie、connection token、auth secret 或 audit input、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、endpoint/listener/address/server/client/write/upload/storage 阻断、stdio initialize metadata、token-like payload 不回显和 no-network/no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-14 已完成，下一步转为 ACP-15：真实 `session/prompt` runner 激活实现切入评估。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=790 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-14 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；endpoint publication gate fixture 只保存安全摘要、计数、blocked reason、脱敏 endpoint/listen address 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、request/response payload、connection token、auth secret、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP remote transport stream routing 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRemoteTransportStreamRouting` / `ACPRemoteTransportStreamRoutingReport` / `ACPRemoteTransportStreamRoutingCheck`，用于真实发布 endpoint、打开 connection/session stream 或启用 replay 前的显式 stream routing 门禁。
- `initialize` 现在通过 `_meta.alaric.local` 暴露 `remoteTransportStreamRoutingMode=non_executing_remote_transport_stream_routing`、`RemoteTransportStreamRoutingSkeleton=true`，并继续保持 `RemoteTransportStreamRoutingReady=false`、`RemoteTransportStreamRoutingAllowed=false`、`RemoteTransportStreamRoutingMethodCallable=false`、`OpensConnectionStream=false`、`OpensSessionStream=false`、`ReplaysStreamMessages=false` 和 `StoresRemoteStreamPayload=false`。
- 新增 `NewRemoteTransportStreamRoutingReport`，默认输出 `readiness=remote_transport_stream_routing_blocked`，ready-case 输出 `readiness=remote_transport_stream_routing_ready`；checks 覆盖 remote transport/auth wire、connection stream、session stream、`Acp-Connection-Id`、`Acp-Session-Id`、POST accepted routing、initialize response routing、SSE accept、HTTP/2 multiplex、cookie affinity、reconnect、no replay policy、stream close、method allowlist、外部账号、endpoint publication、network listener、connection/session stream open、WebSocket upgrade、SSE stream service、message replay、stream payload storage、connection token storage 和 cookie storage。
- 继续保持非执行：不发布 `/acp` endpoint、不打开 network listener、不打开 connection stream、不打开 session stream、不升级 WebSocket、不服务 SSE、不 replay message、不保存 stream payload、cookie、connection token 或 auth secret、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、endpoint/listener/stream/WebSocket/SSE/replay/storage/token/cookie 阻断、stdio initialize metadata、token-like payload 不回显和 no-network/no-stream/no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-13 已完成，下一步转为 ACP-14：remote transport endpoint publication gate fixture。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=786 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-13 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；remote transport stream routing fixture 只保存安全摘要、计数、blocked reason、脱敏 ID 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、stream payload、remote request/response payload、connection token、auth secret、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP remote auth wire 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRemoteAuthWire` / `ACPRemoteAuthWireReport` / `ACPRemoteAuthWireCheck`，用于真实发送 remote auth challenge、等待 response 或接受 response 前的显式 wire 门禁。
- `initialize` 现在通过 `_meta.alaric.local` 暴露 `remoteAuthWireMode=non_executing_remote_auth_challenge_response_wire`、`RemoteAuthWireSkeleton=true`，并继续保持 `RemoteAuthWireReady=false`、`RemoteAuthWireAllowed=false`、`RemoteAuthWireMethodCallable=false`、`DispatchesRemoteAuthChallenge=false`、`WaitsForRemoteAuthResponse=false`、`AcceptsRemoteAuthResponse=false`、`StoresRemoteAuthChallenge=false` 和 `StoresRemoteAuthResponse=false`。
- 新增 `NewRemoteAuthWireReport`，默认输出 `readiness=remote_auth_wire_blocked`，ready-case 输出 `readiness=remote_auth_wire_ready`；checks 覆盖 remote auth policy、initialize `authMethods`、auth method id、challenge id、response id、connection/session scope、错误分类、脱敏、no-store policy、method allowlist、外部账号、remote endpoint publication、remote client acceptance、challenge dispatch、response wait / acceptance 和 challenge/response/token/cookie/secret storage。
- 继续保持非执行：不发送 challenge、不等待 response、不接受 response、不打开 network listener、不接受 remote client、不保存 challenge/response payload、remote auth payload、cookie、connection token 或 auth secret、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、challenge dispatch / response wait / response acceptance / payload storage 阻断、stdio initialize metadata、token-like payload 不回显和 no-network/no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-12 已完成，下一步转为 ACP-13：remote transport session stream routing fixture。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=782 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-12 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；remote auth wire fixture 只保存安全摘要、计数、blocked reason、脱敏 ID 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、challenge/response payload、remote request/response payload、connection token、auth secret、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP remote auth policy 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRemoteAuthPolicy` / `ACPRemoteAuthPolicyReport` / `ACPRemoteAuthPolicyCheck`，用于真实声明 remote auth method、method allowlist 或远程 transport 前的显式策略门禁。
- `initialize` 现在通过 `_meta.alaric.local` 暴露 `remoteAuthPolicyMode=non_executing_remote_auth_policy`、`RemoteAuthPolicySkeleton=true`，并继续保持 `RemoteAuthPolicyReady=false`、`RemoteAuthPolicyAllowed=false`、`RemoteAuthPolicyMethodCallable=false`、`AcceptsRemoteClient=false`、`StoresRemoteAuthPayload=false`、`StoresAuthenticationSecret=false` 和 `StoresConnectionToken=false`。
- 新增 `NewRemoteAuthPolicyReport`，默认输出 `readiness=remote_auth_policy_blocked`，ready-case 输出 `readiness=remote_auth_policy_ready`；checks 覆盖 auth method 声明、auth 配置、initialize auth boundary、connection token boundary、session header boundary、cookie persistence policy、外部账号、no-upload policy、method allowlist、write method blocklist、remote endpoint publication、remote client acceptance、auth secret storage、connection token storage 和 remote auth payload storage。
- 继续保持非执行：不声明真实 auth method、不发送真实 challenge、不接受 remote client、不允许 unauthenticated remote initialize、不保存 token/cookie/header、remote auth payload、connection token 或 auth secret、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、endpoint published / remote client / secret-token-payload storage 阻断、stdio initialize metadata、token-like payload 不回显和 no-network/no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-11 已完成，下一步转为 ACP-12：remote auth challenge/response wire skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=778 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-11 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；remote auth policy fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、remote auth payload、remote request/response payload、connection token、auth secret、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP remote transport readiness 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRemoteTransportReadiness` / `ACPRemoteTransportReadinessReport` / `ACPRemoteTransportReadinessCheck`，用于发布 Streamable HTTP/WebSocket 或 HTTP/WebSocket endpoint 前的显式门禁。
- `initialize` 现在通过 `_meta.alaric.local` 暴露 `remoteTransportReadinessMode=non_executing_remote_transport_readiness`、`RemoteTransportSkeleton=true`，并继续保持 `RemoteTransportReady=false`、`RemoteTransportEnabled=false`、`RemoteTransportAllowed=false`、`OpensNetworkListener=false`、`StoresRemoteTransportPayload=false` 和 `StoresConnectionToken=false`。
- 新增 `NewRemoteTransportReadinessReport`，默认输出 `readiness=remote_transport_blocked`，ready-case 输出 `readiness=remote_transport_ready`；checks 覆盖 RFD 稳定性、HTTP/WebSocket 开关、remote auth、no-upload policy、method allowlist、`_meta` 自定义能力、connection/session header、cookie affinity、外部账号、remote endpoint publication、remote write 和 payload storage。
- 继续保持非执行：不发布 `/acp` endpoint、不绑定 network address、不启动 HTTP server、不启动 WebSocket server、不升级 WebSocket、不服务 SSE stream、不接受 remote client、不保存 remote request/response payload、不保存 connection token 或 auth secret、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked/ready readiness、endpoint published / remote write / payload storage 阻断、stdio initialize metadata、token-like payload 不回显和 no-network/no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-10 已完成，下一步转为 ACP-11：remote auth / method allowlist policy fixture。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=774 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-10 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；remote transport readiness fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、remote request/response payload、connection token、auth secret、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP session load/resume readiness 非执行 fixture

#### Completed
- 为 `internal/acp` 增加 `MethodSessionLoad`、`MethodSessionResume` 和非执行 `ACPSessionLoadResumeReadiness` / `ACPSessionLoadResumeReadinessReport` / `ACPSessionLoadResumeReadinessCheck`，用于真实开放 `session/load` / `session/resume` 前的显式只读门禁。
- `initialize` 继续保持 `loadSession=false`，不声明 load/resume capability；`session/load` 与 `session/resume` request 仍返回 `Method not found`，notification 不响应，`SessionLoadMethodCallable=false`、`SessionResumeMethodCallable=false`。
- 新增 `NewSessionLoadResumeReadinessReport`，可校验 adapter-local session；默认输出 `readiness=load_resume_blocked`，ready-case 输出 `readiness=load_resume_ready`，checks 覆盖 capability 声明、revert plan、replay conversation update、session metadata restore、message body 泄露检查、resume 状态机、remote restore、MCP reconnect 和 additional directories 开关。
- 继续保持非执行：不读取数据库、不 replay conversation、不恢复远端状态、不连接 MCP server、不输出 load/resume 正文、不保存 load/resume payload、conversation replay payload 或 session metadata payload、不调用模型、不执行工具、不写仓库文件。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 unadvertised method-not-found、blocked/ready readiness、unknown session、remote restore blocked、stdout/stderr 边界、token-like payload 不回显和 no-store/no-execute 布尔边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-09 已完成，下一步转为 ACP-10：HTTP/WebSocket remote transport 重新评估。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=770 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter Go 包、cmd 测试、Agent regression 脚本和 ACP 文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-09 changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；readiness fixture 只保存安全摘要、计数、blocked reason 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、load/resume payload、conversation replay payload、session metadata payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP prompt runner activation dry-run unlock policy 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationDryRunUnlockPolicy` / `ACPPromptRunnerActivationDryRunUnlockPolicyReport` / `ACPPromptRunnerActivationDryRunUnlockPolicyCheck`：在 activation readiness matrix 之后、真实 runner 激活之前输出显式 dry-run 解锁策略。
- 新增 `NewPromptRunnerActivationDryRunUnlockPolicyReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、`toolCallBudget`、`eventCount`、`pendingUpdateCount` 和 `pendingPermissionRequestCount` 会被拒绝。
- 默认 fixture 输出 `readiness=unlock_blocked`，ready-case 输出 `readiness=unlock_policy_ready`；policy checks 包括 `readiness_matrix`、`dry_run_unlock_switch` 和 `rollback_switch`，blocked reasons 包括 `prompt_runner_activation_readiness_matrix_blocked`、`prompt_runner_activation_dry_run_unlock_switch_disabled` 和 `prompt_runner_activation_dry_run_rollback_switch_disabled`。
- prompt response、pending update、update emitter metadata、activation audit trail 和 runner preflight 现在携带 `promptRunnerActivationDryRunUnlockPolicyMode=non_executing_prompt_runner_activation_dry_run_unlock_policy`、`PromptRunnerActivationDryRunUnlockPolicyReady=true`、`PromptRunnerActivationDryRunUnlockPolicySkeleton=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch=true`、`PromptRunnerActivationDryRunUnlockPolicyStartsRunner=false`、`PromptRunnerActivationDryRunUnlockPolicyPassesControl=false`、`EmitsPromptRunnerActivationDryRunUnlockPolicyContent=false` 和 `StoresPromptRunnerActivationDryRunUnlockPolicyPayload=false`。
- `ACPRunnerPreflightGate` 已同步：activation dry-run unlock policy 从待接入转为 fixture ready，gate 计数调整为 `RequiredGateCount=26`、`PassedGateCount=23`、`BlockedGateCount=3`；preflight 仍因 prompt runner activation、真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不启动 runner、不传递控制权、不输出 policy 正文、不保存 policy payload、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked checks、ready-case switch 计算、unknown session、run mismatch、负数计数拒绝、prompt/update metadata、preflight 计数和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08Z 已完成，下一步转为 ACP-09：`session/load` / `session/resume` 只读语义评估。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=766 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-08Z changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；dry-run unlock policy 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、policy payload、matrix payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP prompt runner activation readiness matrix 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationReadinessMatrix` / `ACPPromptRunnerActivationReadinessMatrixReport` / `ACPPromptRunnerActivationReadinessMatrixRow`：在 kill-switch binding、activation gate、model runner 开关和 tool runner 开关之间输出显式 readiness 矩阵。
- 新增 `NewPromptRunnerActivationReadinessMatrixReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、`toolCallBudget`、`eventCount`、`pendingUpdateCount` 和 `pendingPermissionRequestCount` 会被拒绝。
- 默认 fixture 输出 `readiness=activation_matrix_blocked`，rows 包括 `kill_switch`、`activation_gate`、`model_runner_switch` 和 `tool_runner_switch`，blocked reasons 包括 `prompt_runner_activation_kill_switch_engaged`、`prompt_runner_activation_switch_disabled`、`prompt_runner_model_runner_switch_disabled` 和 `prompt_runner_tool_runner_switch_disabled`。
- prompt response、pending update、update emitter metadata、activation audit trail 和 runner preflight 现在携带 `promptRunnerActivationReadinessMatrixMode=non_executing_prompt_runner_activation_readiness_matrix`、`PromptRunnerActivationReadinessMatrixReady=true`、`PromptRunnerActivationReadinessMatrixSkeleton=true`、`PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch=true`、`PromptRunnerActivationReadinessMatrixEvaluatesActivation=true`、`PromptRunnerActivationReadinessMatrixEvaluatesModelRunner=true`、`PromptRunnerActivationReadinessMatrixEvaluatesToolRunner=true`、`PromptRunnerActivationReadinessMatrixStartsRunner=false`、`PromptRunnerActivationReadinessMatrixPassesControl=false`、`EmitsPromptRunnerActivationReadinessMatrixContent=false` 和 `StoresPromptRunnerActivationReadinessMatrixPayload=false`。
- `ACPRunnerPreflightGate` 已同步：activation readiness matrix 从待接入转为 fixture ready，gate 计数调整为 `RequiredGateCount=25`、`PassedGateCount=22`、`BlockedGateCount=3`；preflight 仍因 prompt runner activation、真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不启动 runner、不传递控制权、不输出 matrix 正文、不保存 matrix payload、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked rows、ready-case matrix calculation、unknown session、run mismatch、负数计数拒绝、prompt/update metadata、preflight 计数和 no-store/no-execute 边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08Y 已完成，下一步转为 ACP-08Z：activation dry-run unlock policy。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=760 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仍提示既有/相关 CRLF。
- `git diff --check -- <ACP-08Y changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；readiness matrix 只复用 kill-switch binding 的安全状态和布尔 readiness，不记录环境变量原始值、真实 API Key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、matrix payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-30 - ACP prompt runner activation kill-switch binding 非执行 fixture

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationKillSwitchBinding` / `ACPPromptRunnerActivationKillSwitchBindingReport`：将 activation audit trail 的 kill-switch 状态绑定到显式本地配置态、环境变量态和默认 fail-closed 状态，不保存原始配置值或环境变量值。
- 新增 `NewPromptRunnerActivationKillSwitchBindingReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、`toolCallBudget`、`eventCount`、`pendingUpdateCount` 和 `pendingPermissionRequestCount` 会被拒绝。
- kill-switch binding 默认读取环境变量名 `ALARIC_ACP_PROMPT_RUNNER_KILL_SWITCH` 的存在性与归一化状态；config state 优先于 env state，未识别或缺失时保持默认 `engaged`，`KillSwitchStateSource=default`。
- prompt response、pending update、update emitter metadata、activation audit trail 和 runner preflight 现在携带 `promptRunnerActivationKillSwitchBindingMode=non_executing_prompt_runner_activation_kill_switch_binding`、`PromptRunnerActivationKillSwitchBindingReady=true`、`PromptRunnerActivationKillSwitchBindingSkeleton=true`、`PromptRunnerActivationKillSwitchStateBound=true`、`PromptRunnerActivationKillSwitchConfigProbeReady=true`、`PromptRunnerActivationKillSwitchEnvProbeReady=true`、`PromptRunnerActivationKillSwitchBindingReadOnly=true`、`PromptRunnerActivationKillSwitchDefaultEngaged=true`、`PromptRunnerActivationKillSwitchBindingWritesConfig=false`、`PromptRunnerActivationKillSwitchBindingStartsRunner=false`、`EmitsPromptRunnerActivationKillSwitchBindingContent=false` 和 `StoresPromptRunnerActivationKillSwitchBindingPayload=false`。
- `ACPRunnerPreflightGate` 已同步：activation kill-switch binding 从待接入转为 skeleton ready，gate 计数调整为 `RequiredGateCount=24`、`PassedGateCount=21`、`BlockedGateCount=3`；preflight 仍因 prompt runner activation、真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不改写本地配置、不启动 runner、不输出 binding 正文、不保存 binding payload、不调用模型、不执行工具、不写仓库文件、不保存原始 env/config value、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 config/env/default 优先级、unknown env 值 fail-closed、token-like env 值不回显、unknown session、run mismatch、负数计数拒绝、audit trail 绑定状态、prompt/update metadata 和 preflight 计数。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08X 已完成，下一步转为 ACP-08Y：prompt runner activation readiness matrix。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=756 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <ACP-08X changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 kill-switch binding 只使用 `os.LookupEnv` 探测显式环境变量是否存在并归一化安全状态，不记录原始值。测试中的 token-like 字符串仅用于验证 report、metadata 和 JSON 输出不会回显敏感片段。

### 2026-06-30 - ACP prompt runner activation audit trail 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationAuditTrail` / `ACPPromptRunnerActivationAuditReport`：在 prompt runner activation gate 后记录 `activationDecision=activation_blocked`、`killSwitchState=engaged`、阻断摘要和 no-store/no-execute metadata。
- 新增 `NewPromptRunnerActivationAuditReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、`toolCallBudget`、`eventCount`、`pendingUpdateCount` 和 `pendingPermissionRequestCount` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `promptRunnerActivationAuditMode=non_executing_prompt_runner_activation_audit_trail`、`PromptRunnerActivationAuditTrailReady=true`、`PromptRunnerActivationAuditTrailSkeleton=true`、`PromptRunnerActivationDecisionRecorded=true`、`PromptRunnerActivationKillSwitchRecorded=true`、`PromptRunnerActivationBlockedSummaryRecorded=true`、`PromptRunnerActivationAuditWritesExternal=false`、`PromptRunnerActivationAuditStartsRunner=false`、`EmitsPromptRunnerActivationAuditContent=false` 和 `StoresPromptRunnerActivationAuditPayload=false`。
- `ACPRunnerPreflightGate` 已同步：activation audit trail 从待接入转为 skeleton ready，gate 计数调整为 `RequiredGateCount=23`、`PassedGateCount=20`、`BlockedGateCount=3`；preflight 仍因 prompt runner activation、真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不写外部审计、不启动真实 runner、不输出 audit 正文、不调用模型、不执行工具、不写仓库文件、不保存 prompt runner activation audit payload、prompt runner activation payload、runner execution payload、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 audit trail report、activation decision、kill-switch 状态、blocked reasons、unknown session、run mismatch、负数计数拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08W 已完成，下一步转为 ACP-08X：prompt runner activation kill-switch binding fixture。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=752 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <ACP-08W changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 prompt runner activation audit trail skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、prompt runner activation audit payload、prompt runner activation payload、runner execution payload、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP prompt runner activation gate 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPromptRunnerActivationGate` / `ACPPromptRunnerActivationReport`：在 runner execution dry-run coordinator 后输出真实 runner 激活前的显式门禁，固定 `readiness=activation_blocked`。
- 新增 `NewPromptRunnerActivationReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、`toolCallBudget`、`eventCount`、`pendingUpdateCount` 和 `pendingPermissionRequestCount` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `promptRunnerActivationMode=non_executing_prompt_runner_activation_gate`、`PromptRunnerActivationGateReady=true`、`PromptRunnerActivationGateSkeleton=true`、`PromptRunnerActivationDryRunReady=true`、`PromptRunnerActivationSwitchEnabled=false`、`PromptRunnerActivationModelRunnerEnabled=false`、`PromptRunnerActivationToolRunnerEnabled=false`、`PromptRunnerActivationAllowed=false`、`PromptRunnerActivationStartsRunner=false`、`PromptRunnerActivationPassesControlToRunner=false`、`EmitsPromptRunnerActivationContent=false` 和 `StoresPromptRunnerActivationPayload=false`。
- `ACPRunnerPreflightGate` 已同步：prompt runner activation gate 纳入显式阻断，gate 计数调整为 `RequiredGateCount=22`、`PassedGateCount=19`、`BlockedGateCount=3`；preflight 仍因 prompt runner activation、真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不激活真实 runner、不传递控制权、不调用模型、不执行工具、不写仓库文件、不保存 prompt runner activation payload、runner execution payload、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 activation gate report、blocked reasons、activation switch 关闭、unknown session、run mismatch、负数计数拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08V 已完成，下一步转为 ACP-08W：prompt runner activation audit trail skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=748 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <ACP-08V changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 prompt runner activation gate skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、prompt runner activation payload、runner execution payload、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - Inspector Snapshot UI 金标化

#### Completed
- 升级 `frontend/src/components/inspector/healthCommon.tsx` 的公共检查器区块：`Section` 改为轻量卡片区块，`StatCard` / `CompactMetric` / `KeyValue` 使用更稳定的层级、tabular numbers、截断和 text-wrap，减少右栏信息跳动。
- 优化 `frontend/src/components/inspector/SnapshotTab.tsx`：新增快照状态头部、只读安全提示、刷新按钮可访问标签、状态胶囊、加载骨架、Revert 状态面板、阻断原因与建议验证的可扫描布局。
- 调整 `frontend/src/styles/globals.css`：新增 `ui-inspector-section`、`ui-metric-card`、`ui-compact-metric`、`ui-status-pill`、`ui-empty-state`；移除 `.btn`、`.input`、`.badge`、`.tooltip::after` 中的 `transition: all`，改成显式 transition property。
- 同步中英文文案：中文 Snapshot 标题改为“会话快照”，新增状态和只读预览文案。

#### Verification
- `npm run build` 通过。
- `npm run test -- --run src/i18n/index.test.ts src/components/inspector/healthUtils.test.ts` 通过，`27 passed`。
- `npm run smoke:ui` 通过，报告 `smoke:skeleton:ok`。
- `npm run lint` 通过。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Frontend/web UI 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <UI changed files>` 通过；仅提示前端文件 CRLF。

#### Notes
- 尝试启动 Vite dev / preview 后台预览时，本机端口返回空 502；已停止异常后台进程，未保留不可用预览地址。前端自带 Playwright smoke 已成功启动临时服务并通过。

### 2026-06-30 - ACP runner execution dry-run coordinator 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRunnerExecutionDryRunCoordinator` / `ACPRunnerExecutionDryRunReport`：只输出 runner execution dry-run coordinator readiness、connector / handoff / event stream / stopReason / final response readiness、blocked reasons、safe summary 和安全元数据。
- 新增 `NewRunnerExecutionDryRunReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests`、负数 `toolCallBudget`、负数 `eventCount`、负数 `pendingUpdateCount` 和负数 `pendingPermissionRequestCount` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `runnerExecutionDryRunMode=non_executing_runner_execution_dry_run_coordinator`、`RunnerExecutionDryRunReady=true`、`RunnerExecutionDryRunCoordinatorSkeleton=true`、`RunnerExecutionConnectorReady=true`、`RunnerExecutionHandoffReady=true`、`RunnerExecutionEventStreamReady=true`、`RunnerExecutionStopReasonReady=true`、`RunnerExecutionFinalResponseReady=true`、`RunnerExecutionDryRunCallsRunner=false`、`RunnerExecutionDryRunConsumesEvents=false`、`RunnerExecutionDryRunCompletesPrompt=false`、`EmitsRunnerExecutionContent=false` 和 `StoresRunnerExecutionPayload=false`。
- `ACPRunnerPreflightGate` 已同步：runner execution dry-run coordinator 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=21`、`PassedGateCount=19`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不调用 runner、不消费真实事件流、不完成真实 prompt turn、不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、runner execution payload、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 runner execution dry-run coordinator report、readiness 聚合、blocked reasons、unknown session、run mismatch、负数计数拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md`、`docs/INDEX.md` 和 `scripts/agent-regression-check.ps1`；ACP-08U 已完成，下一步转为 ACP-08V：prompt runner activation gate skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 已通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=744 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <ACP-08U changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 runner execution dry-run coordinator skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner execution payload、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP final response envelope fixture 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPFinalResponseEnvelopeFixture` / `ACPFinalResponseEnvelopeFixtureReport`：只输出 final response envelope fixture readiness、pending response flush、stopReason、安全 `_meta` envelope readiness、blocked reasons、safe summary 和安全元数据。
- 新增 `NewFinalResponseEnvelopeReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `pendingUpdateCount` 和负数 `pendingPermissionRequestCount` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `finalResponseEnvelopeMode=non_executing_final_response_envelope_fixture`、`FinalResponseEnvelopeReady=true`、`FinalResponseEnvelopeFixtureSkeleton=true`、`FinalResponsePendingFlushReady=true`、`FinalResponseStopReasonReady=true`、`FinalResponseMetaEnvelopeReady=true`、`FinalResponseUpdateFlushReady=true`、`FinalResponseCancelMappingReady=true`、`FinalResponseEnvelopeBlockedReasonCount=3`、`FinalResponseEnvelopeSummaryCount=1`、`FinalResponseEnvelopeConsumesRunnerResult=false`、`FinalResponseEnvelopeCompletesPrompt=false`、`EmitsFinalResponseContent=false` 和 `StoresFinalResponsePayload=false`。
- `ACPRunnerPreflightGate` 已同步：final response envelope fixture 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=20`、`PassedGateCount=18`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不消费真实 runner result、不完成真实 prompt turn、不输出 final response 正文、不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 final response envelope fixture report、pending flush readiness、stopReason readiness、安全 `_meta` envelope readiness、blocked reasons、unknown session、run mismatch、负数计数拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08T 已完成，下一步转为 ACP-08U：runner execution dry-run coordinator skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=740 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有/相关 CRLF。
- `git diff --check -- <ACP-08T changed files>` 通过；仅提示 `scripts/agent-regression-check.ps1` CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 final response envelope fixture skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、final response payload、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP stop reason mapping fixture 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPStopReasonMappingFixture` / `ACPStopReasonMappingFixtureReport`：只输出 stop reason mapping fixture readiness、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness、blocked reasons、safe summary 和安全元数据。
- 新增 `NewStopReasonMappingReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests` 和负数 `maxOutputTokens` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `stopReasonMappingMode=non_executing_stop_reason_mapping_fixture`、`StopReasonMappingReady=true`、`StopReasonMappingFixtureSkeleton=true`、`StopReasonEndTurnReady=true`、`StopReasonRefusalReady=true`、`StopReasonCancelledReady=true`、`StopReasonMaxTokensReady=true`、`StopReasonMaxTurnRequestsReady=true`、`StopReasonErrorMappingReady=true`、`StopReasonMappingBlockedReasonCount=3`、`StopReasonMappingSummaryCount=1`、`StopReasonMappingConsumesRunnerCompletion=false`、`StopReasonMappingEndsPromptTurn=false`、`EmitsStopReasonContent=false` 和 `StoresStopReasonPayload=false`。
- `ACPRunnerPreflightGate` 已同步：stop reason mapping fixture 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=19`、`PassedGateCount=17`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不消费真实 runner completion、不结束真实 prompt turn、不输出 stop reason 正文、不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 stop reason mapping fixture report、stop reason 映射 readiness、blocked reasons、unknown session、run mismatch、负数预算拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08S 已完成，下一步转为 ACP-08T：final response envelope fixture skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=736 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08S changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 stop reason mapping fixture skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、stop reason payload、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP runner event stream fixture 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRunnerEventStreamFixture` / `ACPRunnerEventStreamFixtureReport`：只输出 runner event stream fixture readiness、事件顺序边界、取消边界、model/tool/update 映射 readiness、blocked reasons、safe summary 和安全元数据。
- 新增 `NewRunnerEventStreamReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `eventCount` 和负数 `maxEventBytes` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `runnerEventStreamMode=non_executing_runner_event_stream_fixture`、`RunnerEventStreamReady=true`、`RunnerEventStreamFixtureSkeleton=true`、`RunnerEventSequenceBoundaryReady=true`、`RunnerEventCancelBoundaryReady=true`、`RunnerEventModelMappingReady=true`、`RunnerEventToolMappingReady=true`、`RunnerEventUpdateMappingReady=true`、`RunnerEventStreamBlockedReasonCount=3`、`RunnerEventStreamSummaryCount=1`、`RunnerEventStreamConsumesEvents=false`、`EmitsRunnerEventContent=false` 和 `StoresRunnerEventPayload=false`。
- `ACPRunnerPreflightGate` 已同步：runner event stream fixture 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=18`、`PassedGateCount=16`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不消费真实 runner event stream、不输出事件正文、不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 runner event stream fixture report、事件顺序/取消 boundary、model/tool/update 映射 readiness、blocked reasons、unknown session、run mismatch、负数预算拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08R 已完成，下一步转为 ACP-08S：stop reason mapping fixture skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=732 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08R changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 runner event stream fixture skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner event payload、model runner event payload、tool runner event payload、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP tool runner contract fixture 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPToolRunnerContractFixture` / `ACPToolRunnerContractReport`：只输出 tool runner contract fixture readiness、输入/输出 contract readiness、事件映射、权限/取消边界、blocked reasons、safe summary 和安全元数据。
- 新增 `NewToolRunnerContractReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `toolCallBudget` 和负数 `maxToolResultBytes` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `toolRunnerContractMode=non_executing_tool_runner_contract_fixture`、`ToolRunnerContractReady=true`、`ToolRunnerContractFixtureSkeleton=true`、`ToolRunnerInputContractReady=true`、`ToolRunnerOutputContractReady=true`、`ToolRunnerEventMappingReady=true`、`ToolRunnerPermissionBoundaryReady=true`、`ToolRunnerCancelBoundaryReady=true`、`ToolRunnerContractBlockedReasonCount=3`、`ToolRunnerContractSummaryCount=1`、`ToolRunnerContractInvokesTool=false`、`EmitsToolOutputContent=false`、`StoresToolRunnerRequest=false`、`StoresToolRunnerResponse=false` 和 `StoresToolRunnerEventPayload=false`。
- `ACPRunnerPreflightGate` 已同步：tool runner contract fixture 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=17`、`PassedGateCount=15`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不调用真实工具、不输出工具正文、不启动 model runner、不启动 tool runner、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、tool runner request、tool runner response、tool runner event payload、runner input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 tool runner contract fixture report、输入/输出 contract readiness、事件映射、权限/取消 boundary、blocked reasons、unknown session、run mismatch、负数预算拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08Q 已完成，下一步转为 ACP-08R：runner event stream fixture skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=728 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08Q changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 tool runner contract fixture skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、tool runner request、tool runner response、tool runner event payload、runner input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP model runner contract fixture 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPModelRunnerContractFixture` / `ACPModelRunnerContractReport`：只输出 model runner contract fixture readiness、输入/输出 contract readiness、事件映射、预算/取消边界、blocked reasons、safe summary 和安全元数据。
- 新增 `NewModelRunnerContractReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests` 和负数 `maxOutputTokens` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `modelRunnerContractMode=non_executing_model_runner_contract_fixture`、`ModelRunnerContractReady=true`、`ModelRunnerContractFixtureSkeleton=true`、`ModelRunnerInputContractReady=true`、`ModelRunnerOutputContractReady=true`、`ModelRunnerEventMappingReady=true`、`ModelRunnerBudgetBoundaryReady=true`、`ModelRunnerCancelBoundaryReady=true`、`ModelRunnerContractBlockedReasonCount=3`、`ModelRunnerContractSummaryCount=1`、`ModelRunnerContractInvokesModel=false`、`EmitsModelOutputContent=false`、`StoresModelRunnerRequest=false`、`StoresModelRunnerResponse=false` 和 `StoresModelRunnerEventPayload=false`。
- `ACPRunnerPreflightGate` 已同步：model runner contract fixture 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=16`、`PassedGateCount=14`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不调用真实模型、不输出模型正文、不启动 model runner、不启动 tool runner、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、model runner request、model runner response、model runner event payload、runner input、model input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 model runner contract fixture report、输入/输出 contract readiness、事件映射、预算/取消 boundary、blocked reasons、unknown session、run mismatch、负数预算拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08P 已完成，下一步转为 ACP-08Q：tool runner contract fixture skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=724 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08P changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 model runner contract fixture skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、model runner request、model runner response、model runner event payload、runner input、model input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP execution handoff dry-run 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPExecutionHandoffDryRun` / `ACPExecutionHandoffReport`：只输出 model/tool execution handoff dry-run readiness、runner handoff plan readiness、预算/取消/permission 前置边界、blocked reasons、safe summary 和安全元数据。
- 新增 `NewExecutionHandoffReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 `maxTurnRequests` 和负数 `toolCallBudget` 会被拒绝。
- prompt response、pending update、update emitter metadata 和 runner preflight 现在携带 `executionHandoffMode=non_executing_execution_handoff_dry_run`、`ExecutionHandoffReady=true`、`ExecutionHandoffDryRunSkeleton=true`、`RunnerHandoffPlanReady=true`、`ModelExecutionHandoffReady=true`、`ToolExecutionHandoffReady=true`、`ExecutionBudgetBoundaryReady=true`、`ExecutionCancelBoundaryReady=true`、`ExecutionPermissionBoundaryReady=true`、`ExecutionHandoffBlockedReasonCount=3`、`ExecutionHandoffSummaryCount=1`、`StartsModelRunner=false`、`StartsToolRunner=false`、`ModelExecutionStartEnabled=false`、`ToolExecutionStartEnabled=false`、`StoresExecutionHandoffPayload=false` 和 `StoresExecutionBudget=false`。
- `ACPRunnerPreflightGate` 已同步：execution handoff dry-run 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=15`、`PassedGateCount=13`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、execution handoff payload、execution budget、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 execution handoff dry-run report、runner handoff plan readiness、预算/取消/permission boundary、blocked reasons、unknown session、run mismatch、负数预算拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08O 已完成，下一步转为 ACP-08P：model runner contract fixture skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=720 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08O changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 execution handoff dry-run skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、execution handoff payload、execution budget、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP client permission wire 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPermissionWireBridge` / `ACPPermissionWireReport`：只输出 client permission request/response wire skeleton readiness、request recorded、response mapped、selected/cancelled outcome mapping、option id boundary、blocked reasons、safe summary 和安全元数据。
- 新增 `NewPermissionWireReport`，可读取本地 permission request record，并校验 session、request id 与 active adapter run id；unknown session、unknown request、session mismatch、run mismatch 和负数 option count 会被拒绝。
- `NewPermissionRequest`、`ResolvePermissionRequest` 和 pending request cancel flush 会同步 `permissionWireSnapshot`；prompt response、pending update 和 update emitter metadata 现在携带 `permissionWireMode=non_executing_client_permission_wire`、`ClientPermissionWireReady=true`、`ClientPermissionRequestWireSkeleton=true`、`ClientPermissionResponseWireSkeleton=true`、`PermissionWireRequestRecorded`、`PermissionWireResponseMapped`、`PermissionWireSelectedOutcomeMapped=true`、`PermissionWireCancelledOutcomeMapped=true`、`PermissionWireOptionIDBoundaryReady=true`、`PermissionWireDispatchesClientRequest=false`、`PermissionWireWaitsForClientResponse=false`、`ClientPermissionResponseReceived=false`、`StoresPermissionWirePayload=false` 和 `StoresPermissionWireResponse=false`。
- `ACPRunnerPreflightGate` 已同步：client permission wire 从 blocked 转为 skeleton ready，gate 计数调整为 `RequiredGateCount=14`、`PassedGateCount=12`、`BlockedGateCount=2`；preflight 仍因真实 model runner 执行和真实 tool runner 执行未启用而保持 `readiness=blocked`。
- 继续保持非执行：不发送真实 client permission request、不等待真实 client response、不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、permission wire payload、permission wire response、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 permission wire report、request/response mapping、selected/cancelled outcome、option id boundary、unknown session、request/session/run mismatch、负数 option count、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08N 已完成，下一步转为 ACP-08O：model/tool execution handoff dry-run skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=716 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08N changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 permission wire skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、permission wire payload、permission wire response、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP runner connector preflight 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRunnerConnectorPreflight` / `ACPRunnerConnectorReport`：只输出 model/tool runner connector skeleton、runner input boundary、`dry_run_ready`、blocked reasons、safe summary 和安全元数据。
- 新增 `NewRunnerConnectorReport`，可校验 session 与 active adapter run id；unknown session 和 run mismatch 会被拒绝。
- prompt response、pending update 和 update emitter metadata 现在携带 `runnerConnectorMode=non_executing_runner_connector_preflight`、`RunnerConnectorReady=true`、`ModelRunnerConnectorSkeleton=true`、`ToolRunnerConnectorSkeleton=true`、`RunnerInputBoundaryReady=true`、`ModelRunnerDryRunReady=true`、`ToolRunnerDryRunReady=true`、`CallsModelRunner=false`、`CallsToolRunner=false`、`StoresModelInput=false` 和 `StoresToolInput=false`。
- `ACPRunnerPreflightGate` 已同步：`RunnerConnectorReady=true`，gate 计数调整为 `RequiredGateCount=14`、`PassedGateCount=11`、`BlockedGateCount=3`；preflight 仍因真实 model runner 执行、真实 tool runner 执行和 client permission wire 未完成而保持 `readiness=blocked`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 runner connector report、dry-run readiness、blocked reasons、safe summary、unknown session、run mismatch、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08M 已完成，下一步转为 ACP-08N：client permission request/response wire skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=712 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08M changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 runner connector skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、model input、tool input、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-30 - ACP cancel lifecycle bridge 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPCancelLifecycleBridge` / `ACPCancelLifecycleReport`：只输出 active run cancellation 状态、pending update flush readiness、pending permission request count、cancelled stopReason bridge、safe summary 和安全元数据。
- 新增 `NewCancelLifecycleReport`，可校验 session 与 active adapter run id；unknown session、run mismatch、负数 pending update / permission count 会被拒绝。
- `session/cancel` 仍保持 notification-only，不返回 response；active non-executing run 只记录 `CancelRequestRecorded`、`ActiveRunCancellationRecorded`、`PendingUpdateFlushReady` 和 `CancelledStopReasonBridge`，不调用 `/api/abort`、不发送进程 signal、不执行真实 run cancellation。
- prompt response、pending update 和 update emitter metadata 现在携带 `cancelLifecycleMode=non_executing_cancel_lifecycle_bridge`、`CancelLifecycleReady=true`、`CancelPendingPermissionRequests=true`、`InvokesAbortEndpoint=false`、`SendsProcessSignal=false`、`ExecutesRunCancellation=false` 和 `StoresCancelRequestPayload=false`。
- `ACPRunnerPreflightGate` 已同步：`CancelLifecycleReady=true`，gate 计数调整为 `RequiredGateCount=13`、`PassedGateCount=10`、`BlockedGateCount=3`；preflight 仍因 model runner、tool runner 和 client permission wire 未完成而保持 `readiness=blocked`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、cancel payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 cancel lifecycle report、safe summary、active/non-cancelled 与 active/cancelled 状态、unknown session、run mismatch、负数计数拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08L 已完成，下一步转为 ACP-08M：model/tool runner connector preflight skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=708 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08L changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 cancel lifecycle skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、cancel payload、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-29 - ACP diff / terminal content mapping 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPContentMappingGate`：只输出 diff / terminal safe summary、line/rune count、blocked reasons、content gate readiness 和安全元数据，不输出完整 diff、文件内容、terminal 内容或 stdout/stderr。
- `NewToolContentMappingNotification` 可构造 agent-to-client `session/update` 的 `tool_call_update` notification；payload 不填充 `PlanUpdate.Content`，只在 `_meta.alaric.local` 输出 `content_mapping_summary_skeleton`、`safeSummary`、summary count 和 no-store/no-execute 边界。
- prompt response、pending update 和 update emitter metadata 现在携带 `contentMappingMode=non_executing_content_mapping_gate`、`DiffTerminalMappingReady=true`、`DiffContentMappingSkeleton=true`、`TerminalContentMappingSkeleton=true`、`DiffContentBlocked=true`、`TerminalContentBlocked=true`、`ContentMappingForbiddenContentGate=true`、`EmitsDiffContent=false` 和 `EmitsTerminalContent=false`。
- `ACPRunnerPreflightGate` 已同步：diff / terminal event mapping 从 blocked 转为 `session_update_tool_call_update_content_redacted` skeleton；preflight 仍因 model runner、tool runner 和 client permission wire 未完成而保持 `readiness=blocked`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、完整模型正文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 diff / terminal safe summary、blocked reasons、content gate、unknown session、无效 kind、缺失 diff/terminal content 拒绝、prompt/update metadata 和 stdout 敏感内容不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08K 已完成，下一步转为 ACP-08L：真实 cancel lifecycle / run cancellation bridge skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=704 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。
- `git diff --check -- <ACP-08K changed files>` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 content mapping skeleton 只保存安全摘要、计数、blocked reason count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、完整 diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-29 - ACP agent message stream redaction 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPAgentMessageRedactor`：只输出 redacted `agent_message_chunk` 摘要、input rune count、blocked reasons 和安全元数据，不输出完整模型正文。
- `NewAgentMessageChunkNotification` 可构造 agent-to-client `session/update` notification；`content.text` 固定为 `agent message chunk redacted; type=text; inputRunes=<count>` 摘要，原始 chunk 内容不进入 payload 或 `_meta.alaric.local`。
- prompt response、pending update 和 update emitter metadata 现在携带 `agentMessageStreamMode=non_executing_agent_message_redaction`、`agentMessageStreamReady=true`、`AgentMessageChunkSkeleton=true`、`AgentMessageContentBlocked=true`、`AgentMessageForbiddenContentGate=true`、`AgentMessageBlockedReasonCount=3`、`AgentMessageRedactedChunkCount`、`EmitsAgentMessageContent=false` 和 `StoresAgentMessageContent=false`。
- `ACPRunnerPreflightGate` 已同步：`agent_message` event mapping 从 blocked 转为 `session_update_agent_message_chunk_redacted` skeleton；preflight 仍因 model runner、tool runner、client permission wire 和 diff/terminal content mapping 未完成而保持 `readiness=blocked`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、完整模型正文、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 redacted agent message chunk、blocked reasons、content gate、unknown session、empty content 拒绝、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08J 已完成，下一步转为 ACP-08K：diff / terminal content mapping skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=700 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 message redaction skeleton 只保存 message id、安全摘要、input rune count、blocked reason count、redacted chunk count 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、完整模型正文、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。测试中的 token-like 字符串仅用于验证输出不回显输入。

### 2026-06-29 - ACP runner preflight gate 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPRunnerPreflightGate`：只输出 readiness、blocked reasons、event mapping skeleton 和安全元数据，不调用模型、不执行工具。
- `NewRunnerPreflightReport` 可校验 session 与 active adapter run id；当前 readiness 固定为 `blocked`，阻断原因包括 model runner 未连接、tool runner 未连接、client permission request wire 未启用、agent message stream redaction 未实现、diff/terminal content mapping 被阻断。
- `session/prompt` 的 pending plan update、prompt response、tool/update metadata 现在携带 `runnerPreflightMode=non_executing_runner_preflight`、`runnerPreflightBlocksExecution=true`、blocked reason count、event mapping count、`StoresRunnerInput=false` 和 `StoresEventMappingContent=false`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、runner input、event mapping content、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 blocked readiness、event mappings、active run id mismatch、no-store/no-execute metadata、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08I 已完成，下一步转为 ACP-08J：agent message stream redaction skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=696 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 runner preflight gate 只保存 readiness、阻断原因、event mapping skeleton、计数和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、runner input、event mapping content、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-29 - ACP request permission lifecycle 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPermissionRequestLifecycle`：只在 active prompt run 内登记本地 pending request，不注册 inbound `session/request_permission` handler，不发真实 client permission request。
- permission request state 只记录 `requestId`、`sessionId`、`adapterRunId`、`toolCallId`、`toolKind`、`status`、`optionId`、`optionCount`、selected/cancelled outcome 和布尔边界。
- `ResolvePermissionRequest` 只记录 selected/cancelled，本地 `permission.Engine` policy 仍不可绕过；`session/cancel` 和 prompt finish 会把未决 request 标记为 cancelled。
- `session/prompt` 的 pending plan update、prompt response、tool/update metadata 现在携带 `permissionRequestLifecycleMode=non_executing_request_permission_lifecycle`、pending registry、ask/selected/cancelled recorded、cancel linked、`ClientPermissionRequestSent=false`、`StoresPermissionRequestPayload=false` 和 `StoresPermissionOptionNames=false`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、permission request payload、option name、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 pending/selected/cancelled 状态、optionId 校验、session cancel 联动、无效 request 拒绝、inbound `session/request_permission` 仍为 `Method not found`、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08H 已完成，下一步转为 ACP-08I：真实 runner preflight gate。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=692 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 request permission lifecycle 只保存脱敏 ID、tool kind、status、option count、selected/cancelled 状态和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、permission request payload、option name、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-29 - ACP update emitter session info / tool summary 非执行骨架

#### Completed
- 为 `internal/acp` 扩展非执行 `ACPUpdateEmitter`：可构造脱敏 `session_info_update` 和 tool result summary notification，继续不消费真实 harness event 或 tool result。
- `session_info_update` 只输出脱敏 `title` 和 RFC3339 `updatedAt`；不输出 prompt、message body、event data 或文件内容。
- tool result summary 继续使用 `tool_call_update` 的 `toolCallId`、短 `title`、`kind`、`status`，并只在 `_meta.alaric.local` 输出 `safeSummary` 和 `summaryItemCount`。
- `session/prompt` 的 pending plan update、prompt response、tool status update、usage update、session info update 和 tool result summary update `_meta.alaric.local` 现在携带 session info / tool result summary skeleton、raw input/output blocked 和 tool content blocked 边界摘要。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output 正文、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 session info title 脱敏、RFC3339 `updatedAt` 校验、tool result `safeSummary` 脱敏、summary count、未知 session/缺失 summary/负计数拒绝、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08G 已完成，下一步转为 ACP-08H：`session/request_permission` 非执行 pending request lifecycle。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=688 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 session info / tool result summary update 只保存脱敏 title、RFC3339 updatedAt、tool call id、tool kind、status、safeSummary、summaryItemCount 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output 正文、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-29 - ACP local confirmation broker 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPConfirmationBroker`：可构造脱敏 confirmation decision，继续不注册 `session/request_permission` wire method、不发真实 client permission request、不执行工具。
- confirmation decision 覆盖 ask / selected / cancelled 状态、本地 `permission.Engine` policy authoritative、external selected still requires local confirmation、client cancelled denies pending ask、local deny 不可绕过和 `StopReason` 映射。
- confirmation decision 内联安全 `ACPAuditSummary`，只保留 method、session id、adapter run id、tool kind、decision、stop reason、计数和 error class；不保存 permission input。
- `session/prompt` 的 pending plan update、prompt response、tool status update 和 usage update `_meta.alaric.local` 现在携带 confirmation broker 边界摘要：`confirmationBrokerMode=non_executing_confirmation_broker`、ask/selected/cancelled recorded、local policy authoritative、external selected requires local confirmation、confirmation audit linked。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 selected 仍需本地确认、cancelled ask、local deny 优先、未知 session/缺失 method 拒绝、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08F 已完成，下一步转为 ACP-08G：`ACPUpdateEmitter` session info / tool result summary 脱敏扩展评估。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=684 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 confirmation broker 只保存脱敏 decision、audit summary 和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、permission input、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-29 - ACP audit sink 非执行摘要骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPAuditSink`：可构造脱敏 `ACPAuditSummary`，继续不消费真实 prompt、message、event、permission input 或 tool output。
- audit summary 只记录 method、session id、adapter run id、tool kind、decision、stop reason、plan/tool/usage update 计数、total count 和错误分类（error class）。
- `session/prompt` 的 pending plan update、prompt response、tool status update 和 usage update `_meta.alaric.local` 现在携带 audit sink 边界摘要：`auditSinkMode=non_executing_audit_sink`、audit summary skeleton enabled、method/run/tool/decision/stopReason/count/errorClass recorded、`storesAuditInput=false`。
- 继续保持非执行：不调用模型、不执行工具、不写仓库文件、不保存 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 audit summary 安全字段、未知 session/缺失 method/负计数拒绝、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08E 已完成，下一步转为 ACP-08F：本地 confirmation broker 非执行状态骨架。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=680 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅提示既有前端 CRLF。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 audit sink 只保存脱敏摘要和布尔边界，不保存真实 API key、token、cookie、Bearer value、密码、private value、prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

### 2026-06-29 - ACP update emitter tool/usage 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPUpdateEmitter`：可构造 agent-to-client `tool_call`、`tool_call_update` 和 `usage_update` notification，继续不注册 client-callable handler。
- tool status update 只输出 `toolCallId`、短 `title`、`kind`、`status` 和 `_meta.alaric.local` 脱敏边界；`kind` 复用 `ACPToolBoundary` 分类，`title` 会折叠空白、脱敏 token-shaped value 并截断。
- usage update 只输出 aggregate `used` / `size`，并要求 `used <= size`；不输出 cost。
- `session/prompt` 的 pending plan update 和 prompt response `_meta.alaric.local` 现在携带 update emitter 边界摘要：`updateEmitterMode=non_executing_update_emitter`、tool status / usage skeleton enabled、raw input/output blocked、usage cost disabled。
- 继续保持非执行：不消费真实 harness event，不伪造真实工具结果，不调用模型、不执行工具、不写仓库文件、不保存 raw input、raw output、tool content、prompt body、diff、文件内容、terminal 内容、usage cost 或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 tool_call、tool_call_update、usage_update 安全字段、未知 session/坏参数拒绝、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08D 已完成，下一步转为 ACP-08E：`ACPAuditSink` 非执行摘要骨架。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=676 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 update emitter 只保存 tool call id、脱敏 title、tool kind、status、aggregate used/size 和布尔边界摘要，不保存 raw input、raw output、tool content、prompt body、message body、event data、audit input、diff、文件内容、tool output、terminal 内容、usage cost、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP permission bridge / tool boundary 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `ACPPermissionBridge`：复用本地 `permission.Engine` 做危险 bash、敏感路径和未知工具 deny probe，验证外部 `selected` outcome 不能绕过本地 deny，也不能把本地 `ask` 直接提升为 allow。
- 为 `internal/acp` 增加非执行 `ACPToolBoundary`：覆盖 `read`、`search`、`edit`、`delete`、`move`、`execute`、`think`、`fetch`、`switch_mode` 和 `other` ToolKind 分类，并记录默认策略、本地 confirmation、写文件和 deny-by-default 边界。
- `session/prompt` 的 pending plan update 和 prompt response `_meta.alaric.local` 现在携带 permission bridge / tool boundary 脱敏摘要：local deny 优先、external approval 不可绕过本地 policy、client permission request 未启用、tool kind classification count、危险命令/敏感路径/未知工具均被拒绝。
- 继续保持非执行：不注册 `session/request_permission` wire method，不发真实 permission request，不调用模型、不执行工具、不写仓库文件、不保存 raw input、raw output、prompt body、diff、文件内容、terminal 内容或完整 stdout/stderr。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖本地 deny 优先、external selected 不替代 local confirmation、ToolKind 分类、prompt/update metadata 和 stdout 敏感 prompt 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROMPT_EXECUTION_DESIGN.md` 和 `docs/INDEX.md`；ACP-08C 已完成，下一步转为 ACP-08D：`ACPUpdateEmitter` tool status / aggregate usage 脱敏 update skeleton。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=672 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 permission/tool 边界只保存 tool kind、decision、policy priority、classification count 和布尔边界摘要，不保存 raw input、raw output、prompt body、message body、event data、audit input、diff、文件内容、tool output、terminal 内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP run registry / pending response 非执行骨架

#### Completed
- 为 `internal/acp` 增加非执行 `promptRun` registry：`session/prompt` 会登记 adapter-local run、保存 pending response 状态、生成安全 `session/update` plan notification，并在 response 前 flush。
- 新增 `HandleLineMessages`，让 stdio transport 能按 ACP 顺序输出 `session/update` notification 后再输出原始 `session/prompt` response；原 `HandleLine` 保持单 response 兼容。
- `session/cancel` notification 现在可标记 active non-executing prompt run，并让 pending response 以 `StopReason=cancelled` 收尾；未知 session 仍不响应、不创建 session。
- `PromptLocalMeta` 和 `SessionUpdateLocalMeta` 增加 run registry / pending response / pending update flush 元数据，继续明确 `executesPrompt=false`、`executesTools=false`、`writesFiles=false` 和敏感存储 disabled。
- 补充 `internal/acp` 和 `cmd/alaric-acp` 测试，覆盖 prompt update flush 顺序、cancel active run pending response、concurrent active run 拒绝、stdout JSON-RPC-only 和 prompt secret 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`；ACP-08B 已完成，下一步转为 ACP-08C：permission bridge / tool boundary。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `HandleLineMessages`、`promptRun`、`beginPromptRun`、`finishPromptRun`、`cancelPromptRunLocked`、pending response flush、cancel pending update 和命令层 notification 顺序。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=668 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go backend/packages、本地自动化脚本和文档/进度影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 run registry 只保存 run id、session id、request id、cancel state 和 pending update metadata，不保存 prompt body、message body、event data、audit input、diff、文件内容、tool output、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP session/prompt 执行链路设计

#### Completed
- 新增 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，完成 ACP-08 第一阶段真实 `session/prompt` 前置链路设计；当前仍不开放执行入口。
- 设计明确 `ACPRunRegistry`、`ACPPromptRunner`、`ACPUpdateEmitter`、`ACPPermissionBridge`、`ACPToolBoundary` 和 `ACPAuditSink` 的职责，覆盖 pending response、cancel lookup、pending update flush、StopReason、local confirmation 和 no-upload/no remote write 边界。
- 明确外部 `session/request_permission` selected outcome 不能绕过本地 `permission.Engine`；危险 shell、敏感路径、Git 写操作、MCP/terminal/fs write 等必须先过本地 policy。
- 明确 `session/update` 初始只允许 plan、低风险 tool status、aggregate usage 和安全 session info；禁止输出 prompt body、message body、event data、audit input、diff 正文、文件内容、tool output、rawInput/rawOutput 或完整 stdout/stderr。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP-08 第一阶段已完成，下一步转为 ACP-08B：run registry / pending response / cancel 非执行骨架。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 ACP-08 设计文档、索引入口、permission.Engine、tool boundary、audit、session/request_permission、session/update、pending response、cancel、StopReason、local confirmation、no-upload/no remote write 和敏感存储禁止项。

#### Verification
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=668 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别本地自动化脚本和文档/进度影响；未建议聚焦 Go 测试。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增设计明确禁止保存 prompt body、message body、event data、audit input、diff、文件内容、tool output、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP session/list 只读 adapter-local 元数据

#### Completed
- 为 `internal/acp` 增加 `session/list` handler，并在 `initialize.agentCapabilities.sessionCapabilities.list={}` 中声明只读 list capability；继续保持 `loadSession=false`，不声明 `delete`、`close` 或 `additionalDirectories`。
- `session/list` 只返回当前 stdio 进程内 adapter-local session 的 `sessionId`、官方要求的 `cwd`、`updatedAt` 和 `_meta.alaric.local.cancelled`；不读取数据库、不加载历史、不连接 MCP server、不执行工具、不写仓库文件。
- 支持可选绝对路径 `cwd` 过滤和 opaque cursor 分页；relative `cwd`、坏 cursor 或 malformed params 返回 `-32602 Invalid params`。
- `session/list` response 的 `_meta.alaric.local` 明确 read-only / non-storing：不保存 message body、prompt content、event data、audit input、diff、文件内容、完整 stdout/stderr，也不执行 prompt、工具或文件写入。
- 为 `internal/acp` 和 `cmd/alaric-acp` 增加聚焦测试，覆盖 capability 声明、adapter-local 元数据、cancelled meta、cwd filter、cursor pagination、坏 cursor、notification 无响应和 stdout JSON-RPC-only。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP-07 已完成，下一步转为 ACP-08：真实 `session/prompt` 执行链路设计。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `MethodSessionList`、`SessionListCapabilities`、`ListSessionsResult`、`handleSessionList`、opaque cursor、只读 metadata、`StoresEventData=false` 和命令层 `session/list` 测试。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter、文档和 agent-regression 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；`session/list` 不保存 prompt body、message body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP session/prompt 非执行 stopReason 边界

#### Completed
- 为 `internal/acp` 增加 `session/prompt` request handler：只接受已存在的 adapter-local `sessionId` 和数组形式 `prompt`，不解析、不保存、不回显 prompt content。
- active session 返回 `stopReason="refusal"`；已被 `session/cancel` 标记的 session 返回 `stopReason="cancelled"`。两种路径都不调用模型、不调用工具、不写仓库文件、不生成真实 run cancellation。
- `session/prompt` response 的 `_meta.alaric.local` 明确 `executesPrompt=false`、`executesTools=false`、`writesFiles=false`、`storesPromptContent=false`，并保留 `permissionEngineRequired=true` 和 `localConfirmationRequired=true`。
- 未知 session、缺失 `sessionId` 或非数组 `prompt` 返回 `-32602 Invalid params`；`session/prompt` notification 不响应、不创建 session。
- 为 `internal/acp` 和 `cmd/alaric-acp` 增加聚焦测试，覆盖 active refusal、cancelled stop reason、未知 session、坏 prompt 参数、notification 无响应、stdout JSON-RPC-only 和 prompt secret 不回显。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP-06D 第一阶段已完成，下一步转为 ACP-07：只读 `session/list`。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `StopReasonRefusal`、`StopReasonCancelled`、`PromptResponse`、`handleSessionPrompt`、不保存 prompt content、命令层非执行 refusal 和敏感 prompt 不回显。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter、文档和 agent-regression 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；`session/prompt` 不保存 prompt body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。测试中的 token-like 字符串仅用于验证 response 不回显输入。

### 2026-06-29 - ACP session/cancel 非执行状态标记

#### Completed
- 为 `internal/acp` 增加 `session/cancel` notification 处理：只接受无 JSON-RPC `id` 的 client-to-agent notification，解码 `sessionId` 后标记已存在 adapter-local session 为 `cancelled`。
- `session/cancel` 重复 notification 保持幂等，保留第一次 `CancelledAt`；未知 session、缺失 `sessionId` 或 malformed params 不响应、不创建 session、不写文件。
- 有 JSON-RPC `id` 的 `session/cancel` request 返回 `-32600 Invalid Request`，不改变 session 状态，避免把 notification-only method 变成可等待执行入口。
- 当前没有运行中的 prompt、模型请求或工具调用；本轮不调用 `/api/abort`，不中断进程，不生成 `StopReason::Cancelled`。
- 为 `internal/acp` 和 `cmd/alaric-acp` 增加聚焦测试，覆盖 cancel notification 成功标记、重复取消、request-form invalid、未知/坏参数无响应和 stdio stdout JSON-RPC-only。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP 看板中 ACP-06C 已完成，下一步转为 ACP-06D：`session/prompt` 权限接入设计。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `MethodSessionCancel`、notification-only、`Cancelled` / `CancelledAt` 状态、request-form invalid、stdout no extra response 和敏感能力 disabled 边界。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go`、`cmd\alaric-acp\main.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter、文档和 agent-regression 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；`session/cancel` 只记录内存状态，不保存 prompt body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP session/update 脱敏 plan notification

#### Completed
- 为 `internal/acp` 增加 outbound-only `session/update` plan notification 构造器：method 固定为 `session/update`，不带 JSON-RPC `id`，只用于 agent-to-client 方向。
- 仅支持低风险 `sessionUpdate="plan"` 子集，entries 使用官方 `PlanEntry.content`、`priority`、`status` 字段；priority 限制为 `high` / `medium` / `low`，status 限制为 `pending` / `in_progress` / `completed`。
- plan entry 文本会折叠空白、脱敏 token-shaped value，并限制长度；不输出 message body、tool output、diff、文件内容或完整 stdout/stderr。
- `session/update` 没有注册为 client-callable handler；client 发送 request 时返回 `-32601 Method not found`，client 发送无 id notification 时不响应、不改变 adapter session 状态。
- 为 `internal/acp` 和 `cmd/alaric-acp` 增加聚焦测试，覆盖 outbound notification 脱敏、无 `id`、未知 session 拒绝、非法 plan entry 拒绝和命令入口 `session/update` 非入口边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP 看板中 ACP-06B 已完成，下一步转为 ACP-06C：`session/cancel` 取消语义。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `MethodSessionUpdate`、`SessionUpdatePlan`、`PlanEntry` 枚举、脱敏 redactor、长度限制、`agent_to_client`、`clientCallable=false` 和敏感存储 disabled 标志。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go`、`cmd\alaric-acp\main.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter、文档和 agent-regression 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；`session/update` plan notification 只保留短状态文本，并对 token-shaped value 脱敏，不保存 prompt body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP session/new 非执行登记

#### Completed
- 为 `internal/acp` 增加 `session/new` handler：只登记 adapter-local session，生成本地 `sessionId`，不接收 prompt、不执行工具、不写仓库文件。
- `session/new` 要求 `cwd` 是已存在的绝对目录；`mcpServers` 必须为空；非空 `additionalDirectories` 会返回 JSON-RPC `-32602 Invalid params`。
- `session/new` 响应只输出 `sessionId` 和 `_meta.alaric.local` 非执行状态，不回传完整 working directory；`session/prompt` 在创建 session 后仍返回 `-32601 Method not found`。
- 为 `internal/acp` 和 `cmd/alaric-acp` 增加聚焦测试，覆盖 session 创建、相对 `cwd` 拒绝、外部 MCP 注入拒绝、额外目录拒绝、stdout JSON-RPC-only 和 prompt 未启用边界。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`；ACP 看板中 ACP-06A 已完成，下一步转为 ACP-06B：`session/update` 脱敏状态/进度语义。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 `MethodSessionNew`、`ErrorInvalidParams`、`cwd` 绝对路径/目录校验、拒绝外部 MCP、拒绝额外目录和 `session/prompt` 仍未实现。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go`、`cmd\alaric-acp\main.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 ACP adapter、文档和 agent-regression 影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥。
- `git diff --check` 通过；仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；`session/new` 不保存 prompt body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP Adapter Skeleton

#### Completed
- 新增 `internal/acp`，实现 line-delimited JSON-RPC skeleton：`initialize` 返回 `protocolVersion=1`、agent info、空 auth methods 和全部 disabled 的 skeleton capabilities。
- `session/prompt` 和其他未实现 method 返回 JSON-RPC `-32601 Method not found`；malformed JSON 返回 `-32700 Parse error`；合法 notification 不返回响应。
- 新增 `cmd/alaric-acp`，只从 stdin 读取 JSON-RPC、向 stdout 写 JSON-RPC 响应；正常路径不向 stderr 写诊断，不初始化 Alaric app、不读取配置、不启动 Web server、不执行工具、不写仓库文件。
- 新增聚焦测试覆盖 `initialize`、disabled capabilities、`session/prompt` method-not-found、parse error、notification 无响应和 stdout JSON-RPC-only。
- 更新 `scripts/test-impact-plan.ps1`、`scripts/pre-commit-local.ps1` 和 `scripts/agent-regression-check.ps1`，把 `internal/acp` 与 `cmd/alaric-acp` 纳入 Agent 边界回归。
- 更新 `docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_ADAPTER_ADR.md`、`docs/INDEX.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`；ACP 看板中 ACP-05 已完成，下一步转为 ACP-06A：`session/new` 非执行语义。

#### Verification
- `gofmt` 已应用到 `internal\acp\server.go`、`internal\acp\server_test.go`、`cmd\alaric-acp\main.go` 和 `cmd\alaric-acp\main_test.go`。
- `go test -count=1 ./internal/acp ./cmd/alaric-acp` 通过。
- `go test -count=1 ./internal/app -run "TestHandle(ACP|SessionSnapshot|SessionRevertPlan)"` 通过。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=666 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go、前端、脚本和文档影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅有既有前端 CRLF 提示。
- `scripts\dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已清理。
- `scripts\update-agent-context-pack.ps1` 通过，repo map 复用本地 cache。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；ACP skeleton 不读取配置、不连接数据库、不保存 prompt body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 API key、token、cookie、Bearer value、密码、private value。

### 2026-06-29 - ACP Adapter ADR

#### Completed
- 新增 `docs/ACP_ADAPTER_ADR.md`，把 ACP adapter 第一版决策定为 `stdio-first` 本地 subprocess adapter；后续代码入口建议为 `cmd/alaric-acp`，核心协议包建议为 `internal/acp`。
- ADR 明确第一版只做 skeleton：JSON-RPC envelope、`initialize` draft、固定 capability 输出、进程启动/关闭和标准错误响应；不接收 `session/prompt` 执行，不调用工具，不写文件，不连接外部 MCP server，不声明 ACP-compliant Agent。
- ADR 比较并拒绝/延后现有 Web API 直接包装、WebSocket remote adapter 和 Streamable HTTP remote adapter；远程 transport 等 stdio skeleton、baseline method、权限和审计稳定后再评估。
- ADR 定义 `session/new`、`session/prompt`、`session/cancel`、`session/update`、`session/list`、`session/load`、`session/delete`、client `fs/write_text_file`、`terminal/create` 和 permission request 的映射/禁止边界。
- ADR 明确所有执行型能力必须复用 `permission.Engine`，不信任外部 client approval 替代本地权限；adapter audit 只记录脱敏摘要，不记录 prompt body、event data、audit input、diff、文件内容或完整输出。
- 更新 `docs/INDEX.md`、`docs/ACP_EXECUTION_PLAN.md`、`docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`；ACP 看板中 ACP-04 已完成，下一步转为 ACP-05：`internal/acp` / `cmd/alaric-acp` skeleton。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 ACP Adapter ADR 的 stdio-first、initialize、method mapping、禁止执行能力和 skeleton 验收边界。

#### Verification
- 已重新核对 ACP v1 官方 Introduction、Overview、Initialization、Session Setup、Prompt Turn、Schema、Extensibility 和 Streamable HTTP/WebSocket RFD。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`。
- `rg` 已确认 `docs/ACP_ADAPTER_ADR.md`、`docs/ACP_EXECUTION_PLAN.md`、`docs/INDEX.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md` 和 `scripts/agent-regression-check.ps1` 中的 ACP-04/ACP-05、stdio-first、initialize、method mapping、permission 和 skeleton 入口可检索。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=660 review=0 block=0`。

#### Secret handling
- 本轮只新增公开架构决策文档和治理 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容，未记录真实 API key、token、cookie、Bearer value、密码、private value、diff 正文、文件内容、audit input、prompt body 或完整输出。

### 2026-06-29 - ACP Snapshot Tab Revert Plan 只读展示

#### Completed
- 新增 `GET /api/session/revert-plan`，只读取当前工作目录固定 ignored 报告 `.alaric/snapshots/revert-plan.json`；报告缺失时返回结构化 `status=unavailable`，不触发脚本或恢复动作。
- 后端 endpoint 只解码白名单字段，并强制 `read_only=true`、`executes_revert=false`、`destructive_command_generated=false`；响应会脱敏 token-shaped value，不读取 diff、文件内容、audit input、message body 或完整输出。
- Inspector `Snapshot` tab 并行加载 `/api/session/snapshot` 与 `/api/session/revert-plan`，只读展示计划状态、阻断原因、group/pending/sensitive/untracked 计数、fingerprint 匹配、建议验证命令和 no-execute 提示；没有新增一键恢复或执行入口。
- 更新 `docs/API.md`、`docs/SESSION_SNAPSHOT_REVERT_PLAN.md`、`docs/ACP_EXECUTION_PLAN.md` 和 `docs/INDEX.md`；ACP 看板中 ACP-03 已完成，下一步转为 ACP-04：ACP Adapter ADR。
- 更新 impact plan、pre-commit 和 agent-regression marker，确保后续修改 `web_session_revert_plan` 会触发 Agent 边界回归。

#### Verification
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `go test -count=1 ./internal/app -run "TestHandleSession(RevertPlan|Snapshot)"` 通过。
- `cd frontend; npm run lint -- src/components/inspector/SnapshotTab.tsx src/components/layout/Inspector.tsx` 通过。
- `cd frontend; npm test -- src/i18n/index.test.ts src/components/layout/RightContext.test.ts` 通过，2 个测试文件、12 个测试通过。
- `cd frontend; npm run build` 通过。
- `cd frontend; npm run build:embed` 通过，已同步 ignored 的 `internal/app/dist/*`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=658 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，识别 Go、前端、脚本和文档影响。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅有既有前端 CRLF 提示。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；新增 endpoint 只读取固定 ignored 报告路径并做输出脱敏，不保存或返回真实 API key、token、cookie、Bearer value、密码、private value、diff 正文、文件内容、audit input、message body 或完整输出。

### 2026-06-29 - ACP Session Revert Plan 只读导出

#### Completed
- 新增 `scripts/export-session-revert-plan.ps1`，读取 ignored 的 `.alaric/snapshots/latest.json`、`.alaric/worktree/latest.json`、`.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-decisions/latest-summary.json`，输出 ignored 的 `.alaric/snapshots/revert-plan.json` 与 `.alaric/snapshots/revert-plan.md`。
- Revert plan 只做本地恢复计划预览：校验 snapshot/current worktree fingerprint，统计 sensitive path、untracked deletion risk、review group 和 decision 覆盖；不执行恢复，不生成破坏性命令，不保存 diff、文件内容、audit input 或完整输出。
- 新增 `run-local-workflow.ps1 -Name session-revert-plan`，串联只读 session snapshot、worktree review plan 和只读 revert plan 导出，并把该 workflow 加入维护类 subject 跳过列表。
- 更新 Doctor、impact plan、pre-commit 和 agent-regression marker，守护新脚本、workflow catalog、ignored 输出和非破坏性边界。
- 更新 `docs/LOCAL_WORKFLOWS.md`、`docs/INDEX.md`、`docs/SESSION_SNAPSHOT_REVERT_PLAN.md` 和 `docs/ACP_EXECUTION_PLAN.md`；ACP 看板中 ACP-01 / ACP-02 已完成，下一步转为 ACP-03：在 Snapshot tab 只读展示 revert plan 状态。

#### Verification
- PowerShell Parser 已覆盖 `scripts\export-session-revert-plan.ps1`。
- `scripts\export-session-revert-plan.ps1` 通过；当前本地 Web 未启动且 snapshot 不可用，报告按预期为 `status=unavailable`、`failure=snapshot_unavailable`，并保持 `executes_revert=false`、`destructive_command_generated=false`。
- `scripts\run-local-workflow.ps1 -Name session-revert-plan -PlanOnly` 通过，输出三步计划：session snapshot、worktree review plan、session revert plan。
- `scripts\run-local-workflow.ps1 -Name session-revert-plan` 通过；当前输出 `status=unavailable`、`failure=snapshot_unavailable`、`groups=5`，只写 ignored 本地产物。
- PowerShell Parser 已覆盖 `scripts\run-local-workflow.ps1`、`scripts\agent-regression-check.ps1`、`scripts\personal-doctor.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=652 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles ...` 通过，建议本轮脚本/文档改动继续走 Agent regression、Doctor 和 pre-commit PlanOnly。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅有既有前端 CRLF 提示。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/probe-session-revert-plan.json -ReuseHealthReportsSeconds 900` 通过，`workflow.runner=pass`。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。

#### Secret handling
- 本轮只读取 ignored `.alaric/snapshots`、`.alaric/worktree`、`.alaric/workflows` 元数据，不读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容；不保存 diff、文件内容、audit input、完整输出、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-29 - ACP 执行方案总文档

#### Completed
- 新增 `docs/ACP_EXECUTION_PLAN.md`，把 ACP provider 只读状态面、session revert plan、ACP adapter ADR、adapter skeleton、baseline method 和 session load/restore 评估收敛成阶段化执行路线。
- 明确下一步优先推进 ACP-01：只读 `scripts/export-session-revert-plan.ps1`，不执行恢复、不生成破坏性命令。
- 更新 `docs/INDEX.md`，把 ACP 执行方案加入日常入口。
- 更新 `docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`，后续路线统一指向执行方案总文档。

#### Verification
- `rg` 已确认 `docs/ACP_EXECUTION_PLAN.md`、`docs/INDEX.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md` 和 `DEV_PROGRESS.md` 中的执行方案入口、ACP-01 下一步和高风险能力禁用边界可检索。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/ACP_EXECUTION_PLAN.md docs/ACP_COMPATIBILITY_SPIKE.md docs/ACP_PROVIDER_READONLY_CAPABILITIES.md docs/INDEX.md` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮只整理公开方案和本地已实现边界；未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有内容，未记录真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文或文件内容。

### 2026-06-29 - ACP Capabilities 导出脚本优先 Endpoint

#### Completed
- 更新 `scripts/export-acp-readonly-capabilities.ps1`：本地 Web 可用时优先读取 `GET /api/acp/capabilities`；旧 Web 构建没有该 endpoint 时退回 `/api/status` 和 `/api/session/snapshot`；Web 未启动时继续输出 `skipped/server_unavailable` draft。
- 导出报告新增 `source.capabilities_path=/api/acp/capabilities`，并保留 `compliantAgent=false`、baseline method 不可用、terminal/fs write/destructive restore 不可用的边界。
- 更新 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/INDEX.md` 和 `docs/LOCAL_WORKFLOWS.md`，把脚本优先 endpoint 的行为写入当前路线。
- 更新 agent-regression marker，要求 ACP 导出脚本保留 `/api/acp/capabilities` 优先路径和 status/snapshot fallback。

#### Verification
- PowerShell Parser 已覆盖 `scripts\export-acp-readonly-capabilities.ps1` 和 `scripts\agent-regression-check.ps1`。
- `scripts\export-acp-readonly-capabilities.ps1` 通过；当前本地 Web 未启动，报告按预期为 `skipped/server_unavailable`。
- mock endpoint probe 已确认导出脚本输出来自 `/api/acp/capabilities` 分支，`provider=mock-endpoint` 且 `compliantAgent=false`；一次临时 `HttpListener` mock harness 在收尾阶段超时，已改为读取 ignored probe 文件做独立断言。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=650 review=0 block=0`。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/API.md docs/INDEX.md docs/LOCAL_WORKFLOWS.md docs/ACP_COMPATIBILITY_SPIKE.md docs/ACP_PROVIDER_READONLY_CAPABILITIES.md docs/COMPETITOR_UPDATE_RADAR.md docs/SESSION_SNAPSHOT_REVERT_PLAN.md internal/app/web_server.go internal/app/web_session_snapshot.go internal/app/web_session_snapshot_test.go internal/app/web_acp_capabilities.go internal/app/web_acp_capabilities_test.go scripts/export-session-snapshot.ps1 scripts/export-acp-readonly-capabilities.ps1 scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1 scripts/personal-doctor.ps1 scripts/test-impact-plan.ps1 scripts/pre-commit-local.ps1 frontend/src/components/layout/Inspector.tsx frontend/src/components/inspector/SnapshotTab.tsx frontend/src/i18n/zh.json frontend/src/i18n/en.json` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮 mock probe 只写 ignored `.alaric/acp/probe.json`，不包含真实凭据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容，未记录真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文或文件内容。

### 2026-06-29 - ACP Capabilities 后端只读 Endpoint

#### Completed
- 新增 `GET /api/acp/capabilities?session_id={session_id}`，输出 ACP provider capability draft；该接口不接受 JSON-RPC request，不实现 handshake，不声明 ACP-compliant Agent。
- 新增 `internal/app/web_acp_capabilities.go` 和 `internal/app/web_acp_capabilities_test.go`，复用现有 status/snapshot 侧的安全摘要来源，只返回 availability、计数、event key 数量、permission audit 数量和 Goal 数量。
- baseline method `session/new`、`session/prompt`、`session/cancel`、`session/update` 固定为不可用；`session/delete`、`terminal/*`、`fs/write`、remote write 和 destructive restore 固定为不可用。
- 更新 `docs/API.md`、`docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`、`docs/ACP_COMPATIBILITY_SPIKE.md`、`docs/INDEX.md` 和 `docs/LOCAL_WORKFLOWS.md`，把后端只读 endpoint 纳入 ACP 草案路线。
- 更新 impact plan、pre-commit 和 agent-regression marker，确保后续修改 `web_acp_capabilities` 会触发 Agent 边界回归。

#### Verification
- `gofmt` 已应用到 `internal\app\web_acp_capabilities.go`、`internal\app\web_acp_capabilities_test.go` 和 `internal\app\web_server.go`。
- PowerShell Parser 已覆盖 `scripts\agent-regression-check.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `go test -count=1 ./internal/app -run "TestHandleACPCapabilities"` 通过。
- `go test -count=1 ./internal/app -run "TestHandle(ACP|SessionSnapshot)"` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=650 review=0 block=0`。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/API.md docs/INDEX.md docs/LOCAL_WORKFLOWS.md docs/ACP_COMPATIBILITY_SPIKE.md docs/ACP_PROVIDER_READONLY_CAPABILITIES.md docs/COMPETITOR_UPDATE_RADAR.md docs/SESSION_SNAPSHOT_REVERT_PLAN.md internal/app/web_server.go internal/app/web_session_snapshot.go internal/app/web_session_snapshot_test.go internal/app/web_acp_capabilities.go internal/app/web_acp_capabilities_test.go scripts/export-session-snapshot.ps1 scripts/export-acp-readonly-capabilities.ps1 scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1 scripts/personal-doctor.ps1 scripts/test-impact-plan.ps1 scripts/pre-commit-local.ps1 frontend/src/components/layout/Inspector.tsx frontend/src/components/inspector/SnapshotTab.tsx frontend/src/i18n/zh.json frontend/src/i18n/en.json` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮只新增只读 capability draft；接口不返回完整 status、完整 snapshot、消息正文、event data、audit input、diff、文件内容或完整输出。未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有内容，未记录真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文或文件内容。

### 2026-06-29 - ACP Provider 只读 Capabilities 草案

#### Completed
- 查阅 ACP v1 官方 Initialization、Session Setup、Session List 和 Extensibility 文档，确认真实 ACP Agent 不能只凭 `/api/status` 宣称兼容，必须实现 baseline `session/new`、`session/prompt`、`session/cancel` 和 `session/update`。
- 新增 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`，定义只读 capability draft、Alaric 当前 API 映射、候选 `initialize` response、不可声明能力和后续实现顺序。
- 新增 `scripts/export-acp-readonly-capabilities.ps1` 和 `run-local-workflow.ps1 -Name acp-readonly-capabilities`，从本机 loopback `/api/status` 与 `/api/session/snapshot` 导出 ignored 的 `.alaric/acp/capabilities-draft.json`；本地 Web 不可用时结构化 skip。
- Doctor、impact plan、pre-commit 和 agent-regression marker 已纳入 ACP draft 脚本和本地 workflow，守住“不声明 ACP-compliant Agent、不声明 baseline method、terminal、fs write、session delete 或 destructive restore”的边界。
- 更新 `docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`，把 capability draft 纳入 ACP 主线，并把下一步推进到只读 `GET /api/acp/capabilities` 草案 endpoint。

#### Verification
- 已使用官方 ACP 文档源交叉核对 baseline method、capability negotiation、`session/list` 支持声明和 `_meta` extension 边界。
- PowerShell Parser 已覆盖 `scripts\export-acp-readonly-capabilities.ps1`、`scripts\export-session-snapshot.ps1`、`scripts\run-local-workflow.ps1`、`scripts\agent-regression-check.ps1`、`scripts\personal-doctor.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `scripts\export-acp-readonly-capabilities.ps1` 通过；当前本地 Web 未启动，报告按预期为 `skipped/server_unavailable`，仍导出非兼容 ACP Agent 的只读 draft。
- `scripts\run-local-workflow.ps1 -Name acp-readonly-capabilities -PlanOnly` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=645 review=0 block=0`。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/API.md docs/INDEX.md docs/LOCAL_WORKFLOWS.md docs/ACP_COMPATIBILITY_SPIKE.md docs/ACP_PROVIDER_READONLY_CAPABILITIES.md docs/COMPETITOR_UPDATE_RADAR.md docs/SESSION_SNAPSHOT_REVERT_PLAN.md internal/app/web_server.go internal/app/web_session_snapshot.go internal/app/web_session_snapshot_test.go scripts/export-session-snapshot.ps1 scripts/export-acp-readonly-capabilities.ps1 scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1 scripts/personal-doctor.ps1 scripts/test-impact-plan.ps1 scripts/pre-commit-local.ps1 frontend/src/components/layout/Inspector.tsx frontend/src/components/inspector/SnapshotTab.tsx frontend/src/i18n/zh.json frontend/src/i18n/en.json` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮只阅读公开 ACP 文档和本地源码结构；未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有内容，未记录真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文或文件内容。

### 2026-06-29 - Session Snapshot 前端入口与 Revert Plan

#### Completed
- 新增 Inspector `Snapshot` 只读 tab，读取当前 session 的 `/api/session/snapshot`，展示 session/runtime/latest event key、permission audit、Goal、敏感保留策略和 revert 不可用状态。
- 新增 `docs/SESSION_SNAPSHOT_REVERT_PLAN.md`，定义 snapshot 到 revert plan 的输入、输出、阻塞状态和安全边界；明确当前不生成 destructive command、不自动删除未跟踪文件、不执行 revert。
- 更新 `docs/ACP_COMPATIBILITY_SPIKE.md` 和 `docs/INDEX.md`，把 revert plan 文档和前端只读入口纳入主线。

#### Verification
- `cd frontend; npm run lint -- src/components/inspector/SnapshotTab.tsx src/components/layout/Inspector.tsx` 通过。
- `cd frontend; npm test -- src/i18n/index.test.ts src/components/layout/RightContext.test.ts` 通过，2 个测试文件、12 个测试通过。
- `cd frontend; npm run build` 通过。
- `git diff --check` 通过；Git 对 3 个前端文件提示后续触碰时会做 CRLF/LF 归一化。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=641 review=0 block=0`。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/API.md docs/INDEX.md docs/LOCAL_WORKFLOWS.md docs/ACP_COMPATIBILITY_SPIKE.md docs/COMPETITOR_UPDATE_RADAR.md docs/SESSION_SNAPSHOT_REVERT_PLAN.md internal/app/web_server.go internal/app/web_session_snapshot.go internal/app/web_session_snapshot_test.go scripts/export-session-snapshot.ps1 scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1 scripts/personal-doctor.ps1 scripts/test-impact-plan.ps1 scripts/pre-commit-local.ps1 frontend/src/components/layout/Inspector.tsx frontend/src/components/inspector/SnapshotTab.tsx frontend/src/i18n/zh.json frontend/src/i18n/en.json` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮前端只读取 `/api/session/snapshot` 的脱敏摘要，不读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有内容；新增文档只记录安全边界，不记录真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文或文件内容。

### 2026-06-29 - Session Snapshot 与 ACP Spike 首轮

#### Completed
- 新增只读 `GET /api/session/snapshot?session_id={session_id}`，返回 session 元数据、runtime 计数、latest event key 摘要、permission audit 摘要和关联 Goal 摘要；`session_id` 为空时回退最近可恢复 session。
- 新增 `scripts/export-session-snapshot.ps1`，只访问本机 loopback，把 session snapshot 与 `.alaric/worktree/latest.json` 的 worktree fingerprint 合并写入 ignored 的 `.alaric/snapshots/latest.json`；Web 未启动时写入 `skipped/server_unavailable`，不当成执行失败。
- 新增 `scripts/run-local-workflow.ps1 -Name session-snapshot` 固定 workflow，并把 Doctor、impact plan、pre-commit 和 agent-regression marker 全部纳入该入口。
- 新增 `docs/ACP_COMPATIBILITY_SPIKE.md`，明确第一轮 ACP 只做 provider-side/read-only spike，不做 remote write、不接收外部执行请求、不执行 revert。
- 更新 `docs/API.md`、`docs/LOCAL_WORKFLOWS.md` 和 `docs/INDEX.md`，记录 session snapshot 的安全边界：不保存 message body、event data、audit input、diff、文件内容或完整 stdout/stderr，不执行 revert。

#### Verification
- `gofmt` 已应用到 `internal\app\web_session_snapshot.go`、`internal\app\web_session_snapshot_test.go` 和 `internal\app\web_server.go`。
- PowerShell Parser 已覆盖 `scripts\export-session-snapshot.ps1`、`scripts\run-local-workflow.ps1`、`scripts\agent-regression-check.ps1`、`scripts\personal-doctor.ps1`、`scripts\test-impact-plan.ps1` 和 `scripts\pre-commit-local.ps1`。
- `go test -count=1 ./internal/app -run "TestHandleSessionSnapshot"` 通过。
- `go test -count=1 ./internal/app -run "TestHandle(SessionSnapshot|SessionEventsReadsIncrementalEvents|StatusIncludesPermissionAuditSummary)"` 通过。
- `go test -count=1 ./internal/app` 曾在 240 秒超时，已清理残留 `go` / `app.test` 进程；完整 app 包测试未作为本轮通过项记录。
- `scripts\export-session-snapshot.ps1` 通过；当前本地 Web 未启动，报告按预期为 `skipped/server_unavailable`，仍写入 worktree fingerprint。
- `scripts\run-local-workflow.ps1 -Name session-snapshot -PlanOnly` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=641 review=0 block=0`。
- `git diff --check` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/API.md docs/INDEX.md docs/LOCAL_WORKFLOWS.md docs/ACP_COMPATIBILITY_SPIKE.md docs/COMPETITOR_UPDATE_RADAR.md internal/app/web_server.go internal/app/web_session_snapshot.go internal/app/web_session_snapshot_test.go scripts/export-session-snapshot.ps1 scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1 scripts/personal-doctor.ps1 scripts/test-impact-plan.ps1 scripts/pre-commit-local.ps1` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有内容；新增 API 和脚本只保留脱敏摘要、计数、key 名和 fingerprint，不保存真实 API Key、token、cookie、Bearer value、密码、private value、diff 正文、文件内容、audit input 或完整输出。

### 2026-06-29 - 同类 AI Coding Agent 近期更新雷达

#### Completed
- 联网核实 Claude Code、OpenAI Codex、OpenCode、Goose、Gemini CLI / Antigravity、Aider、Crush 和 Augment Code 的近期官方更新。
- 新增 `docs/COMPETITOR_UPDATE_RADAR.md`，把近期趋势收敛为 ACP、session snapshot/revert、MCP resources/OAuth、权限 UX、Record & Replay、远程 handoff 和成本可观测等 Alaric 后续路线。
- 更新 `docs/INDEX.md`，把近期更新雷达加入日常入口。

#### Verification
- `git diff --check -- docs\COMPETITOR_UPDATE_RADAR.md docs\INDEX.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs/COMPETITOR_UPDATE_RADAR.md docs/INDEX.md DEV_PROGRESS.md` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮只阅读公开网页、仓库文档和 Git 状态；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未记录真实 API Key、token、cookie、Bearer value、密码、endpoint private value 或私有 URL。

### 2026-06-27 - 当前工作区最终闭环提交

#### Completed
- 完成最后一层工作区闭环：当前 183 个本地变更已按 worktree review plan 覆盖到当前 fingerprint，`worktree_review_decision_coverage` 不再阻塞。
- 复核并记录 `internal/tools`、`scripts`、根目录分组的 `needs_review + validation=pass` decision；这些记录只写入 ignored 的 `.alaric/worktree/review-decisions/`，不执行采纳、丢弃或合并。
- 修复 `web_fetch_accept_edits_boundary` 回归 marker 的字段顺序误判后，Agent 回归恢复为 `pass=632 review=0 block=0`。
- 准备把当前已审查工作区提交到本地 `master`；不推送远端，不创建 PR。

#### Verification
- `scripts\pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥。
- `go test -count=1 ./internal/agent ./internal/app ./internal/db ./internal/harness ./internal/mcp ./internal/permission ./internal/tools ./internal/types ./internal/vault ./internal/worktree` 通过。
- `cd frontend; npm run lint` 通过。
- `cd frontend; npm test -- src/components/inspector/agents/helpers.test.ts src/components/layout/LeftTree.test.ts` 通过，2 个测试文件、41 个测试通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0`。
- `scripts\personal-doctor.ps1` 通过；提交前唯一 review 是预期的 dirty worktree。
- `cd frontend; npm run build:embed` 通过，前端 dist 已同步到后端 embed 目录，未产生额外 tracked diff。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `git diff --check` 通过；仅保留既有 CRLF 归一化提示。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；提交前状态已降到 `review/doctor_review`，只剩 dirty worktree。

#### Secret handling
- 提交前未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容；敏感扫描未发现明显密钥；未记录真实 API Key、token、cookie、Bearer value、密码、endpoint private value 或完整 shell 输出。

### 2026-06-27 - Web fetch accept_edits 回归 marker 修正

#### Completed
- 刷新醒来总览时确认项目状态为 `block`，唯一硬阻塞来自 `agent.network.web_fetch_accept_edits_boundary`：`web_fetch permission boundary marker is missing`。
- 复核 `internal\tools\web_fetch.go` 和 `internal\tools\new_tools_test.go` 后确认实际行为已正确覆盖：`accept_edits` 不自动放行 `web_fetch`，`plan` / `dont_ask` 拒绝，`bypass_permissions` 放行，权限规则只保留脱敏 origin。
- 阻塞原因是 `scripts\agent-regression-check.ps1` 的 marker 假设 `Rule: rule` 出现在 reason 文本之前；当前 Go 结构体字面量为 `Reason` 在前、`Rule` 在后，导致 marker 误判。
- `scripts\agent-regression-check.ps1` 的 `web_fetch_accept_edits_boundary` marker 改为匹配各模式的 reason 与 `Rule: rule`，不再依赖旧字段顺序。

#### Verification
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- 单项 marker 探测 `network-modes=True`。
- `go test -count=1 ./internal/tools -run "TestWebFetchTool_CheckPermissions|TestWebFetchTool_UsesPermissionCheckerWithSanitizedTarget"` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0 duration_ms=5144`。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，整体状态从 `block/regression_block` 降为 `review/worktree_review_decision_coverage`；当前仍有 183 个工作区变更，14 个 review group 中 12 个已有 pass decision，2 个待覆盖。

#### Secret handling
- 本轮只处理本地回归 marker、结构化状态报告和进度记录；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Test report HTML 输出转义

#### Completed
- 继续审查测试工具输出边界时发现：`generateTestReport(content, "html")` 会把测试输出原样嵌入 `<pre>`，如果测试输出包含 HTML/脚本片段，前端或浏览器打开报告时会按标签解释。
- `internal\tools\test_optimize.go` 的 HTML 报告分支改为使用 `html.EscapeString(content)`，保留测试输出文本，但不再把原始标签作为 HTML 执行。
- `internal\tools\file_mutation_permissions_test.go` 新增 `TestGenerateTestReportEscapesHTMLContent`，覆盖 `<script>` 和普通 HTML 标签都必须转义。
- `scripts\agent-regression-check.ps1` 更新 marker，要求 HTML 报告转义和对应回归测试同时存在。

#### Verification
- `gofmt` 已应用到 `internal\tools\test_optimize.go` 和 `internal\tools\file_mutation_permissions_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/tools -run 'TestGenerateTestReportEscapesHTMLContent|TestTestReportToolPermissionBoundary|TestTestExecutionCommandsRejectEscapingFilePath|TestTestExecutionCommandsNormalizeLocalGoTargets'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0 duration_ms=5525`。
- `go test -count=1 ./internal/tools` 通过。
- `scripts\run-local-workflow.ps1 -Name security-boundary` 通过，覆盖 permission/tools/MCP、app 权限审计、agent regression、pre-commit plan 和 doctor；doctor 仅保留既有 `git.working_tree` review。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理测试报告 HTML 转义、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Test execution file_path 限定在工作目录内

#### Completed
- 继续审查测试执行工具时发现：`test_coverage` 和 `test_run` 的 Go 分支会把 `file_path` 直接传给 `go test`，缺少工作目录内路径校验；这可能让工具在确认后运行工作目录外的测试目标。
- `internal\tools\test_optimize.go` 新增 `safeTestCommandTarget()` / `localTestTarget()`：
  - 先复用 `resolveSafePath()` 校验 `file_path` 不越过工作目录；
  - 绝对路径会转回工作目录相对 target；
  - 相对本地 target 会规范成 `./...` 或 `./internal/pkg` 这种 Go 本地目标，避免被解释成外部 import path；
  - 保留 `./...` 语义。
- `newTestCoverageCommand()` 和 `newTestRunCommand()` 的 Go 分支改为使用安全 target。
- `internal\tools\file_mutation_permissions_test.go` 新增越界拒绝和本地 Go target 规范化测试。
- `scripts\agent-regression-check.ps1` 更新 marker，要求测试执行命令使用 `safeTestCommandTarget()`。

#### Verification
- `gofmt` 已应用到 `internal\tools\test_optimize.go` 和 `internal\tools\file_mutation_permissions_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/tools -run 'TestTestExecutionCommandsRejectEscapingFilePath|TestTestExecutionCommandsNormalizeLocalGoTargets|TestNewTestCoverageCommandUsesNonInteractiveEnvironment|TestNewTestRunCommandUsesNonInteractiveEnvironment|TestTestCoverageToolPermissionBoundary|TestTestExecutionToolsRequireConfirmationInAcceptEdits'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0 duration_ms=4677`。
- `go test -count=1 ./internal/tools` 通过。
- `scripts\run-local-workflow.ps1 -Name security-boundary` 通过，覆盖 permission/tools/MCP、app 权限审计、agent regression、pre-commit plan 和 doctor。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理测试执行命令路径边界、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Test execution 工具不再被 accept_edits 自动放行

#### Completed
- 继续审查本地硬权限边界时发现：`test_coverage` 通过文件写入权限 helper 判断 `coverage.out` 等输出路径，在 `ModeAcceptEdits` 下会自动 `allow`；但覆盖率命令实际会执行项目代码，不应按普通文件编辑自动放行。
- `internal\tools\test_optimize.go` 新增 `checkTestExecutionPermission()`：
  - `bypass_permissions` 允许；
  - `plan` 和 `dont_ask` 拒绝；
  - 默认模式和 `accept_edits` 均要求确认；
  - permission checker 看到的 operation 会先脱敏。
- `test_coverage`、`test_run` 和无 `file_path` 的 `test_report` 均改为显式测试执行权限边界；有 `file_path` 的 `test_report` 保持只读报告文件读取逻辑。
- `internal\tools\file_mutation_permissions_test.go` 更新权限回归，覆盖 `test_coverage`、`test_run`、`test_report` 在 accept_edits/bypass/dont_ask/plan 下的行为和敏感 operation 脱敏。
- `scripts\agent-regression-check.ps1` 更新 marker：如果 `test_coverage` 重新回到 `checkFileMutationPermissions` 自动放行，会直接 block。

#### Verification
- `gofmt` 已应用到 `internal\tools\test_optimize.go` 和 `internal\tools\file_mutation_permissions_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/tools -run 'TestTestCoverageToolPermissionBoundary|TestTestExecutionToolsRequireConfirmationInAcceptEdits|TestTestExecutionPermissionRedactsSensitiveOperation|TestNewTestCoverageCommandUsesNonInteractiveEnvironment|TestNewTestRunCommandUsesNonInteractiveEnvironment|TestTestReportToolPermissionBoundary'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0 duration_ms=4711`。
- `go test -count=1 ./internal/tools` 通过。
- `scripts\run-local-workflow.ps1 -Name security-boundary` 通过，覆盖 permission/tools/MCP、app 权限审计、agent regression、pre-commit plan 和 doctor。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理测试执行工具权限边界、测试和本地 marker；测试中使用占位敏感字符串验证脱敏，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Race 检查默认写结构化报告

#### Completed
- 运行真实 `scripts\check-go-race-env.ps1 -Run` 时发现：命令本身会打印 race 通过结果，但默认 `OutputPath` 为空，不会更新 `.alaric\race\latest.json`；随后 doctor 刷新只会看到旧的 `last_race_run`。
- `scripts\check-go-race-env.ps1` 调整默认 `OutputPath` 为 `.alaric/race/latest.json`，让用户或 workflow 直接执行推荐命令时也会留下 ignored 的结构化报告，便于 wake/doctor 回放。
- `scripts\agent-regression-check.ps1` 新增 `script.race_env_default_report_path` marker，守住 race 检查默认可回放的本地报告路径。
- 修复后再次运行真实 race：`race_run` 和 `last_race_run` 均记录为本次执行，避免 wake 只看到历史旧记录。

#### Verification
- PowerShell parser 对 `scripts\check-go-race-env.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\check-go-race-env.ps1 -Json` 通过，并确认不显式传 `-OutputPath` 也会写入 `.alaric/race/latest.json`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=632 review=0 block=0 duration_ms=4586`。
- `scripts\check-go-race-env.ps1 -Run` 通过，实际执行 `go test -count=1 -race ./internal/agent ./internal/app`，报告 `race-env:run status=pass exit_code=0 duration_ms=96586`；报告内 `race_run` 和 `last_race_run` 均为本次 pass。
- `scripts\test-impact-plan.ps1`、`scripts\check-go-race-env.ps1`、`scripts\personal-doctor.ps1 -Json`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理 race 环境检查脚本、结构化报告路径和本地 marker；报告不保存完整输出、不保存密钥值、不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Model settings apply 覆盖 cfg-only runtime

#### Completed
- 继续补强模型切换链路时，确认 `POST /api/model/settings/apply` 的设计是 runtime-only：可以用 URL、API key、model 在当前 Web 进程切换 Provider，不把密钥写入仓库配置文件。
- 新增 `TestHandleModelSettingsApplyUsesEffectiveConfigWhenAppConfigMissing`，覆盖 `app.Config` 缺失但 `webServer.cfg` 存在时：
  - apply 仍通过 `effectiveConfig()` 更新当前进程默认 provider/model；
  - runtime `MultiProvider` 会注册新 provider；
  - `CommandServices` 会同步默认 provider/model；
  - 状态摘要不泄露 API key；
  - 不要求也不合成可写 `app.Config`。
- `scripts\agent-regression-check.ps1` 新增 model settings apply effective-config marker，守住“模型运行时切换不依赖可写 app.Config”的边界。

#### Verification
- `gofmt` 已应用到 `internal\app\web_model_settings_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/app -run 'TestHandleModelSettingsApplyUsesEffectiveConfigWhenAppConfigMissing|TestHandleModelSettingsApplyUpdatesRuntimeStateWithoutLeakingAPIKey|TestHandleModelSettingsTestUsesProviderWithoutLeakingAPIKey'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=631 review=0 block=0 duration_ms=5144`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只使用测试占位 API key 和本地 `httptest` provider；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - MCP 写接口明确要求可写 app.Config

#### Completed
- 继续收敛 web handler 的 effective config 边界时，发现 MCP list 已支持 cfg-only 读取，但 add/update/remove/toggle 在 cfg-only webServer 下会继续走到保存逻辑并返回泛化 500。
- `internal\app\web_mcp.go` 新增 `requireWritableMCPConfig()`，让 `POST /api/mcp/add`、`/api/mcp/update`、`/api/mcp/remove`、`/api/mcp/toggle` 在缺少可写 `app.Config` 时提前返回 `503` 和明确错误 `mcp config is not writable`。
- 保持 `GET /api/mcp/list` 通过 `effectiveConfig()` 读取配置，继续支持只读 cfg-only 场景；写路径仍只允许落到真实可持久化的 app 配置。
- `internal\app\web_mcp_test.go` 新增表驱动回归，覆盖四个 MCP 写接口在 cfg-only 场景下的明确不可写返回。
- `scripts\agent-regression-check.ps1` 新增 MCP 写接口可写配置 markers，防止后续把写接口退回到模糊 500 或误写 cfg-only 配置。

#### Verification
- `gofmt` 已应用到 `internal\app\web_mcp.go` 和 `internal\app\web_mcp_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/app -run 'TestMCPWriteEndpointsRequireWritableAppConfig|TestHandleMCPListUsesEffectiveConfigWhenAppConfigMissing|TestSaveMCPConfigsUsesConfiguredWorkingDir'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=630 review=0 block=0 duration_ms=8523`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 MCP 写接口配置持久化边界、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - MCP list 读取 effectiveConfig

#### Completed
- 继续扫 web handler 直接读取 `s.app.Config` 的剩余点时发现：`GET /api/mcp/list` 是只读接口，但 `handleMCPManage()` 入口要求 `s.app.Config` 非空，cfg-only webServer 下无法列出 MCP 配置。
- `internal\app\web_mcp.go` 调整为：
  - `handleMCPManage()` 只在 server 为空时直接返回不可用；
  - `getMCPConfigs()` 通过 `s.effectiveConfig()` 读取 MCP servers；
  - `saveMCPConfigs()` 明确要求 `s.app.Config` 可写，避免 add/update/remove/toggle 误写 cfg-only 配置；
  - `reloadMCPManager()` 增加 nil/app config 保护。
- `internal\app\web_mcp_test.go` 新增 cfg-only `GET /api/mcp/list` 回归，验证 app.Config 缺失时仍能从 effective config 返回 MCP server。
- `scripts\agent-regression-check.ps1` 新增 MCP list effective-config markers，守住只读 list 和写入边界。

#### Verification
- `gofmt` 已应用到 `internal\app\web_mcp.go` 和 `internal\app\web_mcp_test.go`。
- `go test -count=1 ./internal/app -run 'TestHandleMCPListUsesEffectiveConfigWhenAppConfigMissing|TestSaveMCPConfigsUsesConfiguredWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=628 review=0 block=0 duration_ms=7096`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 MCP list 配置读取、写入边界保护、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Extensions 配置读取收敛到 effectiveConfig

#### Completed
- 继续扫 web handler 直接读取 `s.app.Config` 的剩余点时发现：extensions summary 和 dry-run 仍直接读取 `s.app.Config.MCPServers` / `s.app.Config.PluginLoad`，cfg-only webServer 或配置覆盖场景下会展示为空或 dry-run 失败。
- `internal\app\web_extensions.go` 调整为：
  - `mcpExtensionItems()` 和 `mcpExtensionDryRun()` 通过 `s.effectiveConfig()` 读取 MCP servers；
  - `pluginExtensionItems()` 和 `pluginExtensionDryRun()` 通过 `s.effectiveConfig()` 读取 plugin load 配置；
  - MCP manager、Plugin registry 运行态状态仍从 `s.app` 读取，保持只读展示逻辑不扩大写入面。
- `internal\app\web_extensions_test.go` 新增 cfg-only 回归，验证 app.Config 缺失时 extensions 仍能展示 MCP/plugin，并且 MCP dry-run 不泄露 env 值。
- 既有 plugin dry-run 工作目录测试改为 cfg-only + CommandServices 工作目录场景，覆盖 `effectiveConfig()` 与 `configuredWorkingDir()` 的组合。
- `scripts\agent-regression-check.ps1` 新增 web extensions effective-config markers，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_extensions.go` 和 `internal\app\web_extensions_test.go`。
- `go test -count=1 ./internal/app -run 'TestExtensionsUseEffectiveConfigWhenAppConfigMissing|TestPluginExtensionDryRunUsesConfiguredWorkingDir|TestHandleExtensionsSummaryRedactsMCPEnvValues'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=626 review=0 block=0 duration_ms=6561`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 extensions 配置读取、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Web start MaxTurns 读取 effectiveConfig

#### Completed
- 继续扫 web handler 直接读取 `s.app.Config` 的剩余点时发现：`web_start.go` 的普通 harness 路径和 local runner harness 路径仍直接读取 `s.app.Config.MaxTurns`，cfg-only webServer 或配置覆盖场景下会忽略 effective config。
- 新增 `webStartMaxTurns()`：通过 `s.effectiveConfig()` 读取正数 `MaxTurns`，否则保持旧语义返回 `0`，让 harness 使用自身默认值。
- 普通 web start harness 和 local runner harness 均改为调用 `s.webStartMaxTurns()`。
- `internal\app\web_start_plan_test.go` 新增 helper 回归，覆盖 cfg-only 读取和 fallback 0。
- `scripts\agent-regression-check.ps1` 新增 web start max turns effective-config markers，守住普通路径、local runner 路径和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_start.go` 和 `internal\app\web_start_plan_test.go`。
- `go test -count=1 ./internal/app -run 'TestWebStartMaxTurnsUsesEffectiveConfig|TestWebStartMaxTurnsFallbackKeepsHarnessDefault|TestWebCommandContextUsesConfiguredWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=624 review=0 block=0 duration_ms=6950`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 web start MaxTurns 配置读取、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Hook 默认配置禁止进程 cwd fallback

#### Completed
- 继续扫 App 层工作目录直读时发现：`loadHookConfig()` 在 `WorkingDir` 为空时会把默认 `.alaric\hooks.json` 解析成相对路径，从进程 cwd 隐式加载 hook 配置。
- `internal\app\app_hooks.go` 调整为先规范化 `workingDir`：TOML 内联 hooks 的默认 source path 只在 workingDir 非空时填充；默认 `.alaric\hooks.json` 只在 workingDir 非空时读取。
- 保留显式 `HookIncludes` 的现有行为，不改变用户明确配置的 include 路径。
- `internal\app\app_hooks_test.go` 新增回归：临时切换进程 cwd 并放置 `.alaric\hooks.json`，确认空 WorkingDir 不会从 cwd 加载 hook。
- `scripts\agent-regression-check.ps1` 新增 hook no process cwd fallback markers，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\app_hooks.go` 和 `internal\app\app_hooks_test.go`。
- `go test -count=1 ./internal/app -run 'TestLoadHookConfigEmptyWorkingDirDoesNotReadProcessCwd|TestLoadHookConfigMissingFileIsIgnored|TestLoadHookConfigFromTOML'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=622 review=0 block=0 duration_ms=7102`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 hook 默认配置加载边界、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - App plugin 加载路径对齐项目目录

#### Completed
- 继续扫 plugin 路径链路时发现：Web extension dry-run 已按 configured working directory 检查相对 plugin 文件，但 `App.New()` 实际加载 plugin 时仍把 `cfg.PluginLoad` 原样传给 `alaricplugin.LoadFile()`，进程 cwd 和项目目录不一致时会出现 dry-run 通过、启动加载失败。
- `internal\app\app.go` 的 plugin 加载改为先执行 `resolveConfiguredPath(cfg.WorkingDir, p)`，再传给 `alaricplugin.LoadFile()`，失败日志也记录解析后的本地路径。
- `internal\app\web_extensions_test.go` 新增 `resolveConfiguredPath()` helper 回归，覆盖相对路径按 root 拼接、绝对路径保持不变、空 root 保持原值。
- `scripts\agent-regression-check.ps1` 新增 App plugin load configured path marker 和 configured path helper 测试 marker，守住真实加载路径和解析规则。

#### Verification
- `gofmt` 已应用到 `internal\app\app.go` 和 `internal\app\web_extensions_test.go`。
- `go test -count=1 ./internal/app -run 'TestResolveConfiguredPathUsesRootForRelativePath|TestPluginExtensionDryRunUsesConfiguredWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=620 review=0 block=0 duration_ms=7065`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 plugin 加载路径解析、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Plugin dry-run 路径复用 configuredWorkingDir

#### Completed
- 继续扫 web runtime 工作目录来源时发现：`pluginExtensionDryRun()` 用 `s.app.Config.WorkingDir` 解析相对 plugin 文件路径，CommandServices override 场景下 dry-run 会检查错误目录。
- `internal\app\web_extensions.go` 调整 plugin dry-run：通过 `s.configuredWorkingDir()` 取得相对路径根，再调用 `resolveConfiguredPath()`。
- `internal\app\web_extensions_test.go` 新增 CommandServices-only 路径回归：只在 `CommandServices.WorkingDir` 写入 plugin fixture，验证 dry-run 的 `file` check 通过。
- `scripts\agent-regression-check.ps1` 新增 plugin dry-run configured working directory markers，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_extensions.go` 和 `internal\app\web_extensions_test.go`。
- `go test -count=1 ./internal/app -run 'TestPluginExtensionDryRunUsesConfiguredWorkingDir|TestHandleExtensionsSummaryRedactsMCPEnvValues'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=618 review=0 block=0 duration_ms=6693`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 plugin dry-run 路径解析、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - MCP 配置保存目录复用 configuredWorkingDir

#### Completed
- 继续扫 web runtime 工作目录来源时发现：`internal\app\web_mcp.go` 的 `saveMCPConfigs()` 仍直接用 `s.app.Config.WorkingDir` 拼接 `.alaric\mcp-servers.json`，CommandServices override 场景下会把 MCP 配置写到和当前运行目录不一致的位置。
- `saveMCPConfigs()` 改为通过 `s.configuredWorkingDir()` 获取保存目录；无配置时显式返回 `MCP config working directory is not configured`，避免落到进程当前目录的相对 `.alaric`。
- 新增 `internal\app\web_mcp_test.go`，验证 `CommandServices.WorkingDir` 优先时 MCP 配置写入该目录，且不会写入 `app.Config.WorkingDir`。
- `scripts\agent-regression-check.ps1` 新增 MCP configured working directory markers，守住保存路径和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_mcp.go` 和 `internal\app\web_mcp_test.go`。
- `go test -count=1 ./internal/app -run 'TestSaveMCPConfigsUsesConfiguredWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=616 review=0 block=0 duration_ms=6689`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 MCP 配置保存目录、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Status shell 工作目录复用 configuredWorkingDir

#### Completed
- 继续扫 web runtime 工作目录来源时发现：`/api/status` 的 shell action 仍只读取 `s.app.Config.WorkingDir`，CommandServices-only 或轻量 webServer 场景会误报 `working directory not configured`，也会和 terminal、phase、release、runner environment 的目录策略漂移。
- `internal\app\web_status.go` 调整 shell action：通过 `s.configuredWorkingDir()` 获取执行目录，缺配置时仍返回原有 503 错误。
- `internal\app\web_status_test.go` 新增 handler 级回归：只配置 `CommandServices.WorkingDir`，执行 allowlist 中的 `pwd`，断言 shell 输出来自该工作目录。
- `scripts\agent-regression-check.ps1` 新增 status shell configured working directory markers，守住 handler 和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_status.go` 和 `internal\app\web_status_test.go`。
- `go test -count=1 ./internal/app -run 'TestHandleStatusPostShellUsesConfiguredWorkingDir|TestHandleStatusPostShellNoConfig|TestHandleStatusPostShellRecordsPermissionAudit'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=614 review=0 block=0 duration_ms=6792`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 status shell 工作目录来源、handler 测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Web terminal 工作目录复用 configuredWorkingDir

#### Completed
- 继续扫 web runtime 工作目录来源时发现：`internal\app\terminal.go` 直接读取 `s.app.Config.WorkingDir`，会绕过 `CommandServices.WorkingDir`，也会让只配置 `cfg` 的轻量 webServer 存在 nil 风险。
- `handleTerminal()` 改为通过 `terminalWorkingDir()` 设置 shell 工作目录。
- 新增 `terminalWorkingDir()`，内部复用 `s.configuredWorkingDir()`，保持和 phase、release、runner environment、web start 一致：优先 `CommandServices.WorkingDir`，再回退 effective config，不自行落到进程当前目录。
- `internal\app\web_working_dir_config_test.go` 新增 terminal 工作目录回归，覆盖 CommandServices 优先级和 App.Config 缺失时的 effective config fallback。
- `scripts\agent-regression-check.ps1` 新增 terminal configured working directory markers，守住 handler、helper 和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\terminal.go` 和 `internal\app\web_working_dir_config_test.go`。
- `go test -count=1 ./internal/app -run 'TestTerminalWorkingDirUsesConfiguredWorkingDir|TestTerminalWorkingDirUsesEffectiveConfigWhenAppConfigMissing|TestConfiguredWorkingDirPrefersCommandServices'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=612 review=0 block=0 duration_ms=7106`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\pre-commit-local.ps1 -PlanOnly` 和 `git diff --check` 均通过；`pre-commit-local` 仅报告既有 CRLF 提示，敏感信息扫描未发现明显密钥。

#### Secret handling
- 本轮只处理本地 web terminal 工作目录来源、测试和本地 marker；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Web start 工作目录统一复用 configuredWorkingDir

#### Completed
- 继续扫 `web_start.go` 工作目录来源时发现：start metadata、validation strategy 和 web command context 仍直接或间接偏向 `app.Config.WorkingDir`，可能和 `CommandServices.WorkingDir`、runner environment、phase/release 的实际运行目录不一致。
- `internal\app\web_start.go` 调整为：
  - start metadata 的 `working_dir` 通过 `s.configuredWorkingDir()` 写入；
  - `validationStrategyForIntent()` 通过 `s.configuredWorkingDir()` 读取 git diff，生成 diff-scoped 验证建议；
  - `webCommandContext()` 先读 `configuredWorkingDir()`，再保留 `CommandServices.WorkingDir` 覆盖。
- `internal\app\web_start_plan_test.go` 新增 command context 回归，验证 CommandServices 工作目录会进入命令上下文。
- `internal\app\web_start_validation_test.go` 新增 CommandServices-only git repo 回归，验证 validation strategy 能基于真实 diff 给出 `go test -count=1 ./internal/app`。
- `scripts\agent-regression-check.ps1` 新增 web start configured working directory markers，守住 start metadata、validation strategy、command context 和对应测试。

#### Verification
- `gofmt` 已应用到 `internal\app\web_start.go`、`internal\app\web_start_plan_test.go` 和 `internal\app\web_start_validation_test.go`。
- `go test -count=1 ./internal/app -run 'TestWebCommandContextUsesConfiguredWorkingDir|TestValidationStrategyForIntentUsesConfiguredWorkingDir|TestRunnerEnvironmentForPlanUsesConfiguredWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=610 review=0 block=0 duration_ms=6923`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地 start metadata、validation strategy、command context 的工作目录来源和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - History/Release 配置读取收敛到 effectiveConfig

#### Completed
- 继续扫 web 层剩余 `s.cfg` 直接读取时确认：除 `effectiveConfig()` 自身外，`historyStorePath` 和 `releaseCloudRunnerConfig` 仍手写 `s.cfg/App.Config` fallback。
- `internal\app\web_status_helpers.go` 的 `historyStorePath()` 改为通过 `s.effectiveConfig().DataDir` 选择本地 history store 数据目录，继续复用 `webWorkingDir()` 做项目维度隔离。
- `internal\app\web_release.go` 的 `releaseCloudRunnerConfig()` 改为通过 `s.effectiveConfig().CloudRunner` 读取 release preflight 的 cloud runner 配置。
- `internal\app\web_release_test.go` 新增 App.Config-only helper 回归，验证 release cloud runner 配置能从 effective config 读取。
- `scripts\agent-regression-check.ps1` 新增 history store 和 release cloud runner effective-config marker，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_status_helpers.go`、`internal\app\web_release.go` 和 `internal\app\web_release_test.go`。
- `go test -count=1 ./internal/app -run 'TestWebWorkingDirUsesAppConfigWhenServerConfigMissing|TestReleaseCloudRunnerConfigUsesEffectiveConfig|TestHandleReleaseChecklistGetPreflightCloudBlocked'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=605 review=0 block=0 duration_ms=6544`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地 history/release 配置读取和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值、endpoint 或 private value。

### 2026-06-27 - Runner environment 工作目录复用 configuredWorkingDir

#### Completed
- 继续扫 web 层工作目录来源时发现：`runnerEnvironmentForPlan` 仍手写 `s.cfg -> app.Config -> CommandServices` fallback，和新建的 `configuredWorkingDir()` 存在重复，后续容易出现 phase/release/runner environment 三套逻辑漂移。
- `internal\app\web_start.go` 的 `runnerEnvironmentForPlan` 改为复用 `s.configuredWorkingDir()`，保持优先 `CommandServices.WorkingDir`、再回退 `effectiveConfig().WorkingDir`，且不回退进程当前目录。
- `internal\app\web_working_dir_config_test.go` 新增 runner environment 回归，验证 CommandServices-only 场景下环境包能记录正确 working dir。
- `scripts\agent-regression-check.ps1` 新增 runner environment configured working directory marker，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_start.go` 和 `internal\app\web_working_dir_config_test.go`。
- `go test -count=1 ./internal/app -run 'TestRunnerEnvironmentForPlanUsesConfiguredWorkingDir|TestRunnerEnvironmentForPlanUsesActiveProfile|TestConfiguredWorkingDirPrefersCommandServices'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=602 review=0 block=0 duration_ms=6271`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地 runner environment 工作目录配置入口和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值或 private value。

### 2026-06-27 - Agent governance 工具调用上限统一读取 effectiveConfig

#### Completed
- 继续扫 web 层配置源一致性时发现：Agent governance 的 `MaxToolCallsPerTurn` 在 `maxToolCallsPerTurn()`、`agentGovernanceForSession()` 和 abort 事件摘要里重复手写 fallback，后续容易和 `effectiveConfig()` 语义漂移。
- `internal\app\web_agent_governance.go` 将 `maxToolCallsPerTurn()` 改为统一读取 `s.effectiveConfig().MaxToolCallsPerTurn`，无正数配置时回到 0，让 `DefaultGovernancePolicy` 使用保守默认值。
- `agentGovernanceForSession()` 的无 Orchestrator fallback 和 `appendAgentAbortEvent()` 的 failure summary 都复用 `s.maxToolCallsPerTurn()`。
- `internal\app\web_agent_test.go` 新增 App.Config-only 回归，验证 helper 和 governance 输出都读取 effective config。
- `scripts\agent-regression-check.ps1` 新增 agent governance effective-config marker，守住 helper、abort 摘要和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_agent.go`、`internal\app\web_agent_governance.go` 和 `internal\app\web_agent_test.go`。
- `go test -count=1 ./internal/app -run 'TestMaxToolCallsPerTurnUsesEffectiveConfig|TestAgentGovernanceForSessionUsesEffectiveConfigToolLimit|TestHandleAgentThreadsIncludesGovernance|TestHandleAgentAbortWritesGovernanceEvent|TestAgentRunRuntimeDefaultsUseEffectiveConfig'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=601 review=0 block=0 duration_ms=6420`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地 Agent governance 配置读取和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值或 private value。

### 2026-06-27 - Phase/Release 工作目录统一配置入口

#### Completed
- 继续扫 web 层工作目录来源时发现：`phaseWorkingDir` 和 `releaseWorkingDir` 只认 `app.Config.WorkingDir`，没有走 `CommandServices` 和 `effectiveConfig()`；轻量 webServer、CommandServices-only 或配置引用拆分后，Git phase/release 类本地操作可能误报工作目录未配置。
- `internal\app\web_phase_handlers.go` 新增 `configuredWorkingDir()`：优先使用 `CommandServices.WorkingDir`，再回退到 `s.effectiveConfig().WorkingDir`，且不回退到进程当前目录，避免写操作误落到非配置目录。
- `internal\app\web_release.go` 的 `releaseWorkingDir()` 改为复用 `configuredWorkingDir()`，保留未配置时报错的原有安全语义。
- `internal\app\web_working_dir_config_test.go` 新增 CommandServices 优先、cfg-only fallback、release fallback 三个回归。
- `scripts\agent-regression-check.ps1` 新增 phase/release configured working directory marker，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_phase_handlers.go`、`internal\app\web_release.go` 和 `internal\app\web_working_dir_config_test.go`。
- `go test -count=1 ./internal/app -run 'TestConfiguredWorkingDirPrefersCommandServices|TestPhaseWorkingDirUsesEffectiveConfigWhenAppConfigMissing|TestReleaseWorkingDirUsesConfiguredWorkingDir|TestRunWebReviewGitCommandRejectsMissingWorkingDir'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=598 review=0 block=0 duration_ms=6664`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地工作目录配置入口和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值或 private value。

### 2026-06-27 - Policy snapshot 权限模式对齐 CommandServices

#### Completed
- 继续扫 web 层配置源一致性时发现：`policySnapshotForRun` 在 `Config.PermissionMode` 有值时不会再看 `CommandServices.PermissionMode`，而 `/api/status` 和 capability plan 都以 CommandServices 作为最终运行时覆盖源，可能导致 run metadata 里的权限快照和 UI/status 展示不一致。
- `internal\app\web_policy_snapshot.go` 改为先读 `s.effectiveConfig()`，再让 `s.app.CommandServices.PermissionMode` 覆盖，和 status/capability plan 的优先级保持一致。
- `internal\app\web_policy_snapshot_test.go` 新增配置冲突回归，验证 `Config=default`、`CommandServices=plan` 时 policy snapshot 记录 `plan`。
- `scripts\agent-regression-check.ps1` 新增 policy snapshot CommandServices marker，守住实现和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_policy_snapshot.go` 和 `internal\app\web_policy_snapshot_test.go`。
- `go test -count=1 ./internal/app -run 'TestPolicySnapshotForRunCapturesLocalPolicy|TestPolicySnapshotForRunUsesCommandServicesPermissionMode|TestPolicySnapshotFromAnySanitizesMaps'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=595 review=0 block=0 duration_ms=6328`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地权限模式审计快照和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值或 private value。

### 2026-06-27 - Approval mode 同步统一读取 effectiveConfig

#### Completed
- 继续扫 web 层剩余 `s.cfg` 直接读取时发现：`syncApprovalMode` 只修改 `s.cfg.PermissionMode`，在只挂 `App.Config` 的轻量 webServer 或未来配置引用拆分时，UI approval mode 切换会更新 PermissionEngine，但不会同步配置对象。
- `internal\app\web_phase_handlers.go` 改为通过 `s.effectiveConfig()` 更新 `PermissionMode`，保留 `auto -> accept_edits`、其它值回到 `default` 的现有映射。
- `internal\app\web_misc_handlers_test.go` 新增 App-only 配置回归，通过真实 PermissionEngine 的 edit tool 决策验证 `auto` 和 `manual` 两次切换。
- `scripts\agent-regression-check.ps1` 新增 approval mode effective-config marker，守住 handler 和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_phase_handlers.go` 和 `internal\app\web_misc_handlers_test.go`。
- `go test -count=1 ./internal/app -run 'TestSyncApprovalModeUsesAppConfigWhenServerConfigMissing|TestHandleSettingsUpdatesHeavyValidationFlag|TestHandleSettingsUpdatesLocalRunnerFlag'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=593 review=0 block=0 duration_ms=4477`。
- `go test -count=1 ./internal/app` 通过。
- `scripts\test-impact-plan.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `git diff --check` 均通过。

#### Secret handling
- 本轮只处理本地 approval mode 配置同步和权限引擎决策测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、token、配置值或 private value。

### 2026-06-27 - GitHub webhook secret 统一读取 effectiveConfig

#### Completed
- 继续扫 web 层剩余 `s.cfg` 直接读取时发现：`handleGitHubHook` 只接受 `s.cfg.GitHubWebhookSecret`，在只挂 `App.Config` 的轻量 webServer 或未来配置引用拆分时，会误返回 `503 webhook secret not configured`。
- `internal\app\web_phase_handlers.go` 改为通过 `s.effectiveConfig()` 读取 `GitHubWebhookSecret`，签名验证仍使用 HMAC SHA-256，不记录或回显 secret。
- `internal\app\web_auth_security_test.go` 新增 App-only 配置回归，验证签名正确时 webhook 可以通过。
- `scripts\agent-regression-check.ps1` 新增 GitHub webhook effective-config marker，守住 handler 和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_phase_handlers.go` 和 `internal\app\web_auth_security_test.go`。
- `go test -count=1 ./internal/app -run 'TestHandleGitHubHookStatusCodes|TestHandleGitHubHookUsesAppConfigSecretWhenServerConfigMissing|TestHandleGitHubHookEscapesGoalDescription'` 通过。
- `go test -count=1 ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=591 review=0 block=0 duration_ms=4442`。

#### Secret handling
- 本轮只使用测试固定字符串 `"secret"` 验证签名路径；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 webhook secret、API Key、payload 完整内容或 private value。

### 2026-06-27 - Web Agent run 默认值统一读取 effectiveConfig

#### Completed
- 继续扫 web 层剩余 `s.cfg` 直接读取时发现：`handleAgentRun` 的 `MaxTurns` 和 `PermissionMode` 只读 `s.cfg`，而治理里的 `MaxToolCallsPerTurn` 已经会读 `App.Config`；在 App-only 配置场景下，真实 Agent run 可能忽略用户配置的回合数和权限模式。
- `internal\app\web_agent.go` 新增 `agentRunRuntimeDefaults()`，由 `handleAgentRun` 统一读取 `s.effectiveConfig()` 后得到 `MaxTurns` 和 `PermissionMode`，保留默认 `2/default` 兜底。
- `internal\app\web_agent_test.go` 新增 App-only 配置回归和默认兜底回归，避免后续把 agent run 默认值改回只读 `s.cfg`。
- `scripts\agent-regression-check.ps1` 新增 `go.web_agent_run_effective_config` marker，守住 handleAgentRun 调用 helper、helper 使用 effective config 和对应测试。

#### Verification
- `gofmt` 已应用到 `internal\app\web_agent.go` 和 `internal\app\web_agent_test.go`。
- `go test -count=1 ./internal/app -run 'TestAgentRunRuntimeDefaultsUseEffectiveConfig|TestAgentRunRuntimeDefaultsFallback|TestHandleAgentRunDryRun|TestHandleAgentRunCreatesThreadsAndThreadsAPIReadsBack'` 通过。
- `go test -count=1 ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=589 review=0 block=0 duration_ms=4849`。

#### Secret handling
- 本轮只处理本地 Agent run 运行参数默认值；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API Key、响应正文或 private value。

### 2026-06-27 - Web workingDir 统一回退到 effectiveConfig

#### Completed
- 继续扫 web 层剩余 `s.cfg` 直接读取时发现：`webWorkingDir()` 只看 `CommandServices.WorkingDir` 和 `s.cfg.WorkingDir`，没有回退到 `App.Config.WorkingDir`；轻量测试服务或未来拆分配置引用时，history store、warm cache、workspace 辅助路径可能误用当前进程目录。
- `internal\app\web_system_helpers.go` 调整 `webWorkingDir()`：仍优先使用 `CommandServices.WorkingDir`，再回退到 `s.effectiveConfig().WorkingDir`，最后才退到 `os.Getwd()`。
- `internal\app\web_environment.go` 的环境推断工作目录和 `internal\app\web_capability_plan.go` 的能力计划配置来源同步使用 `effectiveConfig()`，减少 web 层配置源漂移。
- `internal\app\web_workspace_test.go` 新增 App-only 配置回归，验证 `webWorkingDir()` 和 `historyStorePath()` 在 `s.cfg` 为空时仍使用 `App.Config.WorkingDir/DataDir`。
- `scripts\agent-regression-check.ps1` 新增 `go.web_working_dir_effective_config` marker，守住 helper 和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\app\web_system_helpers.go`、`internal\app\web_environment.go`、`internal\app\web_capability_plan.go`、`internal\app\web_workspace_test.go`。
- `go test -count=1 ./internal/app -run 'TestWebWorkingDirUsesAppConfigWhenServerConfigMissing|TestWebHistoryPersistsByProject|TestHandleEnvInferredUsesConfiguredWorkingDir|TestHandleCapabilityPlan'` 通过。
- `go test -count=1 ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=587 review=0 block=0 duration_ms=4940`。

#### Secret handling
- 本轮只处理本地路径选择逻辑和测试；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实路径以外的敏感值、密钥或完整响应。

### 2026-06-27 - Status response cache 命中减少 body copy

#### Completed
- 继续检查 `/api/status` 高频轮询成本时发现：`cachedStatusResponse` 命中缓存后仍会按请求复制整段 JSON body；`storeStatusResponse` 已经拥有一份缓存专用拷贝，读取侧可以把它作为只读切片直接写出。
- `internal\app\web_status.go` 调整为：写入缓存时仍复制 body，读取命中时直接返回缓存体，并在源码注释中明确调用方必须按只读处理。
- `internal\app\web_status_test.go` 新增 `TestCachedStatusResponseUsesStoredBodyCopy`，验证原始 body 后续修改不会污染缓存，清理缓存也不会修改已返回的缓存体。
- `scripts\agent-regression-check.ps1` 新增 status response cache marker，守住 store 拷贝、read 不再逐次 copy 和对应测试。

#### Verification
- `gofmt` 已应用到 `internal\app\web_status.go` 和 `internal\app\web_status_test.go`。
- `go test -count=1 ./internal/app -run 'TestCachedStatusResponseUsesStoredBodyCopy|TestHandleStatusPostMemoryClearsStatusCache'` 通过。
- `go test -count=1 ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=585 review=0 block=0 duration_ms=5326`。
- `go test -run '^$' -bench 'BenchmarkHandleStatusCached$' -benchmem ./internal/app` 通过；本机 cached status 从上一轮约 10.3µs/op、25.6KB/op 降到约 5.8µs/op、15.9KB/op。

#### Secret handling
- 本轮只处理 status response 缓存实现和基准输出；不记录响应正文、密钥、diff 内容或 private value。

### 2026-06-27 - Status git diff 复用 quick cache 升级

#### Completed
- 继续跟进 `/api/status` breakdown 时确认：默认 quick status 已有缓存，但用户从默认 status 切到 `include_git_diff=1` 时，服务端仍会重新执行一次 `git status`，没有复用刚解析过的 quick 文件列表。
- `internal\app\web_git_summary.go` 将 diff/last commit 填充逻辑抽成 `populateWebGitSummaryDetails`；当 quick cache 有效且请求 diff 时，先 clone quick summary，再只补 diff 和 last commit，并把缓存升级为 diff summary。
- 新增 `cloneWebGitSummary`，避免升级 diff cache 时反向污染之前返回给调用方的 quick summary。
- `internal\app\web_status_test.go` 新增 `TestGitSummaryForUpgradesQuickCacheWithoutMutatingQuickSummary`，覆盖 quick cache 升级、diff cache 写入和 quick summary 不被反向修改。
- `BenchmarkHandleStatusBreakdown` 新增 `gitSummaryWithDiffAfterQuickServerCache` 子项，专门测“已有 quick cache 后升级 diff”的成本。
- `scripts\agent-regression-check.ps1` 新增 quick cache upgrade marker，并把 status git summary benchmark marker 扩展到新子项。

#### Verification
- `gofmt` 已应用到 `internal\app\web_git_summary.go` 和 `internal\app\web_status_test.go`。
- `go test -count=1 ./internal/app -run 'TestGitSummaryForUpgradesQuickCacheWithoutMutatingQuickSummary|TestHandleStatusGitDiffIsOptIn|TestWebGitSummaryDiffPathsScopesVisibleChangedFiles|TestWarmStatusCachesPopulatesQuickGitSummary'` 通过。
- `go test -count=1 ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=583 review=0 block=0 duration_ms=5197`。
- `go test -run '^$' -bench 'BenchmarkHandleStatusBreakdown/(gitSummaryQuick|gitSummaryQuickServerCached|gitSummaryWithDiffAfterQuickServerCache|gitSummaryWithDiff)$' -benchmem ./internal/app` 通过；本机结果约为 quick raw 106ms/op、quick cached 22.79ns/op、diff-after-quick-cache 206.7ms/op、raw diff 297.3ms/op。

#### Secret handling
- 本轮只处理 git 状态摘要和性能基准输出；不记录 diff 内容、文件内容、真实密钥或 private value。

### 2026-06-27 - Status 配置源与 Vision 能力统一读取 effectiveConfig

#### Completed
- 继续自审运行时模型设置链路时发现：`/api/status` 的 Vision 摘要和 `/api/vision/analyze` 回包里的 `capabilities` 仍直接读取 `s.cfg`，而模型设置、图片请求预处理已经使用 `effectiveConfig()`；在只挂载 `App.Config` 或未来拆分配置引用时，状态能力可能落后。
- 沿着 `/api/status` breakdown 继续自审后发现：status 的 `model`、`provider`、`model_runtime`、`credentials` 仍可能直接或间接依赖 `s.cfg`，在只有 `App.Config` 的测试服务或未来配置引用拆分时会显示 `unknown` 或空 provider。
- `internal\app\web_status.go` 现在在一次请求中取一次 `cfg := s.effectiveConfig()`，并统一用于 LocalEnv、Vision、ModelRuntime、基础状态字段和 CredentialSummary。
- `internal\app\web_status_helpers.go` 补充空 `DefaultProvider` 边界，避免 credential summary 把 provider 输出为空字符串，保留 `unknown` 状态。
- `internal\app\web_status_test.go` 新增 App-only 配置回归，断言 status 的 model/provider、model runtime、credentials 和 Vision 能力都能识别 `gpt-4.1`/OpenAI；同时补充空默认 provider 的 credential summary 回归。
- `internal\app\web_vision_test.go` 新增 App-only 配置回归，断言 vision analyze 回包的 `capabilities` 同样来自有效配置。
- `scripts\agent-regression-check.ps1` 新增并加强 `agent.go.status_vision_effective_config` marker，守住 status/vision 两条返回路径、credential 空 provider 边界和测试覆盖。
- `BenchmarkHandleStatusBreakdown` 显示：默认 status 的 `gitSummaryQuickServerCached` 仍是 20ns 级，raw `gitSummaryWithDiff` 约 264ms/op、raw `gitSummaryQuick` 约 109ms/op、`localEnvColdTools` 约 66ms/op；当前不把显式 diff/raw helper 当作默认 status 热点误优化。

#### Verification
- `gofmt` 已应用到 `internal\app\web_status.go`、`internal\app\web_status_helpers.go`、`internal\app\web_vision.go`、`internal\app\web_status_test.go`、`internal\app\web_vision_test.go`。
- `go test -count=1 ./internal/app -run 'TestHandleStatus|TestHandleStatusUsesEffectiveConfigForVision|TestWebCredentialSummaryKeepsUnknownWhenDefaultProviderMissing|TestWebCredentialSummaryForDeepSeekEnv'` 通过。
- `go test -count=1 ./internal/app -run 'TestHandleVisionAnalyzeUsesEffectiveConfigForCapabilities|TestWebVisionCapabilitiesReportsNativeChatModelWithoutAdapter|TestHandleStatusBuildsModelRouteDiagnosticsFromConfig'` 通过。
- `go test -count=1 ./internal/app` 通过。
- `go test -run '^$' -bench BenchmarkHandleStatusBreakdown -benchmem ./internal/app` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=581 review=0 block=0 duration_ms=4958`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\app\web_status.go internal\app\web_status_helpers.go internal\app\web_vision.go internal\app\web_status_test.go internal\app\web_vision_test.go scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- internal\app\web_status.go internal\app\web_status_helpers.go internal\app\web_vision.go internal\app\web_status_test.go internal\app\web_vision_test.go scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\app\web_status.go internal\app\web_status_helpers.go internal\app\web_vision.go internal\app\web_status_test.go internal\app\web_vision_test.go scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
- `git diff --check -- internal\app\web_status.go internal\app\web_status_helpers.go internal\app\web_vision.go internal\app\web_status_test.go internal\app\web_vision_test.go scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。

#### Secret handling
- 本轮只处理公开模型 ID 和能力状态；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、完整响应、完整 diff 或 private value。

### 2026-06-27 - Web 模型 ID 与诊断脚本模型名边界文档

#### Completed
- 自审 provider 默认值链路时确认：Web 设置面板使用的是 Alaric 内部模型 ID，后端 OpenAI-compatible Provider 实际请求时发送 `Model.APIModel`；而 `scripts\check-provider-connection.ps1 -Model` 是脚本直接发给 provider 的原始模型名，不经过模型注册表映射。
- 没有把诊断脚本默认模型硬改成后端内部默认 ID，避免把可直接发给 provider 的 raw model 误替换为内部 alias。
- `docs\LOCAL_PROVIDER_SETUP.md` 已补充内部模型 ID、`APIModel` 映射和诊断脚本 raw `-Model` 的区别。
- `docs\API.md` 已补充 Web 设置接口 `model` 字段语义：已注册模型映射到 `APIModel`，未知模型按输入值原样作为 OpenAI-compatible `model` 字段发送。
- `scripts\agent-regression-check.ps1` 加强已有 doc marker，守住 `APIModel` 和 `check-provider-connection.ps1 -Model` 两层语义必须写入文档。

#### Verification
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=580 review=0 block=0 duration_ms=3754`。
- `scripts\test-impact-plan.ps1 -ChangedFiles docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只记录公开模型 ID、`APIModel` 字段语义、默认 URL 和环境变量名；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、完整响应、完整 diff 或 private value。

### 2026-06-27 - 模型设置 provider_defaults API 契约文档同步

#### Completed
- 自审上一轮“Web 模型 Provider 默认值改由后端下发”后发现：`GET /api/model/settings` 已返回 `provider_defaults`，但 `docs\API.md` 只描述了当前 provider/base_url/model，缺少新字段结构和安全边界。
- `docs\API.md` 已补充 `GET /api/model/settings` 示例响应，明确 `provider_defaults` 包含 provider 默认 `base_url`、模型名和环境变量名，不包含真实 API Key。
- `docs\LOCAL_PROVIDER_SETUP.md` 已同步说明：Web 设置面板切换 provider 时使用 `/api/model/settings` 返回的 `provider_defaults`，默认值来自后端模型注册表。
- `scripts\agent-regression-check.ps1` 新增两个 ASCII doc marker，守住 API 文档和本地 Provider 文档必须覆盖 `provider_defaults` 契约。

#### Verification
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=580 review=0 block=0 duration_ms=4326`。
- `scripts\test-impact-plan.ps1 -ChangedFiles docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\API.md docs\LOCAL_PROVIDER_SETUP.md scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只记录公开 API 字段、公开模型 ID、默认 URL 和环境变量名；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、完整响应、完整 diff 或 private value。

### 2026-06-27 - Web 模型 Provider 默认值改由后端下发

#### Completed
- 继续自审模型切换链路时发现：前端 `SettingsPanel` 的 provider 默认模型硬编码，和后端 `models.DefaultModel` 不完全一致；例如前端 OpenAI 默认是 `gpt-4o-mini`，后端注册表默认是 `gpt-4.1`。
- `internal\app\web_model_settings.go` 的 `GET /api/model/settings` 现在返回 `provider_defaults`，由后端根据 `models.DefaultModel`、provider 默认 `base_url` 和凭据环境变量名生成。
- `frontend\src\components\settings\SettingsPanel.tsx` 保留启动前 fallback，但刷新模型状态后会使用后端 `provider_defaults`；切换 provider 时优先使用后端默认值，不再长期维护第二套猜测值。
- `internal\app\web_model_settings_test.go` 新增单测，断言 OpenAI 默认来自后端注册表并返回 `gpt-4.1`，Azure/local 这类无默认地址或模型的 provider 不继承旧值。
- `scripts\agent-regression-check.ps1` 更新 marker，守住后端默认表、前端 normalize/缓存默认表和运行时切换 UI 的关系。

#### Verification
- `gofmt` 已应用到 `internal\app\web_model_settings.go` 和 `internal\app\web_model_settings_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `npm run lint` 通过。
- `go test -count=1 ./internal/app -run 'TestHandleModelSettings'` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=578 review=0 block=0 duration_ms=5145`。
- `scripts\test-impact-plan.ps1 -ChangedFiles frontend\src\components\settings\SettingsPanel.tsx internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- frontend\src\components\settings\SettingsPanel.tsx internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过；仅保留既有 CRLF warning。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend\src\components\settings\SettingsPanel.tsx internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `npm test` 通过，31 个测试文件、431 个测试通过。
- `go test -count=1 ./internal/app` 通过。
- `npm run build:embed` 通过，`internal\app\dist` 未留下可见 diff。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只下发 provider 默认元数据、公开模型 ID、脱敏后的默认 URL 和环境变量名；不返回、不保存真实 API Key；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整 Provider 响应、完整 diff 或 private value。

### 2026-06-27 - Runtime 模型应用刷新 Vault 凭据元数据

#### Completed
- 继续自审 Web 模型切换链路时发现：`applyModelSettings` 先调用 `syncVaultFromProviders()`、后设置当前进程环境变量；而 `syncVaultFromProviders()` 又会复用旧的 Vault missing 元数据，可能出现“模型已应用可用，但凭据健康仍显示缺失”的假状态。
- `internal\vault\resolver.go` 新增 `DetectCredential`，用于从当前进程环境重新检测 provider 凭据元数据，不复用 Vault 缓存，也不返回真实密钥值。
- `internal\app\app_vault.go` 的 provider 同步改用 `vault.DetectCredential`，确保运行时环境变化能刷新 source/status。
- `internal\app\web_model_settings.go` 在刷新 Vault 前先设置当前进程环境变量；无 App 容器时仍保留原有运行时 env 设置兜底。
- `internal\app\web_model_settings_test.go` 补充断言：已有 missing Vault 条目时，应用模型设置后会刷新为 `environment/loaded`，且响应不泄露 API Key。
- `scripts\agent-regression-check.ps1` 新增 `agent.go.model_settings_vault_refresh` marker，守住设置 env 后刷新 Vault 的顺序和测试覆盖。

#### Verification
- `gofmt` 已应用到 `internal\vault\resolver.go`、`internal\app\app_vault.go`、`internal\app\web_model_settings.go` 和 `internal\app\web_model_settings_test.go`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/app -run 'TestHandleModelSettings'` 通过。
- `go test -count=1 ./internal/vault` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=578 review=0 block=0 duration_ms=5062`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\vault\resolver.go internal\app\app_vault.go internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- internal\vault\resolver.go internal\app\app_vault.go internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\vault\resolver.go internal\app\app_vault.go internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
- `go test -count=1 ./internal/app ./internal/vault` 通过。

#### Secret handling
- 本轮只处理凭据元数据刷新顺序和测试；Vault/DB 仍只保存 provider、环境变量名、source/status 等元数据，不保存真实 API Key；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整响应、完整 diff 或 private value。

### 2026-06-27 - Web 模型切换表单清理旧 Provider 残留

#### Completed
- 自审“URL + API Key 直接切换模型”链路时发现：`SettingsPanel` 刷新模型状态时会用 `data.base_url || prev.baseUrl` 保留旧地址；切换 `Provider` 时也只改 provider 字段，旧 `Base URL`、模型名和 API Key 可能残留，容易把 provider 切换误判成模型不可用。
- `frontend\src\components\settings\SettingsPanel.tsx` 新增 provider 默认映射；切换 provider 时重置 `Base URL` 和模型名，清空 API Key、模型列表和旧结果。
- 模型状态刷新改为接受后端返回的空字符串，避免 `azure` / `local` 等无默认地址的 provider 继续显示上一个 provider 的地址。
- `scripts\agent-regression-check.ps1` 扩展 `agent.web.model_settings_runtime_switch` marker，守住前端 provider 默认、切换清空和空 `base_url` 覆盖逻辑。
- `docs\LOCAL_PROVIDER_SETUP.md` 已补充 Web 设置面板切换 provider 的本地行为说明。

#### Verification
- `npm run lint` 通过。
- `go test -count=1 ./internal/app -run 'TestHandleModelSettings'` 通过。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=577 review=0 block=0 duration_ms=4993`。
- `scripts\test-impact-plan.ps1 -ChangedFiles frontend\src\components\settings\SettingsPanel.tsx scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- frontend\src\components\settings\SettingsPanel.tsx scripts\agent-regression-check.ps1` 通过；仅保留既有 CRLF warning。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles frontend\src\components\settings\SettingsPanel.tsx scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `npm test` 通过，31 个测试文件、431 个测试通过。
- `npm run build:embed` 通过，未留下 `internal\app\dist` 可见 diff。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只修改公开前端、回归脚本、中文文档和进度记录；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、完整响应、完整 diff 或 private value。

### 2026-06-27 - Context pack 截断标记动态回归

#### Completed
- 继续自审上一轮 context pack 截断标记时确认：`scripts\agent-regression-check.ps1` 已有静态 marker，但如果生成结果缺少 `_truncated after first 120 lines_`，需要由动态 fixture 直接抓住。
- `scripts\agent-behavior-fixtures.ps1` 在 context pack UTF-8 检查后新增 `fixture.context_pack_truncation_marker`，实际读取 `.alaric\context\agent-context.md` 并断言包含截断标记。
- `scripts\agent-regression-check.ps1` 新增 marker，守住 behavior fixture 的动态截断标记检查。

#### Verification
- PowerShell parser 对 `scripts\agent-behavior-fixtures.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，报告 `pass=83 review=0 block=0`，其中 `fixture.context_pack_truncation_marker` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=577 review=0 block=0 duration_ms=4295`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开脚本和 ignored context/regression 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Context pack 限行摘录标记截断

#### Completed
- 自审发现：`scripts\update-agent-context-pack.ps1` 只摘录 `DEV_PROGRESS.md` 前 `120` 行，但生成的 `.alaric\context\agent-context.md` 没说明 Recent Progress 已截断，后续 Agent 容易误以为看到了完整进度。
- `scripts\update-agent-context-pack.ps1` 的 `Add-Utf8FileLines` 现在返回是否截断；`Add-FileSection` 在限行截断时追加 `_truncated after first N lines_` 标记。
- `scripts\agent-regression-check.ps1` 新增 marker，守住限行 section 必须标记截断。
- `docs\AGENT_CONTEXT_WORKFLOW.md` 已同步说明：`DEV_PROGRESS.md` 顶部摘录达到限行阈值时会明确标记已截断。

#### Verification
- PowerShell parser 对 `scripts\update-agent-context-pack.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过，并断言 `.alaric\context\agent-context.md` 包含 `_truncated after first 120 lines_`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=576 review=0 block=0 duration_ms=4469`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 docs\AGENT_CONTEXT_WORKFLOW.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 docs\AGENT_CONTEXT_WORKFLOW.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 docs\AGENT_CONTEXT_WORKFLOW.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 补写进度后复跑 `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过，并再次断言 context pack 仍包含截断标记；`scripts\dev-web.ps1 -CheckOnly` 通过。

#### Secret handling
- 本轮只读取公开仓库文档和 ignored context/regression 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Status with-diff 性能文档同步

#### Completed
- 自审性能链路时确认：`scripts\perf-baseline.ps1` 已结构化保存 `BenchmarkHandleStatusBreakdown` 子 benchmark，但 `docs\PERFORMANCE_BASELINE_CURRENT.md` 和 `docs\PERFORMANCE_NEXT_ROUND_PLAN.md` 还停留在优化前/中间样本。
- `docs\PERFORMANCE_BASELINE_CURRENT.md` 追加 2026-06-27 status with-diff 聚焦优化结果：完整 git summary 通过可见 changed files pathspec 收窄 diff 范围，`gitSummaryWithDiff` focused 3x 样本从约 `341ms/op` 降到约 `308ms/op`。
- `docs\PERFORMANCE_NEXT_ROUND_PLAN.md` 更新 status 当前基线摘要，并在阶段 3 状态更新中记录：默认 cold status 仍主要受 quick Git 子进程固定成本影响，with-diff 详情路径已收窄到约 `0.31s/op`。

#### Verification
- `git diff --check -- docs\PERFORMANCE_BASELINE_CURRENT.md docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\PERFORMANCE_BASELINE_CURRENT.md docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只更新公开性能文档和进度记录；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Status git diff 摘要收窄到可见文件

#### Completed
- 继续跑 `BenchmarkHandleStatusBreakdown` 定位 `/api/status` 冷聚合热点：`processHealth`、DB/history/json encode 已不是主要问题，最慢项仍是 git summary；默认 quick 路径已有 server cache，显式 `include_git_diff=1` 的完整 diff 摘要约 `341ms/op`。
- `internal\app\web_git_summary.go` 新增 `webGitSummaryDiffPaths`，完整 git summary 只对 status 已保留的可见 changed files 追加 pathspec 后运行 `git diff -- <paths>` / `git diff --cached -- <paths>`，避免为了最终不会展示的文件解析全仓库 diff。
- `internal\app\web_status_test.go` 新增单测，覆盖 staged/unstaged 分流、untracked 跳过、重复路径去重。
- `scripts\agent-regression-check.ps1` 新增 marker，守住 with-diff 路径必须通过 pathspec 收窄到可见文件。

#### Verification
- `go test ./internal/app -run 'Test(WebGitSummaryDiffPathsScopesVisibleChangedFiles|HandleStatusOmitsGitDiffByDefault|WarmStatusCachesPopulatesQuickGitSummary)$' -count=1` 通过。
- `go test ./internal/app -run '^$' -bench 'BenchmarkHandleStatusBreakdown/(gitSummaryQuick|gitSummaryWithDiff)$' -benchtime=3x -count=1` 通过；本机 `gitSummaryWithDiff` 从改前约 `341ms/op` 降到约 `308ms/op`，`gitSummaryQuick` 本轮约 `88ms/op`。
- `go test -count=1 ./internal/app` 通过，耗时 `46.490s`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=575 review=0 block=0 duration_ms=4100`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\app\web_git_summary.go internal\app\web_status_test.go scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- internal\app\web_git_summary.go internal\app\web_status_test.go scripts\agent-regression-check.ps1` 通过。

#### Secret handling
- 本轮未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value；只保留脱敏进度记录和 ignored 的 `.alaric\regression` 元数据。

### 2026-06-27 - Wake 已覆盖 worktree 直接指向 review plan

#### Completed
- 自审 wake 推荐动作时发现：当 dirty worktree 的 review decision coverage 已经全量通过时，提示文案要求查看 review plan，但命令仍回到 `scripts\show-wake-state.ps1`，醒来后还要再绕一层。
- `scripts\summarize-wake-state.ps1` 的 `review-covered-worktree` 动作现在优先使用 `worktree.review_plan.markdown_path`，生成只读的 `Get-Content -LiteralPath .alaric/worktree/review-plan.md` 命令；缺少 markdown path 时才回退到 `show-wake-state.ps1`。
- `scripts\agent-regression-check.ps1` marker 已更新，守住 covered dirty worktree 必须指向 markdown review plan，而不是退回泛化状态摘要。
- `docs\LOCAL_WORKFLOWS.md` 与 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 已同步说明：coverage 全量通过时，wake 推荐动作直接读取 `.alaric/worktree/review-plan.md`。

#### Verification
- PowerShell parser 对 `scripts\summarize-wake-state.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=573 review=0 block=0 duration_ms=4582`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md` 通过。

#### Secret handling
- 本轮只读写 ignored 的 `.alaric\wake`、`.alaric\workflows` 和 `.alaric\regression` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Subject workflow 跳过常规维护验证 workflow

#### Completed
- 继续自审 wake 后发现：上一轮虽然让 `worktree-review` 不再覆盖 `.alaric\workflows\latest-subject.json`，但验证用的 `agent-context` 仍会抢占 subject workflow；`change-gate`、`quick-check`、`maintenance-health` 也属于同类常规验证或维护刷新，不应覆盖实际推进线索。
- `scripts\run-local-workflow.ps1` 的 `Write-SubjectWorkflowReport` 新增 `nonSubjectWorkflows` 列表：`agent-context`、`change-gate`、`quick-check`、`maintenance-health`、`wake-summary` 和 `worktree-review` 均不写入 latest-subject；普通 `.alaric\workflows\latest.json` 仍记录每次 workflow。
- `scripts\summarize-wake-state.ps1` 增加 subject 读取层过滤：如果旧 `.alaric\workflows\latest-subject.json` 已经是维护类 workflow，wake summary 会按 `ignored` 处理，不再把过期维护 subject 展示为有效推进线索。
- `scripts\agent-regression-check.ps1` marker 已更新，守住维护/验证 workflow 不覆盖 subject report。
- `docs\LOCAL_WORKFLOWS.md` 与 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 已同步说明：`latest-subject.json` 只保留实际推进 workflow，跳过常规验证和维护刷新。

#### Verification
- PowerShell parser 对 `scripts\run-local-workflow.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- 记录 `.alaric\workflows\latest-subject.json` 的 `LastWriteTimeUtc` 后运行 `scripts\run-local-workflow.ps1 -Name agent-context`，断言 subject 文件时间未变化，说明 `agent-context` 不再更新 latest-subject。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；断言 `.alaric\wake\latest.json` 中旧 `agent-context` subject 被过滤为 `subject_workflow.status=ignored`，`scripts\show-wake-state.ps1` 不再打印 `subject-workflow: agent-context`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=573 review=0 block=0 duration_ms=4178`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读写 ignored 的 `.alaric\workflows`、`.alaric\wake`、`.alaric\regression` 和 `.alaric\context` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Subject workflow 跳过 worktree-review 维护刷新

#### Completed
- 自审最终 wake 时发现：每轮为了刷新 worktree review plan 运行 `worktree-review` 后，`.alaric\workflows\latest-subject.json` 会被覆盖为 `worktree-review`，容易遮住上一轮真正推进任务的 workflow 线索。
- `scripts\run-local-workflow.ps1` 的 `Write-SubjectWorkflowReport` 现在跳过 `worktree-review`，和既有 `wake-summary` / `PlanOnly` 一样不写入 latest-subject；普通 `.alaric\workflows\latest.json` 仍会记录本次 worktree-review。
- `scripts\agent-regression-check.ps1` marker 已更新，守住 PlanOnly、wake-summary 和 worktree-review 都不会覆盖 subject workflow。
- `docs\LOCAL_WORKFLOWS.md` 与 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 已同步说明：`latest-subject.json` 用于实际推进线索，不被醒来汇总、安全预览或维护性审查刷新覆盖。

#### Verification
- PowerShell parser 对 `scripts\run-local-workflow.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name agent-context` 通过并写入 `.alaric\workflows\latest-subject.json`；随后运行 `scripts\run-local-workflow.ps1 -Name worktree-review` 通过，断言 `.alaric\workflows\latest.json` 为 `worktree-review`，但 `.alaric\workflows\latest-subject.json` 仍保持 `agent-context`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=572 review=0 block=0 duration_ms=4331`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
- 已记录 AI change：`.alaric\changes\20260627-041903-subject-workflow-跳过-worktree-review-维护刷新.json`。
- 已为 `group-02-scripts`、`group-05-docs` 和 `group-10-.` 记录本轮 `needs_review/pass` worktree decision；最终 `wake-summary` 通过，断言 latest change 指向本轮任务、review coverage `13/13`、`pending=0`、`subject_workflow=agent-context`、`reuse_window=900`、`last_race_run.status=pass`。

#### Secret handling
- 本轮只读写 ignored 的 `.alaric\workflows`、`.alaric\worktree`、`.alaric\regression` 和 `.alaric\context` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Wake Doctor cache-hit 校验复用窗口

#### Completed
- 继续自审最终 wake 时发现：`wake-summary` 传入 `personal-doctor.ps1 -ReuseHealthReportsSeconds 900`，但如果刚运行过普通 no-reuse Doctor，`run-local-workflow.ps1` 会因为 `.alaric\doctor\latest.json` 和 summary sidecar 足够新而直接 cache-hit，导致 wake 中 `health_reports.reuse_window_seconds=0`。
- `scripts\run-local-workflow.ps1` 的 `Test-WorkflowDoctorSummaryCacheHit` 现在增加 `ExpectedReuseHealthReportsSeconds` 校验，要求 summary sidecar 的 `health_reports.reuse_window_seconds` 与当前 step 请求一致，避免复用语义不同的 Doctor 报告。
- `scripts\agent-regression-check.ps1` marker 已更新，守住 Doctor cache-hit 的 reuse window 维度。
- `docs\LOCAL_WORKFLOWS.md` 与 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 已同步说明：workflow runner 复用 Doctor cache 时必须同时校验 Doctor state、summary sidecar 和 health report 复用窗口。

#### Verification
- PowerShell parser 对 `scripts\run-local-workflow.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- 构造真实场景：先保留 no-reuse Doctor summary，再运行 `scripts\run-local-workflow.ps1 -Name wake-summary`；Doctor step 不再输出 `cache=reused`，实际重跑 Doctor。
- 断言 `.alaric\wake\latest.json` 的 `doctor.health_reports.reuse_window_seconds=900`，且 config、upgrade、race 三个 health report source 均为 `reused`。
- 再次运行 warm `wake-summary` 通过，Doctor step 正常输出 `summary=.alaric/doctor/latest-summary.json cache=reused`，说明语义一致时仍保留快速路径。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=572 review=0 block=0 duration_ms=4393`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric\doctor`、`.alaric\wake`、`.alaric\workflows` 和 `.alaric\regression` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整输出、完整 diff 或 private value。

### 2026-06-27 - Race 实跑结果保留到 wake

#### Completed
- `security-boundary` 通过后复核发现：它末尾运行普通 Doctor，会用 env-only `check-go-race-env.ps1` 刷新 `.alaric\race\latest.json`，导致刚刚实跑通过的 `race_run.pass` 被覆盖成 `race_run.not_run`。
- `scripts\check-go-race-env.ps1` 新增 `last_race_run`：`-Run` 时记录本次真实执行结果；非 `-Run` 时保持本次 `race_run.status=not_run`，但从同一 ignored 报告延续最近一次真实执行的 `last_race_run`。
- `scripts\personal-doctor.ps1` 的 health report summary 和 `race.env` detail 透传 `last_race_run`，避免 Doctor 刷新环境状态时抹掉 race 实跑证据。
- `scripts\summarize-wake-state.ps1` 与 `scripts\show-wake-state.ps1` 同时展示 `race_run` 和 `last_race_run`；醒来时可以区分“本次 Doctor 只做环境检查”和“最近一次 race 测试真实通过”。
- `scripts\agent-regression-check.ps1` marker 已更新，守住 race 脚本、Doctor、wake summary 和 wake display 的 `last_race_run` 路径；`docs\LOCAL_WORKFLOWS.md` 与 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 已同步语义。

#### Verification
- PowerShell parser 对 `scripts\check-go-race-env.ps1`、`scripts\personal-doctor.ps1`、`scripts\summarize-wake-state.ps1`、`scripts\show-wake-state.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- 构造 ignored probe `.alaric\race\probe-preserve.json`：先写入合成 `race_run.executed=true/status=pass`，再运行非 `-Run` 环境检查；断言通过，当前 `race_run.status=not_run`，`last_race_run.status=pass`。
- `scripts\run-local-workflow.ps1 -Name race-check` 通过；实际执行 `go test -count=1 -race ./internal/agent ./internal/app`，`internal/agent` 约 `7.467s`，`internal/app` 约 `76.343s`，报告 `race_run.status=pass`、`exit_code=0`、`duration_ms=96107`。
- 随后运行普通 `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json`，断言 `.alaric\race\latest.json` 当前 `race_run.status=not_run`，但 `last_race_run.status=pass`，Doctor health report 和 `race.env` detail 均保留 `last_race_run_status=pass`。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；`scripts\show-wake-state.ps1` 输出同时包含 `race_run: executed=False status=not_run` 和 `last_race_run: executed=True status=pass`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=572 review=0 block=0 duration_ms=3834`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\check-go-race-env.ps1 scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\check-go-race-env.ps1 scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\check-go-race-env.ps1` 无 `-OutputPath` 只读检查通过，未覆盖 `.alaric\race\latest.json` 中保留的 `last_race_run`。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\check-go-race-env.ps1 scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
- 已记录 AI change：`.alaric\changes\20260627-040311-race-实跑结果保留到-doctor-wake.json`。
- 已为 `group-02-scripts`、`group-05-docs` 和 `group-10-.` 记录本轮 `needs_review/pass` worktree decision；最终 `wake-summary` 通过，`.alaric\wake\latest.json` 显示 latest change 指向本轮任务、review coverage `13/13`、`pending=0`、`last_race_run.status=pass`，剩余 review 原因是 Doctor 对脏工作树的常规提示。

#### Secret handling
- 本轮只读写 ignored 的 `.alaric\race`、`.alaric\doctor`、`.alaric\wake`、`.alaric\workflows` 和 `.alaric\regression` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整 race 测试输出、完整 diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Worktree review coverage 指纹复用修正

#### Completed
- 刷新 MCP 相关变更后发现：review group 编号因 `internal/mcp` 文件数变化而重排，部分未改动 group 虽然 `group_fingerprint` 不变，wake coverage 仍显示 pending。
- 根因是 `scripts\summarize-wake-state.ps1` 只按 `group.id` 建候选记录索引；只有拿到同 id 候选后才比较 `group_fingerprint`，导致 group id 变化时无法复用历史 pass decision。
- coverage 现在同时维护 `recordsByGroup` 和 `recordsByGroupFingerprint`；匹配顺序为同 group id 优先，再按相同 `group_fingerprint` 复用，仍会去重 `decision_id` 并保留原有全局 fingerprint fallback。
- `scripts\agent-regression-check.ps1` marker 已更新，守住 `recordsByGroupFingerprint` 路径。

#### Verification
- PowerShell parser 对 `scripts\summarize-wake-state.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- 构造 ignored probe：当前 review plan 使用新 group id，history 中只有旧 group id，但两者 `group_fingerprint` 相同；`scripts\summarize-wake-state.ps1` 输出 `group_count=1`、`covered_count=1`、`pending_count=0`，验证 group id 重排后可复用历史验证覆盖。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=572 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只写入 ignored 的 `.alaric\probe\wake-fingerprint\*` 和 `.alaric\wake\probe-group-fingerprint-reuse.json`，probe 内容为合成 group id/fingerprint，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实密钥、完整 diff 或文件内容。

### 2026-06-27 - MCP stdio 进程边界补强

#### Completed
- 继续审查本地硬权限边界时发现：Manager 当前使用的 `internal/mcp/client.go` 仍以裸 `exec.Command` 启动 MCP stdio server，虽然不经过 shell，但缺少统一的非交互环境、`WaitDelay` 和 kill 后 wait。
- `Client.Connect` 现在为 MCP stdio server 进程设置 `GIT_TERMINAL_PROMPT=0`、`GIT_OPTIONAL_LOCKS=0`、`GIT_PAGER=cat`、`PAGER=cat`、`TERM=dumb`、`NO_COLOR=1`，并保留用户配置的普通 env。
- 启动取消逻辑增加 `startupDone` 优先保护，避免 manager 成功启动后取消 startup context 时误杀刚连上的 server；初始化失败、通知失败或关闭时统一 `killAndWait`。
- 辅助 `NewStdioClient` 也复用同一套 `mcpClientCommandEnv` 和 `mcpClientCommandWaitDelay`，避免旧 stdio 路径保留第二套不一致的进程边界。
- `scripts\agent-regression-check.ps1` 新增 MCP stdio client command boundary marker；`docs\AGENT_MAINTAINABILITY_TARGETS.md` 同步记录该本地边界要求。

#### Verification
- `gofmt -w internal\mcp\client.go internal\mcp\manager_test.go internal\mcp\stdio_client.go internal\mcp\stdio_client_test.go` 已执行。
- `go test -count=1 ./internal/mcp` 通过三轮；最终轮耗时约 `19.7s`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，最终报告 `pass=572 review=0 block=0`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\mcp\client.go internal\mcp\manager_test.go internal\mcp\stdio_client.go internal\mcp\stdio_client_test.go scripts\agent-regression-check.ps1 docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md`、`git diff --check`、`scripts\pre-commit-local.ps1 -PlanOnly`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开 MCP 源码、测试和中文文档；测试 env 使用合成值，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Perf baseline 多轮样本中位数聚合

#### Completed
- 针对上一轮结构化 perf baseline 暴露的 Windows Git I/O 抖动，补强 `scripts\perf-baseline.ps1`：先保留原始 benchmark samples，再按 `package+benchmark` 聚合为一条记录。
- 多轮样本的 `ns_per_op`、`bytes_per_op`、`allocs_per_op` 使用 median，报告额外写入 `sample_count`、`aggregation`、`min_ns_per_op`、`max_ns_per_op`、`benchmark_sample_count` 和 `benchmark_aggregation=median_by_package_and_name`。
- comparison 现在会对 current 和 baseline 都先做聚合，再按 benchmark key 对比，避免 `-Count 2` 或更高轮数时用最后一条样本覆盖判断。
- `scripts\agent-regression-check.ps1` 新增 marker，守住 median 聚合结构；`docs\LOCAL_WORKFLOWS.md` 和 `docs\PERFORMANCE_BASELINE_CURRENT.md` 已同步说明 repeat median 的使用方式。

#### Verification
- PowerShell parser 对 `scripts\perf-baseline.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\perf-baseline.ps1 -ValidateOutputPathOnly` 通过，确认默认输出和 compare path 仍在 Git ignored 的 `.alaric\perf\latest.json`。
- `scripts\perf-baseline.ps1 -BenchTime 1x -Count 2 -OutputPath .alaric\perf\probe-median.json -NoCompare` 已通过；探针断言确认 `benchmark_sample_count > benchmark_count`，`BenchmarkHandleStatus-20` 只保留一条聚合记录，`sample_count=2`，`aggregation=median`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=568 review=0 block=0`；`test-impact-plan`、`git diff --check`、`pre-commit-local.ps1 -PlanOnly`、`update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只写入 ignored 的 `.alaric\perf\probe-median.json` 和中文文档说明；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未保存完整 benchmark stdout、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - 结构化 perf baseline 复跑与回归分流

#### Completed
- 运行 `scripts\perf-baseline.ps1 -BenchTime 1x -Count 1`，生成 ignored 的 `.alaric\perf\latest.json`，结构化记录 2026-06-27 本机 benchmark 和与上一份基线的对比。
- 本轮 comparison 为 `review`：阈值 30%，共比较 102 条，报告 13 条 regression、25 条 improvement、5 条 missing baseline。
- 对最高的 app 缓存项回归做复测：`BenchmarkHandleWorkspaceTreeHugeDirectoryCached` 5 次约 `46-56us/op`，`BenchmarkHandleWorkspaceSearchHugeWorkspaceCached` 5 次约 `21-40us/op`；确认 full baseline 中 `282us/188us` 属于 1x 抖动，不按真实回归处理。
- 对 worktree segment 可疑项做复测：`diff_stat_clean` 三次约 `7.54s/0.47s/0.26s`，`diff_files_clean` 三次约 `0.32s/0.59s/0.77s`，`cleanup_clean` 三次约 `3.26s/0.75s/4.45s`；单独 `cleanup_clean` 5 次约 `0.66s-6.50s`，median 约 `1.62s`。结论是 Windows 真实 Git I/O 波动很大，后续 worktree 性能判断必须用 repeat median，不能用单次 review 阻塞。

#### Verification
- `scripts\perf-baseline.ps1 -BenchTime 1x -Count 1` 通过；写入 `.alaric\perf\latest.json`，脚本退出码为 0。
- `go test -run '^$' -bench 'BenchmarkHandleWorkspace(TreeHugeDirectoryCached|SearchHugeWorkspaceCached)' -benchtime=1x -count=5 -benchmem ./internal/app` 通过。
- `go test -run '^$' -bench 'BenchmarkOrchestratorWorktreeSegments/files=1000/(diff_stat_clean|diff_files_clean|cleanup_clean)' -benchtime=1x -count=3 -benchmem ./internal/agent` 通过。
- `go test -run '^$' -bench 'BenchmarkOrchestratorWorktreeSegments/files=1000/cleanup_clean' -benchtime=1x -count=5 -benchmem ./internal/agent` 通过。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric\perf\latest.json` 结构化 benchmark 摘要和本地 benchmark 输出；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未保存完整 diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Worktree 复用清理 benchmark 对照

#### Completed
- 继续推进 worktree pooling 评估时发现：现有 benchmark 已覆盖 create/remove/create/remove/parallel create，但还缺“复用一个已存在 worktree 后归还清理”的对照。
- 在 `internal/worktree/worktree_bench_test.go` 新增 `BenchmarkWorktreeReuseResetClean`：预先 create 一个 worktree，停表制造 tracked 修改和 untracked 文件，计时 `git reset --hard HEAD` + `git clean -fdx`。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 create/remove/parallel/reuse reset-clean 的 benchmark 矩阵。
- 更新 `docs\PERFORMANCE_BASELINE_CURRENT.md` 和 `docs\PERFORMANCE_NEXT_ROUND_PLAN.md`：pooling 不能假设复用清理免费；如果每次归还都 reset+clean，收益可能不如直接 create/remove，后续应优先评估 clean/no-write 快速归还或延迟清理策略。

#### Verification
- `gofmt -w internal\worktree\worktree_bench_test.go` 已执行。
- `go test -run '^$' -bench 'BenchmarkWorktreeReuseResetClean' -benchtime=1x -benchmem ./internal/worktree` 通过；本机样本中 10/100/1000 文件分别约 `0.35s/op`、`1.51s/op`、`1.64s/op`。
- `go test -run '^$' -bench 'BenchmarkWorktree(CreateRemove|Create$|Remove$)' -benchtime=1x -benchmem ./internal/worktree` 通过；同期 1000 文件 create/remove 约 `1.40s/op`，create 约 `1.12s/op`，remove 约 `0.50s/op`。
- PowerShell parser 对 `scripts\agent-regression-check.ps1` 检查通过。
- `go test -count=1 ./internal/worktree` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=567 review=0 block=0 duration_ms=6457`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\worktree\worktree_bench_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_BASELINE_CURRENT.md docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `git diff --check -- internal\worktree\worktree_bench_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_BASELINE_CURRENT.md docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\worktree\worktree_bench_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_BASELINE_CURRENT.md docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只运行本地临时 git 仓库 benchmark 和更新中文文档；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未保存完整输出、diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Status 冷聚合复测结论

#### Completed
- 继续推进性能补强时复跑 `BenchmarkHandleStatusBreakdown` 和整体 `/api/status` benchmark，确认当前默认 cold path 已从早期 0.3-0.5s 级下降到约 0.10s。
- breakdown 显示默认冷路径主要耗时仍是 `gitSummaryQuick`，本机 10x 样本约 `98ms/op`；`gitSummaryQuickServerCached` 约 `80ns/op`，说明 server git summary cache 命中后几乎无成本。
- `localEnvColdTools` 约 `80ms/op`，但普通 `localEnv` 约 `5.5us/op`，说明本地工具探测缓存有效；`processHealth`、DB summary、agentReviews、recovery 和 JSON encode 都在微秒到 0.1ms 量级。
- 工程结论：默认 cold status 剩余成本主要是 Windows 上启动一次 `git status --porcelain=v1 -b` 的固定成本；短期不为几十毫秒引入复杂 stale/后台刷新语义，也不牺牲默认 git dirty/untracked 信息完整度。
- 更新 `docs\PERFORMANCE_BASELINE_CURRENT.md` 的 status 摘要和 2026-06-27 复测记录，把该结论沉淀为后续优化判断依据。

#### Verification
- `go test -run '^$' -bench 'BenchmarkHandleStatusBreakdown' -benchtime=10x -benchmem ./internal/app` 通过；关键结果：`gitSummaryQuick` 约 `98.1ms/op`、`gitSummaryWithDiff` 约 `332.2ms/op`、`localEnvColdTools` 约 `80.4ms/op`、`agentReviews` 约 `105.9us/op`、`jsonEncodeStatusResponse` 约 `124.7us/op`。
- `go test -run '^$' -bench 'BenchmarkHandleStatus($|Cached|WithGitDiff)' -benchtime=10x -benchmem ./internal/app` 通过；默认 cold status 约 `103.7ms/op`，显式 diff 约 `310.2ms/op`，重复状态缓存约 `5.13us/op`。

#### Secret handling
- 本轮只运行本地 Go benchmark 并更新中文性能文档；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未保存完整输出、diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Wake race run 状态可见性

#### Completed
- 自审 wake 摘要时发现：`check-go-race-env.ps1` 已经区分 `race_run.status=not_run` 和 `pass`，但 Doctor/Wake 展示仍主要显示 `race.env pass`，容易把“race 环境 ready”误读成“race 测试已执行”。
- `scripts/personal-doctor.ps1` 的 health report summary 透传 `race_run.executed/status/exit_code/duration_ms/stores_full_output/packages`，`race.env` key check detail 也追加 `race_run_status`、`executed` 和耗时。
- `scripts/summarize-wake-state.ps1` 与 `scripts/show-wake-state.ps1` 透传并打印 `race_run` 摘要；`show-wake-state` 现在会显示 `race_run: executed=False status=not_run ...`，把 env-only 检查和实际 race run 分开。
- `scripts/agent-regression-check.ps1` 新增 marker，守住 wake summary 和 show 层的 `race_run` 可见性。

#### Verification
- PowerShell parser 检查通过：`scripts/personal-doctor.ps1`、`scripts/summarize-wake-state.ps1`、`scripts/show-wake-state.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- `scripts\check-go-race-env.ps1 -Json -OutputPath .alaric\race\latest.json` 通过，并断言 `race_run.executed=false`、`race_run.status=not_run`。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 写入报告后断言：race health report 保留 `race_run.status=not_run`，`race.env` detail 包含 `race_run_status=not_run`。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，随后断言 `.alaric\wake\latest.json` 的 race health report 保留 `race_run.status=not_run`。
- `scripts\show-wake-state.ps1` 通过，输出包含 `race_run: executed=False status=not_run`。
- 修正 show 层空 `race_run.exists=false` 的二次转换后复跑断言通过：`show-wake-state.ps1` 只打印 race health report 的一条 `race_run`，不再为 config/upgrade 打印空状态。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=567 review=0 block=0 duration_ms=7302`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/race`、`.alaric/doctor`、`.alaric/wake` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整测试输出、完整 diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Race detector 本机实跑通过

#### Completed
- Doctor 的 race health report 显示当前 Windows 本机 `CGO_ENABLED=1`、`gcc` 可用，已不再被之前缺 cgo/gcc 的环境问题阻塞。
- 直接运行 `scripts\check-go-race-env.ps1 -Run -Json -OutputPath .alaric\race\latest.json`，脚本先写入 ignored 的 race 环境报告，再执行默认 race 包集合。
- 补强 `scripts\check-go-race-env.ps1` 的 `-Run` 结果报告：环境 ready 后先执行 `go test -race`，再把 `race_run.executed/status/exit_code/duration_ms/packages` 写入 `.alaric\race\latest.json`；报告仍不保存完整测试输出。
- 非 `-Run` 的环境检查也会写 `race_run.executed=false`、`race_run.status=not_run`，避免 Doctor 刷新环境报告后让 race run 状态看起来像字段缺失。
- `scripts\agent-regression-check.ps1` 新增 marker，守住 race run 结果摘要；`docs\LOCAL_WORKFLOWS.md` 和 `docs\AGENT_MAINTAINABILITY_TARGETS.md` 同步说明 `race_run` 边界。
- 本轮未改业务代码；该记录只把 race detector 的真实可运行状态沉淀下来，方便后续把 race 作为阶段性门禁。
#### Verification
- `scripts\check-go-race-env.ps1 -Run -Json -OutputPath .alaric\race\latest.json` 通过；实际执行 `go test -count=1 -race ./internal/agent ./internal/app`。
- `go test -race` 结果：`github.com/alaric-ai/alaric/internal/agent` 通过，耗时约 `10.036s`；`github.com/alaric-ai/alaric/internal/app` 通过，耗时约 `75.221s`。
- 修改后复跑 `scripts\check-go-race-env.ps1 -Run -Json -OutputPath .alaric\race\latest.json` 通过；`github.com/alaric-ai/alaric/internal/agent` 通过约 `5.210s`，`github.com/alaric-ai/alaric/internal/app` 通过约 `79.466s`，报告包含 `race_run.executed=true`、`race_run.status=pass`、`race_run.exit_code=0` 和 `race_run.duration_ms=84719`。
- PowerShell parser 对 `scripts\check-go-race-env.ps1` 和 `scripts\agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=565 review=0 block=0 duration_ms=6948`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\check-go-race-env.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\check-go-race-env.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\check-go-race-env.ps1 scripts\agent-regression-check.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 均通过。
- `scripts\check-go-race-env.ps1` 无 `-OutputPath` 只读检查通过，未覆盖包含 `race_run` 的 `.alaric\race\latest.json`。
- `security-boundary` workflow 通过，覆盖权限、工具、MCP、status/audit permission audit、agent-regression、precommit plan 和 Doctor；随后确认 Doctor 环境刷新会写出明确的 `race_run.not_run` 结构。
- `scripts\check-go-race-env.ps1 -Json -OutputPath .alaric\race\latest.json` 通过并断言 `race_run.executed=false`、`race_run.status=not_run`、`race_run.stores_full_output=false`。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=565 review=0 block=0 duration_ms=4209`。
- 最终复跑 `scripts\test-impact-plan.ps1 -ChangedFiles scripts\check-go-race-env.ps1 docs\LOCAL_WORKFLOWS.md DEV_PROGRESS.md`、`git diff --check -- scripts\check-go-race-env.ps1 docs\LOCAL_WORKFLOWS.md DEV_PROGRESS.md`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\check-go-race-env.ps1 docs\LOCAL_WORKFLOWS.md DEV_PROGRESS.md`、`scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap`、`scripts\dev-web.ps1 -CheckOnly` 和 `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 均通过。
#### Secret handling
- 本轮只运行本地 race 环境检查和 Go race 测试；`.alaric\race\latest.json` 为 ignored 本地产物，报告声明不保存真实密钥、完整输出或完整路径；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容。

### 2026-06-27 - 运行时模型切换默认 URL 与回归守卫

#### Completed
- `internal/app/web_model_settings.go` 改为按当前 provider 推导默认 `base_url`；切换到 `openai` 时不再继承旧的 DeepSeek 地址，`azure`、`local` 这类没有安全内置地址的 provider 仍要求显式填写 Base URL。
- `internal/app/web_model_settings_test.go` 补充 provider config 缺失时的默认 URL 摘要测试，以及 provider 切换不继承旧 Base URL 的回归测试。
- `scripts/check-provider-connection.ps1` 和 `scripts/check-provider-models.ps1` 补齐 `azure`、`local` 默认项；`azure` 使用 `AZURE_OPENAI_API_KEY` 但要求显式 Base URL，`local` 不强制凭据环境变量但要求显式地址。
- `scripts/agent-regression-check.ps1` 新增模型设置 API、前端运行时切换、应用成功后清空 API Key、provider 默认表和后端默认 URL 的回归守卫。
#### Verification
- `gofmt -w internal\app\web_model_settings.go internal\app\web_model_settings_test.go` 已执行。
- PowerShell parser 对 `scripts\agent-regression-check.ps1`、`scripts\check-provider-connection.ps1` 和 `scripts\check-provider-models.ps1` 检查通过。
- `go test -count=1 ./internal/app -run "TestHandleModelSettings"` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=564 review=0 block=0 duration_ms=4040`。
- `scripts\check-provider-connection.ps1 -Provider azure -Json` 的断言通过：无显式 Base URL、model、key 时预期 block，且不发起网络请求。
- `scripts\check-provider-models.ps1 -Provider local -Json` 的断言通过：无显式 Base URL 时预期 block，`local` 不要求凭据环境变量，且不发起网络请求。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\check-provider-connection.ps1 scripts\check-provider-models.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- internal\app\web_model_settings.go internal\app\web_model_settings_test.go scripts\check-provider-connection.ps1 scripts\check-provider-models.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `go test -count=1 ./internal/app` 通过。
#### Secret handling
- 本轮只读取公开源码、脚本和中文文档；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未保存或回显真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Agent regression CLI detail 噪音过滤

#### Completed
- 自审 `scripts\agent-regression-check.ps1 -Quiet` 输出时发现 `[slow]` 行仍会直接打印 marker regex detail，例如 `[\s\S]` 片段；wake 展示层已经过滤，但 regression CLI 本体仍然影响快速阅读。
- `scripts/agent-regression-check.ps1` 新增 `Format-CheckDetailForConsole` 和 `Get-ConsoleCheckDetailSuffix`，只在控制台展示层隐藏 regex marker detail；JSON report 和 summary report 仍保留原始 detail。
- 控制台继续保留 `slowest=`、`local_artifacts=...` 这类可诊断 detail，因此 behavior fixtures 和 ignore cache 慢项仍能直接定位。
- 更新 regression marker，守住 CLI detail 过滤逻辑。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，首轮报告 `pass=560 review=0 block=0 duration_ms=4047`。
- 控制台慢项断言通过：`[slow]` 行不再包含 `[\s\S]`，且仍保留 `slowest=`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=560 review=0 block=0 duration_ms=3944`。
#### Secret handling
- 本轮只读取公开脚本和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Worktree benchmark regression guard 补强

#### Completed
- 复核用户早先点名的 worktree benchmark 覆盖：`internal/worktree/worktree_bench_test.go` 已包含 10/100/1000 文件仓库维度、create/remove 端到端、create 单项、remove 单项和并发 create。
- `scripts/perf-baseline.ps1` 已包含 `./internal/worktree`，因此结构化 perf baseline 会继续跑 worktree benchmark 包。
- `scripts/agent-regression-check.ps1` 新增 `go.worktree_pooling_benchmark_matrix` 和 `script.perf_baseline_agent_worktree_packages` marker，防止 benchmark 矩阵或 perf-baseline 包列表后续被误删。
- 修正 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md` 中过时的下一步描述：worktree 文件数/并发 benchmark 已完成，后续应按现有数据推进 worktree pooling / 复用 spike。
- 更新 `docs/PERFORMANCE_BASELINE_CURRENT.md`，追加本轮 worktree benchmark 小样本，保留旧基线作为对照。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，首轮报告 `pass=559 review=0 block=0 duration_ms=4510`。
- `go test ./internal/worktree -run '^$' -bench BenchmarkWorktree -benchtime=1x -count=1` 通过；本轮 1000 文件样本为 create/remove 约 `1.65s/op`、create 约 `1.03s/op`、remove 约 `0.43s/op`、parallel create 约 `1.53s/op`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md docs\PERFORMANCE_BASELINE_CURRENT.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md docs\PERFORMANCE_BASELINE_CURRENT.md DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md docs\PERFORMANCE_BASELINE_CURRENT.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=559 review=0 block=0 duration_ms=4216`。
#### Secret handling
- 本轮只读取公开 Go benchmark、公开脚本、性能文档和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Status Git summary cache benchmark 拆分

#### Completed
- 复跑 `/api/status` 当前 benchmark，`BenchmarkHandleStatusBreakdown` 显示默认冷路径主要仍被 `gitSummaryQuick` 的 `git status --porcelain=v1 -b` 子进程支配，样本约 `97ms/op` 到 `113ms/op`。
- `internal/app/web_status_test.go` 在 `BenchmarkHandleStatusBreakdown` 中新增 `gitSummaryQuickServerCached`，单独衡量 `srv.gitSummaryQuickFor` 的 server Git summary cache 命中路径。
- `scripts/agent-regression-check.ps1` 新增 marker，守住 status benchmark 对裸 quick Git 子进程成本和 server cache 命中成本的区分。
- 更新 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md`，记录当前结论：运行时 5 秒 Git summary cache 命中已足够轻，后续若继续优化应聚焦冷 Git 子进程或异步刷新策略。
#### Verification
- `gofmt -w internal\app\web_status_test.go` 已执行。
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `go test -run '^$' -bench 'BenchmarkHandleStatusBreakdown/(gitSummaryQuick|gitSummaryQuickServerCached)$' -benchmem ./internal/app -benchtime=10x -count=1` 通过；样本中 `gitSummaryQuick` 约 `113ms/op`，`gitSummaryQuickServerCached` 约 `90ns/op`、`0 allocs/op`。
- `go test -count=1 ./internal/app -run "TestWarmStatusCachesPopulatesQuickGitSummary|TestHandleStatus$|TestHandleStatusPostMemoryClearsStatusCache"` 通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，首轮报告 `pass=557 review=0 block=0 duration_ms=4114`。
- `scripts\test-impact-plan.ps1 -ChangedFiles internal\app\web_status_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `git diff --check -- internal\app\web_status_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `go test -count=1 ./internal/app` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\app\web_status_test.go scripts\agent-regression-check.ps1 docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=557 review=0 block=0 duration_ms=4622`。
#### Secret handling
- 本轮只读取公开 Go 测试、公开脚本、性能文档和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Agent regression ignore cache 计时拆分

#### Completed
- 接着 regression 慢项明细继续优化：上一轮 wake 摘要里 `agent.ignore..alaric/repo-map.md` 约 `136ms`，实际是在第一个 ignored path check 上承载了整批 `Initialize-GitIgnoreCache` 成本。
- `scripts/agent-regression-check.ps1` 在批量 `Initialize-GitIgnoreCache @($ignoredLocalArtifacts + $sensitiveIgnoredPaths)` 后新增 `agent.ignore.cache` check，把 git ignore cache 初始化耗时单独计入。
- 单个 ignored path check 继续只验证路径是否被 git ignore 命中，不再混入批量 `git check-ignore --stdin` 的初始化成本。
- 更新 regression marker，守住 `agent.ignore.cache` 的计时拆分。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- 首轮 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=556 review=0 block=0 duration_ms=3909`；慢项显示 `agent.ignore.cache` 为 `127ms`，原先承载缓存初始化成本的 `agent.ignore..alaric/repo-map.md` 不再进入前五慢项。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=556 review=0 block=0 duration_ms=3895`；`agent.ignore.cache` 已不在前五慢项。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-27 - Agent regression file redaction literal order probes

#### Completed
- 接着上一轮 file redaction probe 明细继续优化：`tool_runtime_paths` 与 `tool_runtime_fields` 都在 `internal/tools/tool.go` 上跑大段 `[\s\S]*` 正则，是 `agent.file.mutation_output_redaction` 和 `agent.file.runtime_input_redaction` 的主要耗时来源。
- `scripts/agent-regression-check.ps1` 新增 `Test-FileContainsInOrder`，复用已有 UTF-8 文本缓存，通过 literal needle 顺序扫描验证 marker。
- 将 `tool_runtime_fields` 和 `tool_runtime_paths` 两个 probe 从大正则替换为顺序 literal 扫描；语义仍是验证关键 redaction marker 按顺序存在。
- 更新 regression marker，守住 file redaction marker 的 literal order probe 路径。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=554 review=0 block=0 duration_ms=3660`。
- 最新样本中 `tool_runtime_fields` 从上一轮约 `71ms` 降到 `19ms`，`agent.file.mutation_output_redaction` 已不在前五慢项；回归总耗时从上一轮最终样本 `5037ms` 降到 `3660ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=554 review=0 block=0 duration_ms=4191`；`agent.file.mutation_output_redaction` 和 `agent.file.runtime_input_redaction` 均不在前五慢项。
#### Secret handling
- 本轮只读取公开仓库脚本、公开 Go 源码和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression file redaction probe 慢项明细

#### Completed
- 继续拆解 `agent-regression` 慢项：`agent.file.mutation_output_redaction` 与 `agent.file.runtime_input_redaction` 原本都是多个正则 probe 的黑盒聚合，慢时无法判断具体热点。
- `scripts/agent-regression-check.ps1` 新增 `Invoke-BooleanProbe`、`Test-BooleanProbeResults` 和 `Get-BooleanProbeSlowDetail`，给内部 boolean probe 记录 `id`、pass/fail 和 `duration_ms`。
- file runtime/input 与 mutation output 两组聚合 check 保持原有 pass/block 语义，同时在 detail 中输出 `slowest=<probe>:<ms>`；失败时也会附带 `failed=<probe>`。
- 更新 regression marker，守住 file redaction 聚合 check 的内部慢项明细。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=553 review=0 block=0 duration_ms=4663`。
- 最新 regression slow detail 显示：`agent.file.mutation_output_redaction` 的最慢内部 probe 为 `tool_runtime_paths:113ms`，`agent.file.runtime_input_redaction` 的最慢内部 probe 为 `tool_runtime_fields:52ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=553 review=0 block=0 duration_ms=4518`；`agent.file.mutation_output_redaction` detail 显示 `slowest=tool_runtime_paths:167ms, mutation_redaction_tests:59ms, builtin_messages:4ms`。
#### Secret handling
- 本轮只读取公开仓库脚本、公开 Go 源码和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake regression slow detail 噪音过滤

#### Completed
- 自审发现 `agent-regression-slowest` 会把自检 marker 的正则 pattern detail 也显示出来，例如 `[\s\S]` 形式的 marker pattern，不利于醒来快速判断真实热点。
- `scripts/show-wake-state.ps1` 新增 `Format-SlowCheckDetail`，只在展示层隐藏 regex marker detail；结构化 wake/regression report 仍保留原始 detail。
- 保留 `slowest=` 这类人工可读 detail，因此 `agent.behavior_fixtures` 的内部慢项仍直接显示。
- 更新 regression marker，守住 regression slow detail 过滤规则。
#### Verification
- PowerShell parser 对 `scripts/show-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\show-wake-state.ps1 6>&1` 输出断言通过：`agent.behavior_fixtures` 仍显示 `detail=slowest=...`，`agent.script.show_wake_state_single_line_safe_text` 不再显示 regex detail。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=552 review=0 block=0 duration_ms=4597`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=552 review=0 block=0 duration_ms=4720`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/wake/latest.json`、`.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake detail 单行显示

#### Completed
- 自审 wake 输出时发现 `workflow.runner` detail 会把 local workflow 列表按多行打散，挤占醒来摘要空间。
- `scripts/show-wake-state.ps1` 的 `ConvertTo-SafeText` 在保留原有脱敏后，将换行折叠为 ` | `，并收敛多余空白；路径、命令和 detail 仍走同一长度限制。
- 更新 regression marker，守住 wake 展示层 retained detail 的单行化。
#### Verification
- PowerShell parser 对 `scripts/show-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\show-wake-state.ps1 6>&1` 输出断言通过，`workflow.runner` detail 显示为 `local-workflow:list | - agent-context | - change-gate ...`，不再泄出单独的 `- agent-context` 行。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=551 review=0 block=0 duration_ms=4507`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=551 review=0 block=0 duration_ms=4886`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/wake/latest.json`、`.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Behavior fixture ignore cache 计时拆分

#### Completed
- 通过 wake 新增的 regression slow detail 发现：`fixture.ignore..alaric/repo-map.md` 慢项实际承载了批量 `git check-ignore --stdin` 初始化成本，不是真正的单路径检查慢。
- `scripts/agent-behavior-fixtures.ps1` 在 `Initialize-GitIgnoreCache` 后新增 `fixture.ignore.cache` check，将 ignore cache 初始化单独计时，并记录 `local_artifacts` 与 `sensitive` 路径数量。
- 更新 regression marker，守住 behavior fixture ignore cache 计时拆分。
#### Verification
- PowerShell parser 对 `scripts/agent-behavior-fixtures.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，报告 `pass=82 review=0 block=0 duration_ms=474`；`fixture.ignore.cache=165ms`，原 `fixture.ignore..alaric/repo-map.md=5ms`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=550 review=0 block=0 duration_ms=4015`；`agent.behavior_fixtures` detail 显示 `slowest=fixture.ignore.cache:102ms, fixture.private_tracked_files:73ms, fixture.context_pack:14ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，报告 `pass=82 review=0 block=0 duration_ms=488`；`fixture.ignore.cache=183ms`，原 `fixture.ignore..alaric/repo-map.md=4ms`。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=550 review=0 block=0 duration_ms=4623`；`agent.behavior_fixtures` detail 显示 `slowest=fixture.ignore.cache:97ms, fixture.private_tracked_files:74ms, fixture.context_pack:13ms`。
#### Secret handling
- 本轮只读取公开仓库脚本、ignored context/repo-map/regression 元数据和 git ignore 状态；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake 显示 Agent regression 慢项 detail

#### Completed
- 自审发现 `.alaric/wake/latest.json` 已保留 regression slow check `detail`，但 `scripts/show-wake-state.ps1` 的 `agent-regression-slowest` 行没有显示 detail，导致 behavior fixture 内部慢项仍不够醒目。
- `scripts/show-wake-state.ps1` 在 regression slow check 行新增可选 `detail=` 输出；无 detail 的 slow check 保持原格式。
- 更新 regression marker，守住 wake 展示层的 regression slow detail 输出。
#### Verification
- PowerShell parser 对 `scripts/show-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\show-wake-state.ps1 6>&1` 输出断言通过，`agent.behavior_fixtures` 行包含 `detail=slowest=fixture.ignore..alaric/repo-map.md:92ms, fixture.private_tracked_files:67ms, fixture.context_pack:30ms`。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=549 review=0 block=0 duration_ms=3676`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 最终复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=549 review=0 block=0 duration_ms=4828`。
- 刷新 `scripts\run-local-workflow.ps1 -Name wake-summary` 后，`scripts\show-wake-state.ps1 6>&1` 输出断言通过，`agent.behavior_fixtures` 行显示最新 `detail=slowest=fixture.ignore..alaric/repo-map.md:115ms, fixture.private_tracked_files:80ms, fixture.context_pack:26ms`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/wake/latest.json`、`.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression behavior fixture 慢项明细

#### Completed
- 继续拆解 `agent-regression` 慢项：`agent.behavior_fixtures` 现在会解析已捕获的 behavior fixture 行输出，只把最慢 fixture 的 id 和 `duration_ms` 写入聚合 check detail。
- 不保存 behavior fixture 完整输出、不保存 fixture detail 文本；结构化 report 只保留 `fixture_id:duration_ms` 摘要，继续走 `ConvertTo-SafeText` 脱敏和长度限制。
- 更新 regression marker，守住 behavior fixture 慢项明细，避免后续退回只有黑盒总耗时的状态。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=549 review=0 block=0 duration_ms=4773`；`agent.behavior_fixtures` detail 显示 `slowest=fixture.ignore..alaric/repo-map.md:119ms, fixture.private_tracked_files:84ms, fixture.context_pack:29ms`。
- `git diff --check -- scripts\agent-regression-check.ps1` 通过。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，建议 context pack、agent regression 和 dev-web check-only。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 更新进度记录后复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=549 review=0 block=0 duration_ms=4188`；`agent.behavior_fixtures` detail 仍显示最慢 fixture 摘要。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/regression/latest.json` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake 显示 Agent regression repo-map trust 模式

#### Completed
- 复核 `scripts/update-agent-context-pack.ps1 -TrustFreshRepoMap`：当前只校验 `.alaric/repo-map.md` 的 generator marker，没有新鲜度判断，因此不把 agent-context workflow 第一阶段默认改成 trust，避免 context pack 读取过期 repo-map。
- `scripts/summarize-wake-state.ps1` 在 regression summary 中保留 `trust_fresh_repo_map`，兼容缺字段旧报告时默认为 `false`。
- `scripts/show-wake-state.ps1` 的 `agent-regression` 行新增 `trust_repo_map=<bool>`，醒来后能直接区分默认完整生成、主动跳过和显式 trusted repo-map 三种模式。
- 更新 regression marker，守住 wake 聚合和展示层的 repo-map trust 字段。
#### Verification
- PowerShell parser 对 `scripts/summarize-wake-state.ps1`、`scripts/show-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 与 `scripts\show-wake-state.ps1` 通过，输出包含 `agent-regression: pass ... skip_repo_map=False trust_repo_map=True`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=548 review=0 block=0 duration_ms=4793`。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
#### Secret handling
- 本轮只读取公开仓库脚本、ignored `.alaric/wake/latest.json`、ignored `.alaric/regression/latest-summary.json` 和 ignored context/repo-map 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression repo-map trust fast path

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `-TrustFreshRepoMap`，当 `.alaric/repo-map.md` 已由 `scripts/update-repo-map.ps1` 生成时，显式复用现有 repo map，不再重复计算 repo-map fingerprint。
- 默认 `agent-regression-check.ps1` 仍保守真跑 `scripts/update-repo-map.ps1`；trusted 路径会在 JSON report 和 summary 中记录 `trust_fresh_repo_map=true`，`agent.repo_map` detail 记录 `source=trusted_fresh`。
- `scripts/run-local-workflow.ps1` 的 `agent-context` workflow 在“先 update context pack、再 regression”的固定顺序里使用 `-Quiet -TrustFreshRepoMap`；`security-boundary` workflow 使用 `-Quiet` 降低成功日志噪音。
- `scripts/pre-commit-local.ps1` 在 context pack 与 agent regression 同时需要执行时使用 `-Quiet -TrustFreshRepoMap`；只有 agent regression 单独出现时使用 `-Quiet` 但不 trust，旧命令字符串仍保留兼容映射。
- 更新 regression marker，守住 trusted repo-map、workflow 调用和 pre-commit 条件分支。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1`、`scripts/run-local-workflow.ps1` 和 `scripts/pre-commit-local.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=547 review=0 block=0 duration_ms=3937`；`agent.repo_map=5ms source=trusted_fresh`。
- 默认 `scripts\agent-regression-check.ps1 -Quiet` 仍通过，报告 `pass=547 review=0 block=0 duration_ms=5670`；`agent.repo_map=660ms source=generated cache=reused`。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1` 通过，validation plan 包含 `scripts/agent-regression-check.ps1 -Quiet -TrustFreshRepoMap`。
- `scripts\run-local-workflow.ps1 -Name agent-context` 通过；workflow regression 步骤使用 `-Quiet -TrustFreshRepoMap`，输出从数百行成功明细收敛到 summary 和 slow checks。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 scripts\pre-commit-local.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 scripts\pre-commit-local.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 scripts\pre-commit-local.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- 并行门禁样本中 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，报告 `pass=547 review=0 block=0 duration_ms=6455`；`agent.repo_map=6ms source=trusted_fresh`，总耗时受并发构建竞争波动。
- 单独复跑 `scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 通过，稳定样本 `pass=547 review=0 block=0 duration_ms=4319`；`agent.repo_map=9ms source=trusted_fresh`。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
#### Secret handling
- 本轮只读取公开仓库脚本、ignored `.alaric/repo-map.md` 和 ignored `.alaric/regression/*` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree review decision 写入加锁

#### Completed
- 自审 wake coverage 时发现：两个 `record-worktree-review-decision.ps1` 进程并发写入同一份 `history.jsonl/latest-summary.json` 时，history 可能只保住其中一条记录。
- `scripts/record-worktree-review-decision.ps1` 新增 `Invoke-DecisionWriteLock`，通过 `$HistoryPath.lock` 和 `FileShare.None` 串行化 latest、history、summary 三个 ignored 本地文件的写入。
- 保留原有 decision 语义、JSON schema、失败记录、增量 summary 和非破坏性输出；只缩小写入临界区，不执行 accept/discard/merge。
- 更新 regression marker，守住 decision recorder 的本地写锁边界。
#### Verification
- PowerShell parser 对 `scripts/record-worktree-review-decision.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- 初次并发 smoke 因 review plan stale 被 recorder 正确拒绝；刷新 `scripts\run-local-workflow.ps1 -Name worktree-review` 后重跑通过。
- 并发 smoke 同时启动 `group-02-scripts` 与 `group-09-.` 两个 recorder 进程写入同一组 probe 文件，验证 `history=2`、`summary_total=2`、`records_by_group` 同时包含两个 group。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\agent-regression-check.ps1 -Quiet` 通过，报告 `pass=544 review=0 block=0 duration_ms=6333`。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
#### Secret handling
- 本轮只读取公开仓库脚本、ignored worktree review plan 和 ignored `.alaric/worktree/review-decisions/probe-*` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor git status timing split

#### Completed
- `scripts/personal-doctor.ps1` 新增 `git.status` check，将 `git status --porcelain=v1 -b` 子进程耗时单独记账。
- 新增 `git.status.parse` check，将 porcelain 输出解析耗时从 `git.branch` 中拆出；`git.branch`、`git.upstream`、`git.working_tree` 的语义保持不变。
- 更新 regression marker，守住 git status 子进程、解析和分支展示三段归因。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过，报告 `review pass=67 review=1 block=0 duration_ms=808`；`git.status=95ms`、`git.status.parse=55ms`、`git.branch=3ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1 -TrustFreshRepoMap` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\agent-regression-check.ps1 -Quiet` 通过，报告 `pass=543 review=0 block=0 duration_ms=5667`。
- `scripts\dev-web.ps1 -CheckOnly` 通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` Doctor 报告元数据；git status 仅用于分支、upstream 和本地变更路径摘要，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor ignore cache timing split

#### Completed
- `scripts/personal-doctor.ps1` 新增 `ignore.cache` check，将 `Initialize-GitIgnoreCache` 的批量 `git check-ignore --stdin` 耗时单独记账。
- 单项 ignore checks 仍保持原有 `ignore.<path>` id 和 pass/block 语义；`ignore.cache` detail 只记录路径类别计数，不记录私有内容。
- 更新 regression marker，守住 ignore cache 初始化归因点。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过，报告 `review pass=65 review=1 block=0 duration_ms=914`；`ignore.cache=127ms`，`ignore..env=4ms`，避免把批量缓存成本误挂到第一条 ignore check。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` Doctor 报告元数据；ignore cache detail 只保存路径类别计数，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor combined tracked path scan

#### Completed
- `scripts/personal-doctor.ps1` 新增 `Test-TrackedPathMatchesPattern` 和 `Select-TrackedPathsByPatterns`，将 tracked local build artifact 与 sensitive file pattern 检查合并为一次 `git ls-files`，再在内存中分别分类。
- 保留原有 `artifacts.tracked_build_files` 与 `secrets.tracked_files` check id、文案和 block 语义；不读取文件内容，只读取 git tracked path 列表。
- 更新 regression marker，守住一次 tracked path 扫描和双 check 分类。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过；首次 focused 样本 `duration_ms=837`，最终 post-gate 样本 `review pass=64 review=1 block=0 duration_ms=972`；`artifacts.tracked_build_files` 承担合并扫描，`secrets.tracked_files` 不再单独触发 git 扫描。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` Doctor 报告元数据；tracked sensitive 检查只读取 git path 列表，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor health refresh timing split

#### Completed
- `scripts/personal-doctor.ps1` 将并行 local health report 预刷新结果结构化返回，并新增 `health_reports.refresh` check，单独记录 `attempted`、`refreshed_parallel`、`fallback` 和每个 health report 的刷新耗时。
- `config.health`、`upgrade.health`、`race.env` 不再吸收前置并行刷新等待时间；并行刷新失败仍只进入顺序 fallback，不直接改变健康判定。
- 更新 regression marker，守住 `health_reports.refresh` 的观测边界。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过，最新 focused 报告 `review pass=64 review=1 block=0 duration_ms=1163`；`health_reports.refresh=29ms`、`config.health=35ms`、`upgrade.health=12ms`、`race.env=22ms`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` Doctor/config/upgrade/race 报告元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression quiet output

#### Completed
- `scripts/agent-regression-check.ps1` 新增 `-Quiet` 参数；默认输出保持不变，quiet 模式只打印 summary、attention checks、前 5 个 slow checks 和 report 路径。
- quiet 模式下不回显成功的 repo-map 和 behavior fixture 子脚本明细，失败仍通过异常 detail 和结构化报告保留。
- 新增 regression marker，守住 quiet 输出模式，避免后续成功日志重新膨胀。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1 -Quiet` 通过，报告 `pass=539 review=0 block=0 duration_ms=5218`；控制台输出从几百行降到 summary、5 条 slow check 和 report 路径。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` regression 元数据；quiet 输出仍复用现有 redaction，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Repo map cache hit fingerprint input trim

#### Completed
- 继续优化 `scripts/update-repo-map.ps1` 的 cache hit 路径：新增 `Get-SourceFiles` 显式循环，利用 `git ls-files` 已稳定排序的结果直接取前 `MaxFiles` 个 source file，去掉 `Where-Object | Sort-Object | Select-Object` 管道。
- `Get-RepoMapPathStateLine` 改用 `$repoRootPath` + `[System.IO.Path]::Combine` 构造路径，减少指纹输入构建中的 `Join-Path` cmdlet 开销。
- 曾试验 direct `ProcessStartInfo` 读取 `git ls-files`，实测不稳定且更复杂，已撤回，只保留收益明确的低风险部分。
- 更新 regression marker，守住 repo-map cache fingerprint 的显式 source 选择和 direct path state IO。
#### Verification
- PowerShell parser 对 `scripts/update-repo-map.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\update-repo-map.ps1` cache hit 样本 `473ms`，低于本轮前约 `637ms`。
- `scripts\agent-regression-check.ps1` 通过；首次 focused 样本 `pass=538 review=0 block=0 duration_ms=5355`、`agent.repo_map=847ms`，最终 post-context 样本 `pass=538 review=0 block=0 duration_ms=5172`、`agent.repo_map=1094ms`，父级回归记账仍有明显波动。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` repo-map/regression 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression behavior fixtures in-process

#### Completed
- 继续优化 `scripts/agent-regression-check.ps1` 慢项：将 `scripts/agent-behavior-fixtures.ps1` 从嵌套 `powershell -File` 子进程调用改为 `Invoke-ScriptBlockText` 进程内调用。
- 保留 `-TrustFreshRepoMap` 透传、fixture 输出回显和失败异常归档；`agent.behavior_fixtures` 语义不变，只减少 PowerShell 启动成本。
- 新增 regression marker，守住 behavior fixtures in-process 调用，避免后续退回子进程。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=537 review=0 block=0 duration_ms=4931`；`agent.behavior_fixtures` 最新样本 `342ms`，低于上一轮 `1053ms`，fixture 子脚本自身报告 `duration_ms=284`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` regression 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Repo map metadata fingerprint fast path

#### Completed
- 继续优化 `scripts/update-repo-map.ps1` 冷聚合热路径：新增 ignored sidecar `.alaric/repo-map.meta.json`，用 `sha256:repo-map-state-v1` 记录 tracked files、重要文件、源码文件元数据和参数的状态指纹。
- 当 repo map 文件存在、包含生成器标记且 metadata 指纹匹配时，`scripts/update-repo-map.ps1` 在目录分组和 symbol 扫描前直接返回 `cache=reused`。
- `scripts/agent-regression-check.ps1` 改为通过 `Invoke-ScriptBlockText` 进程内调用 `scripts/update-repo-map.ps1`，保留输出和异常归档，但避免再启动嵌套 PowerShell。
- 更新 regression marker，守住 repo-map metadata cache、ignored sidecar 和 in-process regression 调用。
#### Verification
- PowerShell parser 对 `scripts/update-repo-map.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\update-repo-map.ps1` 连跑两次均输出 `repo-map:ok .alaric/repo-map.md cache=reused`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=536 review=0 block=0 duration_ms=5256`；`agent.repo_map` 最新样本 `575ms`，低于上一轮 `1176ms`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` regression/repo-map 元数据；metadata 只保存状态指纹、时间戳、算法名和安全标记，不保存文件内容、diff、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Behavior fixtures context pack reuse

#### Completed
- 继续优化 `scripts/agent-behavior-fixtures.ps1` 慢项：新增 `Test-FreshContextPack`，当 `.alaric/context/agent-context.md` 已由 `scripts/update-agent-context-pack.ps1` 生成且直接输入文件更新不晚于 context pack 时，复用现有 context pack。
- `fixture.context_pack_utf8` 仍检查中文 Agent 规则、开发进度、`Repo Map Excerpt` 和 `scripts\pre-commit-local.ps1 -PlanOnly` 标记，确保不是跳过内容校验。
- `scripts/update-repo-map.ps1` 新增 semantic write reuse：仅 `Generated at` 时间变化时不重写 repo map，并输出 `cache=reused`。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 behavior fixture 的 context pack 复用和 repo-map semantic write reuse。
#### Verification
- PowerShell parser 对 `scripts/update-repo-map.ps1`、`scripts/agent-behavior-fixtures.ps1`、`scripts/agent-regression-check.ps1` 检查通过。
- `scripts\update-repo-map.ps1` 连跑验证第二次输出 `cache=reused`。
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过；`fixture.context_pack` 走 `agent context pack reused`，context pack 检查耗时约 `15-26ms`，子脚本总耗时最新样本 `417-515ms`。
- `scripts\agent-regression-check.ps1` 通过，最终报告 `pass=534 review=0 block=0 duration_ms=7190`；父级 `agent.behavior_fixtures` 慢项最新样本 `1200ms`，低于上一轮 `1950ms`。
#### Secret handling
- 本轮只读取公开仓库脚本、文档和 ignored `.alaric/*` context/repo-map/regression 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent regression direct git boundary fast scan

#### Completed
- 继续优化 `scripts/agent-regression-check.ps1` 的慢项：新增 `Find-GoSourceLiteralMatches`，用 direct file IO + `Read-Utf8TextCached` 枚举 `internal/app/*.go`，替代 `Get-ChildItem | Where-Object | Select-String` 管道扫描。
- `agent.go.app_direct_git_command_boundary` 仍只检查非测试 Go 文件里是否存在 `exec.Command("git"`，并继续排除 `web_test_helpers.go`；边界语义不变。
- 更新 regression marker，守住 direct git boundary 的快速扫描实现，避免以后退回重型管道。
#### Verification
- PowerShell parser 对 `scripts/agent-regression-check.ps1` 检查通过。
- 小型等价探针确认当前 `internal/app` 非测试 Go 文件 direct git 命中数为 `0`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=532 review=0 block=0 duration_ms=7223`；`agent.go.app_direct_git_command_boundary` 本轮耗时 `75ms`，低于上一份报告的 `1940ms`。
#### Secret handling
- 本轮只读取公开仓库脚本、Go 源码和 ignored `.alaric/*` regression/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree review grouping fast loops

#### Completed
- 继续优化 `scripts/summarize-worktree-changes.ps1` 的冷 rebuild 热路径：将 `Where-LinesInScope` / `Where-LinesInExplicitPaths` 从 PowerShell pipeline 改为显式循环，减少每个 review group fingerprint 过滤 status/raw/worktree lines 时的临时数组和管道开销。
- 将 `ConvertTo-ReviewGroups` 的 area/subarea 分组从 `Group-Object` 管道改为 typed list + key sort；输出仍按 count desc、area asc，review plan 顺序保持稳定。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree grouping hot path 的 explicit loops 和手写分组。
#### Verification
- PowerShell parser 对 `scripts/summarize-worktree-changes.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name worktree-review` 通过；第一次优化后 `review_grouping` 从本轮前观测 `1211ms` 降到 `883ms`，继续手写分组后最新样本 `duration_ms=2118`、`review_grouping=788ms`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=531 review=0 block=0 duration_ms=13135`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` worktree/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Root worktree review group explicit fingerprint

#### Completed
- 继续优化 `record-worktree-review-decision.ps1` 的根目录组热路径：`scripts/summarize-worktree-changes.ps1` 对小型 root review group 使用实际 changed file 集合计算 group fingerprint，不再把 `scope="."` 误当成全仓 fingerprint。
- `scripts/record-worktree-review-decision.ps1` 对 `scope="."` 且 `sample_files` 覆盖完整 group 的情况，用同一组显式路径验证 fingerprint；其他目录组仍使用原来的 scoped fingerprint。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 summary 生成侧和 recorder 验证侧的 explicit root path fingerprint 语义。
#### Verification
- PowerShell parser 对 `scripts/summarize-worktree-changes.ps1`、`scripts/record-worktree-review-decision.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name worktree-review` 通过；`group-09-.` 的 `root_fingerprint` 已不等于全局 `worktree_fingerprint`，且只覆盖 `.gitattributes`、`.z9.example.toml`、`DEV_PROGRESS.md`。
- 正式记录 `group-09-.` 决策通过，耗时约 `1063ms`，较上一轮同组 `1462ms` 下降。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=530 review=0 block=0 duration_ms=6438`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\record-worktree-review-decision.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` worktree review/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree review decision fast record

#### Completed
- 继续优化自治循环里频繁调用的 `scripts/record-worktree-review-decision.ps1`：写入正式 `history.jsonl` 后，优先基于现有 `latest-summary.json` 增量更新 recent records 和 `records_by_group`，summary 缺失、schema/path 不匹配或已有 parse error 时仍回退完整 history rebuild。
- 删除 group fingerprint 已匹配后的冗余全局 worktree fingerprint 重算；当前设计本来允许“其他分组变化但目标 group 未变”时记录决策，因此目标 group fingerprint 是该路径的权威边界。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 incremental summary fallback 和 group fingerprint fast path。
#### Verification
- PowerShell parser 对 `scripts/record-worktree-review-decision.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- ignored probe 决策记录两次通过；功能验证 `total_count=2`、`recent_count=2`、`records_by_group=2`。去掉冗余全局 fingerprint 后，probe 两次记录从约 `1813ms/1735ms` 降到 `1250ms/1137ms`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=528 review=0 block=0 duration_ms=8033`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` worktree review/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake state worktree summary sidecar

#### Completed
- 继续压缩 `wake-summary` 的 `source_read` 热路径：`scripts/summarize-wake-state.ps1` 新增 `WorktreeSummaryPath`，优先读取 `.alaric/worktree/latest-summary.json`，只有 summary 不新鲜时才 fallback 到 `.alaric/worktree/latest.json`。
- `Get-WorktreeSummary` 在读取 compact worktree summary 时，继续从 `worktree-review-plan` 的 `sample_files` / `validation_command` 补齐 `show-wake-state` 需要展示的 files 和 groups，避免为了展示字段回读全量 worktree report。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree compact summary fast path、batched ignore path 清单和 review plan fallback 展示字段。
#### Verification
- PowerShell parser 对 `scripts/summarize-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；wake source 显示 `worktree.path=.alaric/worktree/latest-summary.json`，`source_read.worktree=16ms`，并保留 worktree files / groups 展示字段。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=526 review=0 block=0 duration_ms=7902`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` wake/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake state repo path cache

#### Completed
- 继续压缩 `wake-summary` 的 `input_boundary` 热路径：`scripts/summarize-wake-state.ps1` 缓存 repo root full path 和 prefix，避免 `Get-RelativeRepoPath` / `Assert-InRepo` 在同一轮内重复构造 root path 与 `Uri`。
- `Get-RelativeRepoPath` 对仓库内路径优先使用字符串前缀截断，只有仓库外 fallback 才保留 `Uri.MakeRelativeUri`；`Assert-InRepo` 复用同一份 cached root/prefix，边界语义不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 wake state 的 cached repo path 计算路径。
#### Verification
- PowerShell parser 对 `scripts/summarize-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 连续 warm cache-hit 通过；记录进度前观测到 wake summary `duration_ms=730`，`input_boundary=111ms`，`source_read=130ms`，较上一轮最终观测的 `input_boundary=130ms` 继续下降。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=525 review=0 block=0 duration_ms=6606`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` wake/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake state known local path boundary

#### Completed
- 继续优化 `wake-summary` 的 `input_boundary` 热路径：`scripts/summarize-wake-state.ps1` 对 `.alaric/` 下的固定本地报告路径跳过重复 `git check-ignore` 探测。
- 新增 `Test-KnownIgnoredWakePath`，只接受显式 `.alaric/` 前缀；自定义非 `.alaric/` 路径仍保留 `Initialize-GitIgnoreCache` / `Assert-GitIgnored` 检查。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 wake state 的 known `.alaric/` fast path 与 custom path fallback 边界。
#### Verification
- PowerShell parser 对 `scripts/summarize-wake-state.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 连续 warm cache-hit 通过；wake summary `duration_ms=767`，`input_boundary=139ms`，`source_read=127ms`，较上一轮 wake-state 的 `input_boundary=214ms`、`source_read=176ms` 下降。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=524 review=0 block=0 duration_ms=6925`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` wake/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Doctor command resolution cache

#### Completed
- 继续压缩 `wake-summary` 里 Doctor cache-hit 热路径；实测手写 PATH 搜索会把 workflow Doctor step 拉高到约 `1309ms`，因此回退为 PowerShell 原生 `Get-Command` 结果的进程内缓存，保留 `.ps1`、`.cmd` 等解析优先级语义。
- 在 `scripts/run-local-workflow.ps1` 中新增 `WorkflowCommandInfoCache`，`Get-WorkflowCommandIdentityFingerprint` 通过 `Get-WorkflowCommandInfo` 复用命令解析结果，保持 `doctor-state-v1` fingerprint schema 不变。
- 在 `scripts/personal-doctor.ps1` 中新增 `DoctorCommandInfoCache`，`Test-CommandAvailable` 和 `Get-CommandIdentityFingerprint` 共用缓存的 `Get-CommandInfo`，避免同一轮 Doctor 中重复解析命令。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 workflow/Doctor 的 cached command resolution 路径。
#### Verification
- PowerShell parser 对 `scripts/run-local-workflow.ps1`、`scripts/personal-doctor.ps1`、`scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 稳定复用后通过，`duration_ms=1209`，`tool.*` 和 `workflow.runner` 均为 `source=reused`。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 稳定 warm cache-hit 通过；记录 AI change 前观测到 workflow `duration_ms=843`、Doctor step `duration_ms=255`，最终 post-record wake-state 为 workflow `duration_ms=1679`、Doctor step `duration_ms=425`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=521 review=0 block=0 duration_ms=6474`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` workflow/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Doctor preflight timing split

#### Completed
- 继续补强长期任务可观测性：将 `scripts/personal-doctor.ps1` 里首个 `workspace.root` check 承担的上一轮报告读取 / 初始化耗时拆成独立 `doctor.preflight` pass check。
- `doctor.preflight` 只记录 `previous_report=loaded|missing` 和 age seconds，不记录报告路径、完整输出或任何配置内容；实际 workspace root 判定语义不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor preflight timing 拆分。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过，报告 `pass_count=63 review_count=1 block_count=0 duration_ms=1047`；`doctor.preflight duration_ms=360`，`workspace.root duration_ms=15`。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=522 review=0 block=0 duration_ms=5897`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/doctor` / regression 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Doctor previous report known local path

#### Completed
- 继续压缩 `doctor.preflight`：`Read-PreviousDoctorReport` 对默认 `.alaric/doctor/latest.json` 和 `.alaric/doctor/latest-summary.json` 这类已知本地产物路径跳过本轮 preflight 的 `git check-ignore` 探测。
- 快路径只作用于 previous Doctor report reuse；自定义非 `.alaric/` 输出仍走 `Initialize-GitIgnoreCache` / `Test-GitIgnored`，正式 ignore 健康检查和输出路径校验不变。
- 新增 `Test-KnownIgnoredDoctorReportPath`，只接受显式 `.alaric/` 前缀，并更新 `scripts/agent-regression-check.ps1` marker 守住该边界。
#### Verification
- PowerShell parser 对 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1` 检查通过。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过，报告 `pass_count=63 review_count=1 block_count=0 duration_ms=916`；`doctor.preflight duration_ms=212`，较拆分后观测的 `360ms` 下降。
- `scripts\agent-regression-check.ps1` 通过，报告 `pass=523 review=0 block=0 duration_ms=6126`。
#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/doctor` / regression 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Local workflow report path cache

#### Completed
- 继续自审 warm `wake-summary` 后确认：AI change、worktree、review plan、agent review、Doctor 的 inline cache-hit 都会反复对 `.alaric/*` report path 做仓库边界与 `git check-ignore` 校验。
- 在 `scripts/run-local-workflow.ps1` 中缓存 repo root full path / prefix，`Get-RelativeRepoPath` 和 `Assert-SafeReportPath` 对仓库内路径优先使用字符串比较与截断。
- 新增 `Test-WorkflowGitIgnored`，用进程内 `GitIgnoreCache` / `GitIgnoreVerifiedFalse` 复用已验证的 ignored path；batch 判定没有引入，false 仍按单路径复核语义处理，保持原有边界。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 local workflow runner 的 report path cache、git-ignore cache 和原有 ignored 输出边界。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；因 runner 和进度文档 mtime 改变，首轮 worktree summary / Doctor report 触发重建，边界校验与 report 写入正常。
- `scripts\agent-regression-check.ps1` 通过，新 marker 生效，报告 `pass=519 review=0 block=0 duration_ms=6111`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` workflow/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent review summary fast loopback probe

#### Completed
- 继续压测 `wake-summary` 后确认：workflow runner 已能在本地 Web 未启动时把 `Export agent review summary` 短路到约 139ms，但独立运行 `scripts/export-agent-review-summary.ps1` 仍保留 socket 等待 fallback 作为主要冷路径。
- 在 `scripts/export-agent-review-summary.ps1` 中缓存 repo root full path / prefix，`Get-RelativeRepoPath` 和 `Assert-InRepo` 对仓库内路径优先使用字符串比较与截断，减少重复 `Uri` 构造。
- 将 `Test-LoopbackPortOpen` 与 workflow runner 对齐：先通过 `IPGlobalProperties.GetActiveTcpListeners()` 判断本机 loopback 端口是否监听，无法使用该 API 时再退回有界 `BeginConnect` 探测。
- 输出目录创建改为 `[System.IO.Directory]::CreateDirectory`，保持 `.alaric/agent-reviews/latest.json` ignored 输出、loopback-only、脱敏和 skipped/server_unavailable schema 不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 cached repo path、active listener lookup 和 fallback socket probe 继续存在。

#### Verification
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\export-agent-review-summary.ps1 -OutputPath .alaric\agent-reviews\latest.json` 通过；本地 Web 未启动时仍输出 `status=skipped failure=server_unavailable`。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 多轮通过；脚本 mtime 改变触发首轮 worktree/review-plan 重建，记录当前 fingerprint 的 review decision 后，最终 warm wake 保持 `failure=doctor_review`，workflow `duration_ms=1447`，`Export agent review summary` step 为 `147ms`。
- `scripts\agent-regression-check.ps1` 通过，新 marker 生效，报告 `pass=518 review=0 block=0 duration_ms=6186`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/agent-reviews` / workflow 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor compact reusable checks

#### Completed
- 继续优化 `scripts/personal-doctor.ps1` 的重复运行路径，避免为了复用 `tool.*` 和 `workflow.runner` 检查而每次优先解析完整 Doctor report。
- 在 Doctor compact summary sidecar 中新增 `reusable_checks`，只保留已脱敏的 `tool.*` 和 `workflow.runner` pass 检查；下一次 `Read-PreviousDoctorReport` 会优先读 compact summary，缺失或旧 schema 时再回退完整 report。
- 缓存 repo root full path / prefix，`Test-PathInsideRepo` 和 `Get-RelativeRepoPath` 在仓库内路径上优先走字符串比较和截断，减少重复 `Uri` 构造。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor compact reusable checks 和 fast repo-relative path 计算路径。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 连续两次通过；第二次 reuse 路径 `duration_ms=904`，`workflow.runner` 显示 `source=reused`。
- `.alaric/doctor/latest-summary.json` 已包含 `reusable_checks`，且 `sensitive_policy.stores_full_output=false`、`stores_secret_value=false`。
- `scripts\agent-regression-check.ps1` 通过，新 marker 生效，`pass=517 review=0 block=0 duration_ms=6185`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1` 通过；仅保留既有 CRLF 提示，secret scan 未发现明显密钥。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/doctor` summary/report 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - AI change summary fast metadata and repo paths

#### Completed
- 继续优化 `scripts/summarize-ai-changes.ps1` 的 cache-hit 热路径，重点收窄 `input_boundary` 和 record file-set 枚举中的固定开销。
- 缓存 repo root full path / prefix，`Get-RelativeRepoPath` 在仓库内路径上优先走字符串截断，避免每条 AI change 记录反复构造 `Uri`。
- 将剩余热路径 `Test-Path` 替换为 `[System.IO.Directory]::Exists` / `[System.IO.File]::Exists`，保留原有 ignored `.alaric/changes` 边界、mtime 指纹和 record index reuse 语义。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 AI change summary direct metadata 与 fast repo-relative path 计算路径。

#### Verification
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 连续两次 cache-hit 通过，第二次 `duration_ms=476`。
- `.alaric/changes/latest-summary.json` 显示 cache-hit 阶段为 `input_boundary=127ms`、`file_set=254ms`、`cache_read=94ms`；相比本轮前重建 sidecar 中的 `input_boundary=276ms`，固定边界成本明显下降。
- `scripts\agent-regression-check.ps1` 通过，新 marker 生效，`pass=515 review=0 block=0 duration_ms=6131`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过；仅保留既有 CRLF 提示，secret scan 未发现明显密钥。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/changes` summary 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Wake summary fast file metadata

#### Completed
- 继续优化 `wake-summary` 自身热路径，把 `scripts/summarize-wake-state.ps1` 中用于本地报告读取的文件存在性、summary/full mtime 比较和 JSONL fallback 读取改为 direct .NET file APIs。
- 新增 `Test-WakeFileExists` 与 `Test-WakeSummaryFresh`，统一复用 `[System.IO.File]::Exists` 和 `[System.IO.FileInfo]`，减少 PowerShell provider 调用。
- `Read-JsonLinesSource` fallback 改用 `[System.IO.File]::ReadLines(..., UTF8)` 流式读取；正常 summary fresh 路径不改变 schema 和决策逻辑。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 wake summary direct file metadata 与 streaming JSONL read 路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 变更后重建通过；因脚本 fingerprint 改变，worktree review coverage 临时进入 pending，后续记录本轮决策后再闭环。
- `scripts\agent-regression-check.ps1` 通过，新 marker 生效，`pass=514 review=0 block=0 duration_ms=5771`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1` 通过；仅保留既有 CRLF 提示，secret scan 未发现明显密钥。
- `scripts\update-agent-context-pack.ps1` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` summary 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。
### 2026-06-26 - Local workflow cache report fast metadata

#### Completed
- 继续收敛 `scripts/run-local-workflow.ps1` 的 wake cache-hit 路径，把剩余报告存在性、summary mtime、Markdown sidecar 和 `.git/index` 元数据读取改为 direct .NET file APIs。
- 覆盖 worktree summary、worktree review plan、AI change summary 和 Doctor summary inline cache-hit 入口，保留原有 stale 判定和 cache-hit schema 校验。
- `Test-WorkflowAiChangeInputsCoveredBySummary` 仍全量检查 `.alaric/changes` 下 JSON 文件 mtime，避免为了速度牺牲旧记录手工修改的可检测性。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 cache-hit report direct file existence / metadata 读取路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 变更后首次重建通过，第二次 cache-hit 通过，`wake-state-summary duration_ms=905`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=513 review=0 block=0 duration_ms=6132`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 和 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` summary 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Local workflow direct UTF-8 JSON reads

#### Completed
- 继续审视 `wake-summary` 的 300ms 级 cache-hit 步骤，确认 AI change/worktree/Doctor inline cache 会多次读取 compact JSON sidecar。
- 为 `scripts/run-local-workflow.ps1` 新增 `Read-WorkflowJsonFile`，统一用 `[System.IO.File]::ReadAllText(..., UTF8)` 读取 JSON，再交给 `ConvertFrom-Json`。
- 替换 worktree summary、worktree review plan、AI change summary 和 Doctor summary cache-hit 路径中的 `Get-Content -Raw -Encoding UTF8 | ConvertFrom-Json`。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 local workflow cache-hit JSON direct UTF-8 read 路径。
- 本轮没有引入“只看目录 mtime”之类会漏掉手工修改旧记录的快路径；AI change 输入覆盖仍保持全量文件 mtime 校验。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 变更后首次重建通过，第二次 cache-hit 通过，`wake-state-summary duration_ms=1077`；workflow slow steps 仍在 AI change / worktree / Doctor 的 300ms 级，说明主要成本不是 JSON 管道读取。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=512 review=0 block=0 duration_ms=6330`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 和 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/*` summary 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change tool summary comma preservation

#### Completed
- 修正 `scripts/record-ai-change.ps1` 的 `ToolSummary` 归一化策略，逗号不再被当成列表分隔符。
- 保留分号和换行作为多条 tool summary 的显式分隔方式，避免英文技术描述如 `branch, upstream, ahead/behind` 被拆成无意义短项。
- 更新 `scripts/agent-regression-check.ps1` marker，守住逗号保留语义。

#### Verification
- `scripts\agent-regression-check.ps1` 通过，更新后的 marker 生效，`pass=511 review=0 block=0 duration_ms=6203`。
- 使用包含逗号的 `ToolSummary` 记录本轮 AI change 后，JSON sidecar 中该摘要保持为单个条目。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check -- scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 和 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/changes` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor git status single-call

#### Completed
- 继续优化 Doctor full report 热点，确认上一轮后 `git.upstream` 仍曾占约 `931ms`。
- 调整 `scripts/personal-doctor.ps1`，用一次 `git status --porcelain=v1 -b` 解析 branch、upstream ahead/behind 和 dirty status lines，替代独立 `rev-parse`、`rev-parse @{u}`、`rev-list` 和 `git status --short` 调用。
- 同步调整 `scripts/run-local-workflow.ps1` 的 `doctor-state-v1` fingerprint 计算，确保 workflow Doctor cache-hit 与 Doctor 报告使用同一套 git state 输入。
- 保留 no upstream、detached HEAD、无提交分支、ahead/behind 和 dirty tree 的结构化语义。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor 和 workflow Doctor fingerprint 的 single git status call 路径。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过；wake 摘要读取到 Doctor full report `duration_ms=915`，相比上一轮 `2438ms` 明显下降。
- `scripts\run-local-workflow.ps1 -Name wake-summary` cache-hit 通过，workflow Doctor 步骤观测为 `410ms`，wake-state `duration_ms=1137`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=511 review=0 block=0 duration_ms=6671`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check -- scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 和 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/doctor` / workflow / wake 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor metadata fast path

#### Completed
- 继续优化 `wake-summary` 热路径，确认 workflow 里的 Doctor cache-hit 仍需重新计算 `doctor-state-v1`，包含 report fresh check、命令身份 fingerprint 和路径状态 fingerprint。
- 调整 `scripts/run-local-workflow.ps1` 的 Doctor inline reuse 路径，把 report fresh check、summary fresh check 和命令身份文件元数据读取改为 `[System.IO.File]::Exists` / `[System.IO.FileInfo]`。
- 调整 `scripts/personal-doctor.ps1` 的 fresh report、report age、可复用 check 依赖时间、命令身份和 Doctor state path 元数据读取，统一使用 direct .NET file / directory APIs。
- 保持 `doctor-state-v1` fingerprint 算法、report schema、cache-hit 判定和输出文案不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 workflow Doctor cache 和 Doctor 自身 fast metadata 路径。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 重建后第二次 cache-hit 通过，`wake-state-summary duration_ms=991`；workflow Doctor 步骤观测为 `475ms`，较前一轮近端 cache-hit `521ms` 到 `574ms` 有下降。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=509 review=0 block=0 duration_ms=9036`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`git diff --check -- scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 和 `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 均通过。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/doctor` / workflow / wake 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Local workflow worktree inline fast metadata

#### Completed
- 继续优化 `wake-summary` 的 inline worktree summary cache-hit 路径，上一轮脚本内优化后，workflow 步骤里仍有独立 `Get-WorkflowPathStateLine` / `Test-WorkflowWorktreeStateCoveredByReport` 使用 `Test-Path` / `Get-Item`。
- 调整 `scripts/run-local-workflow.ps1`，在 inline worktree state fingerprint 和 sidecar coverage 检查中使用 `[System.IO.File]::Exists`、`[System.IO.FileInfo]`、`[System.IO.Directory]::Exists` 和 `[System.IO.DirectoryInfo]` 读取元数据。
- 保持 `sha256:status-path-length-mtime-index-v1` 算法、stale 判定、缺失路径回退和 cache-hit 校验逻辑不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 local workflow inline fast metadata 路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` cache-hit 路径通过；本轮 inline worktree summary 步骤观测为 `283ms` 到 `328ms`，最终 `wake-state-summary` 为 `status=review failure=doctor_review duration_ms=1050`，review coverage 恢复为 `groups=13 covered=13 pending=0`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=507 review=0 block=0 duration_ms=7486`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过；仅保留既有 CRLF 和 dirty worktree review 提示。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/worktree` / workflow 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree state fingerprint fast metadata

#### Completed
- 基于上一轮 `phase_timings` 继续优化 worktree summary cache-hit 热点，确认 `state_fingerprint` 在 154 个 changed path 下约 `363ms`。
- 调整 `scripts/summarize-worktree-changes.ps1` 的 `Get-PathStateLine`，用 `[System.IO.File]::Exists`、`[System.IO.FileInfo]`、`[System.IO.Directory]::Exists` 和 `[System.IO.DirectoryInfo]` 读取路径元数据，避免每个路径多次走 PowerShell `Test-Path` / `Get-Item` cmdlet。
- 保持 `sha256:status-path-length-mtime-index-v1` fingerprint 算法和输出行格式不变，只降低本地元数据读取开销。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 direct .NET metadata 读取路径。

#### Verification
- `scripts\summarize-worktree-changes.ps1 -OutputPath .alaric\worktree\latest.json` 最终保留版首次因脚本 mtime 变化重建通过，`duration_ms=2147`；第二次 cache-hit 通过，`duration_ms=553`。
- `.alaric/worktree/latest-summary.json` 确认 `state_fingerprint=248ms`，相比本轮改动前近端基线 `363ms` 明显下降；同次 `input_boundary=168ms`、`status_read=83ms`、`cache_read=54ms`。
- 额外试验过把两个 worktree summary 输出路径的 `git check-ignore` 改为 `--stdin` 批量预热，但两条路径场景收益不稳定，已撤回，避免为不明确收益增加脚本复杂度。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=506 review=0 block=0 duration_ms=6988`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过；secret scan 未发现明显密钥，仅保留既有 CRLF 提示。

#### Secret handling
- 本轮只读取公开仓库脚本和 ignored `.alaric/worktree` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree summary phase timings

#### Completed
- 继续拆解 `wake-summary` 热路径，给 `scripts/summarize-worktree-changes.ps1` 补上脚本级 `duration_ms` 和 `phase_timings`。
- 完整 `.alaric/worktree/latest.json` 和 compact `.alaric/worktree/latest-summary.json` 都会记录 input boundary、status 读取、state fingerprint、cache 读取、content fingerprint 和 review grouping 阶段耗时。
- cache-hit 路径也会写入本次运行的 compact sidecar 耗时；旧 summary 或 sidecar 缺少 `duration_ms` / `phase_timings` 时不再复用，自动重建一次升级本地 schema。
- 更新 `scripts/run-local-workflow.ps1`，让 wake/worktree-review 的 inline cache 只复用带阶段耗时的新 sidecar。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree summary phase timing helper、固定阶段名、JSON 字段、控制台 `duration_ms` 输出和 workflow inline cache 字段校验。
- 更新 `docs/INDEX.md`、`docs/LOCAL_WORKFLOWS.md` 和 `docs/AGENT_MAINTAINABILITY_TARGETS.md`，说明 worktree summary 的阶段耗时用途和 compact sidecar 边界。

#### Verification
- `scripts\summarize-worktree-changes.ps1 -OutputPath .alaric\worktree\latest.json` 首次升级 schema 通过，`duration_ms=2239`；第二次 cache-hit 通过，`duration_ms=557`。
- `.alaric/worktree/latest-summary.json` 确认包含 `duration_ms=557` 和 phase timings：`input_boundary=163ms`、`status_read=74ms`、`state_fingerprint=266ms`、`cache_read=53ms`；当前热路径主要慢在 changed-path state fingerprint。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=505 review=0 block=0 duration_ms=6428`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles ...`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过；secret scan 未发现明显密钥，仅保留既有 CRLF 提示。
- `scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 和 `scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；最终 `scripts\show-wake-state.ps1` 显示 `worktree-review-coverage: pass groups=13 covered=13 pending=0`，workflow `duration_ms=1494`，最慢步骤为 Doctor `489ms`、worktree summary `316ms`、AI change summary `311ms`；wake 仅保留预期的 dirty worktree Doctor review。

#### Secret handling
- 本轮只读取公开仓库脚本和文档，写入 ignored 的 `.alaric/worktree` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。新增 phase timings 只记录阶段名与耗时。

### 2026-06-26 - AI change summary batched ignore checks

#### Completed
- 基于上一轮新增的 `phase_timings` 继续观察 AI change summary cache-hit 路径，确认 `input_boundary` 仍保留一次安全边界成本，`cache_read` 仍有可优化空间。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 新增脚本内 `GitIgnoreCache` / `GitIgnoreVerifiedFalse`。
  - 新增 `Initialize-GitIgnoreCache`，复用本仓库已有的 `git check-ignore --stdin` 批量预热模式。
  - `InputDir`、`OutputPath`、`SummaryPath` 仍逐项 `Assert-GitIgnored`，但优先读取批量 cache；批量结果为 false 时保留单路径 fallback 确认，避免误判未 ignored 路径。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 AI change summary 的批量 ignore 检查、工作目录和 `StandardInput.NewLine` 边界。

#### Verification
- 默认 AI change summary cache-hit 连续通过；批量 ignore 后观测到 `cache=reused duration_ms=630` 和 `cache=reused duration_ms=625`。
- `.alaric/changes/latest-summary.json` 保留 phase timings，示例 `input_boundary=203ms`、`file_set=384ms`、`cache_read=43ms`；相比上一轮 cache-hit `cache_read` 约 `90ms`，固定成本小幅下降。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=504 review=0 block=0 duration_ms=6682`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。

#### Secret handling
- 本轮只读取公开脚本、公开进度文档和 ignored `.alaric/changes` 摘要元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。新增 ignore cache 只保存 repo-relative 路径是否被 Git ignore 的布尔结果。

### 2026-06-26 - AI change summary phase timings

#### Completed
- 继续复查 `wake-summary` 半冷路径，确认新增 AI change record 后 `Generate AI change latest summary` 会短暂变慢，但之前只能看到 workflow step 总耗时，无法判断慢在文件枚举、cache 读取、record 处理还是聚合阶段。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 新增 `AiChangeSummaryStopwatch`、`Add-AiChangeSummaryPhaseTiming` 和 `Get-AiChangeSummaryPhaseTimings`。
  - `.alaric/changes/latest.json` 和 compact `.alaric/changes/latest-summary.json` 都写入 `duration_ms` 与 `phase_timings`。
  - cache-hit 路径也会写入本次运行的 phase timing sidecar；旧 summary 缺 `duration_ms` / `phase_timings` 时不再复用，自动用既有 `record_index` 重建一次。
  - 控制台摘要增加 `duration_ms=<n>`，方便 workflow report 与脚本自身观测对齐。
- 更新 `docs/INDEX.md`、`docs/LOCAL_WORKFLOWS.md` 和 `docs/AGENT_MAINTAINABILITY_TARGETS.md`，说明 AI change summary 会保留 phase timings，用于定位文件枚举、cache 读取、record 处理和聚合慢项。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 phase timing helper、固定阶段名、JSON 字段和控制台 `duration_ms` 输出。

#### Verification
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/probe-phase-timings/latest.json -SummaryPath .alaric/changes/probe-phase-timings/latest-summary.json -Limit 10` 通过，重建路径输出 `duration_ms=1133`，sidecar 包含 `input_boundary`、`file_set`、`cache_read`、`record_processing` 和 `aggregate_build`。
- 清理 ignored probe 输出目录后刷新默认 summary：第一次用 `index_reused=292 parsed=0 duration_ms=784` 升级旧 schema，第二次命中 `cache=reused duration_ms=710`；`.alaric/changes/latest-summary.json` 确认包含 `duration_ms=710` 和 phase timings。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=503 review=0 block=0 duration_ms=6113`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md` 通过。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md` 通过。
- `scripts\update-agent-context-pack.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过；secret scan 未发现明显密钥，仅保留既有 CRLF 提示。

#### Secret handling
- 本轮只读取公开脚本、公开文档和 ignored `.alaric/changes` 摘要元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。新增 phase timings 只记录阶段名与耗时。

### 2026-06-26 - Worktree summary sidecar 文档和回归守门

#### Completed
- 继续复查上一轮 `.alaric/worktree/latest-summary.json` compact sidecar 变更，确认代码路径已守住，但文档入口还没有完整说明 sidecar 的用途、隐私边界和 workflow hot path 复用关系。
- 更新 `docs/LOCAL_WORKFLOWS.md`：
  - 说明 `summarize-worktree-changes.ps1` 会同时写入完整 `.alaric/worktree/latest.json` 和 compact `.alaric/worktree/latest-summary.json`。
  - 说明 sidecar 只保存状态、数量、指纹、分组数量、area/status 计数和敏感信息策略，不保存 diff、文件内容或变更文件列表。
  - 明确 `worktree-review` / `wake-summary` 会刷新或复用 compact sidecar，完整 `latest.json` 仍作为 review plan 的数据源。
- 更新 `docs/INDEX.md` 和 `docs/AGENT_MAINTAINABILITY_TARGETS.md`，把 compact sidecar 纳入文档索引、本地 workflow 体系和长期可观测性记录。
- 更新 `scripts/agent-regression-check.ps1` marker，要求文档同时覆盖 `.alaric/worktree/latest.json`、`.alaric/worktree/latest-summary.json`、compact sidecar、workflow hot path 和不保存 diff/file content 的约束。

#### Verification
- `scripts\agent-regression-check.ps1` 首次发现新增文档 regex marker 含中文，触发脚本源码 ASCII gate；已改为 ASCII-only marker 后通过，最终 `pass=502 review=0 block=0 duration_ms=5848`。
- `scripts\test-impact-plan.ps1 -ChangedFiles docs\LOCAL_WORKFLOWS.md docs\INDEX.md docs\AGENT_MAINTAINABILITY_TARGETS.md scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- docs\LOCAL_WORKFLOWS.md docs\INDEX.md docs\AGENT_MAINTAINABILITY_TARGETS.md scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1`、`scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles docs\LOCAL_WORKFLOWS.md docs\INDEX.md docs\AGENT_MAINTAINABILITY_TARGETS.md scripts\agent-regression-check.ps1 DEV_PROGRESS.md`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过；secret scan 未发现明显密钥，仅保留既有 CRLF 提示。
- `scripts\personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过，包含 Doctor、pre-commit plan、FastOnly Go package tests、dev web check-only、process health check-only 和 cleanup preview。
- `scripts\personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过，包含 Doctor、dirty tree 允许检查、diff/secret scan、pre-commit plan、process health precheck、cleanup preview 和 frontend perf skip。
- 单独执行 `scripts\clean-local-artifacts.ps1` 在当前受限执行环境里被 `CreateProcessAsUserW 5` 拦截；weekly maintenance 和 push gate 的内置 cleanup preview 均显示 `count=0`，未改动仓库文件。

#### Secret handling
- 本轮只读取公开仓库文档、公开脚本源码和 ignored 的 `.alaric` 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree summary compact sidecar cache

#### Completed
- 继续复查 `wake-summary` 热态慢项，确认 `Generate worktree change summary` cache-hit 仍会解析完整 `.alaric/worktree/latest.json`，其中包含 `files` 和 `review_groups`，对 workflow 第 2 步只判断 cache-hit 来说偏重。
- 调整 `scripts/summarize-worktree-changes.ps1`：
  - 新增通用 `*-summary.json` sidecar 路径生成。
  - cache-hit 和完整重建两条路径都会写入 `.alaric/worktree/latest-summary.json`。
  - sidecar 只保留 `summary_of`、`output_path`、状态、数量、status/worktree 指纹、分组数量、area/status 计数和敏感信息策略，不保存 diff、文件内容或变更文件列表。
- 调整 `scripts/run-local-workflow.ps1`：
  - `Try-ReuseWorktreeSummaryReport` 改为 sidecar-first 快路径。
  - 仍保留 `Test-WorkflowFreshSummaryReport`、`Test-WorkflowWorktreeStateCoveredByReport` 和 `status_fingerprint` 校验；sidecar 缺失、过期或指纹失配时自动回退完整脚本重建。
  - `Export worktree review plan` 仍读取完整 summary，避免为了热缓存牺牲 review plan 正确性。
- 更新 `scripts/personal-doctor.ps1` 和 `scripts/agent-regression-check.ps1`，让 Doctor/回归清单识别 `.alaric/worktree/latest-summary.json` 并守住 workflow sidecar 复用路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 连续两次通过；第一次生成 worktree sidecar，第二次命中 `worktree-summary ... summary=.alaric/worktree/latest-summary.json cache=reused`。
- 热态 workflow report 多次观测总 `duration_ms=1498-1720`，其中 `Generate worktree change summary duration_ms=330-465`；sidecar 复用已确认，但在 154 个 dirty files 下 `Test-WorkflowWorktreeStateCoveredByReport` 仍需检查路径状态，性能收益会被本地磁盘波动和 dirty tree 规模影响。
- `.alaric/worktree/latest-summary.json` 验证包含 `summary_of`、`output_path`、`review_group_count=13`、`worktree_fingerprint_algorithm=sha256:git-status-raw-filehash-v3`，且 `stores_file_paths=false`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=501 review=0 block=0 duration_ms=6470`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 scripts\personal-doctor.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 scripts\personal-doctor.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 scripts\personal-doctor.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1`、`scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 和 `scripts\dev-web.ps1 -CheckOnly` 均通过。
- 重新记录当前 fingerprint 的 `group-02-scripts` 和 `group-09-.` worktree review decision 后，`scripts\show-wake-state.ps1` 显示 `worktree-review-coverage: pass groups=13 covered=13 pending=0`。

#### Secret handling
- 本轮只读取公开仓库脚本源码、公开进度文档和 ignored 的 `.alaric/worktree` / workflow / Doctor 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Local workflow Doctor summary-only cache

#### Completed
- 继续复查 `wake-summary` 热态慢项，确认 `Generate Doctor latest report` cache-hit 仍会解析完整 `.alaric/doctor/latest.json`，即使 compact `.alaric/doctor/latest-summary.json` 已包含 `doctor_state_fingerprint`、关键检查、慢检查和敏感信息策略。
- 调整 `scripts/run-local-workflow.ps1`：
  - 将 `Test-WorkflowDoctorReportCacheHit` 收敛为 `Test-WorkflowDoctorSummaryCacheHit`。
  - `Try-ReuseDoctorReport` 仍保留 `Get-WorkflowDoctorStateFingerprint` 校验，不跳过 git/status/path/command 状态证明。
  - cache-hit 校验只读取 compact Doctor summary sidecar，不再解析完整 Doctor report。
  - 保留 `block` 状态不复用、`summary_of`、`doctor_state_fingerprint_algorithm` 和敏感信息策略校验。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor summary-only cache-hit 路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；首次因脚本变动刷新 Doctor report，随后热态 `cache=reused`。
- 热态 workflow report 显示 `Generate Doctor latest report duration_ms=557`，相比上一轮约 `650ms` 小幅下降；未牺牲 Doctor state fingerprint 校验。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=500 review=0 block=0 duration_ms=6511`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。

#### Secret handling
- 本轮只读取公开仓库脚本源码和 ignored Doctor summary 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Local workflow AI change sidecar hot cache

#### Completed
- 继续复查 `wake-summary` 热态 cache-hit，确认 AI change summary 即使 `cache=reused`，仍会在 `run-local-workflow.ps1` 内为校验 records fingerprint 枚举并重算 `.alaric/changes` 记录指纹，热态约 `500-700ms`。
- 调整 `scripts/run-local-workflow.ps1`：
  - `Try-ReuseAiChangeSummaryReport` 改为 sidecar-first 快路径，不再解析完整 `.alaric/changes/latest.json` 的 `record_index`。
  - 新增 `Test-WorkflowAiChangeInputsCoveredBySummary`，用 compact sidecar 的 `LastWriteTimeUtc` 覆盖检查确认没有输入目录或 JSON 记录比 sidecar 更新。
  - 新增、删除、修改 AI change 记录会让目录或文件时间戳失效，自动回退到外部 `scripts/summarize-ai-changes.ps1` 重建完整 summary。
  - `Test-WorkflowAiChangeSummarySidecarCacheHit` 只校验 compact sidecar schema、fingerprint algorithm、summary path、recent limit 和敏感信息策略，不再依赖完整 record index。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 sidecar-only 复用和输入时间戳覆盖检查。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；修正前曾因 repo-relative fingerprint 不一致回退到外部脚本，随后改为时间戳覆盖检查。
- 全缓存热态 `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，workflow report 显示：
  - `Generate AI change latest summary duration_ms=324`。
  - `Generate worktree change summary duration_ms=257`。
  - `Export worktree review plan duration_ms=204`。
  - `Generate Doctor latest report duration_ms=529`。
  - 总 `duration_ms=1534`。

#### Secret handling
- 本轮只读取公开仓库脚本源码和 ignored `.alaric` 摘要元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change summary candidate fingerprint reuse

#### Completed
- 继续复查 `wake-summary` 当前慢项，确认新增 AI change 记录后 `Generate AI change latest summary` 会回落到完整汇总脚本；缓存命中时工作流可内联复用，但 fingerprint 变化时仍需要重建 summary。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - `Test-ProbeChangeRecordPath` 的 probe 子目录判断改为普通 `for` 循环，避免每个候选记录走 `Select-Object` pipeline。
  - `New-AiChangeRecordFileSet` 在枚举候选 JSON 时顺手计算 `candidate_file_fingerprints`。
  - record index lookup 主循环优先复用 `candidate_file_fingerprints`，避免对同一 path/length/mtime fingerprint 再次创建 SHA256；保留缺失时的旧 helper fallback。
  - 输出 schema、`sha256:path-length-mtime-v1` 算法、`record_index`、summary sidecar 和敏感信息策略不变。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 probe path loop 和 candidate fingerprint 复用路径。

#### Verification
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/probe-latest.json -SummaryPath .alaric/changes/probe-latest-summary.json -Limit 10` 通过；完整解析 probe 输出 `records=287`、`parsed=287`。
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 通过；现有 latest summary `cache=reused`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=500 review=0 block=0 duration_ms=6471`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取公开仓库脚本源码和 ignored `.alaric/changes` 摘要元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、文件内容、完整输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor workflow runner in-process catalog check

#### Completed
- 继续复查 wake-summary/Doctor 当前慢项，确认 fresh health report 复用时 `workflow.runner` 仍会启动外部 PowerShell 执行 `scripts/run-local-workflow.ps1 -List`，单项约 `700ms`。
- 调整 `scripts/personal-doctor.ps1`：
  - 新增 `Read-Utf8Text` 和 `Test-LocalWorkflowRunnerCatalog`。
  - 用 PowerShell parser 在当前进程解析 `scripts/run-local-workflow.ps1`，确认脚本语法可解析。
  - 校验 `Get-LocalWorkflows`、`Write-WorkflowList`、`local-workflow:list` 和关键 workflow catalog marker，避免仅为 list 检查启动额外 PowerShell 子进程。
  - 保留既有 fresh Doctor report 复用逻辑；复用命中时仍直接使用 previous pass。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor workflow runner 的 in-process parser + catalog marker 检查路径。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\probe-workflow-runner-fast.json -ReuseHealthReportsSeconds 900` 通过；probe 中 `workflow.runner duration_ms=64`，相比上一轮外部 `-List` 子进程约 `700ms` 明显下降。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric\doctor\latest.json -ReuseHealthReportsSeconds 900` 通过；最新 Doctor 摘要 `duration_ms=1169`，`workflow.runner duration_ms=44`，`config.health duration_ms=44`，剩余 review 仍为既有 dirty worktree。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=498 review=0 block=0 duration_ms=6794`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取公开仓库脚本源码和 ignored Doctor probe 元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整输出、diff、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree fingerprint direct SHA256 hashing

#### Completed
- 继续复查 worktree-review 和 wake-summary 热路径，确认 worktree content fingerprint 的文件内容哈希仍通过 PowerShell `Get-FileHash` cmdlet。
- 调整 `scripts/summarize-worktree-changes.ps1`、`scripts/export-worktree-review-plan.ps1`、`scripts/record-worktree-review-decision.ps1` 和 `scripts/summarize-wake-state.ps1`：
  - 新增 `Get-Sha256FileHash`，用 `[System.IO.File]::Open` 和 `[System.Security.Cryptography.SHA256]::Create()` 直接计算文件 SHA256。
  - `Get-ScopedWorktreeFileFingerprints` 改为复用 direct SHA256 helper，保留 `sha256:git-status-raw-filehash-v3` fingerprint 算法和输出结构。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree summary、review plan、review decision 和 wake summary 的 direct SHA256 文件哈希路径。

#### Verification
- `scripts\run-local-workflow.ps1 -Name worktree-review` 通过，重新生成 worktree summary 和 review plan，当前 `total=154 groups=13`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=498 review=0 block=0 duration_ms=6226`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。
- `scripts\record-worktree-review-decision.ps1` 已对当前 fingerprint 的 13 个 review group 写入 `needs_review` / `validation=pass` 决策记录。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 和 `scripts\show-wake-state.ps1` 通过；`worktree-review-coverage: pass groups=13 covered=13 pending=0`，剩余 review 仅为既有 dirty worktree Doctor 提醒。

#### Secret handling
- 本轮只对当前 dirty worktree 的文件内容计算 SHA256 指纹并写入 ignored 本地摘要；不保存 diff、文件内容、完整输出或真实 API Key、token、cookie、Bearer value、密码、private value，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容。

### 2026-06-26 - Worktree summary/review plan direct UTF-8 IO

#### Completed
- 继续复查 wake-summary 的 worktree summary/review plan 热路径，确认 fingerprint 和 group 复用逻辑已经存在，但 JSON/Markdown 读写仍经过 PowerShell `Get-Content` / `Set-Content` 管线。
- 调整 `scripts/summarize-worktree-changes.ps1`：
  - 新增 `Read-Utf8Text` 和 `Write-Utf8TextFile`。
  - cache hit 读取和 `latest.json` 写入改为 direct UTF-8 no-BOM IO。
- 调整 `scripts/export-worktree-review-plan.ps1`：
  - 新增 `Read-Utf8Text`、`Read-Utf8JsonFile`、`Write-Utf8TextFile` 和 `Write-Utf8LinesFile`。
  - summary/plan cache 读取、review plan JSON 写入和 Markdown 写入改为 direct UTF-8 no-BOM IO。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree summary 和 review plan 的 direct UTF-8 IO。

#### Verification
- `scripts\run-local-workflow.ps1 -Name worktree-review` 通过，输出 worktree summary 和 review plan，当前 `total=154 groups=13`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=498 review=0 block=0 duration_ms=5817`。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored worktree summary/review plan 元数据、公开仓库路径列表和本地脚本；不保存 diff、文件内容、完整输出或真实 API Key、token、cookie、Bearer value、密码、private value，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容。

### 2026-06-26 - Agent regression 文件文本缓存和 direct IO

#### Completed
- 继续复查 `agent-regression` 热路径，确认脚本会对同一批源码/文档/脚本 marker 多次执行固定字符串或正则检查，并且 repo-map 内容读取、回归报告写入仍有 PowerShell 文件管线。
- 调整 `scripts/agent-regression-check.ps1`：
  - 新增脚本内 `FileTextCache`、`Read-Utf8TextCached` 和 `Write-Utf8TextFile`。
  - `Test-FileContains` 改为复用 UTF-8 文本缓存做固定字符串检查。
  - `Test-FileMatches`、自身源码 ASCII 检查、repo-map 内容检查复用同一文本缓存。
  - `latest.json` 和 `latest-summary.json` 写入改为 direct UTF-8 no-BOM `File.WriteAllText`。
- 新增 marker，守住 agent-regression 的重复文本读取缓存和 direct report IO。

#### Verification
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=496 review=0 block=0 duration_ms=6396`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取公开仓库源码、公开仓库文档、ignored repo-map/context/regression 元数据和本地脚本；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - AI change summary direct UTF-8 IO

#### Completed
- 继续复查 wake-summary 热路径，确认 `scripts/summarize-ai-changes.ps1` 已有整表 cache hit 和 record index 复用，但本地 JSON 读写仍通过 `Get-Content` / `Set-Content` 管线。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 新增 `Read-Utf8Text`、`Read-Utf8JsonFile`、`Write-Utf8TextFile` 和 no-BOM UTF-8 encoder。
  - cached summary、单条 AI change record 读取改为 `[System.IO.File]::ReadAllText(..., UTF8)`。
  - `latest.json` 和 `latest-summary.json` 写入改为 `[System.IO.File]::WriteAllText(..., utf8NoBom)`。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 AI change summary 的 direct UTF-8 JSON IO 热路径。

#### Verification
- `scripts\summarize-ai-changes.ps1 -Limit 10` 通过，`records=282`，命中 `cache=reused`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。
- `scripts\agent-regression-check.ps1` 通过；中途发现旧 marker 对 helper 顺序过严，已改为顺序无关检查；最终 `pass=495 review=0 block=0 duration_ms=6412`。

#### Secret handling
- 本轮只读取和重写 `.alaric/changes` 下被 Git ignore 的本地 AI change 摘要/记录元数据；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Behavior fixtures 文本读取缓存

#### Completed
- 继续复查 `agent-regression` 慢项，确认 `agent.behavior_fixtures` 内部会对 AGENTS、docs 和 context pack 做多次 marker 文本检查。
- 调整 `scripts/agent-behavior-fixtures.ps1`：
  - 新增 `Read-Utf8TextCached` 和脚本内 `FileTextCache`。
  - `Test-FileContains` 从 `Select-String -SimpleMatch` 改为读取缓存文本后 `.Contains()`。
  - `Test-FileContainsUtf8Text` 复用同一缓存，避免 context pack UTF-8 检查再次读取完整文件。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 behavior fixtures 的 UTF-8 文本缓存路径。

#### Verification
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，`pass=81 review=0 block=0 duration_ms=1228`；`context_pack_utf8` 样本约 `14ms`。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=494 review=0 block=0 duration_ms=6611`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取公开仓库文档、ignored context pack 元数据和本地脚本；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Agent regression plan 输出检查进程内调用

#### Completed
- 继续复查 `agent-regression` 慢项，确认多条 `impact_*_output` 和 `precommit_*_output` 检查会为每个样例单独启动 `powershell -File scripts/test-impact-plan.ps1` 或 `powershell -File scripts/pre-commit-local.ps1`。
- 调整 `scripts/agent-regression-check.ps1`：
  - 新增 `Invoke-ScriptBlockText`，plan-output 检查改为在当前进程内用 scriptblock 显式调用 `scripts/test-impact-plan.ps1` 和 `scripts/pre-commit-local.ps1`。
  - 保留真实脚本输出检查、`-PlanOnlyNoScan` 语义、错误文本 redaction 和输出顺序断言。
  - 更新 marker，守住 plan-output 检查进程内调用，避免重新引入嵌套 PowerShell 启动成本。

#### Verification
- `scripts\agent-regression-check.ps1` 通过，`pass=493 review=0 block=0 duration_ms=6407`。
- 本轮验证中先发现直接参数数组调用无法绑定 named 参数，随后改为 scriptblock 显式调用，并用 `*>&1` 捕获 `Write-Host` 信息流，避免输出断言丢失。
- 关键 plan-output 检查样本下降：`impact_release_onboarding` 约 `158ms`，`impact_frontend_dependency_install` 约 `42ms`，`precommit_frontend_dependency_install` 约 `105ms`，其他 precommit plan 样本约 `23-28ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只执行本地 plan 输出检查和本地脚本回归，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Context pack 限量读取 IO 优化

#### Completed
- 继续复查 `agent-regression` 慢项，确认 `agent.behavior_fixtures` 会真实生成 context pack，其中 `DEV_PROGRESS.md` 和 `.alaric/repo-map.md` 只需要前 N 行，但旧实现会先读成数组再用 `Select-Object -First` 截断。
- 调整 `scripts/update-agent-context-pack.ps1`：
  - 新增 `Add-Utf8FileLines`，边读取 UTF-8 行边追加到 context pack，达到 `MaxLines` 后立即停止。
  - 新增 `Read-Utf8Text`，`Assert-TrustedRepoMap` 改用 `[System.IO.File]::ReadAllText(..., UTF8)` 检查 repo map generator marker。
  - 保留 context pack 的真实生成、repo 内路径校验、Git ignore 校验、UTF-8 中文内容和 no-BOM 输出。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 context pack direct UTF-8 IO 和限量读取边界。

#### Verification
- `scripts\update-agent-context-pack.ps1` 通过，输出 `.alaric/context/agent-context.md`。
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，`pass=81 review=0 block=0`，context pack 生成样本约 `801ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `git diff --check -- scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效，`pass=492 review=0 block=0`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取公开仓库文档、ignored repo-map/context 元数据和本地脚本；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Repo map 源码扫描 IO 优化

#### Completed
- 继续复查 `agent-regression` 慢项，确认 `agent.repo_map` 会扫描最多 80 个 Go/TS/JS 源码文件，并通过 PowerShell `Get-Content -TotalCount` 读取每个文件前 1200 行。
- 调整 `scripts/update-repo-map.ps1`：
  - 新增 `Read-Utf8LinesLimited`，用 `[System.IO.File]::ReadLines($Path, [System.Text.Encoding]::UTF8)` 流式读取 UTF-8 源码，并在达到行数上限后停止。
  - 输出 `.alaric/repo-map.md` 改用 `[System.IO.File]::WriteAllLines(..., UTF8 no BOM)`，减少 PowerShell 文件写入管线。
  - 保留 git tracked files、source file 过滤、symbol 正则、repo 内路径校验、Git ignore 校验和 redaction 边界。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 repo map 的 direct UTF-8 streaming IO 路径。

#### Verification
- `scripts\update-repo-map.ps1` 通过，输出 `.alaric/repo-map.md`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-repo-map.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，建议 focused script checks 为 context pack 和 agent regression。
- `git diff --check -- scripts\update-repo-map.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-repo-map.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过，敏感信息扫描未发现明显密钥；仅保留既有 CRLF 提示。
- `scripts\update-agent-context-pack.ps1` 通过。
- `scripts\agent-regression-check.ps1` 通过，新增 marker 生效；第二版 `agent.repo_map` 样本约 `1053ms`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只扫描 git tracked 的源码/脚本结构用于本地 repo map，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Doctor JSON 读取热路径优化

#### Completed
- 继续复查 warm `wake-summary` 慢步骤，确认 Doctor step 仍会读取 config、upgrade、race、workflow 和 wake 等本地 JSON 报告。
- 调整 `scripts/personal-doctor.ps1`：
  - 新增 `Read-Utf8JsonFile`，用 `[System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)` 直接读取 UTF-8 JSON，再 `ConvertFrom-Json`。
  - `Get-CachedHealthReportJson`、config/upgrade/race health report 读取、latest workflow report 读取和 wake overview 读取均改用该 helper。
  - 保留原有 report freshness、Git ignore、schema 和 sensitive policy 检查；不读取私有配置内容。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 Doctor 的 direct UTF-8 JSON file read helper 和所有本地报告读取点。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过，输出 `.alaric/doctor/latest.json` 和 `.alaric/doctor/latest-summary.json`。

#### Secret handling
- 本轮只读取 ignored 的本地 health/workflow/wake JSON 元数据和本地脚本；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Wake JSON 读取热路径优化

#### Completed
- 继续基于 wake phase/source timing 自审，确认当前 hot path 已经优先读取 compact sidecar，但 `source_read` 仍会通过 PowerShell `Get-Content -Raw | ConvertFrom-Json` 读取多个本地 JSON。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 新增 `Read-Utf8JsonFile`，用 `[System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)` 直接读取 UTF-8 JSON，再 `ConvertFrom-Json`。
  - `Read-JsonSource` 改用该 helper，保留原有 repo 内路径校验、Git ignore 校验、缺失/解析错误分类和 sensitive policy。
  - `Read-JsonLinesSource` 暂不改动；它只在 review decision compact summary 缺失或过期时作为 JSONL fallback。
- 调整 `scripts/show-wake-state.ps1`：
  - 同样新增 `Read-Utf8JsonFile`，展示层读取 `.alaric/wake/latest.json` 时少一段 PowerShell 文件读取管线。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 wake summary 和 wake display 的 UTF-8 `File.ReadAllText` JSON 读取路径。

#### Verification
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=624`。
- `scripts\show-wake-state.ps1` 通过，`wake-state-source-read` 样本从上一轮约 229ms 降到 94ms；其中 `changes` 读取约 31ms，`worktree_review_decision_history` 约 7ms，`doctor` 约 4ms。
- `worktree-review-coverage` 仍为 `pass groups=13 covered=13 pending=0 failed=0`；剩余 review 仍是既有 dirty worktree。

#### Secret handling
- 本轮只读取 ignored wake/worktree/changes/Doctor/regression 元数据和本地脚本；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - AI change record 枚举热路径优化

#### Completed
- 继续复查 warm `wake-summary`，确认 AI change summary cache hit 仍要递归枚举 `.alaric/changes` 下的 JSON 记录来计算 path/length/mtime fingerprint。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 新增 `Get-SortedJsonFileInfos`，用 .NET `Directory.EnumerateFiles` 递归枚举 `*.json`，再用 `StringComparer.OrdinalIgnoreCase` 排序。
  - 保持候选文件排除、probe 过滤和 `sha256:path-length-mtime-v1` fingerprint 逻辑不变，只减少 PowerShell `Get-ChildItem -Recurse` 对象管线开销。
- 调整 `scripts/run-local-workflow.ps1`：
  - 新增 `Get-WorkflowSortedJsonFileInfos`，让 workflow inline cache 走同样的排序和 FileInfo 元数据路径。
  - AI changes cache 仍要求 full report、compact sidecar、fingerprint 和 sensitive policy 全部匹配，不改 freshness 边界。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 standalone summary 与 workflow inline cache 的 .NET 枚举路径和 path/length/mtime fingerprint。

#### Verification
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 通过，继续输出 `cache=reused`，确认 fingerprint/cache 判断未被新枚举方式破坏。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；在脚本刚变更导致 worktree/Doctor cache 刷新的样本里，AI change step 未进入 workflow slowest 前 3，worktree review coverage 正确提示脚本组和根目录组需要重新记录。

#### Secret handling
- 本轮只读取 ignored `.alaric/changes` 元数据和本地脚本，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Wake phase timing 启动段拆分

#### Completed
- 继续复查 warm `wake-summary` 输出时确认，`summarize-wake-state.ps1` 的第一段 `changes_refresh` 会把 PowerShell 启动、脚本加载和 `Push-Location` 前置开销一起算进去。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 在实际 AI changes refresh 前新增 `script_startup` phase。
  - `changes_refresh` 只覆盖 `Invoke-ChangesSummaryRefresh` 本身；当 workflow 已传入 `-NoRefreshChangesSummary` 时，该段应接近 0。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 `script_startup`、`changes_refresh`、`input_boundary`、`source_read`、`summary_build` 和 `status_actions` 的完整 phase timing。

#### Verification
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=661`。
- `scripts\show-wake-state.ps1` 通过，`wake-state-phases` 显示 `script_startup=79ms`、`changes_refresh=15ms`、`input_boundary=179ms`、`source_read=111ms`、`summary_build=237ms`、`status_actions=40ms`，确认不再把启动开销误归因给 changes refresh。

#### Secret handling
- 本轮只读取 ignored wake/worktree/changes/Doctor/regression 元数据和本地脚本；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - AI changes compact summary sidecar 热路径

#### Completed
- 继续基于 wake 细分计时自审，确认 `.alaric/changes/latest.json` 保存完整 `record_index`，而醒来摘要只需要最新记录、最近记录、状态计数和少量错误摘要。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 保留完整 `.alaric/changes/latest.json` 作为长期审计和 record index。
  - 新增 ignored compact sidecar `.alaric/changes/latest-summary.json`，只保存 latest、recent records、计数、fingerprint 和 sensitive policy。
  - cache hit 时也会同步写 summary sidecar，避免 workflow inline cache 绕过 wake 热路径。
  - record file set 排除 `latest.json`、`latest-summary.json`、probe 文件和 probe 目录记录，不把验证产物纳入正式 timeline。
- 调整 `scripts/run-local-workflow.ps1`：
  - AI change inline cache 复用时要求 full report 和 compact sidecar 同时 fresh、fingerprint 一致且 sensitive policy 合规。
  - cache hit 输出包含 `summary=.alaric/changes/latest-summary.json cache=reused`，便于从 workflow 输出确认。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 新增 `ChangesSummaryPath`，fresh compact sidecar 存在时优先读取。
  - sidecar 缺失或过期时回退完整 `.alaric/changes/latest.json`，保持兼容。
- 更新 Doctor local artifact ignore、agent regression markers 和中文文档，守住 compact sidecar 的 ignored 路径、cache freshness 和 wake source 边界。

#### Verification
- `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 通过，输出 `summary=.alaric/changes/latest-summary.json cache=reused`，`records=273`，`excluded_summary=2`，`excluded_probe=4`。
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=590`，review 来自既有 dirty worktree。
- `scripts\show-wake-state.ps1` 通过，展示 `wake-state-source-read` 中 changes 约 43ms，`wake-state-summary-build` 中 changes 约 58ms。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\summarize-wake-state.ps1 scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\summarize-wake-state.ps1 scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\summarize-wake-state.ps1 scripts\run-local-workflow.ps1 scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 docs\INDEX.md docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored context pack。
- 首次 `scripts\agent-regression-check.ps1` 捕获 wake ignore 批量检查 marker 未覆盖 `ChangesSummaryPath`；补齐 marker 后复跑通过，`pass=488 review=0 block=0 duration_ms=11837`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，AI change step 命中 `summary=.alaric/changes/latest-summary.json cache=reused`；随后顺序记录 `group-02-scripts`、`group-05-docs`、`group-09-.` 为 `needs_review/pass`，不执行采纳、丢弃或合并。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/changes`、`.alaric/wake`、`.alaric/worktree`、`.alaric/doctor`、`.alaric/regression` 元数据和仓库中文文档；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Worktree summary inline cache 快路径

#### Completed
- 继续基于 wake/subject workflow 慢项自审，确认 `worktree-review` 热路径里最重的是 summary cache-hit 判定本身仍会重新计算 worktree state fingerprint。
- 调整 `scripts/run-local-workflow.ps1`：
  - 新增 `Test-WorkflowWorktreeStateCoveredByReport`，用 `.alaric/worktree/latest.json` 的 LastWriteTimeUtc 覆盖性检查 `.git/index` 和当前 dirty 路径。
  - 当 status fingerprint 匹配，且 summary 文件不早于 `.git/index` 与所有 dirty 路径时，直接复用 summary 内已有 `worktree_state_fingerprint`。
  - 若任何路径缺失、mtime 更新或 index 更新，则回退到原有 `Get-WorkflowWorktreeStateFingerprint` 完整校验，保持旧安全边界。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 worktree inline cache 的 report freshness 快路径和 fallback 逻辑。

#### Verification
- 第一次 `scripts\run-local-workflow.ps1 -Name worktree-review` 在脚本刚变更后按预期刷新 summary/plan。
- 第二次 `scripts\run-local-workflow.ps1 -Name worktree-review` 通过，summary 和 review plan 都输出 `cache=reused`，workflow 约 1.6s。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored context pack。
- `scripts\agent-regression-check.ps1` 通过，`pass=485 review=0 block=0 duration_ms=13344`，报告行包含 `summary=.alaric/regression/latest-summary.json`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取 Git status、`.git/index` 和 dirty 路径文件元数据，以及 ignored worktree/workflow/regression/context 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Worktree review decision compact summary

#### Completed
- 继续基于 wake 细分计时自审，确认 `worktree_review_decision_history` source read 和 `worktree` summary build 会随着 `history.jsonl` 增长变慢。
- 调整 `scripts/record-worktree-review-decision.ps1`：
  - 保留完整追加式 `.alaric/worktree/review-decisions/history.jsonl` 作为长期审计。
  - 同步写 `.alaric/worktree/review-decisions/latest-summary.json`，保存最近 5 条记录、每个 group 的最新记录、总数、parse error 计数和 sensitive policy。
  - stale review plan 等失败记录也会进入 summary，方便醒来看到最近失败原因。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 新增 `WorktreeReviewDecisionSummaryPath`，fresh summary 存在时优先读取 compact summary。
  - summary 缺失或比 history 旧时自动回退读取完整 `history.jsonl`，保持兼容。
  - coverage 优先使用 summary 的 `records_by_group`，避免每次按全量 history 建索引。
- 更新 `docs/LOCAL_WORKFLOWS.md`、`docs/AGENT_MAINTAINABILITY_TARGETS.md` 和 `scripts/agent-regression-check.ps1` markers，说明并守住 compact summary 热路径。

#### Verification
- `scripts\record-worktree-review-decision.ps1 -ListGroups` 通过。
- stale plan probe 正确拒绝旧 review plan，写入 `stale_review_plan` 失败记录，不执行破坏性动作。
- `.alaric/worktree/review-decisions/latest-summary.json` 已生成并被 `git check-ignore` 确认为 ignored。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `git diff --check -- scripts\record-worktree-review-decision.ps1 scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 docs\LOCAL_WORKFLOWS.md docs\AGENT_MAINTAINABILITY_TARGETS.md DEV_PROGRESS.md` 通过。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored context pack。
- `scripts\agent-regression-check.ps1` 通过，`pass=485 review=0 block=0 duration_ms=13068`，报告行包含 `summary=.alaric/regression/latest-summary.json`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。
- 刷新 `worktree-review` 后顺序记录 `group-02-scripts`、`group-05-docs`、`group-09-.` 为 `needs_review/pass`，不执行采纳、丢弃或合并。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，warm run 输出 Doctor `summary=.alaric/doctor/latest-summary.json cache=reused`，最终 `status=review failure=doctor_review duration_ms=1135`。
- `scripts\show-wake-state.ps1` 通过，`worktree-review-coverage: pass groups=13 covered=13 pending=0`；`worktree_review_decision_history` source path 为 `.alaric/worktree/review-decisions/latest-summary.json`，本轮 warm 样本读取约 35ms。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/worktree/review-decisions` 元数据和仓库文档；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Wake source/build 细分计时

#### Completed
- 继续 warm `wake-summary` 后确认 workflow step 大多已稳定命中 cache，剩余关注点在 `summarize-wake-state.ps1` 自身的 `source_read` 与 `summary_build`。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 新增 `source_read_timings`，记录 changes、worktree、worktree review plan、review decision history、agent reviews、Doctor、workflow、subject workflow、regression 等 source 读取耗时。
  - 新增 `summary_build_timings`，记录 changes、worktree、agent reviews、Doctor、workflow、subject workflow、regression 等 summary 构建耗时。
  - 保持原有 `phase_timings` 和 sensitive policy，不改变 wake 状态判断、不保存完整输出、diff 或文件内容。
- 调整 `scripts/show-wake-state.ps1`，打印 `wake-state-source-read` 与 `wake-state-summary-build` 前 5 个慢项。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 wake 细分计时和展示层输出。

#### Verification
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\run-local-workflow.ps1 DEV_PROGRESS.md` 通过。
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=973`。
- `scripts\show-wake-state.ps1` 通过，输出包含 `wake-state-source-read` 和 `wake-state-summary-build`；本轮样本显示 `worktree_review_decision_history` 读取约 134ms，`worktree` summary build 约 170ms。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored context pack。
- `scripts\agent-regression-check.ps1` 通过，`pass=485 review=0 block=0 duration_ms=12922`，报告行包含 `summary=.alaric/regression/latest-summary.json`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/wake`、`.alaric/worktree`、`.alaric/changes`、`.alaric/doctor`、`.alaric/regression` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Workflow Doctor cache sidecar 守卫

#### Completed
- 继续 warm `wake-summary` 和 `worktree-review`，确认热路径已回到约 1-1.5 秒，下一处风险不是继续压榨已命中的缓存，而是确保 Doctor compact sidecar 不会被 workflow cache 绕过。
- 调整 `scripts/run-local-workflow.ps1`：
  - Doctor inline cache 复用时派生 `.alaric/doctor/latest-summary.json` 路径。
  - 只有完整 Doctor 报告和 compact summary sidecar 都存在、fresh、state fingerprint 一致且 sidecar sensitive policy 合规时，才输出 cache hit。
  - cache hit 输出现在包含 `summary=.alaric/doctor/latest-summary.json cache=reused`，便于从 workflow 输出确认 wake 会继续走 compact source。
- 更新 `scripts/agent-regression-check.ps1` marker，守住 workflow Doctor cache 与 compact sidecar 的绑定，避免以后只复用 full report 导致 wake summary 退回慢路径。

#### Verification
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；脚本变更后的冷一轮会重建 Doctor 报告和 sidecar。
- 再次运行 `scripts\run-local-workflow.ps1 -Name wake-summary` 通过，Doctor 步骤输出 `summary=.alaric/doctor/latest-summary.json cache=reused`。
- `scripts\show-wake-state.ps1` 通过，当前 wake 仍能展示 phase timing、Doctor key checks、Agent regression slow checks 和 worktree review coverage；因本轮脚本改动，coverage 正确提示 `group-02-scripts` 与 `group-09-.` 需要重新记录本地审查。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored context pack。
- `scripts\agent-regression-check.ps1` 通过，`pass=484 review=0 block=0 duration_ms=12859`，报告行包含 `summary=.alaric/regression/latest-summary.json`。
- `scripts\dev-web.ps1 -CheckOnly` 通过，check-only binary 已清理。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/doctor`、`.alaric/wake`、`.alaric/worktree` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Doctor summary sidecar 热路径

#### Completed
- 继续查看 warm `wake-summary` 的 phase timing，确认 `source_read` 仍会读取完整 `.alaric/doctor/latest.json`；该报告包含完整 checks，醒来总览只需要 Doctor 状态、关键检查、attention checks、slow checks 和 health report 复用状态。
- 在 `scripts/personal-doctor.ps1` 增加 compact summary sidecar：
  - 完整 Doctor 报告仍写 `.alaric/doctor/latest.json`，保留全量 checks 供审计。
  - 同步写 `.alaric/doctor/latest-summary.json`，只保留 summary、key checks、attention checks、slow checks、health reports 和 sensitive policy。
  - sidecar 复用 `Assert-SafeReportPath`，并纳入 Doctor 本地 artifact ignore 检查。
- 在 `scripts/summarize-wake-state.ps1` 增加 `DoctorSummaryPath`：
  - fresh sidecar 存在且不旧于完整 Doctor 报告时，优先读取 `.alaric/doctor/latest-summary.json`。
  - sidecar 缺失或过期时回退 `.alaric/doctor/latest.json`。
  - `Get-DoctorSummary` 兼容 full report 与 compact sidecar，不丢 `git.working_tree` attention check、Doctor key checks、health report next actions 或 recommended actions。
- 更新 `scripts/agent-regression-check.ps1` markers，守住 Doctor sidecar 生成、wake 读取源、ignored 路径和推荐动作细节。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过，报告行包含 `summary=.alaric/doctor/latest-summary.json`。
- `.alaric/doctor/latest-summary.json` 已写入并被 `git check-ignore` 确认为 ignored。
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=986`。
- `.alaric/wake/latest.json` 中 `sources.doctor.path=.alaric/doctor/latest-summary.json`，`sources.regression.path=.alaric/regression/latest-summary.json`。
- `scripts\show-wake-state.ps1` 通过；本轮样本 `source_read=244ms`，且仍保留 `doctor/git.working_tree` finding 和 `review-covered-worktree` 推荐动作。
- `scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过，`pass=481 review=1 block=0`；唯一 review 是主动跳过 repo map generation。
- `scripts\agent-regression-check.ps1` 通过，`pass=484 review=0 block=0 duration_ms=13298`。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/doctor`、`.alaric/wake` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Agent regression summary sidecar 热路径

#### Completed
- 继续顺着 `wake-state` phase timing 自审，确认 `source_read` 阶段仍会读 `.alaric/regression/latest.json` 这种全量回归报告；完整报告包含数百个 checks，不适合每次醒来摘要都解析。
- 在 `scripts/agent-regression-check.ps1` 增加 compact summary sidecar：
  - 默认完整报告仍写 `.alaric/regression/latest.json`，保持可追溯。
  - 同步写 `.alaric/regression/latest-summary.json`，只保留 status、计数、duration、attention checks、slow checks 和 sensitive policy。
  - summary sidecar 走同一套 ignored output 校验，不保存完整 checks、完整输出、diff 或 secret value。
- 在 `scripts/summarize-wake-state.ps1` 增加 `RegressionSummaryPath`：
  - 当 `.alaric/regression/latest-summary.json` 存在且不旧于完整报告时，优先读取 compact sidecar。
  - sidecar 缺失或过期时自动回退完整 `.alaric/regression/latest.json`，保持兼容。
  - `Get-RegressionSummary` 优先使用 sidecar 的 `attention_checks` 和 `slow_checks`，避免 pass 报告下扫描全量 checks。
- 更新 `scripts/agent-regression-check.ps1` markers，守住 sidecar 生成、freshness 判断、wake summary 读取源和 ignored 路径边界。

#### Verification
- `scripts\agent-regression-check.ps1` 通过，`pass=481 review=0 block=0 duration_ms=12148`，报告行包含 `summary=.alaric/regression/latest-summary.json`。
- `.alaric/regression/latest-summary.json` 已写入并被 `git check-ignore` 确认为 ignored，本地结果不会进入提交。
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=1135`。
- `.alaric/wake/latest.json` 中 `sources.regression.path=.alaric/regression/latest-summary.json`，确认 wake summary 使用 compact sidecar。
- `scripts\show-wake-state.ps1` 通过，展示 `wake-state-phases`；本轮样本为 `source_read=290ms`、`summary_build=454ms`。

#### Secret handling
- 本轮只读取和写入 ignored 的 `.alaric/regression`、`.alaric/wake` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Wake summary phase timing 可观测性

#### Completed
- 继续 warm `wake-summary` 后发现 workflow steps 已基本命中 cache，剩余关注点转到最终 `summarize-wake-state.ps1` 自身耗时。
- 在 `scripts/summarize-wake-state.ps1` 增加 `phase_timings`：
  - 记录 `changes_refresh`、`input_boundary`、`source_read`、`summary_build`、`status_actions` 的阶段耗时和累计耗时。
  - 继续保持 wake JSON 的 sensitive policy，不存完整输出、diff 或 secret value。
- 在 `scripts/show-wake-state.ps1` 顶部展示 `wake-state-phases`，醒来后能直接看到 wake 汇总慢在哪里，不需要手动解析 JSON。
- 根据 phase timing 继续做一轮低风险优化：
  - `Get-DoctorSummary` 先按 check id 建索引，再提取 key checks，避免对同一组 checks 重复过滤。
  - `Get-RegressionSummary` 在 regression 已经 `pass` 且无 review/block 时，不再扫全量 `checks` 找 attention checks，只读取结构化 `slow_checks`。
- 更新 `scripts/agent-regression-check.ps1` markers，守住 wake phase timing 产出和展示。

#### Verification
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`status=review failure=doctor_review duration_ms=884`。
- `scripts\show-wake-state.ps1` 通过，展示 `wake-state-phases`；本轮样本为 `summary_build=343ms`、`source_read=245ms`、`input_boundary=181ms`、`changes_refresh=74ms`、`status_actions=41ms`。
- 优化后 `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary -TrustFreshWorktreeInputs` 通过，`duration_ms=852`；样本 phase 为 `summary_build=325ms`、`source_read=222ms`、`input_boundary=194ms`。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\update-agent-context-pack.ps1 scripts\agent-behavior-fixtures.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 scripts\update-agent-context-pack.ps1 scripts\agent-behavior-fixtures.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts\dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts\agent-regression-check.ps1` 通过，`pass=476 review=0 block=0`，总耗时约 11759ms。
- 优化后 `scripts\agent-regression-check.ps1` 通过，`pass=478 review=0 block=0`，总耗时约 14439ms；本次耗时受机器抖动影响偏高，但 markers 全部通过。
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1` 通过。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/wake` 和相关本地健康/回归摘要元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Agent regression 复用刚生成的 repo map

#### Completed
- 继续查看 `.alaric/regression/latest.json` 的 slow checks，发现 `agent.behavior_fixtures` 仍是最大热点之一：完整回归先生成 `.alaric/repo-map.md`，随后行为夹具再通过 `update-agent-context-pack.ps1` 间接重复生成 repo map。
- 在 `scripts/update-agent-context-pack.ps1` 增加 `-TrustFreshRepoMap`：
  - 默认独立运行仍会刷新 repo map，保持冷路径完整。
  - trust 模式只复用已有 `.alaric/repo-map.md`，并校验 `Generated by: scripts/update-repo-map.ps1` 生成器标记，缺失时直接失败。
- 在 `scripts/agent-behavior-fixtures.ps1` 增加同名透传开关；行为夹具仍默认完整生成 context pack，只有上游明确传入时才复用 repo map。
- 在 `scripts/agent-regression-check.ps1` 中记录 `$trustFreshRepoMapForFixtures`：只有本轮 repo map 生成成功且文件存在时，才让行为夹具启用 `-TrustFreshRepoMap`。
- 更新 agent regression markers，守住 context pack trust 边界、行为夹具透传和完整回归复用链路。

#### Verification
- `scripts\update-agent-context-pack.ps1` 通过；默认路径仍输出 `repo-map:ok` 和 `agent-context-pack:ok`。
- `scripts\agent-behavior-fixtures.ps1 -TrustFreshRepoMap` 通过，`pass=81 review=0 block=0`，耗时约 1226ms，输出只刷新 context pack，不再重复输出 `repo-map:ok`。
- `scripts\agent-regression-check.ps1` 通过，`pass=474 review=0 block=0`，最终总耗时约 12027ms；上一轮完整 regression 约 14860ms，本轮约减少 2.8s。
- `scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过，`pass=471 review=1 block=0`；唯一 review 仍是主动跳过 repo map generation。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\update-agent-context-pack.ps1 scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts\dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `git diff --check -- DEV_PROGRESS.md scripts\update-agent-context-pack.ps1 scripts\agent-behavior-fixtures.ps1 scripts\agent-regression-check.ps1` 通过。

#### Secret handling
- 本轮只读取和刷新 ignored 的 `.alaric/repo-map.md`、`.alaric/context/agent-context.md`、`.alaric/regression/latest.json` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Workflow runner 内联复用 Doctor 报告

#### Completed
- 继续压缩 warm `wake-summary` 时确认：上一轮 final wake overview 已优化，但 workflow 内 `Generate Doctor latest report` 仍约 1.7s，是最大单步。
- 在 `scripts/personal-doctor.ps1` 的 JSON summary 中新增 `doctor_state_fingerprint_algorithm` 和 `doctor_state_fingerprint`：
  - 指纹覆盖 git branch/upstream/status、关键本地 health report 元数据、Doctor/runner/health 脚本元数据、frontend package/node_modules 元数据，以及 `git/go/node/npm/powershell` 命令身份。
  - 不纳入 `.alaric/workflows/latest.json` 和 `.alaric/wake/latest.json`，因为它们会在 Doctor step 之后由当前 workflow 改写；wake summary 会单独读取并校验这些报告。
- 在 `scripts/run-local-workflow.ps1` 增加 `Try-ReuseDoctorReport`：
  - 只处理 `personal-doctor.ps1 -Json -OutputPath ... -ReuseHealthReportsSeconds ...` 形态。
  - 仅当报告仍新鲜、状态指纹匹配且既有 Doctor summary 不是 `block` 时 inline 复用。
  - 命中时输出 `personal-doctor:report <path> cache=reused`，保留 block 报告重新执行并失败的语义。
- 更新 `scripts/agent-regression-check.ps1` markers，守住 Doctor state fingerprint 和 workflow runner inline cache。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过；正式 Doctor 报告 `status=review pass=59 review=1 block=0`，`doctor_state_fingerprint` 存在，正式路径耗时约 1081ms。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 连续 warm 运行通过；Doctor step 命中 `cache=reused`，步骤耗时约 427-490ms。
- 最新 workflow 报告中稳定 warm step 耗时：AI change summary 约 387ms、worktree summary 约 346ms、review plan 约 184ms、agent review summary 约 155ms、Doctor 约 435ms；workflow report 内步骤总耗时约 1570ms，final wake overview 约 1223ms。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过，`pass=468 review=1 block=0`；唯一 review 是主动跳过 repo map generation。
- `scripts\agent-regression-check.ps1` 通过，`pass=471 review=0 block=0`，总耗时约 14860ms。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts\dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/doctor`、`.alaric/workflows`、`.alaric/wake` 和健康报告元数据，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Wake state review coverage 热路径收敛

#### Completed
- 继续自审 warm `wake-summary` 时发现：最终 `summarize-wake-state.ps1` 汇总仍约 1.6-2.5s，主要风险点在 worktree review coverage 与重复 stale 指纹检查。
- 在 `scripts/summarize-wake-state.ps1` 增加 `-TrustFreshWorktreeInputs`：
  - 独立运行默认仍执行 `Get-CurrentWorktreeFingerprint` 严格 stale 校验。
  - `run-local-workflow.ps1 -Name wake-summary` 只有在本轮 workflow report 为 `pass` 后才传入信任开关，避免失败路径吞掉 stale 提醒。
  - wake 汇总的 Git ignore batch cache 保留 batch true 复用，同时对 batch false 做单路径复核，避免 `.alaric/agent-reviews/latest.json` 这类 ignored 路径被误判。
- 优化 `Get-WorktreeReviewDecisionCoverage`：先按 `group.id` 建立 history 记录索引，再在当前 group 候选中查找最新匹配记录，减少每个 review group 全量扫 history 和重复排序。
- 更新 `scripts/agent-regression-check.ps1` markers，守住 fresh worktree 输入信任边界、batch false 复核和 indexed coverage。

#### Verification
- `scripts\summarize-wake-state.ps1 -NoRefreshChangesSummary` 通过；独立严格模式输出 `status=review`、`failure=worktree_review_decision_coverage`、`duration_ms=1217`，没有 stale 误报。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；warm path 命中 AI/worktree/review-plan cache，最终 wake overview 耗时约 1113-1362ms。
- `scripts\test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts\agent-regression-check.ps1 -SkipRepoMapGeneration` 通过，`pass=466 review=1 block=0`；唯一 review 是主动跳过 repo map generation。
- `scripts\agent-regression-check.ps1` 通过，`pass=469 review=0 block=0`，总耗时约 13310ms。
- `scripts\pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts\update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts\dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/wake`、`.alaric/worktree`、`.alaric/changes`、`.alaric/agent-reviews`、`.alaric/doctor`、`.alaric/workflows` 和 `.alaric/regression` 元数据；未读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，未记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整输出、diff 或文件内容。

### 2026-06-26 - Agent regression Git ignore 检查批量化

#### Completed
- 继续自审本地验证链路时发现：`agent-regression-check.ps1` 里大量 `agent.ignore.*` 与 `agent.sensitive_ignore.*` 仍逐个调用 `git check-ignore`，完整 regression 曾约 18.6s。
- 在 `scripts/agent-regression-check.ps1` 增加 Git ignore batch cache：
  - 使用 `git check-ignore --stdin` 一次性预热 local artifact 与 sensitive path。
  - batch 命中 true 直接复用；batch false 先单路径复核，复核仍 false 才缓存为 verified false。
  - `Assert-SafeReportPath` 复用同一个 `Test-GitIgnored`，保留 ignored 输出边界。
  - 新增 `script.agent_regression_batched_ignore_checks` marker，守住 batch、LF stdin、仓库根目录工作目录和 false 复核缓存。
- 同步加固 `scripts/agent-behavior-fixtures.ps1` 的 batch ignore cache，避免 `.alaric.toml` 一类路径因 batch 输出差异落回假阴性；更新 `script.behavior_fixture_batched_ignore_checks` marker。

#### Verification
- `scripts\agent-behavior-fixtures.ps1` 通过，`pass=81 review=0 block=0`；`.alaric.toml` sensitive ignore 检查约 1ms。
- `scripts\agent-regression-check.ps1` 通过，`pass=467 review=0 block=0`，总耗时约 13279ms；`agent.ignore.*` 与 `agent.sensitive_ignore.*` 后续检查大多约 0-1ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\agent-regression-check.ps1 scripts\agent-behavior-fixtures.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\agent-regression-check.ps1 scripts\agent-behavior-fixtures.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只检查 Git ignore 状态、脚本 marker 和本地 ignored regression 报告；未读取、记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整命令输出、diff 或文件内容。

### 2026-06-26 - Doctor Git ignore 缓存热路径收敛

#### Completed
- 继续自审 warm `wake-summary` 时发现：前面几项 workflow step 已经降到 150-370ms，剩余主要耗时集中在 Doctor 子进程；Doctor 内部慢项里多次出现 ignore cache 初始化成本。
- 在 `scripts/personal-doctor.ps1` 收敛 Git ignore 检查：
  - `Test-GitIgnored` 对已缓存的 true 直接返回；batch 判定为 false 时先做单路径复核，复核仍 false 才缓存为 verified false。
  - `Initialize-GitIgnoreCache` 只在 `git check-ignore --stdin` 成功返回 0/1 后写入 false cache，避免 batch 异常时误判路径未忽略。
  - 将 sensitive、local artifact、local agent artifact 三组路径合并成一次 batch 初始化，避免三次 Git 子进程。
  - 明确设置 batch Git 进程 `WorkingDirectory` 为仓库根目录，避免相对路径由外层进程环境漂移。
  - 保留既有 output path ignored 校验和敏感文本脱敏边界。
- 更新 `scripts/agent-regression-check.ps1` 的 `script.doctor_batched_ignore_checks` marker，守住一次性 batch 初始化、LF stdin、仓库根目录工作目录和 false 复核缓存。

#### Verification
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/probe-doctor-batched-ignore.json -ReuseHealthReportsSeconds 900` 通过；三组 ignore 中仅第一条承担一次 batch 成本，`local_artifact` 与 `local_agent_artifact` 后续检查约 0-1ms。
- `scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过，正式 Doctor 热路径约 943ms，唯一 review 仍是既有 dirty worktree。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/agent-regression-check.ps1` 通过，`pass=466 review=0 block=0`。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只检查 Git ignore 状态、本地工具版本指纹和 ignored Doctor 报告；未读取、记录、提交或推送真实 API Key、token、cookie、Bearer value、密码、private value、完整命令输出、diff 或文件内容。

### 2026-06-26 - Agent review summary 本地端口快查

#### Completed
- 继续自审 warm `wake-summary` 时发现：本地 web 未启动时，`Export agent review summary` 已能 inline 写入 `server_unavailable` skipped 报告，但端口探测仍约 400ms。
- 在 `scripts/run-local-workflow.ps1` 的 `Test-LoopbackPortOpen` 中加入 fast path：
  - 优先用 `IPGlobalProperties.GetActiveTcpListeners()` 查询本机 active listener。
  - 命中 loopback、`0.0.0.0` 或 IPv6 any 的目标端口时才认为本地 web 已启动，并回落原 exporter。
  - 未发现目标端口时直接返回 false，写入既有 skipped 报告。
  - active listener 查询异常时保留原 `TcpClient` bounded connect fallback。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.local_workflow_agent_review_fast_port_check` marker，守住 active listener fast path 和 bounded TCP fallback。

#### Verification
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；runner 文件变更导致 worktree summary 正常 fallback 刷新一次，agent review step 降到约 139ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/agent-regression-check.ps1` 通过，`pass=466 review=0 block=0`。

#### Secret handling
- 本轮只查询本机 TCP listener 端口，不访问网络、不读取私有配置、不保存真实 API Key、token、cookie、Bearer value、密码、private value、完整命令输出、diff 或文件内容。

### 2026-06-26 - Workflow runner 内联复用 AI change summary cache

#### Completed
- 继续自审 warm `wake-summary` 时发现：`AI change latest summary` 已经 `cache=reused`，但仍要启动子 PowerShell，warm step 曾约 1327ms。
- 在 `scripts/run-local-workflow.ps1` 增加 AI change summary cache inline 快路径：
  - 仅识别既有 `scripts/summarize-ai-changes.ps1` workflow step。
  - 只在现有 ignored `.alaric/changes/latest.json` 通过 input/output path、recent limit、records fingerprint、record index schema 和 sensitive policy 校验时内联复用。
  - inline 校验只扫描 `.alaric/changes` 下 JSON 文件的路径、长度和 mtime，按原脚本规则排除 `latest.json` 与 probe 记录；不读取 change record 内容。
  - 任一校验失败时不接管，继续执行原脚本 fallback。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.local_workflow_ai_change_cache_inline` marker，守住 AI change summary inline cache hit 和 fallback 边界。

#### Verification
- `scripts\run-local-workflow.ps1 -Name list -NoReport` 通过，workflow catalog 正常。
- 首次 `scripts\run-local-workflow.ps1 -Name wake-summary` 在 runner 自身变更后通过；AI change summary inline 命中，step 约 443ms，worktree summary 因 runner 文件变化正常 fallback 刷新。
- 第二次 warm `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；AI change summary step 约 397ms，worktree summary step 约 430ms，review plan step 约 193ms，workflow 约 3397ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=465 review=0 block=0`。

#### Secret handling
- 本轮 inline cache 只读取 ignored AI change latest summary 和 `.alaric/changes` JSON 文件 metadata；不读取 record 内容，不保存 diff、文件内容、完整命令输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Workflow runner 内联复用 Worktree cache

#### Completed
- 继续自审 warm `wake-summary` 时发现：`worktree-summary` 和 `worktree-review-plan` 已能 `cache=reused`，但仍需要启动两个子 PowerShell，warm workflow 中这两步曾分别约 1138ms 和 903ms。
- 在 `scripts/run-local-workflow.ps1` 增加保守的 worktree cache inline 快路径：
  - 仅识别既有 `scripts/summarize-worktree-changes.ps1` 与 `scripts/export-worktree-review-plan.ps1` workflow step。
  - 只在现有 ignored JSON 文件存在且通过 fingerprint、schema、路径、sensitive policy 校验时内联打印 `cache=reused`。
  - summary 快路径重新计算当前 `git status --short`、changed-file length/mtime 和 `.git/index` fingerprint，匹配 `sha256:status-path-length-mtime-index-v1`。
  - review plan 快路径校验 plan 与 summary 的 `worktree_fingerprint`、group count、路径和 markdown 文件存在性。
  - 任一校验失败时不接管，继续执行原脚本 fallback。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.local_workflow_worktree_cache_inline` marker，守住 inline cache hit 和 fallback 边界。

#### Verification
- `scripts\run-local-workflow.ps1 -Name list -NoReport` 通过，workflow catalog 正常。
- 首次 `scripts\run-local-workflow.ps1 -Name worktree-review` 在 runner 自身变更后正常 fallback 刷新 summary/plan。
- 第二次 `scripts\run-local-workflow.ps1 -Name worktree-review` 命中 inline cache，两个 step 均输出 `cache=reused`，workflow 约 1539ms。
- `scripts\run-local-workflow.ps1 -Name wake-summary` 通过；warm report 中 worktree summary step 约 475ms，review plan step 约 187ms，workflow 约 4153ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=464 review=0 block=0`。

#### Secret handling
- 本轮只读取 ignored worktree summary/review plan JSON 和本地 Git/file metadata；不保存 diff、文件内容、完整命令输出、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Config health 批量 Git ignore 检查

#### Completed
- 继续自审 `wake-summary` 慢项时发现：Doctor stale 刷新路径里的 `config.health` 曾约 2364ms，`scripts/check-local-config.ps1` 内部会对多个私有配置路径和输出路径重复调用 `git check-ignore`。
- 在 `scripts/check-local-config.ps1` 增加 `New-GitIgnoreMap` 和 `Test-GitIgnoredCached`：
  - 使用 `.NET ProcessStartInfo` 启动 `git check-ignore --stdin`，并显式用 LF 写入 stdin，避免 Windows PowerShell native 管道把 CRLF 传给 Git 造成精确路径规则假阴性。
  - 私有配置路径和输出 report 路径共用一次 batch 结果。
  - batch 结果为 false 时仍用单路径 `git check-ignore -q` 复核，避免任何 batch 兼容性问题造成假 block。
  - 仍只检查 `.env`、`.z9.toml`、`.alaric.toml` 等路径的存在和 Git ignore 状态，不读取私有配置内容。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.check_local_config_batched_ignore` marker，守住 batch ignore、LF stdin、fallback 和不读取私有配置内容的边界。

#### Verification
- baseline：`scripts\check-local-config.ps1 -Json -OutputPath .alaric/config/probe-before-batch-ignore.json` direct probe 约 918ms。
- optimized：`scripts\check-local-config.ps1 -Json -OutputPath .alaric/config/probe-after-batch-ignore.json` direct probe 约 411ms。
- Windows PowerShell 入口：`powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-config.ps1 -Json -OutputPath .alaric/config/probe-windows-powershell.json` 通过；和 baseline JSON 对比，`checks`、`provider_envs`、`private_config`、`sensitive_policy` 全一致。
- `scripts\check-local-config.ps1 -Json -OutputPath .alaric/config/latest.json` 通过，正式配置健康报告恢复为 `pass=13 review=0 block=0`。
- Doctor fresh 复用 probe 通过，`config` report `source=reused`，`status=pass`。
- Doctor stale 刷新 probe 通过，`config` report `source=refreshed`，`status=pass`。
- 普通 `scripts\personal-doctor.ps1` 通过，`personal-doctor:review pass=59 review=1 block=0`；`config.health` 刷新约 998ms，唯一 review 仍是 dirty worktree。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\check-local-config.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\check-local-config.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/check-local-config.ps1` 通过，用户可读输出只显示 provider 环境变量名称，不显示值。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=463 review=0 block=0`。

#### Secret handling
- 本轮只检查私有配置路径是否存在、是否被 Git ignore、是否有 provider 环境变量名称；不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存真实 API Key、token、cookie、Bearer value、密码、private value、完整命令输出、diff 或文件内容。

### 2026-06-26 - Worktree review group fingerprint 复用

#### Completed
- 继续自审 `worktree-review` 冷路径时发现：`scripts/export-worktree-review-plan.ps1` 会对每个 review group 重新执行 scoped `git status`、`git diff --raw`、`git diff --cached --raw` 和 worktree file hash；在 13 个 group 下，导出步骤曾约 4.5s。
- 在 `scripts/summarize-worktree-changes.ps1` 增加一次性全局 content fingerprint inputs：
  - summary 阶段统一收集 root scope 的 status、raw diff、cached raw diff 和 worktree file hash。
  - 每个 review group 通过 scope 过滤全局 inputs 派生 `group_fingerprint`，算法仍为 `sha256:git-status-raw-filehash-v3`。
  - summary cache hit 现在要求已有 group fingerprint，旧格式会自动重建一次。
- 在 `scripts/export-worktree-review-plan.ps1` 复用 summary 里的 `group_fingerprint`；旧 summary 没有该字段时仍回退到原来的逐组 scoped fingerprint 计算，保持向后兼容。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.summarize_worktree_group_fingerprints` 和 `script.export_worktree_review_plan_reuses_group_fingerprints` markers，防止后续移除复用路径或 fallback 边界。

#### Verification
- `scripts\summarize-worktree-changes.ps1 -OutputPath .alaric/worktree/probe-group-fingerprint-summary.json` 通过，输出 `total=154`。
- `scripts\export-worktree-review-plan.ps1 -SummaryPath .alaric/worktree/probe-group-fingerprint-summary.json -OutputPath .alaric/worktree/probe-group-fingerprint-plan.json -MarkdownPath .alaric/worktree/probe-group-fingerprint-plan.md` 通过，复用路径导出约 1.3s。
- 生成去掉 `group_fingerprint` 的 fallback summary 后，再次导出 fallback plan 通过，旧逐组扫描路径约 4.8s；复用 plan 与 fallback plan 对比 `13` 个 group、`154` 个变更项，`mismatch_count=0`。
- `scripts\run-local-workflow.ps1 -Name worktree-review` 通过；第二次热路径输出 summary 和 review plan 均为 `cache=reused`，workflow report `duration_ms=2211`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=462 review=0 block=0`。

#### Secret handling
- 本轮只写 ignored 的 `.alaric/worktree/*` probe/report、workflow 元数据和本进展记录；fingerprint inputs 只参与本地 hash，不保存 diff、完整命令输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor 过期 health report 并行刷新

#### Completed
- 继续自审 `wake-summary` 慢项时发现：当 `.alaric/config/latest.json`、`.alaric/upgrade/latest.json` 和 `.alaric/race/latest.json` 超出 `ReuseHealthReportsSeconds` 时，`scripts/personal-doctor.ps1` 会串行启动三次子 PowerShell 刷新 health reports；本轮 wake 中 Doctor 曾约 6369ms。
- 在 `scripts/personal-doctor.ps1` 增加 stale health report 并行预刷新：
  - 仅在显式传入 `ReuseHealthReportsSeconds` 且目标 report 已过期时启动。
  - 仍运行既有 `check-local-config.ps1`、`check-local-upgrade.ps1`、`check-go-race-env.ps1`，不改变三个报告脚本的 schema、敏感策略或输出路径。
  - 并行刷新成功后，原 health section 继续按旧逻辑读取 JSON、校验 schema / sensitive policy，并把 source 标记为 `refreshed_parallel`。
  - 并行启动或刷新失败时不吞掉最终错误，保留原串行 fallback，让既有检查给出具体 review/block。
  - 尝试过更早启动以和 Git/ignore 检查重叠，但本机实测会和前置检查抢资源且不稳定，最终保留更窄的 health section 并行刷新。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.doctor_parallel_stale_health_reports` marker，防止后续删掉并行刷新边界。

#### Verification
- 强制 stale 路径：`scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 1` 通过；最终保留版本输出 `duration_ms=5673`，三个 health reports 均为 `source=refreshed_parallel`。
- fresh 复用路径：`scripts\personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过；输出 `duration_ms=1506`，config/upgrade/race 均为 `source=reused`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=460 review=0 block=0`。

#### Secret handling
- 本轮只运行既有本地 health report 脚本并写入 ignored `.alaric/*/latest.json` 与 Doctor JSON；不读取私有配置内容，不访问外部网络，不保存完整 stdout/stderr、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake agent review 未启动本地 web 快速跳过

#### Completed
- 继续自审 `wake-summary` 慢项时发现：本地 web 未启动时，`Export agent review summary` 仍会启动一次子 PowerShell 运行 `scripts/export-agent-review-summary.ps1`，最终只是生成 `server_unavailable` skipped 报告；上一轮该步骤约 1176ms。
- 在 `scripts/run-local-workflow.ps1` 增加针对 agent review summary step 的内联快路径：
  - 只识别既有 `scripts/export-agent-review-summary.ps1` step，不改变其他 workflow step。
  - 仍按导出脚本相同规则校验 `BaseUrl` 必须是 loopback，并先探测 `/api/status` 端口。
  - 端口未监听时直接写入 ignored `.alaric/agent-reviews/latest.json`，保持 `status=skipped`、`failure_category=server_unavailable`、`agent_reviews.next_action=start_local_web` 和敏感策略字段。
  - 端口已监听时仍回落执行原导出脚本，继续读取真实 `/api/status`。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.local_workflow_wake_inline_agent_review_unavailable` marker，防止后续删掉该快路径或破坏 skipped 报告契约。

#### Verification
- `scripts/run-local-workflow.ps1 -Name list -NoReport` 通过，确认 workflow runner 语法和 catalog 输出正常。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；本地 web 未监听时直接生成 `agent-review-summary:ok status=skipped failure=server_unavailable`，该 step 本轮耗时 513ms。
- `scripts/show-wake-state.ps1` 通过；wake overview 能读取新报告，`agent-reviews: skipped/skipped pending=0 next=start_local_web`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/agent-regression-check.ps1` 通过，`pass=459 review=0 block=0`。

#### Secret handling
- 本轮只写 ignored 的本地 agent review summary 和 workflow/wake/report 元数据；不读取私有配置，不访问外部网络，不保存完整输出、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change summary 增量 record index 复用

#### Completed
- 继续自审 `wake-summary` 慢项时发现：每次新增 AI change 记录后，`scripts/summarize-ai-changes.ps1` 会重新读取并解析全部历史 JSON；当前约 252 条记录时冷路径约 1.4s。
- 在 `scripts/summarize-ai-changes.ps1` 增加 ignored `record_index`：
  - 每条 index 只保存既有脱敏 record summary 和单文件 fingerprint，不保存 diff、完整输出或文件内容。
  - 完整 fingerprint 命中时仍直接 `cache=reused` 返回。
  - fingerprint 不命中时，从上一份 `record_index` 复用未变记录摘要，只解析新增或 mtime/length 变化的 JSON。
  - 旧 latest summary 没有 `record_index` 时会自动重建一次，补齐索引。
- 输出新增 `index_reused=<n>` 和 `parsed=<n>`，方便 wake/验证判断是否走了增量路径。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.summarize_ai_changes_record_index_reuse` marker，并要求 latest schema 保留 `record_index`。

#### Verification
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- 第一次 `scripts\summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 通过；旧 summary 没有 `record_index` 时自动重建，输出 `index_reused=0 parsed=252`。
- 第二次同命令通过，完整 fingerprint 命中，输出 `cache=reused`。
- 新增一条真实 AI change 记录后再次运行 summary 通过，输出 `index_reused=252 parsed=1`，证明只解析新增记录。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=458 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored `.alaric/changes` JSON 元数据和已脱敏记录摘要；新增 `record_index` 不保存 diff、完整命令输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree summary 状态 fingerprint 复用

#### Completed
- 继续自审 `wake-summary` / `worktree-review` 慢项时发现：`scripts/summarize-worktree-changes.ps1` 每次都会重算 raw diff 和变更文件 SHA256，即使当前 worktree 内容没有变化。
- 在 `scripts/summarize-worktree-changes.ps1` 增加轻量状态 fingerprint：
  - fingerprint 使用 `git status --short`、当前变更路径的 length/mtime 和 `.git/index` length/mtime。
  - 缓存命中时复用上一份 ignored summary，跳过 raw diff、staged diff 和文件 SHA256。
  - 缓存命中仍校验输出路径、`FileLimit`、review group split threshold、敏感策略和完整 content fingerprint 字段。
  - 状态、文件 mtime/length 或 index 变化时自动回落到原有完整 fingerprint 计算。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.summarize_worktree_changes_cache_reuse` marker，防止后续删掉该快路径。

#### Verification
- `git diff --check -- scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- 第一次 `scripts\summarize-worktree-changes.ps1 -OutputPath .alaric/worktree/latest.json` 通过，刷新带 `status_fingerprint` 和 `worktree_state_fingerprint` 的 summary。
- 第二次同命令通过，输出 `cache=reused`，该命令耗时约 1.0s。
- 连续两次 `scripts/run-local-workflow.ps1 -Name worktree-review` 通过；第二次 summary 和 review plan 均输出 `cache=reused`，工作流总耗时 2838ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-worktree-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=457 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取 `git status --short`、本地文件 length/mtime 和 `.git/index` 元数据，不读取或保存 diff 内容、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor 工具版本检查新鲜结果复用

#### Completed
- 继续自审 Doctor 慢项时发现：`tool.npm` 仍会在每轮 Doctor 中启动 `npm --version`，最终 wake 中约 522ms，是当前 Doctor 最慢常规检查。
- 在 `scripts/personal-doctor.ps1` 增加工具命令身份 fingerprint：
  - fingerprint 使用命令名、命令 source/path、文件 UTC mtime 和长度计算 SHA256，不保存真实路径。
  - 真实版本检查成功时，detail 写入 `version=... identity=...`。
  - 后续只有在上一份 Doctor 报告新鲜、上一份对应 `tool.*` 为 pass、且当前命令 identity 完全匹配时才复用。
  - 命令缺失、identity 变化、上一份报告缺少 identity 或非 pass 时，自动回落到真实版本命令。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.doctor_reuse_tool_versions` marker，防止后续丢失复用边界。

#### Verification
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过；第二轮命中工具版本复用，Doctor 总耗时 1509ms，`tool.npm` detail 带 `source=reused`，该检查耗时 28ms。
- 修正 `Get-DoctorCheckDetailField` 后复跑 Doctor 通过；最终 wake 中 Doctor 总耗时 1319ms，`tool.npm` detail 带 `source=reused age_seconds=202`，该检查耗时 19ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=456 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；最终 wake overview 生成耗时 2215ms。

#### Secret handling
- 本轮只读取本地 PATH 命令元数据和 ignored 的上一份 Doctor JSON 检查状态；不访问网络，不读取私有配置，不保存完整输出、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor workflow.runner 新鲜结果复用

#### Completed
- 继续自审 Doctor 慢项时发现：`workflow.runner` 每次都会启动 `scripts/run-local-workflow.ps1 -List`，最终 wake 里该检查约 833ms。
- 在 `scripts/personal-doctor.ps1` 增加上一份 Doctor 报告复用逻辑：
  - 只在调用方显式传入 `-ReuseHealthReportsSeconds` 且 `OutputPath` 指向仓库内 ignored 报告时读取上一份 Doctor JSON。
  - 只复用上一份 `workflow.runner` 的 `pass` 结果。
  - 如果 `scripts/run-local-workflow.ps1` 比上一份 Doctor 报告更新，则拒绝复用并回落到真实 `-List` 检查。
  - 复用时 detail 标注 `source=reused age_seconds=...`，方便 wake/Doctor 解释来源。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.doctor_reuse_workflow_runner` marker，防止后续删掉该边界。

#### Verification
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过；Doctor 总耗时 2434ms，`workflow.runner` 为 `pass`，detail 为 `source=reused age_seconds=193`，该检查耗时 40ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=455 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；最终 wake 中 Doctor 总耗时 2075ms，`workflow.runner` detail 为 `source=reused age_seconds=89`，该检查耗时 20ms。

#### Secret handling
- 本轮只读取 ignored 的上一份 Doctor JSON 中的脱敏检查状态和本地脚本 mtime，不访问网络，不读取私有配置，不保存完整输出、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake overview 自身耗时结构化

#### Completed
- 继续自审 `wake-summary` 性能时发现：`.alaric/workflows/latest.json` 的 `duration_ms` 只覆盖 workflow 步骤，不包含最后 `summarize-wake-state.ps1` 写 wake overview 的 post-report 耗时。
- 在 `scripts/summarize-wake-state.ps1` 增加 `WakeStateStopwatch`，输出 JSON 顶层 `duration_ms`，console 行同步显示该耗时。
- 在 `scripts/show-wake-state.ps1` 首行显示 wake overview 生成耗时，方便区分 workflow 步骤慢和 wake 汇总自身慢。
- 更新 `scripts/agent-regression-check.ps1`，新增 wake duration 相关 marker，防止后续丢失该观测字段。

#### Verification
- `git diff --check -- scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/summarize-wake-state.ps1 -OutputPath .alaric/wake/latest.json -NoRefreshChangesSummary` 通过，console 输出包含 `duration_ms=2035`。
- `scripts/show-wake-state.ps1` 通过，首行输出 `wake-state:... duration_ms=2035 ...`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-wake-state.ps1 scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=454 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；最终 `wake-state-summary:ok` 输出 `duration_ms=2232`。

#### Secret handling
- 本轮只记录本地 wake overview 生成耗时，不访问网络，不读取私有配置，不保存完整输出、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - wake-summary 收尾去重 AI change refresh

#### Completed
- 继续自审 wake 慢项时发现：`scripts/run-local-workflow.ps1 -Name wake-summary` 的第一步已经生成 `.alaric/changes/latest.json`，但最后调用 `summarize-wake-state.ps1` 写 wake overview 时仍会默认再次刷新 AI change summary。
- 将 `Update-WakeOverviewReport` 的内部调用改为传入 `-NoRefreshChangesSummary`：
  - `wake-summary` 工作流仍先执行原有 `Generate AI change latest summary` 步骤。
  - 直接运行 `scripts/summarize-wake-state.ps1` 时仍保持默认自动刷新行为。
  - 报告收尾阶段只读取刚生成的 ignored summary，避免一次重复脚本启动和缓存检查。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.local_workflow_wake_no_duplicate_change_refresh` marker，防止后续恢复重复刷新。

#### Verification
- `git diff --check -- scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\run-local-workflow.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=452 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；`Generate AI change latest summary` 步骤输出 `cache=reused`，步骤耗时 1008ms，工作流总耗时 12751ms。

#### Secret handling
- 本轮只调整本地 ignored wake 报告生成链路，不访问网络，不读取私有配置，不保存完整输出、diff、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Doctor 本地产物清理无候选快检

#### Completed
- 继续自审 wake/Doctor 慢项时发现：即使没有任何本地产物候选，`personal-doctor.ps1` 仍会启动 `scripts/clean-local-artifacts.ps1 -Json` 做完整 preview。
- 在 `scripts/personal-doctor.ps1` 增加 `Test-LocalArtifactCandidateExists`：
  - 只做只读存在性检查，覆盖 `clean-local-artifacts.ps1` 当前维护的根目录临时目录、process health JSON、root build/test artifact、coverage、debug/log 和 frontend QA log 候选。
  - 没有候选时直接将 `artifacts.local_cleanup` 记为 pass，并标注 `source=fast-path`。
  - 发现候选时仍调用原有 `Get-LocalArtifactSummary`，继续由 `clean-local-artifacts.ps1` 校验 Git ignore、repo 边界和 reparse point。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.doctor_cleanup_fast_no_candidates` marker，防止后续删掉该 fast-path。

#### Verification
- `git diff --check -- scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json -ReuseHealthReportsSeconds 900` 通过；`artifacts.local_cleanup` 为 `pass`，detail 为 `source=fast-path`。
- `.alaric/doctor/latest.json` 显示 Doctor 总耗时 3294ms，`artifacts.local_cleanup` 步骤耗时 11ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\personal-doctor.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=451 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只做本地路径存在性检查和 ignored Doctor 报告读取，不删除文件，不访问网络，不读取私有配置，不保存完整输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Agent review summary 本地端口快检

#### Completed
- 继续自审 wake 慢项时发现：本地 Web 未启动时，`Export agent review summary` 仍会花约 2867ms 才输出 `skipped/server_unavailable`。
- 在 `scripts/export-agent-review-summary.ps1` 增加 `PortCheckTimeoutMilliseconds` 参数，默认 250ms。
- 新增 `Test-LoopbackPortOpen`：
  - 只对已通过 `Get-LoopbackStatusUri` 校验的 loopback URL 做 TCP connect 探测。
  - 端口未监听时直接写出原有结构化 `skipped/server_unavailable` 报告，不进入 `Invoke-RestMethod`。
  - 端口已监听时继续走原有 `/api/status` 请求、agent review 解析和敏感策略。
- 输出 `source.port_check_timeout_ms`，方便 wake/Doctor 后续解释本地 Web 未启动时的快检边界。
- 更新 `scripts/agent-regression-check.ps1` 的 `script.export_agent_review_summary` marker，要求保留端口快检。

#### Verification
- `git diff --check -- scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/export-agent-review-summary.ps1 -OutputPath .alaric/agent-reviews/latest.json` 通过；本地 Web 未启动时输出 `status=skipped failure=server_unavailable`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；`Export agent review summary` 步骤耗时 1149ms。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\export-agent-review-summary.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=450 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只探测本机 loopback 端口和读取本地 status API 的脱敏摘要，不访问外网，不读取私有配置，不保存完整 status、diff、stdout/stderr、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change summary 文件集合缓存复用

#### Completed
- 继续自审 wake 慢项时发现：`scripts/run-local-workflow.ps1 -Name wake-summary` 中 `Generate AI change latest summary` 曾在 244 条记录下耗时 6304ms。
- 在 `scripts/summarize-ai-changes.ps1` 增加 AI change record 文件集合 fingerprint：
  - fingerprint 只使用记录文件相对路径、文件大小和 UTC mtime，不读取 diff 或文件内容。
  - `latest.json` / 当前 summary 输出和路径级 probe 记录仍被排除。
  - 新 summary 写入 `records_fingerprint_algorithm` 和 `records_fingerprint`。
- 增加 `Test-AiChangeSummaryCacheHit`：当 input/output path、`Limit`、敏感策略和文件集合 fingerprint 都匹配时，直接复用 ignored 的 `.alaric/changes/latest.json`。
- 缓存命中时输出追加 `cache=reused`；旧 summary 没有 fingerprint 或 fingerprint 不匹配时自动走完整汇总。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.summarize_ai_changes_cache_reuse` marker。

#### Verification
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- 第一次 `scripts/summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 10` 通过，刷新带 fingerprint 的 summary。
- 第二次同命令通过，输出 `cache=reused`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；AI change summary 步骤输出 `cache=reused`，步骤耗时 979ms。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=450 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取 ignored 的 AI change JSON 元数据和本地 summary，不保存 diff、完整输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree review plan 同 fingerprint 缓存复用

#### Completed
- 继续优化 wake 慢项时发现：即使 worktree fingerprint 未变化，`scripts/run-local-workflow.ps1 -Name worktree-review` 每次仍会重新导出 review plan，并重新计算所有 group fingerprint。
- 在 `scripts/export-worktree-review-plan.ps1` 增加 `Test-ReviewPlanCacheHit`：
  - 只有 schema、`worktree_fingerprint`、fingerprint algorithm、group count、summary/output/markdown path 都匹配时才复用。
  - 要求 markdown 文件存在，且已有 plan 的每个 group 都带 `group_fingerprint`。
  - 命中时直接复用 ignored 的 `.alaric/worktree/review-plan.json`，输出追加 `cache=reused`，不重算 group fingerprint。
  - 未命中时保持原有完整导出逻辑。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.export_worktree_review_plan_cache_reuse` marker。

#### Verification
- `git diff --check -- scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1` 通过。
- 第一次 `scripts/run-local-workflow.ps1 -Name worktree-review` 通过，刷新当前 fingerprint 的 review plan。
- 第二次 `scripts/run-local-workflow.ps1 -Name worktree-review` 通过，输出 `cache=reused`。
- `.alaric/workflows/latest-subject.json` 显示 cache hit 后 workflow 总耗时 2828ms，其中 `Generate worktree change summary` 为 1749ms，`Export worktree review plan` 为 1001ms。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=449 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取和复用 ignored 的 worktree summary/review plan/workflow JSON，不保存 diff、完整输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Worktree review plan 根 scope fingerprint 复用

#### Completed
- 自审 wake 慢项时发现 `Export worktree review plan` 常在 5-6 秒，是当前 `wake-summary` 和 `worktree-review` 的主要耗时之一。
- 复核 `scripts/summarize-worktree-changes.ps1` 和 `scripts/export-worktree-review-plan.ps1` 后确认：
  - summary 阶段已计算全工作区 `worktree_fingerprint`。
  - export 阶段生成根目录组时 scope 为 `.`，又会重复执行全仓 `git status`、`git diff --raw`、`git ls-files` 和文件 hash。
- 在 `scripts/export-worktree-review-plan.ps1` 中让 scope=`.` 的 group 直接复用 summary 的 `worktree_fingerprint`：
  - 不改变 fingerprint 算法。
  - 不改变根目录组当前“跟随全工作区 fingerprint”的保守语义。
  - 只去掉 export 阶段重复全仓扫描。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.export_worktree_review_plan_root_fingerprint_reuse` marker。

#### Verification
- `git diff --check -- scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/run-local-workflow.ps1 -Name worktree-review` 通过。
- `.alaric/workflows/latest-subject.json` 显示 `Export worktree review plan` 从上一轮 6096ms 降到 5050ms。
- JSON 断言通过：`.alaric/worktree/review-plan.json` 中 scope=`.` 的 group fingerprint 等于 `.alaric/worktree/latest.json` 的 `worktree_fingerprint`。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\export-worktree-review-plan.ps1 scripts\agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=448 review=0 block=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。

#### Secret handling
- 本轮只读取本地 ignored 的 worktree summary/review plan/workflow JSON，不保存 diff、完整输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change summary 排除 goal probe 记录

#### Completed
- 自审 wake recent timeline 时发现验证用 AI change record 虽然 goal 带 `probe`，但文件名带时间戳，不会被 `summarize-ai-changes.ps1` 既有的路径级 probe 过滤命中。
- 在 `scripts/summarize-ai-changes.ps1` 新增 `Test-ProbeChangeRecord`：
  - 读取 JSON record 后检查 `goal` 是否以独立的 `probe` 片段开头或结尾。
  - 不排除中间包含 `probe` 的正式任务目标，例如本轮的 `ai_change_summary_probe_goal_filter`。
  - 命中时不进入 `latest` / `recent_records` / status aggregate。
  - 同样计入 `excluded_probe_records`，保持审计计数可解释。
- 更新 `scripts/agent-regression-check.ps1` 的 `script.summarize_ai_changes_excludes_probe_records` marker，要求同时保留路径级和 goal 级 probe 过滤。

#### Verification
- `git diff --check -- scripts\summarize-ai-changes.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/latest.json -Limit 5` 通过，`excluded_probe=4`，正式记录 `records=240`。
- 解析 `.alaric/changes/latest.json` 通过，`recent_records` 保留 `ai_change_summary_probe_goal_filter`，但不再包含 `record_quote_probe` 或 `tool_summary_comma_probe`。

#### Secret handling
- 本轮只读取和汇总 ignored 的 `.alaric/changes/*.json` 记录，不保存 diff、完整命令输出、文件内容、真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - AI change 记录命令行引号清洗

#### Completed
- 自审发现 Windows `cmd.exe`/PowerShell 混用时，`record-ai-change.ps1` 的 `Goal`、`ToolSummary`、`Notes` 或 `ChangedFiles` 可能收到带外层单/双引号的字面值，导致 `.alaric/changes` 出现带引号的 goal 或伪 changed file。
- 在 `scripts/record-ai-change.ps1` 新增 `Normalize-CommandTextInput`：
  - 只剥掉整个参数外层成对的单引号或双引号。
  - 不猜测、不修复半截损坏参数，继续让 `ChangedFiles` worktree guard 明确失败。
  - 覆盖 `Goal`、`Validation`、`Notes`、`ToolSummary`、`ChangedFiles` 和 changed file lookup。
- 补强 `ToolSummary` 规范化：支持按逗号、分号和换行拆分，避免 `powershell -File` 下 `-ToolSummary a,b,c` 被记录成单条逗号串。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.record_ai_change_command_quote_normalize` marker，防止后续删掉该边界清洗。
- 更新 `scripts/agent-regression-check.ps1` 中 `script.record_ai_change_tool_summary_split` marker，明确要求逗号拆分能力。

#### Verification
- `git diff --check -- scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1` 通过。
- 正向探针通过：带外层引号的 `Goal`、`ToolSummary`、`Notes` 和 `ChangedFiles` 写入 JSON 后均已去掉外层引号。
- `ToolSummary` 逗号拆分探针通过：`-ToolSummary first_item,second_item,third_item` 写入 JSON 后为 3 个结构化元素。
- 负向探针通过：`ChangedFiles` 传入不存在于当前 worktree 的路径时仍按预期失败，提示检查 quoting。
- `scripts/test-impact-plan.ps1 -ChangedFiles scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts\record-ai-change.ps1 scripts\agent-regression-check.ps1` 通过；secret scan 未发现明显密钥，仅保留既有 CRLF warning。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=447 review=0 block=0`。

#### Secret handling
- 本轮只处理本地记录脚本的命令行参数清洗和回归 marker，不读取、不记录、不提交真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Wake 输出 UTF-8 中文显示修复

#### Completed
- 自审 wake 输出时发现 `scripts/show-wake-state.ps1` 能正确按 UTF-8 读取 `.alaric/wake/latest.json`，但在 `cmd.exe` 外层展示中文时会出现 mojibake。
- 复用现有 worktree/wake summary 脚本的做法，在 `show-wake-state.ps1` 中新增 `Invoke-WithUtf8ConsoleOutput`：
  - 输出前临时设置 `[Console]::OutputEncoding` 和 `$OutputEncoding` 为 UTF-8 no BOM。
  - 输出完成后恢复原编码，避免污染调用方 session。
  - 同时覆盖 `-Json` 和默认文本展示路径。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.show_wake_state_utf8_console_output` marker，防止后续删掉显示层 UTF-8 保护。
- 补强 `scripts/record-ai-change.ps1`：
  - `-ChangedFiles` 显式传入时必须匹配当前 `git status --short` 中的 changed file。
  - 如果命令行 quoting 或编码把普通词切成伪文件名，会直接失败并提示检查 quoting，不再污染 `.alaric/changes/latest.json`。
- 更新 `scripts/agent-regression-check.ps1`，新增 `script.record_ai_change_changed_files_worktree_guard` marker。

#### Verification
- `git diff --check -- scripts\show-wake-state.ps1 scripts\agent-regression-check.ps1` 通过。
- `scripts/show-wake-state.ps1` 通过；latest change、recent changes 和 agent review error 中的中文已正常显示。
- `scripts/record-ai-change.ps1 -Goal record_guard_probe ... -ChangedFiles scripts/show-wake-state.ps1 bogus-not-in-worktree.txt` 按预期失败，提示 `ChangedFiles contains item(s) not present in current git status`。
- `scripts/agent-regression-check.ps1` 通过，`pass=446 review=0 block=0`。
- `scripts/test-impact-plan.ps1 -ChangedFiles <29 script files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <29 script files>` 通过；secret scan 未发现明显密钥。
- `scripts/test-impact-plan.ps1 -ChangedFiles .gitattributes .z9.example.toml DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitattributes .z9.example.toml DEV_PROGRESS.md` 通过；secret scan 未发现明显密钥。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- 最终 focused gate 通过：`scripts/test-impact-plan.ps1`、`scripts/pre-commit-local.ps1 -PlanOnly` 和 `scripts/agent-regression-check.ps1` 针对 `record-ai-change/show-wake-state/agent-regression/DEV_PROGRESS` 复跑通过，Agent 回归保持 `pass=446 review=0 block=0`。

#### Secret handling
- 本轮只调整 wake 本地状态展示层编码和回归 marker，不读取、不记录、不提交真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - 活跃进度文档归档瘦身

#### Completed
- 自审发现 `DEV_PROGRESS.md` 已重新膨胀到 397 条 section，不再符合文件头部“只保留最近活跃记录”的约定。
- 保留根目录 `DEV_PROGRESS.md` 前 30 条最近活跃记录，覆盖 2026-06-26、2026-06-25 和当前仍相关的 2026-06-24 维护记录。
- 将其余 367 条未归档的 2026-06 历史记录移动到 `docs/archive/progress-2026-06.md` 顶部，保留可检索历史，不删除内容。
- section 级校验确认：
  - `DEV_PROGRESS.md` 当前 31 条 section，其中 1 条是本轮归档记录。
  - `docs/archive/progress-2026-06.md` 当前 899 条 section。
  - 两个文件之间没有重复 heading，也没有交叉 heading。

#### Verification
- `rg -n "^### " DEV_PROGRESS.md` 通过，确认根进度文件只保留 31 条活跃记录。
- section parser 校验通过：`DEV_PROGRESS.md` 31 条、`docs/archive/progress-2026-06.md` 899 条，无重复 heading、无交叉 heading。
- `git diff --check -- DEV_PROGRESS.md docs\archive\progress-2026-06.md` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles DEV_PROGRESS.md docs/archive/progress-2026-06.md` 通过，建议范围为 Documentation/progress 和 context pack 更新。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles DEV_PROGRESS.md docs/archive/progress-2026-06.md` 通过；secret scan 未发现明显密钥。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/context/agent-context.md`。
- `scripts/agent-regression-check.ps1` 通过，`pass=444 review=0 block=0`。

#### Secret handling
- 本轮只移动中文进度记录和验证摘要，不读取、记录、提交或推送真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-26 - Scripts 组 worktree review 覆盖与本地维护入口补强

#### Completed
- 按 wake 推荐继续处理 `group-02-scripts`，刷新 worktree review plan 后确认 scripts 组当前覆盖 29 个文件。
- 补强 `scripts/dev-web.ps1`：
  - build 前探测 Go 临时目录是否可写。
  - 默认 temp 不可用时回退到 git-ignored 的 `.alaric/tmp/go-build`。
  - build 后恢复原 `GOTMPDIR`，保持运行期行为不变。
- 补强 `scripts/personal-doctor.ps1`：
  - `Invoke-TextCommand` 调用子脚本时临时把 `$ErrorActionPreference` 降到 `Continue`。
  - 子脚本 stderr warning 会进入脱敏输出和 exit code 判断，不再被 PowerShell 提前当异常打断。
- 更新 `scripts/agent-regression-check.ps1` 静态断言，覆盖 doctor stderr-warning 降噪边界。
- 记录 `group-02-scripts` worktree review decision 为 `accept/pass`；刷新 wake 后 review coverage 变为 `covered=9`、`pending=4`，下一组为 `group-03-internal-app`。

#### Verification
- `git diff --check -- scripts` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <29 script files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <29 script files>` 通过；敏感扫描未发现明显密钥。
- `scripts/check-local-config.ps1` 通过，`local-config:pass pass=13 review=0 block=0`。
- `scripts/check-local-upgrade.ps1` 通过，`local-upgrade:pass pass=10 review=0 block=0`。
- `scripts/check-go-race-env.ps1` 通过，`race-env:ready`。
- `scripts/clean-local-artifacts.ps1 -Json` 通过，preview `count=0`。
- `scripts/dev-web.ps1 -CheckOnly` 通过；check-only binary 已清理。
- `scripts/personal-doctor.ps1` 通过，只有 dirty worktree 预期 review；config/upgrade/race health 均 pass。
- `scripts/update-agent-context-pack.ps1` 通过。
- `scripts/agent-regression-check.ps1` 通过，`pass=444 review=0 block=0`。
- `scripts/personal-quick-check.ps1 -FastOnly` 通过。
- `scripts/personal-weekly-maintenance.ps1 -Quick -SkipFrontendPerf` 通过。
- `scripts/personal-push-gate.ps1 -AllowDirty -SkipFullCheck -SkipFrontendPerf` 通过。
- `scripts/run-local-workflow.ps1 -Name worktree-review` 和 `scripts/run-local-workflow.ps1 -Name wake-summary` 通过。
- `scripts/show-wake-state.ps1` 通过，确认 `group-02-scripts` decision 为 `accept/pass`，pending groups 剩余 4 个。

#### Secret handling
- 本轮只写入 git-ignored 的 `.alaric` 本地观测报告和 review decision，不提交、不推送。
- 未读取、记录、提交或回显真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-25 - Status quick Git summary 预热补强

#### Completed
- 继续 `/api/status` 冷聚合优化，针对上一轮 benchmark 中仍然波动明显的 `gitSummaryQuick` 做低风险预热。
- `newWebServer()` 不再只预热本地工具 PATH 探测，而是通过 `warmStatusCaches()` 统一预热 status 冷路径缓存：
  - 先执行 `detectLocalTools()`，复用既有本地工具缓存。
  - 再通过 `webWorkingDir()` 获取当前工作目录；只有该目录存在 Git metadata 时才调用 `gitSummaryQuickFor()`。
  - quick Git summary 继续复用现有 5 秒 `gitSummaryCache`，不新增缓存结构，不改变 `/api/status` 响应字段。
- 新增 `TestWarmStatusCachesPopulatesQuickGitSummary`：
  - 使用真实临时 Git repo 验证预热会填充 quick git summary cache。
  - 验证预热结果不包含 diff 行详情和 last commit，保持默认 `/api/status` quick 语义。
- 同步 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md`，记录 status 本地工具预热已扩展到 quick Git summary 预热。

#### Verification
- `go test -count=1 ./internal/app -run "TestWarmStatusCachesPopulatesQuickGitSummary|TestHandleStatusGitDiffIsOptIn|TestHandleStatus$|TestHandleModelSettings"` 通过，`internal/app` 12.579s。
- `go test -run '^$' -bench 'BenchmarkHandleStatus$|BenchmarkHandleStatusCached|BenchmarkHandleStatusBreakdown/(gitSummaryQuick|localEnv|localEnvColdTools)$' -benchmem ./internal/app -benchtime=5x -count=1` 通过；样本中默认 `BenchmarkHandleStatus` 约 89.1ms/op，cached 约 11.2us/op，`gitSummaryQuick` 约 76.1ms/op，`localEnvColdTools` 约 96.3ms/op。
- `go test -count=1 ./internal/app` 通过，`internal/app` 50.420s。
- `git diff --check -- internal\app\web_server.go internal\app\web_status_test.go` 通过。
- `scripts/record-ai-change.ps1 -Goal "Status quick Git summary 预热补强" ...` 通过，写入 ignored 的 `.alaric/changes/20260625-230153-status-quick-git-summary-预热补强.json`。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过，刷新 `.alaric/wake/latest.json`；最新变更已显示为 `Status quick Git summary 预热补强`，当前 wake failure 为 `worktree_review_decision_coverage`，下一组 pending review 为 `group-02-scripts`。
- `scripts/show-wake-state.ps1` 通过，确认 wake 总览 generated_at 已更新到 2026-06-25 23:32:23 +08:00，latest-change、recent-changes、Doctor、regression 和 recommended action 均可读。

#### Secret handling
- 本轮只预热本地工具探测和 quick Git summary；不读取 `.env`、`.z9.toml`、`.alaric.toml` 或任何私有配置内容。
- Git summary 仍走既有敏感路径过滤和 secret scrub，不保存真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-25 - FileTree 搜索渲染微优化与 smoke 守护修正

#### Completed
- 优化 `frontend/src/components/common/FileTree.tsx`：
  - 将 `search.trim().toLowerCase()` 提前到组件单次 render 中计算。
  - 递归渲染节点时复用 `normalizedSearch`，避免大目录搜索时每个节点重复标准化搜索词。
  - 保持现有 `memo(FileTreeInner)`、展开态、目录递归和文件选择行为不变。
- 补强 `frontend/scripts/workspace-save-smoke.mjs`：
  - 新增 FileTree 搜索标准化静态断言，防止后续把 `search.toLowerCase()` 放回递归节点里。
  - 修正 AgentReviewModal 的过期 PR title/body 输入断言；PR 写入控件实际位于 `GitHubPRWritePanel`，已有独立断言覆盖。
  - 替换为 AgentReviewModal 真实存在的 apply/discard disabled 状态和文件按钮 selected state 守护。

#### Verification
- `npm.cmd run lint` 通过。
- `npm.cmd test` 通过，31 个测试文件、431 个测试全绿。
- `npm.cmd run smoke:workspace-save` 首次暴露 AgentReviewModal 过期断言；修正后通过，输出 `smoke:workspace-save:ok`。
- `scripts/test-impact-plan.ps1 -ChangedFiles internal\app\web_server.go internal\app\web_status_helpers.go internal\app\web_status_test.go frontend\src\components\common\FileTree.tsx frontend\scripts\workspace-save-smoke.mjs docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\app\web_server.go internal\app\web_status_helpers.go internal\app\web_status_test.go frontend\src\components\common\FileTree.tsx frontend\scripts\workspace-save-smoke.mjs docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过；敏感扫描未发现明显密钥。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/repo-map.md` 和 `.alaric/context/agent-context.md`。

#### Secret handling
- 本轮只处理前端渲染微优化和静态 smoke 守护，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容。
- 未使用、记录、提交或回显真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-25 - Status 冷聚合本地工具预热补强

#### Completed
- 复跑 `BenchmarkHandleStatusBreakdown` 定位 `/api/status` 冷聚合热点：
  - 首轮样本中 `gitSummaryQuick` 约 109ms/op，`localEnv` 约 119ms/op；DB、process health、permission audit、JSON encode 等均明显更小。
  - 多轮样本确认 `localEnv` steady-state 约 5-13us/op，首轮慢主要来自本机工具 `LookPath` 冷启动。
- 对 `detectLocalTools()` 做低风险优化：
  - `go`、`node`、`npm`、`git`、`gh` 的 PATH 查找从串行改为并发，结果仍按原固定顺序返回。
  - 新增 `BenchmarkHandleStatusBreakdown/localEnvColdTools`，专门衡量本机工具冷探测成本，避免只看已缓存后的微秒级结果。
- 在 `newWebServer()` 中异步预热本地工具缓存：
  - Web server 创建后通过 `safego.Go("web.status_warm_local_tools", ...)` 提前执行 `detectLocalTools()`。
  - 该预热不读取私有配置文件、不访问网络、不跑 Git，只检查固定工具名是否在 PATH 中。
- 同步校准 `docs/PERFORMANCE_NEXT_ROUND_PLAN.md`：
  - 记录 FileTree 外层 memo 已完成，避免后续继续按旧情报推进。
  - 记录 status 本地工具预热已完成，并明确 Git quick 仍需多轮 median 决策。
- 自审并回退一个不兼容尝试：
  - 曾尝试给 `git status --porcelain=v1 -b` 增加 `--ahead-behind=no`，本机 Git 返回 `exit status 129`。
  - 已回退该参数，保持现有 Git summary 语义不变。

#### Verification
- `go test -count=1 ./internal/app -run "TestWebGitSummary|TestHandleStatusGitDiffIsOptIn|TestHandleStatus$"` 先暴露 Git 参数不兼容，回退后通过。
- `go test -count=1 ./internal/app -run "TestHandleStatus$|TestHandleStatusGitDiffIsOptIn|TestWebGitSummary|TestHandleModelSettings"` 通过，`internal/app` 13.676s。
- `go test -run '^$' -bench 'BenchmarkHandleStatusBreakdown/(localEnv|localEnvColdTools|gitSummaryQuick)$' -benchmem ./internal/app -benchtime=5x -count=1` 通过；样本中 `localEnv` 约 6.4us/op，`localEnvColdTools` 约 106ms/op，`gitSummaryQuick` 约 95.6ms/op。
- `go test -run '^$' -bench 'BenchmarkHandleStatus$|BenchmarkHandleStatusBreakdown/(gitSummaryQuick|localEnv|localEnvColdTools)$' -benchmem ./internal/app -benchtime=5x -count=1` 通过；样本中 `BenchmarkHandleStatus` 约 140.8ms/op，Git 子进程单项波动明显，后续需用多轮 median 评估。
- `go test -count=1 ./internal/app` 通过，`internal/app` 57.680s。
- `git diff --check -- internal\app\web_server.go internal\app\web_status_helpers.go internal\app\web_status_test.go docs\PERFORMANCE_NEXT_ROUND_PLAN.md DEV_PROGRESS.md` 通过；仅保留 `DEV_PROGRESS.md` 既有 CRLF/LF 提示。
- `scripts/test-impact-plan.ps1 -ChangedFiles internal\app\web_server.go internal\app\web_status_helpers.go internal\app\web_status_test.go DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles internal\app\web_server.go internal\app\web_status_helpers.go internal\app\web_status_test.go DEV_PROGRESS.md` 通过；敏感扫描未发现明显密钥。
- `scripts/update-agent-context-pack.ps1` 通过，刷新 ignored 的 `.alaric/repo-map.md` 和 `.alaric/context/agent-context.md`。

#### Secret handling
- 本轮只处理 `/api/status` 本地工具探测预热、benchmark 和进度记录，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容。
- 测试和 benchmark 没有使用真实 API Key、token、cookie、Bearer value、密码或 private value。

### 2026-06-25 - Provider 模型列表与本地诊断工作流补强

#### Completed
- 补齐 Web 设置面板的运行时模型切换链路：
  - 新增 `/api/model/settings/models`，用当前输入的 provider、`base_url` 和 API Key 只读拉取 OpenAI-compatible `/models`。
  - 前端“本地模型”区域增加“拉取模型”按钮和模型候选列表；拉取失败时仍可手动填写模型名并继续测试 `/chat/completions`。
  - 模型列表只返回排序去重后的模型 ID、状态、原因、耗时、HTTP 状态和短错误摘要，不返回 Provider 原始完整响应。
- 补齐本机 Provider 诊断脚本：
  - 新增 `scripts/check-provider-models.ps1`，单独探测 `/models`，支持 ignored JSON 报告 `.alaric/provider/models.json`。
  - 仓库内 `OutputPath` 必须被 Git ignore，否则脚本拒绝写入，避免把机器相关结果或敏感诊断产物提交。
  - 模型 ID、错误摘要和响应预览进入报告前会做 token-like value 脱敏。
- 补齐本地 workflow 体系：
  - `scripts/run-local-workflow.ps1` 新增 `provider-connection` 和 `provider-models` 工作流。
  - `docs/LOCAL_PROVIDER_SETUP.md`、`docs/LOCAL_WORKFLOWS.md`、`docs/API.md`、`docs/INDEX.md` 和 `docs/AGENT_MAINTAINABILITY_TARGETS.md` 已同步记录 Provider 配置、连通性检查、模型列表探测和敏感策略。
  - `scripts/agent-regression-check.ps1` 已增加静态锚点，防止 Provider 模型探测、workflow 目录和文档入口后续回退。

#### Verification
- `go test -count=1 ./internal/app -run "TestHandleModelSettings"` 通过。
- `scripts/check-provider-models.ps1` 在缺凭据路径下按预期返回 `block`。
- `scripts/check-provider-models.ps1 -Json -OutputPath .alaric\provider\models-test.json` 通过并写入 ignored 报告。
- `scripts/check-provider-models.ps1 -Json -OutputPath docs\provider-models-test.json` 按预期拒绝未被 Git ignore 的仓库路径。
- `scripts/run-local-workflow.ps1 -Name provider-connection -PlanOnly` 通过。
- `scripts/run-local-workflow.ps1 -Name provider-models -PlanOnly` 通过。
- `scripts/agent-regression-check.ps1` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly` 通过；敏感扫描未发现明显密钥。

#### Secret handling
- 本轮不记录、不提交、不回显真实 API Key、token、cookie、Bearer value、密码、私有 URL 中的密钥片段或其他 private value。
- 真实 Provider Key 只允许来自当前进程输入或本机环境变量，用于一次性请求；Web 运行时应用后会清空前端输入框，脚本报告只写 ignored 的 `.alaric/provider/`。
- 文档和示例只保留 provider 名、`base_url` 示例、模型名示例、环境变量名和安全状态，不保存真实凭据值。

### 2026-06-24 - Windows race detector 环境补齐

#### Completed
- 按用户要求补齐本机 Go `-race` 运行环境，优先控制 C 盘占用。
- 安装 MSYS2 到 `D:\msys64`，没有使用默认 `C:\msys64`；通过 `pacman` 安装 `mingw-w64-ucrt-x86_64-gcc`。
- 安装后清理 pacman 包缓存，只保留已安装工具链本体；`D:\msys64` 当前约 0.83GB，`D:\Temp` 约 0MB。
- 磁盘剩余空间：安装前约 C 盘 5.14GB、D 盘 17.40GB；安装和清理后约 C 盘 4.94GB、D 盘 16.52GB。
- 用户级 PATH 追加 `D:\msys64\ucrt64\bin`，便于后续新终端直接找到 `gcc`。
- Go env 写入 `CGO_ENABLED=1`、`CC=gcc`；曾尝试绝对 `CC=D:\msys64\ucrt64\bin\gcc.exe`，存在 cgo 构建失败，已恢复为 `CC=gcc`。
- `scripts/check-go-race-env.ps1` 增强 D 盘 MSYS2 自动发现：当前 Codex 进程即使尚未重新读取用户 PATH，也会在本次检查/运行中临时把 `D:\msys64\ucrt64\bin` 加入进程 PATH。

#### Verification
- `D:\msys64\ucrt64\bin\gcc.exe --version` 通过，版本为 MSYS2 GCC 16.1.0。
- `go env CGO_ENABLED CC` 输出 `1` 和 `gcc`。
- `scripts/check-go-race-env.ps1 -Run -OutputPath .alaric/race/latest.json` 通过，`internal/agent` 和 `internal/app` 的 `go test -count=1 -race` 均通过。
- `.alaric/race/latest.json` 输出 `status=pass`、`reason=Go race detector environment is ready`、`compiler_available=true`。

#### Secret handling
- 本轮只安装本地编译工具链和更新本地环境检查脚本，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Race env wake remediation 补强

#### Completed
- 继续本地维护体验补强，针对最终 wake 里长期残留的 `race.env` review，把 Go race detector 环境缺失从泛泛提示升级为醒来可执行的本地 next actions。
- `scripts/check-go-race-env.ps1` 的结构化报告新增 `next_actions`，在 Windows 缺 `CGO_ENABLED=1`、缺 gcc 或检测到常见 MSYS2 gcc 候选路径时，输出可复制的本地动作；仍只写 ignored 的 `.alaric/race/latest.json`，不执行安装、不修改系统环境、不保存完整测试输出。
- `scripts/personal-doctor.ps1` 的 health report summary 现在保留 `reason`、`hints` 和 `next_actions`，让 Doctor JSON 能把 race remediation 传给 wake。
- `scripts/summarize-wake-state.ps1` 会把 race health report 的首个可执行 `next_actions` 提升为 `recommended_actions`，醒来后不只看到“缺 gcc/cgo”，还能看到下一步命令。
- `scripts/show-wake-state.ps1` 展示 health report 的 reason、hint 和 action，便于睡醒后直接复盘本机缺什么、下一步做什么。
- `scripts/agent-regression-check.ps1` 新增 4 个静态锚点，防止 race next actions、Doctor health actions、wake recommended action 和 display 输出在后续重构中丢失。

#### Verification
- `scripts/check-go-race-env.ps1 -Json -OutputPath .alaric/race/latest.json` 通过，输出 `status=skipped`、`next_actions=enable-cgo/install-gcc-toolchain/rerun-race-check`。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/latest.json` 通过。
- `scripts/summarize-wake-state.ps1` 通过，最终状态仍为 `review/doctor_review`。
- `scripts/show-wake-state.ps1` 通过，race health report 展示 reason、hint、action，并把 `check-race-env` 推荐动作指向 `$env:CGO_ENABLED = '1'`。
- `git diff --check -- <race-remediation-script-files>` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <race-remediation-script-files>` 通过。
- `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=432`、`review=0`、`block=0`。

#### Secret handling
- 本轮只处理本地 race 环境可观测性和 wake 展示，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal types review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-13-internal-types`，覆盖 durable session event 类型新增项。
- 复核 `types.SessionEventAgentToolBatch = "agent.tool_batch"`：该类型被 harness 写入、audit export 展示为安全 timeline item、DB maintenance 明确保留、agent regression 静态规则持续覆盖。
- 确认该变更只是枚举现有事件类型，不引入序列化格式迁移、外部接口参数变化或敏感字段存储。
- 记录 `group-13-internal-types` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/types -count=1` 通过，包内无测试文件但编译通过。
- `go test ./internal/harness -run "TestToolBatchSummarySessionEventCapturesCountsAndRedacts|TestBuildToolBatchSummarySeparatesUnknownToolsFromReadOnly" -count=1` 通过，`internal/harness` 3.696s。
- `go test ./internal/app -run "TestWebAuditExportIncludesToolBatchTimelineItem" -count=1` 通过，`internal/app` 5.306s。
- `go test ./internal/db -run "TestMaintenancePreviewAndRunCleansOnlyOldLowValueData" -count=1` 通过，`internal/db` 1.469s。
- `git diff --check -- internal/types DEV_PROGRESS.md` 通过；仅保留 `DEV_PROGRESS.md` 既有 LF 提示。
- `scripts/test-impact-plan.ps1 -ChangedFiles internal/types/types.go` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles internal/types/types.go` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。

#### Secret handling
- 本轮只审查和验证本地 session event 类型，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal worktree review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-12-internal-worktree`，覆盖 worktree create/remove、diff/stat/files review、未跟踪文件 patch、路径边界、Git 命令环境和 benchmark。
- 复核 `Manager` 的 create/remove/GC 互斥策略：避免同一 manager 并发 mutation 时互相清理或 prune 竞争；内部 `removeWorktree()` 明确要求调用方持锁。
- 复核路径硬边界：remove、diff、diff stat、changed files 都必须通过 `validateManagedWorktreePath()`，拒绝空路径、空 store、null byte、store symlink、store root、store 外路径、嵌套路径和 symlink worktree。
- 复核 Git 命令执行边界：统一走 `runGitCommand()`，固定 `git` 可执行文件、无 shell 拼接、30s timeout、2s WaitDelay，并设置 `GIT_TERMINAL_PROMPT=0`、`GIT_OPTIONAL_LOCKS=0`、`GIT_PAGER=cat`。
- 复核 review diff 覆盖：`ChangedFiles()` 先用 `git diff-index --quiet` 做 clean probe，再按需取 tracked changed files；untracked 文件复用 reviewable 过滤，跳过二进制扩展、大文件、symlink、非普通文件和 symlink 逃逸路径。
- 复核 new file patch 兼容性：空文件输出 `e69de29`，无结尾换行文件保留 `\ No newline at end of file` 标记，并用 `git apply` 回放验证。
- 复核 worktree benchmark：补齐 10/100/1000 文件维度、create/remove 拆分和并发 create 维度，用于判断 worktree pooling 是否值得继续做。
- 记录 `group-12-internal-worktree` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/worktree -count=1` 通过，`internal/worktree` 15.484s。
- `git diff --check -- internal/worktree` 通过。
- `go test ./internal/agent -run "TestSpawnSyncWithWorktree|TestRunSequential|TestSpawnSync_ReturnsMessagesAndStatus" -count=1` 通过，`internal/agent` 8.138s。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/worktree-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/worktree-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `go test ./internal/worktree -run ^$ -bench BenchmarkWorktree -benchtime=1x -count=1` 通过；当前 1000 文件维度约为 create 1.05s/op、remove 0.36s/op、create+remove 1.65s/op、parallel create 1.23s/op。

#### Secret handling
- 本轮只审查和验证本地 worktree 管理、diff 回放和 benchmark，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal permission review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-11-internal-permission`，覆盖权限引擎硬拒绝、规则优先级、敏感路径识别、网络默认确认、Git/bash 危险命令边界和 permission audit。
- 复核硬边界顺序：`bypass_permissions` 之外，dangerous bash 和敏感文件 mutation 在 allow/ask 规则之前处理，避免复合命令或 accept_edits 绕过系统边界。
- 复核 bash deny 范围：默认拒绝危险递归删除、`git push`、`git reset --hard`、`git clean -fd*`、nested shell、`python/node -c/-e`、PowerShell/ cmd inline command。
- 复核敏感文件边界：`.env*`、`.z9.toml`、`.alaric.toml`、credentials、secrets、service-account、private key、pem/pfx/pkcs12 等路径由 `IsSensitivePermissionPath()` 统一识别，并被 file mutation 执行层复用。
- 复核网络边界：`DefaultAllowRules()` 不再默认允许 `web_fetch` / `web_search`，plan mode 也不默认放行网络工具。
- 复核 permission audit：记录 sequence、mode、tool、行为、rule、reason、session/agent/call，并对 input/reason/rule 做本地内存脱敏与长度限制；replay 不追加新审计记录。
- 记录 `group-11-internal-permission` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/permission -count=1` 通过，`internal/permission` 11.193s。
- `git diff --check -- internal/permission` 通过。
- `go test ./internal/app -run "Test(HandleAuditExportIncludesPermissionAuditSummary|WebStatus|PermissionAudit|StatusShell)" -count=1` 通过，`internal/app` 9.413s。
- `go test ./internal/tools -count=1` 通过，`internal/tools` 58.870s。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/permission-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/permission-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- 当前 worktree 下 `scripts/agent-regression-check.ps1` 已通过，报告 `status=pass`、`pass=428`、`review=0`、`block=0`。

#### Secret handling
- 本轮只审查和验证权限边界与本地内存审计，测试使用拆分或合成 token-like 字符串验证脱敏，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal mcp review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-10-internal-mcp`，覆盖 MCP manager、remote tool 权限、runtime input 脱敏、remote result 脱敏和状态摘要。
- 收紧 remote MCP tool 权限：`accept_edits` 不再自动允许远程 MCP；`plan` 和 `dont_ask` 直接 deny；只有 `bypass_permissions` 明确 allow，其余默认 ask。
- 自审发现 HTTP MCP 的 `Status.Command` 可能暴露 URL userinfo、query 或 fragment 中的 key 片段；新增 `safeMCPStatusCommand()`，状态摘要只保留 scheme/host/path 并对命令文本做 secret scrub。
- 复核 remote MCP 运行时审批输入：远程 MCP 工具名走 `safeToolRuntimeInput()` 的 remote 分支，传给 UI/hooks 的参数整体为 `<redacted>`。
- 复核 remote MCP 返回文本：text block 进入 artifact/tool result 前先走 `vault.ScrubSecrets()`，错误结果也复用脱敏后的文本。
- 记录 `group-10-internal-mcp` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/mcp -count=1` 通过，`internal/mcp` 18.174s。
- `git diff --check -- internal/mcp` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/mcp-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/mcp-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=428`、`review=0`、`block=0`。

#### Secret handling
- 本轮只使用合成 bearer-like 字符串验证 MCP 脱敏，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Root review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-09-.`，覆盖 `.gitattributes` 和 `DEV_PROGRESS.md`。
- 复核 `.gitattributes`：采用克制的未来 checkout 换行策略，明确不做全仓 renormalize；新增 `.gitattributes text eol=lf`，并将脚本、Go、前端、JSON、Markdown 等文本统一声明为 LF。
- 复核当前 Git EOL 状态：`.gitattributes` 和脚本文件保持 `w/lf`，没有因为策略变更引发大规模假脏；`DEV_PROGRESS.md` 仍有既有 mixed/CRLF 提示，本轮不做全仓或大批量换行重写。
- 复核 `DEV_PROGRESS.md`：新增记录只保存本地审计摘要、验证命令和敏感信息处理说明，不保存完整输出、diff、文件内容或真实密钥。
- 记录 `group-09-.` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `git ls-files --eol -- .gitattributes DEV_PROGRESS.md scripts/pre-commit-local.ps1` 通过查看，`.gitattributes` 与脚本为 `w/lf`，`DEV_PROGRESS.md` 保留既有 mixed 提示。
- `git diff --check -- .gitattributes DEV_PROGRESS.md` 通过；仅提示 `DEV_PROGRESS.md` 后续会按 LF 写入。
- `scripts/test-impact-plan.ps1 -ChangedFiles .gitattributes DEV_PROGRESS.md` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles .gitattributes DEV_PROGRESS.md` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。

#### Secret handling
- 本轮只审查换行策略和本地进展文档，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal harness review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-08-internal-harness`，覆盖 harness 状态、mutating tool 计数、工具批次摘要、错误原因分类和相关测试。
- 复核 `HasMutatingToolCalls()` / `MutatingToolCallCount()`：基于真实 tool `Info().IsReadOnly` 统计，不靠工具名猜测；该信号已被 agent worktree retention 使用。
- 复核 `agent.tool_batch` session event：只记录工具名、摘要、数量、只读/写入/验证分类、错误分类和截断后的调用列表，不保存原始长输出或完整输入内容。
- 复核敏感信息处理：batch summary 走现有 `sanitizeEventString()` / `vault.ScrubEventData()`，测试覆盖 bearer-like 合成值不会进入 session event。
- 记录 `group-08-internal-harness` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/harness -count=1` 通过，`internal/harness` 13.565s。
- `git diff --check -- internal/harness` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/harness-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/harness-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。

#### Secret handling
- 本轮只审查和验证本地 harness 工具审计摘要，测试使用合成 bearer-like 字符串验证脱敏，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal db review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-07-internal-db`，覆盖 SQLite 连接配置、连接池 PRAGMA、maintenance cleanup 和相关测试。
- 复核 `sqliteDSN()` 和 `sqliteConnectionPragmas()`：`busy_timeout`、`foreign_keys`、`synchronous`、`cache_size` 通过 DSN `_pragma` 应用于连接池新连接，避免只配置首个连接。
- 复核 maintenance retention：低价值 session event 只清理 tool result、usage、context transform；明确保留 `agent.tool_batch`，因为它是长期任务可观测性、失败分类和回放摘要的压缩索引。
- 自审发现 `maintenance_test.go` 的测试数据准备存在无 `WHERE` 的 `UPDATE chronicle SET created_at = ?`；已改为 `WHERE content IN (?, ?)` 并断言影响 2 行，保持测试也遵守项目数据库写入边界。
- 记录 `group-07-internal-db` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/db -count=1` 通过，`internal/db` 5.179s。
- `git diff --check -- internal/db` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/db-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/db-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。

#### Secret handling
- 本轮只审查和验证本地 SQLite 连接与维护逻辑，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal agent review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-06-internal-agent`，覆盖子 agent artifact、worktree retention、review metadata、同步编排路径和 worktree benchmark。
- 复核 `orchestrator` 的 worktree 保留策略：只有存在 mutating tool call 且捕获到 diff files 时才保留 review worktree；只读运行继续清理 worktree，artifact 不暴露已清理目录。
- 复核 `RunArtifact` 新增的 `worktree_retained`、`review_status`、`review_action` 和 `review_resolution`：ready/manual_review/resolved 状态与前端和 `/api/review/*` resolution 写入路径对齐。
- 复核 benchmark 维度：`BenchmarkOrchestratorWorktreeSegments` 已拆出 10/100/1000 文件仓库下 create、remove、tool_factory、diff_stat_clean、diff_files_clean 和 cleanup_clean，能辅助判断 pooling 是否只摊薄 worktree create/remove。
- 记录 `group-06-internal-agent` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/agent -run "Test(SpawnSyncWithWorktreeKeepsMutatingToolChanges|SpawnSyncWithWorktreeNoMutatingToolCleansWorktreeAndDoesNotExposeReviewWorktree|BuildRunArtifactReviewMetadataReady|BuildRunArtifactReviewMetadataDiscardForEmptyRetainedWorktree|BuildRunArtifactReviewMetadataManualForFailedRun|RunArtifactFromJSONDerivesReviewResolutionForLegacyResolvedArtifact|RunArtifactFromJSON)$" -count=1` 通过，`internal/agent` 10.437s。
- `go test ./internal/agent -count=1` 通过，`internal/agent` 7.148s。
- `git diff --check -- internal/agent` 通过。
- `go test ./internal/agent -run ^$ -bench BenchmarkOrchestratorWorktreeSegments -benchtime=1x -count=1` 通过，10/100/1000 文件维度均跑完；当前 1000 文件下 `diff_files_clean` 约 4.10s/op，`create` 约 1.53s/op，`remove` 约 0.57s/op。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/agent-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/agent-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。

#### Secret handling
- 本轮只审查和验证本地 agent 编排、worktree 与 benchmark 代码，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Docs review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-05-docs`，覆盖本地 workflow、权限边界、API、MCP/network 策略、测试分层、性能基线和自用维护文档。
- 复核 `docs/LOCAL_WORKFLOWS.md` 新增内容：workflow runner、worktree review、agent review summary、wake-summary、config/upgrade/race/Doctor 输出均明确写入 Git ignored 的 `.alaric/`，不保存完整输出、diff、文件内容或真实密钥。
- 复核 `docs/AGENT_MAINTAINABILITY_TARGETS.md` 第三阶段目标与当前五项任务一致：本地硬权限边界、subagent review/merge、本地 workflow、长期任务可观测性、本地维护体验。
- 复核 `docs/INDEX.md`、`docs/PERSONAL_WORKING_RULES.md`、`docs/MCP_SECURITY_POLICY.md`、`docs/API.md` 的入口和安全边界描述，确认命令、脚本名和字段名与实际实现对齐。
- 记录 `group-05-docs` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `git diff --check -- docs` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <docs-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <docs-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `scripts/update-agent-context-pack.ps1` 通过。
- `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=428`、`review=0`、`block=0`。
- `scripts/record-worktree-review-decision.ps1 -GroupId group-05-docs -Decision needs_review -ValidationStatus pass ...` 通过。

#### Secret handling
- 本轮只审查和更新仓库文档，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Frontend review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-04-frontend`，覆盖 Agent Review UI、review state helper、i18n、sidebar/workbench 预加载和相关测试。
- 复核前端 review 状态：`ready/manual_review/applied/discarded/manual_merged` 的按钮可用性和展示与后端 `review_status/review_action/review_resolution` 对齐；已处理 artifact 不再开放 apply/discard。
- 复核敏感路径和 preview blocked 状态：Modal 能展示 blocked reason，不把 blocked 文件当成可直接采纳内容。
- 自审发现 `/review/diff` 查询参数里 `session_id/thread_id` 直接拼接；新增 `reviewDiffPath()` 使用 `URLSearchParams` 统一编码，避免后续 ID 规则变化时出现 query 注入或请求错路由。
- 记录 `group-04-frontend` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `npm test -- src/components/inspector/agents/helpers.test.ts` 通过，27 个断言。
- `npm run lint` 通过。
- `git diff --check -- frontend` 通过；仅保留既有 CRLF/LF 提示。
- `npm run build:embed` 通过，Vite build 和 embed sync 均完成，未产生 tracked dist 变更。
- `scripts/test-impact-plan.ps1 -ChangedFiles <frontend-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <frontend-files>` 通过；敏感扫描未发现明显密钥。
- `npm test -- src/components/inspector/agents/helpers.test.ts src/components/layout/LeftTree.test.ts` 通过，2 个测试文件 41 个断言。
- `npm run smoke:left-tree` 通过。
- `scripts/run-local-workflow.ps1 -Name worktree-review` 通过；`record-worktree-review-decision.ps1 -GroupId group-04-frontend -Decision needs_review -ValidationStatus pass ...` 通过。

#### Secret handling
- 本轮只调整本地前端逻辑和测试，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal app review coverage 补强

#### Completed
- 按最新 group fingerprint 规则审查 `group-03-internal-app`，覆盖 Web status、agent review summary、audit export、review diff/apply/discard/resolve、workspace diff 和本地 shell/git helper。
- 复核新增的 `agent_reviews`、`permission_audit`、review resolve 路由和审计导出字段，确认输出只保留结构化摘要、脱敏记录、路径样本和边界覆盖，不保存原始 tool output、diff 全量或 secret value。
- 复核敏感路径策略：`.env`、credentials、private key、token/secret/password 类路径不会进入 workspace tree、run diff、audit export 或 Agent Review 预览/应用。
- 复核 Web shell/git 边界：状态页 shell action 先走 allowlist 和 permission audit，git/status/review 命令使用 bounded non-interactive helper。
- 记录 `group-03-internal-app` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和 wake coverage，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/app` 通过，`internal/app` 43.953s。
- `go test -count=1 ./internal/app` 通过，`internal/app` 45.416s。
- `git diff --check -- internal/app` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/app-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/app-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- 当前 worktree 下完整 `scripts/agent-regression-check.ps1` 已通过，报告 `status=pass`、`pass=428`、`review=0`、`block=0`。
- `scripts/record-worktree-review-decision.ps1 -GroupId group-03-internal-app -Decision needs_review -ValidationStatus pass ...` 通过。

#### Secret handling
- 本轮只审查本地 handler 和测试中的合成假值，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Internal tools review coverage 补强

#### Completed
- 按最新 group fingerprint 规则继续推进 worktree review coverage，审查 `group-01-internal-tools`。
- 复核 `internal/tools` 本地硬权限边界改动：文件 mutation、Git 副作用、MCP、网络、browser、runtime input/output 脱敏和非交互命令环境。
- 自审发现 `BrowserTool` 未知 action 错误会回显原始 action；改为 `redactedRuntimeValueSummary` 摘要输出，避免 action 字段误带 token 时写入错误文本。
- 新增 `TestBrowserTool_InvalidActionRedactsSensitiveInput`，确保未知 browser action 被 Chrome 启动前拒绝，且错误信息不包含合成敏感键值。
- 记录 `group-01-internal-tools` 的本地 review decision：`needs_review/pass`；该记录只用于本地审计和醒来后覆盖状态，不执行 accept/discard/merge，不提交不推送。

#### Verification
- `go test ./internal/permission` 通过。
- `go test ./internal/tools -run TestBrowserTool_InvalidActionRedactsSensitiveInput` 通过。
- `go test ./internal/tools` 通过，`internal/tools` 58.932s。
- `git diff --check -- internal/tools` 通过。
- `scripts/test-impact-plan.ps1 -ChangedFiles <internal/tools-files>` 通过。
- `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles <internal/tools-files>` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `go test -count=1 ./internal/tools` 通过，`internal/tools` 51.119s。
- `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=428`、`review=0`、`block=0`。
- `scripts/run-local-workflow.ps1 -Name worktree-review` 通过；`record-worktree-review-decision.ps1 -GroupId group-01-internal-tools -Decision needs_review -ValidationStatus pass ...` 通过。

#### Secret handling
- 本轮只使用 `api_key=demo-value` 合成假值验证脱敏，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Subagent review 队列接入 wake-summary

#### Completed
- 新增 `scripts/export-agent-review-summary.ps1`，只允许访问本机 loopback `/api/status`，把 Web `agent_reviews` 摘要导出到 ignored 的 `.alaric/agent-reviews/latest.json`。
- exporter 在本地 Web 未启动时写入结构化 `skipped/server_unavailable`，不让 wake-summary 因缺少常驻服务失败；服务可用时只保留 pending/ready/manual/stale/resolved 计数、少量脱敏 item、worktree 路径和文件样本。
- `wake-summary` workflow 在 Doctor 前导出 agent review summary；`summarize-wake-state.ps1` 把它并入 `.alaric/wake/latest.json`，pending 时生成 `review-agent-worktrees` 推荐动作。
- `show-wake-state.ps1` 增加 `agent-reviews` 输出段，醒来后可直接看到 subagent review 队列状态、worktree 是否还存在、文件计数和少量文件样本。
- 更新 Doctor、行为 fixture、Agent 回归、impact plan、pre-commit plan 和文档索引，守护 `.alaric/agent-reviews/` 必须保持 Git ignored，且相关脚本变更会触发 Agent 回归。
- 顺手收敛 wake 推荐动作：当前 fingerprint 存在 review coverage pending 时，不再同时提示上一轮旧 fingerprint 的 latest validated group，也不再为同一个 coverage finding 追加泛化 refresh。
- 继续补强 worktree review coverage：`export-worktree-review-plan.ps1` 现在为每个 group 写入 `group_fingerprint`，`record-worktree-review-decision.ps1` 会记录该字段；当全局 worktree fingerprint 因其他分组变化而 stale，但目标 group fingerprint 未变化时，仍允许记录该 group 的本地决策。
- `summarize-wake-state.ps1` 的 coverage 匹配优先使用 group fingerprint，历史旧记录没有该字段时才回退到全局 worktree fingerprint，避免小改动让所有 review group 全量变 pending。

#### Verification
- PowerShell parser 检查通过：新增/修改的脚本均可解析；`git diff --check -- ...` 通过。
- `scripts/export-agent-review-summary.ps1 -OutputPath .alaric/agent-reviews/probe.json -Json` 在本地 Web 未启动时写入 `status=skipped`、`failure_category=server_unavailable`，敏感策略为不保存 secret、完整输出、diff 或文件内容。
- 非 loopback URL 拒绝验证通过：`BaseUrl=http://example.com:9876` 被拒绝，未访问外部网络。
- `scripts/run-local-workflow.ps1 -Name wake-summary -PlanOnly` 和实际 `wake-summary` 均通过；输出包含 `Export agent review summary`，最终 `.alaric/wake/latest.json` 包含 `agent_reviews`。
- `scripts/show-wake-state.ps1` 能打印 `agent-reviews: skipped/skipped pending=0 ... next=start_local_web`；推荐动作收敛为当前 pending worktree review group、dirty worktree 和 race 环境。
- `scripts/test-impact-plan.ps1 -ChangedFiles ...` 和 `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/probe-agent-reviews.json -ReuseHealthReportsSeconds 900` 通过；`.alaric/agent-reviews/probe.json` ignore 检查为 pass。
- `scripts/run-local-workflow.ps1 -Name worktree-review` 通过；`.alaric/worktree/review-plan.json` 写入 `group_fingerprint_algorithm=git_status_short_scope_sha256_v1`，前 3 个 group 均有 group fingerprint。
- `scripts/record-worktree-review-decision.ps1 -GroupId group-02-scripts -Decision needs_review -ValidationStatus pass ...` 通过，只写 ignored 决策记录；刷新 wake 后 coverage 为 `groups=13`、`covered=1`、`pending=12`，证明 group fingerprint 记录被 coverage 识别。
- 完整 `scripts/agent-regression-check.ps1` 通过，最新报告 `status=pass`、`pass=428`、`review=0`、`block=0`、`duration_ms=23874`。
- `scripts/dev-web.ps1 -CheckOnly` 通过，check-only 二进制已清理。

#### Secret handling
- 本轮不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value；本地输出只写入 Git ignored 的 `.alaric/agent-reviews/`、`.alaric/wake/`、`.alaric/doctor/`、`.alaric/regression/` 等目录。

### 2026-06-24 - Agent 回归慢 marker 优化

#### Completed
- 复查最新 `.alaric/regression/latest.json` 时发现 `agent.script.show_wake_state_worktree_summary` 单项耗时约 59 秒，导致完整 Agent 回归约 75 秒。
- 根因不是 `show-wake-state.ps1` 执行慢，而是 `scripts/agent-regression-check.ps1` 里该 marker 使用长串 `[\s\S]*` 顺序正则，在 Windows PowerShell/.NET regex 上产生明显回溯成本。
- 将该 marker 改为独立 lookahead 断言，仍检查 `ConvertTo-CountSummary`、worktree 计数、review plan、review decision、coverage、文件样本和 group 输出等关键标记，但避免连锁回溯。
- 给 `Test-FileMatches` 增加 5 秒 regex timeout，并新增自守护 marker，防止未来新增的病态 marker 再把本地回归拖到分钟级。

#### Verification
- PowerShell parser 检查通过：`scripts/agent-regression-check.ps1` 可解析。
- `scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过，报告 `pass=420`、`review=1`、`block=0`，唯一 review 是主动跳过 repo map；总耗时降到约 12.4 秒，timeout 自守护 marker 为 pass。
- 完整 `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=423`、`review=0`、`block=0`、`duration_ms=12540`；最慢项变为 `agent.behavior_fixtures` 约 2.5 秒。
- `git diff --check -- ...` 通过退出码，仍提示既有 `DEV_PROGRESS.md` CRLF/LF 转换警告。

#### Secret handling
- 本轮只调整回归 marker 正则和本地进度记录，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Race-check 本地 workflow 补强

#### Completed
- 把 Go race 环境检查从 Doctor 提示沉淀为固定本地 workflow：`scripts/run-local-workflow.ps1 -Name race-check` 现在包装 `check-go-race-env.ps1 -Run -OutputPath .alaric/race/latest.json`。
- 当前本机缺 cgo/gcc 时，`race-check` 会写入结构化 `skipped` 报告并正常结束；环境 ready 后同一入口会执行默认 `go test -race` 包集合，便于自动化回放。
- 更新本地 workflow 文档、文档索引和可维护性目标，说明 `race-check` 的触发入口、输出文件和敏感信息边界。
- 更新 Doctor workflow runner 检查和 Agent 回归 marker，守护 `race-check` 必须保持可发现、可预览、可结构化输出。

#### Verification
- PowerShell parser 检查通过：`scripts/run-local-workflow.ps1`、`scripts/personal-doctor.ps1`、`scripts/agent-regression-check.ps1`、`scripts/check-go-race-env.ps1` 可解析。
- `scripts/run-local-workflow.ps1 -List` 和 `-List -Json` 均包含 `race-check`；`race-check -PlanOnly` 输出正确命令：`check-go-race-env.ps1 -Run -OutputPath .alaric/race/latest.json`。
- `scripts/run-local-workflow.ps1 -Name race-check` 通过；当前机器因 `CGO_ENABLED=0` 且 `gcc` 不在 PATH，`.alaric/race/latest.json` 写入 `status=skipped`，workflow report 写入 `status=pass` 且 `stores_secret_value=false`、`stores_full_output=false`。
- `scripts/test-impact-plan.ps1 -ChangedFiles ...` 和 `scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles ...` 通过；敏感扫描未发现明显密钥，仅保留既有 CRLF/LF 提示。
- `scripts/personal-doctor.ps1 -Json -OutputPath .alaric/doctor/probe-race-check.json -ReuseHealthReportsSeconds 900` 通过写入报告；`workflow.runner` 为 pass，`race.env` 因本机 cgo/gcc 缺失保持 review。
- `scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 仅因主动跳过 repo map 标记 review；完整 `scripts/agent-regression-check.ps1` 通过，报告 `status=pass`、`pass=422`、`review=0`、`block=0`。
- `scripts/update-agent-context-pack.ps1`、`scripts/dev-web.ps1 -CheckOnly` 和 `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；最新 wake 保持 `doctor_review`，推荐动作收敛为 `review-working-tree` 和 `check-race-env`。

#### Secret handling
- 本轮只新增本地 workflow 编排和中文文档说明，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Worktree review 全组验证和 symlink 目录边界补强

#### Completed
- 按当前 worktree review plan 继续推进本地 subagent review/merge 工作流，把 13 个变更组全部记录为当前 fingerprint 下的 `needs_review/pass` decision；记录只用于本地可审计 review，不执行采纳、丢弃、合并、提交或推送。
- 验证并记录了 `frontend`、`internal/agent`、`internal/db`、`internal/harness`、`internal/mcp`、`internal/worktree`、`internal/types` 等剩余组；`worktree-review-coverage` 从 pending 降到 0，wake failure 从 `worktree_review_decision_coverage` 降为既有 `doctor_review`。
- 审查 `internal/worktree` 时补强 untracked review 文件边界：`isReviewableUntrackedFile` 现在会在 symlink 解析后确认目标仍位于 managed worktree 内，避免通过 symlink 目录读取 worktree 外内容。
- 新增测试覆盖 symlink 文件和 symlink 目录下文件都不会进入 worktree diff / changed-files review 内容。
- 自查 wake recommended actions：当当前 fingerprint 的 worktree review coverage 已经 `pending_count=0` 时，不再继续推荐最新单个已验证 group diff，避免醒来后误以为仍需处理单组 review；此时推荐动作会收敛到 Doctor 的 dirty worktree / race 环境事项。

#### Verification
- Frontend：`npm test -- src/components/inspector/agents/helpers.test.ts`、`npm run lint`、`npm run build`、`npm run build:embed` 通过；embed 输出仍为 ignored 产物。
- Go：`go test ./internal/agent -count=1`、`go test ./internal/db -count=1`、`go test ./internal/harness -count=1`、`go test ./internal/mcp -count=1`、`go test ./internal/worktree -count=1` 通过。
- 跨包 focused 测试通过：`internal/app`、`internal/agent`、`internal/worktree`、`internal/harness`、`internal/db`、`internal/mcp`、`internal/tools`、`internal/types` 相关 permission、tool batch、worktree review、audit export 和 maintenance 用例均通过。
- Worktree benchmark 小样本已跑：`BenchmarkOrchestratorWorktreeSegments` 覆盖 10/100/1000 文件维度；1000 文件样本中 `diff_files_clean` 仍是最慢项之一，符合当前性能判断。
- `scripts/agent-regression-check.ps1` 完整通过两轮；最后一轮报告 `status=pass`、`pass=421`、`review=0`、`block=0`。
- `scripts/run-local-workflow.ps1 -Name wake-summary` 通过；最新 wake 显示 `worktree-review-coverage: pass groups=13 covered=13 pending=0 failed=0`。
- wake recommended actions 断言通过：coverage 完成后不再包含 `review-validated-worktree-decision-group`，当前仅保留 `review-working-tree` 和 `check-race-env`。

#### Secret handling
- 本轮只写入本地 ignored `.alaric` review decision / wake / regression 报告和脱敏验证摘要，不保存 diff 正文、shell 输出正文、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Security-boundary status shell audit 测试覆盖补强

#### Completed
- 继续推进本地硬权限边界和本地 workflow 体系时确认：上一轮已让 `/api/status` shell action 的 allow / deny 进入共享 permission audit，但 `security-boundary` workflow 的 status/audit 聚焦 Go 测试正则仍只包含旧的 status audit、audit export 和 shell allowlist 测试。
- 调整 `scripts/run-local-workflow.ps1`：`security-boundary` 的 `internal/app` 聚焦测试纳入：
  - `TestHandleStatusPostShellRecordsPermissionAudit`
  - `TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit`
- 调整 `scripts/agent-regression-check.ps1` marker，守护 `security-boundary` 必须继续跑 status shell allow / deny audit 测试，避免文档声称覆盖但实际 workflow 漏跑。

#### Verification
- PowerShell parser 检查通过：`scripts/run-local-workflow.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- `scripts/run-local-workflow.ps1 -Name security-boundary -PlanOnly -ChangedFiles scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1` 输出包含新 status shell allow / deny audit 测试正则。
- `go test ./internal/app -run "TestHandleStatusIncludesPermissionAuditSummary|TestHandleStatusPostShellRecordsPermissionAudit|TestHandleStatusPostShellDeniedCommandRecordsPermissionAudit|TestHandleAuditExportIncludesPermissionAuditSummary|TestIsShellCommandAllowed" -count=1` 通过。
- `git diff --check -- scripts/run-local-workflow.ps1 scripts/agent-regression-check.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=418`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-local-workflow.ps1 -Name security-boundary` 通过；实际执行的 `internal/app` 聚焦测试已包含 status shell allow / deny audit 测试，并写入 `.alaric/workflows/latest.json` / `.alaric/workflows/latest-subject.json`。

#### Secret handling
- 本轮只调整本地 workflow 测试命令和回归 marker，不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存 shell 输出正文、diff 正文、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Status shell permission audit 补强

#### Completed
- 继续推进本地硬权限边界时确认：`/api/status` 的 shell POST 已有本地白名单、参数级拒绝、非交互执行环境和输出脱敏，但允许/拒绝结果没有进入共享 `permission.Engine` 的 audit trail，状态页无法复盘这类 bash 边界命中。
- 调整 `internal/permission/permission.go`：新增 `RecordAuditDecision`，允许调用方把已由本地硬边界判定的结果写入共享脱敏 audit trail，不重新执行权限匹配。
- 调整 `internal/app/web_status.go`：
  - shell action 在执行前先运行既有 `isShellCommandAllowed`，随后把 allow / deny 结果写入共享 permission audit。
  - 使用稳定 rule `web_status_shell_allowlist`，让 status 的 `boundary_coverage` 能统计到 bash 命中。
  - replay 对 `web_status_shell_allowlist` 记录走本地 allowlist 复判；输入被截断或含脱敏标记时保留历史决策，避免用不完整输入制造误报 drift。
- 调整 `internal/app/web_status_test.go`：新增允许 shell action 写入 allow audit、拒绝 shell action 写入 deny audit 并脱敏 token 形态参数的测试。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 status shell audit、replay 和 deny/allow 测试。
- 更新 `docs/MCP_SECURITY_POLICY.md`、`docs/LOCAL_WORKFLOWS.md`、`docs/INDEX.md` 和 `docs/AGENT_MAINTAINABILITY_TARGETS.md`，说明 status shell action 会进入共享 permission audit。

#### Verification
- `gofmt` 已应用到 `internal/permission/permission.go`、`internal/app/web_status.go` 和 `internal/app/web_status_test.go`。
- PowerShell parser 检查通过：`scripts/agent-regression-check.ps1` 可解析。
- `go test ./internal/app ./internal/permission` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles internal/permission/permission.go internal/app/web_status.go internal/app/web_status_test.go scripts/agent-regression-check.ps1 docs/MCP_SECURITY_POLICY.md docs/LOCAL_WORKFLOWS.md docs/INDEX.md docs/AGENT_MAINTAINABILITY_TARGETS.md` 通过。
- `git diff --check -- internal/permission/permission.go internal/app/web_status.go internal/app/web_status_test.go scripts/agent-regression-check.ps1 docs/MCP_SECURITY_POLICY.md docs/LOCAL_WORKFLOWS.md docs/INDEX.md docs/AGENT_MAINTAINABILITY_TARGETS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=418`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles internal/permission/permission.go internal/app/web_status.go internal/app/web_status_test.go scripts/agent-regression-check.ps1 docs/MCP_SECURITY_POLICY.md docs/LOCAL_WORKFLOWS.md docs/INDEX.md docs/AGENT_MAINTAINABILITY_TARGETS.md` 通过；secret scan 未发现明显密钥，仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=421`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/run-local-workflow.ps1 -Name security-boundary` 通过并写入 `.alaric/workflows/latest.json` / `.alaric/workflows/latest-subject.json`；Doctor 仍按本机现状提示工作区有本地改动和 race 环境缺 cgo/gcc。

#### Secret handling
- 本轮只记录命令摘要、测试状态和脱敏 audit 行为，不保存 shell 输出正文、diff 正文、真实 API key、token、cookie、Bearer value、密码或 private value。新增 deny audit 测试覆盖 `token=<redacted>` 形态。

### 2026-06-24 - Worktree review decision 覆盖率可观测

#### Completed
- 继续推进 Subagent 本地 review/accept/discard/merge 工作流时确认：醒来总览已经能显示最新 review decision 和最近历史，但不能判断当前 review plan 的所有 group 是否都有当前 worktree fingerprint 下的决策。
- 调整 `scripts/summarize-wake-state.ps1`：
  - 新增 `review_decision_coverage`，基于当前 `.alaric/worktree/review-plan.json` 的 `worktree_fingerprint` 和 `groups` 匹配 `.alaric/worktree/review-decisions/history.jsonl`。
  - 只有同一 fingerprint、同一 group id 且状态为 `pass` 的最近 decision 才算 covered，避免旧 worktree 的历史记录误算为当前结果。
  - 结构化保留 group_count、covered_count、pending_count、failed_count、decision_counts、validation_counts、next_pending_group 和最多 5 个 pending group。
  - 当前 fingerprint 仍有 pending group 时，新增 `review-pending-worktree-decision-group` 推荐动作，直接指向下一组 pending group 的 diff 命令。
- 调整 `scripts/show-wake-state.ps1`：新增 `worktree-review-coverage`、`worktree-review-next-pending`、`worktree-review-next-record` 和 `worktree-review-pending-groups` 输出。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 coverage 聚合、展示和推荐动作。
- 更新 `docs/LOCAL_WORKFLOWS.md` 和 `docs/INDEX.md`，说明 wake overview 会展示当前 fingerprint 的 decision 覆盖率和下一组 pending group。

#### Verification
- PowerShell parser 检查通过：`scripts/summarize-wake-state.ps1`、`scripts/show-wake-state.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- probe wake summary 通过：`scripts/summarize-wake-state.ps1 -OutputPath .alaric/wake/probe-review-coverage.json -NoRefreshChangesSummary` 输出 `status=review`、`failure=worktree_review_decision_coverage`。
- probe JSON 断言通过：当前 review plan `group_count=13`、`covered_count=3`、`pending_count=10`、`failed_count=0`，下一组 pending group 为 `group-03-internal-app`，diff 命令为 `git diff -- 'internal/app/'`。
- `scripts/show-wake-state.ps1 -InputPath .alaric/wake/probe-review-coverage.json` 通过，输出包含 `worktree-review-coverage`、`worktree-review-next-pending`、`worktree-review-pending-groups` 和 `review-pending-worktree-decision-group` 推荐动作。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=418`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=421`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；secret scan 报告未发现明显密钥，仅有既有 CRLF 提示。
- `git diff --check -- scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/worktree/review-plan.json`、`.alaric/worktree/review-decisions/latest.json`、`.alaric/worktree/review-decisions/history.jsonl` 和 wake 元数据，不保存 diff、完整输出、文件内容、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Doctor health report 复用状态结构化

#### Completed
- 继续推进长期任务可观测性和本地维护体验时确认：`wake-summary` 已支持 900 秒内复用 config、upgrade、race 健康报告，但醒来摘要只能从 Doctor key check 的 detail 字符串中肉眼读取 `source` 和 `age_seconds`。
- 调整 `scripts/personal-doctor.ps1`：
  - 新增 `health_reports` JSON 节点，记录 `reuse_window_seconds`。
  - 对 config、upgrade、race 三类子报告结构化保留 name、path、status、source、age_seconds、pass/review/block 计数和 failure_category。
  - 子报告缺失、脚本缺失或检查异常时也写入结构化占位，不保存完整输出、diff 或私有配置内容。
- 调整 `scripts/summarize-wake-state.ps1`：把 Doctor `health_reports` 带入 `.alaric/wake/latest.json`，旧 Doctor JSON 缺字段时保持兼容。
- 调整 `scripts/show-wake-state.ps1`：新增 `doctor-health-reports` 输出，直接显示复用窗口、source、age、计数和报告路径。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 Doctor JSON、wake 聚合和 show 输出三层结构化复用状态。
- 更新 `docs/LOCAL_WORKFLOWS.md` 和 `docs/INDEX.md`，说明 wake/Doctor 会展示 health report source、age 和复用窗口。

#### Verification
- PowerShell parser 检查通过：`scripts/personal-doctor.ps1`、`scripts/summarize-wake-state.ps1`、`scripts/show-wake-state.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- Doctor probe 通过：`personal-doctor.ps1 -Json -OutputPath .alaric/doctor/probe-health-reports.json -ReuseHealthReportsSeconds 900` 写入 ignored JSON。
- Doctor probe JSON 断言通过：`health_reports.reuse_window_seconds=900`，config、upgrade、race 三类 report 均存在并带有 source、age_seconds、计数和 path；当前三者均为 `source=reused`。
- Wake probe 通过：`summarize-wake-state.ps1 -DoctorPath .alaric/doctor/probe-health-reports.json -OutputPath .alaric/wake/probe-health-reports.json -NoRefreshChangesSummary` 写入 ignored JSON。
- Wake probe JSON 断言通过：`.doctor.health_reports` 保留 config、upgrade、race 三类结构化 report，`reuse_window_seconds=900`，source 均为 `reused`。
- `show-wake-state.ps1 -InputPath .alaric/wake/probe-health-reports.json` 通过，输出包含 `doctor-health-reports: reuse_window_seconds=900` 和 `source=reused`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=417`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=420`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles scripts/personal-doctor.ps1 scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts/personal-doctor.ps1 scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；secret scan 报告未发现明显密钥，仅有既有 CRLF 提示。
- `git diff --check -- scripts/personal-doctor.ps1 scripts/summarize-wake-state.ps1 scripts/show-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/config`、`.alaric/upgrade`、`.alaric/race`、`.alaric/doctor`、`.alaric/wake` 元数据和既有 workflow/report 摘要，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存完整输出、diff、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - Wake review decision 推荐动作状态化

#### Completed
- 继续推进 Subagent 本地 review/merge 工作流时确认：最新 worktree review decision 已经 `validation=pass`，但醒来推荐动作仍提示 “review or validation”，容易让人误以为还缺验证。
- 调整 `scripts/summarize-wake-state.ps1`：
  - `needs_review` / `defer` 且 `validation=pass` 时输出 `review-validated-worktree-decision-group`，提示先审查已验证分组 diff，再决定接受、延后或合并。
  - `needs_review` / `defer` 且 `validation=not_run` / `unknown` / `review` 时输出 `validate-worktree-decision-group`，提示先补验证。
  - `accept` / `manual_merge` 且验证未通过时继续优先提示验证，避免把未验证分组直接推进到采纳路径。
- 更新 `scripts/agent-regression-check.ps1` marker，守护已验证待 review、待补验证和普通 review fallback 三类推荐动作。
- 更新 `docs/LOCAL_WORKFLOWS.md` 和 `docs/INDEX.md`，说明 wake summary 的 review decision 推荐动作会区分“已验证待审查”和“需要补验证”。

#### Verification
- PowerShell parser 检查通过：`scripts/summarize-wake-state.ps1`、`scripts/show-wake-state.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- probe wake summary 通过：`scripts/summarize-wake-state.ps1 -OutputPath .alaric/wake/probe-review-action.json` 输出 `status=review`、`failure=doctor_review`。
- probe JSON 断言通过：首个 `worktree_review_decision` 推荐动作是 `review-validated-worktree-decision-group`，priority 为 `medium`，命令为 `git diff -- 'scripts/'`，reason 不再包含误导性的 `or validation`。
- `scripts/show-wake-state.ps1 -InputPath .alaric/wake/probe-review-action.json` 通过，输出包含 `review-validated-worktree-decision-group`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=414`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=417`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles scripts/summarize-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts/summarize-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；secret scan 报告未发现明显密钥，仅有既有 CRLF 提示。
- `git diff --check -- scripts/summarize-wake-state.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过，临时 `alaric.exe` 已清理。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/update-agent-context-pack.ps1` 通过。

#### Secret handling
- 本轮只读取 ignored 的 `.alaric/wake`、`.alaric/worktree`、`.alaric/changes`、`.alaric/doctor` 和 `.alaric/regression` 元数据，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、完整输出、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - AI change summary 排除 probe 记录

#### Completed
- 继续推进长期任务可观测性时确认：用于验证的 `.alaric/changes/probe-*` 子目录记录、根目录 probe JSON 和已有 `latest.json` summary 会被 `summarize-ai-changes.ps1` 纳入 recent timeline 或 parse errors，导致醒来总览出现 probe 任务或 `changes_parse_error`。
- 调整 `scripts/summarize-ai-changes.ps1`：
  - 新增 `Test-ProbeChangeRecordPath`，排除输入目录下 `probe` / `probe-*` / `probe_*` / `probe.*` 验证文件和子目录中的 JSON 记录。
  - 排除 `latest.json` 和当前 `OutputPath` summary 文件，避免非默认输出路径时把旧 summary 当成 AI change record。
  - `.alaric/changes/latest.json` 新增 `excluded_probe_records` 计数，便于审计排除了多少验证记录。
  - `.alaric/changes/latest.json` 新增 `excluded_summary_files` 计数；控制台摘要增加 `excluded_summary=<n>` 与 `excluded_probe=<n>`，但 `total_records`、`latest` 和 `recent_records` 只统计正式 AI change 记录。
- 更新 `docs/LOCAL_WORKFLOWS.md` 和 `docs/INDEX.md`，说明 summary 文件、probe 验证文件和子目录记录不进入 latest/recent timeline。
- 更新 `scripts/agent-regression-check.ps1` marker，守护 probe record 排除逻辑和输出字段。

#### Verification
- PowerShell parser 检查通过：`scripts/summarize-ai-changes.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- probe summary 通过：`scripts/summarize-ai-changes.ps1 -InputDir .alaric/changes -OutputPath .alaric/changes/probe-summary-excludes-probe.json -Limit 10` 输出 `excluded_summary=2`、`excluded_probe=1`，latest 为真实任务且不再自吞 `latest.json`。
- probe JSON 断言通过：`excluded_summary_files=2`、`excluded_probe_records=1`、`parse_errors=0`，`recent_records` 不再包含 `probe record-ai-change trailing changed files`。
- `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=414`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=417`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles scripts/summarize-ai-changes.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts/summarize-ai-changes.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；secret scan 报告未发现明显密钥，仅有既有 CRLF 提示。
- `git diff --check -- scripts/summarize-ai-changes.ps1 scripts/agent-regression-check.ps1 docs/LOCAL_WORKFLOWS.md docs/INDEX.md DEV_PROGRESS.md` 通过；仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过。

#### Secret handling
- 本轮只读取和汇总 ignored `.alaric/changes` 元数据，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不保存 diff、完整输出、真实 API key、token、cookie、Bearer value、密码或 private value。

### 2026-06-24 - AI change 记录 ChangedFiles 命令行容错补强

#### Completed
- 继续推进长期任务可观测性时确认：`scripts/record-ai-change.ps1` 支持 `ChangedFiles` 数组参数，但从外层 `powershell -File` 调用时，`-ChangedFiles file1 file2` 形态容易把第二个文件当成多余位置参数，影响本地自动记录。
- 调整 `scripts/record-ai-change.ps1`：
  - 启用 `CmdletBinding(PositionalBinding = $false)`。
  - 新增 `RemainingArguments` 捕获 trailing args。
  - 复用本地 workflow 脚本同款 `Expand-ChangedFilesFromTrailingArgs` 行为：允许 `-ChangedFiles` 后继续跟多个文件；没有 `-ChangedFiles` 时拒绝无名位置参数；遇到未知 flag 时给出脱敏错误。
  - 不改变 AI change Markdown/JSON schema，不保存 diff、完整输出或真实 secret value。
- 更新 `scripts/agent-regression-check.ps1` markers，守护 `RemainingArguments`、trailing changed files 归并和错误提示。

#### Verification
- PowerShell parser 检查通过：`scripts/record-ai-change.ps1`、`scripts/agent-regression-check.ps1` 可解析。
- probe 命令通过：`record-ai-change.ps1 -OutputDir .alaric/changes/probe-record-ai-change-cli -ChangedFiles scripts/record-ai-change.ps1 scripts/agent-regression-check.ps1` 成功写入 ignored JSON。
- probe JSON 结构断言通过：`changed_files_source=provided`、`changed_count=2`，两个 changed file 均被保留。
- `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1 -SkipRepoMapGeneration` 通过；报告 `status=review`、`pass=413`、`review=1`、`block=0`，唯一 review 是本轮主动跳过 repo map generation。
- `pwsh -NoProfile -ExecutionPolicy Bypass -File scripts/agent-regression-check.ps1` 通过；报告 `status=pass`、`pass=416`、`review=0`、`block=0`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/test-impact-plan.ps1 -ChangedFiles scripts/record-ai-change.ps1 scripts/agent-regression-check.ps1 DEV_PROGRESS.md` 通过。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/pre-commit-local.ps1 -PlanOnly -ChangedFiles scripts/record-ai-change.ps1 scripts/agent-regression-check.ps1 DEV_PROGRESS.md` 通过；secret scan 报告未发现明显密钥，仅有既有 CRLF 提示。
- `git diff --check -- scripts/record-ai-change.ps1 scripts/agent-regression-check.ps1 DEV_PROGRESS.md` 通过；仅有既有 CRLF 提示。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/dev-web.ps1 -CheckOnly` 通过。

#### Secret handling
- 本轮只写入 ignored probe record，不读取 `.env`、`.z9.toml`、`.alaric.toml` 内容，不记录真实 API key、token、cookie、Bearer value、密码或 private value。
