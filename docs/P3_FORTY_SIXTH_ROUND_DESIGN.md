# P3 第四十六轮执行设计

## 目标

第四十五轮已经让 cloud runner dry-run manifest 进入 Run Details 和 Release preflight 的用户复盘路径。下一阶段建议选择 **Cloud runner review decision gate**。

本轮定义 `PV03-P3-57A-D Cloud runner review decision gate`。目标不是接入真实 cloud provider，不上传代码，也不创建远端 package；目标是在 manifest 可见之后，补一层结构化复核结论，让系统能明确表达“当前只是 dry-run 预览”“哪些原因阻止进入 provider adapter”“是否具备下一阶段人工评审条件”。

## 作用

- 防止误推进：manifest 可见不等于允许上传或远端执行，本轮把复核结论单独建模，避免后续 adapter 接入时跳过人工判断。
- 降低决策成本：把 allowed / denied 计数、no-upload、blocked reasons、review status 和 next action 聚合成一个稳定 decision summary。
- 保持审计闭环：Run Details、Release preflight 和 audit export 都能看到同一份 review decision，减少前后端口径不一致。
- 为真实 provider 做前置门禁：未来即使接入 provider adapter，也必须先检查 decision gate，而不是直接使用 manifest。
- 保持安全边界：本轮只新增状态、原因和建议动作，不保存文件内容、不保存真实凭据、不执行上传、不调用远端服务。

## 当前依据

- `cloud_runner.manifest.summary` 已包含 `status`、allowed / denied 计数、总大小、截断状态和 next action。
- `package_manifest_status=dry_run_only` 与 `package_manifest_no_upload=true` 已进入后端 audit map、Run Details、Release preflight 和前端 smoke fixture。
- Release preflight 已有 `cloud_runner` 和 `rerun_plan` 展示区，可扩展 review decision 摘要。
- Audit export 已有 cloud runner 字段白名单，可继续追加安全的 decision 字段。

## 执行原则

1. no-upload：本轮不上传代码、不创建远端包、不调用真实 provider。
2. decision-only：只新增 review decision 状态、原因、建议动作和审计字段，不新增执行能力。
3. deny-by-default：缺少 manifest、no-upload 不为 true、存在 denied files 或 readiness gate blocked 时，decision 必须是 blocked / review，而不是 ready。
4. compatible：缺少 review decision 时，旧 Run Details、Release preflight 和 audit export 正常降级。
5. no secrets：fixture、文案、测试和文档不得包含真实 API key、token、cookie、Bearer value、密码、private value 或文件内容。

## PV03-P3-57 Cloud runner review decision gate

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-57A | Review decision schema | 后端生成 `cloud_runner.review_decision`，包含 status、reasons、required_actions、no_upload_confirmed、manifest_status 和 next_action | `go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"` |
| PV03-P3-57B | Gate aggregation rules | 基于 manifest、no-upload、denied files、readiness gate 和 provider config 推导 blocked / review / ready，不满足条件时 deny-by-default | 同上 |
| PV03-P3-57C | User review surfaces | Run Details 和 Release preflight 展示 review decision，不新增独立大页面，不展示文件内容 | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-57D | Fixture and docs closeout | 扩展脱敏 fixture、audit export 兼容测试、统一 backlog、长期复盘和进度记录 | `npm run smoke:run-details-data`、`git diff --check` |

## 建议实现切片

### 57A：Review decision schema

- 在 cloud runner audit map 中新增 `review_decision` 对象。
- 建议字段：
  - `status`: `blocked` / `review` / `ready`
  - `no_upload_confirmed`: boolean
  - `manifest_status`: string
  - `reasons`: string[]
  - `required_actions`: string[]
  - `next_action`: string
- 只记录状态和原因，不记录文件内容、完整路径树、真实 provider 响应或命令输出。

### 57B：Gate aggregation rules

- no-upload 不为 true：`blocked`。
- manifest 缺失：`blocked` 或 `review`，并提示先生成 dry-run manifest。
- denied files 非空：`review`，要求人工确认拒绝原因。
- cloud readiness gate blocked：`blocked`，不允许进入 provider adapter。
- 所有 dry-run 条件满足也只能到 `review` 或 `ready_for_manual_review`，不能表达为“可上传”。

### 57C：User review surfaces

- Run Details 在 manifest 摘要附近展示 review decision。
- Release preflight 在 cloud runner 区域展示同一 decision summary。
- UI 文案明确：该 decision 只是进入下一阶段评审的门禁，不代表已经连接 provider 或可以远端执行。

### 57D：Fixture and docs closeout

- 前端 fixture 覆盖：manifest 缺失、no-upload true、denied files 非空、blocked readiness、ready for manual review。
- 后端测试覆盖 audit export 白名单和缺字段降级。
- 文档记录本轮仍不接真实 provider、不上传、不远端写入。

## 覆盖边界

- 覆盖：review decision schema、推导规则、Run Details 展示、Release preflight 展示、audit export 兼容、脱敏 fixture。
- 不覆盖：真实 provider adapter、真实上传、远端执行、远端日志、成本计费、队列调度、provider 凭据配置、文件内容预览。
- 不改变：cloud runner no-upload 策略、local runner 默认关闭策略、release checklist required / optional 规则。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- 前端 smoke：`npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`npm run lint`、`npm run build`、`git diff --check`
- 敏感信息扫描：扫描新增 fixture、代码和文档，确认未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成 `PV03-P3-57A-D` 后，cloud runner 将具备 provider adapter 接入前的结构化复核门禁：系统可以清楚说明当前为什么 blocked、为什么需要 review、下一步该做什么，以及为什么仍然不能上传或远端执行。该门禁会成为未来真实 provider adapter 的前置条件，而不是执行能力本身。
