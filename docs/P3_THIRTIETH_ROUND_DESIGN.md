# P3 第三十轮执行设计

## 目标

第二十九轮已经把 Run Details 验证摘要抽成 `RunValidationSummary`。当前 `RunDetailsCard` 尾部仍内联风险和下一步列表，虽然代码量不大，但它们属于同一类 follow-up 信息，适合合并成一个小组件。

第三十轮选择 **Run Details follow-up 列表组件抽取**。本轮目标是把 remaining risks 和 next steps 展示移入同文件子组件 `RunFollowupLists`，作为本轮 Run Details 小组件拆分线的收尾。

## 当前依据

- risks 和 next steps 都来自 final report，不涉及后端或 artifact 变化。
- 两个列表只负责展示，不持有状态，不触发网络请求。
- Run Details smoke 和生产构建可以覆盖组件边界、TypeScript 类型和基础浏览器路径。

## 执行原则

1. same-file first：继续同文件抽取，不做跨文件迁移。
2. behavior-preserving：不改变 risks 3 条截断、next steps 2 条截断、颜色、图标和样式。
3. tail cleanup：`RunDetailsCard` 尾部只保留组件调用，减少阅读噪音。
4. no schema change：不改 final report、artifact、API、i18n 或 smoke fixture。

## PV03-P3-41 Run Details follow-up lists component extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-41A | follow-up lists component extraction | 已完成。`RunFollowupLists` 承接 risks 和 next steps 展示 | `npm run build` |
| PV03-P3-41B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-41C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details follow-up 列表组件边界、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、跨文件组件迁移。
- 不改变：risks 和 next steps 数据结构、截断规则、图标、颜色、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-41A-C` 已全部完成。Run Details 主卡片现在已经把交付摘要、验证摘要、证据 tabs 和 follow-up 列表拆成同文件子组件。后续若继续优化，应先复查 `EventsTab.tsx` 当前体量，再决定是否需要跨文件迁移这些子组件，而不是继续无边界抽取。
