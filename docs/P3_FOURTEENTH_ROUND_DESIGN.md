# P3 第十四轮执行设计

## 目标

P3 第十三轮已经完成 `frontend-ui-smoke` 的 release checklist 可选接入。继续推进前，当前文档入口存在两个维护问题：

- `docs/POST_V0_3_OPTIMIZATION_PLAN.md` 的 P1 表格仍像待办列表，但 `PV03-P1-01` 到 `PV03-P1-05` 已有第一版闭环。
- `docs/P3_LONG_TERM_REVIEW.md` 仍停留在第六轮候选阶段，但实际 P3 已推进到第十三轮。

第十四轮选择 **计划入口和长期复盘对齐**。本轮不做新产品功能，不改默认执行路径，不引入真实 provider 或远端写入。目标是让当前计划入口准确反映已完成事项、真实剩余风险和下一步候选方向，避免继续基于过期 backlog 重复施工。

## 当前依据

- `DEV_PROGRESS.md` 已记录 `PV03-P1-01` 到 `PV03-P1-05` 均已有第一版闭环。
- `internal/app/app_test.go`、`internal/app/web_start_test.go`、`internal/db/db_test.go` 当前均已不存在，测试已按领域拆分。
- P3 第六轮到第十三轮已经分别完成 preflight UI、cloud handshake、audit 可读性、browser smoke、旧 Sidebar 清理和前端 UI smoke 可选 checklist 接入。

## 执行原则

1. state-first：先修正计划状态，再决定新功能切片。
2. evidence-backed：只把已在提交记录、进度记录或源码中能确认的内容标为完成。
3. no-rewrite：不重排全部历史文档，不删除历史依据，只修正当前入口和长期复盘。
4. Chinese-docs：提交到仓库的新文档除专业术语外使用中文。
5. minimal-verification：文档改动至少运行 `git diff --check` 和敏感信息扫描。

## PV03-P3-25 计划入口和长期复盘对齐

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-25A | backlog state reconciliation | 统一 backlog 准确标记 P1/P2/P3 已完成状态，并把下一步指向第十四轮 | `git diff --check` |
| PV03-P3-25B | long-term review refresh | 更新长期方向复盘到第十三轮后状态，列出仍真实存在的长期风险和候选方向 | `git diff --check` |
| PV03-P3-25C | docs index alignment | 文档索引把第十四轮设为当前入口，把第十三轮移入已完成计划 | `git diff --check` |
| PV03-P3-25D | progress closeout | 更新 `DEV_PROGRESS.md`，记录第十四轮收口和下一步建议 | `git diff --check` |

## 暂不做

- 不新增真实 cloud runner provider。
- 不默认启用 local runner。
- 不把前端 UI smoke 升级为 required release checklist。
- 不一次性归档或重排所有旧计划文档。
- 不把历史文档中的旧状态全部改写；历史文档保留历史语境。

## 推荐执行顺序

1. `PV03-P3-25A`：先修正统一 backlog 的当前状态。
2. `PV03-P3-25B`：刷新长期方向复盘。
3. `PV03-P3-25C`：对齐文档索引。
4. `PV03-P3-25D`：更新进度并收口。

## 第一轮建议切片

下一步做 `PV03-P3-25A backlog state reconciliation`。这一步只更新当前计划入口，不改代码，用来消除 P1/P3 状态与真实仓库状态不一致的问题。
