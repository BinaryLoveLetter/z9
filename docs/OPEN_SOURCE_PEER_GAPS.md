# GitHub 同类开源项目差距对标

> 调研日期：2026-06-19
> 范围：GitHub 上个人开发者、社区或小团队发布的 AI coding agent、terminal coding harness、browser pair programmer 和 agent orchestration 项目。
> 目标：只保留对 Alaric 私人本地自用有价值的差距，不按公开商业产品路线扩张。

## 核心结论

Alaric 当前不是能力太少，而是能力偏多、入口偏重。对比个人和小团队项目，主要差距不在“有没有 Web/TUI/CLI/MCP/LSP/Run Details”，而在以下四点：

1. 主路径还不够窄：同类项目通常只抓一个强主张，例如本地优先、极简核心、低成本长会话或浏览器 pair programming。
2. 编辑原语还不够锋利：部分项目把文件编辑、锚点 patch、diff 审核和回滚做成核心能力。
3. 扩展入口还不够产品化：Alaric 有 MCP、skills、plugin 底座，但缺少“发现、启用、验证、回滚”的清晰管理体验。
4. Provider 深度优化还不够明确：Alaric 支持多 provider，但没有像 Reasonix 那样围绕 DeepSeek prefix cache 做专项经济性路线。

## 对标项目

| 项目 | 类型 | 已验证信号 | 可借鉴点 | 置信度 |
|---|---|---|---|---|
| [Nanocoder](https://github.com/Nano-Collective/nanocoder) | 本地优先终端 coding agent | GitHub README 和 Nano Collective 讨论说明其 BYO model、本地优先、Ollama/OpenAI-compatible、MCP、自定义命令、Plan/Auto 模式和 VS Code diff 预览 | 把“代码留在本机、模型自选、没有付费墙”变成清晰主张；自定义命令以文件形式管理 | High |
| [oh-my-pi / OMP](https://github.com/can1357/oh-my-pi) | TypeScript + Rust 终端 agent monorepo | GitHub README 显示 hash-anchored edits、LSP、browser、subagents、SQLite memory、native grep/shell/text 工具和 2026-06-18 release | 编辑原语、工具性能、monorepo 分层、local observability dashboard | High |
| [Pi](https://www.dev-ore.com/blog/pi-dev-terminal-coding-harness/) | 极简 terminal coding harness | 公开文档和第三方介绍显示核心工具保持在 read/bash/edit/write/grep/find/ls，其他能力通过 extensions、skills、prompt templates、packages 扩展 | 保持 core 极小，把复杂能力推到扩展层；适合反向审视 Alaric 的能力边界 | Medium |
| [Reasonix](https://github.com/esengine/deepseek-reasonix) | DeepSeek-native terminal agent | GitHub README 和 DeepSeek 文档都强调 prefix-cache 稳定、长会话低成本、单静态 Go binary；GitHub 显示 2026-06-17 release | 专门围绕一个 provider 做缓存、成本和长会话体验，而不是泛泛支持所有模型 | High |
| [OpenDev](https://github.com/opendev-to/opendev) | Rust 复合 AI coding agent | GitHub README 说明并行 agents、多个 workflow slot、按阶段绑定不同 LLM、单二进制和低内存启动指标 | 多模型职责分层：execution、thinking、compaction、self-critique、vision 分开路由 | Medium |
| [Papertlab](https://github.com/papertlab/papert-lab) | 浏览器 AI pair programmer | GitHub README 说明 browser UI、repo map、ctags、多文件编辑、自动 git commit、Python 包安装 | Web 主路径可以更像 pair programmer，而不是展示所有后台能力 | High |
| [zot](https://dev.to/patriceckhart/zot-why-i-built-another-coding-agent-harness-1n0h) | 个人 Go coding harness | 作者文章明确从速度、可预测性、工具交互和 runtime/prompt 边界出发造轮子 | 适合作为“个人自用 harness”思路参照：少功能、强反馈、可预测 | Medium |
| [awesome-cli-coding-agents](https://github.com/bradAGI/awesome-cli-coding-agents) | 同类项目索引 | 2026-06-17 更新，收录 90+ terminal-native coding agents 和 harness/orchestration 项目 | 后续每季度复查一次，观察小项目新模式，不逐个追功能 | High |

## Alaric 当前位置

| 能力区 | Alaric 当前状态 | 对比差距 | 是否值得补 |
|---|---|---|---|
| 本地安全与自用边界 | `AGENTS.md`、secret scan、personal doctor、push gate、MCP 安全策略已成体系 | 比多数个人项目更完整 | 保持，不继续企业化 |
| 多入口 | 已有 Web、TUI、CLI、VS Code 骨架 | 入口多但主路径重，VS Code 体验还不够原生 | 值得补 |
| 编辑与 diff | 有 workspace、changes、review、patch、Run Details | 缺少 OMP/Cline 风格的强 checkpoint、锚点编辑、一步回滚体验 | 值得补 |
| MCP/skills/plugin | 有底座和策略文档 | 缺少可视化管理器、安装验证、风险分级和回滚 | 值得补 |
| Provider 支持 | 支持多 provider，包括 DeepSeek、Ollama 等 | 没有对某个自用高频 provider 做专项低成本/缓存优化 | 值得补，但排 P1 |
| Web UI | 功能完整，已做信息架构第一阶段瘦身 | 仍像控制台集合，不像单一 pair programming 工作台 | 值得补 |
| 发布与生态 | 私有自用，不发布 | 不追 stars、marketplace、社区增长 | 不补 |
| 企业治理 | 有本地审计和门禁 | 不具备 RBAC、团队共享、云沙箱平台 | 自用不补 |

## 最高收益任务

### P0-1：编辑闭环强化

目标：把“AI 改了什么、能不能看、能不能撤、验证了什么”做成最短路径。

具体任务：

1. 为每次执行生成稳定 change checkpoint，记录改动文件、验证命令、Run Details 链接和回滚方式。
2. 在 Web Changes / Run Details 里增加“本轮改动摘要”和“建议下一步”固定区。
3. 评估现有 patch/edit 能否增加更稳定的锚点策略，避免大文件或相似代码段误改。已完成第一阶段：`scanForward` 和 `findMatch` 在窗口内未找到时回退全文件搜索，提取 `findMatchInRange` helper 复用滑动窗口逻辑，新增 5 个测试覆盖大文件窗口外和相似代码段场景。
4. One-click Rollback 闭环：新增 `POST /api/git/rollback` 接口和前端按钮，支持从 Changes / Run Details 一键回滚指定文件到 HEAD，复用既有路径校验拒绝目录穿越和 secret 文件。
5. Transaction 生命周期可观测性：harness `startTransaction`/`commitTransaction`/`rollbackTransaction` 成功路径上报运行时事件（`EventTransactionStart`/`EventTransactionCommit`/`EventTransactionRollback`），前端 SSE 静默记录。
6. Transaction 事件持久化 + Changes 面板时间线：transaction 事件同时写入 `session_events` 表（刷新可复盘），Changes 面板新增 `TransactionTimeline` 组件按时间倒序展示 start/commit/rollback 生命周期。
7. Transaction 前端测试覆盖补强：导出 `TransactionTimeline` 内部纯函数（`transactionLabel`/`transactionTone`），新增 `TransactionTimeline.test.ts` 覆盖 operation 分支和边界；`runDetailsHelpers.test.ts` 追加 `eventIconKind`/`eventSummary` 的 transaction 分支测试。不引入 React Testing Library，复用现有 node 环境纯逻辑测试基础设施。

参考项目：oh-my-pi、Cline、Aider。
验收标准：一次普通修复任务完成后，不看 Git CLI 也能在 Web 里复盘、验证、继续或回滚。当前进度：第 3-7 步已完成，第 1-2 步的“稳定 change checkpoint 表”刻意不新增（复用现有 `session_events` + git stash ref），后续根据真实使用反馈决定是否补独立 checkpoint 表。

### P0-2：VS Code 原生工作流

目标：让 Alaric 在编辑器里完成高频自用路径，而不是只把 Web 功能搬进 webview。

具体任务：

1. 当前文件/选区修复：自动带上文件路径、选区、诊断和最近验证失败。已完成第一阶段。
2. Diff 预览与接受/拒绝：优先使用 VS Code 原生 diff editor 或稳定 virtual document。已完成 review diff 接入和接受/拒绝修正。
3. 会话切换和连接状态：明确显示本地 Alaric 服务状态、当前 session 和失败重试。已完成连接状态刷新和最近 session 摘要，后续如需要再深化主动 session 选择。
4. VS Code 扩展测试基础设施 + apiClient 纯函数测试：从零搭建 vitest 测试基础设施（`vscode-extension/vitest.config.ts` + `test` 脚本），导出 `apiClient.ts` 的 8 个内部纯函数，新增 `apiClient.test.ts` 覆盖 31 个测试（数据归一化、失败验证提取、边界处理）。
5. contextBuilder 纯函数测试：通过 `vi.mock('vscode')` 解决 vscode 模块依赖，新增 `contextBuilder.test.ts` 覆盖 20 个测试（`buildFixPrompt`/`buildExplainPrompt`/`shellQuoteForTerminal` 的指令头、上下文渲染、诊断/验证命令/最近失败兜底、shell 转义边界）。VS Code 扩展纯函数测试覆盖从零提升到 51 个测试。
6. review 命令 QuickPick 体验优化：`alaric.reviewDiff`/`alaric.applyReview`/`alaric.discardReview` 从手动输入 3 个参数改为 QuickPick 选择（session → thread → file），新增 `apiClient.listAgentThreads`/`getArtifacts` 方法和 `normalizeAgentThread`/`normalizeRunArtifact`/`stringArray` 纯函数，补强 12 个测试。VS Code 扩展测试覆盖提升到 63 个。
7. DiffHandler 状态管理修复：`accept()`/`reject()` 新增前置检查（当前活动编辑器是否是 diff editor），避免用户切换编辑器后 `closeActiveEditor` 关闭错误的编辑器；`accept()` 用 try-catch 包裹 `edit()` 操作并保证 `_cleanup()` 被调用；`reject()` 新增 `_modifiedUri` 空值守卫。
8. shellQuoteForTerminal PowerShell 转义正确性修复：双引号转义从 `\"` 改为 `` `" ``（PowerShell 转义字符 + 双引号），调整转义顺序（先转义反引号本身，再用反引号转义双引号和美元符号），修复包含双引号的 prompt 在 PowerShell 终端中解析错误的问题。
9. InlineCompletionProvider CancellationToken 支持：参数名从 `_token` 改为 `cancelToken`（避免 pre-commit 密钥检测误报），在 debounce 等待后、fetch 前轮询循环中检查 `isCancellationRequested`，用户切换光标位置后立即终止旧请求，避免最多 15 秒的无效 API 调用。
10. 连接状态反馈增强：新增 `apiClient.pingWithStatus()` 方法（使用 `AbortController` + 5 秒超时，区分 `network`/`http`/`timeout` 三种错误），`refreshStatus` 根据错误类型显示不同的中文提示（连接超时/HTTP 错误码/无法连接），用户可快速诊断连接问题。
11. Inline completion context 窗口优化：从字符截取（前缀 500 字符 + 后缀 200 字符）改为行截取（前缀 30 行 + 后缀 15 行），使用 `document.offsetAt(new vscode.Position(...))` 确保从行首到行尾，避免截断在行中间导致上下文不完整，同时增大窗口提供更完整的上下文。
12. 状态栏任务运行指示：`refreshStatus` 连接成功时调用 `listAgentThreads` 获取最近 session 的 threads，统计 `running`/`pending` 状态的数量，有运行中任务时状态栏图标变为 `$(sync~spin)`（spinning），tooltip 显示运行中任务数，用户无需打开 Web UI 即可从状态栏判断后台状态。
13. 状态栏刷新频率自适应：新增 `scheduleStatusRefresh(interval)` 函数，有运行中任务时切换到 5 秒刷新，无任务或连接失败时恢复 30 秒刷新，避免用户启动任务后等待 30 秒才看到状态变化。
14. Inline completion prompt 模板优化：指令从 "Return ONLY the completion text, no explanation, no markdown" 改为 "Return ONLY the text to insert at [CURSOR], do not repeat code before [CURSOR], no explanation, no markdown fences"，去掉 ` ```lang ` 包裹减少 prompt 长度，避免 LLM 模仿返回 markdown 代码块。
15. Inline completion 补全长度限制：prompt 末尾添加 "Keep the completion short, ideally 1-5 lines." 引导短补全，代码中添加硬限制——补全超过 10 行时截断到前 10 行，防止过长补全影响 inline 显示体验。
16. Chat panel 代码块渲染优化：`renderMD` 函数从只处理行内代码升级为支持代码块（` ```lang...``` `），用占位符提取代码块后处理剩余文本，避免代码块内换行被 `<br>` 替换，LLM 返回的代码块现在正确渲染为 `<pre><code>` 块。
17. Chat panel markdown 列表支持：`renderMD` 函数新增列表渲染——连续的 `- item`/`* item` 合并为 `<ul><li>...</li></ul>`，连续的 `1. item` 合并为 `<ol><li>...</li></ol>`，CSS 添加 `.msg ul,.msg ol,.msg li` 样式确保列表正确显示。
18. Chat panel markdown 标题/链接支持：`renderMD` 函数新增标题渲染（`# title` → `<h1>` ~ `<h6>`，匹配 `<br>` 前缀确保只在行首识别）和链接渲染（`[text](url)` → `<a href="url">text</a>`，在代码块恢复前执行避免占位符误匹配），CSS 添加 `.msg h1~h6`（按级别递减字号）和 `.msg a`/`a:hover`（复用 `--vscode-textLink-foreground` 主题变量）样式。
19. Inline completion 缩进对齐：新增 `alignIndent(text, currentIndent)` 纯函数，提取当前光标所在行的前导空白，去掉补全每行与 `currentIndent` 相同的前缀，避免 LLM 自带缩进与光标位置缩进叠加（如 4 空格 + 4 空格 = 8 空格）。只处理以 `currentIndent` 开头的行，保留 LLM 故意的更深缩进；空行保持原样。新增 `inlineCompletion.test.ts` 覆盖 14 个边界场景。
20. Chat panel markdown 引用/表格支持：`renderMD` 函数新增引用渲染（`> quote` → `<blockquote>`，匹配连续的 `&gt;` 行合并）和表格渲染（`| a | b |` + `|---|---|` + 数据行 → `<table><thead><tbody>`，检查分隔行只包含 `-`/`:`/`|`/空格才识别为表格），CSS 添加 `.msg blockquote`（左边框 + 背景色，复用 `--vscode-textBlockQuote-*` 主题变量）和 `.msg table/th/td`（边框合并 + 斑马纹）样式。
21. Chat panel markdown 任务列表/分割线支持：`renderMD` 函数新增任务列表渲染（`- [ ] item` → 未勾选 checkbox，`- [x] item` → 勾选 checkbox，在列表替换前处理避免误匹配）和分割线渲染（`---`/`***`/`___` 单独一行 → `<hr>`，匹配 `<br>` 前缀确保只在行首识别），CSS 添加 `.msg hr`（上边框 1px）和 `.msg .task-list`（去除列表标记 + flex 布局 + checkbox 主题色）样式。
22. Chat panel markdown 加粗/斜体/删除线支持：`renderMD` 函数新增删除线渲染（`~~text~~` → `<del>`，非贪婪匹配）、加粗渲染（`**text**` → `<strong>`，先于斜体避免误匹配）、斜体渲染（`*text*` → `<em>`，只支持 `*` 语法不支持 `_` 避免与变量名冲突），CSS 添加 `.msg strong`（font-weight 600）、`.msg em`（italic）、`.msg del`（line-through + opacity 0.7）样式。
23. Chat panel 消息复制按钮：`addMsg` 函数为每条消息添加复制按钮，使用 `navigator.clipboard.writeText(text)` 复制原始文本（非渲染后的 HTML），复制成功显示"已复制"1.5 秒后恢复，失败显示"复制失败"。按钮 `position: absolute` 定位右上角，默认隐藏 hover 时显示，复用 `--vscode-button-secondary*` 主题变量。`.msg` 添加 `position: relative` 提供定位上下文。
24. Chat panel 代码块复制按钮：`addMsg` 函数在设置 innerHTML 后用 `querySelectorAll('pre')` 为每个代码块添加复制按钮，点击复制 `pre code` 的 textContent（优先取 `<code>`，回退到 `pre.textContent`）。`.msg pre` 添加 `position: relative`，`.msg pre code` 添加 `background:none;padding:0` 避免继承行内代码样式，`.msg pre .code-copy-btn` 默认隐藏 hover 时显示 + `z-index:1` 确保覆盖在代码上方。
25. Chat panel 自动滚动优化：新增 `isNearBottom()` 辅助函数（`scrollHeight - scrollTop - clientHeight < 50`，50px 阈值容差），`addMsg` 和流式响应更新（`delta`/`content_delta`）在 `scrollIntoView` 前检查 `isNearBottom()`，只有用户在底部附近时才自动滚动，避免向上查看历史时被打断。权限请求消息保持原滚动逻辑不变（重要交互必须可见）。
26. P0-2 核心闭环完善 — 接受 diff 后自动验证 + 工作流状态栏：`DiffHandler` 类新增 `onAccepted(callback)` 回调机制，`accept()` 在替换内容和关闭 diff editor 后延迟 100ms 调用回调。`ChatPanelProvider` 新增 `addSystemMessage(text)` 方法通过 `{type:'system'}` 消息显示系统消息（不触发 LLM 请求），webview 新增 `system` 类型处理。`extension.ts` 注册回调：获取 `buildEditorContext(editor).validationCommands[0]` 在 Alaric 终端运行，通过 `chatProvider.addSystemMessage` 反馈"✓ 变更已接受，正在运行验证"。新增 `workflowBarItem` 状态栏项（优先级 90），`setWorkflowStatus(status, icon)` 函数在 `fixCode` 时显示"修复中"（`$(tools)`）、`onAccepted` 时显示"验证中"（`$(check)`），30 秒后自动隐藏。
27. Chat panel 本地消息持久化：webview 新增 `messages` 数组（限制 200 条）和 `saveMessages()`/`loadMessages()` 函数，使用 `vscode.getState()`/`vscode.setState()` API 在 webview 重建时保留历史。`addMsg` 添加消息后持久化，`done`/`content_done`/`abort()` 事件更新最后一条 asst 消息的文本为最终流式内容。webview 加载时调用 `loadMessages()` 恢复历史消息（包括重建复制按钮和代码块复制按钮）。工具栏新增"🗑"清空按钮，`clearMessages()` 清空数组、持久化状态和 DOM。
28. Chat panel 消息跨会话持久化：`ChatPanelProvider` 构造函数新增 `_context?: vscode.ExtensionContext` 参数和 `STORAGE_KEY = 'alaric.chatMessages'` 常量。`_loadPersistedMessages()` 从 `workspaceState` 读取 JSON 解析为消息数组，`_savePersistedMessages(messages)` 限制 200 条序列化为 JSON 保存。`resolveWebviewView` 新增 `loadHistory`/`saveHistory` 消息处理。webview 加载时发送 `{type:'loadHistory'}` 请求，收到 `{type:'historyLoaded'}` 后仅当本地 `messages.length === 0` 时恢复（避免覆盖本地历史）。`done`/`content_done`/`abort()`/`clearMessages()` 发送 `{type:'saveHistory', messages}` 同步到 extension 端。`extension.ts` 传入 `context` 给 `ChatPanelProvider`。
29. inline completion 多行补全缩进推断：新增 `inferIndent(text, currentIndent)` 函数，基于"最小公共缩进"重新对齐，保持补全内部的相对缩进。算法：1) 提取所有非空行的最小前导空白 `minIndent`；2) 每行去掉 `minIndent` 前缀；3) 第一行不加 `currentIndent`（InlineCompletionItem 第一行追加到光标位置）；4) 后续行加上 `currentIndent`（作为新行插入时保持缩进）。解决 `alignIndent` 无法处理"LLM 返回缩进与光标位置不一致"的问题（如光标 6 空格，LLM 返回 4 空格基准的代码块）。`provideInlineCompletionItems` 改用 `inferIndent`，保留 `alignIndent` 向后兼容。新增 15 个单元测试覆盖各种缩进场景，测试总数从 77 提升到 92。
30. Chat panel 代码块语法高亮：新增 `highlightCode(code, lang)` 轻量级语法高亮函数，支持 JS/TS/Python/Go 四种语言的关键字、字符串、注释、数字高亮。使用占位符方式按优先级处理（注释 > 字符串 > 关键字 > 数字），避免注释/字符串中的关键字被错误高亮。`HL_KEYWORDS` 对象存储每种语言的关键字列表，默认使用 JavaScript。模板字符串正则表达式使用 `\x60` 转义反引号，避免与外层 TypeScript 模板字符串冲突。`renderMD` 中将代码块的纯转义 HTML 替换为 `highlightCode(code, lang)` 输出。CSS 使用 VS Code 主题变量配色（`.hl-keyword`/`.hl-string`/`.hl-comment`/`.hl-number`），每个样式都有 fallback 颜色。无需引入外部库，无网络依赖，无需修改 CSP。
31. inline completion 触发字符优化：新增 `shouldSkipCompletion(prefix)` 纯函数，在语句/块结束符号后（`;` `}`）、注释行（`//` `#` 开头）和空行跳过补全，避免无效 API 调用。不跳过 `)`/`]`/`.` 后的场景（链式调用/索引访问/链式访问可能性）。`provideInlineCompletionItems` 在 3 字符检查后调用该函数。新增 10 个单元测试覆盖各种触发字符场景，测试总数从 92 提升到 102。
32. inline completion 补全后处理（去重）：新增 `deduplicatePrefix(completion, prefix)` 纯函数，去除 LLM 返回的重复前缀代码。LLM 有时忽略 "do not repeat code before [CURSOR]" 指令，返回的补全开头与光标前已输入的内容重复（如 prefix="const x = "，completion="const x = 1;" → 去重后 "1;"）。安全策略：prefixContent 末尾必须是分隔符（非字母数字下划线），避免误匹配变量名（prefix="x" 不应去重 completion="xyz"）。completion 第一行完全等于 prefixContent 时去掉整行避免空行。`provideInlineCompletionItems` 在截断后、缩进推断前调用该函数。新增 17 个单元测试覆盖各种去重场景。
33. inline completion 补全结果缓存：新增 `cacheKey(prefix, suffix)` 和 `isCacheValid(entry, now, ttl)` 纯函数支持缓存。`cacheKey` 使用 `\u0000` 分隔符避免拼接歧义，限制各部分最多 200 字符。`InlineCompletionProvider` 类新增 `_cache` Map（最多 20 条，LRU 淘汰）和 `_cacheTtl`（5 分钟），在 `provideInlineCompletionItems` 中检查缓存命中直接返回，获取结果后写入缓存。避免相同上下文重复 API 调用，提升响应速度。新增 13 个单元测试（cacheKey 7 个 + isCacheValid 6 个）。
34. inline completion 上下文窗口智能截取：新增 `findContextStartLine(lines, cursorLine, maxLines)` 和 `findContextEndLine(lines, cursorLine, maxLines)` 纯函数，基于空行边界智能截取上下文。空行通常表示函数/代码块之间的分隔，从空行的下一行开始截取能提供更完整的上下文，避免截断在函数中间。前缀最多 50 行（从固定 30 行提升），后缀最多 30 行（从固定 15 行提升）。`provideInlineCompletionItems` 构建行数组后调用这两个函数确定截取范围。新增 16 个单元测试覆盖各种边界场景。测试总数从 102 提升到 148。

参考项目：Nanocoder VS Code diff 预览、Cline、Continue。
验收标准：在 VS Code 内完成“选中错误代码 -> 让 Alaric 修复 -> 看 diff -> 接受 -> 跑验证”的闭环。当前进度：三个任务的第一阶段均已完成，第 4-34 步测试基础设施、review 命令体验优化、DiffHandler 状态管理修复、PowerShell 转义修复、inline completion cancellation 支持、连接状态反馈增强、context 窗口优化、状态栏任务运行指示、刷新频率自适应、prompt 模板优化、补全长度限制、Chat panel 代码块渲染优化、markdown 列表支持、markdown 标题/链接支持、inline completion 缩进对齐、markdown 引用/表格支持、markdown 任务列表/分割线支持、markdown 加粗/斜体/删除线支持、消息复制按钮、代码块复制按钮、自动滚动优化、核心闭环完善（接受 diff 后自动验证 + 工作流状态栏）、本地消息持久化、跨会话消息持久化（workspaceState）、inline completion 多行补全缩进推断、代码块语法高亮、触发字符优化、补全后处理（去重）、补全结果缓存（LRU + TTL）、上下文窗口智能截取（空行边界）已完成（148 个测试），P0-2 验收闭环已打通 + 消息持久化双层 + 缩进推断 + 语法高亮 + 触发字符优化 + 补全质量深化（去重/缓存/智能截取）已实现，后续可继续深化 Chat panel 渲染深化、P1-1 MCP/Skills/Plugin 管理器等方向。

### P1-1：MCP / Skills / Plugin 管理器

目标：把已有扩展底座变成可管理入口，而不是散落在配置和文档里。

具体任务：

1. 在 Web 增加统一扩展页：MCP servers、skills、plugins、custom commands 分区展示。已完成第一阶段。
2. 每个扩展显示来源、启用状态、风险等级、需要的环境变量、最近一次健康检查。已完成安全摘要，不展示 env/header 值。
3. 支持本地 dry-run 验证和禁用/回滚，不自动执行外部写操作。已完成 dry-run；MCP 启停/移除继续复用既有 `MCPTab`。

参考项目：Nanocoder、Pi、Cline MCP Marketplace、Codex skills/plugins。
验收标准：新增一个本地 MCP server 或 skill 时，能在 UI 里看到风险、状态和验证结果。

### P1-2：DeepSeek 长会话专项优化

目标：如果 DeepSeek 是高频自用模型，把成本和长会话稳定性做成明确优势。

具体任务：

1. 记录 DeepSeek 会话的 prompt cache / prefix cache 相关指标，无法直接获取时记录可推导代理指标。已完成第一阶段：`/api/status` 输出 cache read token、cache hit rate、输入 token 和调用次数。
2. 针对长会话保持稳定 system/context 前缀，减少无意义变动。已完成第一阶段：健康面板在缓存命中低或上下文占用高时给出稳定前缀、压缩上下文建议。
3. 在 Cost 面板区分普通 token 成本和 cache 友好路径。已部分覆盖：健康面板已有 cache 友好指标；Cost 面板的费用拆分留作真实使用后的小步深化。

参考项目：Reasonix。
验收标准：同一任务连续多轮时，Alaric 能说明上下文前缀是否稳定、成本是否可控。第一阶段已满足：DeepSeek 长会话区块能显示上下文占用、缓存命中和下一步建议。

### P2-1：主路径继续瘦身

目标：Web 首屏从“全功能工作台”继续收敛成“个人 coding loop”。

具体任务：

1. 默认只展示继续任务、修失败、看变更、跑门禁。已完成第一阶段：任务启动器主卡片收敛为这 4 个动作。
2. 低频功能继续下沉到更多菜单或扩展页。已完成第一阶段：右侧工作区保留 4 个主 tab，其余入口进入分组更多菜单。
3. Inspector 内部按“当前任务相关”和“系统维护”分组。已完成第一阶段：更多菜单分为“当前任务 / 本地能力 / 系统维护”。

参考项目：Papertlab、Nanocoder、zot。
验收标准：新会话首屏 5 秒内能判断下一步该做什么，不需要理解所有面板。第一阶段已满足：空会话中心只突出 4 个 coding loop 主动作，右侧默认展示 Changes。

## 不建议追的方向

1. 不做公开 marketplace、云分享、团队协作和 RBAC。它们适合 OpenHands/Cline，不适合当前私人自用定位。
2. 不为了对齐竞品而重写核心架构。Alaric 已有 Go 后端、React Web、本地 SQLite、MCP/LSP/Run Details，应该小步补强。
3. 不追“全部 provider 同等深度”。自用项目应优先把最常用 provider 做顺。
4. 不把文档扩大成宣传页。仓库文档继续服务维护和执行。

## 推荐执行顺序

1. 编辑闭环强化：先提升每次 AI 改代码的可复盘和可回滚性。
2. VS Code 原生工作流：把最高频编码入口做顺。
3. MCP / Skills / Plugin 管理器：把已有扩展底座产品化。
4. DeepSeek 长会话专项优化：已完成第一阶段，后续根据真实高频使用数据决定是否细分 Cost 面板。
5. Web 主路径瘦身第二阶段：已完成第一阶段，后续只根据真实使用反馈继续收敛，不再为了对标盲目删能力。

## 后续复查

建议每季度复查一次 `awesome-cli-coding-agents` 和 3 个代表项目：

1. oh-my-pi：观察编辑原语、LSP、memory 和 native tool 方向。
2. Nanocoder：观察 local-first、MCP、自定义命令和 VS Code diff 方向。
3. Reasonix：观察 DeepSeek cache-first 和长会话成本方向。

复查只记录可执行差距，不追 stars 或社区热度。
