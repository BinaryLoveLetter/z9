# P3 第二十七轮执行设计

## 目标

第二十六轮已经补齐 Run Details files tab 的 browser smoke 覆盖。当前 `EventsTab.tsx` 中 Run Details 区域仍承担较多展示职责，后续继续增加证据视图时维护压力会变高。

第二十七轮选择 **Run Details 证据 tabs 组件抽取**。本轮目标是先做低风险的同文件组件抽取，把 timeline、files 和 unified diff 三个证据视图从 `RunDetailsCard` 主体中移入 `RunEvidenceTabs`，保持行为、样式、文案和数据结构不变。

## 当前依据

- Run Details 证据 tabs 已有 `npm run smoke:run-details` 覆盖，包含 files tab 和 diff tab 点击路径。
- `RunDetailsCard` 已经有较多摘要、验证、上下文、证据和风险展示逻辑，证据 tabs 是独立的本地 UI 状态。
- 本轮不需要改 artifact、final report、API 或 i18n，只调整组件边界。

## 执行原则

1. same-file first：先在 `EventsTab.tsx` 内抽出子组件，不急于跨文件迁移。
2. behavior-preserving：不改变 tab 默认值、可见条件、展示数量、颜色和文案。
3. local state：`evidenceTab` 状态归属 `RunEvidenceTabs`，避免 `RunDetailsCard` 继续持有证据区内部状态。
4. smoke guarded：继续用 Run Details browser smoke 覆盖 files 和 diff tab。
5. no schema change：不改后端 schema、artifact、final report 或测试 fixture。

## PV03-P3-38 Run Details evidence tabs component extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-38A | evidence tabs component extraction | 已完成。`RunDetailsCard` 只传入 timeline、files、diff 和翻译函数，证据区渲染与本地 tab 状态移入 `RunEvidenceTabs` | `npm run build` |
| PV03-P3-38B | smoke and build verification | 已完成。Run Details smoke 继续覆盖 files tab 和 diff tab，生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-38C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details 证据 tabs 的组件边界、files tab smoke、diff tab smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、跨文件组件迁移。
- 不改变：Run Details 数据来源、展示文案、tab 排序、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-38A-C` 已全部完成。Run Details 证据区现在有独立组件边界，`RunDetailsCard` 的主体职责更集中，后续如果继续推进，可以再评估是否把 delivery summary、validation summary 或 risk list 逐步抽成子组件。
