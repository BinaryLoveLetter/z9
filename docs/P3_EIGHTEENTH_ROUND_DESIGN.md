# P3 第十八轮执行设计

## 目标

第十七轮已经把 `local-runner-smoke` 接入 release checklist 可选项，但前端 browser smoke 还没有覆盖用户从 Health 面板点击该可选项的路径。缺少这层验证时，后端 action 存在不代表真实 UI 能正确选择、提交和回显。

第十八轮选择 **Web Health 面板选择 `local-runner-smoke` 的 browser smoke**。本轮目标是用本地脱敏 fixture 覆盖前端点击路径，确认 release checklist 行可见、单项运行按钮可点击、POST payload 只包含 `local-runner-smoke`，并能看到结果状态更新。

## 当前依据

- `frontend/scripts/smoke-runner.mjs` 已有本地 Vite + Playwright + `/api/*` fixture。
- Health 面板通过 `ReleaseChecklistPanel` 自动渲染 release checklist runs。
- `local-runner-smoke` 已是后端 release checklist optional action。
- `npm run smoke:ui`、`smoke:run-details`、`smoke:left-tree` 已作为前端 browser smoke 基线。

## 执行原则

1. fixture-only：只使用本地脱敏 release checklist fixture，不运行真实 local runner smoke。
2. payload-first：核心断言是 POST body 只包含 `local-runner-smoke`，避免 UI 误触全量检查。
3. no UI refactor：现有 Health / ReleaseChecklistPanel 已能渲染该项，本轮不改组件结构。
4. opt-in：新增 smoke 脚本必须单独运行，不接入默认 release required 门禁。
5. bounded：不保存真实命令输出、真实 provider 信息或远端写入结果。

## PV03-P3-29 local runner smoke browser coverage

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-29A | release checklist fixture | 已完成。smoke runner 提供 `/api/release/checklist` GET/POST fixture，包含 `local-runner-smoke` | `node --check scripts/smoke-runner.mjs` |
| PV03-P3-29B | Health panel browser assertion | 已完成。新增 `release-local-runner` 场景，点击 Health 面板中 `Local runner smoke` 的单项运行按钮并断言 POST ids | `npm run smoke:release-local-runner` |
| PV03-P3-29C | script and docs closeout | 已完成。新增 `npm run smoke:release-local-runner`，更新统一 backlog、索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：左侧工具区进入诊断/Health 面板、release checklist 行渲染、单项运行按钮、POST body、状态回显。
- 不覆盖：真实 Go smoke 执行、真实 provider、真实数据库、真实 release checklist command 输出。
- 不改变：`local-runner-smoke` 仍是 optional action，失败不阻塞 required preflight。

## 收口结果

`PV03-P3-29A-C` 已全部完成。前端新增 `npm run smoke:release-local-runner`，可验证 Health 面板选择 `local-runner-smoke` 的浏览器路径。

后续如果继续扩大 local runner 灰度，建议补 local runner 失败恢复 / retry 场景测试，或把更多 optional release smoke 的 UI 选择路径纳入同一浏览器 smoke。
