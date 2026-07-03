# Session Snapshot Revert Plan

本文件定义 session snapshot 到 revert plan 的下一阶段边界。当前只允许生成只读计划，不允许自动执行还原。

RAC-11 复核状态：截至 2026-07-03，snapshot export、revert plan 导出、只读 Web endpoint、Snapshot tab 展示和本地 workflow 门禁已经接入，但本文仍只描述 non-destructive preview。任何执行型恢复、自动删除、跨设备同步或 ACP remote restore 都不属于当前已完成能力。

## 当前输入

可用输入来自：

- `GET /api/session/snapshot?session_id={session_id}`
- `.alaric/snapshots/latest.json`
- `.alaric/worktree/latest.json`
- `.alaric/worktree/review-plan.json`
- `.alaric/worktree/review-decisions/latest-summary.json`

这些输入只应包含 session 元数据、事件 key 摘要、权限审计摘要、Goal 摘要、worktree fingerprint、dirty 文件数量、area/status 计数和 review group 摘要。

## 输出目标

当前 `scripts/export-session-revert-plan.ps1` 只生成 ignored 的 `revert_plan`，不执行 revert。默认输出为：

- `.alaric/snapshots/revert-plan.json`
- `.alaric/snapshots/revert-plan.md`

计划应回答：

- 目标 snapshot 是否仍匹配当前 worktree fingerprint。
- 哪些文件需要人工复核。
- 哪些路径因敏感规则、未跟踪文件、二进制文件或 stale fingerprint 被拒绝自动计划。
- 哪些已有 worktree review decision 可复用。
- 推荐运行哪些验证命令。

## 安全边界

- 不保存 diff 正文、文件内容、完整 stdout/stderr、audit input 或 message body。
- 不保存真实 API Key、token、cookie、Bearer value、密码、private value 或私有 URL。
- 不生成 `git checkout`、`git reset`、`Remove-Item`、`Move-Item` 等破坏性命令。
- 不自动删除未跟踪文件。
- 不跨出仓库根目录。
- 不读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 内私有配置内容。
- 所有仓库内计划输出必须写入 Git ignored 路径。

## 计划状态

`revert_plan` 初始状态只允许：

- `unavailable`：当前只读 snapshot 尚不能生成安全计划。
- `ready_for_review`：计划可供人类复核，但不含执行命令。
- `blocked_stale_snapshot`：snapshot fingerprint 与当前 worktree 不匹配。
- `blocked_sensitive_path`：涉及敏感路径或私有配置。
- `blocked_untracked_deletion`：涉及未跟踪文件删除。

## 第一版实现建议

已完成：

1. 新增 `scripts/export-session-revert-plan.ps1`，读取 ignored snapshot、worktree summary、worktree review plan 和 review decision summary，只写 ignored JSON/Markdown。
2. 新增 `run-local-workflow.ps1 -Name session-revert-plan`，先刷新只读 snapshot 和 worktree review plan，再导出只读恢复计划。
3. Doctor、impact plan、pre-commit 和 agent-regression 已纳入脚本、workflow 和 ignored 输出边界。
4. 新增 `GET /api/session/revert-plan`，只读取固定 ignored 报告并强制只读非破坏性策略；报告缺失时返回结构化 `unavailable`。
5. Inspector `Snapshot` tab 已展示 `revert_plan.status`、阻断原因和建议验证命令，不提供一键恢复或执行入口。

后续建议：

1. 若计划中所有 group 均已有当前 fingerprint 下的 pass decision，只允许显示“可人工复核后进入后续设计流程”的提示，不提供命令按钮。
2. 只有在只读计划、敏感路径阻断、untracked 删除风险和验证门禁都稳定后，才单独评估是否增加明确确认的执行型 endpoint。

## 暂不做

- 不做一键恢复。
- 不做 ACP remote restore。
- 不做跨设备同步。
- 不做历史 diff 内容持久化。
