# P3 第五十三轮执行设计

## 目标

第五十二轮计划把 provider request envelope 的关键状态组合固化为 fixture matrix。再往后一阶段，仍不建议直接接真实 cloud provider，也不建议默认启用 local runner。第五十三轮建议从“云端能力继续前推”暂时转向“发布前健康复盘”，做 **Release health regression review matrix**。

本轮定义 `PV03-P3-64A-D Release health regression review matrix`。目标是把 release preflight、Run Details、audit export、local runner optional smoke、cloud runner no-upload 状态、secret scan 和 frontend smoke 的回归复盘关系整理成一张可执行矩阵，避免后续只看单个 smoke 通过，却漏掉交付前证据链断裂。

## 作用

- 降低发布前误判：把 required / optional / review 项的关系写清楚，避免 optional failure 被误当成发布阻断，也避免 required failure 被忽略。
- 统一复盘入口：让 DEV_PROGRESS、release preflight、Run Details 和 audit export 的验收结果能互相对应。
- 防止长期 P3 只推进 cloud runner：在真实 provider 风险继续受控前，补一轮发布健康度复盘，提升整体交付可信度。
- 继续保护凭据：release health matrix 只记录检查项、状态、原因和建议动作，不记录真实 API key、token、cookie、Bearer value、密码或 private value。

## 执行原则

1. review-matrix first：先定义矩阵和验收含义，不改 required/optional 规则。
2. no remote write：本轮不触发 GitHub 写入、不上传代码、不接真实 cloud provider。
3. evidence-linked：每个矩阵项都必须能对应到现有 release checklist、Run Details 或 audit export 证据。
4. compatibility-first：不破坏现有 release checklist schema、preflight summary、rerun plan 和 smoke runner。
5. operator-readable：矩阵要让不懂代码的用户能知道“现在能不能发布前复核、卡在哪里、下一步做什么”。

## PV03-P3-64 Release health regression review matrix

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-64A | Release health matrix schema | 已完成。定义 release health review matrix，覆盖 required checks、optional smokes、Run Details、audit export、secret scan、local runner 和 cloud runner review 状态 | `go test -count=1 ./internal/app -run "TestWebReleasePreflight"` |
| PV03-P3-64B | Preflight mapping design | 已完成。明确 required failure、optional failure、cloud runner review、local runner skipped、secret scan failed 的状态映射和 next action | 同上 |
| PV03-P3-64C | Evidence coverage plan | 已完成。列出每类状态应由哪些现有测试或 smoke 验证，避免新增平行入口 | `npm run smoke:release-optional` |
| PV03-P3-64D | Docs and progress closeout | 已完成。更新统一计划、长期复盘、索引和进度记录，说明本轮只是健康复盘设计，不改变执行策略 | `git diff --check`、敏感信息扫描 |

## 建议矩阵

| 区域 | 状态来源 | 需要回答的问题 | 阻断规则 |
|---|---|---|---|
| Required release checks | release checklist required runs | 必需检查是否全部通过 | failed / missing 阻断 |
| Optional release smokes | local runner smoke、frontend UI smoke | 可选 smoke 失败是否需要复核 | failed 进入 review，不阻断 required preflight |
| Secret scan | `secret-scan` | 是否发现疑似敏感信息 | failed 阻断 |
| Run Details | final report、validation evidence、diff summary | 单次运行证据是否可复盘 | missing evidence 进入 review 或 blocked |
| Audit export | audit export delivery summary | 是否能导出可交付审计摘要 | 缺 final report 或 raw secret 风险阻断 |
| Local runner | local runner preflight / gray matrix | 是否仍保持显式灰度、默认关闭 | skipped 进入 review，不默认阻断 |
| Cloud runner | no-upload handshake、envelope、fixture matrix | 是否仍保持 no-upload / no remote write | blocked / review 不代表可执行 |

## 明确不做

- 不把 optional smoke 升级为 required。
- 不默认启用 local runner。
- 不接真实 cloud provider。
- 不上传 workspace、diff、文件内容或 provider package。
- 不执行远端命令，不写远端状态，不创建远端任务。
- 不保存或展示真实 API key、token、cookie、Bearer value、密码、private value 或 env value。

## 验证计划

- `git diff --check`
- 敏感信息扫描：确认新增文档没有真实 API key、token、cookie、Bearer value、密码或 private value。
- 后续实现阶段再运行：
  - `go test -count=1 ./internal/app -run "TestWebReleasePreflight|TestWebAuditExport|TestWebCloudRunner"`
  - `npm run smoke:run-details-data`
  - `npm run lint`
  - `npm run smoke:release-optional`
  - `npm run build`

## 收口预期

完成后，项目会有一张发布健康度回归复盘矩阵。它不新增执行能力，但能让后续每次推进 cloud runner、local runner 或 Run Details 时，都清楚知道哪些发布前证据必须保持稳定，哪些失败只是 review，哪些失败必须阻断。

## 完成记录

`PV03-P3-64A-D` 已完成。后端 release preflight summary 新增 `release_health_matrix`，覆盖 required checks、optional smokes、secret scan、Run Details、audit export、local runner 和 cloud runner。前端 Release preflight 摘要新增“发布健康矩阵”展示，smoke fixture 覆盖 local runner review、cloud runner no-upload review 和 optional smoke review。

本轮未改变 required / optional 规则，未把 optional smoke 升级为 required，未默认启用 local runner，未接真实 cloud provider，未触发远端写入、上传、远端执行或真实审批提交。
