# P3 第三十七轮执行设计

## 目标

第三十六轮已经把 Run Details 的主要展示子块迁移到独立文件。复查后，`EventsTab.tsx` 仍保留 `RunDetailsCard` 主卡片，内部混合了 audit export、retry summary、context groups 和子组件编排，仍然是 Run Details 在主文件中的主要耦合点。

第三十七轮选择 **Run Details card file extraction**。本轮目标是新增 `RunDetailsCard.tsx`，让 Run Details 主卡片独立处理展开内容、audit export、retry summary 和子组件编排，`EventsTab.tsx` 只负责事件列表和 Run Details 列表入口。

## 当前依据

- `RunDetailsCard` 只服务 Run Details，不被 trigger、general event 或其他 inspector 逻辑复用。
- delivery summary、validation summary、evidence tabs 和 follow-up lists 已经是独立组件，适合作为 `RunDetailsCard` 的内部依赖。
- audit export 只需要 `sessionId`、`runId` 和现有 API helper；迁移后不需要从 `EventsTab.tsx` 反向导入。
- Run Details smoke 和生产构建可以覆盖组件 import、audit export button、展开内容和基础浏览器路径。

## 执行原则

1. card-only：只迁移 `RunDetailsCard`，不改 `buildRunDetails` 数据聚合和事件列表。
2. no behavior change：不改变展开状态、状态标签、audit export、retry summary、context groups 或子组件展示。
3. no reverse import：新组件不得从 `EventsTab.tsx` 导入 helper。
4. build guarded：用 `npm run build` 验证导入边界，用 Run Details smoke 验证浏览器路径。

## PV03-P3-48 Run Details card file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-48A | Run Details card file extraction | 已完成。新增 `RunDetailsCard.tsx`，迁移主卡片、audit export 和 retry/context 展示 | `npm run build` |
| PV03-P3-48B | import cleanup and verification | 已完成。`EventsTab.tsx` 改为导入主卡片，清理不再需要的 Run Details card helper/import | `npm run smoke:run-details`、`npm run build` |
| PV03-P3-48C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details card 组件文件迁移、audit export UI 迁移、retry/context 展示迁移、Run Details browser smoke 和生产构建。
- 不覆盖：真实数据库、真实 audit export 内容、后端 schema、视觉截图和真实 provider。
- 不改变：Run Details 数据解析、证据 artifact 结构、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-48A-C` 已全部完成。Run Details 主卡片和主要展示子块均已迁移到独立组件文件，`EventsTab.tsx` 回到事件/trigger 容器和数据聚合职责。后续若继续推进，建议先复查剩余 trigger 相关 UI 是否值得拆分，或转向其他 P3 方向。
