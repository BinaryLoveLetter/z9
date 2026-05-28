# P3 第三十八轮执行设计

## 目标

第三十七轮已经把 Run Details 主卡片迁移到独立组件文件，`EventsTab.tsx` 仍保留两类职责：事件列表 / Run Details 数据聚合，以及 trigger history 的展示、预览和启动交互。

第三十八轮选择 **Trigger history panel file extraction**。本轮目标是新增 `TriggerHistoryPanel.tsx`，让 trigger history 面板独立承接 trigger 类型、状态标签、next action、payload 摘要、预览块、dry-run 启动和 toast 反馈，`EventsTab.tsx` 继续只负责拉取 events / trigger history、构建 Run Details 和渲染普通事件列表。

## 当前依据

- `TriggerHistoryPanel` 只服务 trigger history，不被普通 event 列表、Run Details 或其他 inspector tab 复用。
- trigger 预览和启动逻辑依赖 `/triggers/start`、当前 session id、`appConfirm`、toast 和 `setCurrentSession`，适合随面板一起迁移。
- `TriggerPreviewBlock`、trigger status helper、payload summary helper 和 retry 判断均只服务 trigger 面板，留在 `EventsTab.tsx` 会继续增加主文件噪声。
- `EventsTab.tsx` 当前约 503 行，trigger 面板和 helper 约占 160 行；迁移后主文件职责会更接近事件容器和 run 数据聚合。
- 该迁移不需要改后端 schema、API 契约或真实触发器写入路径。

## 执行原则

1. trigger-only：只迁移 trigger history 相关类型、面板、预览块和 helper，不改 `buildRunDetails`、普通 event 列表和 Run Details 组件。
2. no behavior change：不改变 trigger 数量摘要、状态颜色、preview/retry 文案、confirm 行为、session 切换和 `onChanged` 刷新逻辑。
3. no reverse import：新组件不得从 `EventsTab.tsx` 导入 helper；需要的 trigger 专用 helper 随组件迁移。
4. safe verification：用 `npm run build` 验证 import / 类型边界；如现有 smoke 覆盖 trigger 面板，则复跑对应 smoke，否则至少保留生产构建和 diff 检查。

## PV03-P3-49 Trigger history panel file extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-49A | Trigger history types and panel extraction | 已完成。新增 `TriggerHistoryPanel.tsx`，迁移 `TriggerHistorySummary`、`TriggerHistoryResponse`、`TriggerEventData`、`TriggerTaskCandidate`、`TriggerStartPreviewResponse`、`TriggerHistoryPanel` 和 `TriggerPreviewBlock` | `npm run build` |
| PV03-P3-49B | Trigger helper cleanup and behavior verification | 已完成。`EventsTab.tsx` 改为导入 trigger 面板，清理 trigger 专用 helper/import，保留普通 event helper 和 Run Details 数据聚合 | `npm run lint`，`npm run build` |
| PV03-P3-49C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，记录第三十八轮完成状态和下一步建议 | `git diff --check` |

## 执行结果

- 新增 `frontend/src/components/inspector/TriggerHistoryPanel.tsx`，承接 trigger history 类型、状态标签、next action、payload 摘要、dry-run 预览、确认启动、toast 和 session 切换逻辑。
- `EventsTab.tsx` 改为导入 `TriggerHistoryPanel` 和 `TriggerHistoryResponse`，不再保留 trigger-only helper、预览块或启动逻辑。
- 清理迁移后遗留的无用状态图标 helper 和 import，避免新增 lint warning。
- `EventsTab.tsx` 从约 503 行收敛到 197 行，职责保留为 events 拉取、trigger history 拉取、Run Details 数据聚合和普通事件列表渲染。

## 验证结果

- `npm run lint`
- `npm run build`

## 覆盖边界

- 覆盖：trigger history 面板文件迁移、trigger 预览块迁移、trigger 状态/next action/payload helper 迁移、import 清理和前端构建验证。
- 不覆盖：真实外部 webhook、真实 GitHub / Slack 写入、后端 trigger schema、真实远端触发器执行和新的视觉设计。
- 不改变：`/triggers/history` 拉取时机、`/triggers/start` 请求字段、确认弹窗、toast 事件、session 切换和刷新节奏。

## 收口预期

`PV03-P3-49A-C` 已完成，`EventsTab.tsx` 已进一步收敛为 events 容器、Run Details 数据聚合和普通 event list。下一轮建议优先复查剩余 `buildRunDetails` / 普通 event list 是否值得继续抽出；如果没有明显维护压力，可以转向 P3 其他长期方向。
