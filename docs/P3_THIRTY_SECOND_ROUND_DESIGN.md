# P3 第三十二轮执行设计

## 目标

第三十一轮已经完成 `RunFollowupLists` 跨文件迁移试点。继续迁移 delivery、validation 或 evidence 组件前，需要先让 Run Details 相关类型有稳定共享边界，避免后续组件文件互相复制 interface 或从 `EventsTab.tsx` 反向导入类型。

第三十二轮选择 **Run Details 共享类型边界整理**。本轮目标是把 Run Details 相关 type/interface 迁移到 `runDetailsTypes.ts`，主文件通过 type-only import 使用。

## 当前依据

- `EventsTab.tsx` 仍是 inspector 目录最大文件，Run Details 类型定义集中在文件顶部，占用主文件阅读空间。
- 后续跨文件迁移组件时，`RunDetails`、`FinalReportData`、`DeliverySummaryData`、diff/timeline 类型会被多个组件共享。
- TypeScript build 可以验证 type-only import、继承关系和缺失类型引用。

## 执行原则

1. type-only：只迁移类型，不迁移运行时代码。
2. no behavior change：不改数据解析、渲染、API、artifact 或 smoke fixture。
3. shared boundary：新文件只承载 Run Details 相关类型，trigger/event 类型暂留 `EventsTab.tsx`。
4. build guarded：用 `npm run build` 验证类型边界，用 Run Details smoke 验证浏览器路径不回退。

## PV03-P3-43 Run Details shared type boundary

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-43A | shared type extraction | 已完成。新增 `runDetailsTypes.ts`，迁移 Run Details 相关 type/interface | `npm run build` |
| PV03-P3-43B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-43C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details 类型共享边界、type-only import、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、复杂组件迁移。
- 不改变：Run Details 数据解析、展示、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-43A-C` 已全部完成。Run Details 相关类型现在有独立共享边界。后续如果继续推进，建议先整理共享 helper 边界，再迁移依赖较多的 delivery、validation 或 evidence 组件。
