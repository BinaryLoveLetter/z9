# 个人使用优化打磨方案

## 背景

本项目当前已经有 Web、TUI、CLI、VS Code、MCP、Agent、Goal、Memory、Release checklist、local runner、桌面观察、视觉降级和多类工具扩展。既然目标是个人长期使用，而不是公开发布，后续优化不应继续围绕市场化、插件商店、对外文档包装或复杂团队协作展开。

本方案只关注一个目标：让 Alaric 在本机日常开发中更稳、更顺手、更少打扰、更容易恢复。

## 原则

- 优先修真实使用摩擦，不为展示效果做功能。
- 优先本地闭环，不引入云端依赖。
- 优先可恢复、可复盘，不追求一次性全自动。
- 优先减少人工重复操作，不扩大默认高风险权限。
- 优先小步验收，每轮都能独立回退和验证。

## 不再优先投入

| 方向 | 原因 |
|---|---|
| VS Code 插件发布包装 | 个人使用不需要 marketplace、publisher、截图和 icon 优先级不高 |
| 对外 Demo/GIF | 不发布就不需要把录制演示作为主线 |
| 团队协作和共享会话 | 当前目标不是多人使用 |
| Cloud runner 真实远端执行 | 风险、成本和凭据面都高，个人本机闭环价值更大 |
| 继续堆叠 P3 编号规划 | 已经完成大量细分规划，下一步应转向少量高价值体验修复 |

## 阶段一：日常启动和恢复体验

目标：每天打开就能用，异常退出后能恢复，不需要记命令。

### P1-1 本地启动入口固定化

- 状态：已完成第一版，见 `scripts/dev-web.ps1`。
- 增加一个 Windows 友好的启动脚本，例如 `scripts/dev-web.ps1`。
- 自动设置 `ALARIC_WEB_ADDR=127.0.0.1:9876`。
- 自动构建缺失的 `alaric.exe`，或提示需要先构建。
- 启动后输出 Web URL、配置文件位置、当前 provider 状态。
- 如果端口占用，给出占用进程和备用端口建议。

验收：

```powershell
.\scripts\dev-web.ps1
```

能启动 Web，访问 `/ping` 返回 200。

### P1-2 崩溃和重启恢复

- 状态：已完成第一版，`/api/status` 返回 `recovery_summary`，Health 面板展示恢复状态摘要。
- 复核会话恢复、Goal 恢复、automation 状态恢复。
- 增加一个“恢复状态摘要”接口或面板块：最近会话、未完成任务、上次异常退出时间、可继续操作。
- 记录但不泄露本地路径和敏感内容。

验收：

- 启动 Web 后能看到最近会话和未完成项。
- 强制关闭再启动，不丢失最近会话和运行状态摘要。

### P1-3 本机配置体检

- 状态：已完成第一版，`/api/status` 返回 `local_environment`，Health 面板展示本机配置摘要。
- 增加本机体检命令或 Health 面板项。
- 检查 Go、Node、npm、git、gh、常用 provider 环境变量是否存在。
- 只显示变量名和是否配置，不显示真实值。

验收：

```powershell
go test -count=1 ./internal/config ./internal/app -run "Test.*Health|Test.*Status"
```

Health 面板能说明缺什么，不误报敏感值。

## 阶段二：个人上下文和记忆质量

目标：让智能体更懂当前项目和个人偏好，减少重复说明。

### P2-1 项目上下文自动摘要

- 为当前仓库生成一个本地项目摘要：技术栈、入口、常用命令、测试命令、风险边界。
- 摘要来自源码和已有文档，不编造接口。
- 存入可审阅的本地文件或 DB 条目。

验收：

- 新会话能引用项目摘要。
- 摘要中不包含真实 API key、token、cookie、Bearer value、密码或 private value。

### P2-2 个人偏好规则收敛

- 从 `AGENTS.md`、`CLAUDE.md`、`DEV_PROGRESS.md` 中提取稳定规则。
- 去重后形成“个人工作约定”摘要。
- 将“不要提交 API key”“文档中文”“先查源码再改”等规则放入高优先级上下文。

验收：

- 新任务中自动带入个人约定。
- 规则来源可追溯，用户可编辑。

### P2-3 记忆回收和清理

- 增加记忆列表的过期、合并、删除入口。
- 标记低置信度记忆，不自动提升为长期规则。
- 支持按项目隔离记忆，避免不同仓库互相污染。

验收：

- Memory 面板能删除/合并条目。
- 切换项目不会带入无关项目的业务假设。

## 阶段三：任务执行闭环

目标：让一次开发任务从计划、修改、验证、记录到提交更顺畅，但保留用户控制。

### P3-1 最小任务模板

- 内置个人常用任务模板：
  - 修 bug
  - 补测试
  - 清 lint
  - 写文档
  - 小重构
  - 发布前验收
- 每个模板包含建议验证命令和停止条件。

验收：

- 从输入框或命令中心选择模板后，能生成明确步骤。
- 不自动执行高风险写操作，仍走权限确认。

### P3-2 自动验收建议更精准

- 根据变更文件自动建议最小测试集。
- 前端变更优先建议 `npm run lint`、`npm test`、`npm run build:embed`。
- Go 工具变更优先建议 `go test -count=1 ./internal/tools` 和相关 app 测试。
- 文档变更只建议 `git diff --check` 和敏感扫描。

验收：

- 修改不同文件后，Run Details 给出的验证建议不同。
- 建议命令可解释，不默认跑重型 E2E。

### P3-3 提交前本地守门

- 增加一个个人提交前命令，例如 `scripts/pre-commit-local.ps1`。
- 自动运行：
  - `git diff --check`
  - staged/unstaged 敏感扫描
  - 根据 diff 选择最小测试
- 失败时给出下一步，不自动改代码。

验收：

```powershell
.\scripts\pre-commit-local.ps1
```

能阻止明显敏感信息和空白错误。

## 阶段四：Web 使用手感

目标：减少日常使用阻力，让 UI 更像工作台而不是展示页。

### P4-1 输入区效率

- 保留拖拽图片和文本能力。
- 增加最近文件、最近命令、最近任务的快速插入。
- 增加“只读分析”和“允许编辑”模式的清晰切换。

验收：

- 不打开设置面板也能快速选择常用上下文。
- 当前权限模式始终可见。

### P4-2 Run Details 降噪

- 默认显示摘要、变更文件、验证结果。
- 把底层事件、审计字段、cloud runner 细节折叠。
- 增加“下一步可做什么”区域，按风险排序。

验收：

- 真实任务完成后，用户 10 秒内能判断是否成功、改了什么、还要做什么。

### P4-3 错误提示收敛

- 把 provider 未配置、权限拒绝、命令失败、验证失败分成不同卡片。
- 每种错误都给一个最小下一步。
- 不显示原始凭据、完整 bearer、完整私密路径。

验收：

- 缺 provider 时提示配置变量名，不泄露值。
- 命令失败时保留必要 stderr 摘要，不刷屏。

## 阶段五：性能和本机资源

目标：长期运行不卡、不涨内存、不拖慢机器。

### P5-1 常驻进程健康

- 状态：已完成第一版和趋势采样第一版，`/api/status` 返回 `process_health`，Health 面板展示常驻进程摘要与轻量历史趋势。
- 记录 Web 服务运行时间、goroutine 数、内存占用、最近错误数。
- Health 面板给出轻量健康摘要。
- 每 10 分钟最多记录 1 个进程健康采样，最多保留 24 条，用于观察 goroutine 和 Heap 变化。
- `scripts/watch-process-health.ps1` 可对 `/api/status` 做长时间采样并输出本地 `tmp_*.json` 结果。

验收：

- 已能在 Health 面板看到 uptime、goroutine、内存、最近错误数和趋势摘要。
- 快速观察可执行 `.\scripts\watch-process-health.ps1 -DurationMinutes 10 -IntervalSeconds 60`，先确认采样链路和趋势输出正常。
- 完整观察再执行 `.\scripts\watch-process-health.ps1 -DurationMinutes 240 -IntervalSeconds 600`，复核趋势采样里的内存和 goroutine 没有明显异常增长。

### P5-2 大仓库响应优化

- 优先优化 workspace tree/search。
- 默认懒加载大目录。
- 对 `node_modules`、`.git`、`dist`、`coverage` 等目录做默认跳过。

验收：

- 在当前仓库打开工作区树不明显卡顿。
- search 不扫描生成目录，除非用户显式要求。

### P5-3 日志和数据库维护

- 状态：已完成第一版、审计导出摘要增强和确认交互微调，`/api/maintenance` 支持预览和确认执行，Health 面板展示本地维护摘要，审计导出包含维护预览和最近维护记录。
- 增加本地维护入口：清理旧低价值事件、清理低重要度未验证记忆、可选压缩 SQLite。
- 清理前展示影响范围，执行必须显式确认。
- 审计导出保留维护摘要和最近维护记录，便于后续复盘。
- Health 面板维护按钮会先请求预览，再按影响范围确认执行，避免误点直接清理。

验收：

- 可以清理 30 天前的低价值事件。
- 不删除会话正文和用户明确保留的记忆。
- 可选执行 SQLite `VACUUM`，用于长期运行后的本地数据库压缩。
- 审计包不暴露本地数据库路径，只保留计数、事件类型和大小信息。

## 推荐执行顺序

| 顺序 | 任务 | 价值 | 风险 |
|---|---|---|---|
| 1 | P1-1 本地启动入口固定化 | 高 | 低 |
| 2 | P3-2 自动验收建议更精准 | 高 | 中 |
| 3 | P3-3 提交前本地守门 | 高 | 低 |
| 4 | P4-2 Run Details 降噪 | 高 | 中 |
| 5 | P2-1 项目上下文自动摘要 | 中 | 中 |
| 6 | P2-2 个人偏好规则收敛 | 中 | 中 |
| 7 | P5-2 大仓库响应优化 | 中 | 中 |
| 8 | P1-2 崩溃和重启恢复 | 中 | 中 |
| 9 | P4-3 错误提示收敛 | 中 | 中 |
| 10 | P5-3 日志和数据库维护 | 中 | 中 |

## 第一轮建议

第一轮只做 3 个小闭环，避免继续扩大范围：

1. `scripts/dev-web.ps1`：一键启动本地 Web。
2. `scripts/pre-commit-local.ps1`：提交前本地守门。
3. 自动验收建议：按 diff 文件类型推荐最小命令。

当前进度：

- [x] `scripts/dev-web.ps1` 第一版已完成，支持默认地址、端口占用检查、缺失/强制构建、`-Open` 和 `-CheckOnly`。
- [x] `scripts/pre-commit-local.ps1` 第一版已完成，覆盖 tracked/untracked 变更、空白检查、敏感扫描和按 diff 类型选择验证命令。
- [x] 按 diff 文件类型推荐最小命令：应用内 `validation_strategy` 已按 Go package、前端源码、前端 embed 产物、脚本和文档/配置变更生成不同的最小验证建议；Run Details 的 `validation_evidence` 会保留建议命令。

第一轮完成标准：

- 两个脚本能在 Windows 本机直接运行。
- 不需要真实 provider 凭据也能完成基础检查。
- 不写入或输出真实 API key、token、cookie、Bearer value、密码或 private value。
- `DEV_PROGRESS.md` 记录验证结果。

## 第二轮进度

当前进度：

- [x] P4-2 Run Details 降噪第一版：Run Details 展开首屏新增“本轮结论”，前置下一步动作、优先风险、变更文件和验证建议；底层上下文、timeline、diff 和 cloud runner 细节保留在后续区域。
- [x] P4-3 错误提示收敛第一版：Run Details 首屏从现有证据推导 Provider 未配置、验证失败、命令失败和权限被拒绝卡片，每类卡片给最小下一步，Provider 卡片只展示环境变量名级提示。
- [x] P2-1 项目上下文自动摘要第一版：新增 `docs/PROJECT_CONTEXT_SUMMARY.md`，Web 执行型任务会把这份可审阅摘要注入 `[project status summary]`，覆盖技术栈、入口、常用命令、验证命令和风险边界。
- [x] P2-2 个人偏好规则收敛第一版：新增 `docs/PERSONAL_WORKING_RULES.md`，Web 执行型任务会把这份可审阅规则注入 `[project status summary]`，覆盖中文文档、密钥保护、先查源码、主动验证和提交节奏。
- [x] P5-2 大仓库响应优化第一版：workspace tree/search 默认跳过 `.alaric`、`.claude`、`node_modules`、`dist`、`coverage` 等本地状态或生成目录，并用后端测试和懒加载 smoke 覆盖。
- [x] P2-3 记忆回收和清理第一版：Memory 面板新增标记过期和低置信度，后端复用 chronicle tombstone/低 importance 写入，执行上下文会忽略过期记忆。
- [x] P1-2 崩溃和重启恢复第一版：`/api/status` 返回 `recovery_summary`，Health 面板展示最近会话、中断运行、可恢复 Goal、自动任务和异常退出摘要。
- [x] P1-3 本机配置体检第一版：`/api/status` 返回 `local_environment`，Health 面板展示 Go、Node、npm、git、gh 和 Provider 环境变量状态，且只显示变量名和布尔状态。
- [x] P5-1 常驻进程健康第一版：`/api/status` 返回 `process_health`，Health 面板展示 Web uptime、goroutine、内存和最近错误数。
- [x] P5-1 长跑观察趋势采样第一版：`process_health` 返回历史采样数量、goroutine/Heap delta 和趋势摘要，Health 面板可直接查看变化方向。
- [x] P5-1 长跑观察脚本第一版：`scripts/watch-process-health.ps1` 支持按时长和间隔采样 `/api/status`，输出本地 `tmp_*.json` 观察结果。
- [x] P5-1 快速观察：临时启动当前源码构建的本地 Web，3/3 真实样本有效，goroutine delta 为 0，最近错误计数 delta 为 0。
- [x] P5-3 日志和数据库维护第一版：`/api/maintenance` 支持预览和确认执行，Health 面板展示可清理旧事件、低重要度记忆和数据库大小。
- [x] P5-3 审计导出摘要增强：维护执行会写入安全的 maintenance 记录，审计导出包含当前维护预览和最近维护摘要，不暴露本地数据库路径。
- [x] P5-3 维护确认交互微调：Health 面板执行维护前会先获取 preview，并在有清理影响或请求压缩时确认。

第二轮下一步建议：

1. P5-1 完整 4 小时运行观察：作用是运行 `scripts/watch-process-health.ps1 -DurationMinutes 240 -IntervalSeconds 600` 收集更高置信的本机实际采样，复核 uptime、内存和 goroutine 趋势。
2. P5-3 维护策略复核：作用是根据真实本地数据量调整低价值事件类型和默认保留天数。

## 第三轮建议

第二轮已把本地稳定、恢复、健康、维护和上下文质量打到可用状态。下一轮建议转向“输入效率和任务启动体验”，具体方案见 `docs/PERSONAL_USE_OPTIMIZATION_ROUND3_PLAN.md`。

R3-1 输入区快速任务条已完成第一版：空会话任务条现在提供“继续推进、修复验证失败、补测试、小范围重构、更新文档进度、本地门禁”6 个可编辑 prompt 模板。

R3-2 上下文快捷插入已完成第一版：输入区现在提供“进度、规则、计划、验证”4 个短提示入口，点击后只追加到输入框，不自动发送、不读取长文档。

R3-3 CommandCenter 动作补齐已完成第一版：命令中心现在能打开常用右侧面板，slash command 点击后会填入输入框，文件项点击后会打开编辑器。

R3-4 片段和任务模板互通已完成第一版：片段面板现在支持把已保存片段直接插入输入框，复制和删除能力保留。

R3-5 任务启动最小 smoke 已完成：前端测试现在覆盖任务模板清单、上下文插入、命令中心动作和片段插入输入框。

第三轮 R3-1 到 R3-5 已完成第一版。下一阶段建议进入第四轮“个人任务复盘和维护节奏”方案；作用是把已经完成的输入效率链路和本地门禁结果沉淀成周期性自检，避免个人项目长期使用后再次积累隐性摩擦。

## 第四轮建议

第三轮已把输入效率和任务启动链路做成可验证闭环。第四轮建议转向“任务复盘和维护节奏”，具体方案见 `docs/PERSONAL_USE_OPTIMIZATION_ROUND4_PLAN.md`。

R4-1 本地周检清单已完成第一版：`docs/PERSONAL_WEEKLY_CHECKLIST.md` 已串联进度复核、本地门禁、Health、维护预览、进程观察和下一阶段计划复核。

R4-2 周检输入入口已完成第一版：空会话任务模板现在提供“个人周检”，点击后只填入引用周检清单的可编辑 prompt，不自动执行。

R4-3 维护策略复核记录已完成第一版：`docs/PERSONAL_MAINTENANCE_POLICY.md` 已记录默认 30 天保留、可清理事件类型、记忆保留边界、preview/confirm 流程和周检记录格式。

R4-4 自动化预设对齐个人周检已完成第一版：Automation 快捷模板新增“个人本地周检”，默认每周一 9:00，仍需用户主动创建和编辑。

R4-5 周检最小回归已完成：前端测试已固定周检任务模板和 Automation 预设必须引用周检清单、维护策略和“不自动清理”边界。

第四轮 R4-1 到 R4-5 已完成第一版。下一步建议执行一次真实个人周检；作用是用 `docs/PERSONAL_WEEKLY_CHECKLIST.md` 验证第四轮链路是否顺手，并把结果写回 `DEV_PROGRESS.md`。
