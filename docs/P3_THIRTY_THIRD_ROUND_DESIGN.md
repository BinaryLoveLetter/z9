# P3 第三十三轮执行设计

## 目标

第三十二轮已经把 Run Details 相关类型迁移到 `runDetailsTypes.ts`。继续迁移 delivery、validation 或 evidence 组件前，还需要整理 Run Details 专用 helper 边界，避免组件文件从 `EventsTab.tsx` 反向导入 helper。

第三十三轮选择 **Run Details 共享 helper 边界整理**。本轮目标是把只服务 Run Details 展示和摘要计算的 helper 迁移到 `runDetailsHelpers.ts`，主文件通过显式 import 使用。

## 当前依据

- `validationCountsSummary`、`retrySummaryText`、`evidenceTabOptions`、diff/timeline label、`runContextGroups` 和 `buildDeliverySummary` 都只服务 Run Details 区块。
- `booleanLabel`、`stringValue`、`asRecord` 仍被 trigger 或通用事件描述使用，本轮不迁移，避免扩大影响面。
- Run Details smoke 和生产构建可以覆盖 helper 导入边界、TypeScript 类型和基础浏览器路径。

## 执行原则

1. helper-only：只迁移 Run Details 专用 helper，不迁移 JSX 组件。
2. scoped extraction：仍被 trigger/event 使用的通用 helper 留在 `EventsTab.tsx`。
3. no behavior change：不改状态颜色、标签、摘要计算、blocked reason 分组、diff 行展示或截断规则。
4. build guarded：用 `npm run build` 验证导入边界，用 Run Details smoke 验证浏览器路径不回退。

## PV03-P3-44 Run Details shared helper boundary

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-44A | shared helper extraction | 已完成。新增 `runDetailsHelpers.ts`，迁移 Run Details 专用 helper | `npm run build` |
| PV03-P3-44B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-44C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details helper 共享边界、helper import、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、复杂组件迁移。
- 不改变：Run Details 数据解析、展示、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-44A-C` 已全部完成。Run Details 共享类型和专用 helper 已有独立边界。后续若继续推进，可以选择迁移 `RunDeliverySummary`、`RunValidationSummary` 或 `RunEvidenceTabs` 到独立文件。
