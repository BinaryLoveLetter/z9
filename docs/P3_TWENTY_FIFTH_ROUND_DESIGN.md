# P3 第二十五轮执行设计

## 目标

第二十四轮已经把 Run Details 的阅读顺序整理为“结论 -> retry -> 验证 -> 上下文 -> 证据”。继续降低长任务复盘压力时，最直接的下一步是让 timeline、files 和 unified diff 不再全部垂直堆在一起。

第二十五轮选择 **Run Details 证据区轻量 tabs**。本轮目标是在 Run Details 内部增加本地 tab 状态，把 timeline、files、unified diff 分成可切换证据视图，默认仍先显示 timeline，不改变后端和 artifact schema。

## 当前依据

- Run Details 已能消费 `timeline`、`diff_summary` 和 `unified_diff` artifact。
- 长任务下三个证据区连续展开会增加滚动压力。
- `npm run smoke:run-details` 已覆盖 Run Details 展开、retry summary 和 unified diff 文本。

## 执行原则

1. local state only：只在前端组件内维护 tab 状态，不写入后端。
2. evidence tabs：只切 timeline、files、diff 三类长证据，不影响 delivery summary、retry、validation。
3. default timeline：默认先看执行时间线，符合复盘习惯。
4. no schema change：不改 session event、final report 或 artifact 字段。
5. smoke-covered：browser smoke 点击 diff tab 后断言 diff 行可见。

## PV03-P3-36 Run Details evidence tabs

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-36A | evidence tab UI | 已完成。Run Details 证据详情支持 timeline、files、unified diff 三个本地 tab | `npm run smoke:run-details` |
| PV03-P3-36B | i18n and smoke update | 已完成。新增 `events.evidenceDetails` 文案，Run Details smoke 点击 `本次 Diff` 后断言 diff 行 | `node --check scripts/smoke-runner.mjs` |
| PV03-P3-36C | build and docs closeout | 已完成。前端 build 通过，更新统一 backlog、索引和进度记录 | `npm run build`；`git diff --check` |

## 覆盖边界

- 覆盖：Run Details 证据详情 tab 切换、默认 timeline、files/diff 可选、browser smoke 点击 diff。
- 不覆盖：复杂多层 tabs、URL 状态同步、后端 schema、审计导出。
- 不改变：delivery summary、retry summary、validation、context 的展示位置和数据来源。

## 收口结果

`PV03-P3-36A-C` 已全部完成。Run Details 的长证据区现在收敛为轻量 tabs，用户可以按需切换 timeline、files 和 unified diff，减少长任务复盘时的滚动压力。

后续如果继续推进，建议补一个 UI smoke 覆盖 files tab，或者开始复盘 Run Details 内部组件是否需要拆分，降低 `EventsTab.tsx` 的维护压力。
