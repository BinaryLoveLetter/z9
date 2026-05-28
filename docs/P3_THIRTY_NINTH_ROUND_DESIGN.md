# P3 第三十九轮执行设计

## 目标

第三十八轮已经把 trigger history 面板迁移到 `TriggerHistoryPanel.tsx`，`EventsTab.tsx` 当前约 197 行，剩余职责主要是：

- 拉取 session events 和 trigger history。
- 根据 session events 构建 Run Details 数据。
- 渲染 Run Details 卡片和普通 event list。

第三十九轮选择 **Run Details data aggregation extraction**。本轮目标是新增 `runDetailsData.ts`，把 `SessionEvent` 类型、`buildRunDetails`、`asRecord` 和 `stringValue` 从 `EventsTab.tsx` 迁移到独立数据 helper 文件。`EventsTab.tsx` 继续负责数据拉取、展开状态、刷新按钮、trigger 面板、Run Details 卡片和普通 event list。

## 当前依据

- `buildRunDetails` 是纯数据转换，不依赖 React、DOM、i18n 或 store，适合独立文件和后续单元测试。
- 该逻辑直接消费 `task.run`、`run.report`、`run.artifact` 三类事件，并聚合 `timeline`、`diff_summary` 和 `unified_diff` artifact；留在 UI 容器里会继续模糊展示和数据边界。
- 普通 event list 目前只包含 icon、summary 和 position 展示，体量较小，暂不单独拆组件，避免为小职责制造文件噪声。
- 本轮不需要改后端 schema、session events API、Run Details 组件契约或 trigger history 逻辑。

## 执行原则

1. data-only：只迁移 Run Details 数据聚合和必要类型/helper，不迁移普通 event list、trigger 面板或刷新逻辑。
2. no behavior change：不改变 run 排序、run id 选择、artifact 类型判断、fallback summary 或展开默认值。
3. no reverse import：`runDetailsData.ts` 不从 `EventsTab.tsx` 导入任何内容；需要共享的 `SessionEvent` 从新文件导出。
4. testable boundary：本轮先做文件边界迁移；如迁移后逻辑稳定，可在同轮或下一轮补充 focused 单元测试。
5. safe verification：至少执行 `npm run lint`、`npm run build` 和 `git diff --check`。

## PV03-P3-50 Run Details data aggregation extraction

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-50A | Run Details data helper extraction | 已完成。新增 `runDetailsData.ts`，迁移 `SessionEvent`、`buildRunDetails`、`asRecord` 和 `stringValue`，导出 `buildRunDetails` 供 `EventsTab.tsx` 使用 | `npm run build` |
| PV03-P3-50B | EventsTab cleanup and behavior verification | 已完成。`EventsTab.tsx` 清理 Run Details artifact/type imports，只保留 UI 容器所需 import；普通 event summary 保持原行为 | `npm run lint`，`npm run build` |
| PV03-P3-50C | docs and progress closeout | 已完成。更新统一 backlog 和进度记录，记录第三十九轮完成状态和下一步建议 | `git diff --check` |

## 执行结果

- 新增 `frontend/src/components/inspector/runDetailsData.ts`，承接 `SessionEvent`、`buildRunDetails`、`asRecord` 和 `stringValue`。
- 新增 `frontend/scripts/run-details-data-smoke.mjs` 和 `npm run smoke:run-details-data`，用脱敏 fixture 覆盖 run 排序、状态覆盖、timeline、diff summary、unified diff、无关事件和缺失 run id 边界。
- `EventsTab.tsx` 改为从 `runDetailsData.ts` 导入 Run Details 聚合 helper，并清理 `FinalReportData`、`RunArtifactData`、`RunDetails`、`RunDiffSummaryFile`、`RunUnifiedDiffFile` 和 `TaskRunData` 等数据类型 import。
- 保持普通 event summary、Run Details 展开规则、run 排序、artifact 类型判断和 fallback 文案不变。
- `EventsTab.tsx` 从 197 行收敛到 144 行，职责保留为事件拉取、trigger 面板编排、Run Details 卡片编排和普通 event list 渲染。

## 验证结果

- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run build`

## 覆盖边界

- 覆盖：Run Details 数据聚合文件迁移、SessionEvent 类型导出、helper import 清理和前端构建验证。
- 不覆盖：普通 event list 组件抽取、Run Details UI 组件改造、trigger history、后端事件 schema、真实 session 数据迁移或新的视觉设计。
- 不改变：`/session/events` 拉取参数、`/triggers/history` 拉取时机、Run Details 展开规则、普通 event list 数量和事件摘要文案。

## 收口预期

`PV03-P3-50A-C` 已完成，`EventsTab.tsx` 已进一步收敛为轻量容器，`runDetailsData.ts` 已有 focused smoke 覆盖。普通 event list 仍没有明显维护压力，下一轮不建议继续拆它；可以转向 P3 其他长期方向。
