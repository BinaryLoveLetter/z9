# P3 第二十九轮执行设计

## 目标

第二十八轮已经把 Run Details 交付摘要展示抽成 `RunDeliverySummary`。当前 `RunDetailsCard` 中 validation 区块仍保留较长 JSX，并且父组件还要提前计算 validation results 和 counts。

第二十九轮选择 **Run Details 验证摘要组件抽取**。本轮目标是把 validation 展示块移入同文件子组件 `RunValidationSummary`，让父组件只传入 final report validation 数据和翻译函数。

## 当前依据

- validation 展示是纯前端渲染，不需要后端、artifact 或 i18n schema 变化。
- validation counts 和 results 都来自 `FinalReportData['validation']`，适合在子组件内部计算。
- Run Details smoke 和生产构建可以覆盖组件边界、TypeScript 类型和基础浏览器路径。

## 执行原则

1. same-file first：继续同文件抽取，暂不跨文件迁移。
2. behavior-preserving：不改变 validation 标题、状态颜色、counts、message、results 数量限制或 more 提示。
3. data locality：`RunValidationSummary` 内部计算 `results` 和 `validationCounts`，减少 `RunDetailsCard` 中间变量。
4. no schema change：不改 final report、artifact、API、i18n 或 smoke fixture。

## PV03-P3-40 Run Details validation summary component extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-40A | validation summary component extraction | 已完成。`RunValidationSummary` 承接验证摘要 JSX 和本地派生数据 | `npm run build` |
| PV03-P3-40B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-40C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details validation summary 组件边界、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、跨文件组件迁移。
- 不改变：validation 数据结构、展示顺序、结果截断规则、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-40A-C` 已全部完成。Run Details 的验证摘要展示现在有独立组件边界，主卡片继续减少内联展示逻辑。后续如果继续推进，建议把风险和下一步列表合并抽成 `RunFollowupLists` 之类的小组件。
