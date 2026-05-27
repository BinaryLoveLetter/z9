# P3 第七轮执行设计

## 目标

P3 第六轮已经把 release preflight summary 接入 Health/Release 面板，并用真实浏览器 smoke 验证可见性。第七轮选择长期复盘中的 **Cloud runner no-upload handshake** 方向。

本轮仍不连接真实 cloud provider，不上传代码、diff、shell 输出、审计包或凭据，不执行远端任务。目标是把真实 provider 接入前的只读 handshake 契约、mock 验证和审计摘要边界写清楚，避免后续靠猜接口推进。

## 当前源码和文档依据

- `docs/CLOUD_RUNNER_ADAPTER_CONTRACT.md` 已定义未来 provider adapter 最小契约、禁止上传内容和接入门禁。
- `internal/config.CloudRunnerReadiness` 已能本地判断 skipped、blocked、ready，并保持 `remote_write=false`。
- cloud runner dry-run plan、Run Details、audit export 和 release preflight summary 已能展示 cloud runner 不可用或 blocked 状态。
- 当前仍没有真实 provider handshake 请求/响应 schema，也没有 mock HTTP 对超时、认证缺失、容量不可用和脱敏错误的覆盖。

## 执行原则

1. no upload：本轮不上传仓库、文件内容、diff、shell 输出、审计包或凭据。
2. no run：本轮不创建远端任务、不执行远端命令、不轮询远端任务日志。
3. mock-first：所有 provider 行为先用本地 mock HTTP 或纯本地 fixture 验证。
4. secret-free：只记录 provider、endpoint、workspace template、required env name 是否存在、错误分类和脱敏摘要，不记录环境变量值。
5. 复用现有边界：优先复用 `CloudRunnerReadiness`、cloud runner audit map、release preflight summary 和 audit export，不新增平行入口。

## PV03-P3-18 Cloud runner no-upload handshake

### 范围

给 cloud runner 增加一个只读 handshake 设计和模拟验证层。它只回答“provider endpoint 是否可识别、能力是否满足、当前是否仍 blocked”，不进入真实远端执行。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-18A | cloud provider handshake contract | 已完成第一版：定义 provider health/capability handshake 的请求/响应、错误分类、超时和脱敏字段；更新 cloud adapter 契约文档，明确 no-upload 请求不得携带代码、diff、shell 输出或凭据 | `git diff --check` |
| PV03-P3-18B | cloud provider handshake stub test | 已完成第一版：用本地 mock HTTP 覆盖 success、blocked before network、timeout、auth_missing、capacity_unavailable、provider_error、invalid_response 和 secret scrubbing；不连接真实 provider | `go test -count=1 ./internal/config ./internal/app -run "Test.*Cloud.*Handshake|TestCloudRunner.*Handshake|TestProbeCloudRunnerHandshake|TestBuildCloudRunnerHandshake"` |
| PV03-P3-18C | handshake audit summary | 已完成第一版：将 handshake 结果作为脱敏元信息进入 cloud runner audit map 和 release preflight summary；保持不自动请求真实 provider，`remote_write=false` | `go test -count=1 ./internal/app -run "Test.*Cloud.*(Handshake|Audit|Preflight)|TestWebCloudRunnerPlanAudit|TestWebReleasePreflightSummaryIncludesHandshakeAudit"` |

## Handshake 初始契约草案

请求只允许包含：

- `protocol_version`
- `provider`
- `endpoint_host` 或已脱敏 endpoint
- `workspace_template`
- `network_policy`
- `required_env_present`，只记录变量名是否存在，不记录值
- `remote_write=false`

响应只允许包含：

- `status`：`ready`、`blocked`、`unavailable`
- `reason`：`ok`、`auth_missing`、`capacity_unavailable`、`timeout`、`provider_error`、`not_supported`
- `capabilities`：只读能力枚举，例如 `prepare_supported`、`artifact_summary_supported`
- `limits`：脱敏限制，例如最大 artifact 数、最大摘要长度，不包含账号或计费细节
- `message`：经过脱敏和截断的可读说明
- `next_action`

## 暂不做

- 不实现真实 provider task create/run/cancel/logs。
- 不上传工作区文件、Git diff、shell 输出、审计包或凭据。
- 不新增账号系统、队列、billing、团队后台或远端写入审批实现。
- 不把 cloud runner 设为默认执行后端。
- 不让 handshake 成功结果绕过现有 readiness gate 和 release preflight 判断。

## 推荐执行顺序

1. `PV03-P3-18A` 已完成：补 handshake 契约文档，明确字段和禁止上传内容。
2. `PV03-P3-18B` 已完成：落一个本地 stub/mock 测试，证明错误分类和脱敏边界可验证。
3. `PV03-P3-18C` 已完成：把 handshake 摘要纳入现有可复盘输出。

## 第一轮建议切片

`PV03-P3-18A-C` 已完成第一版，P3 第七轮编号项已全部收口。下一轮建议先复盘是否继续做 Run Details / audit export 复盘质量，或进入更细的 cloud runner no-upload provider fixture。
