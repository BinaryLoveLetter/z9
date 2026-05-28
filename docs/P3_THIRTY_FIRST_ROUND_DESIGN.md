# P3 第三十一轮执行设计

## 目标

第三十轮已经把 Run Details 尾部 follow-up 列表抽成 `RunFollowupLists`。复查后，`EventsTab.tsx` 仍有约 1400 行，是 inspector 目录中最大的文件；但 Run Details 其他子组件依赖较多本地 helper，直接整体迁移风险偏高。

第三十一轮选择 **Run Details follow-up 列表跨文件迁移试点**。本轮目标是只把依赖最少的 `RunFollowupLists` 迁移到同目录独立文件，验证跨文件边界、翻译函数类型和构建链路。

## 当前依据

- `RunFollowupLists` 只依赖 `AlertCircle`、翻译函数和字符串数组，不依赖 Run Details 内部类型或 helper。
- `RunValidationSummary`、`RunDeliverySummary` 和 `RunEvidenceTabs` 依赖更多 helper，暂不适合作为第一步跨文件迁移对象。
- Run Details smoke 和生产构建可以覆盖导入边界、TypeScript 类型和基础浏览器路径。

## 执行原则

1. pilot first：先迁移依赖最少的组件，验证模式后再决定是否继续。
2. behavior-preserving：不改变 risks 和 next steps 的截断规则、图标、颜色和样式。
3. local boundary：新文件放在 `frontend/src/components/inspector/RunFollowupLists.tsx`，只暴露一个组件。
4. no schema change：不改 final report、artifact、API、i18n 或 smoke fixture。

## PV03-P3-42 Run Details follow-up lists file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-42A | follow-up lists file extraction | 已完成。`RunFollowupLists` 从 `EventsTab.tsx` 迁移到独立文件并由主文件导入 | `npm run build` |
| PV03-P3-42B | smoke and build verification | 已完成。Run Details smoke 和生产构建通过 | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-42C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details follow-up 列表跨文件导入边界、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图、复杂 Run Details 组件迁移。
- 不改变：risks 和 next steps 数据结构、截断规则、图标、颜色、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-42A-C` 已全部完成。跨文件迁移试点通过。后续若继续迁移，应优先整理 Run Details 共享 helper/type 边界，再迁移依赖较多的 delivery、validation 或 evidence 组件，避免把 helper 复制到多个文件。
