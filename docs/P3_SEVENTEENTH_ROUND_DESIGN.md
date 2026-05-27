# P3 第十七轮执行设计

## 目标

第十六轮完成后，Run Details 已经能复盘 `unified_diff`。下一个高价值方向是 local runner 扩大灰度验收：当前 local runner 有显式 Go smoke，但它只存在于测试命令里，Health / release checklist 不能直接选择运行。

第十七轮选择 **local runner smoke 接入 release checklist 可选项**。本轮目标不是默认启用 local runner，而是把已有 gated smoke 变成可被 release checklist 显式选择的可选 action，方便发布前或灰度前从统一入口复跑。

## 当前依据

- `local-runner-preflight` 已是可选 release action，只读检查 readiness，不启动任务。
- `TestWebStartLocalRunnerSmoke` 已通过 `ALARIC_LOCAL_RUNNER_SMOKE=1` 显式门禁运行，验证 local runner 事件、final report 和 artifact 可复盘。
- release checklist 已支持 optional action，例如 `frontend-ui-smoke`。
- 当前默认 Web 执行路径仍应保持 `legacy_harness`，不能因为新增 smoke 入口改变默认行为。

## 执行原则

1. opt-in：`local-runner-smoke` 必须显式选择才运行。
2. default-safe：不改变 `local_runner_enabled=false` 的默认设置，也不改变普通 `/api/start` 默认路径。
3. gated：内部仍通过 `ALARIC_LOCAL_RUNNER_SMOKE=1` 运行现有 gated Go smoke。
4. redacted：输出继续走 release runner 的 `vault.ScrubSecrets` 和 `BoundExcerpt`。
5. compatible：optional smoke 失败只能影响 `checklist_status`，不能阻塞 `required_status`。

## PV03-P3-28 local runner smoke release checklist

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-28A | optional action definition | 已完成。新增 `local-runner-smoke` optional release action，不暴露 shell command | `go test -count=1 ./internal/release -run TestDefaultDefinitions` |
| PV03-P3-28B | runner implementation | 已完成。显式选择后运行 gated local runner Go smoke，失败输出脱敏截断，未选择时跳过 | `go test -count=1 ./internal/release -run TestRunnerLocalRunner` |
| PV03-P3-28C | API / preflight compatibility | 已完成。release checklist API 能看到该可选项，optional failure 不阻塞 required preflight | `go test -count=1 ./internal/app -run TestHandleReleaseChecklist` |
| PV03-P3-28D | docs and progress closeout | 已完成。更新 release preflight、local runner 说明、统一 backlog、索引和进度记录 | `git diff --check` |

## 新 action 行为

- ID：`local-runner-smoke`
- 类型：`action`
- required：`false`
- 执行命令：
  - Windows：`set ALARIC_LOCAL_RUNNER_SMOKE=1 && go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v`
  - Unix：`ALARIC_LOCAL_RUNNER_SMOKE=1 go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v`

该 action 只在 release checklist 显式选择 `local-runner-smoke` 时运行。默认读取 checklist、运行 required preflight 或运行其他 selected checks 时不会触发。

## 暂不做

- 不默认启用 local runner。
- 不把 `local-runner-smoke` 设为 required。
- 不启动真实 provider，不连接远端服务，不执行远端写入。
- 不改变 `local-runner-preflight` 的只读定位。
- 不把完整命令输出或原始 artifact 写入文档。

## 收口结果

`PV03-P3-28A-D` 已全部完成。release checklist 现在包含可选项 `local-runner-smoke`，显式选择后会运行已有 gated local runner Web smoke；该项失败不会阻塞 required preflight，但会让整体 checklist 状态显示需要复盘。

后续如果继续扩大灰度，建议补一个真实 Web Health 面板选择 `local-runner-smoke` 的 browser smoke，或增加 local runner 失败恢复 / retry 场景的事件顺序测试。
