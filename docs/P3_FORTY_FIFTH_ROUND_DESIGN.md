# P3 第四十五轮执行设计

## 目标

第四十四轮已经让 cloud runner dry-run package manifest 进入后端审计链路，final report、release preflight 和 audit export 都能复盘 `package_manifest_status=dry_run_only` 与 `package_manifest_no_upload=true`。下一阶段建议选择 **Cloud runner manifest review surface**。

本轮定义并完成 `PV03-P3-56A-D Cloud runner manifest review surface`。目标不是接入真实 cloud provider，也不是上传代码，而是让用户在 Run Details / Release preflight / audit export 下载链路中更直接地看到 dry-run manifest 摘要、拒绝原因和 no-upload 结论，降低“后端有证据但前端难复核”的成本。

## 作用

- 提高可见性：把 cloud runner manifest 的 no-upload、allowed / denied 计数、blocked reason 和 next action 放到用户复盘路径中。
- 降低误解风险：明确 dry-run manifest 只是审计预览，不代表已经创建远端包或可以远端执行。
- 复用现有证据链：继续使用 `cloud_runner.manifest`、release preflight、Run Details 和 audit export，不新增平行 API。
- 帮助后续决策：如果未来考虑 provider adapter，可先确认用户能理解 manifest 摘要和拒绝原因。
- 保持安全边界：不读取文件内容、不展示完整目录、不上传代码、不连接真实 provider。

## 当前依据

- `web_cloud_runner_manifest.go` 已生成 dry-run manifest 摘要。
- cloud runner audit map 已包含 `manifest`、`package_manifest_status` 和 `package_manifest_no_upload`。
- final report 和 audit export 已能携带 cloud runner manifest 摘要。
- Release preflight 已能展示 cloud runner 状态和 rerun plan。
- Run Details 已具备 validation evidence、timeline、diff、delivery summary 等复盘组件，可继续小范围扩展。

## 执行原则

1. no-upload：本轮不上传代码、不创建远端包、不调用真实 provider。
2. summary-only：前端只展示 manifest 摘要、计数、拒绝原因和 next action，不展示文件内容。
3. bounded UI：只扩展现有 Run Details / Release preflight 复盘区域，不新增独立大页面。
4. compatible：保持旧 audit export 和前端 fixture 兼容，缺少 manifest 时正常降级。
5. no secrets：fixture、文案和测试不得包含真实 API key、token、cookie、Bearer value、密码或 private value。

## PV03-P3-56 Cloud runner manifest review surface

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-56A | Run Details manifest summary | Run Details 能展示 cloud runner manifest status、no-upload、allowed / denied 计数和 next action | `npm run smoke:run-details` |
| PV03-P3-56B | Release preflight manifest review | Release preflight cloud runner 区域能展示 manifest dry-run 状态，blocked / review 文案明确不代表远端执行 | `npm run smoke:release-optional` |
| PV03-P3-56C | Audit export fixture compatibility | 扩展前端/后端脱敏 fixture，确认缺少 manifest 时正常降级，存在 manifest 时字段可消费 | `go test -count=1 ./internal/app -run "TestWebAuditExport|Test.*CloudRunner"`，`npm run smoke:run-details-data` |
| PV03-P3-56D | Docs and progress closeout | 更新统一 backlog、长期复盘、文档索引和进度记录，记录第四十五轮完成状态与安全边界 | `git diff --check` |

## 建议实现切片

### 56A：Run Details manifest summary

- 从 Run Details 数据聚合中读取 `final_report.cloud_runner.manifest.summary`。
- 展示 `status=dry_run_only`、`no_upload=true`、allowed / denied 文件计数、是否截断和 next action。
- 若只有 `package_manifest_status` 而无完整 `manifest`，展示轻量 fallback。
- 不展示文件内容，不展示完整目录树。

### 56B：Release preflight manifest review

- 在 Release preflight 的 cloud runner 区域补充 manifest 摘要。
- blocked / review 文案说明“当前只是 dry-run 预览，不会上传代码或远端执行”。
- 保持 required / optional release check 规则不变。

### 56C：fixture compatibility

- 扩展脱敏 fixture，覆盖 manifest 存在、manifest 缺失、denied files 为空、denied files 非空。
- 断言页面不出现测试哨兵值、完整命令输出或文件内容。
- 保持旧 Run Details smoke 和 release optional smoke 不白屏。

## 覆盖边界

- 覆盖：manifest 摘要展示、no-upload 文案、blocked / review 说明、fixture 和 smoke。
- 不覆盖：真实 provider adapter、真实上传、远端执行、远端日志、成本计费、队列调度、完整文件列表 UI。
- 不改变：cloud runner no-upload 策略、local runner 默认关闭策略、release checklist required/optional 规则。

## 验证计划

- 后端 focused tests：`go test -count=1 ./internal/app -run "TestWebAuditExport|Test.*CloudRunner"`
- 前端 smoke：`npm run smoke:run-details-data`、`npm run smoke:run-details`、`npm run smoke:release-optional`
- 基础检查：`git diff --check`
- 敏感信息扫描：扫描新增 fixture、代码和文档，确认未写入真实 API key、token、cookie、Bearer value、密码、private value、文件内容或完整命令输出。

## 收口预期

完成 `PV03-P3-56A-D` 后，cloud runner dry-run manifest 不只是后端审计字段，也能在主要用户复盘路径中被看懂。结论仍应保持：cloud runner 不接真实 provider、不上传代码、不执行远端写入；manifest 只是 provider adapter 接入前的审计预览。

## 2026-05-29 执行结果

- `PV03-P3-56A-D` 已完成：Run Details 和 Release preflight 已能展示 cloud runner dry-run manifest 摘要、no-upload 结论、allowed / denied 计数、denied reason 和 next action。
- Delivery summary 已能消费 `cloud_manifest_status`，让审计下载前的 Run Details 摘要也能看到 manifest 状态。
- 前端 fixture 已扩展 manifest 存在、denied files 非空和 no-upload 场景，不展示文件内容、真实凭据或完整命令输出。
- 验证已通过：`npm run smoke:run-details-data`、`npm run lint`、`npm run smoke:run-details`、`npm run smoke:release-optional`、`npm run build`、`go test -count=1 ./internal/app -run "TestWebAuditExport|Test.*CloudRunner"`。
