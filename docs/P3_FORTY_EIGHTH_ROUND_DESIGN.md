# P3 第四十八轮执行设计

## 目标

第四十七轮已经完成 `cloud_runner.adapter_readiness`，系统可以说明 cloud runner 是否具备进入 provider adapter 设计的条件。下一阶段建议继续保持只读边界，选择 **Cloud runner provider adapter approval preview**。

本轮定义 `PV03-P3-59A-D Cloud runner provider adapter approval preview`。目标不是接入真实 cloud provider，不上传代码，不创建远端 package，也不执行远端任务；目标是在 adapter readiness 之后补一层“人工审批链路预览”，让系统能提前展示未来真实 provider adapter 会要求用户确认哪些高风险动作、每个动作为什么需要确认、当前是否可进入审批准备。

## 作用

- 把人的确认权前置：未来真实 provider adapter 涉及上传、远端执行、凭据使用、远端写入和费用风险，本轮先把这些审批项建模为只读 preview。
- 避免默认放权：即使 adapter readiness 为 `ready_for_adapter_design`，也不能默认允许远端动作；必须先生成 approval preview，并明确哪些动作仍需人工批准。
- 降低误操作风险：把 `workspace_upload`、`provider_credentials`、`remote_execution`、`remote_write`、`cost_and_quota` 等审批点统一展示，避免后续在 UI 或后端各自散落实现。
- 改善非代码验收：用户不懂代码也能从 Run Details / Release preflight 里看到“未来要我确认什么”和“现在为什么还不能执行”。
- 给真实 adapter 留接口边界：后续如果要实现 provider adapter，只能消费 approval preview 的结论，而不能绕过它直接执行。

## 当前依据

- `cloud_runner.manifest` 已记录 dry-run manifest 摘要和 no-upload 边界。
- `cloud_runner.review_decision` 已说明 manifest / readiness gate 是否可进入人工评审。
- `cloud_runner.adapter_readiness` 已说明是否具备进入 provider adapter 设计的只读准入条件，并列出 `approval_required`。
- Run Details、Release preflight 和 audit export 已能展示 cloud runner 的 manifest、review decision 和 adapter readiness。

## 执行原则

1. preview-only：只生成审批预览，不生成真实审批 token，不保存用户确认，不执行任何远端动作。
2. no-upload：本轮不上传代码、不创建远端包、不调用真实 provider。
3. deny-by-default：adapter readiness 不是 `ready_for_adapter_design` 时，approval preview 必须是 blocked。
4. explicit-risk：每个审批项必须包含 reason、risk、required 状态和 next_action，不能只展示一个布尔值。
5. no secrets：fixture、测试和文档不得包含真实 API key、token、cookie、Bearer value、密码、private value 或文件内容。

## PV03-P3-59 Cloud runner provider adapter approval preview

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-59A | Approval preview schema | 后端生成 `cloud_runner.approval_preview`，包含 status、items、blocked_reasons、next_action 和 preview_only | `go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"` |
| PV03-P3-59B | Approval item rules | 基于 adapter readiness、approval_required、remote_write、manifest 和 provider metadata 推导审批项，不满足条件时 blocked | 同上 |
| PV03-P3-59C | User review surfaces | Run Details 和 Release preflight 展示 approval preview，不新增执行按钮，不保存确认状态 | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-59D | Fixture and docs closeout | 扩展脱敏 fixture、audit export 兼容测试、统一 backlog、长期复盘和进度记录 | `npm run smoke:run-details-data`、`git diff --check` |

## 建议实现切片

### 59A：Approval preview schema

- 在 cloud runner audit map 中新增 `approval_preview` 对象。
- 建议字段：
  - `status`: `blocked` / `review` / `ready_for_manual_approval`
  - `preview_only`: boolean，固定为 true
  - `items`: approval item[]
  - `blocked_reasons`: string[]
  - `next_action`: string
- approval item 建议字段：
  - `id`: `workspace_upload` / `provider_credentials` / `remote_execution` / `remote_write` / `cost_and_quota`
  - `required`: boolean
  - `status`: `blocked` / `required` / `not_applicable`
  - `reason`: string
  - `risk`: string
  - `next_action`: string

### 59B：Approval item rules

- adapter readiness 缺失或不是 `ready_for_adapter_design`：approval preview `blocked`。
- `approval_required` 中出现的项必须进入 `items`，并标为 `required`。
- `remote_write` 为 true：`remote_write` 项保持 blocked，并说明当前不允许远端写入。
- manifest 缺失或 no-upload 不明确：`workspace_upload` 项 blocked。
- provider metadata / required env 不完整：`provider_credentials` 项 blocked。
- 所有项满足只读预览条件时，也只能进入 `ready_for_manual_approval`，不代表已经批准。

### 59C：User review surfaces

- Run Details 在 adapter readiness 附近展示 approval preview。
- Release preflight 在 cloud runner 区域展示 approval preview 摘要。
- Delivery summary 可加入 `cloud_approval_preview_status`，便于导出前快速判断。
- UI 不新增“批准”“执行”“上传”按钮，只展示预览和 next action。

### 59D：Fixture and docs closeout

- 前端 fixture 覆盖 blocked、review、ready_for_manual_approval 三类状态。
- 后端测试覆盖 audit export 白名单和缺字段降级。
- 文档记录本轮仍不接真实 provider、不上传、不远端写入、不保存用户确认。

## 覆盖边界

- 覆盖：approval preview schema、审批项推导规则、Run Details 展示、Release preflight 展示、audit export 兼容、脱敏 fixture。
- 不覆盖：真实审批提交、真实 provider adapter、真实上传、远端执行、远端日志、成本计费、队列调度、provider 凭据配置、文件内容预览。
- 不改变：cloud runner no-upload 策略、local runner 默认关闭策略、release checklist required / optional 规则。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- 前端 smoke：`npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`npm run lint`、`npm run build`、`git diff --check`
- 敏感信息扫描：扫描新增 fixture、代码和文档，确认未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成 `PV03-P3-59A-D` 后，cloud runner 将具备 provider adapter 前的人工审批预览：系统可以明确展示未来真实 adapter 会要求用户确认哪些高风险动作、每项风险是什么、当前为什么 blocked 或 ready for manual approval。该能力仍然只是只读预览，不是执行能力，也不是授权存储。

## 执行结果

`PV03-P3-59A-D` 已完成。后端已经输出 `cloud_runner.approval_preview`，字段包含 `status`、`preview_only`、`items`、`blocked_reasons` 和 `next_action`，并进入 cloud runner audit map、final report、release preflight 与 audit export。

本轮保持 preview-only：没有新增真实审批提交、provider adapter、上传、远端包创建、远端执行、远端写入或真实 provider 调用。即使达到 `ready_for_manual_approval`，也只表示可进入人工审批复核，不表示已经批准。

## 验证结果

- `go test -count=1 ./internal/app -run "TestWebCloudRunner|Test.*CloudRunner|Test.*Package.*Manifest|TestWebReleasePreflight|TestWebAuditExport"`
- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run smoke:run-details`
- `npm run smoke:release-optional`
- `npm run build`

当前没有已策划但未完成的 P3 第四十八轮编号任务。下一阶段建议策划 P3 第四十九轮，优先做 approval preview compatibility hardening 或 provider adapter contract fixture matrix，只验证兼容与降级边界，不扩大真实 provider、上传、远端写入或默认 local runner 范围。
