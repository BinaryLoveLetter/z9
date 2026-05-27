# P3 第八轮执行设计

## 目标

P3 第六轮已经把 release preflight summary 接入 Health/Release 面板，第七轮已经完成 cloud runner no-upload handshake 契约、mock 验证和审计摘要。第八轮选择长期复盘中的 **Run Details / audit export 复盘质量** 方向。

本轮不新增真实远端执行能力，不连接真实 cloud provider，不扩大默认 runner 行为。目标是让一次任务结束后的证据更容易被人复盘：先看到结论，再看到阻断原因、验证证据、runner 状态和 cloud/handshake 信息，并保证审计导出对新增字段保持兼容。

## 当前源码和文档依据

- Run Details、final report、audit export 已经能输出 diff summary、timeline、validation、runner context、cloud runner 状态和 handshake 摘要。
- release preflight summary 已经有后端汇总和 Health/Release UI 展示。
- cloud runner blocked reasons、readiness gate、handshake status 已经进入脱敏审计字段。
- 当前风险不再是缺字段，而是字段越来越多后，用户是否能快速判断“现在能不能继续、为什么 blocked、下一步做什么”。

## 执行原则

1. 先整理输出顺序，不改变任务执行行为。
2. 优先复用现有 final report、audit export、Run Details 数据结构，不新增平行审计入口。
3. 所有新增导出字段必须脱敏，不能记录 API key、token、cookie、Bearer value、环境变量值或完整 shell 输出。
4. blocked 原因必须能归类到 validation、evidence、runner、cloud、handshake 等可读分组。
5. 兼容旧导出形状：新增字段只做补充，不破坏已有消费者读取关键字段。

## PV03-P3-19 Run Details / audit export 复盘质量

### 范围

统一任务复盘输出的优先级、blocked 原因分组和 audit export 兼容性。重点是让用户或维护者不用读完整 JSON，也能从摘要中判断状态和下一步动作。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-19A | audit summary priority order | 已完成第一版：`delivery_summary` 保留旧字段并新增 `priority_order`、`evidence_status`、cloud 状态和 handshake 摘要字段，按结论、阻断项、验证、证据、runner、cloud、handshake、下一步组织复盘入口 | `go test -count=1 ./internal/app -run "Test.*Audit.*Summary|Test.*FinalReport|TestWebAuditExport|TestWebAuditDeliverySummaryPriorityOrderIncludesCloudHandshake"` |
| PV03-P3-19B | Run Details blocked reasons grouping | 已完成第一版：Run Details 的交付摘要会把 validation、evidence、runner、cloud、handshake 的阻断原因分组展示，避免全部混在一个平铺列表；保持字段脱敏和空状态可读 | `npm run lint`；`npm run build` |
| PV03-P3-19C | audit export compatibility fixture | 已完成第一版：增加旧 final report 兼容 fixture，确认缺失 cloud、handshake、validation 和 evidence 字段时，旧审计导出关键字段、diff summary、security 和 delivery summary 仍可稳定读取 | `go test -count=1 ./internal/app -run "Test.*Audit.*(Export|Compatibility)|Test.*RunDetails|TestWebAuditExportCompatibilityKeepsLegacyShapeWithoutNewAuditFields"` |

## 建议输出优先级

复盘摘要建议按以下顺序组织：

1. overall：本次任务是 ready、blocked、review 还是 skipped。
2. blockers：会阻止继续执行或发布的原因，优先展示可操作项。
3. validation：实际执行过、跳过或失败的验证命令和原因。
4. evidence：diff summary、timeline、artifact summary 等可复盘证据。
5. runner：local runner、runner context、degradation 或 fallback 状态。
6. cloud：cloud runner readiness、remote write、provider 配置缺口。
7. handshake：只读 provider handshake 状态、reason、capabilities、next action。
8. next_action：用户或系统下一步应做什么。

## 暂不做

- 不重新设计整个审计 JSON schema。
- 不把审计导出变成新的 UI 页面。
- 不上传审计包、代码、diff、shell 输出或凭据到外部服务。
- 不引入真实 cloud provider task create/run/cancel/logs。
- 不把 local runner 或 cloud runner 改成默认执行后端。

## 推荐执行顺序

1. `PV03-P3-19A` 已完成：先把摘要排序和可读性稳定下来，避免后续分组没有统一入口。
2. `PV03-P3-19B` 已完成：再把 blocked reasons 分组，提升 Run Details 和导出复盘质量。
3. `PV03-P3-19C` 已完成：最后补兼容 fixture，防止新增字段破坏旧导出消费者。

## 第一轮建议切片

`PV03-P3-19A-C` 已完成第一版，P3 第八轮编号项已全部收口。下一轮建议先复盘是否继续做 Run Details / audit export UI smoke，或回到 cloud runner no-upload provider fixture。
