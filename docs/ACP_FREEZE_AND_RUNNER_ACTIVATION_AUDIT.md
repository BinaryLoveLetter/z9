# ACP 冻结点与真实 runner 激活审计

更新时间：2026-07-03

## 结论

ACP 非执行门禁链冻结在 ACP-67。ACP-68 及后续同形 fixture 不再作为默认推进方向。

冻结原因很直接：ACP-08 到 ACP-67 已经反复证明 `session/prompt` 不会误启动真实 runner、不调用 adapter、不消费 adapter result、不写 prompt/message/payload、不发布远程 endpoint。继续复制更长的 readiness gate 只会增加代码、测试和回归 marker 体量，不会提升可用能力。

后续 ACP 工作应转向真实 runner 激活的最小闭环和可审查收敛，而不是继续增加 ACP-68、ACP-69 这类机械层级。

RAC-01 已输出稳定门禁清单：`docs/ACP_RUNNER_ACTIVATION_CHECKLIST.md`。RAC-02 已补 `ACPPromptRunner` 接口与默认关闭的 `ACPNoOpPromptRunner`；RAC-03 已补默认关闭的 `session/prompt` activation option；RAC-04 已补显式 no-op runner lifecycle update；RAC-05 已补本地 permission resume gate；RAC-06 已输出大体量 diff 审查拆分方案：`docs/ACP_REVIEW_SPLIT_PLAN.md`；RAC-07 已完成 ACP adapter 与 runner activation 核心审查：`docs/ACP_CORE_REVIEW_RAC07.md`；RAC-08 已完成只读 Web endpoint 与导出脚本审查：`docs/ACP_WEB_READONLY_REVIEW_RAC08.md`；RAC-09 已完成前端 Snapshot / Revert 展示面审查：`docs/ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md`；RAC-10 已完成本地 workflow 与门禁审查：`docs/ACP_WORKFLOW_GATE_REVIEW_RAC10.md`；RAC-11 已完成外部对标与路线文档审查：`docs/ACP_ROUTE_DOC_REVIEW_RAC11.md`；RAC-12 已完成共享索引、API 和进度文档审查：`docs/ACP_SHARED_DOC_REVIEW_RAC12.md`。默认 CLI / stdio 入口仍不进入 runner。

## 当前已完成能力

- Web 侧已有只读 session snapshot、session revert plan 和 ACP capabilities draft。
- `cmd/alaric-acp` / `internal/acp` 已有 stdio JSON-RPC skeleton，覆盖 `initialize`、`session/new`、`session/list`、`session/update`、`session/cancel` 和非执行 `session/prompt`。
- `session/prompt` 默认返回 refusal / non-executing metadata，不保存 prompt body、message body、event data、tool output、diff、file content、stdout/stderr 或完整 payload。
- `internal/acp` 已有 `ACPPromptRunner` 接口和默认关闭的 `ACPNoOpPromptRunner`，可在显式 no-op 测试路径中产出安全生命周期事件、stop reason、计数和布尔边界。
- `internal/acp` 已有 `WithACPPromptRunnerActivation` 本地 option；只有显式注入 runner、启用 no-op、确认 operator confirmation 并提供显式 permission decision 时，`session/prompt` 才会进入 no-op runner。
- 显式 no-op runner 路径会追加 `prompt_runner_noop_lifecycle_update`，把 runner 事件安全摘要映射为 completed plan entries，再 flush 最终 prompt response。
- 显式 no-op runner 可要求本地 permission resume confirmation；未确认时只追加 `prompt_runner_permission_wait_update` 并 refusal，不调用 runner、不派发 client permission request。
- ACP-67 作为最新非执行门禁，`Prompt...CheckCount=78`，blocked reason 为 7 个。
- `ACPRunnerPreflightGate` 当前聚合计数为 `RequiredGateCount=79`、`PassedGateCount=23`、`BlockedGateCount=56`。
- agent regression、internal/acp 测试和 CLI prompt 测试已覆盖 ACP-67 非执行边界。

## 当前没有完成的能力

- 真实 model runner 尚未接入。
- 真实 tool runner 尚未接入。
- `session/prompt` 尚未把控制权交给真实 runner；no-op runner 只在显式本地 option 下接入，默认入口仍关闭。
- client permission request/response 仍是 skeleton；当前只完成本地显式 resume gate，没有外部 client permission wire 的真实等待和恢复执行。
- pending response / final response 没有真实 flush 到客户端完成一次可用 prompt turn。
- run registry close、cleanup、retention、audit export/archive/publish/finalize 等仍是非执行元数据。
- 远程 ACP endpoint、remote auth、stream routing 和 endpoint publication 仍不发布。

## 冻结规则

- 不再新增 ACP-68、ACP-69 或更长同形 fixture，除非先证明存在新的真实集成风险，而不是命名链条自然延伸。
- 不再通过更长 Go 类型名表达进度；后续新增类型必须对应真实接口、真实状态机或真实审批边界。
- 不再把 regression marker 当作主要交付物；marker 只服务已有关键边界，不驱动新功能。
- 不删除 ACP-67 以前的安全边界，但后续应优先做归并、命名压缩和可审查拆分。
- 任何真实 runner 激活都必须默认关闭，通过本地显式配置、operator confirmation 和测试门禁同时满足后才允许进入。

## 下一阶段目标

下一阶段不叫 ACP-68，改为 Runner Activation Consolidation。

目标是做一个最小但真实的本地闭环：

1. 把 ACP-67 前置门禁归并成稳定 checklist，避免继续扩展重复 fixture。
2. 定义 `ACPPromptRunner` 的真实接口边界，包括输入、输出、取消、permission、tool call 和错误模型。
3. 增加一个默认关闭的本地 runner activation 配置，不读取或写入真实密钥值。
4. 先接入 no-op / fake runner 完成一次真实状态机流转：prompt run created、permission checked、runner invoked、event consumed、final response prepared、prompt run completed。
5. 在 `session/prompt` 中只在显式开关和本地 confirmation 都满足时进入 runner，否则继续返回当前 refusal。
6. 在 CLI 和 Web 只展示安全摘要、计数和 blocked reason，不展示 prompt 原文或 runner payload。
7. 用小范围测试覆盖成功、拒绝、取消、permission denied、runner error 和 no-store 边界。

## 建议拆分

- RAC-01：ACP-67 门禁归并审计，输出稳定 checklist，不改执行行为。已完成，见 `ACP_RUNNER_ACTIVATION_CHECKLIST.md`。
- RAC-02：定义 `ACPPromptRunner` 接口与 no-op runner，补单元测试。已完成，默认入口仍关闭。
- RAC-03：把 `session/prompt` 从纯 refusal 改成默认关闭的可切换状态机入口。已完成，默认入口仍关闭。
- RAC-04：实现 no-op runner 的真实 prompt turn 生命周期闭环。已完成，输出安全 lifecycle update。
- RAC-05：接入本地 confirmation / permission bridge 的显式等待与恢复 gate。已完成，未确认不调用 runner，确认后恢复 no-op runner。
- RAC-06：整理当前 ACP 大体量 diff，拆成可审查提交块。已完成，见 `ACP_REVIEW_SPLIT_PLAN.md`。
- RAC-07：按 RAC-06 提交块执行 staged diff 审查，先审查 ACP adapter 与 runner activation 核心。已完成，缺显式 permission decision 时 fail-closed。
- RAC-08：审查只读 Web 能力 endpoint 和导出脚本。已完成，见 `ACP_WEB_READONLY_REVIEW_RAC08.md`。
- RAC-09：审查前端 Snapshot / Revert 展示面，确认 UI 不提供执行恢复入口。已完成，见 `ACP_FRONTEND_SNAPSHOT_REVIEW_RAC09.md`。
- RAC-10：审查本地 workflow 与门禁，确认 ACP、snapshot、revert plan 与前端变更的影响范围映射准确。已完成，见 `ACP_WORKFLOW_GATE_REVIEW_RAC10.md`。
- RAC-11：审查外部对标和路线文档，确认只读草案不被写成生产承诺。已完成，见 `ACP_ROUTE_DOC_REVIEW_RAC11.md`。
- RAC-12：收尾共享索引、API 和进度文档，确认只读接口与审查状态一致。已完成，见 `ACP_SHARED_DOC_REVIEW_RAC12.md`。

## 验收口径

- 默认配置下 `session/prompt` 仍不执行真实 model/tool，不写 payload。
- 开启本地 no-op runner 时，能完成一次不含敏感内容的 prompt turn 生命周期。
- 要求本地 permission resume 时，未确认必须停在安全 wait/refusal；确认后才允许进入 no-op runner。
- 真实 model/tool runner 仍必须单独显式开启，不随 no-op runner 自动开启。
- 测试至少覆盖 `internal/acp`、`cmd/alaric-acp` 和 agent regression 关键边界。
- 提交前必须通过 `scripts/pre-commit-local.ps1 -PlanOnly`，并按影响范围运行 Go 测试。
