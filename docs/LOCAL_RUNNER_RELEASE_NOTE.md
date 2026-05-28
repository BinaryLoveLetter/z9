# Local Runner 扩大灰度说明

## 当前结论

local runner 已具备显式灰度验证路径，但当前仍不默认启用。

原因是当前证据只证明“在显式开关和受控 smoke 下可复盘”，还没有达到“所有普通 Web 任务默认切到 local runner”的发布条件。默认路径继续使用 legacy Web harness，并在 `runner_plan` 中记录 `fallback_to=web_harness` 和 `fallback_reason=runner_execution_not_enabled`。

## 已具备的证据

- `/api/start` 会生成 `runner_plan`，记录 `target_kind`、`execution_mode`、`fallback_to`、`fallback_reason` 和 `environment_package_version`。
- Run Details 会展示 runner context，能区分 `legacy_harness`、`local_runner` 和回退原因。
- audit export 的 `final_report.runner_plan` 和 `delivery_summary` 都会保留 runner mode 与 fallback 元信息。
- Settings API 覆盖 `local_runner_enabled`，默认值为 `false`，开启后会写入 `.alaric/settings.json`。
- release checklist 已新增可选 action `local-runner-preflight`，只读检查扩大灰度前置条件，不启动任务。
- release checklist 已新增可选 action `local-runner-smoke`，显式选择后会设置 `ALARIC_LOCAL_RUNNER_SMOKE=1` 并运行 gated local runner Web smoke。
- 显式 smoke `TestWebStartLocalRunnerSmoke` 会在环境变量 `ALARIC_LOCAL_RUNNER_SMOKE=1` 时运行，并确认 local runner 事件、final report 和 artifact 可复盘。
- 第四十三轮已新增 local runner 灰度验收样本矩阵，覆盖 happy path、validation failed、retry resolved、retry failed、artifact missing 和 runner unavailable，并用 focused Go 测试固化事件顺序和 fallback 证据。

## 扩大灰度准入条件

扩大使用面前至少需要同时满足以下条件：

1. 工作目录已配置，并且最好是 Git 仓库。
2. `.alaric/settings.json` 中 `local_runner_enabled=true` 仅用于显式灰度，不作为默认发布配置。
3. `runner_plan` 能稳定生成，`environment_package_version` 为 `1`。
4. release checklist 中 `git-diff-check` 和 `secret-scan` 可用。
5. `local-runner-preflight` 通过，或在开关关闭时明确返回 skipped 并说明不适合默认启用。
6. 显式 local runner smoke 通过，可以通过命令行环境变量运行，也可以在 release checklist 中选择 `local-runner-smoke`。
7. Run Details 和 audit export 都能看到本次 run 的执行模式、fallback 信息、final report 和 run artifact。
8. 验收记录中不包含真实 API key、token、cookie、Bearer value、密码或私密值。

## 暂不默认启用的原因

- local runner 当前仍是灰度路径，默认切换会改变普通 Web 任务的执行后端。
- 现有 release checklist 的 preflight 是只读检查，不代表真实任务已在当前机器完成 smoke。
- fallback、事件顺序和审计证据已经补齐，但还需要更多真实任务样本确认 artifact 复盘在更多任务类型下足够稳定。
- cloud runner 仍是 stub，不应把 local runner 的灰度能力误解成完整远端执行能力。

## 手动 smoke 步骤

基础检查：

```powershell
go test -count=1 ./internal/app ./internal/release -run "Test.*LocalRunner|Test.*Checklist"
```

显式 local runner smoke：

```powershell
$env:ALARIC_LOCAL_RUNNER_SMOKE="1"
go test -count=1 ./internal/app -run TestWebStartLocalRunnerSmoke -v
Remove-Item Env:\ALARIC_LOCAL_RUNNER_SMOKE
```

发布前建议同时跑：

```powershell
git diff --check
```

如果需要通过 Web Health 面板验收，运行 release checklist 时选择可选项 `local-runner-preflight`，并确认输出包含：

- `local_runner_enabled=true` 或明确说明默认关闭。
- `environment_package: version=1`。
- `validation_strategy: git-diff-check and secret-scan available`。
- `decision: ready for explicit local runner smoke` 或 `decision: not ready for default enable`。

需要跑显式 local runner 任务 smoke 时，再选择可选项 `local-runner-smoke`。该项失败不会阻塞 required preflight，但说明 local runner 暂不适合扩大灰度。

## 验收结果判定

- 可以继续扩大灰度：preflight 通过、`local-runner-smoke` 或命令行显式 smoke 通过、Run Details 和 audit export 均能复盘 runner 信息。
- 保持默认关闭：settings 缺失、`local_runner_enabled=false`、显式 smoke 未跑、或 audit 证据缺失。
- 必须阻断：发现真实凭据进入 diff、日志、事件、审计包或文档。
