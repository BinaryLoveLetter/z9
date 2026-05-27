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
| PV03-P3-20A | Run Details blocked groups browser smoke | 已完成。用真实浏览器打开本地 Web，构造带 validation/evidence/runner/cloud/handshake 阻断原因的 run，确认 Run Details 展示分组，不白屏、不泄露敏感信息 | Playwright 本地 browser smoke；后续仍跑 `npm run build` 做前端构建门禁 |
| PV03-P3-20B | audit export download smoke | 已完成。通过 HTTP 下载路径确认 `delivery_summary.priority_order`、cloud/handshake 摘要和旧关键字段存在，且不包含原始密钥、完整命令输出或完整 diff | `go test -count=1 ./internal/app -run "Test.*Audit.*(Export|Compatibility|Summary)|TestHandleAuditExportReturnsRunAuditPackage|TestWebAuditDeliverySummaryPriorityOrderIncludesCloudHandshake"` |
| PV03-P3-20C | smoke replay notes | 已完成。第九轮 smoke 的复跑步骤、端口、临时数据边界和敏感信息检查已记录到当前计划/进度文档，后续可直接复跑 | `git diff --check` |

## 暂不做

- 不新增审计导出 UI 页面。
- 不做真实 cloud provider task create/run/cancel/logs。
- 不上传审计包、代码、diff、shell 输出或凭据到外部服务。
- 不把 browser smoke 变成默认 release 阻断门禁。
- 不改 local runner 或 cloud runner 默认执行策略。

## 推荐执行顺序

1. `PV03-P3-20A`：已完成，Run Details 真实 UI 能看见新分组。
2. `PV03-P3-20B`：已完成，审计包下载路径和 JSON 字段稳定。
3. `PV03-P3-20C`：已完成，复跑说明和进度记录已收口。

## 第一轮建议切片

第九轮 `PV03-P3-20A-C` 已全部完成。`PV03-P3-20A` 已用 `127.0.0.1:5177` 本地 Web、Playwright 临时脚本和拦截的 `/api/*` fixture 验证通过；`PV03-P3-20B` 已用 HTTP 下载测试验证 `delivery_summary.priority_order`、runner fallback、cloud blocked、handshake unavailable 和脱敏边界；`PV03-P3-20C` 已把复跑步骤和敏感信息边界收口到本文档和 `DEV_PROGRESS.md`。

## 整轮复跑入口

1. 前端构建门禁：在 `frontend/` 下运行 `npm run build`。
2. Run Details browser smoke：在 `frontend/` 下运行 `npm run dev -- --host 127.0.0.1 --port 5177`，用 Playwright 临时脚本拦截 `/api/*` 并返回 20A 脱敏 fixture，断言 Run Details 展示 `smoke final report`、`阻断原因`、validation/evidence/runner/cloud/handshake 关键文本。
3. audit export HTTP smoke：在仓库根目录运行 `go test -count=1 ./internal/app -run "Test.*Audit.*(Export|Compatibility|Summary)|TestHandleAuditExportReturnsRunAuditPackage|TestWebAuditDeliverySummaryPriorityOrderIncludesCloudHandshake"`。
4. 文档/提交前检查：运行 `git diff --check`，并对 diff 或 staged diff 执行敏感信息扫描，确认没有真实 API key、token、cookie、Bearer value、private value、环境变量值、完整命令输出或完整 diff。
5. 临时数据边界：20A 只使用 Playwright 拦截的本地 fixture；20B 只使用 `t.TempDir()` 测试数据库和测试占位值；两者都不连接真实 provider、不执行远端写入、不上传审计包或代码。

## 20B 复跑记录

- 入口：`/api/audit/export?session_id=<session_id>&run_id=<run_id>`。
- 临时数据：在本地测试数据库写入 `task.run`、`run.report`、timeline artifact、diff_summary artifact 和另一个 run 的隔离事件。
- 关键字段：断言 `delivery_summary.priority_order`、`runner_mode`、`fallback_to`、`fallback_reason`、`cloud_status`、`cloud_readiness_gate`、`handshake_status`、`handshake_reason`、`handshake_next_action` 存在且值稳定。
- 兼容字段：断言 `summary`、`task_run`、`final_report`、`diff_summary`、`security` 等旧关键字段仍存在。
- 敏感边界：断言响应 JSON 不包含测试密钥占位值、完整命令输出、完整 diff、原始 `raw_output`、`full_diff` 或 diff lines。
- 复跑命令：`go test -count=1 ./internal/app -run "Test.*Audit.*(Export|Compatibility|Summary)|TestHandleAuditExportReturnsRunAuditPackage|TestWebAuditDeliverySummaryPriorityOrderIncludesCloudHandshake"`。

## 20A 复跑记录

- 服务：在 `frontend/` 下运行 `npm run dev -- --host 127.0.0.1 --port 5177`。
- 浏览器：使用 Playwright 打开 `http://127.0.0.1:5177/`。
- 临时数据：拦截 `/api/sessions`、`/api/session/events`、`/api/session`、`/api/triggers/history`、`/api/settings` 等本地请求；只返回脱敏 fixture，不连接真实 provider。
- 操作路径：点击 `P3-20A Run Details smoke` 会话，进入左侧工具区的 Events/事件入口，等待 Run Details 展示 `smoke final report`。
- 断言：检查交付摘要、阻断原因分组、validation/evidence/runner/cloud/handshake 关键文本可见；检查页面正文不包含 `sk-...`、Bearer、api key、token、password 等常见敏感模式。
- 限制：烟测发现 `LeftTree` 当前存在 button 嵌套 button 的 React console 提示；这属于独立 UI 结构问题，不阻断 20A 的分组可见性结论。
