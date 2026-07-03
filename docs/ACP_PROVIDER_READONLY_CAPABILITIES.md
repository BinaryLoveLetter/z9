# ACP Provider 只读 Capabilities 草案

更新时间：2026-07-01

## 结论

Alaric 现在只能定义 **只读 capability draft**，不能宣称已经是 ACP-compliant Agent。

原因是 ACP v1 的 baseline Agent 需要支持 `session/new`、`session/prompt`、`session/cancel` 和 `session/update`。Alaric 已有相近的 Web API 和事件流，当前 `cmd/alaric-acp` 只完成 stdio skeleton、`initialize`、adapter-local `session/new` 非执行登记、只读 `session/list` adapter-local 元数据、outbound `session/update` plan / tool status / usage / session info / tool result summary / redacted agent message / content mapping summary notification 脱敏构造器、`session/cancel` notification 的本地状态标记，以及 `session/prompt` 非执行 `refusal` / `cancelled` stopReason 响应。ACP-08 第一阶段已完成 `docs/ACP_PROMPT_EXECUTION_DESIGN.md`，ACP-08B 已完成非执行 pending response registry 和 cancel flush 骨架，ACP-08C 已完成非执行 permission bridge / tool boundary 分类与本地 deny 优先 probe，ACP-08D 已完成非执行 update emitter tool status / aggregate usage 骨架，ACP-08E 已完成非执行 audit sink 脱敏摘要骨架，ACP-08F 已完成非执行 local confirmation broker 状态骨架，ACP-08G 已完成非执行 session info / tool result summary update 骨架，ACP-08H 已完成非执行 `session/request_permission` pending request lifecycle 骨架，ACP-08I 已完成非执行 runner preflight readiness gate，ACP-08J 已完成非执行 agent message stream redaction，ACP-08K 已完成非执行 diff / terminal content mapping，ACP-08L 已完成非执行 cancel lifecycle bridge，ACP-08M 已完成非执行 model/tool runner connector preflight，ACP-08N 已完成非执行 client permission request/response wire skeleton，ACP-08O 已完成非执行 model/tool execution handoff dry-run skeleton，ACP-08P 已完成非执行 model runner contract fixture skeleton，ACP-08Q 已完成非执行 tool runner contract fixture skeleton，ACP-08R 已完成非执行 runner event stream fixture skeleton，ACP-08S 已完成非执行 stop reason mapping fixture skeleton，ACP-08T 已完成非执行 final response envelope fixture skeleton，ACP-08U 已完成非执行 runner execution dry-run coordinator skeleton，ACP-08V 已完成非执行 prompt runner activation gate skeleton，ACP-08W 已完成非执行 prompt runner activation audit trail skeleton，ACP-08X 已完成非执行 prompt runner activation kill-switch binding fixture，ACP-08Y 已完成非执行 prompt runner activation readiness matrix fixture，ACP-08Z 已完成非执行 prompt runner activation dry-run unlock policy fixture，ACP-15 已完成非执行 prompt runner activation implementation entry fixture；但还缺少真实 prompt turn、完整事件流、真实 model/tool runner、真实 run cancellation、真实 client permission request dispatch / response wait 和真实工具执行接入。

ACP-09 已完成非执行 `ACPSessionLoadResumeReadiness` fixture：只评估 `session/load` / `session/resume` 暴露前的 capability 声明、replay update、metadata restore、message body 泄露检查、resume 状态机、remote restore、MCP reconnect 和 additional directories 边界；`loadSession=false` 仍保持不变，`session/load` 与 `session/resume` request 仍返回 `Method not found`。

ACP-10 已完成非执行 `ACPRemoteTransportReadiness` fixture：只评估 Streamable HTTP/WebSocket、remote auth、no-upload policy、method allowlist、`_meta` 自定义能力、connection/session header、cookie affinity 和外部账号边界；不发布 `/acp` endpoint，不打开 network listener，不接受 remote client，不保存 remote payload、connection token 或 auth secret。

ACP-11 已完成非执行 `ACPRemoteAuthPolicy` fixture：只评估 remote auth method 声明、auth 配置、initialize auth boundary、connection token boundary、session header boundary、cookie persistence policy、外部账号、no-upload policy、method allowlist 和 write method blocklist；不声明真实 auth method，不接受 remote client，不保存 remote auth payload、cookie、connection token 或 authentication secret。

ACP-12 已完成非执行 `ACPRemoteAuthWire` fixture：只评估 remote auth challenge/response wire 的 authMethods、method id、challenge id、response id、connection/session scope、错误分类、脱敏、no-store policy、method allowlist 和外部账号边界；不发送 challenge，不等待或接受 response，不保存 challenge/response payload、cookie、connection token 或 authentication secret。

ACP-13 已完成非执行 `ACPRemoteTransportStreamRouting` fixture：只评估 connection stream、session stream、`Acp-Connection-Id`、`Acp-Session-Id`、POST accepted routing、initialize response routing、SSE accept、HTTP/2 multiplex、cookie affinity、reconnect、no replay policy、stream close、method allowlist 和外部账号边界；不发布 endpoint，不监听网络，不打开 connection/session stream，不升级 WebSocket，不服务 SSE，不 replay message，不保存 stream payload、cookie、connection token 或 authentication secret。

ACP-14 已完成非执行 `ACPRemoteTransportEndpointPublicationGate` fixture：只评估发布 `/acp` endpoint 前的 remote transport readiness、remote auth policy、remote auth wire、stream routing、publication switch、endpoint identity、loopback、TLS、listen address、auth、method allowlist、no-upload、audit summary 和外部账号边界；不发布 endpoint URL，不绑定 network address，不启动 HTTP/WebSocket server，不接受 remote client，不保存 request/response payload、cookie、connection token、authentication secret 或 audit input。

ACP-15 已完成非执行 `ACPPromptRunnerActivationImplementationEntry` fixture：只评估真实 `session/prompt` runner 激活实现前的 runner execution dry-run、activation gate fail-closed、activation audit、kill-switch binding、readiness matrix、dry-run unlock policy fail-closed、remote endpoint closed、implementation switch、rollback switch、rollback plan、local-only boundary、operator confirmation、no-store policy、test gate 和 runner/start/handoff/event/dispatch/publication/storage 禁用边界；默认 `readiness=activation_implementation_entry_blocked`，ready-case 为 `activation_implementation_entry_ready`，但仍不启动 runner、不传递控制权、不调用模型或工具、不保存 implementation entry payload。

本阶段 Web 侧只做映射草案；`GET /api/acp/capabilities` 不实现 JSON-RPC server handshake，也不代表真实 ACP transport。

## RAC-11 复核状态

截至 2026-07-03，本文件仍只描述 Alaric 的只读 capability draft。RAC-01 到 RAC-10 已补 stdio skeleton、只读 Web endpoint、导出脚本、Snapshot / Revert 展示面和本地门禁，但这些都不改变结论：Alaric 不能声明 ACP-compliant Agent，不能声明 baseline `session/prompt`，不能发布 remote ACP endpoint，也不能把 `_meta` 草案当作正式 initialize response。

## 官方依据

- [ACP v1 Initialization](https://agentclientprotocol.com/protocol/v1/initialization)：`initialize` 用于协商 `protocolVersion`、client/agent capabilities 和 implementation info。
- [ACP v1 Session Setup](https://agentclientprotocol.com/protocol/v1/session-setup)：创建或加载 session 前必须完成初始化；`loadSession` 需要先在 initialize response 中声明。
- [ACP v1 Session List](https://agentclientprotocol.com/protocol/v1/session-list)：`session/list` 需要通过 `sessionCapabilities.list` 明确声明，且只是发现机制，不执行恢复。
- [ACP v1 Extensibility](https://agentclientprotocol.com/protocol/v1/extensibility)：自定义能力应放在 `_meta`，自定义 method 必须以下划线开头。

## 只读能力映射

| ACP 字段或能力 | Alaric 当前来源 | 第一版建议 |
| --- | --- | --- |
| `protocolVersion` | ACP v1 当前稳定主版本 | 固定草案值 `1` |
| `agentInfo.name` | 本地产品名 | `alaric` |
| `agentInfo.title` | 本地 UI 名称 | `Alaric Local Assistant` |
| `loadSession` | `session restore`、`recovery_summary.latest_session` | 先不声明，设为 `false` 或省略；ACP-09 只保留非执行 readiness fixture |
| `promptCapabilities.image` | Web composer 图片输入、`/api/status.vision` | 先不声明，等 ACP prompt adapter 支持图片块后再开 |
| `promptCapabilities.audio` | 暂无 ACP audio prompt adapter | 不声明 |
| `promptCapabilities.embeddedContext` | MCP resources / workspace context 尚未完整映射 | 不声明 |
| `mcpCapabilities.http` | `/api/status.mcp` | 先不声明，避免外部客户端注入 MCP server |
| `mcpCapabilities.sse` | `/api/status.mcp` | 不声明；SSE transport 已有弃用风险 |
| `sessionCapabilities.list` | `internal/acp` adapter-local session registry；Web 侧 `GET /api/sessions` 仍未映射 | stdio adapter 已声明 `{}`；Web draft 不声明真实 ACP handshake |
| `sessionCapabilities.delete` | `DELETE /api/session` | 不声明，删除是破坏性历史操作 |
| `sessionCapabilities.additionalDirectories` | effective working dir、workspace tree | 不声明，先保持单 working dir |
| `_meta.alaric.local.capabilitiesEndpoint` | `GET /api/acp/capabilities` | 候选 custom metadata |
| `_meta.alaric.local.statusEndpoint` | `GET /api/status` | 候选 custom metadata |
| `_meta.alaric.local.sessionSnapshotEndpoint` | `GET /api/session/snapshot` | 候选 custom metadata |
| `_meta.alaric.local.revertPlan` | `docs/SESSION_SNAPSHOT_REVERT_PLAN.md` | `available=false` |

## 候选 initialize response

以下 JSON 只能作为内部草案，不可直接对外作为真实 ACP server response：

```json
{
  "protocolVersion": 1,
  "agentCapabilities": {
    "_meta": {
      "alaric.local": {
        "mode": "read_only_draft",
        "capabilitiesEndpoint": "/api/acp/capabilities",
        "statusEndpoint": "/api/status",
        "sessionSnapshotEndpoint": "/api/session/snapshot",
        "revertPlanAvailable": false,
        "storesDiffContent": false,
        "storesFileContent": false,
        "storesAuditInput": false,
        "remoteWrite": false,
        "destructiveRestore": false
      }
    }
  },
  "agentInfo": {
    "name": "alaric",
    "title": "Alaric Local Assistant",
    "version": "local"
  },
  "authMethods": []
}
```

## 不可声明的能力

在 Web 只读 draft 和外部公开能力中，不声明：

- `session/new`
- `session/prompt`
- `session/cancel`
- `session/update`
- `session/load`
- `session/resume`
- `session/list`
- `session/delete`
- `fs/*`
- `terminal/*`
- 任意 remote write 能力

这些能力即使 Alaric 内部有相近 Web API，也不能直接等价，因为 ACP 需要 JSON-RPC request/response、session-scoped update、取消语义和客户端能力协商。`cmd/alaric-acp` 的 `session/new` 只是本地 adapter-local session 登记；`session/list` 只列出当前 stdio 进程内 adapter-local metadata，不读取数据库、不支持 load/delete；ACP-09 的 `session/load` / `session/resume` 只做 readiness 评估，不声明 capability、不注册 method、不 replay conversation、不连接 MCP server、不恢复远端状态；ACP-10 的 remote transport 只做 readiness 评估，不发布 HTTP/WebSocket endpoint、不监听、不接受 remote client、不保存 remote payload 或 token；ACP-11 的 remote auth policy 只做 readiness 评估，不声明真实 auth method、不发送 challenge、不接受 remote client、不保存 cookie/token/header；ACP-12 的 remote auth wire 只做 readiness 评估，不 dispatch challenge、不 wait response、不 accept response、不保存 challenge/response payload；ACP-13 的 remote transport stream routing 只做 readiness 评估，不打开 connection/session stream、不升级 WebSocket、不服务 SSE、不 replay message、不保存 stream payload；ACP-14 的 endpoint publication gate 只做 readiness 评估，不发布 endpoint URL、不绑定地址、不启动 HTTP/WebSocket server、不接受 remote client、不保存 request/response payload；ACP-15 的 prompt runner activation implementation entry 只做真实 runner 激活实现前的 fail-closed 门禁评估，不调用 runner、不传递控制权、不保存 payload；`session/update` 目前也只是内部构造 agent-to-client plan notification；`session/cancel` 目前只标记本地 session cancelled，不中断真实 run；`session/prompt` 目前只返回非执行 `refusal` 或 `cancelled`，不调用模型、工具或文件写入。

## 当前实现

- `GET /api/acp/capabilities?session_id=<id>`
- `scripts/export-acp-readonly-capabilities.ps1`
- `scripts/run-local-workflow.ps1 -Name acp-readonly-capabilities`
- `cmd/alaric-acp` / `internal/acp`：stdio JSON-RPC skeleton，支持 `initialize`、非执行 `session/new`、只读 `session/list` adapter-local metadata、outbound-only `session/update` plan / tool status / usage / session info / tool result summary / redacted agent message / content mapping summary notification 构造器、notification-only `session/cancel` 本地状态标记、非执行 `session/prompt` run registry / pending response / permission boundary / runner preflight / runner connector preflight / execution handoff dry-run / model runner contract fixture / tool runner contract fixture / runner event stream fixture / stop reason mapping fixture / final response envelope fixture / runner execution dry-run coordinator / prompt runner activation gate / prompt runner activation audit trail / prompt runner activation kill-switch binding / prompt runner activation readiness matrix / prompt runner activation dry-run unlock policy / prompt runner activation implementation entry / session load/resume readiness / remote transport readiness / remote auth policy / remote auth wire / remote transport stream routing / remote transport endpoint publication gate / request permission lifecycle / permission wire skeleton / message redaction / content mapping / update emitter / audit sink / confirmation broker boundary / stopReason 响应
- `docs/ACP_PROMPT_EXECUTION_DESIGN.md`：真实 `session/prompt` 前置链路设计，覆盖 `permission.Engine`、tool boundary、audit、`session/request_permission`、`session/update` stream、cancel pending response、本地 confirmation、StopReason 和 no-upload/no remote write；不改变当前 capability draft 的不可用声明

后端 Web 接口只输出 draft，不接受 JSON-RPC request，不实现 ACP handshake。响应中的 `compliantAgent` 固定为 `false`，baseline method 和危险 optional method 固定为不可用；stdio adapter 的 `session/list`、非执行 `session/prompt` 与非执行 `ACPUpdateEmitter` 不改变 Web draft 的不可用声明。`statusMapping` 和 `snapshotMapping` 只保留 availability、计数和 key 数，不透传完整 status、完整 snapshot 或敏感正文。

导出脚本在本地 Web 可用时优先读取 `GET /api/acp/capabilities`；旧 Web 构建没有该 endpoint 时，退回本机 loopback `/api/status` 和 `/api/session/snapshot` 生成 ignored 的 `.alaric/acp/capabilities-draft.json`。本地 Web 未启动时写 `skipped/server_unavailable`，但仍输出不兼容声明和 unavailable 映射。

## 后续实现顺序

后续按 `docs/ACP_EXECUTION_PLAN.md` 和 `docs/ACP_ADAPTER_ADR.md` 推进。ACP-15 完成后，下一步优先做 ACP-16：真实 runner adapter no-op activation harness；只读 revert plan 稳定前，不设计 remote restore；ACP skeleton 已完成后，仍必须逐项设计 baseline method，不能一次性开放执行型能力。

## 安全边界

- 只读 draft 不读取文件内容、不读取私有配置、不上传数据。
- 所有输出只写 Git ignored 路径。
- 不把 `/api/status` 中的完整诊断、日志或完整命令输出转发给外部客户端。
- `_meta` 只放 Alaric 自有命名空间，例如 `alaric.local`。
- 未实现的能力必须省略或显式标记 unavailable，不能用 optimistic capability。
