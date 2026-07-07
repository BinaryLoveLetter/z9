# 架构收口计划

本计划记录当前架构体检结论和下一轮收口顺序。目标不是马上大拆代码，而是先让 Module、Interface、Seam 和验证入口变清楚，避免继续把新能力堆进已经过大的实现面。

## 当前判断

- 整体架构仍然健康：`internal/app` 作为组合根和 entry adapter 层，核心能力主要落在顶层 `internal/*` Module。
- 架构护栏已经存在：`internal/architecture/boundary_test.go` 会检查核心包不要反向依赖 `internal/app`。
- 当前主要问题不是依赖方向错误，而是少数 Module 的实现面过大，影响 Locality 和后续审查。

## 主要压力点

| 区域 | 当前状态 | 风险 |
| --- | --- | --- |
| `internal/acp` | `server.go` 和 `server_test.go` 体量极大 | ACP `session/prompt` 真实 runner 激活后，协议、session、permission、audit 和 update mapping 容易互相缠绕。 |
| `internal/app` | 组合根正确，但 Web/CLI/runtime/release/audit handler 同 package 聚集 | 新 Web 能力容易继续加到上层 package，导致 Interface 越来越宽。 |
| `frontend/src/components/inspector` | 面板族体量最大 | 面板展示、数据整理、交互状态容易混在同一文件，影响 UI 改动审查。 |
| 架构文档 | README 旧结构把核心包写在 `internal/app/*` 下 | Agent 和人会按过期结构找代码，增加错误修改概率。 |

## 收口原则

- `internal/app` 继续作为组合根和 entry adapter 层，不下沉核心业务规则。
- 新能力优先沉到顶层 `internal/*` Module；只有 HTTP 解析、响应格式、前端资源和组合逻辑留在 `internal/app`。
- 不为了抽象而新增 Seam；至少出现两个 Adapter 或一个清晰测试面时再抽 Interface。
- 拆分必须保持行为不变，先移动类型、纯转换、路由表和验证规则，再考虑改 Interface。
- 测试应该穿过 Module 的外部 Interface；如果测试必须跨过 Interface 直接读实现细节，说明 Module 形状需要继续收敛。

## 分阶段任务

### ARC-01：架构事实对齐

状态：已完成。

- 更新 README 架构图，反映真实 `internal/*` 顶层 Module。
- 更新 `docs/PROJECT_CONTEXT_SUMMARY.md`，让 Agent 默认上下文不再把核心能力误写成 `internal/app/*`。
- 在 `docs/INDEX.md` 加入本计划入口。
- 每轮架构文档变更运行 `scripts/pre-commit-local.ps1 -PlanOnly` 和 `go test -count=1 ./internal/architecture`。

完成标准：

- 文档中的入口、核心 Module 和架构约束与源码一致。
- 新 Agent 读取上下文后能把 Web shell、runner、harness、ACP、provider、tools 分到正确位置。

### ARC-02：ACP Server 变深

状态：进行中。已完成多轮行为不变实现拆分：`protocol.go`、`session_state.go`、`updates.go`、`permission_gate.go`、`audit_confirmation.go`、`cancel_lifecycle.go`、`runner_connector_preflight.go`、`execution_handoff_dry_run.go`、`model_runner_contract.go`、`tool_runner_contract.go`、`runner_event_stream.go`、`stop_reason_mapping.go`、`final_response_envelope.go`、`runner_execution_dry_run.go`、`prompt_runner_activation.go`、`prompt_runner_activation_kill_switch.go`、`prompt_runner_activation_readiness_matrix.go`、`prompt_runner_activation_unlock_policy.go`、`prompt_runner_activation_implementation_entry.go`、`prompt_runner_noop_activation_harness.go`、`prompt_runner_noop_event_update_bridge.go`、`prompt_runner_noop_response_flush_bridge.go`、`prompt_runner_real_run_readiness_review.go`、`prompt_runner_real_run_activation_rehearsal_gate.go`、`prompt_runner_operator_enablement_checklist.go`、`prompt_runner_controlled_activation_entry.go` 和 `prompt_runner_adapter_wiring_proof.go` 已从 `server.go` 拆出，保持同 package 和外部 Interface 不变；其中 `cancel_lifecycle.go` 已承接非执行 cancel lifecycle bridge / report / snapshot / server adapter，`runner_connector_preflight.go` 已承接非执行 runner connector preflight request / report / bridge / snapshot / server adapter，`execution_handoff_dry_run.go` 已承接非执行 execution handoff dry-run request / report / bridge / snapshot / server adapter，`model_runner_contract.go` 已承接非执行 model runner contract request / report / bridge / snapshot / server adapter，`tool_runner_contract.go` 已承接非执行 tool runner contract request / report / bridge / snapshot / server adapter，`runner_event_stream.go` 已承接非执行 runner event stream request / report / bridge / snapshot / server adapter，`stop_reason_mapping.go` 已承接非执行 stop reason mapping request / report / bridge / snapshot / server adapter，`final_response_envelope.go` 已承接非执行 final response envelope request / report / bridge / snapshot / server adapter，`runner_execution_dry_run.go` 已承接非执行 runner execution dry-run request / report / bridge / snapshot / server adapter，`prompt_runner_activation.go` 已承接非执行 prompt runner activation gate request / report / bridge / snapshot / server adapter，`prompt_runner_activation_kill_switch.go` 已承接非执行 prompt runner activation kill-switch binding request / report / snapshot helper / server adapter，`prompt_runner_activation_readiness_matrix.go` 已承接非执行 prompt runner activation readiness matrix request / row / report / server adapter，`prompt_runner_activation_unlock_policy.go` 已承接非执行 prompt runner activation dry-run unlock policy request / check / report / server adapter，`prompt_runner_activation_implementation_entry.go` 已承接非执行 prompt runner activation implementation entry request / check / report / server adapter，`prompt_runner_noop_activation_harness.go` 已承接非执行 prompt runner no-op activation harness request / check / report / server adapter，`prompt_runner_noop_event_update_bridge.go` 已承接非执行 prompt runner no-op event/update bridge request / check / report / server adapter，`prompt_runner_noop_response_flush_bridge.go` 已承接非执行 prompt runner no-op response flush bridge request / check / report / server adapter，`prompt_runner_real_run_readiness_review.go` 已承接非执行 prompt runner real-run readiness review request / check / report / server adapter，`prompt_runner_real_run_activation_rehearsal_gate.go` 已承接非执行 prompt runner real-run activation rehearsal gate request / check / report / server adapter，`prompt_runner_operator_enablement_checklist.go` 已承接非执行 prompt runner operator enablement checklist request / check / meta / report / server adapter，`prompt_runner_controlled_activation_entry.go` 已承接非执行 prompt runner controlled activation entry request / check / meta / report / server adapter，`prompt_runner_adapter_wiring_proof.go` 已承接非执行 prompt runner adapter wiring proof request / check / meta / report / server adapter。测试层已开始按相同 Module 边界拆分，新增 `updates_test.go`、`permission_gate_test.go`、`audit_confirmation_test.go`、`readiness_test.go`、`runner_dry_run_test.go`、`prompt_runner_activation_test.go`、`prompt_runner_activation_readiness_test.go`、`prompt_runner_noop_bridge_test.go`、`prompt_runner_activation_control_test.go`、`prompt_runner_adapter_quarantine_test.go`、`prompt_turn_quarantine_test.go`、`prompt_turn_lifecycle_test.go`、`prompt_turn_run_registry_test.go`、`prompt_turn_run_registry_retention_test.go`、`prompt_turn_run_registry_retention_purge_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_continuation_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_test.go`、`prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_follow_up_test.go`、`runner_preflight_gate_test.go`、`session_adapter_test.go`、`prompt_noop_runner_test.go`、`cancel_lifecycle_test.go` 和 `test_helpers_test.go`。

目标：把 `internal/acp` 从单文件巨型实现，收成几个小 Interface、深 Module 和内部 Seam。第一轮只移动代码，不改行为。

建议拆分顺序：

1. `protocol`：method 常量、error code、JSON-RPC request/response、initialize capability 类型。已完成首批拆分。
2. `session_state`：session metadata、prompt lifecycle、session list/load/prompt 参数。已完成首批拆分。
3. `permission_gate`：ACP permission request/response、本地 permission.Engine 映射、fail-closed 规则。已完成 ToolKind / permission request 常量、request / wire 类型、`ACPPermissionBridge`、`ACPToolBoundary`、`ACPPermissionWireBridge`、permission request lifecycle 和 fail-closed helper 拆分。
4. `updates`：`session/update` plan/tool/usage/message notification 构造和 outbound-only 约束。已完成 wire 常量、wire 类型、update input 类型、update emitter 构造、notification adapter、`_meta` 汇总 helper 和 update sanitizer 拆分。
5. `audit` / `confirmation`：audit class、audit record sanitization、export-ready summary 和 confirmation broker。已完成 audit / confirmation 类型、server adapter、snapshot、sink / broker 实现和 audit / confirmation sanitizer 拆分。
6. `cancel_lifecycle`：non-executing cancel lifecycle bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
7. `runner_connector_preflight`：model/tool runner connector dry-run readiness bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
8. `execution_handoff_dry_run`：model/tool execution handoff dry-run bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
9. `model_runner_contract`：model runner input/output/event contract fixture bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
10. `tool_runner_contract`：tool runner input/output/event contract fixture bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
11. `runner_event_stream`：runner event sequence / cancel / model / tool / update mapping fixture bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
12. `stop_reason_mapping`：stop reason end-turn / refusal / cancel / token / max-turn / error mapping fixture bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
13. `final_response_envelope`：final response pending flush / stop reason / meta envelope / update flush / cancel mapping fixture bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
14. `runner_execution_dry_run`：runner execution connector / handoff / event stream / stop reason / final response dry-run coordinator bridge、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
15. `prompt_runner_activation`：prompt runner activation fail-closed gate、dry-run readiness composition、report、snapshot 和 server adapter。已完成 request / report / bridge / snapshot / server adapter 拆分。
16. `prompt_runner_activation_kill_switch`：prompt runner activation kill-switch config/env/default binding、read-only report、snapshot helper 和 server adapter。已完成 request / report / snapshot helper / server adapter 拆分。
17. `prompt_runner_activation_readiness_matrix`：prompt runner activation kill-switch / activation / model / tool readiness matrix、row、report 和 server adapter。已完成 request / row / report / server adapter 拆分。
18. `prompt_runner_activation_unlock_policy`：prompt runner activation readiness matrix / dry-run unlock / rollback switch policy、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
19. `prompt_runner_activation_implementation_entry`：prompt runner activation implementation switch / rollback / local-only / operator confirmation / no-store / test gate entry、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
20. `prompt_runner_noop_activation_harness`：prompt runner no-op activation harness switch / adapter wiring / rollback / audit / update / cancel / permission / result / completion gate、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
21. `prompt_runner_noop_event_update_bridge`：prompt runner no-op activation harness / event sequence / update envelope / completion envelope / cancel envelope / redaction / stop reason gate、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
22. `prompt_runner_noop_response_flush_bridge`：prompt runner no-op event/update bridge / pending response flush / completion flush / cancelled flush / redaction / stop reason / meta envelope gate、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
23. `prompt_runner_real_run_readiness_review`：prompt runner real-run readiness review / kill-switch / activation / implementation / rollback / operator / test / regression gate、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
24. `prompt_runner_real_run_activation_rehearsal_gate`：prompt runner real-run readiness review / activation rehearsal switch / kill-switch / rollback / operator / test / regression gate、check、report 和 server adapter。已完成 request / check / report / server adapter 拆分。
25. `prompt_runner_operator_enablement_checklist`：prompt runner activation rehearsal gate / operator enablement switch / kill-switch / operator confirmation / runbook / rollback confirmation / release readiness gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
26. `prompt_runner_controlled_activation_entry`：prompt runner operator enablement checklist / controlled activation switch / kill-switch / allowlist / rollback / gate chain / release readiness gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
27. `prompt_runner_adapter_wiring_proof`：prompt runner controlled activation entry / adapter wiring proof switch / runner adapter wiring / rollback drill / failure envelope / adapter boundary gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
28. `prompt_runner_adapter_invocation_quarantine`：prompt runner adapter wiring proof / adapter invocation quarantine switch / policy / allowlist / dry-run envelope / response boundary / side-effect boundary gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
29. `prompt_runner_adapter_result_quarantine`：prompt runner adapter invocation quarantine / adapter result quarantine switch / policy / result envelope / response capture / failure envelope / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
30. `prompt_runner_response_dispatch_quarantine`：prompt runner adapter result quarantine / response dispatch quarantine switch / policy / response envelope / client response quarantine / completion handoff / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
31. `prompt_turn_completion_quarantine`：prompt runner response dispatch quarantine / prompt turn completion quarantine switch / policy / completion envelope / terminal stopReason quarantine / audit handoff / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
32. `prompt_turn_final_response_handoff`：prompt turn completion quarantine / final response handoff switch / policy / handoff envelope / single-response guarantee / stopReason handoff / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
33. `prompt_turn_response_commit_quarantine`：prompt turn final response handoff / response commit quarantine switch / policy / response commit envelope / single-response commit / client response write barrier / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
34. `prompt_turn_terminal_response_delivery`：prompt turn response commit quarantine / terminal response delivery switch / policy / terminal response envelope / single terminal response / client delivery barrier / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
35. `prompt_turn_completion_state_commit`：prompt turn terminal response delivery / completion state commit switch / policy / completion state envelope / single terminal completion / persistence barrier / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
36. `prompt_turn_lifecycle_close`：prompt turn completion state commit / lifecycle close switch / policy / lifecycle close envelope / run registry close readiness / close audit / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
37. `prompt_turn_run_registry_finalizer`：prompt turn lifecycle close / run registry finalizer switch / policy / finalizer envelope / single-close barrier / finalizer audit / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
38. `prompt_turn_run_registry_close_commit`：prompt turn run registry finalizer / close commit switch / policy / close commit envelope / single-close commit / close commit audit / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
39. `prompt_turn_run_registry_cleanup_audit`：prompt turn run registry close commit / cleanup audit switch / policy / cleanup audit envelope / single-cleanup audit / cleanup audit record / redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
40. `prompt_turn_run_registry_retention_policy`：prompt turn run registry cleanup audit / retention policy switch / retention policy / retention envelope / local retention boundary / retention audit summary / retention redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
41. `prompt_turn_run_registry_retention_expiry_review`：prompt turn run registry retention policy / expiry review switch / retention expiry review / expiry envelope / expiry boundary / expiry audit / expiry redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
42. `prompt_turn_run_registry_retention_purge_rehearsal`：prompt turn run registry retention expiry review / purge rehearsal switch / purge rehearsal / purge dry-run plan / purge boundary / purge audit / purge redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
43. `prompt_turn_run_registry_retention_purge_commit`：prompt turn run registry retention purge rehearsal / purge commit switch / purge commit / purge commit envelope / purge commit boundary / purge commit audit / purge commit redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
44. `prompt_turn_run_registry_retention_purge_audit_trail`：prompt turn run registry retention purge commit / purge audit trail switch / purge audit trail / audit trail envelope / audit trail boundary / audit trail record / audit trail redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
45. `prompt_turn_run_registry_retention_purge_audit_export`：prompt turn run registry retention purge audit trail / purge audit export switch / purge audit export / audit export envelope / audit export boundary / audit export record / audit export redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
46. `prompt_turn_run_registry_retention_purge_audit_export_review`：prompt turn run registry retention purge audit export / purge audit export review switch / purge audit export review / audit export review envelope / audit export review boundary / audit export review record / audit export review redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
47. `prompt_turn_run_registry_retention_purge_audit_export_publish`：prompt turn run registry retention purge audit export review / purge audit export publish switch / purge audit export publish / audit export publish envelope / audit export publish boundary / audit export publish record / audit export publish redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
48. `prompt_turn_run_registry_retention_purge_audit_export_archive`：prompt turn run registry retention purge audit export publish / purge audit export archive switch / purge audit export archive / audit export archive envelope / audit export archive boundary / audit export archive record / audit export archive redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
49. `prompt_turn_run_registry_retention_purge_audit_export_archive_review`：prompt turn run registry retention purge audit export archive / purge audit export archive review switch / purge audit export archive review / audit export archive review envelope / audit export archive review boundary / audit export archive review record / audit export archive review redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。
50. `prompt_turn_run_registry_retention_purge_audit_export_archive_publish`：prompt turn run registry retention purge audit export archive review / purge audit export archive publish switch / purge audit export archive publish / audit export archive publish envelope / audit export archive publish boundary / audit export archive publish record / audit export archive publish redaction gate、check、meta、report 和 server adapter。已完成 request / check / meta / report / server adapter 拆分。

完成标准：

- `server.go` 不再承载协议类型、session 状态、permission 映射、audit 细节、cancel lifecycle bridge / report / snapshot 实现、runner connector preflight 实现、execution handoff dry-run 实现、model runner contract 实现、tool runner contract 实现、runner event stream 实现、stop reason mapping 实现、final response envelope 实现、runner execution dry-run 实现、prompt runner activation gate 实现、prompt runner activation kill-switch binding 实现、prompt runner activation readiness matrix 实现、prompt runner activation dry-run unlock policy 实现、prompt runner activation implementation entry 实现、prompt runner no-op activation harness 实现、prompt runner no-op event/update bridge 实现、prompt runner no-op response flush bridge 实现、prompt runner real-run readiness review 实现、prompt runner real-run activation rehearsal gate 实现、prompt runner operator enablement checklist 实现、prompt runner controlled activation entry 实现和 prompt runner adapter wiring proof 实现。
- 最新拆分后，prompt runner adapter invocation quarantine、prompt runner adapter result quarantine、prompt runner response dispatch quarantine、prompt turn completion quarantine、prompt turn final response handoff、prompt turn response commit quarantine、prompt turn terminal response delivery、prompt turn completion state commit、prompt turn lifecycle close、prompt turn run registry finalizer、prompt turn run registry close commit、prompt turn run registry cleanup audit、prompt turn run registry retention policy、prompt turn run registry retention expiry review、prompt turn run registry retention purge rehearsal、prompt turn run registry retention purge commit、prompt turn run registry retention purge audit trail、prompt turn run registry retention purge audit export、prompt turn run registry retention purge audit export review、prompt turn run registry retention purge audit export publish、prompt turn run registry retention purge audit export archive、prompt turn run registry retention purge audit export archive review 和 prompt turn run registry retention purge audit export archive publish request / check / meta / report / server adapter 也已不再由 `server.go` 承载；下一刀优先继续拆 prompt turn run registry retention purge audit export archive publish review。
- `server_test.go` 已开始按上述 Module 分成聚焦测试，readiness 用例已拆到 `readiness_test.go`，runner dry-run coordinator 用例已拆到 `runner_dry_run_test.go`，prompt runner activation 门禁用例已拆到 `prompt_runner_activation_test.go`，activation readiness 用例已拆到 `prompt_runner_activation_readiness_test.go`，no-op bridge 用例已拆到 `prompt_runner_noop_bridge_test.go`，activation control 用例已拆到 `prompt_runner_activation_control_test.go`，adapter quarantine 用例已拆到 `prompt_runner_adapter_quarantine_test.go`，prompt turn quarantine 用例已拆到 `prompt_turn_quarantine_test.go`，prompt turn lifecycle 用例已拆到 `prompt_turn_lifecycle_test.go`，prompt turn run registry 用例已拆到 `prompt_turn_run_registry_test.go`，prompt turn run registry retention 用例已拆到 `prompt_turn_run_registry_retention_test.go`，prompt turn run registry retention purge 用例已拆到 `prompt_turn_run_registry_retention_purge_test.go`，prompt turn run registry retention purge audit export 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_test.go`，prompt turn run registry retention purge audit export archive 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_test.go`，prompt turn run registry retention purge audit export archive publish review 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_test.go`，prompt turn run registry retention purge audit export archive publish review final 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_test.go`，prompt turn run registry retention purge audit export archive publish review continuation 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_continuation_test.go`，prompt turn run registry retention purge audit export archive publish review final review 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_test.go`，prompt turn run registry retention purge audit export archive publish review final review follow-up 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_test.go`，prompt turn run registry retention purge audit export archive publish review final review follow-up final 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_test.go`，prompt turn run registry retention purge audit export archive publish review final review follow-up final follow-up 用例已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish_review_final_review_follow_up_final_follow_up_test.go`，runner preflight gate 聚合用例已拆到 `runner_preflight_gate_test.go`，session/cancel/update adapter 和 JSON wire 用例已拆到 `session_adapter_test.go`，prompt/no-op runner skeleton 用例已拆到 `prompt_noop_runner_test.go`，cancel lifecycle 用例已拆到 `cancel_lifecycle_test.go`，共享测试 helper 已拆到 `test_helpers_test.go`，cancel lifecycle helper implementation 已拆到 `cancel_lifecycle.go`，runner connector preflight implementation 已拆到 `runner_connector_preflight.go`，execution handoff dry-run implementation 已拆到 `execution_handoff_dry_run.go`，model runner contract implementation 已拆到 `model_runner_contract.go`；后续转入 `server.go` 对应辅助逻辑拆分。
- tool runner contract implementation 已拆到 `tool_runner_contract.go`，runner event stream implementation 已拆到 `runner_event_stream.go`，stop reason mapping implementation 已拆到 `stop_reason_mapping.go`，final response envelope implementation 已拆到 `final_response_envelope.go`，runner execution dry-run implementation 已拆到 `runner_execution_dry_run.go`，prompt runner activation gate implementation 已拆到 `prompt_runner_activation.go`，prompt runner activation kill-switch binding implementation 已拆到 `prompt_runner_activation_kill_switch.go`，prompt runner activation readiness matrix implementation 已拆到 `prompt_runner_activation_readiness_matrix.go`，prompt runner activation dry-run unlock policy implementation 已拆到 `prompt_runner_activation_unlock_policy.go`，prompt runner activation implementation entry 已拆到 `prompt_runner_activation_implementation_entry.go`，prompt runner no-op activation harness 已拆到 `prompt_runner_noop_activation_harness.go`，prompt runner no-op event/update bridge 已拆到 `prompt_runner_noop_event_update_bridge.go`，prompt runner no-op response flush bridge 已拆到 `prompt_runner_noop_response_flush_bridge.go`，prompt runner real-run readiness review 已拆到 `prompt_runner_real_run_readiness_review.go`，prompt runner real-run activation rehearsal gate 已拆到 `prompt_runner_real_run_activation_rehearsal_gate.go`，prompt runner operator enablement checklist 已拆到 `prompt_runner_operator_enablement_checklist.go`，prompt runner controlled activation entry 已拆到 `prompt_runner_controlled_activation_entry.go`，prompt runner adapter wiring proof 已拆到 `prompt_runner_adapter_wiring_proof.go`，prompt runner adapter invocation quarantine 已拆到 `prompt_runner_adapter_invocation_quarantine.go`，prompt runner adapter result quarantine 已拆到 `prompt_runner_adapter_result_quarantine.go`，prompt runner response dispatch quarantine 已拆到 `prompt_runner_response_dispatch_quarantine.go`，prompt turn completion quarantine 已拆到 `prompt_turn_completion_quarantine.go`，prompt turn final response handoff 已拆到 `prompt_turn_final_response_handoff.go`，prompt turn response commit quarantine 已拆到 `prompt_turn_response_commit_quarantine.go`，prompt turn terminal response delivery 已拆到 `prompt_turn_terminal_response_delivery.go`，prompt turn completion state commit 已拆到 `prompt_turn_completion_state_commit.go`，prompt turn lifecycle close 已拆到 `prompt_turn_lifecycle_close.go`，prompt turn run registry finalizer 已拆到 `prompt_turn_run_registry_finalizer.go`，prompt turn run registry close commit 已拆到 `prompt_turn_run_registry_close_commit.go`，prompt turn run registry cleanup audit 已拆到 `prompt_turn_run_registry_cleanup_audit.go`，prompt turn run registry retention policy 已拆到 `prompt_turn_run_registry_retention_policy.go`，prompt turn run registry retention expiry review 已拆到 `prompt_turn_run_registry_retention_expiry_review.go`，prompt turn run registry retention purge rehearsal 已拆到 `prompt_turn_run_registry_retention_purge_rehearsal.go`，prompt turn run registry retention purge commit 已拆到 `prompt_turn_run_registry_retention_purge_commit.go`，prompt turn run registry retention purge audit trail 已拆到 `prompt_turn_run_registry_retention_purge_audit_trail.go`，prompt turn run registry retention purge audit export 已拆到 `prompt_turn_run_registry_retention_purge_audit_export.go`，prompt turn run registry retention purge audit export review 已拆到 `prompt_turn_run_registry_retention_purge_audit_export_review.go`，prompt turn run registry retention purge audit export publish 已拆到 `prompt_turn_run_registry_retention_purge_audit_export_publish.go`，prompt turn run registry retention purge audit export archive 已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive.go`，prompt turn run registry retention purge audit export archive review 已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_review.go`，prompt turn run registry retention purge audit export archive publish 已拆到 `prompt_turn_run_registry_retention_purge_audit_export_archive_publish.go`；后续优先继续拆 prompt turn run registry retention purge audit export archive publish review 或 prompt-turn ACP 辅助逻辑。
- `go test -count=1 ./internal/acp` 继续通过。
- 默认行为仍是非执行 / 默认关闭 runner activation。

### ARC-03：`internal/app` 用例分面

状态：待执行。

目标：保留 `internal/app` 的组合根角色，但减少 HTTP handler 中的业务规则密度。

建议路线：

1. 给 Web handler 按用例建立更清晰的内部分面：status、workspace、runtime、start、review、release、session、acp。
2. 对高复用转换逻辑优先沉到已有顶层 Module，例如 `release`、`runner`、`review`、`git`、`worktree`。
3. 新增 Web 只读能力时，先问：这个行为是否能通过已有顶层 Module 的 Interface 表达？如果能，不在 `internal/app` 新造实现。
4. 保持 `internal/architecture/boundary_test.go` 为硬护栏，必要时新增规则而不是靠口头约定。

完成标准：

- `internal/app` 新增代码主要是 request/response、routing、adapter glue。
- 关键用例的测试可以在顶层 Module 测核心规则，在 `internal/app` 测 Web adapter。

### ARC-04：前端 Inspector 收口

状态：待执行。

目标：降低 inspector 面板族的审查成本，让展示、数据整理和交互状态更有 Locality。

建议路线：

1. 大面板优先拆出 `types/helpers`，保持 view 文件只负责布局和交互。
2. `runDetailsHelpers.ts` 这类已存在 helper 继续作为模式模板。
3. 面板新增复杂状态前，优先看是否应该进入 store 或独立 hook。
4. 每次 UI 收口配套最小单测或 smoke，避免只靠截图判断。

完成标准：

- 单个面板文件不继续无上限增长。
- 数据归一化、空态判断、风险排序等规则有独立测试。

## 下一步优先级

1. 继续 ARC-02，下一刀优先拆 `server.go` 中仍留在巨型文件里的 prompt turn run registry retention purge commit 或 prompt-turn 相关 ACP 辅助逻辑，仍保持同 package 和行为不变。
2. ARC-02 稳住后再处理 `internal/app`，避免同时拆 ACP 和 Web shell 造成审查范围过大。
3. 前端 inspector 收口跟随 UI 工作推进，不和 ACP 拆分混在同一提交块。

## 验证清单

- `go test -count=1 ./internal/architecture`
- `go test -count=1 ./internal/acp`
- `go test -count=1 ./internal/app`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\test-impact-plan.ps1`
- `powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly`
