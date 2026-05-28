# v0.3 后续优化统一计划

## 目标

本文档用于收束 `v0.3.0` 本地发布标记之后的后续优化。此前的计划已经完成了 RC 验收、模块化拆分、任务可视化第一版、项目接入 smoke、发布包 smoke、i18n 深层替换和快捷键自定义面板。后续不再从零规划，而是把散落在多个文档里的可执行项统一成一个 backlog。

原则：

- 不把 P2 优化当作发布阻断项。
- 每轮只做一个明确边界，先保持行为不变，再做结构或体验优化。
- 优先处理能降低维护成本、提高复盘能力和减少真实使用失败率的事项。
- 所有凭据只允许通过本机环境变量、忽略配置或用户现场输入使用；文档、日志、提交和测试 fixture 不记录真实 API key、token、cookie、Bearer value 或密码。
- 后续提交到仓库的文档除专业术语外使用中文。

## 当前基线

- `v0.3.0` 本地 annotated tag 已创建，指向发布准备提交；尚未执行远端 push。
- RC P0/P1 发布门禁已经完成本地验收。
- RC P2 中 i18n 深层替换和快捷键自定义面板已经完成。
- 剩余明确 backlog 主要来自 RC P2 测试维护、任务证据增强、桌面真实输入可靠性、工程文档整理和较长期 Codex-like 产品能力。

## P0：发布后安全基线

P0 不是新功能，而是后续每轮优化前后的固定约束。

| ID | 任务 | 完成标准 | 来源 |
|---|---|---|---|
| PV03-P0-01 | 敏感信息防线 | 每轮提交前确认 diff、文档和测试中没有真实凭据；只记录环境变量名和安全元信息 | 仓库约束 |
| PV03-P0-02 | 工作树保护 | 开始前查看 `git status --short --branch`，不覆盖用户未提交内容 | 仓库约束 |
| PV03-P0-03 | 最小验证 | 文档类改动至少跑 `git diff --check`；代码类改动按影响面跑 Go / 前端定向测试 | 仓库约束 |

## P1：近期优先执行

这些任务已经有明确方向，适合作为近期维护项。当前 `PV03-P1-01` 到 `PV03-P1-05` 均已有第一版闭环，后续只保留为维护基线和复盘入口。

| ID | 任务 | 范围 | 完成标准 | 建议验证 |
|---|---|---|---|---|
| PV03-P1-01 | 拆分 `internal/app/app_test.go` | 按 harness 组装、skills、provider、goal、配置等职责拆成多个同 package 测试文件 | 已完成。原文件已拆成 `app_command_test.go`、`app_goal_test.go`、`app_service_context_test.go` 等领域测试文件 | `go test -count=1 ./internal/app` |
| PV03-P1-02 | 拆分 `internal/app/web_start_test.go` | 按启动、认证、事件、validation、release 或 provider smoke 分组 | 已完成。原文件已拆成 `web_start_plan_test.go`、`web_start_validation_test.go`、`web_start_session_test.go`、`web_start_flow_test.go` 等文件 | `go test -count=1 ./internal/app -run "Test.*Web|TestHandleStart"` |
| PV03-P1-03 | 拆分 `internal/db/db_test.go` | 按 session、message、goal、environment profile、vault、migration 等领域拆分 | 已完成。原文件已拆成 session、message、goal、environment profile、vault、chronicle 等领域测试文件 | `go test -count=1 ./internal/db` |
| PV03-P1-04 | run-scoped diff 持久化 | 不再只依赖当前 Git diff；为单次任务保存可复盘的变更摘要或 artifact | 已完成第一版。run final report 会记录 git snapshot files，Run Details / audit export 已能消费 diff summary artifact；完整 per-run unified diff 仍保留为后续可选增强 | `go test -count=1 ./internal/app ./internal/harness`，必要时做 Web smoke |
| PV03-P1-05 | raw tool / validation timeline artifact | 把关键工具调用、验证命令、摘要和失败重试写成可回放证据 | 已完成第一版。Web run 会持久化 timeline artifact，记录工具调用、工具结果、验证摘要和重试等安全摘要字段 | `go test -count=1 ./internal/app ./internal/harness` |

推荐执行顺序：

1. `PV03-P1-01` 到 `PV03-P1-03` 已完成，测试维护拆分项收口。
2. `PV03-P1-04` 和 `PV03-P1-05` 已完成第一版，任务证据复盘能力已具备基础闭环。
3. 后续若继续增强 P1，应单独设计完整 per-run unified diff artifact，而不是重复拆分已完成测试文件。

## P2：可选但有价值

这些任务不阻塞当前发布，也不建议和 P1 同轮混做。

| ID | 任务 | 范围 | 说明 |
|---|---|---|---|
| PV03-P2-01 | 桌面真实输入可靠性 | 改进真实键盘/鼠标输入前的窗口定位、焦点确认和失败回滚 | 当前只读 smoke 已通过，但 Notepad 真实输入焦点不稳定；后续只在明确授权下演示 |
| PV03-P2-02 | 旧计划文档整理 | 把已完成或被替代的计划归档，保留当前入口 | 优先少改索引，避免误删历史依据 |
| PV03-P2-03 | `internal/app/web.go` 继续拆分复核 | 复查当前体量和职责，确认是否仍需要按路由/中间件继续拆分 | 旧计划提出过，但需先看当前文件实际状态 |
| PV03-P2-04 | 环境 profile “保存并启用”体验 | 前端增加明确的保存并启用入口 | 当前后端支持 `activate: true`，前端默认只保存 |
| PV03-P2-05 | 真实 GitHub 仓库人工验收 | 用真实仓库验证 PR 状态、评论 intake、写入审批和 dry-run | 只记录结果，不记录 token |
| PV03-P2-06 | 自动验证策略优化 | 让模型建议验证、系统自动验证和 release checklist 的职责更清晰 | 避免重型验证默认开启造成成本或时间不可控 |

### P2 当前状态

- `PV03-P2-01` 已完成第一版：桌面输入动作必须提供明确窗口句柄，执行前会聚焦并确认活动窗口一致；不一致时拒绝继续输入。
- `PV03-P2-02` 已完成第一版：`docs/INDEX.md` 当前计划入口收敛为本文档和路线图；RC 验收、下一阶段执行方案、工程收口计划和旧遗留清单均转为已完成/历史依据入口。
- `PV03-P2-03` 已完成复核：`internal/app/web.go` 当前只有安全 fallback 常量，Web 启动/路由在 `web_server.go`，前端资源服务在 `web_frontend.go`，不再需要继续拆分 `web.go`。
- `PV03-P2-04` 已完成第一版：Environment 面板的推断环境卡片新增“保存并启用”入口，直接调用既有 `activate: true` 后端契约；后端回归测试覆盖保存并启用路径。
- `PV03-P2-06` 已完成第一版：自动验证默认仍只跑轻量安全检查；当模型建议重型验证但设置未开启时，会产生明确的 skipped 验证事件和 task_run 状态，避免静默跳过。
- `PV03-P2-05` 已完成现场验收：使用当前 GitHub CLI 登录账号在临时私有仓库 `BinaryLoveLetter/alaric-pv03-github-smoke-20260527-055624` 创建隔离 PR，验证 GitHub 状态可用、PR comment intake 可生成本地任务、PR 创建/更新/评论写入路径 dry-run 均不执行远端写入；只记录仓库名和结果，不记录 token。

## P3：长期方向

这些方向需要更完整产品设计。第一轮执行设计见 [`P3_EXECUTION_DESIGN.md`](P3_EXECUTION_DESIGN.md)，第二轮执行设计见 [`P3_SECOND_ROUND_DESIGN.md`](P3_SECOND_ROUND_DESIGN.md)，第三轮执行设计见 [`P3_THIRD_ROUND_DESIGN.md`](P3_THIRD_ROUND_DESIGN.md)，第四轮执行设计见 [`P3_FOURTH_ROUND_DESIGN.md`](P3_FOURTH_ROUND_DESIGN.md)，第五轮执行设计见 [`P3_FIFTH_ROUND_DESIGN.md`](P3_FIFTH_ROUND_DESIGN.md)，长期方向复盘见 [`P3_LONG_TERM_REVIEW.md`](P3_LONG_TERM_REVIEW.md)，第六轮执行设计见 [`P3_SIXTH_ROUND_DESIGN.md`](P3_SIXTH_ROUND_DESIGN.md)，第七轮执行设计见 [`P3_SEVENTH_ROUND_DESIGN.md`](P3_SEVENTH_ROUND_DESIGN.md)，第八轮执行设计见 [`P3_EIGHTH_ROUND_DESIGN.md`](P3_EIGHTH_ROUND_DESIGN.md)，第九轮执行设计见 [`P3_NINTH_ROUND_DESIGN.md`](P3_NINTH_ROUND_DESIGN.md)，第十轮执行设计见 [`P3_TENTH_ROUND_DESIGN.md`](P3_TENTH_ROUND_DESIGN.md)，第十一轮执行设计见 [`P3_ELEVENTH_ROUND_DESIGN.md`](P3_ELEVENTH_ROUND_DESIGN.md)，第十二轮执行设计见 [`P3_TWELFTH_ROUND_DESIGN.md`](P3_TWELFTH_ROUND_DESIGN.md)，第十三轮执行设计见 [`P3_THIRTEENTH_ROUND_DESIGN.md`](P3_THIRTEENTH_ROUND_DESIGN.md)，第十四轮执行设计见 [`P3_FOURTEENTH_ROUND_DESIGN.md`](P3_FOURTEENTH_ROUND_DESIGN.md)，第十五轮执行设计见 [`P3_FIFTEENTH_ROUND_DESIGN.md`](P3_FIFTEENTH_ROUND_DESIGN.md)，第十六轮执行设计见 [`P3_SIXTEENTH_ROUND_DESIGN.md`](P3_SIXTEENTH_ROUND_DESIGN.md)，第十七轮执行设计见 [`P3_SEVENTEENTH_ROUND_DESIGN.md`](P3_SEVENTEENTH_ROUND_DESIGN.md)，第十八轮执行设计见 [`P3_EIGHTEENTH_ROUND_DESIGN.md`](P3_EIGHTEENTH_ROUND_DESIGN.md)，第十九轮执行设计见 [`P3_NINETEENTH_ROUND_DESIGN.md`](P3_NINETEENTH_ROUND_DESIGN.md)，第二十轮执行设计见 [`P3_TWENTIETH_ROUND_DESIGN.md`](P3_TWENTIETH_ROUND_DESIGN.md)，第二十一轮执行设计见 [`P3_TWENTY_FIRST_ROUND_DESIGN.md`](P3_TWENTY_FIRST_ROUND_DESIGN.md)，第二十二轮执行设计见 [`P3_TWENTY_SECOND_ROUND_DESIGN.md`](P3_TWENTY_SECOND_ROUND_DESIGN.md)，第二十三轮执行设计见 [`P3_TWENTY_THIRD_ROUND_DESIGN.md`](P3_TWENTY_THIRD_ROUND_DESIGN.md)，第二十四轮执行设计见 [`P3_TWENTY_FOURTH_ROUND_DESIGN.md`](P3_TWENTY_FOURTH_ROUND_DESIGN.md)，第二十五轮执行设计见 [`P3_TWENTY_FIFTH_ROUND_DESIGN.md`](P3_TWENTY_FIFTH_ROUND_DESIGN.md)，第二十六轮执行设计见 [`P3_TWENTY_SIXTH_ROUND_DESIGN.md`](P3_TWENTY_SIXTH_ROUND_DESIGN.md)，第二十七轮执行设计见 [`P3_TWENTY_SEVENTH_ROUND_DESIGN.md`](P3_TWENTY_SEVENTH_ROUND_DESIGN.md)，第二十八轮执行设计见 [`P3_TWENTY_EIGHTH_ROUND_DESIGN.md`](P3_TWENTY_EIGHTH_ROUND_DESIGN.md)，第二十九轮执行设计见 [`P3_TWENTY_NINTH_ROUND_DESIGN.md`](P3_TWENTY_NINTH_ROUND_DESIGN.md)，第三十轮执行设计见 [`P3_THIRTIETH_ROUND_DESIGN.md`](P3_THIRTIETH_ROUND_DESIGN.md)，第三十一轮执行设计见 [`P3_THIRTY_FIRST_ROUND_DESIGN.md`](P3_THIRTY_FIRST_ROUND_DESIGN.md)，第三十二轮执行设计见 [`P3_THIRTY_SECOND_ROUND_DESIGN.md`](P3_THIRTY_SECOND_ROUND_DESIGN.md)，第三十三轮执行设计见 [`P3_THIRTY_THIRD_ROUND_DESIGN.md`](P3_THIRTY_THIRD_ROUND_DESIGN.md)，第三十四轮执行设计见 [`P3_THIRTY_FOURTH_ROUND_DESIGN.md`](P3_THIRTY_FOURTH_ROUND_DESIGN.md)，第三十五轮执行设计见 [`P3_THIRTY_FIFTH_ROUND_DESIGN.md`](P3_THIRTY_FIFTH_ROUND_DESIGN.md)，第三十六轮执行设计见 [`P3_THIRTY_SIXTH_ROUND_DESIGN.md`](P3_THIRTY_SIXTH_ROUND_DESIGN.md)，第三十七轮执行设计见 [`P3_THIRTY_SEVENTH_ROUND_DESIGN.md`](P3_THIRTY_SEVENTH_ROUND_DESIGN.md)，第三十八轮执行设计见 [`P3_THIRTY_EIGHTH_ROUND_DESIGN.md`](P3_THIRTY_EIGHTH_ROUND_DESIGN.md)。P3 第一轮到第三十七轮编号项已完成，第三十八轮 `PV03-P3-49A-C` 已完成策划、尚未执行代码迁移。

| ID | 方向 | 说明 |
|---|---|---|
| PV03-P3-01 | Automations 外部触发 | Slack、GitHub issue、Webhook 等外部触发入口 |
| PV03-P3-02 | 团队级治理和审计 | 权限策略、审计导出、团队配置和合规控制 |
| PV03-P3-03 | 云端托管任务 | 远程 devbox、队列、账号同步和云端 runner |
| PV03-P3-04 | Codex-like 编排深化 | 更少显性 UI，更多基于上下文的自动工具选择和证据审查 |

## 暂不做

- 不自动 push 代码或 tag，除非用户明确要求。
- 不把用户提供过的真实 API key 写入 `.z9.toml`、`.alaric.toml`、文档、日志或提交。
- 不在桌面焦点不确定时继续盲目键盘输入。
- 不一次性重排所有历史文档；先用本文档作为后续主入口。
- 不把 P3 方向拆成开发任务，除非先补充独立设计和验收标准。

## 下一步建议

当前统一 backlog 中 P1/P2 项已经收口，P3 第一轮到第三十七轮编号项已完成。第三十八轮执行设计见 [`P3_THIRTY_EIGHTH_ROUND_DESIGN.md`](P3_THIRTY_EIGHTH_ROUND_DESIGN.md)，建议下一步执行 `PV03-P3-49A-C Trigger history panel file extraction`，先把 trigger history 面板从 `EventsTab.tsx` 迁移到独立组件文件，再根据剩余体量决定是否继续抽出 Run Details 数据聚合或普通 event list。
