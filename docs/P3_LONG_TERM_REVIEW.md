# P3 长期方向复盘

## 当前结论

截至 2026-05-28，P3 第一轮到第十三轮编号项已经全部收口。当前没有已策划但未完成的 P3 第十三轮任务；第十四轮选择先做 **计划入口和长期复盘对齐**，避免继续基于过期 backlog 推进。

下一步仍不建议直接接入真实 cloud provider，也不建议默认启用 local runner。更稳妥的路线是继续沿用“小切片、可验证、默认不扩大风险”的节奏，在以下方向中选择下一轮主题。

## 已完成能力图

| 方向 | 当前状态 | 已具备能力 |
|---|---|---|
| Automations 外部触发 | 第一版已闭环 | trigger event 模型、本地 webhook intake、trigger dry-run/confirm、历史、失败重试、前端复盘入口 |
| 团队级治理和审计 | 单机审计已成型 | audit export、policy snapshot、evidence gate、delivery summary、Run Details 下载入口、blocked 原因分组、兼容导出 fixture |
| 云端托管任务 | 接入前门禁已完成 | runner interface、local runner adapter、cloud stub、cloud config、dry-run plan、readiness gate、adapter contract、no-upload handshake、handshake audit summary |
| Codex-like 编排深化 | 本地编排证据已成型 | capability planner、degradation、evidence gate、runner context、release preflight summary、run timeline artifact、diff summary artifact |
| 发布前验收 | 当前最小入口已成型 | release checklist、preflight summary、local runner preflight、cloud runner 状态、Web HTTP smoke、Web vision smoke、前端 UI smoke 可选 action、敏感扫描说明 |
| 前端复盘与 smoke | 第一版已闭环 | Run Details browser smoke、audit export download smoke、LeftTree browser smoke、前端 UI smoke release checklist 可选接入 |

## 已完成 P3 轮次

| 轮次 | 主题 | 状态 |
|---|---|---|
| 第一轮 | Automations、治理、runner 契约和编排证据基础 | 已完成 |
| 第二轮 | trigger 前端复盘、run-scoped diff 证据和 runner 灰度接管 | 已完成 |
| 第三轮 | local runner 灰度可见性、trigger 失败复盘和交付前审计摘要 | 已完成 |
| 第四轮 | local runner 扩大灰度前验收、cloud runner 配置契约预览和 release 前最小验收入口 | 已完成 |
| 第五轮 | release preflight 汇总、cloud runner 接入前门禁和当前计划入口收敛 | 已完成 |
| 第六轮 | Release/Health preflight UI 消费 | 已完成 |
| 第七轮 | Cloud runner no-upload handshake | 已完成 |
| 第八轮 | Run Details / audit export 复盘质量 | 已完成 |
| 第九轮 | Run Details / audit export UI smoke | 已完成 |
| 第十轮 | LeftTree 会话行结构修复和 Run Details smoke 回归 | 已完成 |
| 第十一轮 | 前端 smoke fixture / runner 自动化沉淀 | 已完成 |
| 第十二轮 | 旧 Sidebar 路径清理 | 已完成 |
| 第十三轮 | 前端 UI smoke 的 release checklist 可选接入 | 已完成 |
| 第十四轮 | 计划入口和长期复盘对齐 | 执行中 |

## 剩余长期风险

### 1. 真实 cloud runner 仍不应直接接入

已有 no-upload handshake、readiness gate 和 adapter contract，但真实 provider adapter 仍缺少以下前置设计：

- 文件上传白名单和大小限制。
- 工作区打包格式。
- provider API 请求/响应协议。
- 远端执行日志截断和脱敏策略。
- 用户确认链路和 remote write 审批。
- 失败清理、超时、取消和重试策略。
- 成本、容量、队列和账号隔离边界。

结论：不能直接进入真实远端执行实现。若继续 cloud runner，应先做“provider adapter dry-run package contract”或“no-upload handshake 扩展审计”，仍保持不上传代码。

### 2. local runner 默认启用仍需更多真实样本

local runner 已有显式 smoke、preflight、Run Details 和 audit export 证据，但默认切换会改变普通 Web 任务执行路径。

还缺：

- 更多真实任务样本。
- 失败恢复和事件顺序稳定性复核。
- artifact 复盘质量确认。
- 用户可理解的回退体验。

结论：继续默认关闭，除非单独开一轮“local runner 扩大灰度验收”。

### 3. 任务证据已有第一版，但完整 per-run unified diff 仍是可选增强

当前 final report、timeline artifact、diff summary artifact 和 audit export 已能支持基础复盘。但完整 per-run unified diff 仍未作为独立 artifact 持久化。

结论：如果继续增强证据链，建议单独设计“per-run unified diff artifact”，重点解决大小上限、脱敏、二进制文件、路径越界和 UI 展示边界。

### 4. 前端 UI smoke 已接入可选 release checklist，但不应默认必跑

`frontend-ui-smoke` 已作为 optional action 接入，能显式运行第十一轮三个本地 browser smoke。

结论：暂不升级为 required。若后续要默认必跑，需要先确认浏览器依赖安装、CI 可用性、执行耗时和失败归因策略。

## 第十五轮候选方向

### 候选 A：per-run unified diff artifact

目标：在现有 diff summary 基础上，保存更精确的本次任务 diff artifact。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-26A | diff artifact safety contract | 定义路径、大小、脱敏、二进制和截断规则 |
| PV03-P3-26B | diff artifact persistence | 在 run 结束时持久化安全 unified diff 摘要 |
| PV03-P3-26C | audit export compatibility | 让 audit export 消费新 artifact，同时保持旧 schema 兼容 |

优点：补齐长期复盘证据链，不引入外部 provider。

### 候选 B：local runner 扩大灰度验收

目标：在仍默认关闭的前提下，增加更多本地真实任务样本和失败复盘。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-27A | local runner sample matrix | 定义小型真实任务样本矩阵 |
| PV03-P3-27B | event order regression | 固化 local runner 事件顺序和 final report 行为 |
| PV03-P3-27C | fallback UX notes | 记录失败回退和用户可理解提示 |

优点：为未来默认启用 local runner 积累证据。

### 候选 C：cloud runner adapter dry-run package contract

目标：仍不上传代码，只定义真实 adapter 接入前的打包和审计边界。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-28A | package manifest contract | 定义将来上传前的 manifest 字段和禁止内容 |
| PV03-P3-28B | package dry-run audit | 本地生成安全 dry-run audit，不创建真实包 |
| PV03-P3-28C | cloud blocked reason refinement | 细化 cloud runner blocked 原因，降低误解 |

优点：向真实 cloud runner 继续靠近，但仍保持 no-upload。

## 推荐路线

建议第十五轮优先选 **候选 A：per-run unified diff artifact**。

原因：

- 它是当前任务证据链中最明确的剩余边界。
- 不需要真实 provider、真实远端执行或新凭据。
- 能进一步减少 Run Details / audit export 与当前工作树 diff 混淆。
- 验证路径清晰：Go 单元测试 + audit export 兼容测试。

如果用户更想推进运行路径，则选候选 B。候选 C 只有在明确继续 cloud runner 方向时再做。

## 暂不建议

- 不建议直接实现真实 cloud provider Run。
- 不建议默认启用 local runner。
- 不建议新增团队后台或账号系统。
- 不建议把 `frontend-ui-smoke` 设为 required release checklist。
- 不建议一次性重排所有历史文档。
