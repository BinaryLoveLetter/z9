# P3 长期方向复盘

## 当前结论

截至 2026-05-28，P3 第一轮到第五轮编号项已经全部收口。当前没有已策划但未完成的 P3 编号任务。

下一步不建议直接接入真实 cloud provider，也不建议马上扩大默认执行后端。更稳妥的路线是先选择一个第六轮主题，并继续沿用“小切片、可验证、默认不扩大风险”的节奏。

## 已完成能力图

| 方向 | 当前状态 | 已具备能力 |
|---|---|---|
| Automations 外部触发 | 第一版已闭环 | trigger event 模型、本地 webhook intake、trigger dry-run/confirm、历史和失败重试 |
| 团队级治理和审计 | 单机审计已成型 | audit export、policy snapshot、evidence gate、delivery summary、Run Details 下载入口 |
| 云端托管任务 | 接入前门禁已完成 | runner interface、local runner adapter、cloud stub、cloud config、dry-run plan、readiness gate、adapter contract、blocked audit |
| Codex-like 编排深化 | 本地编排证据已成型 | capability planner、degradation、evidence gate、runner context、release preflight summary |
| 发布前验收 | 当前最小入口已成型 | release checklist、preflight summary、local runner preflight、cloud runner 状态、敏感扫描说明 |

## 剩余长期风险

### 1. 真实 cloud runner 仍不应直接接入

已有契约和门禁能说明“是否可以准备接入”，但真实 provider adapter 还缺少以下前置设计：

- 文件上传白名单和大小限制。
- 工作区打包格式。
- provider API 请求/响应协议。
- 远端执行日志截断和脱敏策略。
- 用户确认链路和 remote write 审批。
- 失败清理、超时、取消和重试策略。
- 成本、容量、队列和账号隔离边界。

结论：不能直接进入真实远端执行实现。若要继续 cloud runner，应先做更细的“只读 provider handshake / no upload”切片。

### 2. local runner 默认启用仍需更多真实样本

local runner 已有显式 smoke、preflight、Run Details 和 audit export 证据，但默认切换会改变普通 Web 任务执行路径。

还缺：

- 更多真实任务样本。
- 失败恢复和事件顺序稳定性复核。
- artifact 复盘质量确认。
- 用户可理解的回退体验。

结论：继续默认关闭，除非单独开一轮“local runner 扩大灰度验收”。

### 3. release preflight 已有 summary，但还缺 UI 消费确认

后端 `/api/release/checklist` 已返回 `preflight` summary，文档也说明了字段含义。后续如果要提升体验，应该验证前端 Health/Release 面板是否已经足够展示这些字段，或者补一个克制的 UI 展示。

结论：这适合作为第六轮低风险切片。

### 4. 审计证据越来越完整，但缺少“复盘质量”验收

Run Details、audit export、diff summary、timeline、runner context、cloud runner 状态都已存在。下一步的风险不是缺字段，而是用户是否能快速读懂。

结论：可以做一轮“审计复盘可读性”改进，优先检查摘要、排序和失败下一步动作。

## 第六轮候选方向

### 候选 A：Release/Health preflight UI 消费

目标：让用户在现有 Health/Release 面板里直接看懂 preflight summary。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-17A | preflight summary UI readout | 展示 overall、required、failed、local runner、cloud runner 和 next action |
| PV03-P3-17B | preflight summary empty/running states | 处理 pending、running、skipped、blocked 的文案 |
| PV03-P3-17C | release preflight browser smoke | 用真实 Web 页面确认 summary 不白屏、不溢出、不泄露敏感信息 |

优点：风险低，直接提升用户理解成本。

### 候选 B：Cloud runner no-upload handshake

目标：只做 provider endpoint 的本地只读 handshake 设计和模拟测试，不上传代码，不执行任务。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-18A | cloud provider handshake contract | 定义 health/capability handshake 请求响应 |
| PV03-P3-18B | cloud provider handshake stub test | 用 mock HTTP 验证超时、认证缺失、容量不可用和脱敏错误 |
| PV03-P3-18C | handshake audit summary | 把 handshake 结果写入 preflight summary 和 audit export |

优点：向真实 cloud runner 前进一步，但仍保持 no upload。

### 候选 C：Run Details / audit export 复盘质量

目标：让一次任务结束后的证据更容易读懂。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-19A | audit summary priority order | 统一 ready/blocked/review 的摘要排序 |
| PV03-P3-19B | Run Details blocked reasons grouping | 将 validation、evidence、runner、cloud blocked 原因分组 |
| PV03-P3-19C | audit export compatibility fixture | 增加兼容 fixture，防止新增字段破坏旧下载 |

优点：提高已有能力的可用性，不引入外部风险。

## 推荐路线

建议第六轮先选 **候选 A：Release/Health preflight UI 消费**。

原因：

- 后端 summary 已完成，接 UI 是自然下一步。
- 不需要真实 provider、真实远端执行或新凭据。
- 能让用户更快判断当前状态，减少“看不懂这些有什么用”的成本。
- 风险低，验证路径明确：前端 lint/build + 浏览器 smoke。

如果用户更想推进 cloud runner，则选择候选 B，但必须坚持 no upload 和 mock-first。

## 暂不建议

- 不建议直接实现真实 cloud provider Run。
- 不建议默认启用 local runner。
- 不建议新增团队后台或账号系统。
- 不建议一次性重排所有 P3 历史文档。
- 不建议把 release preflight summary 变成自动发布开关。
