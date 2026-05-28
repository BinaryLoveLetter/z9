# P3 第二十六轮执行设计

## 目标

第二十五轮已经把 Run Details 证据详情拆成 timeline、files 和 unified diff 三个轻量 tabs。为了防止后续维护时只保证 diff tab 可用，本轮补上 files tab 的 browser smoke 覆盖。

第二十六轮选择 **Run Details files tab smoke 覆盖**。本轮目标是只改前端脱敏 smoke，点击 files tab 并确认文件摘要可见，再点击 diff tab 确认 diff 行仍可见。

## 当前依据

- `npm run smoke:run-details` 已覆盖 Run Details 展开和 diff tab。
- Run Details fixture 中 `diff_summary` 和 final report `changed_files` 都包含脱敏文件摘要。
- files tab 和 diff tab 都是本地前端状态，不需要后端参与。

## 执行原则

1. smoke-only：本轮只扩展 browser smoke，不改产品行为。
2. fixture-only：继续使用脱敏 fixture，不读取真实 session events。
3. tab coverage：先点 files tab，再点 diff tab，覆盖两个非默认证据视图。
4. stable assertion：断言文件摘要和 diff 行，不依赖完整 DOM 结构。
5. no schema change：不改 artifact、final report 或 API。

## PV03-P3-37 Run Details files tab smoke

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-37A | files tab click assertion | 已完成。Run Details smoke 点击 `文件` tab 并断言脱敏文件摘要可见 | `npm run smoke:run-details` |
| PV03-P3-37B | diff tab regression | 已完成。同一 smoke 随后点击 `本次 Diff` tab 并断言 diff 行可见 | `npm run smoke:run-details` |
| PV03-P3-37C | docs and progress closeout | 已完成。更新统一 backlog、文档索引和进度记录 | `git diff --check` |

## 覆盖边界

- 覆盖：Run Details files tab 和 diff tab 的浏览器点击路径。
- 不覆盖：真实数据库、真实 artifact、后端 schema、视觉截图。
- 不改变：Run Details 组件、i18n、release checklist 和 local runner 行为。

## 收口结果

`PV03-P3-37A-C` 已全部完成。Run Details 证据 tabs 现在不仅有 build 和 diff smoke，也有 files tab 的浏览器点击回归覆盖。

后续如果继续推进，建议复盘 `EventsTab.tsx` 的组件拆分边界，优先把 Run Details 相关子组件拆出，降低维护压力。
