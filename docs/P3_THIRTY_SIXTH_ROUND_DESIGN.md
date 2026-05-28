# P3 第三十六轮执行设计

## 目标

第三十五轮已经把 `RunValidationSummary` 迁移到独立文件。Run Details 当前剩余的主要展示大块是 evidence tabs，它包含 timeline、files 和 unified diff 三个视图，也是 `EventsTab.tsx` 中最后一块较大的 Run Details 专属 JSX。

第三十六轮选择 **Run Details evidence tabs file extraction**。本轮目标是新增 `RunEvidenceTabs.tsx`，让证据 tabs 组件独立管理 tab state，并通过显式 props 接收 timeline、files、diff 和 `Translate`。

## 当前依据

- `RunEvidenceTabs` 只服务 Run Details，不被 trigger、general event 或其他 inspector 逻辑复用。
- evidence tab 选项、timeline/file/diff label、diff line 展示和 remaining text 已由 `runDetailsHelpers.ts` 提供稳定 helper。
- `statusColor` 在 `EventsTab.tsx` 其他区域仍被使用；本轮在新组件内保留局部副本，避免从主文件反向导入。
- Run Details smoke 和生产构建可以覆盖组件 import、`useState`、TypeScript 类型和基础浏览器路径。

## 执行原则

1. component-only：只迁移 `RunEvidenceTabs` JSX，不改 Run Details 数据解析。
2. no behavior change：不改变 timeline、files、diff tab 选择、截断数量、颜色、文案或 more 提示。
3. no reverse import：新组件不得从 `EventsTab.tsx` 导入 helper。
4. build guarded：用 `npm run build` 验证导入边界，用 Run Details smoke 验证浏览器路径。

## PV03-P3-47 Run Details evidence tabs file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-47A | evidence tabs file extraction | 已完成。新增 `RunEvidenceTabs.tsx`，迁移 evidence tabs JSX 和 tab state | `npm run build` |
| PV03-P3-47B | import cleanup and verification | 已完成。`EventsTab.tsx` 改为导入组件，清理不再需要的 evidence helper/type import | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-47C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：evidence tabs 组件文件迁移、tab state 迁移、组件 import、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图和真实 provider。
- 不改变：Run Details 数据解析、证据 artifact 结构、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-47A-C` 已全部完成。Run Details 的 delivery summary、validation summary、evidence tabs 和 follow-up lists 均已迁移到独立组件文件。后续若继续推进，建议先复查 `EventsTab.tsx` 剩余体量，再决定是否继续拆 Run Details card 或转向其他 P3 方向。
