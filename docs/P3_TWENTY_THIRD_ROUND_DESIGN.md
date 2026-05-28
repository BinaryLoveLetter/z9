# P3 第二十三轮执行设计

## 目标

第二十二轮已经补齐 local runner retry 后仍失败的持久化测试。下一步是让用户在 Run Details 里不用翻原始事件，也能一眼看懂“本轮是否发生过自动重试、重试后是否解决验证失败”。

第二十三轮选择 **Run Details retry 证据聚合展示**。本轮目标是在现有 Run Details 展开区新增简短的自动重试摘要，消费 final report 的 `retry_count`、最终状态和 validation 状态，并用 browser smoke 覆盖展示。

## 当前依据

- final report 已有 `retry_count` 字段。
- Run Details 已能展示 delivery summary、validation、timeline 和 diff。
- timeline 已能显示 `execution_retry`，但用户需要扫事件列表才能理解重试结果。
- `frontend/scripts/smoke-runner.mjs` 已有 Run Details 脱敏 fixture 和 browser smoke。

## 执行原则

1. visible summary：把 retry 信息提升为一块明确摘要，而不是只显示一个小数字。
2. no new backend fields：只消费现有 `retry_count`、`status` 和 `validation.status`。
3. status-aware：区分 retry 后通过、retry 后仍失败、需要复核三类文案。
4. fixture-only：browser smoke 只用脱敏 fixture，不读取真实数据库或真实任务。
5. compact UI：不新增复杂交互，不挤占 validation 和 timeline 的细节空间。

## PV03-P3-34 Run Details retry summary

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-34A | retry summary UI | 已完成。Run Details 在 `retry_count > 0` 时展示自动重试摘要、次数和验证状态 | `npm run build` |
| PV03-P3-34B | i18n and status text | 已完成。新增中英文 retry summary 文案，覆盖已解决、仍失败和待复核状态 | `npm run build` |
| PV03-P3-34C | smoke and docs closeout | 已完成。Run Details browser smoke fixture 增加 `retry_count=1` 并断言摘要可见，更新文档和进度 | `npm run smoke:run-details` |

## 覆盖边界

- 覆盖：Run Details 展开区自动重试摘要、retry 次数、验证状态、retry 后仍失败文案。
- 不覆盖：真实任务、真实 provider、后端 retry 行为、复杂 retry 历史列表。
- 不改变：final report schema、timeline 展示、delivery summary 和 validation 原有内容。

## 收口结果

`PV03-P3-34A-C` 已全部完成。Run Details 现在能在有 `retry_count` 时展示自动重试摘要，用户不需要翻 timeline 就能知道重试是否把验证失败解决。

后续如果继续推进，建议复盘 Run Details 的信息密度，把 delivery summary、validation、retry、diff 和 timeline 的展示顺序做一次面向真实使用的整理。
