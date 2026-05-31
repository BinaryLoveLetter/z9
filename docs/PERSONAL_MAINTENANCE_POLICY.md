# 个人本地维护策略

## 目标

本策略用于约束 Health 面板和 `/api/maintenance` 的本地维护动作。目标是降低长期运行后的数据库和低价值事件积累，同时保留会话正文、关键复盘证据和用户明确保留的记忆。

维护策略只提供边界和确认流程，不要求自动执行清理。

## 当前默认策略

- 默认保留天数：30 天。
- 执行入口：Health 面板本地维护区或 `/api/maintenance`。
- 执行前必须先看 preview。
- 执行清理必须显式确认。
- SQLite 压缩是可选项，只有用户明确选择时才执行。

## 可清理内容

当前只允许清理 30 天前的低价值 session events：

- `agent_tool_result`
- `usage`
- `context_transform`

这些事件通常用于运行细节、成本或上下文变换复盘。过旧后价值较低，但仍应先看 preview 数量再决定是否清理。

## 不应清理内容

以下内容不应由本地维护自动删除：

- 会话正文。
- 用户消息和 assistant 回复。
- `agent_message` 类型事件。
- 当前任务相关事件。
- 用户明确保留的记忆。
- 高 importance 记忆。
- 已 verified 的记忆。
- 任何包含真实 API key、token、cookie、Bearer value、密码或 private value 的内容；这类内容应先按安全流程处理，不能依赖维护清理兜底。

## 记忆清理边界

当前维护只会清理满足以下条件的 Chronicle memory：

- 早于保留天数。
- `importance <= 1`。
- `verified = 0`。

不满足这些条件的记忆应保留。需要删除时，应优先从 Memory 面板或明确的记忆管理入口处理。

## Preview 检查

执行维护前先确认 preview：

- `retention_days` 是否符合预期，默认应为 30。
- `low_value_event_types` 是否只包含低价值事件类型。
- `old_low_value_events` 是否为可接受数量。
- `old_low_importance_memory` 是否为可接受数量。
- `size_before_bytes` 是否说明确实有压缩价值。

如果 preview 数量异常大，先不要执行清理，应该记录到 `DEV_PROGRESS.md` 并排查事件来源。

## 执行规则

可以执行：

- 旧低价值事件数量明显积累。
- 旧低重要度未验证记忆数量明显积累。
- 数据库体积明显变大，且不需要完整历史排障。

建议跳过：

- 本周正在排查历史任务。
- 刚做完复杂任务，需要保留完整运行证据。
- preview 数量异常大但原因不清楚。
- 只是纯文档变更，没有运行 Web 或产生新事件。

## 压缩规则

SQLite `VACUUM` 只在以下情况考虑：

- preview 显示数据库体积明显大于预期。
- 已经确认不需要保留被清理数据。
- 当前没有正在运行的任务。

不要把 `VACUUM` 作为每次周检的默认动作。

## 周检记录格式

建议在 `DEV_PROGRESS.md` 中记录：

```markdown
#### Maintenance review
- preview：retention_days=30，old_low_value_events=...，old_low_importance_memory=...
- 决策：执行/跳过，原因：...
- vacuum：执行/跳过，原因：...
- 风险：无/需关注，摘要：...
```

记录边界：

- 只写计数、事件类型和脱敏摘要。
- 不写本地数据库绝对路径。
- 不写真实 API key、token、cookie、Bearer value、密码或 private value。

## 复核周期

- 每周或连续开发数天后看一次 preview。
- 每月复核一次默认保留天数是否仍适合。
- 如果本地项目进入密集开发期，可以暂时延长保留期，不急于清理。
