# P3 第九轮执行设计

## 目标

P3 第八轮已经把 Run Details / audit export 的复盘摘要、阻断原因分组和兼容 fixture 收口。第九轮选择 **Run Details / audit export UI smoke** 方向。

本轮不新增真实远端执行能力，不连接真实 cloud provider，不上传审计包、代码、diff、shell 输出或凭据。目标是用真实 Web 页面确认第八轮新增的复盘信息能被用户看见、能下载、不会白屏或泄露敏感信息，并把这个 smoke 路径沉淀成可复跑的轻量验收入口。

## 当前源码和文档依据

- Run Details 的交付摘要已展示 validation、evidence、runner、cloud、handshake 状态和阻断原因分组。
- audit export 已包含 `delivery_summary.priority_order`、evidence/cloud/handshake 摘要，并有旧 final report 兼容 fixture。
- Events 面板已有审计包下载入口，调用 `/api/audit/export` 获取当前 run 的脱敏 JSON。
- 当前缺口不是字段缺失，而是浏览器中真实查看和下载路径还没有针对第八轮改动做专门 smoke。

## 执行原则

1. smoke-only：只验证页面展示和下载，不启动真实外部任务，不执行远端写入。
2. local-only：只使用本地 Web 服务、本地临时会话和本地测试数据。
3. secret-free：页面可见文本、下载 JSON 和测试 fixture 不记录真实 API key、token、cookie、Bearer value、环境变量值或完整 shell 输出。
4. 复用现有入口：优先复用 Events / Run Details / audit export，不新增平行页面。
5. 可复跑：把关键 smoke 步骤和验证断言写成后续能重复执行的形式。

## PV03-P3-20 Run Details / audit export UI smoke

### 范围

确认第八轮新增的复盘质量改动在真实 UI 中可见、可读、可下载，并且不会破坏现有 Events 面板。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-20A | Run Details blocked groups browser smoke | 用真实浏览器打开本地 Web，构造或读取带 validation/evidence/runner/cloud/handshake 阻断原因的 run，确认 Run Details 展示分组，不白屏、不溢出、不泄露敏感信息 | `npm run build`；本地 Web browser smoke |
| PV03-P3-20B | audit export download smoke | 通过浏览器或 HTTP 调用下载审计包，确认 `delivery_summary.priority_order`、cloud/handshake 摘要和旧关键字段存在，且不包含原始密钥、完整命令输出或完整 diff | `go test -count=1 ./internal/app -run "Test.*Audit.*Export"`；本地 HTTP smoke |
| PV03-P3-20C | smoke replay notes | 将第九轮 smoke 的复跑步骤、端口、临时数据边界和敏感信息检查记录到当前计划/进度文档，后续可直接复跑 | `git diff --check` |

## 暂不做

- 不新增审计导出 UI 页面。
- 不做真实 cloud provider task create/run/cancel/logs。
- 不上传审计包、代码、diff、shell 输出或凭据到外部服务。
- 不把 browser smoke 变成默认 release 阻断门禁。
- 不改 local runner 或 cloud runner 默认执行策略。

## 推荐执行顺序

1. `PV03-P3-20A`：先确认 Run Details 真实 UI 能看见新分组。
2. `PV03-P3-20B`：再确认审计包下载路径和 JSON 字段稳定。
3. `PV03-P3-20C`：最后补复跑说明和进度记录。

## 第一轮建议切片

先做 `PV03-P3-20A Run Details blocked groups browser smoke`。它直接验证第八轮 UI 改动是否真的可读，风险低，能最快发现展示层问题。
