# P3 第五轮执行设计

## 目标

P3 前四轮已经完成外部 trigger 本地闭环、审计导出、runner 契约、local runner 灰度证据、任务级 diff、交付摘要、失败 trigger 重试、release 前最小验收入口，以及 cloud runner 的 secret-free 配置契约和 dry-run 审计。第五轮不直接接入真实云端执行，也不把 local runner 默认打开，而是把“下一步是否能扩大能力边界”的证据继续前移。

第五轮重点处理三类问题：

- release 前最小验收已经有文档和 checklist，但缺少一份更聚合的本地 preflight 结果摘要，用户仍需要自己拼读多项检查。
- cloud runner 已有配置契约、dry-run 预览和审计字段，但还缺少真实接入前必须满足的门禁矩阵和 provider adapter 边界设计。
- P3 多轮计划文档数量增加，需要一个当前计划入口说明哪些轮次已完成、哪些只能作为历史依据、下一批从哪里开始。

## 执行原则

1. 不默认扩大执行面：`local_runner_enabled` 仍默认关闭；cloud runner 仍不执行真实远端任务。
2. 不连接真实 cloud provider：第五轮只做门禁、摘要、设计和本地 dry-run 证据，不上传代码、diff、审计包、shell 输出或凭据。
3. 只记录安全元信息：文档和测试只记录开关名、环境变量名、状态、脱敏原因和本地命令，不记录真实 API key、token、cookie、Bearer value 或环境变量值。
4. 复用现有入口：优先复用 release checklist、Run Details、audit export、Settings、Health 和文档索引，不新增平行入口。
5. 小切片可验证：每个任务都必须能用本地命令、只读 API 或文档 diff 检查验证。

## PV03-P3-14 Release Preflight 汇总

### 范围

把现有 release checklist、Web smoke、local runner preflight、audit export 和敏感扫描要求汇总成更易复盘的本地结果摘要。目标不是自动发布，而是让用户能快速判断“现在是否值得进入人工验收或发版前复跑”。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-14A | release preflight summary schema | 已完成第一版：定义 release preflight summary 的只读 schema，覆盖 checklist 状态、关键失败项、local runner 状态、cloud runner 状态、敏感扫描状态和 recommended next action | `go test -count=1 ./internal/app ./internal/release -run "Test.*Preflight|Test.*Release"` |
| PV03-P3-14B | Health/Release API 汇总输出 | 已完成第一版：现有 `/api/release/checklist` GET、同步 POST 和异步 job 响应都会返回 preflight summary，不新增高可见入口 | `go test -count=1 ./internal/app -run "Test.*(Health|Release|Preflight)"` |
| PV03-P3-14C | release preflight 文档对齐 | 已完成第一版：当前最小验收文档说明 preflight summary 字段含义、失败处理和哪些结果不阻塞基础验收 | `git diff --check` |

### 暂不做

- 不创建 release tag。
- 不 push、不发布二进制、不创建 PR。
- 不把 summary 作为自动发布开关。

## PV03-P3-15 Cloud Runner 接入前门禁

### 范围

cloud runner 继续保持 dry-run/stub。第五轮只把真实接入前的 adapter 边界、门禁矩阵和安全拒绝条件写清楚，避免后续靠猜接口或直接上传仓库推进。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-15A | cloud runner readiness gate | 已完成第一版：本地只读 gate 能基于 `cloud_runner` 配置、required env name 存在性、network policy、workspace template 和 `remote_write=false` 给出 ready/blocked/skipped 判断 | `go test -count=1 ./internal/config ./internal/app -run "Test.*Cloud.*(Ready|Gate|Runner)|TestCloudRunnerReadiness"` |
| PV03-P3-15B | cloud adapter contract design | 已完成第一版：新增 [`CLOUD_RUNNER_ADAPTER_CONTRACT.md`](CLOUD_RUNNER_ADAPTER_CONTRACT.md)，定义 provider adapter 最小接口、输入输出、错误分类、审计字段和严禁上传的内容；不实现真实 provider 调用 | `git diff --check` |
| PV03-P3-15C | cloud blocked audit hardening | 已完成第一版：当 gate blocked 时，Run Details 数据源 final report 和 audit export 会保留 `readiness_gate=blocked`、脱敏 `blocked_reasons` 和下一步动作 | `go test -count=1 ./internal/app -run "Test.*Cloud.*Audit|TestWebAuditExport|TestWebFinalReportIncludesCloudRunner"` |

### 暂不做

- 不连接真实 cloud provider。
- 不传输代码、完整 diff、完整 shell 输出、审计包或凭据。
- 不引入远端队列、账号同步、团队后台或 billing。

## PV03-P3-16 当前计划入口收敛

### 范围

P3 已经有多轮设计文档。第五轮需要减少用户找入口的成本，让当前计划入口明确说明：前四轮已经完成，第五轮从哪一项开始，历史文档只作为证据和背景。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-16A | docs index current P3 entry | 已完成第一版：`docs/INDEX.md` 把第五轮标为当前 P3 入口，前四轮移动到已完成计划并标注已收口 | `git diff --check` |
| PV03-P3-16B | unified backlog next step | 已完成第一版：`POST_V0_3_OPTIMIZATION_PLAN.md` 下一步建议指向第五轮第一个可执行实现切片，避免继续指向已完成第四轮 | `git diff --check` |
| PV03-P3-16C | progress snapshot cleanup | 已完成第一版：`DEV_PROGRESS.md` 当前状态记录 P3 第五轮入口收敛完成，剩余编号项和下一步建议已更新 | `git diff --check` |

### 暂不做

- 不删除历史计划文档。
- 不重排完整文档体系。
- 不把历史归档当成本轮工程任务。

## 推荐执行顺序

1. 先做 `PV03-P3-16A-C`：把当前入口收拢，避免后续继续从已完成第四轮分叉。
2. 再做 `PV03-P3-14A-C`：让发布前验收结果能被更快复盘。
3. 最后做 `PV03-P3-15A-C`：在真实 cloud runner 接入前补齐更严格的本地门禁和审计边界。

## 第一轮建议切片

`PV03-P3-16A-C`、`PV03-P3-14A-C` 和 `PV03-P3-15A-C` 已完成。P3 第五轮编号项已全部收口；下一轮建议先复盘剩余长期方向，再决定是否进入 P3 第六轮设计。
