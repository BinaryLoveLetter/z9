# P3 第四十二轮执行设计

## 目标

第四十一轮已经把验证证据收敛为 `validation_evidence` artifact。下一阶段不继续扩大任务执行能力，也不默认启用 local runner，而是补齐发布前验收的另一个实际痛点：**release preflight 可复跑性**。

本轮定义 `PV03-P3-53A-D Release preflight rerun plan`。目标是在现有 release preflight summary 基础上，给出一份稳定、脱敏、可展示的 rerun plan，让用户能快速判断：

1. 当前最小发布验收还缺哪些必需项。
2. 哪些失败项必须先修复再复跑。
3. 哪些 optional smoke 失败只需要人工复核，不阻断 required preflight。
4. 下一次应该优先复跑哪些 check。

## 作用

- 降低发布前复跑成本：用户不必手工从 checklist 状态、failed 列表、local runner、cloud runner 和 secret scan 中拼下一步。
- 提高状态解释一致性：GET、同步 POST、异步 job 启动和 job 轮询返回的 preflight 都应给出同一套 rerun 建议。
- 避免 optional 误判为阻断：`frontend-ui-smoke`、`local-runner-smoke` 等 optional 项失败时，应明确“需要复核但不阻断 required preflight”。
- 保持 no remote write：本轮只生成本地摘要和建议，不连接 cloud provider，不上传代码，不创建远端资源。
- 保护敏感信息：只导出 check id、title、status、required、reason、action 等白名单字段，不保存完整命令输出、日志或真实凭据。

## 当前依据

- `internal/app/web_release_preflight.go` 已有 `overall_status`、`checklist_status`、`required_status`、`failed`、`local_runner`、`cloud_runner`、`secret_scan` 和 `recommended_next_action`。
- `/api/release/checklist` GET、同步 POST、异步 job 启动和 job 轮询响应都会返回 `preflight` summary。
- 前端 Health/Release 面板已经展示 preflight 摘要，并有 pending、running、blocked、secret failed、cloud blocked 等解释性文案。
- optional release action 已存在，并且测试已覆盖 optional failure 不阻断 required preflight。
- 当前缺少结构化 rerun 建议，用户仍需要自己判断下一次应该点哪些 check。

## 执行原则

1. read-only：rerun plan 只做建议，不自动触发 release check。
2. required first：必需项失败或缺失时，优先建议 required checks；optional 项只能进入 review 建议。
3. bounded output：每个建议项必须限制数量和文本长度。
4. compatible：不破坏现有 preflight 字段和前端展示，新增字段必须可选。
5. no secrets：不记录完整 stdout/stderr、真实 API key、token、cookie、Bearer value、密码或 private value。

## PV03-P3-53 Release preflight rerun plan

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-53A | Rerun plan contract | 已完成。定义 `preflight.rerun_plan` schema，包含 status、priority_order、items、review_items 和 next_action | `go test -count=1 ./internal/app -run "TestWebReleasePreflight"` |
| PV03-P3-53B | Backend summary generation | 已完成。`webReleasePreflightSummaryFromChecklist` 基于 required missing/failed、secret scan、cloud blocked 和 optional failures 生成稳定 rerun plan | `go test -count=1 ./internal/app -run "TestWebReleasePreflight|TestHandleReleaseChecklist"` |
| PV03-P3-53C | Release UI and smoke compatibility | 已完成。Health/Release preflight 区展示 rerun plan；optional failure 明确显示为 review，不改变 required 阻断规则 | `npm run lint`、`npm run build`、`npm run smoke:release-optional` |
| PV03-P3-53D | Docs and progress closeout | 已完成。更新统一 backlog、文档索引、release preflight 文档和进度记录，记录第四十二轮完成状态与验证结果 | `git diff --check` |

## 建议实现切片

### 53A：契约

`rerun_plan` 建议字段：

- `status`：`blocked`、`review`、`ready`、`running`。
- `priority_order`：固定顺序，例如 `required_failed`、`required_missing`、`secret_scan`、`cloud_runner`、`optional_review`。
- `items`：真正建议复跑或先修复的项目，只包含 `id`、`title`、`required`、`status`、`reason`、`action`。
- `review_items`：optional failure、local runner skipped、cloud blocked 等需要人工判断但不一定阻断 required preflight 的项目。
- `next_action`：面向用户的一句话建议。

### 53B：后端生成

- required failed：优先 action 为“修复后复跑该 check”。
- required pending/missing：action 为“运行 release checklist 或最小 required checks”。
- secret scan failed：必须进入 blocked item。
- cloud runner blocked：如果 required 已通过，进入 review 或 blocked 需要沿用现有 preflight 语义；不改变当前 overall 判断前先明确测试。
- optional failed：进入 `review_items`，不改变 `required_status`。

### 53C：前端消费

- Release 面板中在 preflight summary 下方展示 rerun plan，文字克制，优先显示 `next_action` 和前 3 个 item。
- optional review items 单独分组，避免用户误以为 required preflight 已失败。
- 空字段保持现有 UI 可用，不显示空卡片。

## 覆盖边界

- 覆盖：rerun plan schema、后端聚合、前端展示、optional failure 解释、文档说明和 smoke。
- 不覆盖：自动执行复跑、真实发布、真实 cloud provider、默认启用 local runner、把 optional smoke 改成 required。
- 不改变：release checklist 定义、required/optional 规则、cloud runner no-upload 边界、secret scan 安全约束。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "TestWebReleasePreflight|TestHandleReleaseChecklist"` 已通过。
- 前端检查：`npm run lint`、`npm run build` 已通过。
- 前端 smoke：`npm run smoke:release-optional` 已通过。
- 基础检查：`git diff --check` 作为最终收口检查执行。
- 敏感信息扫描：扫描新增代码、fixture 和文档，确认未写入真实 API key、token、cookie、Bearer value、密码或 private value。

## 收口预期

`PV03-P3-53A-D` 已完成。release preflight 不只告诉用户“当前状态是什么”，还会告诉用户“下一次应该复跑什么、为什么复跑、哪些 optional 只需要复核”。这能提升发布前验收的可复现性，但不自动执行检查、不扩大权限、不写远端。
