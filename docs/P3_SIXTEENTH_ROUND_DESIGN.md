# P3 第十六轮执行设计

## 目标

第十五轮已经把安全截断后的 `unified_diff` run artifact 落库并接入 audit export，但前端 Run Details 仍只展示文件级 `diff_summary`。这会导致用户在事件面板复盘单次任务时，看不到该 run 实际保存的结构化 diff 行。

第十六轮选择 **Run Details 展示 `unified_diff`**。本轮目标是在不改变后端 artifact schema、不读取当前工作树 diff 的前提下，让 Run Details 直接消费 run artifact 中已经保存的安全 diff 行，并用本地浏览器 smoke 固化回归。

## 当前依据

- `run.artifact` 已支持 `artifact_type=unified_diff`，字段边界见第十五轮设计。
- audit export 已能导出 `unified_diff`，说明后端数据链路已经可用。
- `frontend/src/components/inspector/EventsTab.tsx` 已经消费 `timeline` 和 `diff_summary` artifact。
- `frontend/scripts/smoke-runner.mjs` 已有 Run Details 本地脱敏 fixture 和 browser smoke。

## 执行原则

1. 只消费 artifact 已提供的脱敏结构化字段，不从前端重新请求工作树 diff。
2. 展示有上限：默认只展示前 3 个文件、每个文件前 8 行，避免撑爆 Inspector。
3. 明确保留 blocked/truncated 元数据，用户能看出为什么没有内容行。
4. 复用现有 Run Details 紧凑样式，不做大范围 UI 重构。
5. smoke fixture 继续使用本地脱敏数据，不接入真实 provider、真实会话数据库或远端写入。

## PV03-P3-27 Run Details unified diff display

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-27A | unified diff data model and render | 已完成。Run Details 识别 `unified_diff` artifact，展示文件路径、增删计数、source、truncated、blocked reason 和结构化 diff 行 | `npm run build` |
| PV03-P3-27B | smoke fixture and browser assertion | 已完成。Run Details smoke fixture 包含 `unified_diff` artifact，并断言 Diff 区块和示例新增行可见 | `npm run smoke:run-details` |
| PV03-P3-27C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录，说明本轮边界和后续方向 | `git diff --check` |

## 展示边界

- 展示字段：`path`、`source`、`added`、`removed`、`truncated`、`blocked_reason`、`lines[].type`、`lines[].text`。
- 行颜色：`add` 使用绿色，`remove` 使用红色，`meta` 使用强调色，其他行使用次级文本色。
- 行前缀：新增行展示 `+ `，删除行展示 `- `，其他类型不额外造语义。
- 截断策略：超过展示上限时显示“还有 N 个 Diff 文件未展开”或“还有 N 行 Diff 未展开”。

## 暂不做

- 不新增后端 schema 字段。
- 不展示完整原始 diff。
- 不为二进制或敏感文件生成内容预览。
- 不把 `unified_diff` 展示接入 release 阻断门禁。
- 不调整 `/api/git/diff` 的当前工作树 diff 查看逻辑。

## 收口结果

`PV03-P3-27A-C` 已全部完成。Run Details 现在会在文件摘要之外展示本次 run 保存的 `unified_diff` artifact；本地 Run Details browser smoke 已覆盖该路径。

后续如果继续增强任务证据，建议优先做 local runner 扩大灰度验收，或补更多 blocked/truncated diff 场景的前端 fixture。
