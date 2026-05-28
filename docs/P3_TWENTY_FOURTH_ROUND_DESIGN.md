# P3 第二十四轮执行设计

## 目标

第二十三轮已经在 Run Details 中新增自动重试摘要。继续打磨 Run Details 时，最小但有效的改动是调整展开后的阅读顺序：先让用户看到交付结论，再看 retry 和验证，再进入上下文、timeline、diff 等证据细节。

第二十四轮选择 **Run Details 信息顺序整理**。本轮目标是不改变数据、不新增后端字段，只把现有区块顺序调整为更适合真实复盘的路径。

## 当前依据

- Run Details 已包含 delivery summary、retry summary、validation、context、timeline、files、unified diff 等区块。
- 旧顺序里 retry 和 context 先于 delivery summary，展开后第一眼会先看到过程碎片。
- `npm run smoke:run-details` 已能覆盖 Run Details 展开和关键文本可见。

## 执行原则

1. conclusion-first：交付摘要排在证据区块前面，先给用户判断。
2. retry-near-validation：自动重试摘要紧跟交付摘要，并位于 validation 详情之前。
3. context-after-result：运行上下文移到验证之后，避免打断结果阅读。
4. no schema change：不改后端，不改 final report，不改 artifact schema。
5. smoke-covered：继续用 Run Details browser smoke 覆盖页面可见性。

## PV03-P3-35 Run Details information order

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-35A | reorder detail sections | 已完成。Run Details 展开顺序调整为状态条、delivery summary、retry summary、validation、context、timeline/diff | `npm run smoke:run-details` |
| PV03-P3-35B | build compatibility | 已完成。保持 JSX 类型和生产 build 通过 | `npm run build` |
| PV03-P3-35C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details 展开区块的展示顺序和现有 smoke 可见性。
- 不覆盖：视觉重设计、折叠/展开子区块、后端字段、真实数据库。
- 不改变：delivery summary、retry summary、validation、timeline、diff 的内容和 schema。

## 收口结果

`PV03-P3-35A-C` 已全部完成。Run Details 现在更像复盘报告：先看结论，再看 retry 和验证，最后看上下文与证据细节。

后续如果继续推进，建议考虑把 timeline、files、unified diff 做成更明确的子分组或轻量 tabs，进一步降低长任务复盘时的滚动压力。
