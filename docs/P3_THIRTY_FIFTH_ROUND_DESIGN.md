# P3 第三十五轮执行设计

## 目标

第三十四轮已经把 `RunDeliverySummary` 迁移到独立文件。继续降低 `EventsTab.tsx` 体量时，下一步适合迁移依赖较少、状态较稳定的 validation summary。

第三十五轮选择 **Run Details validation summary file extraction**。本轮目标是新增 `RunValidationSummary.tsx`，让验证摘要展示组件通过显式 props 接收 validation 数据和 `Translate`，主文件只保留 Run Details 页面编排。

## 当前依据

- `RunValidationSummary` 只服务 Run Details，不被 trigger、general event 或其他 inspector 逻辑复用。
- validation counts 和 more 提示已经由 `runDetailsHelpers.ts` 提供稳定 helper。
- `statusColor` 和 `validationLabel` 在 `EventsTab.tsx` 其他区域仍被使用；本轮在新组件内保留局部副本，避免从主文件反向导入。
- Run Details smoke 和生产构建可以覆盖组件 import、TypeScript 类型和基础浏览器路径。

## 执行原则

1. component-only：只迁移 `RunValidationSummary` JSX，不迁移 evidence tabs。
2. no behavior change：不改变 validation 状态、counts、message、results、command、summary 或 more 提示展示。
3. no reverse import：新组件不得从 `EventsTab.tsx` 导入 helper。
4. build guarded：用 `npm run build` 验证导入边界，用 Run Details smoke 验证浏览器路径。

## PV03-P3-46 Run Details validation summary file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-46A | validation summary file extraction | 已完成。新增 `RunValidationSummary.tsx`，迁移 validation summary JSX | `npm run build` |
| PV03-P3-46B | import cleanup and verification | 已完成。`EventsTab.tsx` 改为导入组件，清理不再需要的 validation helper import | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-46C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：validation summary 组件文件迁移、组件 import、Run Details browser smoke 和生产构建。
- 不覆盖：evidence tabs、真实数据库、真实 artifact、后端 schema、视觉截图和真实 provider。
- 不改变：Run Details 数据解析、验证摘要计算、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-46A-C` 已全部完成。Run Details 的 validation summary 已从主文件迁移到独立组件文件。后续若继续推进，可以选择迁移 `RunEvidenceTabs` 到独立文件。
