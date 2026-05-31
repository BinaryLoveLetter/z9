# 个人使用优化第四轮方案：任务复盘和维护节奏

## 背景

第三轮已经把任务启动入口打顺：空会话任务模板、上下文快捷插入、CommandCenter 动作、snippet 插入输入框和最小 smoke 都已完成第一版。

现在继续堆输入入口的收益变低。个人长期使用更容易出现的问题会转向：

- 一段时间后不知道哪些优化真正有用。
- 本地健康、维护、门禁和进度记录分散在多个入口。
- `DEV_PROGRESS.md` 会持续增长，但缺少周期性复盘节奏。
- 维护入口已有，但默认策略和执行时机还没有沉淀成个人工作习惯。
- 自动化预设已有，但还偏通用，不够贴合当前仓库的个人周检。

第四轮目标不是让系统自动替你决定，而是建立“低打扰、可审阅、可手动确认”的周期性自检路径。

## 原则

- 不自动清理、提交、push 或执行高风险命令。
- 不扩大默认权限，不引入云端依赖。
- 不读取或记录真实 API key、token、cookie、Bearer value、密码或 private value。
- 所有复盘输出优先写中文，命令和专业术语保留英文。
- 优先复用现有 `DEV_PROGRESS.md`、Health、Maintenance、Automation、Chronicle 和 `pre-commit-local`。
- 每个切片都能独立验证和回退。

## 本轮不做

| 不做 | 原因 |
|---|---|
| 自动长期后台执行 4 小时观察 | 可选但耗时，先做可手动启动的入口和记录格式 |
| 自动修改维护策略并执行清理 | 维护涉及数据保留，必须保留预览和确认 |
| 新建复杂仪表盘 | 现有 Health、Runtime、Chronicle、DEV_PROGRESS 足够承载第一版 |
| 自动生成长篇周报 | 个人使用更需要短复盘和可执行下一步 |
| 接入远端日历或通知 | 当前目标是本地闭环 |

## 方案总览

### R4-1 本地周检清单

作用：把分散的健康、门禁、维护和进度检查整理成一份可直接照着执行的短清单。

状态：已完成第一版。`docs/PERSONAL_WEEKLY_CHECKLIST.md` 已串联进度复核、本地门禁、Health、维护预览、进程观察和下一阶段计划复核。

实现方向：
- 新增 `docs/PERSONAL_WEEKLY_CHECKLIST.md`。
- 清单包含：
  - 查看 `DEV_PROGRESS.md` 当前剩余和下一步作用。
  - 运行 `.\scripts\pre-commit-local.ps1`。
  - 查看 Health 面板的 process health、local environment、maintenance preview。
  - 可选运行 `.\scripts\watch-process-health.ps1 -DurationMinutes 10 -IntervalSeconds 60`。
  - 复核 `docs/PERSONAL_USE_OPTIMIZATION_PLAN.md` 的下一阶段建议。
- 每项都说明“作用”和“何时跳过”。

验收：
- 清单为中文，命令可直接复制执行。
- 不包含任何真实敏感值。
- `docs/INDEX.md`、总计划和 `DEV_PROGRESS.md` 能指向该清单。

### R4-2 周检 CommandCenter / 输入模板入口

作用：让“跑一次个人周检”不用翻文档，能从现有任务启动链路一键填入 prompt。

实现方向：
- 在 `TaskLauncher` 或上下文快捷插入中新增“个人周检”入口。
- prompt 只填入输入框，不自动执行命令。
- prompt 引用 `docs/PERSONAL_WEEKLY_CHECKLIST.md`，要求先说明下一步作用，再执行最小验证。

验收：
- 点击后输入框出现可编辑中文 prompt。
- 不触发模型调用、不执行命令。
- 前端测试覆盖模板清单。

### R4-3 维护策略复核记录

作用：把已有维护入口从“有按钮”变成“有策略、有复核记录”，避免长期运行后不知道该不该清理。

实现方向：
- 新增或扩展文档记录：
  - 当前默认保留天数。
  - 哪些事件类型可清理。
  - 哪些记忆不能自动清理。
  - 维护前必须看 preview。
- 如需要，给 Health 维护区补一条更明确的说明文案。

验收：
- 文档明确维护边界和确认流程。
- 不改默认自动清理行为。
- 前端文案不泄露数据库路径或私密路径。

### R4-4 自动化预设对齐个人周检

作用：让 Automation 面板里的预设更贴合当前个人使用，不再只是泛泛“每日健康检查”。

实现方向：
- 调整或新增一个本仓库本地周检预设。
- prompt 引用周检清单，要求只做本地可验证事项。
- 预设默认仍需用户主动创建；不自动开启已有 automation。

验收：
- Automation 快捷模板能看到“个人周检”类入口。
- 创建后仍可编辑 cron 和 prompt。
- 不自动执行清理、提交或 push。

### R4-5 周检最小回归

作用：给第四轮新增入口建立稳定回归，避免模板、文案和清单引用被后续改坏。

实现方向：
- 前端测试覆盖新增模板 key 或 automation preset。
- 文档执行 `git diff --check`。
- 提交前继续跑 `.\scripts\pre-commit-local.ps1`。

验收：
- `cd frontend && npm run lint` 通过。
- `cd frontend && npm test` 通过。
- `.\scripts\pre-commit-local.ps1` 通过。

## 推荐执行顺序

| 顺序 | 任务 | 价值 | 风险 |
|---|---|---|---|
| 1 | R4-1 本地周检清单（已完成第一版） | 高 | 低 |
| 2 | R4-2 周检 CommandCenter / 输入模板入口 | 高 | 低 |
| 3 | R4-3 维护策略复核记录 | 中 | 低 |
| 4 | R4-4 自动化预设对齐个人周检 | 中 | 中 |
| 5 | R4-5 周检最小回归 | 高 | 低 |

## 第一小步建议

R4-1 本地周检清单已完成第一版。

作用：它不碰运行链路，风险最低；先把“每周要看什么、跑什么、什么时候跳过”写清楚，后续 R4-2 到 R4-4 都可以复用这份清单作为入口和 prompt 的依据。

下一步建议做 R4-2 周检 CommandCenter / 输入模板入口。

作用：把周检清单接入现有任务启动链路，让“做一次个人周检”可以从输入区模板填入可编辑 prompt，而不是每次翻文档。

## 验证命令

第一步以文档验证为主：

```powershell
git diff --check
.\scripts\pre-commit-local.ps1
```

如果后续改前端入口，继续执行：

```powershell
cd frontend
npm run lint
npm test
npm run build
```

## 风险和边界

- 周检不能变成强制每天执行的大型门禁，否则会增加打扰。
- 维护策略只能建议和预览，不能绕过确认直接清理。
- 自动化预设不能默认启用，避免无意中后台消耗资源。
- 周检记录只写命令、状态和脱敏摘要，不写真实密钥或私有值。
