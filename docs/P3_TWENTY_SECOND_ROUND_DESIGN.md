# P3 第二十二轮执行设计

## 目标

第二十一轮已经让 local runner 在自动验证失败后最多重试一次，并记录 `retry_count=1`。还缺一个反向闭环：如果 retry 后验证仍然失败，系统必须保持失败状态，而不是因为重试执行成功就误报完成。

第二十二轮选择 **local runner retry 后仍失败的持久化测试**。本轮目标是不改生产行为，只补 focused Go 测试，确认 retry 后第二次 validation 仍失败时，轮询事件和数据库持久化都保留 `failed` final report、`retry_count=1` 和 `retrying -> failed` task_run 证据。

## 当前依据

- `startLocalRunnerWebRun` 已在验证失败且 execution loop 允许时重跑一次 local runner。
- final report 已使用 retry 后的 `finalChecklist` 判断最终状态。
- `TestWebStartLocalRunnerRetriesOnceAfterValidationFailure` 已覆盖 retry 后验证通过路径。
- 仍需要覆盖 retry 后验证继续失败路径，防止未来改动误把执行成功当成整轮成功。

## 执行原则

1. test-only：本轮只补测试，不改生产行为。
2. failure-first：断言重点是最终失败状态、失败 validation summary 和持久化 final report。
3. retry evidence：必须确认只重试一次，并记录 `execution_retry` 与 `retry_count=1`。
4. persistence：轮询事件和数据库 session events 都要能复盘失败结果。
5. secret-safe：测试只使用 fake harness 和固定 validation runner，不读取真实凭据。

## PV03-P3-33 local runner retry failure evidence

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-33A | retry failed validation test | 已完成。新增 local runner retry 后验证仍失败的 focused Go 测试 | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner"` |
| PV03-P3-33B | persisted failure assertions | 已完成。断言轮询和数据库持久化 final report 均为 failed，且 `retry_count=1` | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner"` |
| PV03-P3-33C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，明确第二十二轮已收口 | `git diff --check` |

## 覆盖边界

- 覆盖：local runner retry 后 validation 仍失败、最终 failed final report、`retry_count=1`、持久化 task_run 状态。
- 不覆盖：真实 provider、真实 release action、harness 执行异常 retry、Run Details 前端聚合展示。
- 不改变：生产 retry 逻辑、local runner 默认开关和 optional release smoke 行为。

## 收口结果

`PV03-P3-33A-C` 已全部完成。local runner retry 现在同时有“retry 后通过”和“retry 后仍失败”的回归证据，避免未来状态判断回退。

后续如果继续推进，建议把 retry 证据在 Run Details 前端展示中做更明确的状态聚合，方便用户不看原始事件也能理解发生过一次自动重试。
