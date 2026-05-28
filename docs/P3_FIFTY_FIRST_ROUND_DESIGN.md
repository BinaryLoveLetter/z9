# P3 第五十一轮执行设计

## 目标

第五十轮已经把 Cloud runner no-upload handshake 的原始状态整理成 `handshake_health`，用户能区分 credential、capacity、timeout、protocol mismatch 和 readiness gate。下一步仍不建议直接接真实 cloud provider，也不建议实现上传或远端执行。第五十一轮建议做 **Cloud runner provider request envelope contract**。

本轮定义 `PV03-P3-62A-D Cloud runner provider request envelope contract`。目标是在现有 dry-run manifest、review decision、adapter readiness、approval preview 和 handshake health 之上，定义未来 provider adapter 会接收的“请求信封”白名单结构，但只生成审计摘要和 fixture，不发送网络请求、不上传文件、不创建远端任务。

## 作用

- 提前固定真实 provider adapter 的输入边界：未来如果接 provider，不再临时拼请求体，也不会把 prompt、messages、diff、shell 输出或文件内容混进请求。
- 让用户看懂“如果以后真的接云端，会传哪些元信息”：只包含 provider、endpoint host、workspace template、network policy、manifest summary、handshake health、approval preview 状态等安全摘要。
- 给安全审计留稳定字段：audit export 和 Run Details 可以看到 request envelope 是否完整、是否 no-upload、是否 remote_write=false。
- 继续保护 key：只记录 required env 变量名和布尔存在状态，不记录 key 值、token、cookie、Bearer value、密码或 private value。

## 执行原则

1. no-upload：request envelope 不包含文件内容，不包含 diff，不包含压缩包，不包含 provider package。
2. no-execution：request envelope 不创建远端 job，不执行远端命令，不写远端状态。
3. no-secret-value：只允许记录 env name 和布尔存在状态，不记录 env value。
4. audit-first：所有字段必须能解释为什么安全、为什么不会上传、为什么不会远端执行。
5. compatibility-first：新增字段只作为补充，不破坏已有 `cloud_runner` audit map、Run Details、Release preflight 和 audit export。

## PV03-P3-62 Cloud runner provider request envelope contract

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-62A | Request envelope schema | 已完成。后端定义 `provider_request_envelope` 摘要，包含 version、status、no_upload、remote_write、provider、endpoint_host、workspace_template、network_policy、required_env_present 和 blocked_reasons | `go test -count=1 ./internal/app -run "TestWebCloudRunner"` |
| PV03-P3-62B | Envelope readiness gate | 已完成。基于 manifest、review decision、adapter readiness、approval preview 和 handshake health 生成 ready/review/blocked，不满足条件时明确 blocked reason | 同上 |
| PV03-P3-62C | Review surfaces | 已完成。Run Details / Release preflight 展示 envelope 状态、no-upload、blocked reasons 和 next action | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-62D | Fixture and docs closeout | 已完成。mock fixture、audit export 兼容测试和文档覆盖 ready/review/blocked，不使用真实 key | `npm run smoke:run-details-data`、`npm run lint`、`npm run build`、`git diff --check` |

## 建议 schema 草案

`provider_request_envelope` 只允许包含：

- `version`: 固定数字版本。
- `status`: `ready`、`review`、`blocked`。
- `no_upload`: 必须为 `true`。
- `remote_write`: 必须为 `false`。
- `provider`: 脱敏 provider 名。
- `endpoint_host`: 脱敏 endpoint host，不含 userinfo、query、fragment。
- `workspace_template`: 模板名。
- `network_policy`: `restricted`、`allowlist` 或 `disabled`。
- `required_env_present`: env name 到布尔值。
- `manifest_status`: dry-run manifest 摘要状态。
- `handshake_health_status`: handshake health 状态。
- `approval_preview_status`: approval preview 状态。
- `blocked_reasons`: 阻断原因。
- `next_action`: 下一步建议。

明确禁止：

- 文件内容、文件片段、完整路径树、Git diff、prompt、messages、shell stdout/stderr。
- API key、token、cookie、Bearer value、密码、private value。
- 远端任务 id、远端执行命令、上传包地址、审批提交结果。

## 覆盖边界

- 覆盖：request envelope schema、readiness gate、审计摘要、Run Details / Release preflight 展示、fixture、文档和进度记录。
- 不覆盖：真实 provider API、上传、远端执行、远端写入、凭据管理 UI、真实审批提交、计费、队列和远端日志。

## 验证计划

- `go test -count=1 ./internal/app -run "TestWebCloudRunner|Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run smoke:run-details`
- `npm run smoke:release-optional`
- `npm run build`
- `git diff --check`
- 敏感信息扫描：确认新增代码、fixture 和文档未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成后，项目会有一个稳定、脱敏、no-upload 的 provider request envelope 契约。它不会调用真实 provider，但能清楚回答“未来如果接 provider，允许传什么、不允许传什么、现在还卡在哪里”。这比直接写真实 adapter 更慢一点，但不会把安全边界赌在临时实现上。

## 完成记录

`PV03-P3-62A-D` 已完成。后端已经输出 `cloud_runner.provider_request_envelope`，Run Details、Release preflight 和 audit export delivery summary 均能复盘 request envelope 状态、no-upload / remote_write 边界、endpoint host、阻断原因和 next action。

本轮仍未接入真实 provider adapter，未上传代码，未创建远端任务，未执行远端命令，未保存审批结果，也未记录真实 API key、token、cookie、Bearer value、密码或 private value。
