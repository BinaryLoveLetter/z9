# P3 第二十轮执行设计

## 目标

第十九轮已经补齐 local runner 失败证据持久化测试。继续降低发布前人工核对成本时，另一个低风险切片是把更多 release checklist optional action 的 UI 选择路径纳入 browser smoke。

第二十轮选择 **optional release smoke UI 选择路径聚合**。本轮目标是在现有脱敏 Health 面板 fixture 上，新增一个 browser smoke 场景，连续点击 `local-runner-smoke` 和 `frontend-ui-smoke` 的单项运行按钮，并断言每次 POST payload 都只包含当前被点击的 optional action。

## 当前依据

- `release-local-runner` 场景已覆盖 `local-runner-smoke` 单项选择。
- release checklist 中 `frontend-ui-smoke` 也是 optional action，失败不阻塞 required preflight。
- `frontend/scripts/smoke-runner.mjs` 已有 `/api/release/checklist` GET/POST 脱敏 fixture。
- Health 面板已经能渲染 release checklist 行，不需要改组件结构。

## 执行原则

1. fixture-only：只使用本地脱敏 fixture，不运行真实 Go smoke、真实 browser smoke 或真实 provider。
2. payload-first：核心断言是每次点击只提交一个 selected id，避免误触全量 release checks。
3. reuse：复用已有 Health 面板入口和 release checklist fixture，不新增 UI 组件。
4. compatible：保留 `smoke:release-local-runner` 作为单项回归入口，新增聚合脚本不替代原脚本。
5. bounded：不保存真实命令输出、真实路径、真实数据库或远端结果。

## PV03-P3-31 optional release smoke UI coverage

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-31A | shared release row helper | 已完成。smoke runner 抽出 release checklist 行点击 helper 和单 id POST 断言 | `node --check scripts/smoke-runner.mjs` |
| PV03-P3-31B | optional smoke aggregate scenario | 已完成。新增 `release-optional-smokes` 场景，覆盖 `local-runner-smoke` 与 `frontend-ui-smoke` 的单项选择 payload | `npm run smoke:release-optional` |
| PV03-P3-31C | script and docs closeout | 已完成。新增 `npm run smoke:release-optional`，更新统一 backlog、索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Health 面板 release checklist 行渲染、两个 optional action 的单项运行按钮、POST body 只包含当前 action id、状态回显。
- 不覆盖：真实 release action 执行、真实 local runner smoke、真实前端 smoke 子进程、完整 release required preflight。
- 不改变：`local-runner-smoke` 和 `frontend-ui-smoke` 仍是 optional action；默认 release required checks 不受影响。

## 收口结果

`PV03-P3-31A-C` 已全部完成。前端新增 `npm run smoke:release-optional`，可用一个 browser smoke 验证多个 optional release smoke 的 UI 单项选择路径。

后续如果继续推进，建议回到 local runner 的真实 retry 策略设计：先明确哪些失败可重试、最大次数、证据展示和 final report 字段，再实现行为。
