# 多 Agent 并行能力差距补齐方案

## 一、现状分析

### 已有能力 ✅

| 组件 | 文件 | 状态 |
|------|------|------|
| Worktree 隔离 | `internal/worktree/worktree.go` | ✅ 完整 |
| 并行执行器 | `internal/agent/orchestrator.go` | ✅ 完整 |
| Agent 注册表 | `internal/agent/registry.go` | ✅ 完整 |
| 治理策略 | `internal/agent/governance.go` | ✅ 完整 |
| 结果聚合 | `internal/agent/orchestrator.go:BuildRunSummary` | ✅ 完整 |

### 差距分析 ❌

| 能力 | Claude Code | Alaric 现状 | 差距程度 |
|------|-------------|-------------|----------|
| **并行任务提交 UI** | ✅ 直接在对话中提交 | ❌ 无 UI 入口 | 🔴 高 |
| **实时进度展示** | ✅ 每个 agent 独立进度条 | ⚠️ 只有最终结果 | 🔴 高 |
| **任务依赖分析** | ✅ 自动检测依赖关系 | ❌ 无依赖分析 | 🟡 中 |
| **冲突检测** | ✅ 检测文件冲突 | ❌ 依赖 worktree 隔离 | 🟡 中 |
| **智能调度** | ✅ 拓扑排序优化执行 | ❌ 简单并行 | 🟡 中 |
| **结果合并** | ✅ 自动合并 diff | ⚠️ 手动合并 | 🟡 中 |
| **错误恢复** | ✅ 单任务失败不影响其他 | ✅ 已有 | ✅ 无 |

---

## 二、目标

**最终目标**：达到 Claude Code 90% 的多 Agent 并行能力

**验收标准**：
1. 用户可以在前端提交 2-5 个并行任务
2. 实时显示每个任务的进度和状态
3. 自动检测任务依赖，优化执行顺序
4. 检测文件冲突，提示用户决策
5. 任务完成后自动合并结果

---

## 三、技术架构

### 3.1 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                     Frontend (React)                        │
├─────────────────────────────────────────────────────────────┤
│  ParallelTaskPanel.tsx                                      │
│  ├── TaskInput: 用户输入多个任务                             │
│  ├── TaskList: 显示任务列表和状态                            │
│  ├── ProgressTracker: 实时进度追踪                          │
│  └── ConflictResolver: 冲突解决 UI                          │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                     API Layer                               │
├─────────────────────────────────────────────────────────────┤
│  POST /api/agent/run-parallel                               │
│  GET  /api/agent/parallel/:id/status                        │
│  POST /api/agent/parallel/:id/merge                         │
│  POST /api/agent/parallel/:id/resolve-conflict              │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                   Backend (Go)                              │
├─────────────────────────────────────────────────────────────┤
│  ParallelScheduler (新增)                                   │
│  ├── TaskAnalyzer: 分析任务依赖                             │
│  ├── ConflictDetector: 检测文件冲突                         │
│  ├── ExecutionPlanner: 生成执行计划                         │
│  └── ResultMerger: 合并结果                                 │
│                                                             │
│  Orchestrator (增强)                                        │
│  ├── 支持并行任务队列                                       │
│  ├── 实时状态推送 (SSE)                                     │
│  └── 单任务失败隔离                                         │
│                                                             │
│  WorktreeManager (已有)                                     │
│  └── 每个任务独立 worktree                                  │
└─────────────────────────────────────────────────────────────┘
```

### 3.2 数据流

```
用户提交任务
    │
    ▼
TaskAnalyzer 分析依赖
    │
    ▼
ConflictDetector 检测冲突
    │
    ▼
ExecutionPlanner 生成执行计划
    │
    ▼
┌─────────┬─────────┬─────────┐
│ Task 1  │ Task 2  │ Task 3  │  ← 并行执行（无冲突）
└─────────┴─────────┴─────────┘
    │         │         │
    ▼         ▼         ▼
  Worktree 1/2/3 隔离执行
    │         │         │
    ▼         ▼         ▼
  Result 1  Result 2  Result 3
    │         │         │
    └─────────┴─────────┘
              │
              ▼
        ResultMerger 合并
              │
              ▼
        返回最终结果
```

---

## 四、实现阶段

### 阶段 1：前端并行任务 UI（3-5 天）

**目标**：用户可以提交和查看并行任务

**任务清单**：

#### 1.1 前端组件开发

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `ParallelTaskPanel.tsx` | 主面板组件 | 1 天 |
| `TaskInput.tsx` | 任务输入组件（支持批量） | 0.5 天 |
| `TaskCard.tsx` | 单个任务卡片 | 0.5 天 |
| `ProgressTracker.tsx` | 进度追踪组件 | 0.5 天 |
| `ConflictResolver.tsx` | 冲突解决 UI | 0.5 天 |

#### 1.2 后端 API 开发

| 端点 | 功能 | 工作量 |
|------|------|--------|
| `POST /api/agent/run-parallel` | 提交并行任务 | 0.5 天 |
| `GET /api/agent/parallel/:id/status` | 查询任务状态 | 0.5 天 |
| `POST /api/agent/parallel/:id/merge` | 合并结果 | 0.5 天 |

#### 1.3 状态推送

| 功能 | 实现方式 | 工作量 |
|------|----------|--------|
| 实时进度 | SSE (Server-Sent Events) | 0.5 天 |

**阶段 1 产出**：
- 用户可以输入多个任务
- 点击"并行执行"按钮提交
- 实时看到每个任务的进度
- 任务完成后可以查看结果

---

### 阶段 2：智能依赖分析（1 周）

**目标**：自动分析任务依赖，优化执行顺序

**任务清单**：

#### 2.1 任务解析器

```go
// internal/agent/task_analyzer.go
type TaskAnalyzer struct {
    llmClient LLMClient
}

type TaskDependency struct {
    TaskID      string
    Prompt      string
    Files       []string  // 涉及的文件
    DependsOn   []string  // 依赖的任务 ID
    Priority    int       // 优先级
}

func (a *TaskAnalyzer) Analyze(tasks []string) ([]TaskDependency, error) {
    // 1. 使用 LLM 分析每个任务涉及的文件
    // 2. 检测任务间的依赖关系
    // 3. 返回依赖图
}
```

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `internal/agent/task_analyzer.go` | 任务解析器 | 2 天 |
| `internal/agent/dependency_graph.go` | 依赖图构建 | 1 天 |
| `internal/agent/execution_planner.go` | 执行计划生成 | 1 天 |

#### 2.2 拓扑排序算法

```go
// internal/agent/scheduler.go
type ExecutionPlan struct {
    Batches [][]TaskDependency  // 批次内并行，批次间串行
}

func (p *ExecutionPlan) Optimize(deps []TaskDependency) {
    // 1. 构建有向无环图 (DAG)
    // 2. 拓扑排序
    // 3. 分组并行任务
    // 4. 生成执行批次
}
```

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `internal/agent/dag.go` | DAG 实现 | 1 天 |
| `internal/agent/topological_sort.go` | 拓扑排序 | 1 天 |

**阶段 2 产出**：
- 自动分析任务涉及的文件
- 检测任务依赖关系
- 生成最优执行计划（最大化并行度）

---

### 阶段 3：冲突检测与解决（3-5 天）

**目标**：检测文件冲突，提示用户决策

**任务清单**：

#### 3.1 冲突检测器

```go
// internal/agent/conflict_detector.go
type Conflict struct {
    File      string
    Tasks     []string  // 冲突的任务
    Type      ConflictType  // modify-modify, modify-delete, etc.
}

type ConflictDetector struct{}

func (d *ConflictDetector) Detect(tasks []TaskDependency) []Conflict {
    // 1. 分析每个任务涉及的文件
    // 2. 检测多个任务修改同一文件
    // 3. 返回冲突列表
}
```

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `internal/agent/conflict_detector.go` | 冲突检测 | 1 天 |
| `internal/agent/conflict_resolver.go` | 冲突解决策略 | 1 天 |

#### 3.2 前端冲突 UI

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `ConflictList.tsx` | 冲突列表展示 | 0.5 天 |
| `ConflictDetail.tsx` | 冲突详情展示 | 0.5 天 |
| `ConflictAction.tsx` | 冲突解决操作 | 0.5 天 |

**阶段 3 产出**：
- 检测多个任务修改同一文件的情况
- 前端展示冲突列表
- 用户可以选择：跳过、强制执行、手动合并

---

### 阶段 4：结果合并优化（3-5 天）

**目标**：自动合并多个任务的结果

**任务清单**：

#### 4.1 Diff 合并器

```go
// internal/agent/result_merger.go
type ResultMerger struct {
    worktreeMgr *worktree.Manager
}

type MergeResult struct {
    Success     bool
    Conflicts   []MergeConflict
    MergedDiff  string
}

func (m *ResultMerger) Merge(taskResults []TaskResult) (*MergeResult, error) {
    // 1. 收集所有任务的 diff
    // 2. 检测 diff 间的冲突
    // 3. 尝试自动合并
    // 4. 返回合并结果
}
```

| 文件 | 功能 | 工作量 |
|------|------|--------|
| `internal/agent/result_merger.go` | 结果合并器 | 2 天 |
| `internal/agent/diff_merger.go` | Diff 合并算法 | 1 天 |

#### 4.2 合并策略

| 策略 | 说明 | 实现难度 |
|------|------|----------|
| 自动合并 | 无冲突时自动合并 | 低 |
| 交互合并 | 有冲突时提示用户 | 中 |
| 分支合并 | 创建合并分支，用户手动合并 | 低 |

**阶段 4 产出**：
- 自动收集所有任务的 diff
- 检测 diff 间的冲突
- 提供多种合并策略

---

### 阶段 5：集成测试与优化（3-5 天）

**目标**：确保功能稳定可靠

**任务清单**：

#### 5.1 单元测试

| 文件 | 测试内容 | 测试用例数 |
|------|----------|------------|
| `task_analyzer_test.go` | 任务解析 | 10+ |
| `dependency_graph_test.go` | 依赖图构建 | 8+ |
| `conflict_detector_test.go` | 冲突检测 | 10+ |
| `result_merger_test.go` | 结果合并 | 8+ |
| `scheduler_test.go` | 调度器 | 6+ |

#### 5.2 集成测试

| 测试场景 | 验证点 |
|----------|--------|
| 无冲突并行 | 3 个任务并行执行，全部成功 |
| 有冲突串行 | 2 个任务修改同一文件，串行执行 |
| 部分失败 | 1 个任务失败，其他成功 |
| 依赖任务 | Task B 依赖 Task A，正确串行 |
| 大量任务 | 10+ 任务，性能测试 |

#### 5.3 性能优化

| 优化点 | 目标 |
|--------|------|
| 任务启动延迟 | < 100ms |
| 状态推送延迟 | < 500ms |
| 内存占用 | 每个 agent < 100MB |
| 并发数控制 | 支持 2-10 个并行 |

**阶段 5 产出**：
- 完整的测试覆盖
- 性能基准测试
- Bug 修复和优化

---

## 五、详细任务清单

### 阶段 1：前端并行任务 UI（5 天）

```
Day 1:
├── 创建 ParallelTaskPanel.tsx 主框架
├── 创建 TaskInput.tsx 任务输入组件
└── 创建 TaskCard.tsx 任务卡片组件

Day 2:
├── 创建 ProgressTracker.tsx 进度追踪
├── 实现 SSE 实时状态推送
└── 后端：POST /api/agent/run-parallel

Day 3:
├── 后端：GET /api/agent/parallel/:id/status
├── 后端：SSE 状态推送端点
└── 集成前后端

Day 4:
├── 创建 ConflictResolver.tsx 冲突 UI
├── 后端：POST /api/agent/parallel/:id/merge
└── 测试并行任务流程

Day 5:
├── Bug 修复
├── UI 优化
└── 文档更新
```

### 阶段 2：智能依赖分析（5 天）

```
Day 1:
├── 创建 task_analyzer.go
├── 实现 LLM 任务解析
└── 单元测试

Day 2:
├── 创建 dependency_graph.go
├── 实现依赖图构建
└── 单元测试

Day 3:
├── 创建 dag.go
├── 实现 DAG 数据结构
└── 单元测试

Day 4:
├── 创建 topological_sort.go
├── 实现拓扑排序算法
└── 单元测试

Day 5:
├── 创建 execution_planner.go
├── 集成所有组件
└── 集成测试
```

### 阶段 3：冲突检测与解决（4 天）

```
Day 1:
├── 创建 conflict_detector.go
├── 实现文件级冲突检测
└── 单元测试

Day 2:
├── 创建 conflict_resolver.go
├── 实现冲突解决策略
└── 单元测试

Day 3:
├── 创建 ConflictList.tsx
├── 创建 ConflictDetail.tsx
└── 创建 ConflictAction.tsx

Day 4:
├── 集成前后端
├── 测试冲突流程
└── Bug 修复
```

### 阶段 4：结果合并优化（4 天）

```
Day 1:
├── 创建 result_merger.go
├── 实现 Diff 收集
└── 单元测试

Day 2:
├── 创建 diff_merger.go
├── 实现 Diff 合并算法
└── 单元测试

Day 3:
├── 实现自动合并策略
├── 实现交互合并策略
└── 单元测试

Day 4:
├── 集成测试
├── 性能优化
└── 文档更新
```

### 阶段 5：集成测试与优化（4 天）

```
Day 1:
├── 编写单元测试
├── 编写集成测试
└── 测试覆盖率达到 80%

Day 2:
├── 性能基准测试
├── 内存泄漏检测
└── 并发压力测试

Day 3:
├── Bug 修复
├── 性能优化
└── 代码重构

Day 4:
├── 文档更新
├── 用户指南
└── 最终验收
```

---

## 六、验收标准

### 功能验收

| 场景 | 验收标准 | 测试方法 |
|------|----------|----------|
| 无冲突并行 | 3 个任务并行执行，全部成功 | 手动测试 + 自动化测试 |
| 有冲突串行 | 2 个任务修改同一文件，提示冲突 | 手动测试 |
| 部分失败 | 1 个任务失败，其他成功，结果可用 | 手动测试 |
| 依赖任务 | Task B 依赖 Task A，正确串行 | 自动化测试 |
| 实时进度 | 每个任务状态实时更新 | 手动测试 |
| 结果合并 | 多个任务结果正确合并 | 自动化测试 |

### 性能验收

| 指标 | 目标 | 测试方法 |
|------|------|----------|
| 任务启动延迟 | < 100ms | 基准测试 |
| 状态推送延迟 | < 500ms | 基准测试 |
| 内存占用 | 每个 agent < 100MB | 内存分析 |
| 并发数 | 支持 2-10 个 | 压力测试 |

### 代码质量验收

| 指标 | 目标 | 测试方法 |
|------|------|----------|
| 测试覆盖率 | > 80% | go test -cover |
| Lint 错误 | 0 | golangci-lint |
| TypeScript 错误 | 0 | tsc --noEmit |
| 前端测试 | 全部通过 | npm test |

---

## 七、风险与缓解

### 技术风险

| 风险 | 可能性 | 影响 | 缓解措施 |
|------|--------|------|----------|
| LLM API 并发限制 | 高 | 高 | 实现请求队列 + 重试 |
| 内存占用过高 | 中 | 中 | 限制并发数 + 及时清理 |
| 冲突检测误报 | 中 | 低 | 提供手动覆盖选项 |
| 合并失败 | 低 | 高 | 保留原始分支，支持回滚 |

### 进度风险

| 风险 | 可能性 | 影响 | 缓解措施 |
|------|--------|------|----------|
| 需求变更 | 中 | 中 | 分阶段交付，及时调整 |
| 技术难点 | 中 | 中 | 预留 buffer 时间 |
| 测试不足 | 低 | 高 | 强制测试覆盖率 |

---

## 八、时间估算

| 阶段 | 工作量 | 开始时间 | 结束时间 |
|------|--------|----------|----------|
| 阶段 1：前端 UI | 5 天 | Day 1 | Day 5 |
| 阶段 2：依赖分析 | 5 天 | Day 6 | Day 10 |
| 阶段 3：冲突检测 | 4 天 | Day 11 | Day 14 |
| 阶段 4：结果合并 | 4 天 | Day 15 | Day 18 |
| 阶段 5：测试优化 | 4 天 | Day 19 | Day 22 |
| **总计** | **22 天** | | |

**建议**：
- 每个阶段完成后提交一次
- 每个阶段进行代码审查
- 保持与用户的沟通，及时调整

---

## 九、后续优化

### 短期优化（1-2 月）

1. **智能任务拆分**：LLM 自动将大任务拆分为小任务
2. **优先级调度**：支持任务优先级
3. **资源限制**：限制每个任务的 token 消耗

### 中期优化（3-6 月）

1. **分布式执行**：支持多机器并行
2. **缓存优化**：缓存常见任务的结果
3. **学习优化**：根据历史数据优化调度策略

### 长期优化（6-12 月）

1. **自适应调度**：根据任务复杂度自动调整并发数
2. **预测性调度**：预测任务执行时间，优化调度
3. **协作优化**：多个 agent 协作完成复杂任务

---

## 十、总结

本方案通过 5 个阶段，22 个工作日，补齐 Alaric 和 Claude Code 在多 Agent 并行能力上的差距。

**核心价值**：
1. ✅ 提升开发效率（并行执行）
2. ✅ 降低出错风险（worktree 隔离）
3. ✅ 改善用户体验（实时进度）
4. ✅ 增强智能能力（依赖分析）

**验收标准**：
- 用户可以提交 2-5 个并行任务
- 实时显示每个任务的进度
- 自动检测依赖和冲突
- 任务完成后自动合并结果

**下一步**：开始阶段 1 的实现
