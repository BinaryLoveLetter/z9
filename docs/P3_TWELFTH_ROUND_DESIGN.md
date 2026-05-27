# P3 第十二轮执行设计

## 目标

P3 第十轮修复了当前运行路径 `LeftTree` 的会话行结构，第十一轮把 `LeftTree` 和 Run Details 的 browser smoke 固化为可复跑脚本。当前仍有一个旧的 `frontend/src/components/layout/Sidebar.tsx` 文件保留在源码中，但 `rg` 结果显示它没有被当前前端入口引用。

第十二轮选择 **旧 Sidebar 路径清理**。本轮不重设计导航，不改变当前 `LeftTree` / `RightContext` 行为，不迁移旧 UI 功能；目标是移除未引用的旧侧栏实现，降低维护者误改旧路径、重复修复侧栏问题或误以为它仍在运行的成本。

## 当前依据

- 当前 `frontend/src/App.tsx` 渲染的是 `LeftTree` 和 `RightContext`，没有导入 `Sidebar`。
- `rg` 搜索只在 `frontend/src/components/layout/Sidebar.tsx` 自身和历史归档文档中命中 `Sidebar`，没有当前源码引用。
- 第十一轮 `npm run smoke:left-tree` 已覆盖当前运行路径的会话主按钮、归档按钮、删除按钮和无 `button button` 嵌套。

## 执行原则

1. 删除未引用代码：只移除确认未被当前源码引用的旧 `Sidebar.tsx`。
2. 不迁移功能：如果旧 `Sidebar` 中存在当前 `LeftTree` 没有的旧功能，不在本轮补做；当前运行路径以 `LeftTree` / `RightContext` 为准。
3. 验证当前路径：删除后必须跑前端构建和第十一轮 smoke，确认当前 UI 仍可用。
4. 文档明确边界：记录为什么删除、如何验证、后续如需恢复应以当前布局重新设计。
5. secret-free：本轮不接触真实 provider、真实会话数据库、远端写入或任何凭据。

## PV03-P3-23 旧 Sidebar 路径清理

| ID | 任务 | 完成标准 | 建议验证 |
|---|---|---|---|
| PV03-P3-23A | Sidebar reference audit | 已完成。确认 `Sidebar.tsx` 没有当前源码引用，只有历史归档文档命中 | `rg "Sidebar" frontend/src docs DEV_PROGRESS.md` |
| PV03-P3-23B | remove unused Sidebar component | 已完成。已删除 `frontend/src/components/layout/Sidebar.tsx`，未改当前 `LeftTree` / `RightContext` 结构 | `npm run build` |
| PV03-P3-23C | smoke replay after removal | 已完成。删除后复跑第十一轮 smoke，当前左侧树和 Run Details 仍可用 | `npm run smoke:ui`；`npm run smoke:run-details`；`npm run smoke:left-tree` |
| PV03-P3-23D | docs and progress closeout | 记录删除依据、验证结果、已知限制和下一步建议 | `git diff --check` |

## 暂不做

- 不重写 `LeftTree` 信息架构、宽度、分组或视觉密度。
- 不把旧 `Sidebar` 功能逐项迁移到当前布局；如发现真实缺口，后续单独设计。
- 不新增新的 browser smoke 场景；本轮复用第十一轮已有脚本。
- 不接入 release checklist，不改变第十一轮“手动增强 smoke”的定位。

## 推荐执行顺序

1. `PV03-P3-23A`：已完成，先确认旧 `Sidebar.tsx` 无当前源码引用。
2. `PV03-P3-23B`：已完成，未引用旧组件已删除。
3. `PV03-P3-23C`：已完成，删除后 build 和第十一轮 smoke 通过。
4. `PV03-P3-23D`：下一步更新计划、进度和索引。

## 第一轮建议切片

下一步做 `PV03-P3-23D docs and progress closeout`。`PV03-P3-23B-C` 已完成：未引用旧 `Sidebar.tsx` 已删除，当前 `LeftTree` / `RightContext` 路径通过前端构建和第十一轮 smoke。

## 23B/23C 复跑记录

- 删除文件：`frontend/src/components/layout/Sidebar.tsx`。
- 引用复核：`rg` 确认当前 `frontend/src` 没有 `Sidebar` 引用。
- 构建：在 `frontend/` 下运行 `npm run build`。
- smoke：在 `frontend/` 下运行 `npm run smoke:ui`、`npm run smoke:run-details`、`npm run smoke:left-tree`。
- 结论：当前左侧树、Run Details 和 LeftTree 会话行结构回归均通过；没有残留 Vite 进程。
