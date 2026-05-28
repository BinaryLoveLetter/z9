# P3 第五十轮执行设计

## 目标

第四十九轮已经把 Cloud runner no-upload provider handshake 接入 Release preflight，并严格限制为只读元数据探测。第五十轮建议继续保持不上传、不远端执行、不保存 key 的边界，把原始 handshake 结果整理成更稳定的健康度矩阵：`Cloud runner handshake health matrix`。

本轮定义 `PV03-P3-61A-D Cloud runner handshake health matrix`。目标不是接入真实 provider adapter，而是把 `ready`、`auth_missing`、`capacity_unavailable`、`timeout`、`invalid_response`、`provider_error` 和 readiness gate blocked 统一映射成可展示、可审计、可测试的 `handshake_health` 摘要。

## 作用

- 降低用户理解成本：用户看到的不只是 `handshake_status=unavailable`，还可以看到问题属于 credential、provider capacity、network timeout、protocol mismatch 还是 readiness gate。
- 为真实 adapter 前置铺路：后续接真实 provider 前，先固定健康度分类、严重级别和下一步动作，避免临时发明错误语义。
- 保持兼容：旧的 `handshake_status`、`handshake_reason`、`handshake_message` 和 `handshake_next_action` 继续保留，新字段只作为补充。
- 保持安全：health 摘要只记录分类、原因和动作建议，不记录环境变量值、key、token、cookie、Bearer value、文件内容、diff 或 shell 输出。

## 执行原则

1. no-upload：本轮不上传代码，不创建 provider package。
2. no-execution：本轮不创建远端任务，不执行远端命令。
3. no-secret-value：只允许记录 env name、布尔存在状态、脱敏 reason 和 health 分类。
4. compatibility-first：旧 audit export、Run Details 和 Release preflight 消费路径不能被破坏。
5. user-readable：分类要能直接指导下一步，而不是只搬运 provider 原始错误码。

## PV03-P3-61 Cloud runner handshake health matrix

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-61A | Handshake health schema | 后端新增 `handshake_health`，包含 `status`、`category`、`severity`、`reason` 和 `next_action` | `go test -count=1 ./internal/app -run "TestWebCloudRunner.*Handshake"` |
| PV03-P3-61B | Health matrix mapping | ready、blocked、auth_missing、capacity_unavailable、timeout、invalid_response、provider_error 和 not_configured 都有稳定分类 | 同上 |
| PV03-P3-61C | Review surfaces | Run Details 和 Release preflight 展示 health 摘要，同时保留原始 handshake 字段 | `npm run smoke:run-details`、`npm run smoke:release-optional` |
| PV03-P3-61D | Fixture and docs closeout | smoke fixture、i18n、文档和进度记录覆盖 health 字段，不使用真实 key | `npm run smoke:run-details-data`、`npm run lint`、`npm run build`、`git diff --check` |

## 覆盖边界

- 覆盖：health schema、错误分类、Run Details 展示、Release preflight 展示、fixture、中文文档和进度记录。
- 不覆盖：真实 provider adapter、真实上传、远端执行、远端写入、凭据管理 UI、审批提交、队列、计费和远端日志。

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

完成后，Cloud runner 的 no-upload handshake 不再只是原始状态字段，而是能输出一份面向用户和审计的健康度结论。即使 provider 不可用，用户也能知道是本地凭据、provider 容量、网络超时、协议不匹配还是配置门禁问题；系统仍不会上传代码、不会远端执行、不会保存 key。
