# 记忆系统改进 — 参考 Hermes Agent

> 2026-05-15

---

## #1: FTS5 全文搜索 — 跨会话历史记忆搜索

**现状**: 无跨会话搜索能力。

**目标**: 用户输入关键词 → 搜索所有历史会话 → 返回相关消息/记忆片段。

**实现**:

1. `internal/db/db.go`: 新增 FTS5 虚拟表
   ```sql
   CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(
     content, session_id UNINDEXED, role UNINDEXED,
     tokenize='unicode61', prefix='2,3'
   );
   ```
2. 新增触发器: INSERT/UPDATE/DELETE → 自动同步 FTS
3. `db.go`: 新增 `SearchMessages(query string, limit int) ([]SearchResult, error)` 方法
4. `web.go`: 新增 `GET /api/search?q=xxx` 端点
5. 前端: CommandCenter 输入时实时搜索记忆

**验证**: `go test ./internal/db/ -run TestSearchMessages`

**预估**: 1 天

---

## #2: 写入可靠性 — 重试 + jitter + WAL checkpoint

**现状**: 直接 `db.conn.Exec()` 无重试逻辑。

**目标**: SQLite 并发写入稳如磐石。

**实现**:

1. `db.go`: 新增 `executeWrite(query string, args ...any) error` 方法
   - `BEGIN IMMEDIATE` 事务包装
   - 随机 jitter 重试 (20-150ms, 最多 3 次)
   - 每 50 次写入触发 `PRAGMA wal_checkpoint(PASSIVE)`
2. 关键写入方法 (`SaveMessage`, `RecordUsage`, `AppendSessionEvent` 等) 改用 `executeWrite`

**验证**: `go test -count=5 ./internal/db/ -run TestConcurrent`

**预估**: 30 分钟

---

## #3: 加密内容字段 — sentinel prefix + JSON

**现状**: `ToolCall.Input`、复杂字段使用 `interface{}` 类型，SQLite 绑定受限。

**目标**: 统一复杂字段序列化方式。

**实现**:

1. `db.go`: 新增 `encodeField(v any) string` / `decodeField(s string) any`
   - Sentinel prefix `\x00json:` + `json.Marshal`
   - 兼容已存在的纯字符串字段
2. `SaveMessage`: `content` 字段使用 `encodeField`
3. `GetMessages`: `content` 字段使用 `decodeField`

**验证**: `go test ./internal/db/ -run TestEncodeDecode`

**预估**: 30 分钟

---

## #4: 会话标题自动生成

**现状**: 会话标题为 "Web 05-14 15:04" 格式，不可读。

**目标**: 首轮对话后 LLM 自动生成可读标题。

**实现**:

1. `harness.go`: 首轮完成后异步调用 LLM 生成标题
   - Prompt: "用 10 个字以内总结这个任务的要点"
   - 调 `provider.SendMessages()` 用最便宜的模型
2. `db.go`: 新增 `SetSessionTitle(sessionID, title string)`
3. Sidebar 会话列表自动刷新标题

**验证**: 手动启动 Web 服务，发消息后检查会话列表标题

**预估**: 1 天

---

## 执行顺序

```
#1 FTS5 搜索 → #2 写入可靠性 → #3 内容编码 → #4 自动标题
```
