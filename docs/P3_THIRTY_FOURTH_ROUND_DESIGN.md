# P3 第三十四轮执行设计

## 目标

第三十三轮已经把 Run Details 专用 helper 迁移到 `runDetailsHelpers.ts`。继续降低 `EventsTab.tsx` 体量时，最稳妥的下一步是把依赖边界已经稳定的 delivery summary JSX 从主文件迁移出去。

第三十四轮选择 **Run Details delivery summary file extraction**。本轮目标是新增 `RunDeliverySummary.tsx`，让交付摘要展示组件通过显式 props 接收 `DeliverySummaryData` 和 `Translate`，不再占用 `EventsTab.tsx` 主文件空间。

## 当前依据

- `RunDeliverySummary` 只服务 Run Details，不被 trigger、general event 或其他 inspector 逻辑复用。
- delivery summary 的数据计算已经由 `buildDeliverySummary` 承接，展示组件只需要消费摘要结果。
- 组件仍需要状态颜色和 validation label，但这些在 `EventsTab.tsx` 中仍被其他逻辑使用；本轮采用组件内局部 helper，避免从主文件反向导入。
- Run Details smoke 和生产构建可以覆盖组件 import、TypeScript 类型和基础浏览器路径。

## 执行原则

1. component-only：只迁移 `RunDeliverySummary` JSX，不迁移 validation 或 evidence 组件。
2. no behavior change：不改变 delivery 状态标签、颜色、缺失证据、blocked reasons、diff files 或 next action 展示。
3. no reverse import：新组件不得从 `EventsTab.tsx` 导入 helper。
4. build guarded：用 `npm run build` 验证导入边界，用 Run Details smoke 验证浏览器路径。

## PV03-P3-45 Run Details delivery summary file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-45A | delivery summary file extraction | 已完成。新增 `RunDeliverySummary.tsx`，迁移 delivery summary JSX | `npm run build` |
| PV03-P3-45B | import cleanup and verification | 已完成。`EventsTab.tsx` 改为导入组件，清理不再需要的 import | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-45C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：delivery summary 组件文件迁移、组件 import、Run Details browser smoke 和生产构建。
- 不覆盖：validation summary、evidence tabs、真实数据库、真实 artifact、后端 schema、视觉截图和真实 provider。
- 不改变：Run Details 数据解析、交付摘要计算、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-45A-C` 已全部完成。Run Details 的 delivery summary 已从主文件迁移到独立组件文件。后续若继续推进，可以选择迁移 `RunValidationSummary` 或 `RunEvidenceTabs` 到独立文件。
