# 阶段三：Outcome / Rubric 质量闭环 — 详细执行计划

## 现有基础审计

| 组件 | 状态 | 文件 |
|------|------|------|
| `goal.Goal` 结构体 (ID/Description/Status/Accounting/Steps) | ✅ 已有 | [goal.go:L121-L135](file:///d:/AI/github氛围编程/z9/internal/goal/goal.go#L121-L135) |
| `goal.Snapshot` (序列化视图) | ✅ 已有 | [goal.go:L138-L147](file:///d:/AI/github氛围编程/z9/internal/goal/goal.go#L138-L147) |
| `goal.GoalManager` (CRUD+生命周期) | ✅ 已有 | [goal.go:L437-L532](file:///d:/AI/github氛围编程/z9/internal/goal/goal.go#L437-L532) |
| `goal.Orchestrator` (事件+调度) | ✅ 已有 | [goal.go:L601-L674](file:///d:/AI/github氛围编程/z9/internal/goal/goal.go#L601-L674) |
| `goal.Scheduler` (队列+运行) | ✅ 已有 | [goal.go:L680-L998](file:///d:/AI/github氛围编程/z9/internal/goal/goal.go#L680-L998) |
| `goals` DB 表 (17 列) | ✅ 已有 | [db.go:L133-L152](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L133-L152) |
| `SaveGoal/GetGoal/ListGoals` DB 方法 | ✅ 已有 | [db.go:L376-L490](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L376-L490) |
| `GoalInfo/GoalStepInfo` 命令层视图 | ✅ 已有 | [commands.go:L155-L181](file:///d:/AI/github氛围编程/z9/internal/commands/commands.go#L155-L181) |
| Web `/api/goal/step` + `/api/goal/scheduler` | ✅ 已有 | [web.go:L381-L382](file:///d:/AI/github氛围编程/z9/internal/app/web.go#L381-L382) |
| Inspector Goal 面板 | ✅ 已有 | web.go HTML/JS |

## 缺失 Gap（5 项）

### Gap 1: Goal 类型扩展 — outcome/rubric/max_iterations
**现状**: Goal 只有 Description，无验收标准、评分规则、迭代上限。
**动作**:
- `goal.go`: Goal 新增字段 `OutcomeDescription string`、`Rubric []RubricItem`、`MaxIterations int`、`IterationCount int`、`EvaluationResult *EvaluationResult`
- `goal.go`: 新增 `RubricItem` 结构体 (Criterion/Weight/PassThreshold)
- `goal.go`: 新增 `EvaluationResult` 结构体 (Score/Passed/Gaps/SuggestedActions/EvaluatedAt)
- `goal.go`: Snapshot 同步扩展
- `goal.go`: 新增 `SetOutcome`/`Evaluate` 方法

### Gap 2: DB 表迁移 + 持久化
**现状**: goals 表无 outcome/rubric/evaluation 列。
**动作**:
- `db.go`: ensureColumn 添加 `outcome_description TEXT`、`rubric_json TEXT`、`max_iterations INTEGER DEFAULT 0`、`iteration_count INTEGER DEFAULT 0`、`evaluation_json TEXT`
- `db.go`: SaveGoal 写入新列
- `db.go`: scanGoalRecord 读取新列
- `db.go`: 新增 `SaveEvaluation(goalID, result)` 方法

### Gap 3: Evaluator 评估器
**现状**: 无独立评估逻辑。
**动作**:
- `goal/evaluator.go`: 新增 `Evaluator` 结构体
- `Evaluate(ctx, goal, harness) (*EvaluationResult, error)` — 读取当前结果、测试、diff，输出评分
- `CheckRubric(result, rubric) []Gap` — 逐项检查评分规则
- `ShouldIterate(goal) bool` — 判断是否需要下一轮迭代
- 评估器不直接调用 LLM，而是基于规则检查（测试通过率、文件变更覆盖、步骤完成率等）

### Gap 4: Web API — Outcome 设置 + 评估触发
**现状**: 无 outcome 相关 API。
**动作**:
- `web.go`: POST `/api/goal/outcome` — 设置验收标准 (goal_id, outcome_description, rubric, max_iterations)
- `web.go`: POST `/api/goal/evaluate` — 触发评估 (goal_id)
- `web.go`: GET `/api/goal/evaluate?goal_id=` — 获取最新评估结果
- `commands.go`: CommandServices 新增 `GoalSetOutcome`/`GoalEvaluate` 函数字段

### Gap 5: Web 前端 Outcome 面板
**现状**: Goal 面板只显示步骤进度，无验收标准和评估结果。
**动作**:
- Goal 面板新增 "验收标准" 区域 (outcome_description + rubric 列表)
- 评估结果区域 (评分/通过/缺口/建议)
- "设置验收标准" 按钮 → 弹出表单
- "立即评估" 按钮 → 触发评估
- 迭代计数器 (iteration_count / max_iterations)

---

## 执行计划

| Step | 内容 | 文件 | 依赖 |
|------|------|------|------|
| Step 1 | Goal 类型扩展 + RubricItem + EvaluationResult | goal.go | 无 |
| Step 2 | DB 表迁移 + SaveGoal/scanGoalRecord 扩展 | db.go | Step1 |
| Step 3 | Evaluator 评估器 | goal/evaluator.go | Step1 |
| Step 4 | Web API + CommandServices 扩展 | web.go + commands.go | Step2+3 |
| Step 5 | Web 前端 Outcome 面板 | web.go HTML/CSS/JS | Step4 |
| Step 6 | 测试 | goal_test.go + db_test.go | Step3 |
| Step 7 | 全量验证 + Git 提交 | ALL | ALL |

---

## 执行结果 — 全部完成 ✅ (2026-05-13)

| Step | 内容 | 状态 |
|------|------|------|
| Step 1 | Goal 类型扩展 + RubricItem + EvaluationResult | ✅ |
| Step 2 | DB 表迁移 + SaveGoal/scanGoalRecord 扩展 | ✅ |
| Step 3 | Evaluator 评估器 (goal/evaluator.go) | ✅ |
| Step 4 | Web API + CommandServices 扩展 | ✅ |
| Step 5 | Web 前端 Outcome 面板 | ✅ |
| Step 6 | 测试 (6 条新增) | ✅ |
| Step 7 | 全量验证 + Git 提交 | ✅ |

### 新增/修改文件
| 文件 | 变更 |
|------|------|
| `internal/goal/goal.go` | 新增 RubricItem/Gap/EvaluationResult + SetOutcome/SetEvaluation/ShouldIterate |
| `internal/goal/evaluator.go` | 新增 — 基于规则的评估器 |
| `internal/goal/goal_test.go` | 6 条新增测试 |
| `internal/db/db.go` | 5 列迁移 + SaveGoal/scanGoalRecord 扩展 + 序列化辅助 |
| `internal/commands/commands.go` | GoalSetOutcome/GoalEvaluate 函数字段 |
| `internal/app/app.go` | 绑定 GoalSetOutcome/GoalEvaluate 实现 |
| `internal/app/web.go` | 2 个 API + 前端 Outcome 面板 (HTML/CSS/JS) |

### 验证结果
- `go build ./...` — ✅
- `go vet ./...` — ✅ zero warnings
- `go test ./...` — ✅ 15/15 PASS (含 6 新增 Evaluator/Outcome 测试)