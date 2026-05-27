# P3 第十九轮执行设计

## 目标

第十八轮已经覆盖 Health 面板显式选择 `local-runner-smoke` 的 browser smoke。继续扩大 local runner 灰度前，还需要确认失败路径不是只在内存里报错，而是能被 Run Details、审计事件和后续复盘稳定看到。

第十九轮选择 **local runner 失败证据持久化测试**。本轮目标是在不启动真实 provider、不运行真实远端任务的前提下，用 fake harness 注入失败，验证 Web `/api/start` 的 local runner 路径会产生失败状态、runner event metadata、失败 final report 和失败 runner artifact。

## 当前依据

- `TestWebStartUsesLocalRunnerWhenEnabled` 已覆盖 local runner 成功路径。
- `startLocalRunnerWebRun` 在 `local.Run` 返回错误时会追加 error、failed task_run、failed final report 和 status event。
- `runner.LocalRunner.Run` 在 harness 失败时会保存 `StatusFailed` artifact，并发出 `EventFailed`。
- `webRunnerEventToSessionEvents` 会把 `EventArtifactReady` 转成 `run_artifact` timeline 事件。

## 执行原则

1. fake-only：只用测试 fake harness 注入错误，不调用真实 provider 或真实命令执行链路。
2. evidence-first：断言重点放在可复盘证据，包括 task_run、final_report 和 run_artifact。
3. no behavior change：本轮只补测试 fixture 和覆盖，不改变 local runner 生产行为。
4. no retry guess：当前 local runner 没有执行重试契约，本轮不臆造 retry 语义，先把失败恢复证据闭环。
5. secret-safe：测试错误信息使用固定脱敏文本，不包含 API key、token、路径私密值或远端响应。

## PV03-P3-30 local runner failure evidence

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-30A | failure fixture | 已完成。`fakeWebHarness` 支持注入 `runErr`，失败时发出 harness error 并返回错误 | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner"` |
| PV03-P3-30B | failed report/artifact assertions | 已完成。新增 Web local runner 失败路径测试，覆盖轮询事件、持久化 final report 和 timeline artifact | `go test -count=1 ./internal/app -run "TestWebStart.*LocalRunner"` |
| PV03-P3-30C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，明确第十九轮已收口 | `git diff --check` |

## 覆盖边界

- 覆盖：local runner 启用后的 harness 失败、`planning/executing/failed` task_run 状态、`runner_event=failed` metadata、失败 final report、失败 runner artifact timeline。
- 不覆盖：真实 local runner smoke、真实 provider、真实命令输出、远端写入、自动 retry 策略。
- 不改变：默认 Web 执行路径仍按设置选择；`local-runner-smoke` 仍是 optional action。

## 收口结果

`PV03-P3-30A-C` 已全部完成。local runner 失败路径现在有 focused Go 测试保证：即使 harness 返回错误，Web 轮询和数据库持久化也能留下失败报告和失败 artifact，便于后续 Run Details / 审计复盘。

后续如果继续推进，建议选择两条之一：一是设计真实 retry 策略及其验收标准；二是把更多 optional release smoke 的 UI 选择路径合并到统一 browser smoke，降低发布前人工核对成本。
