# 真实任务端到端验收与可理解复盘下一阶段方案

## 背景

性能、可用性和架构稳定性第一轮已经收口：性能基线、大仓库工作区体验、会话与事件压力、真实浏览器交互 smoke、架构边界复核，以及 Run Details 策略补跑展示都已经形成可复跑验证。

下一大阶段不再继续堆规则或单点 smoke，而是验证一个更接近真实使用的问题：

```text
一个不懂代码的用户提出任务 -> 智能体规划并执行 -> 自动验证 -> 失败可解释或自动补救 -> 用户能看懂最终结论
```

这个阶段的目标是把“工程能力已经有了”推进到“真实用户能放心用”。

## 已完成基础标注

| 基础项 | 状态 | 作用 |
|---|---|---|
| 性能基线 A1 | 已完成第一版 | 让“快不快”有可复跑数字，不靠感觉判断。 |
| 大仓库工作区体验 A2 | 已完成第一轮 | 文件树懒加载、搜索和大目录路径已有真实 smoke，降低打开项目卡顿风险。 |
| 会话与事件存储 A3 | 已完成第一轮 | 长期会话、Run Details 聚合和事件数据在压力 fixture 下有基础保障。 |
| 前端真实交互 A4 | 已完成第一轮 | 桌面和窄屏 viewport 已覆盖关键交互耗时、错误和 long task 检查。 |
| 架构边界 A5 | 已完成第一轮 | 核心包边界已有测试和风险清单，避免继续无证据大拆。 |
| 失败归因与重试策略 | 已完成 | final report 已能输出 plan review、cause、next action 和 retry policy。 |
| 策略补跑验证 | 已完成 | 缺失验证且安全时能由 retry policy 自动补跑验证。 |
| Run Details 策略展示 | 已完成 | 用户能看到为什么补跑、补跑来源、最终验证结果和下一步。 |
| 窄屏策略卡片回归 | 已完成 | 窄屏事件面板也会验证策略复盘内容可见。 |

## 阶段目标

1. 用真实任务证明 Alaric 能完成从任务理解、执行、验证到复盘的闭环。
2. 让非代码用户也能看懂任务结果，不需要阅读日志或源码才能判断是否成功。
3. 保持安全边界：API key 只走本地环境变量或用户现场输入，不写入文档、日志、fixture 或提交。
4. 把真实演示过程固化为可复跑 smoke 或人工验收清单，避免“这次刚好能跑”。

## 任务拆解

### B1：真实任务端到端演示脚本

状态：已完成。Go 侧 3 个 lifecycle 测试 + 前端 `smoke:task-lifecycle` 浏览器场景。

作用：把真实使用流程固定下来，验证系统不是只在 fixture 里好看。

范围：

- 选择一个低风险真实任务，例如文档小修、前端文案调整或只读诊断任务。
- 从普通输入入口启动任务，不直接调用底层 API。
- 观察任务意图、执行计划、验证、最终报告和 Run Details。
- 不要求真实 provider key 写入仓库；如需真实模型，只通过本机环境变量启用。

验收：

- 任务能产生 run id、final report、validation evidence 和 Run Details。
- 最终报告能说明完成内容、验证结果、剩余风险和下一步。
- 失败时能说明失败阶段和最小修复入口。

建议验证：

- 真实 Web 手工 smoke。
- 必要时新增 `frontend/scripts/smoke-runner.mjs` 的 fixture 回归。

### B2：最终报告可理解性检查

状态：已完成。修复聊天流 validationStatusLabel 缺口、新增 3 个理解性测试、新增 report-understandability 浏览器 smoke。

作用：用户不懂代码时，最终报告必须能回答“做了什么、成功了吗、怎么确认、还剩什么”。

范围：

- 审查 `final_report` 当前字段和前端展示顺序。
- 为最终报告增加可理解性最小规则：目标、结果、验证、风险、下一步。
- 如果字段已经存在，优先调整聚合和展示，不新增重复结构。

验收：

- final report 缺少验证或风险时能明确写出“未验证”或“需要复核”。
- 成功、失败、部分完成三类结果都有清楚表达。
- Run Details 和聊天流不会互相矛盾。

建议验证：

- `go test -count=1 ./internal/app -run "TestWebFinalReport"`
- `npm run smoke:run-details`

### B3：真实任务失败恢复演示

状态：已完成。覆盖 runner_mode_changed/manual_review、plan_quality_incomplete/replan 高风险策略阻断、retry policy 验证放行、next_action 指引流转。

作用：智能体是否“像样”，关键看失败后能不能继续，而不是只在成功路径好看。

范围：

- 构造一个可控失败任务，例如验证命令失败、缺少依赖或计划验证未运行。
- 检查 failure cause、retry policy、next action 和 validation evidence 是否一致。
- 对允许补跑验证的场景走自动补跑；对需要人工复核的场景明确停止。

验收：

- `validation_not_run` 能自动补跑验证。
- `runner_mode_changed`、`plan_quality_incomplete` 等高风险原因不会盲目自动重试。
- 用户能从 Run Details 找到下一步应该做什么。

建议验证：

- `go test -count=1 ./internal/app -run "RetryPolicy|PlanReview|ValidationEvidence"`
- `npm run smoke:run-details`

### B4：非代码用户验收清单

状态：已完成。`docs/REAL_TASK_E2E_ACCEPTANCE.md` 已新增，覆盖启动、发起任务、查看结果、Run Details、导出审计包和失败记录。

作用：把验收标准从“开发者看日志”改成“普通用户看页面也能判断”。

范围：

- 新增一份简短手工验收清单，覆盖启动、发起任务、查看结果、查看 Run Details、导出审计包。
- 每一步写清楚用户应看到什么，不写内部实现细节。
- 明确哪些能力不是手机端主路径，只保证窄屏 Web 基础可用。

验收：

- 用户不需要读源码即可完成一次验收。
- 清单不要求真实 key 入库或提交。
- 失败时能记录截图、run id 和复跑命令。

建议产物：

- `docs/REAL_TASK_E2E_ACCEPTANCE.md`

### B5：可选真实 provider 验收

状态：已完成。`docs/REAL_TASK_E2E_PROVIDER_GUIDE.md` 已新增。真实 provider E2E 已通过（DeepSeek v4-flash，SimpleTask 1.45s，MultiAgent 28.6s）。

作用：确认有真实 key 时模型链路效果，不把 key 当作默认工程依赖。

范围：

- 只记录 provider 名、环境变量名、是否已配置，不记录真实值。
- 真实 provider smoke 必须显式环境变量开关，例如 `ALARIC_RUN_REAL_PROVIDER_E2E=1`。
- 失败时区分网络、认证、模型响应、工具执行和验证失败。

验收：

- 无 key 时默认跳过，不阻断本地基线。
- 有 key 且显式开启时能跑通一个低风险真实任务。
- 日志、文档和提交不出现真实 key、token、cookie 或 Bearer value。

建议验证：

- 先做手工验收，再决定是否固化为 gated E2E。

## 推荐执行顺序

1. 先做 B1：真实任务端到端演示脚本。
2. 再做 B2：最终报告可理解性检查。
3. 再做 B3：失败恢复演示。
4. 然后做 B4：非代码用户验收清单。
5. 最后按需要做 B5：可选真实 provider 验收。

## 本阶段不做

- 不新增移动端 App。
- 不默认启用真实 provider E2E。
- 不把 API key 写入仓库、配置样例、测试 fixture 或进度文档。
- 不继续扩大规则类任务，除非真实端到端验收暴露缺口。
- 不为了演示效果绕过权限、验证或审计。

## 当前结论

下一阶段的第一项任务是 B1：真实任务端到端演示脚本。它的价值最高，因为它会直接暴露当前产品从“能跑”到“好用”之间的真实差距。
