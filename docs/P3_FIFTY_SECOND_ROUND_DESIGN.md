# P3 第五十二轮执行设计

## 目标

第五十一轮已经完成 `cloud_runner.provider_request_envelope`：系统可以在不上传、不远端执行、不写远端状态的前提下，展示未来 provider adapter 会接收的安全摘要。下一阶段仍不建议直接接真实 cloud provider，也不建议实现上传、队列或远端执行。

第五十二轮建议做 **Cloud runner provider request envelope fixture matrix**。

本轮定义 `PV03-P3-63A-D Cloud runner provider request envelope fixture matrix`。目标是把 provider request envelope 的典型状态组合固定为可回归 fixture 和测试矩阵，覆盖 ready、review、blocked、not_configured、handshake blocked、approval blocked、remote_write requested 等场景，避免后续开发误把危险状态展示为可执行。

## 作用

- 提高回归稳定性：未来调整 cloud runner、Release preflight 或 Run Details 时，可以快速发现 envelope 状态、blocked reasons 或 no-upload 边界被破坏。
- 降低真实 provider 接入前风险：先用 fixture 证明所有高风险组合都会保持 no-upload、no remote write、no execution，再考虑更靠近 provider 的实现。
- 让用户更容易理解当前卡点：Run Details / Release preflight 不只显示单个样例，而是能稳定覆盖“凭据缺失、握手失败、审批未 ready、远端写入请求”等常见状态。
- 保护敏感信息：fixture 只允许使用假 provider、假 endpoint host、假 env name 和布尔存在状态，不允许出现真实 API key、token、cookie、Bearer value、密码或 private value。

## 执行原则

1. fixture-only：本轮只补测试样例和审计 fixture，不接真实 provider，不触发网络请求。
2. no-upload invariant：所有 fixture 都必须断言 `no_upload=true`，除非专门覆盖 `remote_write_requested` 的 blocked 负例。
3. host-only endpoint：fixture 只允许出现 `endpoint_host`，不得出现 userinfo、query、fragment 或上传 URL。
4. blocked-before-ready：任何 handshake、adapter readiness、approval preview、manifest 或 required env 阻断，都不得进入 `ready`。
5. compatibility-first：新增 fixture 和断言只加强现有 schema，不破坏已有 Run Details、Release preflight 和 audit export 消费路径。

## PV03-P3-63 Cloud runner provider request envelope fixture matrix

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-63A | Envelope fixture matrix schema | 已完成。定义最小 fixture matrix：ready、review、blocked、not_configured、remote_write_requested、handshake_blocked、approval_blocked | `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Envelope"` |
| PV03-P3-63B | Backend matrix regression | 已完成。后端测试覆盖 envelope status、no_upload、remote_write、endpoint_host、blocked_reasons 和 next_action，不记录 full endpoint 或 secret value | `go test -count=1 ./internal/app -run "TestWebCloudRunner|Test.*CloudRunner"` |
| PV03-P3-63C | UI fixture coverage | 已完成。Run Details data smoke 和 browser smoke 覆盖至少一个 ready/review/blocked envelope 展示路径 | `npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-63D | Docs and progress closeout | 已完成。文档记录 fixture matrix 覆盖范围、禁止字段和剩余真实 provider 风险 | `npm run lint`、`npm run build`、`git diff --check` |

## 建议 fixture matrix

| Case | 输入摘要 | 期望状态 | 作用 |
|---|---|---|---|
| `ready_envelope` | manifest dry-run、handshake ready、adapter readiness ready、approval preview ready、remote_write=false | `ready` | 证明只有全部前置条件满足时才允许进入 request envelope review |
| `review_missing_handshake` | manifest 和 approval ready，但 handshake health 缺失 | `review` | 防止无 handshake 证据时被误判为 ready |
| `blocked_handshake_credential` | handshake health 为 credential blocked | `blocked` | 证明凭据缺失只会产生阻断原因，不会暴露 key 值 |
| `blocked_approval_preview` | approval preview blocked | `blocked` | 证明人工审批预览未 ready 时不会进入 ready |
| `blocked_remote_write` | remote_write=true | `blocked` | 证明远端写入请求会破坏 no-upload 边界并阻断 |
| `not_configured` | cloud runner disabled 或 provider metadata 缺失 | `review` 或 `blocked` | 保持本地执行，不触发 provider 相关动作 |
| `endpoint_sanitized` | endpoint 含 userinfo、path、query、fragment | `blocked` 或 `review` | 证明输出只保留 `endpoint_host` |

## 明确禁止

- 不新增真实 provider API 调用。
- 不上传 workspace、Git diff、文件内容、压缩包或 provider package。
- 不记录 prompt、messages、shell stdout/stderr、完整路径树或远端日志。
- 不记录 API key、token、cookie、Bearer value、密码、private value 或 env value。
- 不生成远端任务 id、上传 URL、审批提交结果或计费记录。

## 验证计划

- `go test -count=1 ./internal/app -run "TestWebCloudRunner|Test.*CloudRunner|TestWebReleasePreflight|TestWebAuditExport"`
- `npm run smoke:run-details-data`
- `npm run lint`
- `npm run smoke:run-details`
- `npm run smoke:release-optional`
- `npm run build`
- `git diff --check`
- 敏感信息扫描：确认新增 fixture、文档和测试没有真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成后，provider request envelope 不只是一个单点 schema，而是一组稳定可回归的状态矩阵。后续如果继续推进真实 provider adapter，至少可以先证明所有危险组合都会被阻断或进入 review，而不是被误展示为可执行能力。

## 完成记录

`PV03-P3-63A-D` 已完成。后端新增 provider request envelope fixture matrix 回归测试，覆盖 `ready_envelope`、`review_missing_handshake`、`blocked_handshake_credential`、`blocked_approval_preview`、`blocked_remote_write`、`not_configured` 和 `endpoint_sanitized`。前端 Run Details data smoke 也补充 request envelope 的 `no_upload`、`remote_write`、`endpoint_host` 和 `blocked_reasons` 断言。

本轮仍未接入真实 provider adapter，未上传代码，未创建远端任务，未执行远端命令，未保存审批结果，也未记录真实 API key、token、cookie、Bearer value、密码或 private value。
