# P3 第二十一轮执行设计

## 目标

第二十轮已经把多个 optional release smoke 的 UI 单项选择路径纳入 browser smoke。下一步回到 local runner 本身：旧 Web harness 已支持“自动验证失败后重试一次”，但 local runner 路径此前验证失败会直接收尾，和 execution loop 契约不一致。

第二十一轮选择 **local runner 验证失败后单次 retry**。本轮目标是在 local runner 已成功执行、自动验证失败且 execution loop 允许重试时，追加 `retrying` / `execution_retry` 证据，用 `executionLoopRetryMessage` 再跑一次 local runner，并在 final report 中记录 `retry_count=1`。

## 当前依据

- `executionLoopForIntent` 对代码、调试和 UI 任务定义 `max_retries=1`。
- 旧 harness 路径已在验证失败后追加 `execution_retry` 并重跑一次。
- local runner 路径已经有成功、失败 artifact 和 final report 持久化测试。
- local runner 每次 `Run` 会通过 factory 创建 harness，适合在 retry 时重新创建本地 harness。

## 执行原则

1. validation-only：本轮只处理“验证失败后 retry”，不处理 harness 执行异常自动重试。
2. reuse contract：复用现有 `shouldRetryExecutionLoop`、`executionLoopRetryMessage` 和 `webExecutionRetryEvent`。
3. evidence-first：retry 必须留下 `retrying` task_run、`execution_retry`、二次 validation summary 和 `retry_count=1`。
4. bounded：仍然最多重试 1 次，不新增设置项，不改变默认 local runner 开关。
5. compatible：旧 harness retry 测试继续通过，local runner 成功/失败路径继续保持原有事件。

## PV03-P3-32 local runner validation retry

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-32A | local runner retry loop | 已完成。local runner 自动验证失败且 execution loop 允许时，会追加 retry 事件并重跑一次 local runner | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner"` |
| PV03-P3-32B | retry evidence assertions | 已完成。新增测试覆盖二次 local runner 执行、两次 validation summary、`retry_count=1` 和持久化 task_run 状态 | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner|TestHandleStartRetriesOnceAfterValidationFailure"` |
| PV03-P3-32C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，明确第二十一轮已收口 | `git diff --check` |

## 覆盖边界

- 覆盖：local runner 成功执行后验证失败、单次 retry、retry 后验证通过、final report retry_count、持久化 task_run 状态。
- 不覆盖：harness 执行异常重试、真实 provider、真实 release action、无限重试或用户可配置 retry 次数。
- 不改变：local runner 默认仍由设置控制；`local-runner-smoke` 仍是 optional action。

## 收口结果

`PV03-P3-32A-C` 已全部完成。local runner 现在和旧 harness 一样，在自动验证失败且 execution loop 允许时会最多重试一次，并把 retry 过程写入可复盘证据。

后续如果继续推进，建议补 local runner retry 后仍失败的持久化测试，或把 retry 证据在 Run Details 前端展示中做更明确的状态聚合。
