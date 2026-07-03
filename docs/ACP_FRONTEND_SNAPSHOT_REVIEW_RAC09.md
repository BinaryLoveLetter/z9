# ACP 前端 Snapshot / Revert 展示面审查记录（RAC-09）

日期：2026-07-03

## 结论

RAC-09 按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 3 块完成审查。前端 Snapshot / Revert 展示面现在能从实际运行的右侧上下文面板进入，并且仍保持只读边界：只展示 session snapshot、session revert plan、计数、状态、blocked reason 和本地验证建议，不提供恢复、删除、checkout、reset、clean、写文件或真实 runner 启动按钮。

本轮发现并修正了一个入口偏差：`SnapshotTab` 之前只接入旧的 `Inspector.tsx`，但当前应用实际渲染的是 `RightContext.tsx`。因此用户在真实工作台里无法稳定打开 Snapshot / Revert 面板。现在 Snapshot 已加入 `RightContext` 的 More 菜单、tab 白名单和懒加载渲染路径。

## 审查范围

- `frontend/src/components/inspector/SnapshotTab.tsx`
- `frontend/src/components/inspector/SnapshotTab.test.ts`
- `frontend/src/components/inspector/healthCommon.tsx`
- `frontend/src/components/layout/Inspector.tsx`
- `frontend/src/components/layout/RightContext.tsx`
- `frontend/src/components/layout/RightContext.test.ts`
- `frontend/src/i18n/en.json`
- `frontend/src/i18n/zh.json`
- `frontend/src/styles/globals.css`

## 本轮修正

- `RightContext.tsx` 增加 `snapshot` content tab、`SnapshotTab` lazy import、render case 和 More 菜单入口，确保真实运行中的工作台可打开快照面板。
- `RightContext.test.ts` 增加 secondary context tab 断言，覆盖 Snapshot 菜单标签解析。
- `SnapshotTab.tsx` 导出 `SessionRevertPlan` 类型并新增 `isRevertPlanNonDestructive`，对 `executes_revert` 和 `destructive_command_generated` 两类风险标志做显式检查。
- Revert plan 面板增加“不执行”指标；当响应声明执行或破坏性命令风险时，面板显示 review-only 风险文案，不按安全恢复处理。
- 中英文文案统一改成本地只读、只复核、不生成或执行恢复命令，避免把 revert plan 误读成可执行恢复入口。
- `SnapshotTab.test.ts` 覆盖缺失计划、显式 non-destructive 计划和四类风险标志。

## 前端安全边界

- `SnapshotTab` 只通过 `api.get` 读取 `/session/snapshot` 和 `/session/revert-plan`。
- 刷新按钮只重新执行只读读取，不提交写请求。
- UI 未提供 restore、delete、reset、checkout、clean、apply patch、write file 或真实 runner activation 按钮。
- `RevertPlanPanel` 只展示 `group_count`、`pending_group_count`、敏感路径计数、untracked 计数、fingerprint match、read-only 和 no-execute 状态。
- validation command 只作为文本展示，不提供点击执行。
- 面板文案明确当前只是 local read-only preview / review only，不生成或执行恢复命令。

## 浏览器渲染验证

本轮用 Browser 插件验证真实页面，而不是只看单元测试。

- 前端地址：`http://127.0.0.1:5173`
- 后端地址：`http://127.0.0.1:9876`
- 后端使用本地空 `ALARIC_API_TOKEN` 模式；未读取、输入或记录真实 token。
- 桌面路径：打开应用，进入工作区触发右侧上下文面板，打开 More 菜单，选择“快照”，确认会话快照、恢复计划预览、本地只读和“不执行”状态出现。
- 移动端路径：将 viewport 调整为 `390x844`，打开“检查器”，进入 More 菜单，选择“快照”，确认内容可见且没有破坏性按钮。
- 桌面截图：`C:\pg-temp\alaric-rac09\snapshot-desktop.png`
- 移动端截图：`C:\pg-temp\alaric-rac09\snapshot-mobile.png`

浏览器检查结果：

- 页面标题为 `Alaric`。
- 页面非空，无前端框架错误覆盖层。
- console 无错误日志。
- 桌面与移动端都能从 More 菜单打开 Snapshot。
- 刷新快照后仍停留在只读 Snapshot / Revert 面板。
- 当前可见按钮只有“文件”“变更”“验证”“更多”“刷新快照”，没有破坏性命令按钮。

## 验证记录

本轮已执行：

- `cd frontend && npm test -- SnapshotTab.test.ts` 已通过。
- `cd frontend && npm test -- SnapshotTab.test.ts RightContext.test.ts` 已通过。
- `cd frontend && npm run lint` 已通过。
- `cd frontend && npm test` 已通过，32 个测试文件、434 个测试通过。
- `cd frontend && npm run build:embed` 已通过。
- Browser 插件桌面和移动端渲染验证已通过。
- `go test -count=1 ./internal/app` 已通过。
- `rg -n "ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09|RAC-09|RAC-10|isRevertPlanNonDestructive|恢复计划预览|RightContext|不执行|只读" ...` 已通过，确认代码和文档锚点齐全。
- `git diff --check -- DEV_PROGRESS.md docs\ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md docs\INDEX.md docs\ACP_REVIEW_SPLIT_PLAN.md docs\ACP_FREEZE_AND_RUNNER_ACTIVATION_AUDIT.md frontend\src\components\layout\RightContext.tsx frontend\src\components\layout\RightContext.test.ts frontend\src\components\inspector\SnapshotTab.tsx frontend\src\components\inspector\SnapshotTab.test.ts frontend\src\i18n\zh.json frontend\src\i18n\en.json` 已通过，仅提示 `DEV_PROGRESS.md` 与 `RightContext.tsx` 后续会按 LF 写入。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap` 已通过，报告 `pass=1103 review=0 block=0 duration_ms=15063`。
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly` 已通过；Secret scan 未发现明显敏感信息，仅提示 `DEV_PROGRESS.md`、`RightContext.tsx` 和 `scripts/agent-regression-check.ps1` 后续会按 LF 写入。

## 剩余风险

- 本轮验证的是本地空 token 模式和当前本机 Web 工作台；非空 token / 生产 auth 模式仍需要单独 smoke。
- Revert plan 仍是只读计划预览，不是 restore 功能。任何真实 restore 都必须另行设计显式人工确认、敏感路径阻断、untracked 删除风险处理和独立验证。
- 真实 ACP remote transport 和真实 model/tool runner 仍关闭；本轮没有引入新的远程 ACP endpoint。

## 下一步

RAC-10：按 `docs/ACP_REVIEW_SPLIT_PLAN.md` 第 4 块审查本地 workflow 与门禁，重点确认 `run-local-workflow.ps1`、`personal-doctor.ps1`、`pre-commit-local.ps1`、`test-impact-plan.ps1` 和 `agent-regression-check.ps1` 对 ACP、snapshot、revert plan 与前端变更的影响范围映射准确。
