# ACP Adapter ADR

**日期**：2026-06-29
**状态**：accepted
**决策人**：项目维护者、Codex

## 背景

Alaric 已经具备本地 Web API、session、permission audit、MCP、worktree review、session snapshot 和 session revert plan，但这些能力目前是 Alaric 自有接口，不是 ACP JSON-RPC server。

ACP v1 要求连接先通过 `initialize` 协商 `protocolVersion`、client capabilities、agent capabilities 和 authentication methods。创建或加载 session 也必须在 initialization 之后执行。官方文档同时说明本地 agent 以 editor subprocess 形式通过 JSON-RPC over stdio 通信，远程 HTTP/WebSocket 仍在推进和 RFD 讨论中。

因此，下一步不能直接把 `/api/status`、`/api/session/snapshot` 或 `GET /api/acp/capabilities` 包装成“兼容 ACP”的外部接口；必须先定义 adapter 的边界、transport、method 语义、权限路径和禁止能力。

## 决策

Alaric 的第一版 ACP adapter 采用 **stdio-first** 的本地 subprocess adapter，后续代码入口建议为 `cmd/alaric-acp`，核心协议包建议为 `internal/acp`。

第一版只做 adapter skeleton：验证 JSON-RPC envelope、`initialize` draft、固定 capability 输出、进程启动/关闭和错误响应。`session/prompt` 只允许非执行 stopReason 边界响应，不调用模型、不调用工具、不写文件、不连接外部 MCP server、不声明 ACP-compliant Agent。

ACP-08 第一阶段已新增 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，定义真实 `session/prompt` 前置链路，包括 `ACPRunRegistry`、`ACPPromptRunner`、`ACPUpdateEmitter`、`ACPPermissionBridge`、`ACPToolBoundary`、`ACPAuditSink`、pending response、cancel flush、StopReason 策略、local confirmation 和 no-upload/no remote write 边界。该文档是后续实现门禁，不代表执行入口已开放。

ACP-08B 已在 `internal/acp` 中实现非执行 run registry 骨架：`session/prompt` 会登记 adapter-local run、生成脱敏 `session/update` plan notification、flush pending response 后返回 `refusal`；`session/cancel` 可标记 active run，并让 pending response 以 `cancelled` 收尾。该骨架不调用模型、不执行工具、不写文件，也不把 prompt body 写入状态或 audit。

ACP-08C 已在 `internal/acp` 中实现非执行 permission bridge / tool boundary 骨架：`ACPPermissionBridge` 复用本地 `permission.Engine` 做危险 bash、敏感路径和未知工具 deny probe，外部 `selected` outcome 不能把本地 deny 提升为 allow；`ACPToolBoundary` 完成本地工具到 ACP `ToolKind` 的只读分类，并把脱敏摘要写入 prompt response 与 pending plan update `_meta.alaric.local`。该骨架不注册 `session/request_permission` handler，不发真实 permission request，不调用工具、不写文件。

ACP-08D 已在 `internal/acp` 中实现非执行 update emitter 骨架：`ACPUpdateEmitter` 可构造脱敏 `tool_call`、`tool_call_update` 和 `usage_update` notification，只输出 `toolCallId`、短 `title`、`kind`、`status`、`used`、`size` 和 `_meta.alaric.local` 安全边界。该骨架不从真实事件流消费 tool result，不输出 raw input、raw output、tool content、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

ACP-08E 已在 `internal/acp` 中实现非执行 audit sink 骨架：`ACPAuditSink` 可构造脱敏 `ACPAuditSummary`，只记录 method、session id、adapter run id、tool kind、decision、stop reason、plan/tool/usage update 计数、total count 和错误分类；prompt response、pending update 和 update emitter `_meta.alaric.local` 均声明 audit summary skeleton 与 no audit input 存储边界。该骨架不消费真实 prompt、message、event 或 tool output，不保存 raw input、raw output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

ACP-08F 已在 `internal/acp` 中实现非执行 local confirmation broker 骨架：`ACPConfirmationBroker` 可构造脱敏 confirmation decision，覆盖 ask/selected/cancelled 状态、本地 `permission.Engine` policy authoritative、external selected 仍需 local confirmation、client cancelled 映射 `StopReason=cancelled`、local deny 不可绕过，并联动 `ACPAuditSink` 生成安全 audit summary。该骨架不注册 `session/request_permission` wire method，不发真实 client permission request，不执行工具、不写文件、不保存 raw input、raw output、audit input、diff、文件内容、tool output、usage cost 或完整 stdout/stderr。

ACP-08G 已在 `internal/acp` 中扩展非执行 update emitter 骨架：`ACPUpdateEmitter` 可构造脱敏 `session_info_update` 和 tool result summary update。`session_info_update` 只输出脱敏 `title` 和 RFC3339 `updatedAt`；tool result summary 继续使用 `tool_call_update` 的 `toolCallId`、短 `title`、`kind`、`status`，并只在 `_meta.alaric.local` 输出 `safeSummary` 和 `summaryItemCount`。该骨架不消费真实 harness tool result，不输出 tool `content`、raw input、raw output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

ACP-08H 已在 `internal/acp` 中实现非执行 request permission lifecycle 骨架：`ACPPermissionRequestLifecycle` 只在 active prompt run 内登记本地 pending request，并记录 `requestId`、`sessionId`、`adapterRunId`、`toolCallId`、`toolKind`、`status`、`optionId`、`optionCount` 和布尔边界；selected/cancelled outcome 只更新本地状态，`session/cancel` 与 prompt finish 会取消未决 request。该骨架不注册 inbound `session/request_permission` handler，不发送真实 client permission request，`ClientPermissionRequestSent=false`，不保存 request payload、option name、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

ACP-08I 已在 `internal/acp` 中实现非执行 runner preflight gate 骨架：`ACPRunnerPreflightGate` 可生成 readiness report、blocked reasons 和 event mapping 清单。当前 readiness 固定为 `blocked`，ACP-15 后 gate 计数为 `RequiredGateCount=27`、`PassedGateCount=23`、`BlockedGateCount=4`，阻断原因为 prompt runner activation 未启用、prompt runner activation implementation entry blocked、真实 model runner 执行未启用和真实 tool runner 执行未启用；agent message、diff/terminal content mapping、cancel lifecycle、runner connector、client permission wire、execution handoff dry-run、model runner contract fixture、tool runner contract fixture、runner event stream fixture、stop reason mapping fixture、final response envelope fixture、runner execution dry-run coordinator、prompt runner activation gate、prompt runner activation audit trail、prompt runner activation kill-switch binding、prompt runner activation readiness matrix、prompt runner activation dry-run unlock policy 和 prompt runner activation implementation entry 均已转为非执行 skeleton / fixture ready 或显式 fail-closed 门禁。该骨架只输出安全摘要和 `_meta.alaric.local` preflight 标志，不调用模型、不执行工具、不发真实 permission request、不消费真实事件流、不消费真实 runner completion、不消费真实 runner result、不激活真实 prompt runner、不传递控制权、不写外部审计、不写配置、不保存 runner input、event mapping content、permission wire payload、execution handoff payload、execution budget、model runner request/response/event payload、tool runner request/response/event payload、runner event payload、stop reason payload、final response payload、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、prompt runner activation implementation entry payload、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr，并保持 `StoresRunnerExecutionPayload=false`、`StoresPromptRunnerActivationPayload=false`、`StoresPromptRunnerActivationAuditPayload=false`、`StoresPromptRunnerActivationKillSwitchBindingPayload=false`、`StoresPromptRunnerActivationReadinessMatrixPayload=false`、`StoresPromptRunnerActivationDryRunUnlockPolicyPayload=false` 和 `StoresPromptRunnerActivationImplementationEntryPayload=false`。

ACP-08J 已在 `internal/acp` 中实现非执行 agent message stream redaction 骨架：`ACPAgentMessageRedactor` 可生成 redacted `agent_message_chunk` notification，但 `content.text` 只输出 chunk 摘要和 input rune count，不透传完整模型正文。`_meta.alaric.local` 暴露 `agentMessageStreamMode=non_executing_agent_message_redaction`、`AgentMessageContentBlocked=true`、`AgentMessageForbiddenContentGate=true`、`EmitsAgentMessageContent=false` 和 `StoresAgentMessageContent=false`；该骨架不调用模型、不执行工具、不写仓库文件、不保存 message body、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。

ACP-08K 已在 `internal/acp` 中实现非执行 diff / terminal content mapping 骨架：`ACPContentMappingGate` 可生成 diff / terminal safe summary、line/rune count、blocked reasons 和 content gate readiness，`NewToolContentMappingNotification` 可构造不含 `PlanUpdate.Content` 的 `tool_call_update` notification，并在 `_meta.alaric.local` 暴露 `contentMappingMode=non_executing_content_mapping_gate`、`content_mapping_summary_skeleton`、`DiffTerminalMappingReady=true`、`DiffContentBlocked=true`、`TerminalContentBlocked=true`、`EmitsDiffContent=false`、`EmitsTerminalContent=false`、`StoresDiffContent=false`、`StoresFileContent=false` 和 `StoresStdoutStderr=false`；该骨架不输出或保存完整 diff、文件内容、terminal 内容、stdout/stderr、raw input、raw output 或 tool output。

ACP-08L 已在 `internal/acp` 中实现非执行 cancel lifecycle bridge 骨架：`ACPCancelLifecycleBridge` / `ACPCancelLifecycleReport` 可生成 active run cancellation 状态、pending update flush readiness、pending permission request count、cancelled stopReason bridge 和 safe summary。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `cancelLifecycleMode=non_executing_cancel_lifecycle_bridge`、`CancelLifecycleReady=true`、`CancelRequestRecorded`、`ActiveRunCancellationRecorded`、`PendingUpdateFlushReady=true`、`CancelledStopReasonBridge=true`、`CancelPendingPermissionRequests=true`、`InvokesAbortEndpoint=false`、`SendsProcessSignal=false`、`ExecutesRunCancellation=false` 和 `StoresCancelRequestPayload=false`；该骨架不调用 `/api/abort`、不发送进程 signal、不执行真实 run cancellation、不保存 cancel payload 或 raw output。

ACP-08M 已在 `internal/acp` 中实现非执行 model/tool runner connector preflight 骨架：`ACPRunnerConnectorPreflight` / `ACPRunnerConnectorReport` 可生成 `dry_run_ready`、model/tool connector skeleton、runner input boundary、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `runnerConnectorMode=non_executing_runner_connector_preflight`、`RunnerConnectorReady=true`、`ModelRunnerConnectorSkeleton=true`、`ToolRunnerConnectorSkeleton=true`、`RunnerInputBoundaryReady=true`、`ModelRunnerDryRunReady=true`、`ToolRunnerDryRunReady=true`、`CallsModelRunner=false`、`CallsToolRunner=false`、`StoresModelInput=false` 和 `StoresToolInput=false`；该骨架不连接真实模型、不调用 tool runner、不保存 runner/model/tool input。

ACP-08N 已在 `internal/acp` 中实现非执行 client permission request/response wire skeleton：`ACPPermissionWireBridge` / `ACPPermissionWireReport` 可生成 `skeleton_ready`、request recorded、response mapped、selected/cancelled outcome mapping、option id boundary、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `permissionWireMode=non_executing_client_permission_wire`、`ClientPermissionWireReady=true`、`ClientPermissionRequestWireSkeleton=true`、`ClientPermissionResponseWireSkeleton=true`、`PermissionWireSelectedOutcomeMapped=true`、`PermissionWireCancelledOutcomeMapped=true`、`PermissionWireOptionIDBoundaryReady=true`、`PermissionWireDispatchesClientRequest=false`、`PermissionWireWaitsForClientResponse=false`、`ClientPermissionResponseReceived=false`、`StoresPermissionWirePayload=false` 和 `StoresPermissionWireResponse=false`；该骨架只做本地 request id / option id / selected-cancelled 映射，不发送真实 client permission request、不等待真实 client response、不保存 wire payload 或 response。

ACP-08O 已在 `internal/acp` 中实现非执行 model/tool execution handoff dry-run skeleton：`ACPExecutionHandoffDryRun` / `ACPExecutionHandoffReport` 可生成 `dry_run_ready`、runner handoff plan readiness、model/tool execution handoff readiness、execution budget/cancel/permission boundary readiness、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `executionHandoffMode=non_executing_execution_handoff_dry_run`、`ExecutionHandoffReady=true`、`ExecutionHandoffDryRunSkeleton=true`、`RunnerHandoffPlanReady=true`、`ModelExecutionHandoffReady=true`、`ToolExecutionHandoffReady=true`、`ExecutionBudgetBoundaryReady=true`、`ExecutionCancelBoundaryReady=true`、`ExecutionPermissionBoundaryReady=true`、`StartsModelRunner=false`、`StartsToolRunner=false`、`ModelExecutionStartEnabled=false`、`ToolExecutionStartEnabled=false`、`StoresExecutionHandoffPayload=false` 和 `StoresExecutionBudget=false`；该骨架只做真实执行入口前的 dry-run handoff plan，不启动 model runner、不启动 tool runner、不调用模型、不执行工具、不保存 handoff payload 或 budget。

ACP-08P 已在 `internal/acp` 中实现非执行 model runner contract fixture skeleton：`ACPModelRunnerContractFixture` / `ACPModelRunnerContractReport` 可生成 `fixture_ready`、model runner 输入/输出 contract readiness、事件映射、预算/取消边界、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `modelRunnerContractMode=non_executing_model_runner_contract_fixture`、`ModelRunnerContractReady=true`、`ModelRunnerContractFixtureSkeleton=true`、`ModelRunnerInputContractReady=true`、`ModelRunnerOutputContractReady=true`、`ModelRunnerEventMappingReady=true`、`ModelRunnerBudgetBoundaryReady=true`、`ModelRunnerCancelBoundaryReady=true`、`ModelRunnerContractInvokesModel=false`、`EmitsModelOutputContent=false`、`StoresModelRunnerRequest=false`、`StoresModelRunnerResponse=false` 和 `StoresModelRunnerEventPayload=false`；该骨架只做真实 model runner 调用前的 contract fixture，不调用模型、不输出模型正文、不保存 model runner request/response/event payload。

ACP-08Q 已在 `internal/acp` 中实现非执行 tool runner contract fixture skeleton：`ACPToolRunnerContractFixture` / `ACPToolRunnerContractReport` 可生成 `fixture_ready`、tool runner 输入/输出 contract readiness、事件映射、权限/取消边界、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `toolRunnerContractMode=non_executing_tool_runner_contract_fixture`、`ToolRunnerContractReady=true`、`ToolRunnerContractFixtureSkeleton=true`、`ToolRunnerInputContractReady=true`、`ToolRunnerOutputContractReady=true`、`ToolRunnerEventMappingReady=true`、`ToolRunnerPermissionBoundaryReady=true`、`ToolRunnerCancelBoundaryReady=true`、`ToolRunnerContractInvokesTool=false`、`EmitsToolOutputContent=false`、`StoresToolRunnerRequest=false`、`StoresToolRunnerResponse=false` 和 `StoresToolRunnerEventPayload=false`；该骨架只做真实 tool runner 调用前的 contract fixture，不执行工具、不输出工具正文、不保存 tool runner request/response/event payload。

ACP-08R 已在 `internal/acp` 中实现非执行 runner event stream fixture skeleton：`ACPRunnerEventStreamFixture` / `ACPRunnerEventStreamFixtureReport` 可生成 `fixture_ready`、事件顺序边界、取消边界、model/tool/update 映射 readiness、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `runnerEventStreamMode=non_executing_runner_event_stream_fixture`、`RunnerEventStreamReady=true`、`RunnerEventStreamFixtureSkeleton=true`、`RunnerEventSequenceBoundaryReady=true`、`RunnerEventCancelBoundaryReady=true`、`RunnerEventModelMappingReady=true`、`RunnerEventToolMappingReady=true`、`RunnerEventUpdateMappingReady=true`、`RunnerEventStreamConsumesEvents=false`、`EmitsRunnerEventContent=false` 和 `StoresRunnerEventPayload=false`；该骨架只做真实 runner event stream 接入前的 contract fixture，不消费真实事件流、不输出事件正文、不保存 runner event payload。

ACP-08S 已在 `internal/acp` 中实现非执行 stop reason mapping fixture skeleton：`ACPStopReasonMappingFixture` / `ACPStopReasonMappingFixtureReport` 可生成 `fixture_ready`、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `stopReasonMappingMode=non_executing_stop_reason_mapping_fixture`、`StopReasonMappingReady=true`、`StopReasonMappingFixtureSkeleton=true`、`StopReasonEndTurnReady=true`、`StopReasonRefusalReady=true`、`StopReasonCancelledReady=true`、`StopReasonMaxTokensReady=true`、`StopReasonMaxTurnRequestsReady=true`、`StopReasonErrorMappingReady=true`、`StopReasonMappingConsumesRunnerCompletion=false`、`StopReasonMappingEndsPromptTurn=false`、`EmitsStopReasonContent=false` 和 `StoresStopReasonPayload=false`；该骨架只做真实 final stop reason 接入前的 contract fixture，不消费真实 runner completion、不结束真实 prompt turn、不输出 stop reason 正文、不保存 stop reason payload。

ACP-08T 已在 `internal/acp` 中实现非执行 final response envelope fixture skeleton：`ACPFinalResponseEnvelopeFixture` / `ACPFinalResponseEnvelopeFixtureReport` 可生成 `fixture_ready`、pending response flush、stopReason、安全 `_meta` envelope、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `finalResponseEnvelopeMode=non_executing_final_response_envelope_fixture`、`FinalResponseEnvelopeReady=true`、`FinalResponseEnvelopeFixtureSkeleton=true`、`FinalResponsePendingFlushReady=true`、`FinalResponseStopReasonReady=true`、`FinalResponseMetaEnvelopeReady=true`、`FinalResponseUpdateFlushReady=true`、`FinalResponseCancelMappingReady=true`、`FinalResponseEnvelopeConsumesRunnerResult=false`、`FinalResponseEnvelopeCompletesPrompt=false`、`EmitsFinalResponseContent=false` 和 `StoresFinalResponsePayload=false`；该骨架只做真实 prompt final response 接入前的 contract fixture，不消费真实 runner result、不完成真实 prompt turn、不输出 final response 正文、不保存 final response payload。

ACP-08U 已在 `internal/acp` 中实现非执行 runner execution dry-run coordinator skeleton：`ACPRunnerExecutionDryRunCoordinator` / `ACPRunnerExecutionDryRunReport` 可生成 `dry_run_ready`、connector / handoff / event stream / stopReason / final response readiness、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `runnerExecutionDryRunMode=non_executing_runner_execution_dry_run_coordinator`、`RunnerExecutionDryRunReady=true`、`RunnerExecutionDryRunCoordinatorSkeleton=true`、`RunnerExecutionConnectorReady=true`、`RunnerExecutionHandoffReady=true`、`RunnerExecutionEventStreamReady=true`、`RunnerExecutionStopReasonReady=true`、`RunnerExecutionFinalResponseReady=true`、`RunnerExecutionDryRunCallsRunner=false`、`RunnerExecutionDryRunConsumesEvents=false`、`RunnerExecutionDryRunCompletesPrompt=false`、`EmitsRunnerExecutionContent=false` 和 `StoresRunnerExecutionPayload=false`；该骨架只做真实 prompt runner activation gate 前的 coordinator dry-run，不调用 runner、不消费事件、不完成 prompt turn、不保存 runner execution payload。

ACP-08V 已在 `internal/acp` 中实现非执行 prompt runner activation gate skeleton：`ACPPromptRunnerActivationGate` / `ACPPromptRunnerActivationReport` 可生成 `activation_blocked`、前置 dry-run readiness、activation switch 状态、blocked reasons 和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `promptRunnerActivationMode=non_executing_prompt_runner_activation_gate`、`PromptRunnerActivationGateReady=true`、`PromptRunnerActivationGateSkeleton=true`、`PromptRunnerActivationDryRunReady=true`、`PromptRunnerActivationSwitchEnabled=false`、`PromptRunnerActivationModelRunnerEnabled=false`、`PromptRunnerActivationToolRunnerEnabled=false`、`PromptRunnerActivationAllowed=false`、`PromptRunnerActivationStartsRunner=false`、`PromptRunnerActivationPassesControlToRunner=false`、`EmitsPromptRunnerActivationContent=false` 和 `StoresPromptRunnerActivationPayload=false`；该骨架只做真实 runner 激活前的显式门禁，不激活 runner、不传递控制权、不调用模型、不执行工具、不保存 activation payload。

ACP-08W 已在 `internal/acp` 中实现非执行 prompt runner activation audit trail skeleton：`ACPPromptRunnerActivationAuditTrail` / `ACPPromptRunnerActivationAuditReport` 可生成 `audit_trail_ready`、`activationDecision=activation_blocked`、`killSwitchState=engaged`、阻断摘要和 no-store/no-execute metadata。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `promptRunnerActivationAuditMode=non_executing_prompt_runner_activation_audit_trail`、`PromptRunnerActivationAuditTrailReady=true`、`PromptRunnerActivationAuditTrailSkeleton=true`、`PromptRunnerActivationDecisionRecorded=true`、`PromptRunnerActivationKillSwitchRecorded=true`、`PromptRunnerActivationBlockedSummaryRecorded=true`、`PromptRunnerActivationAuditWritesExternal=false`、`PromptRunnerActivationAuditStartsRunner=false`、`EmitsPromptRunnerActivationAuditContent=false` 和 `StoresPromptRunnerActivationAuditPayload=false`；该骨架只记录真实 runner 激活前的显式阻断判定，不写外部审计、不启动 runner、不输出 audit 正文、不保存 audit payload。

ACP-08X 已在 `internal/acp` 中实现非执行 prompt runner activation kill-switch binding fixture：`ACPPromptRunnerActivationKillSwitchBinding` / `ACPPromptRunnerActivationKillSwitchBindingReport` 可只读探测显式本地配置态和环境变量 `ALARIC_ACP_PROMPT_RUNNER_KILL_SWITCH`，并把状态绑定回 activation audit trail。prompt response、pending plan update、update emitter metadata 和 runner preflight 均暴露 `promptRunnerActivationKillSwitchBindingMode=non_executing_prompt_runner_activation_kill_switch_binding`、`PromptRunnerActivationKillSwitchBindingReady=true`、`PromptRunnerActivationKillSwitchBindingSkeleton=true`、`PromptRunnerActivationKillSwitchStateBound=true`、`PromptRunnerActivationKillSwitchConfigProbeReady=true`、`PromptRunnerActivationKillSwitchEnvProbeReady=true`、`PromptRunnerActivationKillSwitchDefaultEngaged=true`、`PromptRunnerActivationKillSwitchBindingWritesConfig=false`、`PromptRunnerActivationKillSwitchBindingStartsRunner=false`、`EmitsPromptRunnerActivationKillSwitchBindingContent=false` 和 `StoresPromptRunnerActivationKillSwitchBindingPayload=false`；该 fixture 默认 fail-closed，不记录环境变量原始值、不写配置、不启动 runner、不保存 binding payload。

ACP-08Y 已在 `internal/acp` 中实现非执行 prompt runner activation readiness matrix fixture：`ACPPromptRunnerActivationReadinessMatrix` / `ACPPromptRunnerActivationReadinessMatrixReport` 可在 kill-switch binding、activation gate、model runner 开关和 tool runner 开关之间输出显式 readiness rows。prompt response、pending plan update、update emitter metadata、activation audit trail 和 runner preflight 均暴露 `promptRunnerActivationReadinessMatrixMode=non_executing_prompt_runner_activation_readiness_matrix`、`PromptRunnerActivationReadinessMatrixReady=true`、`PromptRunnerActivationReadinessMatrixSkeleton=true`、`PromptRunnerActivationReadinessMatrixEvaluatesKillSwitch=true`、`PromptRunnerActivationReadinessMatrixEvaluatesActivation=true`、`PromptRunnerActivationReadinessMatrixEvaluatesModelRunner=true`、`PromptRunnerActivationReadinessMatrixEvaluatesToolRunner=true`、`PromptRunnerActivationReadinessMatrixStartsRunner=false`、`PromptRunnerActivationReadinessMatrixPassesControl=false`、`EmitsPromptRunnerActivationReadinessMatrixContent=false` 和 `StoresPromptRunnerActivationReadinessMatrixPayload=false`；该 fixture 默认 blocked，不启动 runner、不传递控制权、不保存 matrix payload。

ACP-08Z 已在 `internal/acp` 中实现非执行 prompt runner activation dry-run unlock policy fixture：`ACPPromptRunnerActivationDryRunUnlockPolicy` / `ACPPromptRunnerActivationDryRunUnlockPolicyReport` 可在 readiness matrix 之后、真实 runner 激活之前输出显式解锁策略。prompt response、pending plan update、update emitter metadata、activation audit trail 和 runner preflight 均暴露 `promptRunnerActivationDryRunUnlockPolicyMode=non_executing_prompt_runner_activation_dry_run_unlock_policy`、`PromptRunnerActivationDryRunUnlockPolicyReady=true`、`PromptRunnerActivationDryRunUnlockPolicySkeleton=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesReadinessMatrix=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesUnlockSwitch=true`、`PromptRunnerActivationDryRunUnlockPolicyEvaluatesRollbackSwitch=true`、`PromptRunnerActivationDryRunUnlockPolicyStartsRunner=false`、`PromptRunnerActivationDryRunUnlockPolicyPassesControl=false`、`EmitsPromptRunnerActivationDryRunUnlockPolicyContent=false` 和 `StoresPromptRunnerActivationDryRunUnlockPolicyPayload=false`；该 fixture 默认 `unlock_blocked`，ready-case 为 `unlock_policy_ready`，不启动 runner、不传递控制权、不保存 policy payload。

ACP-09 已在 `internal/acp` 中实现非执行 session load/resume readiness fixture：`ACPSessionLoadResumeReadiness` / `ACPSessionLoadResumeReadinessReport` / `ACPSessionLoadResumeReadinessCheck` 可在声明 `session/load` 或 `session/resume` 前输出显式只读门禁。默认 `readiness=load_resume_blocked`，ready-case 为 `load_resume_ready`；checks 覆盖 load/resume capability 声明、revert plan、replay conversation update、session metadata restore、message body 泄露检查、resume 状态机、remote restore、MCP reconnect 和 additional directories 开关。`session/load` 与 `session/resume` method 仍不注册，request 继续返回 `Method not found`，notification 不响应；该 fixture 不读取数据库、不 replay conversation、不恢复远端状态、不连接 MCP server、不输出 load/resume 正文、不保存 payload、不调用模型、不执行工具、不写仓库文件。

ACP-10 已在 `internal/acp` 中实现非执行 remote transport readiness fixture：`ACPRemoteTransportReadiness` / `ACPRemoteTransportReadinessReport` / `ACPRemoteTransportReadinessCheck` 可在发布 Streamable HTTP/WebSocket endpoint 前评估 RFD 稳定性、HTTP/WebSocket 开关、remote auth、no-upload policy、method allowlist、`_meta` 自定义能力、connection/session header、cookie affinity、外部账号、remote write 和 payload storage 边界。默认 `readiness=remote_transport_blocked`，ready-case 为 `remote_transport_ready`；即使 ready-case 也保持 `RemoteTransportMethodCallable=false`、`OpensNetworkListener=false`、`StartsHTTPServer=false`、`StartsWebSocketServer=false`、`AcceptsRemoteClient=false`、`StoresRemoteTransportPayload=false` 和 `StoresConnectionToken=false`，不发布远程 ACP endpoint。

ACP-11 已在 `internal/acp` 中实现非执行 remote auth / method allowlist policy fixture：`ACPRemoteAuthPolicy` / `ACPRemoteAuthPolicyReport` / `ACPRemoteAuthPolicyCheck` 可在声明真实 remote auth method 或开放远程 transport 前评估 auth method 声明、auth 配置、initialize auth boundary、connection token boundary、session header boundary、cookie persistence policy、外部账号、no-upload policy、method allowlist 和 write method blocklist。默认 `readiness=remote_auth_policy_blocked`，ready-case 为 `remote_auth_policy_ready`；即使 ready-case 也保持 `RemoteAuthPolicyMethodCallable=false`、`AcceptsRemoteClient=false`、`AcceptsUnauthenticatedRemoteClient=false`、`AcceptsRemoteInitializeBeforeAuth=false`、`StoresRemoteAuthPayload=false`、`StoresConnectionToken=false` 和 `StoresAuthenticationSecret=false`，不声明真实认证方法、不保存 token/cookie/header。

ACP-12 已在 `internal/acp` 中实现非执行 remote auth challenge/response wire fixture：`ACPRemoteAuthWire` / `ACPRemoteAuthWireReport` / `ACPRemoteAuthWireCheck` 可在真实发送 auth challenge 或接收 auth response 前评估 remote auth policy、initialize `authMethods`、method id、challenge id、response id、connection/session scope、错误分类、脱敏、no-store policy、method allowlist 和外部账号边界。默认 `readiness=remote_auth_wire_blocked`，ready-case 为 `remote_auth_wire_ready`；即使 ready-case 也保持 `RemoteAuthWireMethodCallable=false`、`DispatchesRemoteAuthChallenge=false`、`WaitsForRemoteAuthResponse=false`、`AcceptsRemoteAuthResponse=false`、`StoresRemoteAuthChallenge=false`、`StoresRemoteAuthResponse=false`、`StoresConnectionToken=false` 和 `StoresAuthenticationSecret=false`，不发送 challenge、不等待 response、不保存 payload。

ACP-13 已在 `internal/acp` 中实现非执行 remote transport stream routing fixture：`ACPRemoteTransportStreamRouting` / `ACPRemoteTransportStreamRoutingReport` / `ACPRemoteTransportStreamRoutingCheck` 可在真实发布 endpoint 或打开 stream 前评估 connection stream、session stream、`Acp-Connection-Id`、`Acp-Session-Id`、POST accepted routing、initialize response routing、SSE accept、HTTP/2 multiplex、cookie affinity、reconnect、no replay policy、stream close、method allowlist 和外部账号边界。默认 `readiness=remote_transport_stream_routing_blocked`，ready-case 为 `remote_transport_stream_routing_ready`；即使 ready-case 也保持 `RemoteTransportStreamRoutingMethodCallable=false`、`OpensConnectionStream=false`、`OpensSessionStream=false`、`ReplaysStreamMessages=false`、`StoresRemoteStreamPayload=false`、`StoresConnectionToken=false` 和 `StoresCookie=false`，不打开 stream、不 replay message、不保存 payload。

ACP-14 已在 `internal/acp` 中实现非执行 remote transport endpoint publication gate fixture：`ACPRemoteTransportEndpointPublicationGate` / `ACPRemoteTransportEndpointPublicationReport` / `ACPRemoteTransportEndpointPublicationCheck` 可在真实发布 `/acp` endpoint 前评估 remote transport readiness、remote auth policy、remote auth wire、stream routing、publication switch、endpoint identity、loopback、TLS、listen address、auth、method allowlist、no-upload、audit summary 和外部账号边界。默认 `readiness=remote_transport_endpoint_publication_blocked`，ready-case 为 `remote_transport_endpoint_publication_ready`；即使 ready-case 也保持 `RemoteTransportEndpointPublicationMethodCallable=false`、`RemoteEndpointPublished=false`、`PublishesRemoteEndpoint=false`、`OpensNetworkListener=false`、`BindsNetworkAddress=false`、`StartsHTTPServer=false`、`StartsWebSocketServer=false`、`AcceptsRemoteClient=false` 和 `StoresConnectionToken=false`，不发布 endpoint、不监听、不保存 payload。

ACP-15 已在 `internal/acp` 中实现非执行 prompt runner activation implementation entry fixture：`ACPPromptRunnerActivationImplementationEntry` / `ACPPromptRunnerActivationImplementationEntryReport` / `ACPPromptRunnerActivationImplementationEntryCheck` 可在真实 `session/prompt` runner 激活实现前评估 runner execution dry-run、activation gate fail-closed、activation audit、kill-switch binding、readiness matrix、dry-run unlock policy fail-closed、remote endpoint closed、implementation switch、rollback switch、rollback plan、local-only boundary、operator confirmation、no-store policy、test gate 以及真实 runner/start/handoff/event/dispatch/publication/storage 禁用边界。默认 `readiness=activation_implementation_entry_blocked`，ready-case 为 `activation_implementation_entry_ready`；即使 ready-case 也保持 `PromptRunnerActivationImplementationEntryMethodCallable=false`、`PromptRunnerActivationImplementationEntryStartsRunner=false`、`PromptRunnerActivationImplementationEntryPassesControl=false`、`CallsModelRunner=false`、`CallsToolRunner=false`、`StartsModelRunner=false`、`StartsToolRunner=false`、`EmitsPromptRunnerActivationImplementationEntryContent=false` 和 `StoresPromptRunnerActivationImplementationEntryPayload=false`，不启动 runner、不传递控制权、不调用模型或工具、不保存 implementation entry payload。

HTTP 或 WebSocket transport 仍不实现。等 stdio skeleton、baseline method 语义、权限引擎接入、审计、runner 激活入口和 no-op activation harness 都稳定后，再重新评估是否发布远程 transport。

## 官方依据

- [ACP Introduction](https://agentclientprotocol.com/get-started/introduction)：本地 agent 以 subprocess 方式通过 JSON-RPC over stdio 通信；远程 HTTP/WebSocket 适合 remote scenario，但 full support 仍在推进中。
- [ACP v1 Overview](https://agentclientprotocol.com/protocol/v1/overview)：ACP 使用 JSON-RPC 2.0，典型流程是 `initialize`、`session/new` 或 `session/load`、`session/prompt`、`session/update`、`session/cancel`。
- [ACP v1 Initialization](https://agentclientprotocol.com/protocol/v1/initialization)：Client 必须先调用 `initialize`，Agent 必须响应选定的 `protocolVersion` 和自身 capabilities；省略的 capabilities 视为 unsupported。
- [ACP v1 Session Setup](https://agentclientprotocol.com/protocol/v1/session-setup)：`session/new` 需要 working directory 和 MCP server 列表；`session/load`、`session/resume`、`session/close` 只有在 capability 中声明后才允许调用。
- [ACP v1 Prompt Turn](https://agentclientprotocol.com/protocol/v1/prompt-turn)：`session/prompt` 是完整 turn 生命周期，期间会产生 `session/update`、tool call、permission request、cancel 和最终 stop reason。
- [ACP v1 Schema](https://agentclientprotocol.com/protocol/v1/schema)：`session/cancel` 是 notification；`session/delete`、`session/load`、`session/resume`、`session/close` 等 optional method 只在对应 capability 声明后可用。
- [ACP v1 Extensibility](https://agentclientprotocol.com/protocol/v1/extensibility)：自定义字段放入 `_meta`，自定义 method 必须以下划线开头。
- [ACP Streamable HTTP & WebSocket RFD](https://agentclientprotocol.com/rfds/streamable-http-websocket-transport)：该 RFD 明确现状是 ACP only has stdio，远程 transport 尚在提案阶段。

## Transport 取舍

### 选择：stdio-first

优点：

- 对齐 ACP 当前稳定本地模型：client 启动 agent subprocess，双方通过 JSON-RPC 交换消息。
- 不开放网络监听端口，最小化 remote write、认证和 CSRF 风险。
- 可在单元测试中用 stdin/stdout fixture 验证 initialize、错误响应和 process lifecycle。
- 不复用 Web API 的 Bearer/query auth，也不会误把内部 UI API 当成 ACP wire protocol。

代价：

- 外部 remote client 暂时不能直接连接 Alaric。
- 需要新增独立协议层，不能只靠已有 Web handler。
- 将来要支持 HTTP/WebSocket 时，需要 transport abstraction。

### 拒绝：直接把现有 Web API 当 ACP HTTP endpoint

拒绝原因：

- ACP 是 JSON-RPC method/notification，不是 REST API。
- `/api/status` 和 snapshot/revert endpoint 是 Alaric 自用只读摘要，不包含 ACP session lifecycle、prompt turn、cancel 和 update 语义。
- 直接开放网络入口会扩大认证、权限和数据泄露面。

### 延后：WebSocket remote adapter

延后原因：

- 远程 ACP transport 尚未成为稳定 v1 主路径。
- WebSocket 会引入长期连接、session affinity、断线恢复、网络认证和跨设备权限确认问题。
- 在 baseline method 和 permission audit 未稳定前，remote transport 会放大风险。

### 延后：Streamable HTTP remote adapter

延后原因：

- RFD 仍在定义连接级 stream、session stream、POST/GET/DELETE 行为和 HTTP/2 要求。
- Alaric 当前没有远程多租户、connection id、session stream 路由和 remote auth 边界。

## Initialize 语义

第一版 skeleton 只实现 `initialize` 和标准 JSON-RPC error。

建议响应：

- `protocolVersion`: `1`
- `agentInfo.name`: `alaric`
- `agentInfo.title`: `Alaric Local Assistant`
- `agentInfo.version`: 本地版本或 `local`
- `authMethods`: `[]`
- `agentCapabilities.loadSession`: `false`
- `agentCapabilities.promptCapabilities.image`: `false`
- `agentCapabilities.promptCapabilities.audio`: `false`
- `agentCapabilities.promptCapabilities.embeddedContext`: `false`
- `agentCapabilities.mcpCapabilities.http`: `false`
- `agentCapabilities.mcpCapabilities.sse`: `false`
- `agentCapabilities.sessionCapabilities.list`: `{}`
- `_meta.alaric.local.mode`: `skeleton`
- `_meta.alaric.local.compliantAgent`: `false`
- `_meta.alaric.local.remoteWrite`: `false`
- `_meta.alaric.local.destructiveRestore`: `false`
- `_meta.alaric.local.sessionLoadResumeReadinessMode`: `non_executing_session_load_resume_readiness`
- `_meta.alaric.local.remoteTransportReadinessMode`: `non_executing_remote_transport_readiness`
- `_meta.alaric.local.loadSessionCapabilityReady`: `false`
- `_meta.alaric.local.resumeSessionCapabilityReady`: `false`
- `_meta.alaric.local.sessionLoadMethodCallable`: `false`
- `_meta.alaric.local.sessionResumeMethodCallable`: `false`
- `_meta.alaric.local.remoteTransportEnabled`: `false`
- `_meta.alaric.local.httpTransportEnabled`: `false`
- `_meta.alaric.local.webSocketTransportEnabled`: `false`
- `_meta.alaric.local.remoteAuthConfigured`: `false`
- `_meta.alaric.local.remoteNoUploadPolicyReady`: `false`
- `_meta.alaric.local.remoteMethodAllowlistReady`: `false`
- `_meta.alaric.local.remoteEndpointPublished`: `false`
- `_meta.alaric.local.opensNetworkListener`: `false`
- `_meta.alaric.local.storesRemoteTransportPayload`: `false`
- `_meta.alaric.local.storesConnectionToken`: `false`

规则：

- 未实现 capability 必须省略或明确为 false，不能 optimistic advertise。
- 任何 unknown standard method 返回 JSON-RPC `-32601 Method not found`。
- 任何自定义 Alaric method 必须以 `_alaric/` 或 `_alaric.` 命名，并先在 `_meta.alaric.local` 中声明；第一版 skeleton 不提供自定义 method。

## Method 映射计划

| ACP method | Alaric 目标映射 | 第一版状态 | 放开条件 |
| --- | --- | --- | --- |
| `initialize` | `internal/acp` 固定 capability builder，可复用只读 capability draft 常量 | skeleton 实现 | 单元测试覆盖版本协商、capability false、unknown method |
| `authenticate` | 暂不需要；本地 subprocess 默认不做远程 auth | 不声明、不实现 | 未来 remote transport 才重新设计 |
| `logout` | 暂无本地语义 | 不声明、不实现 | auth 设计存在后再评估 |
| `session/new` | 登记 adapter-local session，绑定单一 `cwd` | ACP-06A 已实现非执行版本 | 只创建 session，不执行 prompt；`cwd` 必须是已存在绝对目录；拒绝外部 MCP 注入和额外目录 |
| `session/prompt` | 对齐 `/api/start`、stream/event、permission engine 和 cancel | ACP-06D 第一阶段已实现非执行 `refusal` / `cancelled`；ACP-08 第一阶段已完成 `ACP_PROMPT_EXECUTION_DESIGN`；ACP-08B 已实现非执行 run registry / pending response 骨架；ACP-08C 已实现非执行 permission bridge / tool boundary probe；ACP-08D 已实现非执行 update emitter skeleton；ACP-08E 已实现非执行 audit sink summary skeleton；ACP-08F 已实现非执行 local confirmation broker skeleton；ACP-08G 已实现非执行 session info / tool result summary update skeleton；ACP-08H 已实现非执行 request permission lifecycle skeleton；ACP-08I 已实现非执行 runner preflight gate；ACP-08J 已实现非执行 agent message stream redaction；ACP-08K 已实现非执行 diff / terminal content mapping skeleton；ACP-08L 已实现非执行 cancel lifecycle bridge；ACP-08M 已实现非执行 runner connector preflight；ACP-08N 已实现非执行 client permission wire skeleton；ACP-08O 已实现非执行 execution handoff dry-run skeleton；ACP-08P 已实现非执行 model runner contract fixture skeleton；ACP-08Q 已实现非执行 tool runner contract fixture skeleton；ACP-08R 已实现非执行 runner event stream fixture skeleton；ACP-08S 已实现非执行 stop reason mapping fixture skeleton；ACP-08T 已实现非执行 final response envelope fixture skeleton；ACP-08U 已实现非执行 runner execution dry-run coordinator skeleton；ACP-08V 已实现非执行 prompt runner activation gate skeleton；ACP-08W 已实现非执行 prompt runner activation audit trail skeleton；ACP-08X 已实现非执行 prompt runner activation kill-switch binding fixture；ACP-08Y 已实现非执行 prompt runner activation readiness matrix fixture；ACP-08Z 已实现非执行 prompt runner activation dry-run unlock policy fixture | 真正执行前必须接入真实 model/tool runner、真实 permission request dispatch / response wait 和完整事件映射 |
| `session/cancel` | 对齐 `/api/abort` 或 run cancellation registry | ACP-06C 已实现非执行状态标记；ACP-08B 可标记 active non-executing prompt run 并 flush pending response；ACP-08L 已实现非执行 cancel lifecycle bridge | 只接受 notification；现阶段不调用 `/api/abort`、不中断真实进程；真正中断 run 需先有真实 runner 与工具 cancellation |
| `session/update` | 从 Alaric event stream 转成 ACP notification | ACP-06B 已实现 plan update 脱敏构造器；ACP-08D 已实现非执行 tool status / aggregate usage 脱敏构造器；ACP-08G 已实现 session info / tool result summary；ACP-08J 已实现 redacted `agent_message_chunk`；ACP-08K 已实现 content mapping summary `tool_call_update` | 只允许 agent-to-client；client request 不注册 handler；所有扩展仍必须先过脱敏、audit 和权限边界 |
| `session/list` | 当前 stdio 进程内 adapter-local session metadata | ACP-07 已实现只读版本 | 只返回 session id、cwd、updatedAt、cancelled meta；不读取数据库、不返回消息正文、不提供 load/delete |
| `session/load` | session restore + snapshot replay | ACP-09 已实现非执行 readiness 评估；仍不声明，request 返回 `Method not found` | 能按 ACP 要求 replay conversation update，且不泄露 message body 前不开放 |
| `session/resume` | 恢复上下文但不 replay | ACP-09 已实现非执行 readiness 评估；仍不声明，request 返回 `Method not found` | 有明确本地 session resume 状态机后才开放 |
| `session/close` | cancel + release active adapter session resources | 暂不声明 | active session registry 可验证 |
| `session/delete` | 删除 session 历史 | 禁止声明 | 破坏性历史操作，私人本地也需单独确认策略 |
| `fs/read_text_file` | Client capability，不由 Alaric 对外声明 | 不调用 | 只有 client advertise 且本地权限允许时才可评估 |
| `fs/write_text_file` | Client capability，不由 Alaric 对外声明 | 禁止调用 | 未来也必须先过 permission.Engine 和 audit |
| `terminal/create` | Client capability，不由 Alaric 对外声明 | 禁止调用 | 未来也必须先过 permission.Engine、命令边界和 audit |
| `session/request_permission` | 可映射到 Alaric 权限请求 | ACP-08C 只实现非执行 bridge 和本地 deny 优先 probe；ACP-08F 已实现非执行 confirmation broker 状态摘要；ACP-08H 已实现本地 pending request registry、selected/cancelled 状态和 cancel flush；ACP-08N 已实现 request/response wire 的本地 skeleton；仍不注册 inbound wire method、不发真实 client request | 真正开放前必须把本地 lifecycle 接到真实 client request dispatch / response wait，并确保 client selected outcome 不能绕过本地 `permission.Engine` |

## 权限与审计边界

- ACP adapter 不拥有独立权限系统，所有执行型能力必须复用 Alaric `permission.Engine`。
- 外部 client approval 不能替代本地权限引擎；危险命令、文件写入、Git 写操作、MCP 外部访问仍以本地 policy 为准。
- Adapter audit 只记录 method、session id、adapter run id、tool kind、decision、stop reason、capability、状态、计数和脱敏错误分类。
- 不记录 prompt message body、event data、audit input、diff、文件内容、完整 stdout/stderr 或真实 secret value。
- Adapter 不读取 `.env`、`.z9.toml`、`.alaric.toml` 或 `.alaric/` 私有配置内容。

## Session cancel 边界

- `session/cancel` 是 Client 发给 Agent 的 notification；正常形式没有 JSON-RPC `id`，Agent 不返回 response。
- ACP-06C 只把已存在的 adapter-local session 标记为 `cancelled` 并记录 `cancelled_at`；重复取消保持幂等。
- 有 JSON-RPC `id` 的 `session/cancel` request 返回 `-32600 Invalid Request`，不改变 session 状态。
- 未知 session、缺失 `sessionId` 或 malformed params 的 notification 不响应、不创建 session、不写文件。
- 当前没有真实运行中的 prompt、模型请求或工具调用，所以不会调用 `/api/abort`、不会中断进程；后续对已取消 session 发送的非执行 `session/prompt` 会返回 `stopReason="cancelled"`，但这不是运行中 prompt 的异步进程中断。
- ACP-08L 的 `ACPCancelLifecycleBridge` 只记录 active run cancellation 状态、pending update flush readiness、cancelled stopReason bridge 和 no-store/no-execute metadata；真正把 cancel 连接到 prompt turn 前，还必须先有真实 runner、tool cancellation 和本地 permission audit。
- ACP-08M 的 `ACPRunnerConnectorPreflight` 只记录 connector dry-run readiness、model/tool connector skeleton、runner input boundary 和 no-store/no-execute metadata；真正调用 model/tool runner 前，还必须先有真实 event stream、cancellation 审计和 runner execution handoff。
- ACP-08N 的 `ACPPermissionWireBridge` 只记录 request/response wire skeleton readiness、request/response mapping、option id boundary 和 no-store/no-execute metadata；真正发 client permission request 前，还必须单独接入 dispatch、response wait、timeout/cancel 和 audit。
- ACP-08O 的 `ACPExecutionHandoffDryRun` 只记录 runner handoff plan readiness、model/tool execution handoff readiness、execution budget/cancel/permission boundary readiness 和 no-store/no-execute metadata；真正启动 model/tool runner 前，还必须先有 model runner contract fixture、真实 event stream 和 cancellation/audit 接入。
- ACP-08P 的 `ACPModelRunnerContractFixture` 只记录 model runner 输入/输出 contract readiness、事件映射、预算/取消边界和 no-store/no-execute metadata；真正调用 model runner 前，还必须先有真实模型事件流、输出 redaction 和 cancellation/audit 接入。
- ACP-08Q 的 `ACPToolRunnerContractFixture` 只记录 tool runner 输入/输出 contract readiness、事件映射、权限/取消边界和 no-store/no-execute metadata；真正调用 tool runner 前，还必须先有工具事件流、权限结果映射、输出 redaction 和 cancellation/audit 接入。
- ACP-08R 的 `ACPRunnerEventStreamFixture` 只记录 runner event stream readiness、事件顺序/取消边界、model/tool/update 映射 readiness 和 no-store/no-execute metadata；真正消费 runner event stream 前，还必须先有 final response envelope、输出 redaction 和 cancellation/audit 接入。
- ACP-08S 的 `ACPStopReasonMappingFixture` 只记录 stop reason mapping readiness、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness 和 no-store/no-execute metadata；真正结束 prompt turn 前，还必须先有 final response envelope、pending update flush、输出 redaction 和 cancellation/audit 接入。
- ACP-08T 的 `ACPFinalResponseEnvelopeFixture` 只记录 final response envelope readiness、pending response flush、stopReason、安全 `_meta` envelope 和 no-store/no-execute metadata；它不直接回复 prompt turn，runner execution dry-run coordination 已由 ACP-08U 承接，真正回复前还必须经过 prompt runner activation gate、输出 redaction 和 cancellation/audit 接入。
- ACP-08U 的 `ACPRunnerExecutionDryRunCoordinator` 只记录 runner execution dry-run coordinator readiness、connector / handoff / event stream / stopReason / final response readiness、blocked reasons 和 no-store/no-execute metadata；不会调用 runner、不会消费事件、不会完成 prompt turn、不会保存 runner execution payload。真正开放 prompt turn 前，还必须经过 prompt runner activation gate，并补齐 activation audit / kill switch 绑定、真实 model/tool runner、输出 redaction 和 cancellation/audit 接入。
- ACP-08V 的 `ACPPromptRunnerActivationGate` 只记录 prompt runner activation readiness、前置 dry-run readiness、activation switch 状态、blocked reasons 和 no-store/no-execute metadata；不会激活真实 runner、不会传递控制权、不会调用模型、不会执行工具、不会保存 prompt runner activation payload。真正开放 prompt turn 前，还必须先有 kill switch 绑定、真实 model/tool runner、输出 redaction 和 cancellation/audit 接入。
- ACP-08W 的 `ACPPromptRunnerActivationAuditTrail` 只记录 activation decision、kill-switch 状态、阻断摘要和 no-store/no-execute metadata；不会写外部审计、不会启动 runner、不会输出 audit 正文、不会保存 prompt runner activation audit payload。
- ACP-08X 的 `ACPPromptRunnerActivationKillSwitchBinding` 只读探测显式本地配置态和环境变量 `ALARIC_ACP_PROMPT_RUNNER_KILL_SWITCH`，默认 fail-closed，不记录环境变量原始值、不写配置、不启动 runner、不会保存 prompt runner activation kill-switch binding payload。ACP-08Y 的 `ACPPromptRunnerActivationReadinessMatrix` 只输出 kill-switch / activation gate / model runner / tool runner readiness rows，不启动 runner、不传递控制权、不保存 matrix payload。ACP-08Z 的 `ACPPromptRunnerActivationDryRunUnlockPolicy` 只输出 readiness matrix / dry-run unlock switch / rollback switch 三项检查，不启动 runner、不传递控制权、不保存 policy payload。真正开放 prompt turn 前，还必须接入真实 model/tool runner、输出 redaction 和 cancellation/audit。
- ACP-09 的 `ACPSessionLoadResumeReadiness` 只输出 session load/resume readiness checks、blocked reasons、safe summary 和 no-store/no-execute metadata；不会注册 `session/load` / `session/resume` method，不读取数据库、不 replay conversation、不恢复远端状态、不连接 MCP server、不保存 load/resume payload。

## Session prompt 边界

- ACP-06D 第一阶段只把 `session/prompt` 从 `Method not found` 收敛成标准 stopReason 响应，不代表完整 prompt turn。
- request 必须包含已存在的 adapter-local `sessionId` 和数组形式 `prompt`；缺失、未知 session 或非数组 `prompt` 返回 `-32602 Invalid params`。
- handler 只验证 envelope 和字段类型，不解析、不保存、不回显 prompt content；response 也不包含用户输入、message body、tool output、diff、文件内容或完整 stdout/stderr。
- active session 返回 `stopReason="refusal"`，表示当前 adapter 拒绝继续执行。
- 已被 `session/cancel` 标记的 session 返回 `stopReason="cancelled"`，但这只是取消前置状态映射，不会调用 `/api/abort` 或中断真实进程。
- `_meta.alaric.local` 固定声明 `executesPrompt=false`、`executesTools=false`、`writesFiles=false`、`storesPromptContent=false`，并保留 `permissionEngineRequired=true`、`localConfirmationRequired=true`，提醒后续真实执行必须先接入权限链路。
- `session/prompt` notification 不响应、不创建 session、不写文件。
- 后续真实 prompt turn 必须补齐 agent message update、plan update、tool call update、usage update、permission request、取消语义和本地 audit，不允许直接把 `/api/start` 包一层 JSON-RPC 后开放。
- ACP-08 第一阶段的执行链路设计见 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`；该设计明确外部 `session/request_permission` selected outcome 不能绕过本地 `permission.Engine`，并要求 `ACPRunRegistry` 先支持 pending response、cancel lookup 和 pending update flush。
- ACP-08B 的 `promptRun` registry 只保存 run id、session id、request id、cancel state 和 pending update metadata；不保存 prompt body、message body、event data、audit input、diff、文件内容、tool output 或完整 stdout/stderr。
- ACP-08B 允许 stdio 在 prompt response 前输出一条脱敏 plan `session/update` notification，用于验证 update flush 顺序；该 update 不含原始 prompt、rawInput、rawOutput、diff、terminal 或 tool output。
- ACP-08C 的 `ACPPermissionBridge` / `ACPToolBoundary` 只保存和输出 tool kind、decision、policy priority、classification count 和布尔边界摘要；不会保存 raw input、raw output、prompt body、diff、terminal 内容、文件内容或完整 stdout/stderr。
- ACP-08C 中外部 `selected` outcome 只能作为模拟输入验证本地 deny 优先，不能替代 local confirmation，也不会触发 `session/request_permission` wire request。
- ACP-08D / ACP-08G 的 `ACPUpdateEmitter` 只构造非执行 `tool_call`、`tool_call_update`、`usage_update`、`session_info_update` 和 tool result summary notification；不会把 harness `EventToolResult.Content`、raw input、raw output、完整 diff、文件内容、terminal 内容、usage cost 或完整 stdout/stderr 写入 update。
- ACP-08E 的 `ACPAuditSink` 只构造非执行 `ACPAuditSummary`；不会把 prompt body、message body、event data、audit input 原文、raw input、raw output、tool output、完整 diff、文件内容、terminal 内容、usage cost 或完整 stdout/stderr 写入审计摘要。
- ACP-08F 的 `ACPConfirmationBroker` 只构造非执行 confirmation decision；不会发真实 `session/request_permission`、不会执行工具、不会保存 prompt body、message body、audit input 原文、raw input、raw output、tool output、完整 diff、文件内容、terminal 内容、usage cost 或完整 stdout/stderr。
- ACP-08H 的 `ACPPermissionRequestLifecycle` 只登记本地 request state 和 option count；inbound `session/request_permission` request 继续返回 `Method not found`，notification 不响应，不保存 permission request payload、option name、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08I 的 `ACPRunnerPreflightGate` 只生成 readiness、blocked reasons 和 event mapping skeleton；ACP-08Z 后 `RequiredGateCount=26`、`PassedGateCount=23`、`BlockedGateCount=3`，runner execution dry-run coordinator、prompt runner activation gate、activation audit trail、kill-switch binding 和 activation readiness matrix 和 activation dry-run unlock policy 已转为 skeleton/fixture ready，prompt runner activation gate 仍保持显式阻断；不会调用模型、不会执行工具、不会发送真实 permission request、不会激活真实 runner、不会传递控制权、不会写外部审计、不会写配置、不会保存 runner input、runner execution payload、prompt runner activation payload、prompt runner activation audit payload、prompt runner activation kill-switch binding payload、prompt runner activation readiness matrix payload、prompt runner activation dry-run unlock policy payload、event mapping content、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08K 的 `ACPContentMappingGate` 只生成 diff / terminal safe summary、line/rune count、blocked reasons 和 content gate readiness；不会输出或保存完整 diff、文件内容、terminal 内容、stdout/stderr、raw input、raw output 或 tool output。
- ACP-08L 的 `ACPCancelLifecycleBridge` 只生成 cancel lifecycle safe summary、pending update count、pending permission request count 和 bridge readiness；不会调用 `/api/abort`、不会发送进程 signal、不会执行真实 cancellation、不会保存 cancel payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08M 的 `ACPRunnerConnectorPreflight` 只生成 dry-run readiness、blocked reason count 和 connector safe summary；不会调用模型、不会执行工具、不会保存 runner input、model input、tool input、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08N 的 `ACPPermissionWireBridge` 只生成 client permission request/response wire skeleton 摘要、request/response mapping、selected/cancelled outcome mapping 和 option id boundary；不会发送真实 client request、不会等待真实 response、不会保存 wire payload、wire response、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08O 的 `ACPExecutionHandoffDryRun` 只生成 execution handoff dry-run 摘要、runner handoff plan readiness、model/tool handoff readiness、预算/取消/permission boundary 和 blocked reason count；不会启动 model runner、不会启动 tool runner、不会保存 execution handoff payload、execution budget、runner/model/tool input、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08P 的 `ACPModelRunnerContractFixture` 只生成 model runner contract fixture 摘要、输入/输出 contract readiness、事件映射、预算/取消 boundary 和 blocked reason count；不会调用 model runner、不会输出模型正文、不会保存 model runner request、response、event payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08Q 的 `ACPToolRunnerContractFixture` 只生成 tool runner contract fixture 摘要、输入/输出 contract readiness、事件映射、权限/取消 boundary 和 blocked reason count；不会调用 tool runner、不会输出工具正文、不会保存 tool runner request、response、event payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08R 的 `ACPRunnerEventStreamFixture` 只生成 runner event stream fixture 摘要、事件顺序/取消 boundary、model/tool/update 映射 readiness 和 blocked reason count；不会消费 runner event stream、不会输出事件正文、不会保存 runner event payload、model/tool runner event payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08S 的 `ACPStopReasonMappingFixture` 只生成 stop reason mapping fixture 摘要、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness 和 blocked reason count；不会消费 runner completion、不会结束 prompt turn、不会输出 stop reason 正文、不会保存 stop reason payload、runner event payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08T 的 `ACPFinalResponseEnvelopeFixture` 只生成 final response envelope fixture 摘要、pending response flush、stopReason、安全 `_meta` envelope readiness 和 blocked reason count；不会消费 runner result、不会完成 prompt turn、不会输出 final response 正文、不会保存 final response payload、stop reason payload、runner event payload、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08U 的 `ACPRunnerExecutionDryRunCoordinator` 只生成 runner execution dry-run coordinator 摘要、connector / handoff / event stream / stopReason / final response readiness、blocked reasons 和 blocked reason count；不会调用 runner、不会消费 runner event stream、不会完成 prompt turn、不会输出 runner execution 内容、不会保存 runner execution payload、runner input、model input、tool input、raw input、raw output、tool output、diff、文件内容、terminal 内容或完整 stdout/stderr。

## Session list 边界

- ACP-07 在 `initialize.agentCapabilities.sessionCapabilities.list={}` 中声明只读 `session/list` 支持；该能力只适用于当前 stdio adapter 进程内的 adapter-local session registry。
- `session/list` request 的 `params` 可为空或包含 `cwd` / `cursor`；`cwd` 只校验为绝对路径并做 path clean，不读取文件系统，不要求目录当前仍存在。
- response 遵循官方 `SessionInfo` 字段：`sessionId`、`cwd`、`updatedAt`；`title` 不合成，`additionalDirectories` 不返回，因为 adapter 仍不声明 additional directories。
- `_meta.alaric.local` 只包含 adapter-local、cwd bound、cancelled 和 read-only/non-storing 标志，不包含 prompt、message body、event data、audit input、diff、文件内容、tool output 或完整 stdout/stderr。
- 分页使用内部固定 page size 和 opaque cursor；坏 cursor、相对 `cwd` 或 malformed params 返回 `-32602 Invalid params`。
- `session/list` notification 不响应、不创建 session、不写文件。
- `session/list` 不是 `session/load`，不会恢复历史、不会 replay conversation、不会连接 MCP server、不会读取数据库。
- `sessionCapabilities.delete`、`sessionCapabilities.close`、`sessionCapabilities.additionalDirectories`、`sessionCapabilities.load`、`sessionCapabilities.resume` 和 `loadSession` 继续不声明。
- ACP-09 的 readiness fixture 只证明 adapter 能安全判断“尚不可开放”，不改变 `session/list` 的只读发现语义。

## Session update 边界

- `session/update` 是 Agent 发给 Client 的 notification，不是 Client 调用 Agent 的 request。
- ACP-06B 只支持构造 `sessionUpdate="plan"` 的 outbound notification，entries 使用官方 `PlanEntry.content`、`priority` 和 `status` 字段。
- ACP-08D 增加非执行 `tool_call`、`tool_call_update` 和 `usage_update` 构造器，只输出安全字段：`toolCallId`、短 `title`、`kind`、`status`、`used` 和 `size`。
- outbound notification 的 `_meta.alaric.local.redacted=true`，并明确 `clientCallable=false`。
- 每次 plan update 发送完整 entries 列表；后续如接入真实 event stream，必须保持“完整 plan 替换”语义。
- plan entry 文本只允许短状态/进度描述，会折叠空白、脱敏 token-shaped value，并按长度截断。
- 不构造 `user_message_chunk`、完整模型正文、完整 diff、terminal 或 tool result content；`agent_message_chunk` 只允许 ACP-08J 已测试的 redacted summary / count 子集，diff / terminal 只允许 ACP-08K 已测试的 safe summary / line count / blocked reason 子集，session info update 和 tool result summary 只允许 ACP-08G 已测试的脱敏 title / summary / count 子集。
- `usage_update` 当前只输出 aggregate token count 的 `used` / `size`，不输出 cost。
- Client 误发 `session/update` request 时返回 `Method not found`；误发无 id notification 时不响应、不改变 adapter session 状态。

## MCP 与 workspace 边界

- `session/new` 中传入的 `mcpServers` 必须为空；非空时返回 JSON-RPC `-32602 Invalid params`。
- adapter-local `session/new` 响应 `_meta.alaric.local.mcpServersConnected=false`，不连接任何外部 MCP server。
- 不允许外部 client 通过 ACP 注入 MCP server command。
- `additionalDirectories` 第一阶段不声明；只允许单 working dir。
- workspace read 只通过后续明确的 read-only resource 设计进入，不把 Alaric workspace file API 直接映射为 ACP client fs capability。

## Session load / restore 边界

- `loadSession=false` 保持不变，直到 Alaric 能按 ACP 要求 replay conversation history 为止。
- Snapshot/revert plan 只用于本地人工复核，不等价于 ACP `session/load` 或 remote restore。
- 即使未来开放 `session/load`，也先做 read/load，不做 restore/write。
- 当前 `ACPSessionLoadResumeReadiness` 默认输出 `load_resume_blocked`，blocked reasons 至少包含 `session_load_capability_not_declared`、`session_resume_capability_not_declared`、`session_load_revert_plan_not_ready`、`session_load_replay_update_not_ready`、`session_load_metadata_restore_not_ready`、`session_load_message_body_leak_check_not_ready` 和 `session_resume_state_machine_not_ready`。
- ready-case 只输出 `load_resume_ready` 和 `SessionLoadAllowed=true` / `SessionResumeAllowed=true` 的评估结果；`SessionLoadMethodCallable=false`、`SessionResumeMethodCallable=false` 保持不变，直到 handler 真实注册。

## Remote transport 边界

- ACP-10 的 `ACPRemoteTransportReadiness` 只输出 Streamable HTTP/WebSocket readiness checks、blocked reasons、安全摘要和 no-store/no-network-listener metadata。
- 默认 `remote_transport_blocked`，blocked reasons 至少包含 `remote_transport_rfd_not_stable`、`remote_transport_switch_disabled`、`remote_transport_auth_not_configured`、`remote_transport_no_upload_policy_not_ready`、`remote_transport_method_allowlist_not_ready`、`remote_transport_meta_capability_boundary_not_ready`、`remote_transport_connection_header_boundary_not_ready`、`remote_transport_session_header_boundary_not_ready`、`remote_transport_cookie_affinity_not_ready` 和 `remote_transport_external_account_boundary_not_ready`。
- ready-case 只输出 `remote_transport_ready` 和 `RemoteTransportAllowed=true` 的评估结果；`RemoteTransportMethodCallable=false`、`OpensNetworkListener=false`、`StartsHTTPServer=false`、`StartsWebSocketServer=false`、`AcceptsRemoteClient=false`、`StoresRemoteTransportPayload=false`、`StoresConnectionToken=false` 和 `StoresAuthenticationSecret=false` 保持不变，直到单独实现 remote auth challenge/response wire skeleton 和 transport adapter。
- 不发布 `/acp` endpoint，不绑定 network address，不升级 WebSocket，不服务 SSE stream，不读取私有配置，不复用 Web UI token/cookie，不保存 remote request/response payload。

## Remote auth policy 边界

- ACP-11 的 `ACPRemoteAuthPolicy` 只输出 remote auth / method allowlist policy checks、blocked reasons、安全摘要和 no-store/no-remote-client metadata。
- 默认 `remote_auth_policy_blocked`，blocked reasons 至少包含 `remote_auth_method_not_declared`、`remote_auth_not_configured`、`remote_auth_initialize_boundary_not_ready`、`remote_auth_connection_token_boundary_not_ready`、`remote_auth_session_header_boundary_not_ready`、`remote_auth_cookie_persistence_not_disabled`、`remote_auth_external_account_boundary_not_ready`、`remote_auth_no_upload_policy_not_ready`、`remote_auth_method_allowlist_not_ready` 和 `remote_auth_write_methods_not_blocked`。
- ready-case 只输出 `remote_auth_policy_ready` 和 `RemoteAuthPolicyAllowed=true` 的评估结果；`RemoteAuthPolicyMethodCallable=false`、`AcceptsRemoteClient=false`、`AcceptsUnauthenticatedRemoteClient=false`、`AcceptsRemoteInitializeBeforeAuth=false`、`StoresRemoteAuthPayload=false`、`StoresConnectionToken=false`、`StoresAuthenticationSecret=false` 和 `StoresCookie=false` 保持不变。
- 不声明真实 auth method，不发送真实 challenge，不等待真实 response，不保存 token/cookie/header，不复用 Web UI session。

## Remote auth wire 边界

- ACP-12 的 `ACPRemoteAuthWire` 只输出 remote auth challenge/response wire checks、blocked reasons、安全摘要和 no-store/no-dispatch metadata。
- 默认 `remote_auth_wire_blocked`，blocked reasons 至少包含 `remote_auth_wire_policy_not_ready`、`remote_auth_wire_auth_methods_not_declared`、`remote_auth_wire_method_id_boundary_not_ready`、`remote_auth_wire_challenge_id_boundary_not_ready`、`remote_auth_wire_response_id_boundary_not_ready`、`remote_auth_wire_connection_scope_not_ready`、`remote_auth_wire_session_scope_not_ready`、`remote_auth_wire_error_class_mapping_not_ready`、`remote_auth_wire_redaction_boundary_not_ready`、`remote_auth_wire_no_store_policy_not_ready`、`remote_auth_wire_method_allowlist_not_ready` 和 `remote_auth_wire_external_account_boundary_not_ready`。
- ready-case 只输出 `remote_auth_wire_ready` 和 `RemoteAuthWireAllowed=true` 的评估结果；`RemoteAuthWireMethodCallable=false`、`DispatchesRemoteAuthChallenge=false`、`WaitsForRemoteAuthResponse=false`、`AcceptsRemoteAuthResponse=false`、`StoresRemoteAuthChallenge=false`、`StoresRemoteAuthResponse=false`、`StoresConnectionToken=false`、`StoresAuthenticationSecret=false` 和 `StoresCookie=false` 保持不变。
- 不发送真实 challenge，不等待真实 response，不接受真实 response，不保存 challenge/response payload，不复用 Web UI session。

## Remote transport stream routing 边界

- ACP-13 的 `ACPRemoteTransportStreamRouting` 只输出 connection/session stream routing checks、blocked reasons、安全摘要和 no-stream/no-replay metadata。
- 默认 `remote_transport_stream_routing_blocked`，blocked reasons 至少包含 `remote_stream_routing_transport_not_ready`、`remote_stream_routing_auth_wire_not_ready`、`remote_stream_routing_connection_stream_boundary_not_ready`、`remote_stream_routing_session_stream_boundary_not_ready`、`remote_stream_routing_connection_id_header_boundary_not_ready`、`remote_stream_routing_session_id_header_boundary_not_ready`、`remote_stream_routing_post_accepted_not_ready`、`remote_stream_routing_initialize_response_not_ready`、`remote_stream_routing_no_replay_policy_not_ready` 和 `remote_stream_routing_external_account_boundary_not_ready`。
- ready-case 只输出 `remote_transport_stream_routing_ready` 和 `RemoteTransportStreamRoutingAllowed=true` 的评估结果；`RemoteTransportStreamRoutingMethodCallable=false`、`OpensConnectionStream=false`、`OpensSessionStream=false`、`ServesSSEStreams=false`、`ReplaysStreamMessages=false`、`StoresRemoteStreamPayload=false`、`StoresConnectionToken=false` 和 `StoresCookie=false` 保持不变。
- 不打开 connection stream，不打开 session stream，不升级 WebSocket，不服务 SSE，不 replay message，不保存 stream payload，不复用 Web UI session。

## Remote transport endpoint publication gate 边界

- ACP-14 的 `ACPRemoteTransportEndpointPublicationGate` 只输出 endpoint publication checks、blocked reasons、安全摘要和 no-listener/no-payload metadata。
- 默认 `remote_transport_endpoint_publication_blocked`，blocked reasons 至少包含 `remote_endpoint_publication_transport_not_ready`、`remote_endpoint_publication_auth_policy_not_ready`、`remote_endpoint_publication_auth_wire_not_ready`、`remote_endpoint_publication_stream_routing_not_ready`、`remote_endpoint_publication_switch_not_ready`、`remote_endpoint_publication_loopback_boundary_not_ready`、`remote_endpoint_publication_tls_boundary_not_ready`、`remote_endpoint_publication_listen_address_boundary_not_ready`、`remote_endpoint_publication_auth_boundary_not_ready`、`remote_endpoint_publication_method_allowlist_not_ready`、`remote_endpoint_publication_no_upload_policy_not_ready` 和 `remote_endpoint_publication_audit_summary_not_ready`。
- ready-case 只输出 `remote_transport_endpoint_publication_ready` 和 `RemoteTransportEndpointPublicationAllowed=true` 的评估结果；`RemoteTransportEndpointPublicationMethodCallable=false`、`RemoteEndpointPublished=false`、`PublishesRemoteEndpoint=false`、`OpensNetworkListener=false`、`BindsNetworkAddress=false`、`StartsHTTPServer=false`、`StartsWebSocketServer=false`、`AcceptsRemoteClient=false`、`StoresRemoteRequestPayload=false`、`StoresRemoteResponsePayload=false`、`StoresConnectionToken=false`、`StoresAuthenticationSecret=false` 和 `StoresCookie=false` 保持不变。
- 不发布 endpoint URL，不绑定 listen address，不启动 HTTP/WebSocket server，不接受 remote client，不启用 remote write/upload，不保存 request/response payload 或 audit input。

## 最小 skeleton spike

ACP-05 / ACP-06A / ACP-06B / ACP-06C / ACP-06D 第一阶段 / ACP-07 / ACP-08B / ACP-08C / ACP-08D / ACP-08E / ACP-08F / ACP-08G / ACP-08H / ACP-08I / ACP-08J / ACP-08K / ACP-08L / ACP-08M / ACP-08N / ACP-08O / ACP-08P / ACP-08Q / ACP-08R / ACP-08S / ACP-08T / ACP-08U / ACP-08V / ACP-08W / ACP-08X / ACP-08Y / ACP-08Z / ACP-09 / ACP-10 / ACP-11 / ACP-12 / ACP-13 / ACP-14 已交付：

1. 新增 `internal/acp`，包含 JSON-RPC request/response 类型、initialize handler、capability builder 和 error helper。
2. 新增 `cmd/alaric-acp`，只读取 stdin、写 stdout，stderr 只写脱敏日志。
3. 支持 `initialize`、adapter-local `session/new`、只读 `session/list`、outbound `session/update` plan / tool status / usage / session info / tool result summary / redacted agent message / content mapping summary notification、`session/cancel` notification 状态标记，以及 `session/prompt` 非执行 run registry / permission boundary / runner preflight / runner connector preflight / execution handoff dry-run / model runner contract fixture / tool runner contract fixture / runner event stream fixture / stop reason mapping fixture / final response envelope fixture / runner execution dry-run coordinator / prompt runner activation gate / prompt runner activation audit trail / prompt runner activation kill-switch binding / prompt runner activation readiness matrix / prompt runner activation dry-run unlock policy / session load/resume readiness / remote transport readiness / remote auth policy / remote auth wire / remote transport stream routing / remote transport endpoint publication gate / request permission lifecycle / permission wire skeleton / message redaction / content mapping / update emitter / audit sink / confirmation broker boundary / stopReason 响应；其他未实现 method 返回 `Method not found`。
4. 不连接数据库、不启动 Web server、不执行工具、不写仓库文件。
5. 单元测试覆盖：
   - `initialize` 返回 `protocolVersion=1`。
   - 所有执行型 capability 为 false 或 absent。
   - `session/new` 只接受已存在绝对 `cwd` 和空 `mcpServers`，拒绝额外目录。
   - `session/update` plan notification 不带 JSON-RPC `id`，只走 agent-to-client 方向，文本会脱敏和截断。
   - `ACPUpdateEmitter` 可构造 `tool_call`、`tool_call_update`、`usage_update`、`session_info_update` 和 tool result summary notification，禁止 raw input、raw output、tool content、usage cost 和完整输出。
   - `ACPAuditSink` 可构造 `ACPAuditSummary`，只保留 method、session id、adapter run id、tool kind、decision、stop reason、计数和错误分类，禁止 prompt/message/event/audit input/raw/tool/diff/file/terminal/cost/stdout/stderr 正文。
   - `ACPConfirmationBroker` 可构造 confirmation decision，覆盖 ask/selected/cancelled、local policy authoritative、external selected still requires local confirmation、client cancelled 和 audit summary 联动，禁止 prompt/message/audit input/raw/tool/diff/file/terminal/cost/stdout/stderr 正文。
   - `ACPPermissionRequestLifecycle` 可登记 pending request、selected/cancelled outcome 和 session cancel 联动，保留 `requestId`、`toolCallId`、`toolKind`、`optionId`、`optionCount` 与安全边界，不发真实 client request，不保存 permission payload 或 option name。
   - `ACPPermissionWireBridge` 可输出 client permission request/response wire skeleton readiness、request recorded、response mapped、selected/cancelled outcome mapping 和 option id boundary，不发送真实 client request、不等待真实 response、不保存 wire payload 或 response。
   - `ACPRunnerPreflightGate` 可输出 blocked readiness、blocked reasons 和 event mapping skeleton；ACP-08Z 后 gate 计数为 `RequiredGateCount=26`、`PassedGateCount=23`、`BlockedGateCount=3`，保留 no-store/no-execute 边界，不连接 model runner 或 tool runner，不激活 prompt runner。
   - `ACPRunnerConnectorPreflight` 可输出 dry-run readiness、model/tool connector skeleton、input boundary、blocked reasons 和 no-store/no-execute 边界，不调用 model runner 或 tool runner。
   - `ACPExecutionHandoffDryRun` 可输出 dry-run readiness、runner handoff plan、model/tool execution handoff readiness、budget/cancel/permission boundary、blocked reasons 和 no-store/no-execute 边界，不启动 model runner 或 tool runner。
   - `ACPModelRunnerContractFixture` 可输出 fixture readiness、model runner 输入/输出 contract、事件映射、budget/cancel boundary、blocked reasons 和 no-store/no-execute 边界，不调用 model runner、不输出模型正文。
   - `ACPToolRunnerContractFixture` 可输出 fixture readiness、tool runner 输入/输出 contract、事件映射、permission/cancel boundary、blocked reasons 和 no-store/no-execute 边界，不调用 tool runner、不输出工具正文。
   - `ACPRunnerEventStreamFixture` 可输出 fixture readiness、事件顺序/取消 boundary、model/tool/update 映射 readiness、blocked reasons 和 no-store/no-execute 边界，不消费真实 runner event stream、不输出事件正文。
   - `ACPStopReasonMappingFixture` 可输出 fixture readiness、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness、blocked reasons 和 no-store/no-execute 边界，不消费 runner completion、不结束 prompt turn。
   - `ACPFinalResponseEnvelopeFixture` 可输出 fixture readiness、pending response flush、stopReason、安全 `_meta` envelope readiness、blocked reasons 和 no-store/no-execute 边界，不消费 runner result、不完成 prompt turn。
   - `ACPRunnerExecutionDryRunCoordinator` 可输出 dry-run readiness、connector / handoff / event stream / stopReason / final response readiness、blocked reasons 和 no-store/no-execute 边界，不调用 runner、不消费事件、不完成 prompt turn。
   - `ACPPromptRunnerActivationGate` 可输出 activation blocked readiness、前置 dry-run readiness、activation switch 状态、blocked reasons 和 no-store/no-execute 边界，不激活真实 runner、不传递控制权、不保存 activation payload。
   - `ACPPromptRunnerActivationAuditTrail` 可输出 audit trail readiness、activation decision、kill-switch 状态、阻断摘要和 no-store/no-execute 边界，不写外部审计、不启动 runner、不保存 audit payload。
   - `ACPAgentMessageRedactor` 可构造 redacted `agent_message_chunk` 摘要，保留 input rune count、blocked reasons 和 no-store/no-execute 边界，不输出完整模型正文。
   - `ACPContentMappingGate` 可构造 diff / terminal content mapping summary，保留 line/rune count、blocked reasons、content gate readiness 和 no-store/no-execute 边界，不输出完整 diff、文件内容、terminal 内容或 stdout/stderr。
   - `ACPCancelLifecycleBridge` 可构造 cancel lifecycle report，保留 active run cancellation 状态、pending update flush readiness、cancelled stopReason bridge 和 no-store/no-execute 边界，不调用 `/api/abort` 或进程 signal。
   - `ACPSessionLoadResumeReadiness` 可输出 `load_resume_blocked` / `load_resume_ready`、load/resume checks、blocked reasons 和 no-store/no-execute 边界；`session/load` 与 `session/resume` 仍不声明、不注册、不读取数据库、不连接 MCP、不恢复远端状态。
   - `ACPRemoteTransportReadiness` 可输出 `remote_transport_blocked` / `remote_transport_ready`、Streamable HTTP/WebSocket checks、blocked reasons 和 no-store/no-network-listener 边界；HTTP/WebSocket endpoint 仍不发布、不监听、不接受 remote client、不保存 payload/token/secret。
    - client-sent `session/update` request 不成为执行入口。
   - `session/cancel` notification 不返回响应，只标记已存在 adapter-local session cancelled；request-form cancel 返回 invalid request。
   - active `session/prompt` 返回 `stopReason="refusal"`，cancelled session 返回 `stopReason="cancelled"`，且不泄露 prompt content。
   - `session/prompt` 通过 stdio 先 flush 脱敏 `session/update` plan notification，再回复 prompt response；`session/cancel` 可标记 active non-executing run 并以 `cancelled` 收尾 pending response。
   - `ACPPermissionBridge` 验证本地 deny 优先，外部 `selected` 不能绕过危险 bash、敏感路径或未知工具 deny。
   - `ACPToolBoundary` 覆盖 read/search/edit/delete/move/execute/think/fetch/switch_mode/other 分类，并标记 local confirmation / writes files / denied by default 边界。
   - `session/list` 返回 adapter-local metadata，支持 cwd filter 和 opaque cursor，不返回消息正文或敏感内容。
   - malformed JSON 返回 JSON-RPC parse error。
   - stdout 不包含非 JSON-RPC 日志。
6. agent-regression marker 覆盖 stdio boundary、capability false、adapter-local `session/new`、只读 `session/list`、outbound-only `session/update`、notification-only `session/cancel`、非执行 `session/prompt` stopReason、session load/resume readiness、permission bridge、tool boundary、runner preflight、runner connector preflight、execution handoff dry-run、model runner contract fixture、tool runner contract fixture、runner event stream fixture、stop reason mapping fixture、final response envelope fixture、runner execution dry-run coordinator、permission wire bridge、agent message redaction、diff / terminal content mapping、cancel lifecycle bridge、request permission lifecycle、audit sink、confirmation broker、禁止工具/文件执行和 no file write。

建议验证命令：

```powershell
go test -count=1 ./internal/acp ./cmd/alaric-acp
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\agent-regression-check.ps1 -Quiet -TrustFreshRepoMap
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\pre-commit-local.ps1 -PlanOnly
```

## 后续迁移路径

1. ACP-05：adapter skeleton，只做 `initialize` 和错误响应。已完成。
2. ACP-06A：`session/new`，只创建 session，不执行 prompt。已完成。
3. ACP-06B：`session/update`，只推送脱敏状态和进度。已完成。
4. ACP-06C：`session/cancel`，对齐 Alaric abort 和 run lifecycle。已完成非执行状态标记。
5. ACP-06D：`session/prompt` 第一阶段非执行 stopReason 边界。已完成。
6. ACP-07：只读 `session/list`，不含消息正文。已完成。
7. ACP-08：真实 `session/prompt` 执行链路设计。第一阶段已完成，文档为 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`。
8. ACP-08B：只实现 run registry / pending response / cancel 状态骨架，仍不调用模型、不执行工具、不写文件。已完成。
9. ACP-08C：实现 permission bridge / tool boundary 的非执行边界，先验证本地 deny 优先和 tool kind 分类。已完成。
10. ACP-08D：扩展 `ACPUpdateEmitter` 的非执行 tool status / usage aggregate 脱敏 update。已完成。
11. ACP-08E：实现 `ACPAuditSink` 的非执行摘要骨架。已完成。
12. ACP-08F：实现本地 confirmation broker 的非执行状态骨架。已完成。
13. ACP-08G：评估并实现 `ACPUpdateEmitter` 的 session info / tool result summary 脱敏扩展。已完成。
14. ACP-08H：设计 `session/request_permission` 的非执行 pending request lifecycle。已完成。
15. ACP-08I：真实 runner preflight gate，只输出 readiness、事件映射和阻断原因清单，不调用模型或工具。已完成。
16. ACP-08J：agent message stream redaction skeleton。已完成。
17. ACP-08K：diff / terminal content mapping skeleton。已完成。
18. ACP-08L：真实 cancel lifecycle / run cancellation bridge skeleton。已完成。
19. ACP-08M：model/tool runner connector preflight skeleton。已完成。
20. ACP-08N：client permission request/response wire skeleton。已完成。
21. ACP-08O：model/tool execution handoff dry-run skeleton。已完成。
22. ACP-08P：model runner contract fixture skeleton。已完成。
23. ACP-08Q：tool runner contract fixture skeleton。已完成。
24. ACP-08R：runner event stream fixture skeleton。已完成。
25. ACP-08S：stop reason mapping fixture skeleton。已完成。
26. ACP-08T：final response envelope fixture skeleton。已完成。
27. ACP-08U：runner execution dry-run coordinator skeleton。已完成。
28. ACP-08V：prompt runner activation gate skeleton。已完成。
29. ACP-08W：prompt runner activation audit trail skeleton。已完成。
30. ACP-08X：prompt runner activation kill-switch binding fixture。已完成。
31. ACP-08Y：prompt runner activation readiness matrix。已完成。
32. ACP-08Z：activation dry-run unlock policy。已完成。
33. ACP-09：评估 `session/load` / `session/resume`。已完成。
34. ACP-10：remote transport readiness fixture。已完成。
35. ACP-11：remote auth / method allowlist policy fixture。已完成。
36. ACP-12：remote auth challenge/response wire skeleton。已完成。
37. ACP-13：remote transport session stream routing fixture。已完成。
38. ACP-14：remote transport endpoint publication gate fixture。已完成。
39. ACP-15：真实 `session/prompt` runner 激活实现切入评估。已完成。
40. ACP-16：真实 runner adapter no-op activation harness。下一步。

## Consequences

### Positive

- 先把 ACP wire boundary 与 Alaric 内部 Web API 分开，降低误声明兼容风险。
- stdio skeleton 可本地单测，不需要网络、账号或远程服务。
- 任何执行型 capability 都必须显式设计、测试和纳入 permission audit。
- 保持私人本地 no-upload、no remote write 的默认边界。

### Negative

- 短期还不能被 remote ACP client 直接调用。
- 需要新增协议包和命令入口，不能只复用现有 Web handler。
- 真正 `session/prompt` 还要补 no-op activation harness、真实 runner 调用、事件映射、取消语义、权限交互、tool/update stream 和 run lifecycle。

### Risks

- 风险：外部 client 看到 `protocolVersion=1` 或 `session/prompt` stopReason 后误以为 Alaric 是完整 ACP Agent。
  - 缓解：skeleton 只用于本地开发，不发布；`_meta.alaric.local.compliantAgent=false`，`session/prompt` 明确 `executesPrompt=false`、`executesTools=false`、`writesFiles=false`，其他未实现 method 仍返回 `Method not found`。
- 风险：外部 client 看到 `sessionCapabilities.list={}` 后误以为可以加载历史或删除 session。
  - 缓解：`session/list` 只返回 adapter-local metadata；`loadSession=false`，不声明 `sessionCapabilities.delete`、`close` 或 `additionalDirectories`，文档和测试都覆盖该边界。
- 风险：未来把 `mcpServers` 直接传给 Alaric MCP manager，造成外部命令注入。
  - 缓解：第一阶段拒绝/忽略外部 MCP server 注入；后续必须单独 ADR 或 method 设计。
- 风险：`session/load` 误用 snapshot/revert plan，造成恢复语义混淆。
  - 缓解：继续不声明 `loadSession`，`session/load` / `session/resume` request 仍返回 `Method not found`；ACP-09 只输出 readiness fixture，直到具备 ACP replay 语义、message body 泄露检查、resume 状态机和 no remote restore 边界后再开放。
- 风险：未来 remote transport 误发布到网络，绕过本地 no-upload/no remote write 默认边界。
  - 缓解：ACP-10 只输出 `ACPRemoteTransportReadiness`，`RemoteTransportMethodCallable=false`、`OpensNetworkListener=false`、`AcceptsRemoteClient=false`、`StoresRemoteTransportPayload=false`、`StoresConnectionToken=false`；ACP-11 只输出 `ACPRemoteAuthPolicy`，`RemoteAuthPolicyMethodCallable=false`、`AcceptsRemoteClient=false`、`StoresRemoteAuthPayload=false`、`StoresConnectionToken=false`、`StoresAuthenticationSecret=false`；ACP-12 只输出 `ACPRemoteAuthWire`，`RemoteAuthWireMethodCallable=false`、`DispatchesRemoteAuthChallenge=false`、`WaitsForRemoteAuthResponse=false`、`AcceptsRemoteAuthResponse=false`、`StoresRemoteAuthChallenge=false`、`StoresRemoteAuthResponse=false`；ACP-13 只输出 `ACPRemoteTransportStreamRouting`，`OpensConnectionStream=false`、`OpensSessionStream=false`、`ReplaysStreamMessages=false`、`StoresRemoteStreamPayload=false`；ACP-14 只输出 `ACPRemoteTransportEndpointPublicationGate`，`RemoteEndpointPublished=false`、`PublishesRemoteEndpoint=false`、`OpensNetworkListener=false`、`BindsNetworkAddress=false`、`StartsHTTPServer=false`、`StartsWebSocketServer=false`、`AcceptsRemoteClient=false`、`StoresRemoteRequestPayload=false`、`StoresRemoteResponsePayload=false`。
