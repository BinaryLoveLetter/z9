# P3 长期方向复盘

## 当前结论

截至 2026-07-15，P3 第一轮到第四十九轮编号项已经全部收口。第四十六轮已完成 cloud runner review decision gate，第四十七轮已完成 provider adapter readiness contract，第四十八轮已完成 provider adapter approval preview，第四十九轮已完成 no-upload provider handshake with local key metadata；local runner 已面向私人自用场景默认开启，cloud runner 仍保持 no-upload / no remote write。

下一步仍不建议直接接入真实 cloud provider。第五十三轮已完成 Release health regression review matrix：release preflight、Run Details、audit export、optional smoke、local runner review 和 cloud runner no-upload review 已进入同一张发布健康矩阵，继续区分 required 阻断和 optional review。`local_runner_enabled=false` 可能是主动降级，也可能是旧配置遗留，发布复核不能擅自判断其来源。

## 已完成能力图

| 方向 | 当前状态 | 已具备能力 |
|---|---|---|
| Automations 外部触发 | 第一版已闭环 | trigger event 模型、本地 webhook intake、trigger dry-run/confirm、历史、失败重试、前端复盘入口 |
| 团队级治理和审计 | 单机审计已成型 | audit export、policy snapshot、evidence gate、delivery summary、Run Details 下载入口、blocked 原因分组、兼容导出 fixture |
| 云端托管任务 | 接入前门禁已完成 | runner interface、local runner adapter、cloud stub、cloud config、dry-run plan、readiness gate、adapter contract、no-upload handshake、handshake audit summary |
| Codex-like 编排深化 | 本地编排证据已成型 | capability planner、degradation、evidence gate、runner context、release preflight summary、run timeline artifact、diff summary artifact、unified diff artifact、validation evidence artifact |
| 发布前验收 | 当前最小入口已成型 | release checklist、preflight summary、local runner preflight、cloud runner 状态、Web HTTP smoke、Web vision smoke、前端 UI smoke 可选 action、敏感扫描说明 |
| 前端复盘与 smoke | 第一版已闭环 | Run Details browser smoke、audit export download smoke、LeftTree browser smoke、前端 UI smoke release checklist 可选接入、验证证据摘要展示 |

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
| 第十四轮 | 计划入口和长期复盘对齐 | 已完成 |
| 第十五轮到第四十轮 | unified diff artifact、Run Details 复盘组件化、trigger history、数据聚合和任务证据链收口 | 已完成 |
| 第四十一轮 | Validation evidence summary | 已完成 |
| 第四十二轮 | Release preflight rerun plan | 已完成 |
| 第四十三轮 | Local runner gray validation matrix | 已完成 |
| 第四十四轮 | Cloud runner dry-run package contract | 已完成 |
| 第四十五轮 | Cloud runner manifest review surface | 已完成 |
| 第四十六轮 | Cloud runner review decision gate | 已完成 |
| 第四十七轮 | Cloud runner provider adapter readiness contract | 已完成 |
| 第四十八轮 | Cloud runner provider adapter approval preview | 已完成 |
| 第四十九轮 | Cloud runner no-upload provider handshake with local key metadata | 已完成 |
| 第五十轮 | Cloud runner handshake health matrix | 已完成 |
| 第五十一轮 | Cloud runner provider request envelope contract | 已完成 |
| 第五十二轮 | Cloud runner provider request envelope fixture matrix | 已完成 |
| 第五十三轮 | Release health regression review matrix | 已完成 |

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

第四十四轮已完成 provider adapter dry-run package contract。当前已在本地定义 manifest、禁止内容、审计字段和 blocked reason，不上传代码、不调用真实 provider。

第四十五轮已选择 manifest review surface。目标是让 Run Details、Release preflight 和 audit export fixture 更直接展示 manifest 摘要与 no-upload 结论，但仍不上传代码、不调用真实 provider。

### 2. local runner 默认启用后的样本与回退体验仍需持续验证

local runner 已默认启用，并有显式 smoke、preflight、Run Details 和 audit export 证据；当前重点是持续确认普通 Web 任务的执行质量和可理解的降级体验。

还缺：

- 更多真实任务样本。
- 更长时间的真实使用样本。
- artifact 复盘质量在更多任务类型下的确认。
- 用户可理解的回退体验。

结论：第四十三轮已经补齐样本矩阵、事件顺序和 fallback 证据。默认开启后仍需持续收集真实样本；发现 `local_runner_enabled=false` 时，应复核它是有意配置还是旧配置遗留，再决定保留降级或恢复默认值。

### 3. 任务证据已有第一版，验证证据还可以继续收敛

当前 final report、timeline artifact、diff summary artifact、unified diff artifact 和 audit export 已能支持基础复盘。新的薄弱点不是 diff，而是验证证据分散在 `validation_start`、`validation_summary`、timeline 和 final report validation 中。

结论：如果继续增强证据链，建议单独设计“Validation evidence summary”，把建议验证、实际执行、跳过原因和下一步动作聚合为单次运行证据。

### 4. 前端 UI smoke 已接入可选 release checklist，但不应默认必跑

`frontend-ui-smoke` 已作为 optional action 接入，能显式运行第十一轮三个本地 browser smoke。

结论：暂不升级为 required。若后续要默认必跑，需要先确认浏览器依赖安装、CI 可用性、执行耗时和失败归因策略。

## 第四十一轮候选方向

### 候选 A：Validation evidence summary

目标：在现有 validation events、timeline artifact 和 final report validation 基础上，保存更清晰的验证证据摘要。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-52A | validation evidence contract | 定义 recommended、executed、skipped、status、reason 和 next action |
| PV03-P3-52B | validation evidence persistence | 在 run 收口时持久化安全 `validation_evidence` artifact |
| PV03-P3-52C | Run Details / audit export compatibility | 让 Run Details 和 audit export 消费新摘要，同时保持旧 schema 兼容 |

优点：补齐交付前验证可信度，不引入外部 provider。

### 候选 B：local runner 默认启用后的真实样本回归

目标：在保持默认开启和既有权限边界的前提下，增加更多本地真实任务样本和失败复盘。

建议切片：

| ID | 任务 | 作用 |
|---|---|---|
| PV03-P3-27A | local runner sample matrix | 定义小型真实任务样本矩阵 |
| PV03-P3-27B | event order regression | 固化 local runner 事件顺序和 final report 行为 |
| PV03-P3-27C | fallback UX notes | 记录失败回退和用户可理解提示 |

优点：持续验证默认执行链路，并让配置降级、legacy fallback 和失败复盘更可信。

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

建议第四十一轮优先选 **候选 A：Validation evidence summary**。

原因：

- 它是当前任务证据链中最明确的剩余边界之一。
- 不需要真实 provider、真实远端执行或新凭据。
- 能进一步减少 Run Details / audit export 对分散验证事件的依赖。
- 验证路径清晰：Go 单元测试 + Run Details smoke + audit export 兼容测试。

如果用户更想推进运行路径，则选候选 B。候选 C 只有在明确继续 cloud runner 方向时再做。

## 暂不建议

- 不建议直接实现真实 cloud provider Run。
- 不建议把 local runner 默认开启理解为 cloud runner 接入、上传代码或远端写入授权。
- 不建议新增团队后台或账号系统。
- 不建议把 `frontend-ui-smoke` 设为 required release checklist。
- 不建议一次性重排所有历史文档。
