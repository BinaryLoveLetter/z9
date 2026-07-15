# Local Runner 默认启用与发布验证说明

## 当前结论

local runner 面向当前私人自用场景默认启用。`defaultSettings()` 将 `local_runner_enabled` 设为 `true`；设置文件不存在或旧版设置没有该字段时，release preflight 也按相同默认值判断。

local runner 是既有 local harness 的 Runner 适配层，仍安装同一套 Web permission broker，并保留 policy snapshot、环境包、验证和审计证据。它不会启用 cloud runner、上传代码或扩大远端写入权限。当前配置为 `local_runner_enabled=false` 时，普通 Web 任务会回退到 legacy Web harness，并在 `runner_plan` 中记录 `fallback_to=web_harness` 和 `fallback_reason=runner_execution_not_enabled`；该值可能是主动降级，也可能是旧配置遗留，需要人工复核。

## 已具备的证据

- `/api/start` 会生成 `runner_plan`，记录 `target_kind`、`execution_mode`、`fallback_to`、`fallback_reason` 和 `environment_package_version`。
- Run Details 会展示 runner context，能区分 `legacy_harness`、`local_runner` 和回退原因。
- audit export 的 `final_report.runner_plan` 和 `delivery_summary` 都会保留 runner mode 与 fallback 元信息。
- Settings API 覆盖 `local_runner_enabled`，默认值为 `true`；显式修改后会写入 `.alaric/settings.json`。
- release checklist 已新增 `local-runner-preflight`，只读检查默认执行链路的前置条件，不启动任务。
- release checklist 已新增可选 action `local-runner-smoke`，显式选择后会设置 `ALARIC_LOCAL_RUNNER_SMOKE=1` 并运行 gated local runner Web smoke。
- 显式 smoke `TestWebStartLocalRunnerSmoke` 会在环境变量 `ALARIC_LOCAL_RUNNER_SMOKE=1` 时运行，并确认 local runner 事件、final report 和 artifact 可复盘。
- 第四十三轮已新增 local runner 灰度验收样本矩阵，覆盖 happy path、validation failed、retry resolved、retry failed、artifact missing 和 runner unavailable，并用 focused Go 测试固化事件顺序和 fallback 证据。

## 默认启用验收条件

发布前至少需要同时满足以下条件：

1. 工作目录已配置，并且最好是 Git 仓库。
2. `.alaric/settings.json` 不存在或未包含该字段时按 `local_runner_enabled=true` 处理；当前值为 `false` 时降级到 legacy harness，并复核它是主动配置还是旧配置遗留。
3. `runner_plan` 能稳定生成，`environment_package_version` 为 `1`。
4. release checklist 中 `git-diff-check` 和 `secret-scan` 可用。
5. `local-runner-preflight` 在默认配置下通过；配置为 `false` 时可返回 skipped，但必须说明其来源待复核并进入 review。
6. 显式 local runner smoke 通过，可以通过命令行环境变量运行，也可以在 release checklist 中选择 `local-runner-smoke`。
7. Run Details 和 audit export 都能看到本次 run 的执行模式、fallback 信息、final report 和 run artifact。
8. 验收记录中不包含真实 API key、token、cookie、Bearer value、密码或私密值。

## 安全与降级边界

- local runner 继续复用 existing harness 与 Web permission broker；默认开启不改变审批规则、sandbox policy 或敏感信息边界。
- release checklist 的 preflight 是只读检查，不代表真实任务已在当前机器完成 smoke；真实执行验证仍由显式 `local-runner-smoke` 完成。
- `local_runner_enabled=false` 可作为排障和兼容开关，但现存值也可能来自旧配置；它不是默认发布配置，不能自动归因为用户主动选择。
- cloud runner 仍保持 no-upload / no remote write；不要把本地默认开启误解成完整远端执行能力。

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

- `local_runner_enabled=true`；设置文件缺失时应明确说明采用默认 `true`。
- `environment_package: version=1`。
- `validation_strategy: git-diff-check and secret-scan available`。
- `decision: local runner enabled by default; ready for optional verification smoke`；配置为 `false` 时则说明 `local runner disabled by current settings`，并提示复核主动配置或旧配置遗留。

需要跑显式 local runner 任务 smoke 时，再选择可选项 `local-runner-smoke`。该项失败不会阻塞 required preflight，但真实 local runner 执行链路必须保持 review，不能标记为已验证。

## 验收结果判定

- 默认执行链路可发布复核：preflight 通过、按风险需要运行的 `local-runner-smoke` 通过、Run Details 和 audit export 均能复盘 runner 信息。
- 配置降级 review：`local_runner_enabled=false` 时 preflight skipped，确认它是有意设置还是旧配置遗留，并验证 legacy fallback 证据。
- 验证不足：显式 smoke 未跑或 audit 证据缺失时，不把真实执行链路标记为已验证。
- 必须阻断：发现真实凭据进入 diff、日志、事件、审计包或文档。
