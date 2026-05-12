# 阶段一：Session Event Log 基座 — 详细执行计划

## 现有基础审计（已实现部分）

| 组件 | 状态 | 文件 |
|------|------|------|
| `session_events` 表 | ✅ 已有 | [db.go:L95-104](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L95-L104) |
| 8 种 `SessionEventType` 常量 | ✅ 已有 | [types.go:L319-330](file:///d:/AI/github氛围编程/z9/internal/types/types.go#L319-L330) |
| `SessionEvent` / `SessionEventFilter` 类型 | ✅ 已有 | [types.go:L334-345](file:///d:/AI/github氛围编程/z9/internal/types/types.go#L334-L345) |
| `AppendSessionEvent` (position 自增) | ✅ 已有 | [db.go:L554-605](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L554-L605) |
| `ListSessionEvents` (thread/type 过滤) | ✅ 已有 | [db.go:L608-649](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L608-L649) |
| `LatestSessionEvent` | ✅ 已有 | [db.go:L651-663](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L651-L663) |
| `SessionEventRecorder` 接口 | ✅ 已有 | [harness.go:L60-61](file:///d:/AI/github氛围编程/z9/internal/harness/harness.go#L60-L61) |
| 8 个事件写入点 (user/agent/tool_use/tool_result/status/context/usage/error) | ✅ 已有 | [harness.go:L203,393,545,587,219,457,711,237](file:///d:/AI/github氛围编程/z9/internal/harness/harness.go#L203) |
| `sanitizeEventString` (credential/bearer/sk redact) | ✅ 已有 | [harness.go:L1087-1098](file:///d:/AI/github氛围编程/z9/internal/harness/harness.go#L1087-L1098) |
| 路由注册 `/api/session/events` | ✅ 已有 | [web.go:L376](file:///d:/AI/github氛围编程/z9/internal/app/web.go#L376) |
| `TestRunPersistsSessionEvents` | ✅ 已有 | [harness_test.go:L102](file:///d:/AI/github氛围编程/z9/internal/harness/harness_test.go#L102) |
| `TestSessionEventsRedactSecrets` | ✅ 已有 | [harness_test.go:L150](file:///d:/AI/github氛围编程/z9/internal/harness/harness_test.go#L150) |

## 待实现 Gap（5 项）— 全部已完成 ✅

### Gap 1: `ReadEventsFrom` DB 方法 ✅
**位置**: [db.go](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L668-L689)
**动作**: 新增 `ReadEventsFrom(sessionID string, afterPosition int64, limit int) ([]types.SessionEvent, error)`
- 语义：读取 position > afterPosition 的事件，ORDER BY position ASC，用于增量轮询
- limit 默认 50，上限 200

### Gap 2: `handleSessionEvents` Web Handler ✅
**位置**: [web.go](file:///d:/AI/github氛围编程/z9/internal/app/web.go#L546-L595)
**动作**: 实现 `func (s *webServer) handleSessionEvents(w, r)`
- GET 方法，从 `?session_id=` 和 `?after=` 读取参数，调用 `ReadEventsFrom`，返回 JSON
- 响应结构：`{"events": [...], "latest_position": N}`

### Gap 3: `processed_at` 字段 ✅
**位置**: [db.go](file:///d:/AI/github氛围编程/z9/internal/db/db.go#L149-L151) + [types.go](file:///d:/AI/github氛围编程/z9/internal/types/types.go#L341)
**动作**:
- 表迁移添加 `processed_at INTEGER` 列（`ensureColumn` 模式）
- `SessionEvent` 结构体添加 `ProcessedAt *time.Time`
- 所有事件 SELECT 查询增加 `COALESCE(processed_at, 0)` 列
- `scanSessionEvent` 增加 processedAt 扫描和解析

### Gap 4: 事件顺序 / Position 单调性测试 ✅
**位置**: [db_test.go](file:///d:/AI/github氛围编程/z9/internal/db/db_test.go#L311-L441)
- `TestSessionEventPositionMonotonic`: 连续写入 50 个事件，验证 position 严格递增
- `TestReadEventsFromIncremental`: 写入 30 个事件后分 3 次增量读取，验证无遗漏无重复
- `TestSessionEventThreadIsolation`: 3 个不同 thread_id 的事件各自隔离，全局 position 唯一

### Gap 5: 前端 Event Timeline 展示 ✅
**位置**: [web.go](file:///d:/AI/github氛围编程/z9/internal/app/web.go) JS/CSS/HTML 部分
- Inspector 新增 "事件" 标签按钮
- `data-panel="events"` 面板含事件时间线
- JS 每 3 秒轮询 `/api/session/events?session_id={sid}&after={lastPos}`
- 8 种事件类型颜色区分：用户消息（蓝）、Agent 消息（绿）、工具调用（橙）、工具结果（灰）、错误（红）、状态（灰）、上下文（紫）、用量（灰）
- 会话切换/新建时自动重置时间线
- CSS `.evt-timeline` / `.evt-row` / `.evt-dot` / `.evt-body` 样式

---

## 执行计划 — 全部完成 ✅ (2026-05-13)

| Step | 内容 | 状态 |
|------|------|------|
| Step 1 | `ReadEventsFrom` DB 方法 + `processed_at` 字段 (db.go + types.go) | ✅ |
| Step 2 | `handleSessionEvents` Web Handler (web.go) | ✅ |
| Step 3 | `processed_at` 迁移 (db.go) | ✅ |
| Step 4 | 事件顺序 / Position 单调性测试 (db_test.go) | ✅ |
| Step 5 | 前端 Event Timeline 渲染 (web.go JS/CSS/HTML) | ✅ |
| Step 6 | 编译 + 测试 + 进度更新 + Git 提交 | ✅ |

### 验证结果
- `go build ./...` — ✅ exit code 0
- `go vet ./...` — ✅ zero warnings
- `go test ./...` — ✅ 17/17 packages PASS (含 3 条新增测试)