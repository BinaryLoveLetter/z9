# P3 第四十九轮执行设计

## 目标

第四十八轮已经完成 `cloud_runner.approval_preview`，系统可以说明未来真实 provider adapter 会要求用户确认哪些高风险动作。下一阶段建议在不上传、不远端执行、不保存审批结果的前提下，开始把用户本机已有 key 纳入只读验证链路，选择 **Cloud runner no-upload provider handshake with local key metadata**。

本轮定义 `PV03-P3-60A-D Cloud runner no-upload provider handshake with local key metadata`。目标不是接入真实远端执行，也不是创建 provider adapter，而是把现有 `config.ProbeCloudRunnerHandshake` 和 `cloud_runner.required_env` 变成更清晰的本地只读握手流程：只检查环境变量是否存在、provider endpoint 是否可识别、handshake 响应是否可解析、能力枚举是否满足，并把结果脱敏展示到 Run Details、Release preflight 和 audit export。

## 作用

- 开始利用用户本机 key：允许通过本机环境变量参与只读 handshake，但仓库、文档、日志和 fixture 只记录变量名与布尔状态，不记录值。
- 降低真实接入风险：在上传和远端执行前，先验证 endpoint、协议版本、capability probe、timeout、auth / capacity / invalid response 分类是否稳定。
- 让用户看到 key 是否“可用”：非技术用户可以在 Run Details / Release preflight 看到 `handshake_status`、`handshake_reason`、capabilities 和 next action，而不是只看到“未配置”。
- 复用现有契约：继续使用 `CloudRunnerConfig.required_env`、`BuildCloudRunnerHandshakeRequest`、`ProbeCloudRunnerHandshake` 和已有 audit 字段，不发明新的密钥存储方式。
- 保持安全边界：handshake 不包含 prompt、messages、diff、文件内容、shell 输出、完整目录树、凭据值或审批确认。

## 当前依据

- `internal/config/cloud_runner.go` 已有 secret-free `CloudRunnerConfig`、`required_env` 和 readiness gate。
- `internal/config/cloud_handshake.go` 已有 `BuildCloudRunnerHandshakeRequest`、`ProbeCloudRunnerHandshake`、超时、错误分类和响应脱敏。
- `internal/app/web_capability_plan.go` 已能把 `CloudRunnerHandshakeResult` 映射为 `handshake_status`、`handshake_reason`、`handshake_capabilities`、`handshake_message` 和 `handshake_next_action`。
- Run Details、Release preflight 和 audit export 已经能消费 handshake 摘要字段。
- 第四十八轮已经建立 approval preview，后续真实 provider 不能绕过该预览。

## 执行原则

1. key-local-only：key 只允许从本机环境变量或本地忽略配置读取，不写入仓库。
2. no secret value：请求、响应、日志、文档、测试 fixture 和 audit export 不记录任何 key 值、token、cookie、Bearer value、密码或 private value。
3. no-upload：handshake 不上传代码，不创建远端 package，不发送 diff，不发送文件内容。
4. no-execution：handshake 不创建远端任务，不执行远端命令，不写远端状态。
5. deny-by-default：readiness gate 不 ready 时不得发起网络 handshake。
6. short-timeout：handshake 使用短超时，不做自动重试。
7. approval-preview-required：handshake ready 也不代表批准上传或执行，只能让 approval preview 进入更明确的人工复核状态。

## PV03-P3-60 Cloud runner no-upload provider handshake with local key metadata

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-60A | Handshake execution gate | 后端明确只有 cloud runner metadata 完整、required env 存在、remote_write=false 时才允许执行 handshake；否则返回 blocked 且不触网 | `go test -count=1 ./internal/config ./internal/app -run "Test.*CloudRunner.*Handshake|Test.*CloudRunner"` |
| PV03-P3-60B | Local key metadata audit | audit map 增加 required env presence 摘要或复用现有 `permission_status`，只显示变量名和是否存在，不显示值 | 同上 |
| PV03-P3-60C | Review surfaces hardening | Run Details / Release preflight 对 handshake ready、auth_missing、timeout、capacity_unavailable、invalid_response 的展示更清晰，并和 approval preview 并列 | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-60D | Fixture and docs closeout | 扩展 mock handshake fixture、audit export 兼容测试和文档，覆盖 ready / blocked / unavailable，不使用真实 key | `npm run smoke:run-details-data`、`npm run lint`、`npm run build`、`git diff --check` |

## 建议实现切片

### 60A：Handshake execution gate

- 复核当前 `ProbeCloudRunnerHandshake` 是否已经在 readiness gate 不 ready 时阻断网络请求。
- 如需接入 Web capability plan，只允许在配置显式启用 cloud runner 且 required env 全部存在时执行。
- handshake 失败必须分类为 `blocked`、`unavailable` 或 `ready`，不得 panic，不得吞异常。

### 60B：Local key metadata audit

- 保留 `required_env` 变量名列表。
- 输出 required env presence 时只允许 `name -> true/false` 或汇总计数。
- 若用户本机 key 存在，只记录 `required_env_present` 或 `permission_status=required_env_present`，不记录值。
- endpoint 输出继续使用脱敏后的 endpoint 或 endpoint_host，不保留 query secret、userinfo 或 fragment。

### 60C：Review surfaces hardening

- Run Details 中把 handshake 摘要和 approval preview 关联展示：handshake ready 只说明 provider 可识别，不代表可上传或可执行。
- Release preflight 中展示 handshake reason 对下一步的影响，例如 `auth_missing` 提示检查本机环境变量，`timeout` 提示稍后重试或缩短 endpoint 链路。
- Delivery summary 保持紧凑，只展示 status / reason / next action，不展示请求体。
- UI 不新增“执行”“上传”“批准”按钮。

### 60D：Fixture and docs closeout

- mock server 覆盖 ready、401/403、429/503、invalid JSON、timeout 和 provider error。
- smoke fixture 只放 fake endpoint、fake env name、脱敏能力枚举和错误分类。
- 文档记录真实 key 的推荐使用方式：用户自己放在本机环境变量中，仓库只配置变量名。

## 覆盖边界

- 覆盖：只读 handshake gate、required env presence、错误分类、脱敏审计、Run Details 展示、Release preflight 展示、audit export 兼容、mock fixture。
- 不覆盖：真实 provider adapter、真实上传、远端执行、远端日志、远端队列、成本计费、真实审批提交、凭据管理 UI、key 存储、文件内容预览。
- 不改变：cloud runner no-upload 策略、approval preview preview-only 策略、local runner 默认关闭策略、release checklist required / optional 规则。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/config ./internal/app -run "Test.*CloudRunner.*Handshake|Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- 前端 smoke：`npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`npm run lint`、`npm run build`、`git diff --check`
- 敏感信息扫描：确认新增代码、fixture 和文档未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成 `PV03-P3-60A-D` 后，cloud runner 可以开始利用用户本机 key 做只读握手，但系统仍不会上传代码、不会创建远端任务、不会保存审批确认。用户能看到 provider 是否可识别、凭据变量是否存在、能力是否满足以及下一步该做什么；真实 provider adapter 仍必须等待后续独立设计。

## 当前执行进展

已完成 `PV03-P3-60A-D`：

- 后端在 Release preflight 汇总路径接入 no-upload provider handshake；普通 capability plan 仍只做本地元信息判断，不会每次规划都触网。
- handshake 触发条件固定为：`cloud_runner.enabled=true`、metadata 完整、`required_env` 全部存在、`remote_write=false`、`network_policy` 非 `disabled`。任一条件不满足时不调用 provider。
- `required_env_present` 作为变量名到布尔值的元数据进入后端 audit map、Run Details 和 Release preflight。该字段只说明本机环境变量是否存在，不包含值，也不代表已经批准上传或远端执行。
- Release preflight 的 Cloud manifest review block 展示 provider handshake 状态、原因、能力摘要和 next action，并明确 handshake 只用元数据检查 provider 准备状态，不批准上传或远端执行。
- API 级测试覆盖 ready、缺 required env 不触网、`auth_missing`、`capacity_unavailable` 和 `invalid_response`。

已验证：

- `go test -count=1 ./internal/app -run "TestHandleReleaseChecklistGetPreflightCloudHandshake|TestHandleReleaseChecklistGetPreflightCloudBlocked|TestWebReleasePreflightSummaryIncludesHandshakeAudit|TestWebCloudRunnerPlanAuditIncludesRequiredEnvPresence"`
- `go test -count=1 ./internal/config ./internal/app -run "Test.*CloudRunner.*Handshake|Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport|TestBuildWebCapabilityPlanAddsCloudRunnerDryRunReady|TestWebCloudRunnerPlanAuditIncludesRequiredEnvPresence"`
- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run smoke:run-details`
- `npm run smoke:release-optional`
- `npm run build`

剩余边界：真实 provider adapter、真实上传、远端执行、远端写入、凭据管理 UI 和审批提交仍未接入，后续必须单独设计。
