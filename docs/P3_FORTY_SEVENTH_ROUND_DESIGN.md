# P3 第四十七轮执行设计

## 目标

第四十六轮已经完成 `cloud_runner.review_decision`，系统可以说明当前 cloud runner dry-run 为什么 blocked、为什么需要 review、以及下一步该做什么。下一阶段建议继续保持安全边界，选择 **Cloud runner provider adapter readiness contract**。

本轮定义 `PV03-P3-58A-D Cloud runner provider adapter readiness contract`。目标不是接入真实 cloud provider，不上传代码，也不创建远端 package；目标是在 review decision 之后补一层“进入 provider adapter 开发前必须满足的只读契约”，把未来真实 adapter 需要的输入、禁用项、审批点和失败清理要求提前固化。

## 作用

- 防止过早接云：即使 review decision 为 `ready`，也还需要独立的 adapter readiness contract，避免把“人工评审就绪”误读为“可以上传或远端执行”。
- 降低未来返工：先把 provider adapter 需要的字段、状态、错误分类和审批点写成稳定 schema，后续接真实 provider 时不临时发明接口。
- 保护安全边界：继续把 no-upload、no remote write、凭据不落库、文件内容不展示作为硬约束，不因为进入 adapter 设计阶段而放松。
- 提高验收可见性：Run Details、Release preflight 和 audit export 后续可以复用同一份 readiness contract，判断是否具备进入真实 provider adapter 的开发条件。
- 给非代码决策留位置：把“是否允许远端写入”“是否允许上传工作区”“是否绑定真实账号”等问题明确标成需要人工确认的外部决策，而不是让代码默认推进。

## 当前依据

- `cloud_runner.manifest` 已经能生成 dry-run manifest，只记录路径、大小、类型、拒绝原因和摘要，不读取或保存文件内容。
- `cloud_runner.review_decision` 已经能聚合 manifest、no-upload、denied files、readiness gate 和 next action。
- Release preflight 已经能展示 cloud runner 状态、manifest 摘要、review decision 和 rerun plan。
- Audit export 已经有 cloud runner 字段白名单，可以继续追加只读 readiness contract 摘要。

## 执行原则

1. no-upload：本轮不上传代码、不创建远端包、不调用真实 provider。
2. contract-only：只新增 readiness contract、状态推导、测试 fixture 和文档，不新增执行能力。
3. deny-by-default：缺少 manifest、review decision 不 ready、存在 denied files、remote_write 为 true 或凭据来源不明确时，adapter readiness 必须 blocked。
4. explicit approval：任何未来远端写入、真实账号绑定、上传工作区或 provider 凭据使用都必须在 contract 中标为需要人工确认。
5. no secrets：fixture、测试和文档不得包含真实 API key、token、cookie、Bearer value、密码、private value 或文件内容。

## PV03-P3-58 Cloud runner provider adapter readiness contract

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-58A | Adapter readiness schema | 后端生成 `cloud_runner.adapter_readiness`，包含 status、contract_version、required_inputs、blocked_reasons、approval_required、next_action | `go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"` |
| PV03-P3-58B | Readiness gate rules | 基于 `review_decision`、manifest、no-upload、denied files、remote_write 和 provider metadata 推导 blocked / review / ready_for_adapter_design | 同上 |
| PV03-P3-58C | Review surfaces | Run Details 和 Release preflight 展示 adapter readiness 摘要，明确它只是进入 adapter 设计的前置条件，不表示可上传或可远端执行 | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-58D | Fixture and docs closeout | 扩展脱敏 fixture、audit export 兼容测试、统一 backlog、长期复盘和进度记录 | `npm run smoke:run-details-data`、`git diff --check` |

## 建议实现切片

### 58A：Adapter readiness schema

- 在 cloud runner audit map 中新增 `adapter_readiness` 对象。
- 建议字段：
  - `status`: `blocked` / `review` / `ready_for_adapter_design`
  - `contract_version`: number
  - `required_inputs`: string[]
  - `blocked_reasons`: string[]
  - `approval_required`: string[]
  - `next_action`: string
- 只记录元信息和原因，不记录真实 provider 响应、凭据值、文件内容、完整目录树或完整命令输出。

### 58B：Readiness gate rules

- `review_decision.status` 不是 `ready`：`blocked`。
- manifest 缺失或不是 `dry_run_only`：`blocked`。
- `package_manifest_no_upload` 不是 true 或 `remote_write` 为 true：`blocked`。
- denied files 非空：`review`，需要人工确认拒绝原因是否符合预期。
- provider、endpoint、workspace template、network policy 等元信息缺失：`blocked` 或 `review`，不允许进入真实 adapter。
- 所有条件满足时也只到 `ready_for_adapter_design`，不表达为“可上传”或“可远端执行”。

### 58C：Review surfaces

- Run Details 在 Cloud manifest / review decision 附近展示 adapter readiness。
- Release preflight 在 cloud runner 区域展示同一 readiness summary。
- Delivery summary 可加入 `cloud_adapter_readiness_status`，便于 audit export 前快速判断。
- UI 文案明确：该状态只说明是否具备“设计 provider adapter”的前置条件，不代表已经连接 provider。

### 58D：Fixture and docs closeout

- 前端 fixture 覆盖 blocked、review、ready_for_adapter_design 三类状态。
- 后端测试覆盖 audit export 白名单和缺字段降级。
- 文档记录本轮仍不接真实 provider、不上传、不远端写入。

## 覆盖边界

- 覆盖：adapter readiness schema、推导规则、Run Details 展示、Release preflight 展示、audit export 兼容、脱敏 fixture。
- 不覆盖：真实 provider adapter、真实上传、远端执行、远端日志、成本计费、队列调度、provider 凭据配置、文件内容预览。
- 不改变：cloud runner no-upload 策略、local runner 默认关闭策略、release checklist required / optional 规则。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- 前端 smoke：`npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`npm run lint`、`npm run build`、`git diff --check`
- 敏感信息扫描：扫描新增 fixture、代码和文档，确认未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成 `PV03-P3-58A-D` 后，cloud runner 将具备 provider adapter 开发前的只读准入契约：系统可以明确说明当前是否具备进入 adapter 设计的条件、缺少哪些输入、哪些动作必须人工批准，以及为什么仍然不能上传或远端执行。该契约会成为未来真实 provider adapter 的设计前置，而不是执行能力本身。

## 执行结果

### 2026-05-29 收口

- `PV03-P3-58A-D` 已完成：后端输出 `cloud_runner.adapter_readiness`，前端 Run Details、Delivery summary 和 Release preflight 均可见同一份 adapter 准入结论。
- adapter readiness 包含 `status`、`contract_version`、`required_inputs`、`blocked_reasons`、`approval_required` 和 `next_action`。
- 决策规则保持 deny-by-default：review decision 不 ready、manifest 缺失、manifest 不是 dry-run、no-upload 未确认、remote_write 为 true、denied files 非空或 provider metadata 缺失时，不表达为可上传或可远端执行。
- Audit export delivery summary 新增 `cloud_adapter_readiness_status`，final report 保留脱敏后的 required inputs、blocked reasons、approval required 和 next action。
- 脱敏 fixture 与 smoke 覆盖 Run Details 和 Release preflight 的 adapter readiness 展示。
- 本轮没有新增 provider adapter、上传、远端包创建、远端执行或真实 provider 调用路径。

### 验证记录

- `go test -count=1 ./internal/app -run "TestWebCloudRunner|Test.*CloudRunner|Test.*Package.*Manifest|TestWebReleasePreflight|TestWebAuditExport"`
- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run smoke:run-details`
- `npm run smoke:release-optional`
- `npm run build`
- `git diff --check`
- 新增/改动文件敏感信息扫描未发现真实 API key、token、cookie、Bearer value、密码或 private value。
