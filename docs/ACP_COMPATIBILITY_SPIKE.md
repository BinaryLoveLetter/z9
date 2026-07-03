# ACP 兼容性 Spike

更新时间：2026-07-01

## 目标

本 spike 只回答边界问题，不在第一轮实现完整 ACP。当前目标是判断 Alaric 应优先作为 ACP provider、ACP client，还是先提供薄 adapter。

## 当前判断

短期优先选择 **ACP provider 方向的只读兼容探测**：

- Alaric 已经有 Web/TUI/CLI/VS Code 多入口、session、Goal、MCP、权限审计、worktree review 和 wake summary。
- 这些能力更适合作为一个本地 agent backend 暴露给其他客户端，而不是马上去驱动 Goose/OpenCode/Antigravity。
- 第一轮只做只读状态映射和 snapshot export，不接收外部执行请求，不创建远端任务，不开放 remote write。

## 类型映射草案

| ACP 概念 | Alaric 当前对应 | 第一轮状态 |
| --- | --- | --- |
| session | `sessions` 表、`/api/session`、`/api/session/events` | 可映射 |
| current working directory | `CommandServices.WorkingDir` / effective config | 可映射 |
| capabilities | `/api/status` 中 commands、MCP、LSP、sandbox、desktop、vision | 可映射 |
| permission mode | `types.PermissionMode` 和 permission audit | 可映射 |
| session extension | Goal、agent thread、MCP summary、Run Details | 需要设计 |
| load session | 现有 session restore / recovery summary | 需要设计 |
| reply / elicitation | Web permission request 和 poll request | 需要设计 |
| resource read | MCP read resource 和 workspace file read | 需要 MCP resources 完整度后再映射 |
| revert / rewind | worktree review + session snapshot | 需要后续 revert plan |

## 第一轮实现

已新增只读 session snapshot 面：

- `GET /api/session/snapshot?session_id=<id>`
- `scripts/export-session-snapshot.ps1`
- `scripts/run-local-workflow.ps1 -Name session-snapshot`
- Inspector `Snapshot` 只读 tab

该 snapshot 只保存：

- session 元数据、message/token/cost 计数；
- runtime 计数；
- latest event 的 id、type、position、thread 和 data keys，不保存 event data；
- 当前 session 的 permission audit 计数、最近 decision 摘要和 boundary coverage，不保存 audit input；
- 关联 Goal 的状态、token、checkpoint 和 step 状态计数；
- worktree fingerprint、dirty 文件数量、area/status 计数和 review group 数量，不保存 diff 或文件内容。

## 第一轮不做

- Web 只读 capability endpoint 不实现 ACP server handshake。
- 不执行外部客户端发来的 tool call。
- 不上传文件内容。
- 不保存完整 tool output。
- 不生成自动 revert。
- 不执行任何 destructive restore。

## 已完成的后续收敛

- 已定义 `docs/SESSION_SNAPSHOT_REVERT_PLAN.md`，明确 snapshot 到 revert plan 的安全边界。
- 已给 `/api/session/snapshot` 增加前端只读入口，先展示 snapshot 摘要和 revert 不可用状态。
- 已定义 `docs/ACP_PROVIDER_READONLY_CAPABILITIES.md`，把 ACP v1 initialize/session capability 与 Alaric 当前 `/api/status`、`/api/session/snapshot` 做只读映射，并明确当前不能宣称 ACP-compliant Agent。
- 已新增后端只读 `GET /api/acp/capabilities`，只输出 capability draft，不接受 JSON-RPC，不声明 ACP-compliant Agent 或未实现的 baseline method。
- 已新增 `docs/ACP_ADAPTER_ADR.md`，决定第一版 adapter 采用 stdio-first skeleton，先实现 `initialize` 和错误响应，不开放远程 transport 或执行型 method。
- 已新增 `internal/acp` / `cmd/alaric-acp` skeleton，当前支持 stdio JSON-RPC `initialize`、标准错误响应、adapter-local `session/new` 非执行 session 登记、只读 `session/list` adapter-local 元数据、outbound-only `session/update` plan notification 脱敏构造器、notification-only `session/cancel` 本地状态标记，以及 `session/prompt` 非执行 run registry / pending response / `refusal` / `cancelled` stopReason 响应。
- 已新增 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，完成 ACP-08 第一阶段真实 `session/prompt` 执行链路设计；该设计覆盖 `permission.Engine`、tool boundary、audit、`session/request_permission`、`session/update` stream、cancel pending response、本地 confirmation、StopReason 和 no-upload/no remote write，但不开放执行入口。
- ACP-08B 已实现非执行 run registry 骨架：prompt response 前可 flush 一条脱敏 `session/update` plan notification，`session/cancel` 可标记 active non-executing run 并以 `cancelled` 收尾 pending response；仍不调用模型、不执行工具、不写文件。
- ACP-08C 已实现非执行 permission bridge / tool boundary 骨架：外部 `selected` outcome 不能绕过本地危险 bash、敏感路径或未知工具 deny；ToolKind 分类覆盖 read/search/edit/delete/move/execute/think/fetch/switch_mode/other，并只输出脱敏 metadata。
- ACP-08D 已实现非执行 update emitter 骨架：可构造脱敏 `tool_call`、`tool_call_update` 和 `usage_update` notification，只输出 `toolCallId`、短 `title`、`kind`、`status`、`used` 和 `size`，不输出 raw input、raw output、tool content、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08E 已实现非执行 audit sink 骨架：可构造脱敏 `ACPAuditSummary`，只记录 method、session id、adapter run id、tool kind、decision、stop reason、计数和错误分类，不保存 prompt、message、event、audit input、raw input/output、diff、文件内容、tool output、terminal 内容、usage cost 或完整 stdout/stderr。
- ACP-08F 已实现非执行 local confirmation broker 骨架：可构造脱敏 confirmation decision，覆盖 ask/selected/cancelled、本地 policy authoritative、external selected still requires local confirmation 和 audit summary 联动，不发真实 `session/request_permission`，不执行工具。
- ACP-08G 已实现非执行 update emitter 脱敏扩展：可构造 `session_info_update` 和 tool result summary notification，只输出 title、updatedAt、toolCallId、kind、status、safeSummary 和 summaryItemCount，不输出 tool content、raw input、raw output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08H 已实现非执行 request permission lifecycle 骨架：只在 active prompt run 内登记本地 pending request，记录 requestId、toolCallId、toolKind、status、optionId、optionCount 和 selected/cancelled outcome；`session/cancel` 可取消未决 request，不发真实 client `session/request_permission`，不保存 permission payload、option name、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08I 已实现非执行 runner preflight gate：只输出 readiness、blocked reasons、event mapping skeleton 和 no-store/no-execute metadata；ACP-08M 后 runner connector 已转为 dry-run skeleton ready，ACP-08N 后 client permission wire 已转为 skeleton ready，ACP-08O 后 execution handoff dry-run 已转为 skeleton ready，ACP-08P 后 model runner contract fixture 已转为 skeleton ready，ACP-08Q 后 tool runner contract fixture 已转为 skeleton ready，ACP-08R 后 runner event stream fixture 已转为 skeleton ready，ACP-08S 后 stop reason mapping fixture 已转为 skeleton ready，ACP-08T 后 final response envelope fixture 已转为 skeleton ready，ACP-08U 后 runner execution dry-run coordinator 已转为 skeleton ready，ACP-08V 后 prompt runner activation gate 已成为显式阻断门禁，ACP-08W 后 prompt runner activation audit trail 已转为 skeleton ready，ACP-08X 后 prompt runner activation kill-switch binding 已转为 fixture ready，ACP-08Y 后 prompt runner activation readiness matrix 已转为 fixture ready，ACP-08Z 后 prompt runner activation dry-run unlock policy 已转为 fixture ready，ACP-15 后 prompt runner activation implementation entry 已成为真实 runner 激活实现前的显式 fail-closed 门禁；当前仍因 prompt runner activation、implementation entry、真实 model runner 执行和真实 tool runner 执行未完成而保持 blocked，不调用模型、不执行工具、不写文件。
- ACP-08J 已实现非执行 agent message stream redaction：只输出 redacted `agent_message_chunk` 摘要、input rune count、blocked reasons 和 no-store/no-execute metadata，不输出完整模型正文，不保存 message body、raw input、raw output、tool output、usage cost、diff、文件内容、terminal 内容或完整 stdout/stderr。
- ACP-08K 已实现非执行 diff / terminal content mapping：只输出 safe summary、line/rune count、blocked reasons、content gate readiness 和 no-store/no-execute metadata，不输出或保存完整 diff、文件内容、terminal 内容、stdout/stderr、raw input、raw output 或 tool output。
- ACP-08L 已实现非执行 cancel lifecycle bridge：只输出 active run cancellation 状态、pending update flush readiness、cancelled stopReason bridge、safe summary 和 no-store/no-execute metadata，不调用 `/api/abort`、不发送进程 signal、不执行真实 run cancellation、不保存 cancel payload 或 raw output。
- ACP-08M 已实现非执行 model/tool runner connector preflight：只输出 `dry_run_ready`、connector skeleton、runner input boundary、blocked reasons 和 no-store/no-execute metadata，不调用模型、不执行工具、不保存 runner/model/tool input。
- ACP-08N 已实现非执行 client permission request/response wire skeleton：只输出 `skeleton_ready`、request/response mapping、selected/cancelled outcome mapping、option id boundary、blocked reasons 和 no-store/no-execute metadata，不发送真实 client request、不等待真实 response、不保存 wire payload 或 response。
- ACP-08O 已实现非执行 model/tool execution handoff dry-run skeleton：只输出 `dry_run_ready`、runner handoff plan、model/tool handoff readiness、预算/取消/permission boundary、blocked reasons 和 no-store/no-execute metadata，不启动 model runner、不启动 tool runner、不保存 handoff payload 或 budget。
- ACP-08P 已实现非执行 model runner contract fixture skeleton：只输出 `fixture_ready`、model runner 输入/输出 contract、事件映射、预算/取消 boundary、blocked reasons 和 no-store/no-execute metadata，不调用真实模型、不输出模型正文、不保存 model runner request/response/event payload。
- ACP-08Q 已实现非执行 tool runner contract fixture skeleton：只输出 `fixture_ready`、tool runner 输入/输出 contract、事件映射、权限/取消 boundary、blocked reasons 和 no-store/no-execute metadata，不调用真实工具、不输出工具正文、不保存 tool runner request/response/event payload。
- ACP-08R 已实现非执行 runner event stream fixture skeleton：只输出 `fixture_ready`、事件顺序 boundary、取消 boundary、model/tool/update 映射 readiness、blocked reasons 和 no-store/no-execute metadata，不消费真实 runner event stream、不输出事件正文、不保存 runner event payload。
- ACP-08S 已实现非执行 stop reason mapping fixture skeleton：只输出 `fixture_ready`、end_turn/refusal/cancelled/max_tokens/max_turn_requests/error 映射 readiness、blocked reasons 和 no-store/no-execute metadata，不消费真实 runner completion、不结束真实 prompt turn、不保存 stop reason payload。
- ACP-08T 已实现非执行 final response envelope fixture skeleton：只输出 `fixture_ready`、pending response flush、stopReason、安全 `_meta` envelope readiness、blocked reasons 和 no-store/no-execute metadata，不消费真实 runner result、不完成真实 prompt turn、不保存 final response payload。
- ACP-08U 已实现非执行 runner execution dry-run coordinator skeleton：只输出 `dry_run_ready`、connector / handoff / event stream / stopReason / final response readiness、blocked reasons 和 no-store/no-execute metadata，不调用 runner、不消费事件、不完成 prompt turn、不保存 runner execution payload。
- ACP-08V 已实现非执行 prompt runner activation gate skeleton：只输出 `activation_blocked`、前置 dry-run readiness、activation switch 状态、blocked reasons 和 no-store/no-execute metadata，不激活真实 runner、不传递控制权、不保存 activation payload。
- ACP-08W 已实现非执行 prompt runner activation audit trail skeleton：只输出 `audit_trail_ready`、activation decision、kill-switch 状态、阻断摘要和 no-store/no-execute metadata，不写外部审计、不启动 runner、不保存 audit payload。
- ACP-08X 已实现非执行 prompt runner activation kill-switch binding fixture：只输出 `kill_switch_binding_ready`、显式配置 / 环境 / 默认 kill-switch 状态来源、默认 fail-closed 和 no-store/no-execute metadata，不记录环境变量原始值、不写配置、不启动 runner、不保存 binding payload。
- ACP-08Y 已实现非执行 prompt runner activation readiness matrix fixture：只输出 kill-switch / activation gate / model runner / tool runner readiness rows、blocked reasons 和 no-store/no-execute metadata，不启动 runner、不传递控制权、不保存 matrix payload。
- ACP-08Z 已实现非执行 prompt runner activation dry-run unlock policy fixture：只输出 readiness matrix / dry-run unlock switch / rollback switch 三项检查、blocked reasons 和 no-store/no-execute metadata，不启动 runner、不传递控制权、不保存 policy payload。
- ACP-09 已实现非执行 session load/resume readiness fixture：只输出 `ACPSessionLoadResumeReadiness` checks、blocked reasons 和 no-store/no-execute metadata；`session/load` / `session/resume` 仍不声明、不注册、不读取数据库、不 replay conversation、不恢复远端状态、不连接 MCP server、不保存 payload。
- ACP-10 已实现非执行 remote transport readiness fixture：只输出 `ACPRemoteTransportReadiness` checks、blocked reasons 和 no-store/no-network-listener metadata；HTTP/WebSocket endpoint 仍不发布、不监听、不接受 remote client、不保存 remote payload、connection token 或 auth secret。
- ACP-11 已实现非执行 remote auth / method allowlist policy fixture：只输出 `ACPRemoteAuthPolicy` checks、blocked reasons 和 no-store/no-remote-client metadata；真实 auth method 仍不声明、不发送 challenge、不接受 remote client、不保存 remote auth payload、cookie、connection token 或 auth secret。
- ACP-12 已实现非执行 remote auth challenge/response wire fixture：只输出 `ACPRemoteAuthWire` checks、blocked reasons 和 no-store/no-dispatch metadata；真实 challenge 仍不发送、不等待 response、不接受 response、不保存 challenge/response payload、cookie、connection token 或 auth secret。
- ACP-13 已实现非执行 remote transport stream routing fixture：只输出 `ACPRemoteTransportStreamRouting` checks、blocked reasons 和 no-stream/no-replay/no-store metadata；真实 connection/session stream 仍不打开、不升级 WebSocket、不服务 SSE、不 replay message、不保存 stream payload、cookie、connection token 或 auth secret。
- ACP-14 已实现非执行 remote transport endpoint publication gate fixture：只输出 `ACPRemoteTransportEndpointPublicationGate` checks、blocked reasons 和 no-listener/no-payload metadata；真实 endpoint URL 仍不发布、不绑定地址、不启动 HTTP/WebSocket server、不接受 remote client、不保存 request/response payload、cookie、connection token、auth secret 或 audit input。
- ACP-15 已实现非执行 prompt runner activation implementation entry fixture：只输出 `ACPPromptRunnerActivationImplementationEntry` checks、blocked reasons 和 no-store/no-execute metadata；默认 `readiness=activation_implementation_entry_blocked`，ready-case 为 `activation_implementation_entry_ready`，但真实 runner 仍不启动、不传递控制权、不调用模型或工具、不保存 implementation entry payload。

## 下一步

后续按 `docs/ACP_EXECUTION_PLAN.md` 推进，优先做 ACP-16 的真实 runner adapter no-op activation harness；先保持 kill-switch 默认阻断，只验证 no-op wiring、回滚计划和 no-store/no-execute metadata，不直接开放工具执行，也不发布远程 ACP endpoint。

## 安全边界

- 任何 ACP 兼容层默认 no-upload、no remote write。
- 外部客户端请求执行前必须经过 Alaric 本地权限引擎。
- session snapshot 默认写入 `.alaric/snapshots/latest.json`，该目录必须保持 Git ignored。
- snapshot/revert 相关报告不保存真实 API key、token、cookie、Bearer value、密码、private value、diff 正文、文件内容或完整 stdout/stderr。
