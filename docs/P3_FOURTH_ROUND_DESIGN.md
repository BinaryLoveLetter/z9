# P3 第四轮执行设计

## 目标

P3 前三轮已经完成外部 trigger 本地闭环、审计导出、runner 契约、local runner 灰度接管、任务级 diff 证据、交付前摘要和失败 trigger 重试。第四轮不直接默认启用高风险路径，也不接入真实云端执行，先把“是否可以扩大使用面”的证据补齐。

第四轮重点处理三类问题：

- local runner 已有显式 smoke，但还缺少面向扩大灰度的预检清单、回退判定和更稳定的验收记录。
- cloud runner 目前仍是 stub，继续接入真实云端前需要明确配置契约、不可用原因和本地 dry-run 预览。
- release 前验收材料分散在 RC 矩阵、用户手册和进度记录里，需要收束成当前阶段可重复执行的最小验收入口。

## 执行原则

1. 默认不扩大风险：`local_runner_enabled` 仍默认关闭；cloud runner 仍不执行真实远端任务。
2. 先验收再切换：任何默认行为变更必须先有本地 smoke、审计包、失败回退和 release checklist 证据。
3. 配置只存元信息：文档和测试只记录环境变量名、开关名、状态和脱敏摘要，不记录真实凭据。
4. 复用现有入口：优先复用 Settings、Run Details、audit export、release checklist 和 runner contract，不新造平行系统。

## PV03-P3-11 Local Runner 扩大灰度前验收

### 范围

把 local runner 从“显式 smoke 可用”推进到“是否能扩大默认使用面有证据可判定”。本批仍不默认启用，只补齐预检、失败回退和验收记录。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-11A | local runner preflight checklist | release checklist 或独立后端检查能验证 local runner 关键前置条件：settings 开关、runner plan、环境包版本、工作目录和 validation 策略 | `go test -count=1 ./internal/app ./internal/release -run "Test.*LocalRunner|Test.*Checklist"` |
| PV03-P3-11B | local runner fallback reason audit | local runner 不可用或回退 legacy harness 时，Run Details 和 audit export 都能看到明确回退原因 | `go test -count=1 ./internal/app -run "Test(WebAuditExport|WebStart.*LocalRunner)"` |
| PV03-P3-11C | local runner release note | 已完成第一版：[`LOCAL_RUNNER_RELEASE_NOTE.md`](LOCAL_RUNNER_RELEASE_NOTE.md) 记录当前 local runner 扩大灰度的准入条件、暂不默认启用原因和手动 smoke 步骤 | `git diff --check` |

### 暂不做

- 不把 `local_runner_enabled` 默认改成 true。
- 不移除 legacy harness。
- 不把 local runner 切换做成高可见的一键生产入口。

## PV03-P3-12 Cloud Runner 配置契约预览

### 范围

cloud runner 继续保持 stub，但把后续真实接入需要的配置、不可用原因和 dry-run 预览先固定下来，避免后续靠猜接口推进。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-12A | cloud runner config schema | 已完成第一版：定义 secret-free `cloud_runner` 配置契约和环境变量名，只包含 provider、endpoint、workspace template、timeout、network policy、required env names 等元信息 | `go test -count=1 ./internal/config ./internal/runner` |
| PV03-P3-12B | cloud runner dry-run plan | 已完成第一版：capability plan 会在不执行远端任务的前提下生成 cloud runner dry-run 预览，包含缺失配置、权限状态、`remote_write=false` 和下一步动作 | `go test -count=1 ./internal/app ./internal/runner -run "Test.*Cloud"` |
| PV03-P3-12C | cloud unavailable audit | cloud runner 不可用原因进入 capability plan、Run Details 和 audit export，保持脱敏 | `go test -count=1 ./internal/app -run "Test(BuildWebCapabilityPlan|WebAuditExport)"` |

### 暂不做

- 不连接真实 cloud provider。
- 不上传代码、审计包、diff、shell 输出或凭据。
- 不引入队列、账号同步或团队后台。

## PV03-P3-13 Release 前最小验收入口

### 范围

把当前阶段真正需要复跑的发布前检查收束成一个最小入口，避免用户在多个历史文档之间来回找。

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-13A | release preflight current checklist | 已完成第一版：[`RELEASE_PREFLIGHT_CURRENT.md`](RELEASE_PREFLIGHT_CURRENT.md) 列出当前阶段推荐复跑的最小命令、Web smoke、local runner smoke 和敏感扫描 | `git diff --check` |
| PV03-P3-13B | release checklist API 对齐 | 已完成第一版：后端默认定义和 `/api/release/checklist` GET 测试均覆盖当前最小验收入口中的关键 release checklist 项，避免文档写了但 API 没有对应检查 | `go test -count=1 ./internal/release ./internal/app -run "Test.*(Release|Checklist|Preflight|LocalRunner)"` |
| PV03-P3-13C | 用户验收手册索引修正 | 已完成第一版：`USER_TEST_GUIDE.md` 开头标出当前推荐验收路径，优先指向 [`RELEASE_PREFLIGHT_CURRENT.md`](RELEASE_PREFLIGHT_CURRENT.md)，不要求用户读完整历史 | `git diff --check` |

### 暂不做

- 不创建 release tag。
- 不 push、发布二进制或创建 PR。
- 不要求真实 Provider 凭据才能完成基础验收。

## 推荐执行顺序

1. 先做 `PV03-P3-11A`：先把 local runner 扩大灰度前的检查项固化。
2. 再做 `PV03-P3-11B-C`：补齐回退原因审计和人工 smoke 文档。
3. 然后做 `PV03-P3-13A-C`：收束 release 前验收入口。
4. 最后做 `PV03-P3-12A-C`：在不接远端的前提下固定 cloud runner 配置契约。

## 第一轮建议切片

`PV03-P3-11A-C`、`PV03-P3-13A-C` 和 `PV03-P3-12A-B` 已完成。下一轮建议做 `PV03-P3-12C cloud unavailable audit`，让 cloud runner 不可用原因进入 capability plan、Run Details 和 audit export。
