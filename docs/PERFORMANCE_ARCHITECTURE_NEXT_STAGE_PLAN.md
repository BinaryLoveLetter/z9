# 性能与架构稳定性下一阶段方案

## 背景

P3 第五十三轮已经收口，继续围绕规则、权限和 release checklist 做小步补丁的边际收益变低。下一阶段应把重心切到三件事：

- 性能：真实使用时启动、加载、搜索、会话、任务执行是否足够快。
- 好用：常用路径是否顺手，失败后是否容易继续。
- 架构稳定：核心模块是否能长期演进，不被外部 provider、UI 烟测或大文件场景拖垮。

## 当前基线

### 已验证

- `go test -count=1 ./internal/harness ./internal/runner ./internal/db ./internal/agent ./internal/app` 已通过。
- `go test -run '^$' -bench . -benchmem ./internal/benchmark ./internal/patch` 已通过。
- `.\scripts\perf-baseline.ps1` 已作为性能基线复跑入口。
- 默认核心稳定性测试已经不再依赖真实 provider key；真实 provider E2E 需要显式设置 `ALARIC_RUN_REAL_PROVIDER_E2E=1`。

### 观察到的性能信号

- 工作区 1000 文件读取约 1.4ms/op，当前没有明显阻塞。
- 单文件大文本搜索约 0.8ms/op，但每次读取约 3MB，后续大仓库搜索应避免重复整文件读入。
- 会话创建约 0.15ms/op，消息写入约 1.4ms/op，DB 基础能力可接受。
- patch 大文件 apply 约 0.34ms/op，核心 patch 算法当前不是瓶颈。
- token 估算和 compaction summary 都在微秒级，适合继续作为轻量本地路径。

## 阶段状态

状态：第一轮已完成。A1 到 A5 已经形成性能基线、工作区体验、会话事件压力、真实浏览器交互和架构边界复核的可复跑入口。后续不再继续扩写本计划，新的产品验收主线见 [`REAL_TASK_E2E_NEXT_STAGE_PLAN.md`](REAL_TASK_E2E_NEXT_STAGE_PLAN.md)。

## 下一阶段任务

### A1：性能基线仪表盘

作用：把“快不快”从感觉变成可比较的数字。每次优化或重构后，都能看出是否变快、变慢或只是心理安慰。

状态：已完成第一版，当前基线见 `docs/PERFORMANCE_BASELINE_CURRENT.md`。

范围：

- 新增稳定 benchmark 记录入口，覆盖 workspace tree、workspace search、message persist、session list、patch apply、compaction summary。
- 输出当前机器上的基线摘要，并记录关键指标和风险点。
- 把 benchmark 命令写入发布前候选检查，但不作为强制阻塞项，避免不同机器硬件导致误判。

验收：

- 本地能一条命令跑出 benchmark 数据。
- 文档记录 baseline、运行环境和建议阈值。

### A2：大仓库工作区体验优化

作用：用户打开项目、浏览文件、搜索内容时，不能因为仓库稍大就卡住。这个是“好不好用”的第一感知点。

状态：已完成第一轮。已补真实 workspace tree/search handler benchmark，并完成 tree 懒加载参数、search 混合扫描第一版和 workspace lazy tree 浏览器 smoke。

范围：

- 审查 `/api/workspace/tree`、`/api/workspace/search`、`/api/workspace/file` 的路径、排序、limit 和内存分配。
- 给大目录、超大文件、二进制文件、隐藏目录和常见依赖目录建立性能用例。
- 对重复扫描做轻量缓存或索引策略设计，优先保持简单可撤回。

验收：

- 1000 到 10000 文件场景有明确耗时数据。
- 大文件搜索不出现明显内存浪费。
- UI 能稳定展示 partial result，不让用户误以为卡死。

### A3：会话与事件存储压力测试

作用：智能体是否像样，很大一部分取决于长期会话、历史恢复和 Run Details 是否稳定。这里要验证它不是只在小样本下好看。

状态：已完成第一轮。已完成 DB 层压力基线、消息计数优化和前端 Run Details 聚合压力 smoke。

范围：

- 构造多会话、多消息、多事件、多 agent thread 的 DB 压力 fixture。
- 测 session list、message load、event load、search、run details 聚合的耗时和内存。
- 检查索引是否够用，必要时补迁移和回归测试。

验收：

- 大量历史数据下列表和详情仍能在可接受时间内返回。
- 慢查询有明确定位，不靠猜。

### A4：前端真实交互流畅度验收

作用：后端快不代表用户觉得快。Monaco、文件树、Run Details、Release/Health 面板都需要看浏览器侧实际是否卡顿。

状态：已完成第一轮。`smoke:interaction-performance` 已覆盖桌面和窄屏 viewport，并纳入 `scripts/regression-preflight.ps1`。

范围：

- 用 Playwright 记录关键操作耗时：首次加载、切换面板、打开 README、展开文件树、打开 Run Details、执行基础 smoke。
- 捕获 console error、request failure 和明显长任务信号。
- 先做测量，不急着重写 UI。

验收：

- 形成一份本地可复跑的交互性能 smoke。
- 至少覆盖一个桌面 viewport 和一个较窄 viewport。

### A5：架构边界稳定性复核

作用：避免继续堆功能后，核心模块边界变糊，最后所有东西都互相调用、很难改。

状态：已完成第一轮。已新增架构边界测试和 `docs/ARCHITECTURE_BOUNDARY_REVIEW.md`，当前未发现核心包直接反向依赖 `internal/app`。

范围：

- 复核 `internal/app`、`internal/harness`、`internal/runner`、`internal/db`、`internal/provider`、`frontend/src/components/inspector` 的依赖方向。
- 标出仍然偏大的文件、跨层调用和容易导致循环依赖的位置。
- 只做必要的小切分；不为了“看起来干净”做大重构。

验收：

- 输出架构风险清单和优先级。
- 每个风险都有“现在修”或“暂缓”的理由。

## 建议执行顺序

1. A1 已完成第一版，把性能基线固定下来。
2. A2 已完成第一轮，工作区浏览和搜索已有真实 smoke 与基线。
3. A3 已完成第一轮，会话、事件和 Run Details 聚合已有压力 smoke。
4. A4 已完成第一轮，浏览器真实操作已覆盖桌面和窄屏 viewport。
5. A5 已完成第一轮，架构边界复核和测试入口已固定。

下一步转入真实任务端到端验收，见 [`REAL_TASK_E2E_NEXT_STAGE_PLAN.md`](REAL_TASK_E2E_NEXT_STAGE_PLAN.md)。

## 不做什么

- 不继续新增 P3 规则类任务。
- 不在没有数据前重写前端或 DB。
- 不把真实 provider key 失败当作默认稳定性失败。
- 不为了追求架构漂亮而拆掉已经稳定的代码。
