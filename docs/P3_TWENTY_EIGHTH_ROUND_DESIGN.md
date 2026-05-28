# P3 第二十八轮执行设计

## 目标

第二十七轮已经把 Run Details 证据 tabs 抽成 `RunEvidenceTabs`。当前 `RunDetailsCard` 中仍保留较长的交付摘要 JSX，后续维护 blocked reason、missing evidence 或 runner 状态时容易影响主卡片结构。

第二十八轮选择 **Run Details 交付摘要组件抽取**。本轮目标是把 delivery summary 展示块移入同文件子组件 `RunDeliverySummary`，让 `RunDetailsCard` 只负责计算摘要数据和组织各块顺序。

## 当前依据

- `DeliverySummaryData` 已经是独立数据结构，展示块不需要直接读取 `RunDetails` 或 `FinalReportData`。
- `buildDeliverySummary` 已经集中处理状态、缺失证据、blocked reason 分组和推荐下一步。
- Run Details smoke 已覆盖展开、files tab 和 diff tab；生产构建可以覆盖 TypeScript 边界。

## 执行原则

1. same-file first：继续保持同文件抽取，不引入跨文件移动。
2. behavior-preserving：不改变交付摘要的显示条件、颜色、标签、blocked reason 展示和推荐下一步。
3. data-in, ui-out：`RunDeliverySummary` 只接收 `DeliverySummaryData | null` 和翻译函数。
4. no schema change：不改 final report、artifact、API、i18n 或 smoke fixture。

## PV03-P3-39 Run Details delivery summary component extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-39A | delivery summary component extraction | 已完成。`RunDeliverySummary` 承接交付摘要 JSX，`RunDetailsCard` 只保留组件调用 | `npm run build` |
| PV03-P3-39B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-39C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details 交付摘要组件边界、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、跨文件组件迁移。
- 不改变：交付摘要数据计算、blocked reason 分组、推荐下一步文案、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-39A-C` 已全部完成。Run Details 的交付摘要展示现在有独立组件边界，主卡片继续向“数据准备 + 顺序编排”收敛。后续如果继续推进，建议优先抽取 validation summary 或风险/下一步列表。
