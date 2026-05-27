# P3 第十三轮执行设计

## 目标

P3 第十一轮已经沉淀了 `npm run smoke:ui`、`npm run smoke:run-details` 和 `npm run smoke:left-tree` 三个前端 browser smoke，P3 第十二轮删除了旧 `Sidebar.tsx` 并复跑这些 smoke。当前这些入口仍只存在于手动复跑文档中，release checklist 不知道它们的存在。

第十三轮选择 **前端 UI smoke 的 release checklist 可选接入**。本轮不把 browser smoke 升级为必选发布门禁，不改变默认 build/lint 行为，不连接真实 provider。目标是让 release checklist 能展示一个明确的可选项，并在用户显式选择时运行第十一轮本地 smoke。

## 当前依据

- `frontend/package.json` 已有 `smoke:ui`、`smoke:run-details`、`smoke:left-tree`。
- `internal/release/checklist.go` 已有 optional action 模式：`local-runner-preflight` 和 `web-vision-smoke` 都是 `Required: false`。
- `docs/P3_ELEVENTH_ROUND_DESIGN.md` 明确第十一轮 smoke 暂不进入默认 release checklist，后续如需接入应先增加可选开关、超时上限、失败归因和浏览器依赖提示。

## 执行原则

1. optional-only：新增项必须是可选 action，不影响 required checklist 聚合状态。
2. explicit-only：只有用户显式选择该 id 时才运行，不随全量 required 门禁自动执行。
3. local-only：运行 `frontend` 本地脚本，使用第十一轮脱敏 fixture，不连接真实后端、真实 provider 或真实会话数据库。
4. bounded：runner 必须有超时，输出必须截断，不记录完整命令输出或完整 diff。
5. reuse：复用 `release.Runner` 现有 action 分发和 checklist API，不新增平行 release API。

## PV03-P3-24 前端 UI smoke 可选 checklist

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-24A | checklist optional definition | 已完成。新增 `frontend-ui-smoke` optional action 定义，API GET 可见但不影响 required 状态 | `go test -count=1 ./internal/release ./internal/app -run "Test.*Checklist|TestHandleReleaseChecklistGetCoversCurrentPreflight"` |
| PV03-P3-24B | action runner implementation | 已完成。用户显式选择 `frontend-ui-smoke` 时，按顺序运行 `smoke:ui`、`smoke:run-details`、`smoke:left-tree`，失败时给出可读归因并脱敏输出 | `go test -count=1 ./internal/release -run "TestRunnerFrontendUISmoke|TestRunnerRunsSelectedChecksAndSkipsOthers"` |
| PV03-P3-24C | API / preflight compatibility | 已完成。release checklist GET/POST、preflight summary 和 required-only 聚合不会把该 optional 项当成阻断项 | `go test -count=1 ./internal/app -run "TestHandleReleaseChecklist|TestWebReleasePreflight"` |
| PV03-P3-24D | docs and progress closeout | 已完成。更新当前 release preflight 文档、计划和进度，说明运行条件、依赖和失败处理 | `git diff --check` |

## 暂不做

- 不把 `frontend-ui-smoke` 加入 required release checklist。
- 不把 browser smoke 挂到 `npm run build`、`npm run lint` 或 `frontend-build`。
- 不新增真实 provider、真实后端 Web 或远端写入验证。
- 不扩大第十一轮 smoke 的断言范围；本轮只接入已有脚本。
- 不在缺少浏览器依赖时假装通过；缺依赖应失败或跳过并给出明确原因，具体语义在 24B 实现时确认。

## 推荐执行顺序

1. `PV03-P3-24A`：已完成，optional checklist definition 已接入。
2. `PV03-P3-24B`：已完成，显式 action runner 已接入。
3. `PV03-P3-24C`：已完成，API 和 preflight 聚合兼容测试已补充。
4. `PV03-P3-24D`：已完成，文档和进度已收口。

## 收口结果

`PV03-P3-24A-D` 已全部完成。`frontend-ui-smoke` 现在作为 optional release checklist action 可见，只有用户显式选择该 id 时才运行；runner 会从仓库根目录检查 `frontend/package.json`，按顺序执行 `npm run smoke:ui`、`npm run smoke:run-details`、`npm run smoke:left-tree`。脚本失败会返回失败脚本名称和脱敏截断输出，但不会把 optional failure 计入 required-only preflight 阻断。

后续如果要把前端 browser smoke 升级为默认门禁，需要另开设计，先确认浏览器依赖安装、执行耗时上限、CI 可用性和失败归因策略。
