# 当前性能基线

> 日期：2026-05-29  
> 环境：Windows amd64，Intel Core i7-12700H，Go 1.26.2  
> 命令：`.\scripts\perf-baseline.ps1`

## 用途

这份文档记录当前性能基线，用来判断后续优化是否真的让 Alaric 更快、更稳、更好用。不同机器的绝对数字会有差异，所以这里的数字主要用于本机纵向对比，不作为跨机器硬门禁。

## 当前结果摘要

| 路径 | 当前基线 | 判断 |
|---|---:|---|
| 工作区 1000 文件读取 | 约 1.4ms/op | 可接受，后续重点看 10000 文件和真实 tree API |
| 真实 workspace tree handler | 2000 文件约 16ms/op；10000 文件约 52.5ms/op；10000 文件缓存约 70us/op | 已支持懒加载和短 TTL 缓存；10000 文件场景当前不是最高优先级瓶颈 |
| 真实 workspace search handler | 360 文件冷扫描约 62.7ms/op；10000 文件约 88.9ms/op；10000 文件缓存约 37us/op | 小文件走快速路径，大文件走逐行扫描；同 root+query 的短时间重复查询走 2 秒本地缓存 |
| 真实 workspace file preview handler | 冷预览约 2.18-2.24ms/op，约 185KB/op；重复预览缓存约 90-97us/op | 同 root+path 且 size/mtime 未变化的短时间重复预览走 2 秒本地缓存；Web 保存后清理缓存 |
| 真实 status handler | 最新样本默认冷聚合约 104ms/op；含 diff 约 310ms/op；重复状态缓存约 5us/op | 默认只返回 quick git summary；剩余冷成本主要是 Windows 上单次 `git status` 子进程，diff 行和 last commit 通过 `include_git_diff=1` 按需返回 |
| 真实 session events handler | 冷读取约 0.50-0.58ms/op，约 249KB/op；重复事件缓存约 23-30us/op | 同 session/after/limit 的短时间重复读取走 1 秒本地缓存；写入 run event 后清理缓存 |
| 多 Agent 编排 benchmark | SpawnParallel 2/4/8/16 约 1.4ms 级；RunSequential 约 23ms/op；启用 worktree 后 1000 文件 sync 已从约 10.35s/op 降到约 2.68s/op；1000 文件分段 cleanup_clean 已从约 7.22s/op 降到约 3.07s/op | 纯 fan-out 不是瓶颈；无写工具时跳过 diff 扫描已降低 clean path 成本，worktree pooling 后续重点看 create/remove 是否还能摊薄 |
| 前端 Run Details 聚合/渲染 | 600 事件 pressure smoke 低于 80ms；专项首屏阈值 2.5s；最新 interaction smoke 桌面约 273ms、窄屏约 273ms | 无新事件轮询跳过 `setEvents`；卡片派生摘要使用 `useMemo`；App idle 预取 EventsTab 降低窄屏懒加载尖峰 |
| 前端 Monaco/文件打开 | interaction smoke 桌面 `open-readme-file=95ms`、窄屏 `open-readme-file=293ms` | 文件打开时先展示轻量文本预览，再等待 Monaco 接管；不可编辑、截断、脱敏或大于 120KB 的文件走轻量编辑器 |
| 前端 workspace tab 缓存 | 最多保留 12 个已保存 tab，总内容目标 512KB；interaction smoke 桌面 `open-readme-file=87ms`、窄屏 `open-readme-file=251ms` | 自动淘汰最久未访问的已保存非当前 tab；未保存 tab 不自动淘汰 |
| 前端后台轮询 | settings/events/runtime/message relative-time interval 在 hidden 页面跳过；interaction smoke 桌面 `open-readme-file=99ms`、窄屏 `open-readme-file=300ms` | 页面恢复 visible 时补一次刷新，减少长时间后台空转 |
| 前端 SSE/poll fallback | poll fallback 有统一 stop 句柄；interaction smoke 桌面 `open-readme-file=96ms`、窄屏 `open-readme-file=302ms` | 手动 abort、切换 session、新会话会同时停止 SSE 和 fallback poll |
| 前端 stream batching | delta/thinking 100ms 批量刷新，2048 字符提前 flush；interaction smoke 桌面 `open-readme-file=62ms`、窄屏 `open-readme-file=249ms` | 减少长输出任务中频繁 token 追加造成的消息列表重渲染 |
| 前端消息列表 memo 边界 | 消息行使用 `React.memo`，可见列表派生计算使用 `useMemo`；interaction smoke 桌面 `open-readme-file=67ms`、窄屏 `open-readme-file=264ms` | 减少长会话中非流式旧消息被父列表更新牵连重渲染 |
| 前端 Markdown 渲染缓存边界 | Markdown renderer 和代码块使用 `React.memo`，插件和 components 映射为模块级常量；interaction smoke 桌面 `open-readme-file=82ms`、窄屏 `open-readme-file=271ms` | 减少长会话旧消息在父组件刷新时重复 Markdown 解析和代码行拆分 |
| 前端长代码块渲染上限 | 代码块默认最多渲染 400 行，可展开完整内容；interaction smoke 桌面 `open-readme-file=87ms`、窄屏 `open-readme-file=291ms` | 避免超长代码块默认生成大量行号和高亮节点，复制仍保留完整源码 |
| 前端聊天输入区渲染边界 | `InputArea` 和 `useComposerSubmit` 使用细粒度 store selector，附件预览使用 `React.memo`；interaction smoke 桌面 `open-readme-file=67ms`、窄屏 `open-readme-file=252ms` | 减少 stream 内容更新对输入栏和附件预览的牵连重渲染 |
| 前端 ChatView 自动滚动 | 自动滚动使用 `requestAnimationFrame` 合并，stream 更新使用 `auto` 滚动；interaction smoke 桌面 `open-readme-file=77ms`、窄屏 `open-readme-file=234ms` | 减少 stream 批次触发重复 smooth scroll 和布局调度 |
| 前端 session 空状态订阅 | `SessionTabs` 和 `OnboardingWizard` 只订阅 `messages.length`；interaction smoke 桌面 `open-readme-file=78ms`、窄屏 `open-readme-file=245ms` | 减少 stream 内容更新对顶部 session 区和 onboarding 判断的牵连重渲染 |
| 前端 SessionTabs 派生 memo | `SessionTabs` 使用 `React.memo`，recent/current/summary 派生数据使用 `useMemo`；interaction smoke 桌面 `open-readme-file=78ms`、窄屏 `open-readme-file=258ms` | 减少顶部栏父级重渲染和 session 列表切片/查找重复计算 |
| 前端 TaskLauncher 模板 memo | 空状态模板区和单个模板卡片使用 `React.memo`，翻译后的模板数据使用 `useMemo`；interaction smoke 桌面 `open-readme-file=83ms`、窄屏 `open-readme-file=247ms` | 减少空会话首屏和语言切换时模板卡片重复构造成本 |
| 前端输入区辅助组件订阅 | `ContextQuickInsert` 点击时读取 input，`ContextHints` 拆分 workspace selector，按钮子树使用 `React.memo`；interaction smoke 桌面 `open-readme-file=75ms`、窄屏 `open-readme-file=256ms` | 减少输入变化和 workspace store 无关字段变化对辅助提示条的牵连重渲染 |
| 前端消息 hover/右键菜单渲染边界 | `MessageHoverActions` 使用 `React.memo`，hover 显隐改为 CSS group-hover，`MessageContextMenu` actions 使用 `useMemo`；interaction smoke 桌面 `open-readme-file=78ms`、窄屏 `open-readme-file=268ms` | 减少消息 hover、右键菜单和复制/重发操作对消息块主体的牵连更新 |
| 前端工具结果/thinking 渲染边界 | `ToolCard`、`ToolResultRenderer` 和 `ThinkingBlock` 使用 `React.memo`，工具参数摘要、thinking 截断和工具结果统计使用 `useMemo`；interaction smoke 桌面 `open-readme-file=79ms`、窄屏 `open-readme-file=242ms` | 减少工具结果折叠/展开、长工具输出和 thinking 更新时的重复字符串处理 |
| 前端工具结果长输出上限 | 工具结果默认最多渲染前 400 行，长 bash/search/git/file/diff 输出提供显示全部入口；interaction smoke 桌面 `open-readme-file=87ms`、窄屏 `open-readme-file=285ms` | 避免展开长工具结果时一次生成过多 DOM 节点 |
| 前端 LeftTree 会话分组派生 memo | `LeftTree` 拆分 session store selector，归档查找使用 memo Set，搜索过滤、日期分组和 active section 使用 `useMemo`；interaction smoke 桌面 `open-readme-file=83ms`、窄屏 `open-readme-file=368ms` | 减少 session 较多时左侧栏分组、归档计数和 section 查找重复计算 |
| 前端 CommandCenter 关闭态派生跳过 | 命令中心关闭时跳过 session/workspace/static/workbench/allItems/filtered 派生列表，组件使用 `React.memo`；interaction smoke 桌面 `open-readme-file=93ms`、窄屏 `open-readme-file=271ms` | 减少命令中心未打开时对 session 列表和 workspace tree 的重复映射 |
| 前端 Header 当前会话派生 memo | `Header`、`ModelSelector` 和 `StatusDot` 使用 `React.memo`，当前 session 查找和模型 label 查找使用 `useMemo`；interaction smoke 桌面 `open-readme-file=128ms`、窄屏 `open-readme-file=269ms` | 减少顶部栏在 session 列表变化时的当前会话查找和模型文案派生成本 |
| 前端 ModelSelector session 订阅粒度 | `ModelSelector` 在 session store selector 内直接派生当前模型，不再订阅完整 `sessions` 后在组件内查找；interaction smoke 桌面 `open-readme-file=89ms`、窄屏 `open-readme-file=275ms` | 减少非当前 session 更新对顶部模型选择器的牵连重渲染 |
| 前端 StatusBar 快捷键/状态派生 memo | `StatusBar` 使用 `React.memo`，diagnostics 计数、运行状态文案、快捷键格式化和终端 title 使用 `useMemo`；interaction smoke 桌面 `open-readme-file=88ms`、窄屏 `open-readme-file=263ms` | 减少底部栏常驻显示的快捷键格式化和状态文案重复计算 |
| 前端 RightContext 工作区 tab 派生 memo | `RightContext` 拆分 workspace store selector，active tab、终端提示、编辑器 handler 和可见 tab 描述使用 `useMemo/useCallback`；interaction smoke 桌面 `open-readme-file=95ms`、窄屏 `open-readme-file=309ms` | 减少右侧工作区面板在文件切换/保存时的重复查找和渲染 |
| 前端 TabBar tab 列表 memo | `TabBar` 拆分 workspace store selector，tab 列表和单 tab 按钮使用 `useMemo/React.memo`，激活/关闭 handler 使用 `useCallback`；interaction smoke 桌面 `open-readme-file=86ms`、窄屏 `open-readme-file=299ms` | 减少打开文件较多时顶部文件标签列表的重复 `Object.entries` 和渲染 |
| 前端 ContextHints 派生 memo | `ContextHints` 可见提示切片、tab stats、diagnostics 计数和按钮点击 handler 使用 `useMemo/useCallback`，tab/diagnostics 统计改为单次 reduce；interaction smoke 桌面 `open-readme-file=91ms`、窄屏 `open-readme-file=277ms` | 减少输入区上下文提示在文件 tab/诊断变化时的重复提示列表构造 |
| 前端 DigestTab openTabs selector 收敛 | `DigestTab` 只订阅 `openTabs`，tab name 列表使用 `useMemo`，组件使用 `React.memo`；interaction smoke 桌面 `open-readme-file=124ms`、窄屏 `open-readme-file=336ms` | 减少 Review/Digest 面板对完整 workspace store 的订阅和摘要重复计算 |
| 前端 ChangesTab 列表派生 memo | `ChangesTab` 使用 `React.memo`，change row 数据、diff handler 和单文件行组件使用 `useMemo/useCallback/React.memo`；interaction smoke 桌面 `open-readme-file=86ms`、窄屏 `open-readme-file=241ms` | 减少变更面板在刷新 diff 时的摘要和风险提示重复构造 |
| 前端 ChronicleTab 分类/筛选 memo | `ChronicleTab` 使用 `React.memo`，分类 ID 模块级常量，日期分组和常用 handler 使用 `useMemo/useCallback`；interaction smoke 桌面 `open-readme-file=89ms`、窄屏 `open-readme-file=266ms` | 减少历史记录面板在分类切换时的重复过滤和格式化 |
| 前端 TriggerHistoryPanel 摘要派生 memo | `TriggerHistoryPanel` 保持 named memo export，状态 key 模块级常量，状态计数、可见触发列表、下一步动作标签和预览块使用 `useMemo/useCallback/React.memo`；interaction smoke 桌面 `open-readme-file=103ms`、窄屏 `open-readme-file=315ms` | 减少触发历史面板状态计数和标签文案重复构造 |
| 前端 RunDeliverySummary 状态 chip 派生 memo | `RunDeliverySummary` 保持 named memo export，整体状态和 chip 列表使用 `useMemo`，单个状态标签使用 `React.memo`；interaction smoke 桌面 `open-run-details=453ms`、窄屏 `open-run-details=912ms` | 减少 Run Details 交付摘要状态标签重复计算和子树渲染 |
| 前端 RunOutcomeOverview 问题/状态派生 memo | `RunOutcomeOverview` 保持 named memo export，验证状态、问题卡片、可见下一步/风险/变更/推荐验证切片使用 `useMemo`，列表行使用 `React.memo`；interaction smoke 桌面 `open-run-details=311ms`、窄屏 `open-run-details=875ms` | 减少 Run Details 结果概览问题列表和状态展示重复计算 |
| 前端 RunRetryPolicySummary 策略项派生 memo | `RunRetryPolicySummary` 保持 named memo export，最近策略、重试次数、决策状态和 chip 列表使用 `useMemo`，单个 chip 使用 `React.memo`；interaction smoke 桌面 `open-run-details=345ms`、窄屏 `open-run-details=824ms` | 减少 Run Details 重试策略摘要状态标签和原因列表重复计算 |
| 前端 RunValidationSummary 验证结果派生 memo | `RunValidationSummary` 保持 named memo export，验证结果、可见结果、计数摘要和整体状态使用 `useMemo`，单条验证结果使用 `React.memo`；interaction smoke 桌面 `open-run-details=425ms`、窄屏 `open-run-details=1014ms` | 减少 Run Details 验证摘要状态标签和结果列表重复计算 |
| 前端 RunValidationEvidence 验证证据派生 memo | `RunValidationEvidence` 保持 named memo export，推荐/执行/跳过列表、状态标签和组内可见项使用 `useMemo`，单条证据使用 `React.memo`；interaction smoke 桌面 `open-run-details=413ms`、窄屏 `open-run-details=976ms` | 减少 Run Details 验证证据推荐/执行列表和状态标签重复计算 |
| 前端 RunCloudManifestSummary 云端清单派生 memo | `RunCloudManifestSummary` 保持 named memo export，环境变量、清单统计、审批项、request envelope 标签和 denied 文件列表使用 `useMemo/React.memo`；interaction smoke 桌面 `open-run-details=522ms`、窄屏 `open-run-details=801ms` | 减少 Run Details 云端清单摘要状态标签、缺失项和环境变量列表重复计算 |
| 前端 RunEvidenceTabs 证据 tab 派生 memo | `RunEvidenceTabs` 保持 named memo export，tab 列表、活跃 tab、timeline/files/diff 可见切片和 duration chart 使用 `useMemo/React.memo`；interaction smoke 桌面 `open-run-details=320ms`、窄屏 `open-run-details=761ms` | 减少 Run Details 证据 tab 列表、活跃项和子面板重复计算 |
| 前端 RunDetailsCard 任务事件 chip 派生 memo | `RunDetailsCard` 保持 named memo export，header 状态、task event chips、审计导出 handler 和 retry summary 使用 `useMemo/useCallback/React.memo`；interaction smoke 桌面 `open-run-details=540ms`、窄屏 `open-run-details=758ms` | 减少 Run Details 顶层卡片任务事件标签和导出状态重复计算 |
| 前端 EventsTab Run Details 列表项派生 memo | `EventsTab` 使用 `React.memo`，可见 run/event 切片、展开 run fallback、run card item 和 event row 使用 `useMemo/useCallback/React.memo`；interaction smoke 桌面 `open-run-details=351ms`、窄屏 `open-run-details=873ms` | 减少事件轮询和 run 列表刷新时的 run 卡片摘要、展开状态和分组列表重复计算 |
| 单文件大文本搜索 | 约 0.8ms/op，约 3MB/op | 可接受，但内存分配提示后续需要避免重复整文件读入 |
| 会话创建 | 约 0.15ms/op | 可接受 |
| 消息写入 | 约 1.4ms/op | 可接受，后续需要压测大量历史消息 |
| 长会话消息写入 | 约 1.2ms/op，约 2.6KB/op | 已改为增量维护 `message_count`，避免每条消息全量 `COUNT(*)` |
| 大事件日志读取 | 约 0.45ms/op，约 169KB/op | 读取 100 条事件可接受，后续重点看 Run Details 聚合层 |
| token 估算 | 约 0.05ms/op，0 alloc | 很轻 |
| compaction summary | 约 0.03ms/op，约 85KB/op | 可接受 |
| patch 大文件 apply | 约 0.34ms/op，约 508KB/op | 当前不是瓶颈 |
| atomic write 10KB | 约 1.45ms/op | 可接受，受文件系统影响较大 |

## 建议阈值

- 工作区 tree/search 后续如果进入 10000 文件场景，应优先观察 P95 耗时和内存分配，而不是只看单次平均值。
- DB 会话和消息路径已补第一组压力 benchmark；后续重点看 Run Details 聚合层和前端渲染，而不是继续盲目改底层 DB。
- workspace handler benchmark 已纳入 `perf-baseline.ps1`，后续应把 tree/search 的本机结果追加到本文件。
- 2026-06-01 focused benchmark 已优化 `BenchmarkHandleWorkspaceTreeLargeDirectory`：从约 15.6-16.4ms/op、5.30MB/op、23758 allocs/op 降到约 10.6-12.1ms/op、5.13MB/op、23749 allocs/op。主要变化是 `/api/workspace/tree` 大目录只维护前 `webWorkspaceDirEntryLimit` 个排序候选项，并延迟到输出时读取 `DirEntry.Info()`。
- 2026-06-02 focused benchmark 增加 workspace search 短 TTL 缓存：冷扫描 `BenchmarkHandleWorkspaceSearchLargeWorkspace` 约 31.6-35.3ms/op，重复查询 `BenchmarkHandleWorkspaceSearchLargeWorkspaceCached` 约 9.7-11.9us/op、约 8.8KB/op、26 allocs/op。缓存只按 `root+query` 保留 2 秒，用于吸收前端连续相同搜索请求。
- 2026-06-02 focused benchmark 增加 workspace file preview 短 TTL 缓存：冷预览 `BenchmarkHandleWorkspaceFilePreview` 约 2.18-2.24ms/op，重复预览 `BenchmarkHandleWorkspaceFilePreviewCached` 约 90-97us/op、约 22KB/op、40 allocs/op。缓存按 `root+path+size+mtime` 命中，并在 Web 保存后清理。
- 2026-06-02 focused benchmark 增加 status GET 短 TTL 缓存：冷聚合 `BenchmarkHandleStatus` 约 0.52-0.58s/op，重复状态 `BenchmarkHandleStatusCached` 约 9-11us/op、约 25KB/op、20 allocs/op。缓存按 `session_id` 命中 1 秒，POST 记忆动作后清理。
- 2026-06-27 status 冷聚合复测：`BenchmarkHandleStatusBreakdown` 10x 样本中，`gitSummaryQuick` 约 98ms/op，`gitSummaryQuickServerCached` 约 80ns/op，`gitSummaryWithDiff` 约 332ms/op，`localEnvColdTools` 约 80ms/op，普通 `localEnv` 约 5.5us/op；整体 `BenchmarkHandleStatus` 约 104ms/op，`BenchmarkHandleStatusWithGitDiff` 约 310ms/op，`BenchmarkHandleStatusCached` 约 5us/op。结论：默认冷路径已主要受一次 `git status --porcelain=v1 -b` 子进程固定成本影响；短期不为几十毫秒引入复杂 stale 语义或牺牲默认 git 信息完整度。
- 2026-06-27 status with-diff 聚焦优化：`include_git_diff=1` 的完整 git summary 现在只对 status 可见 changed files 追加 pathspec 后运行 `git diff -- <paths>` / `git diff --cached -- <paths>`，避免为最终不会展示的文件解析全仓库 diff。3x focused 样本中 `gitSummaryWithDiff` 从改前约 341ms/op 降到约 308ms/op；默认 quick 路径仍保持约 88-111ms/op，主要受单次 git status 子进程固定成本影响。
- 2026-06-02 focused benchmark 增加 session events 短 TTL 缓存：冷读取 `BenchmarkHandleSessionEvents` 约 0.50-0.58ms/op，重复读取 `BenchmarkHandleSessionEventsCached` 约 23-30us/op、约 51KB/op、32 allocs/op。缓存按 `session_id+after+limit` 命中 1 秒，写入 run event 后清理。
- 2026-06-02 前端 Run Details 聚合优化：EventsTab 通过 `sessionEventsSignature(session_id, events, latest_position)` 判断事件集是否变化；无新事件时不再 `setEvents`，避免 5 秒轮询重复触发 `buildRunDetails` 和卡片重渲染。
- 2026-06-02 前端 Run Details 卡片渲染优化：`RunDetailsCard` 对 context groups 和 delivery summary 使用 `useMemo`；`smoke:run-details` 增加首屏 2.5s 阈值；`smoke:interaction-performance` 复跑数据为桌面 open-run-details 215ms、窄屏 896ms。
- 2026-06-02 前端 Monaco/文件打开优化：`RightContext` 和 `WorkspaceTab` 预热 Monaco；`MonacoEditor` 在内核加载期间先显示轻量 textarea 预览。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 86ms、窄屏 262ms。
- 2026-06-02 前端大文件轻量编辑器保护：工作区 tab 保留 `/api/workspace/file` 元数据；不可编辑、截断、脱敏或大于 120KB 的文件跳过 Monaco 模型创建，直接使用轻量 textarea 预览。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 95ms、窄屏 293ms。
- 2026-06-02 前端文件 tab 缓存上限：`workspaceStore` 打开文件时自动收敛已保存 tab，最多 12 个、总内容目标 512KB；未保存 tab 和当前 tab 不自动淘汰。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 87ms、窄屏 251ms。
- 2026-06-02 前端后台轮询收敛：settings 30 秒刷新、Events 5 秒轮询、Runtime 15 秒轮询和 MessageList 30 秒相对时间刷新在 hidden 页面跳过，恢复 visible 时补一次刷新。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 99ms、窄屏 300ms。
- 2026-06-02 前端 SSE/poll 生命周期收敛：`pollEvents` 返回可停止句柄，`createStreamLifecycleHandle` 统一管理 SSE abort 和 fallback poll stop；手动 abort、切换 session、新会话会同时停止 SSE 和 fallback poll。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 96ms、窄屏 302ms。
- 2026-06-02 前端 stream batching：delta flush 从 50ms 调整为 100ms，并新增 2048 字符提前 flush；thinking 事件同样走 100ms/2048 字符 batching。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 62ms、窄屏 249ms。
- 2026-06-02 前端消息列表 memo 边界：`MessageBlock` 使用 `React.memo`，按稳定 `msg` 对象引用和 `relativeTimeTick` 判断是否重渲染；`MessageList` 的可见消息切片和搜索过滤收进 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 67ms、窄屏 264ms。
- 2026-06-02 前端 Markdown 渲染缓存边界：`MarkdownRenderer` 和 `CodeBlock` 使用 `React.memo`，`rehypePlugins` 和 `components` 映射提升为模块级常量，代码行拆分使用 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 82ms、窄屏 271ms。
- 2026-06-02 前端长代码块渲染上限：`CodeBlock` 默认最多渲染前 400 行，header 可展开完整内容；复制按钮仍复制完整 `code`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 87ms、窄屏 291ms。
- 2026-06-02 前端聊天输入区渲染边界：`InputArea` 和 `useComposerSubmit` 从无 selector 的 `useChatStore()` 改为细粒度 selector；`ComposerInputBar` 和附件预览使用 `React.memo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 67ms、窄屏 252ms。
- 2026-06-02 前端 ChatView 自动滚动降频：`ChatView` 订阅消息数量和最后消息滚动签名，滚动通过 `requestAnimationFrame` 合并；stream 内容追加时使用 `auto` 而非重复 `smooth`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 77ms、窄屏 234ms。
- 2026-06-02 前端 session 空状态订阅边界：`SessionTabs` 和 `OnboardingWizard` 从完整 `messages` 数组订阅改为 `messages.length`；`SessionTabs` 也拆分 session store selector。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 78ms、窄屏 245ms。
- 2026-06-02 前端 SessionTabs 派生 memo：`SessionTabs` 使用 `React.memo`，recent sessions、current session 和当前 session 消息计数文案使用 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 78ms、窄屏 258ms。
- 2026-06-02 前端 TaskLauncher 模板 memo：`TaskLauncher` 和 `TaskLauncherCard` 使用 `React.memo`，翻译后的模板 label/prompt/desc 使用 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 83ms、窄屏 247ms。
- 2026-06-02 前端输入区辅助组件订阅边界：`ContextQuickInsert` 不再订阅 `input`，点击时读取当前输入；`ContextHints` 拆分 `openTabs/diagnostics` selector，hints 派生和按钮子树使用 memo。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 75ms、窄屏 256ms。
- 2026-06-02 前端消息 hover/右键菜单渲染边界：`MessageBlock` 移除 hover state，hover 操作显隐改由 CSS group-hover 控制；`MessageHoverActions` 和 `MessageContextMenu` 使用 memo，右键菜单 actions 使用 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 78ms、窄屏 268ms。
- 2026-06-02 前端工具结果/thinking 渲染边界：`ToolCard`、`ToolResultRenderer` 和 `ThinkingBlock` 使用 `React.memo`；工具参数摘要、thinking 截断、行数统计、匹配数、diff 加减统计和默认截断收进 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 79ms、窄屏 242ms。
- 2026-06-02 前端工具结果长输出上限：`ToolResultRenderer` 新增 `MAX_RENDERED_TOOL_LINES=400`；bash/search/git/file/diff 输出默认只渲染前 400 行，并通过 `HiddenLinesToggle` 保留显示全部入口。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 87ms、窄屏 285ms。
- 2026-06-02 前端 LeftTree 会话分组派生 memo：`LeftTree` 拆分 session store selector；`archivedSet/archivedCount/filtered/groupedSessions/activeSection` 使用 `useMemo`，`LeftTree` 使用 memo 导出。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 83ms、窄屏 368ms。
- 2026-06-02 前端 CommandCenter 关闭态派生跳过：`CommandCenter` 使用 memo 导出；关闭时 `sessionData/workspaceData/staticCommands/workbenchCommands/allItems/filtered` 直接返回空数组，避免常驻组件在未打开时仍映射 session 和 flatten workspace tree。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 93ms、窄屏 271ms。
- 2026-06-02 前端 Header 当前会话派生 memo：`Header`、`ModelSelector` 和 `StatusDot` 使用 memo；当前 session 查找、模型 label 查找和模型选择 handler 分别使用 `useMemo/useCallback`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 128ms、窄屏 269ms。
- 2026-06-02 前端 ModelSelector session 订阅粒度：`ModelSelector` 当前模型值改为在 `useSessionStore` selector 内按 `currentSessionId` 派生，不再把完整 `sessions` 数组作为组件订阅值；选中标记修复为 `[selected]`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 89ms、open-run-details 643ms，窄屏 open-readme-file 275ms、open-run-details 933ms。
- 2026-06-02 前端 StatusBar 快捷键/状态派生 memo：`StatusBar` 使用 memo 导出；diagnostics 计数从两次 `filter` 改为一次 memoized `reduce`，运行状态文案、命令中心快捷键、终端快捷键和终端 title 收进 `useMemo`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 88ms、open-run-details 395ms，窄屏 open-readme-file 263ms、open-run-details 841ms。
- 2026-06-02 前端 RightContext 工作区 tab 派生 memo：`RightContext` 使用 memo 导出；workspace store 拆成 `openTabs/activeTab/diagnostics/updateTabContent` selector，`hasOpenTabs`、`activeWorkspaceTab`、终端提示、编辑器 handler 和可见 tab 描述收进 `useMemo/useCallback`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 95ms、open-run-details 592ms，窄屏 open-readme-file 309ms、open-run-details 964ms。
- 2026-06-02 前端 TabBar tab 列表 memo：`TabBar` 使用 memo 导出；workspace store 拆成 `openTabs/activeTab/closeTab/activateTab` selector，tab 列表只在 `openTabs` 变化时派生为 `filename/saved`，单个 tab 按钮使用 memo 和稳定 handler。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 86ms、open-run-details 432ms，窄屏 open-readme-file 299ms、open-run-details 892ms。
- 2026-06-03 前端 ContextHints 派生 memo：`ContextHints` 可见前三条提示收进 `visibleHints` memo；`buildContextHints` 中 tab 分类从多次 `filter` 改为一次 `tabs.reduce`，diagnostics 错误计数改为 `reduce`，提示按钮点击 handler 使用 `useCallback`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 91ms、open-run-details 407ms，窄屏 open-readme-file 277ms、open-run-details 901ms。
- 2026-06-03 前端 DigestTab openTabs selector 收敛：`DigestTab` 从完整 `useWorkspaceStore()` 改为只订阅 `openTabs`，打开 tab 名称列表收进 `useMemo`，组件使用 memo 导出。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 124ms、open-run-details 489ms，窄屏 open-readme-file 336ms、open-run-details 1063ms。
- 2026-06-03 前端 ChangesTab 列表派生 memo：`ChangesTab` 使用 memo 导出；变更文件行数据收进 `changeRows` memo，diff 加载 handler 使用 `useCallback`，单个文件行拆成 `memo(ChangeRow)`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 86ms、open-run-details 441ms，窄屏 open-readme-file 241ms、open-run-details 826ms。
- 2026-06-03 前端 ChronicleTab 分类/筛选 memo：`ChronicleTab` 使用 memo 导出；分类 ID 提升为模块级 `CHRONICLE_CATEGORIES`，日期分组收进 `groupedEntries` memo，展开、刷新和生成摘要 handler 使用 `useCallback`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 89ms、open-run-details 358ms，窄屏 open-readme-file 266ms、open-run-details 866ms。
- 2026-06-03 前端 TriggerHistoryPanel 摘要派生 memo：`TriggerHistoryPanel` 保持 named memo export；触发状态 key 提升为模块级 `TRIGGER_STATUS_KEYS`，状态计数卡片、可见触发列表和下一步动作标签收进 `useMemo`，预览/启动 handler 与预览块使用稳定 memo 边界。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 103ms、open-run-details 580ms，窄屏 open-readme-file 315ms、open-run-details 959ms。
- 2026-06-03 前端 RunDeliverySummary 状态 chip 派生 memo：`RunDeliverySummary` 保持 named memo export；整体状态文案/颜色收进 `overallStatus` memo，验证、证据、云端、握手和 diff 文件数 chip 通过 `buildDeliveryChips` 集中派生后收进 `chips` memo，单个 chip 使用 `memo(DeliveryChip)`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 94ms、open-run-details 453ms，窄屏 open-readme-file 293ms、open-run-details 912ms。
- 2026-06-03 前端 RunOutcomeOverview 问题/状态派生 memo：`RunOutcomeOverview` 保持 named memo export；验证状态文案/颜色收进 `validationStatusMeta` memo，问题卡片收进 `issueCards` memo，下一步、风险、变更文件和推荐验证可见切片收进 memo，问题卡片、风险行、变更文件行和推荐验证项使用稳定 memo 边界。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 78ms、open-run-details 311ms，窄屏 open-readme-file 265ms、open-run-details 875ms。
- 2026-06-03 前端 RunRetryPolicySummary 策略项派生 memo：`RunRetryPolicySummary` 保持 named memo export；最近策略、重试启动次数、策略决策状态文案和 chip 列表收进 `useMemo`，重试启动次数从 `filter` 改为 memoized `reduce`，cause、source item、自动重试、重试次数和验证状态 chip 通过 `buildRetryPolicyChips` 集中派生，单个 chip 使用 `memo(Chip)`。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 78ms、open-run-details 345ms，窄屏 open-readme-file 247ms、open-run-details 824ms。
- 2026-06-03 前端 RunValidationSummary 验证结果派生 memo：`RunValidationSummary` 保持 named memo export；验证结果数组、前 4 条可见结果、计数摘要和整体状态文案收进 `useMemo`，单条验证结果拆成 `memo(ValidationResultRow)` 并在行内 memo 化状态文案。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 82ms、open-run-details 425ms，窄屏 open-readme-file 270ms、open-run-details 1014ms。
- 2026-06-03 前端 RunValidationEvidence 验证证据派生 memo：`RunValidationEvidence` 保持 named memo export；recommended、executed、skipped 三组证据列表和整体状态文案收进 `useMemo`，组内前 4 条可见列表收进 `visibleItems` memo，单条证据拆成 `memo(ValidationEvidenceItemRow)` 并在行内 memo 化状态文案。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 93ms、open-run-details 413ms，窄屏 open-readme-file 269ms、open-run-details 976ms。
- 2026-06-03 前端 RunCloudManifestSummary 云端清单派生 memo：`RunCloudManifestSummary` 保持 named memo export；环境变量可见项、清单统计、denied 文件、整体状态文案、审批项标签和 request envelope 标签收进 `useMemo`，`DeniedFiles` 和 `DecisionList` 改为 memo 子组件并在内部 memo 化可见列表。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 67ms、open-run-details 522ms，窄屏 open-readme-file 273ms、open-run-details 801ms。
- 2026-06-03 前端 RunEvidenceTabs 证据 tab 派生 memo：`RunEvidenceTabs` 保持 named memo export；tab 列表、活跃 tab fallback、timeline/files/diff 可见切片收进 `useMemo`，timeline 行、文件证据行、diff 文件、tab 按钮和 duration chart 拆成 memo 子组件，diff 文件行内容和 duration 总耗时也收进 memo。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 64ms、open-run-details 320ms，窄屏 open-readme-file 203ms、open-run-details 761ms。
- 2026-06-03 前端 RunDetailsCard 任务事件 chip 派生 memo：`RunDetailsCard` 保持 named memo export；顶部状态颜色/文案、任务事件状态 chip 列表和审计导出 handler 收进 `useMemo/useCallback`，任务事件状态标签拆成 `memo(TaskEventStatusChip)`，重试摘要块拆成 `memo(RetrySummaryBlock)` 并在内部 memo 化状态和摘要文案。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 100ms、open-run-details 540ms，窄屏 open-readme-file 237ms、open-run-details 758ms。
- 2026-06-03 前端 EventsTab Run Details 列表项派生 memo：`EventsTab` 使用 memo 默认导出；Run Details 可见卡片、普通事件可见行和展开 run fallback 收进 `useMemo`，展开切换逻辑收进 callback，单个 Run Details 卡片和普通事件行拆成 memo 子组件，事件摘要在行内 memo 化。`smoke:interaction-performance` 复跑数据为桌面 open-readme-file 79ms、open-run-details 351ms，窄屏 open-readme-file 260ms、open-run-details 873ms。
- 2026-06-12 前端 EventsTab 普通事件行 props 收敛：`EventRow` 不再接收整块事件模型对象，改为接收 `position`、`summary`、`iconKind` primitive props，避免 API 返回新对象时未变化事件行被浅比较牵连重渲染。`smoke:interaction-performance` 本轮通过；桌面 open-run-details 1004ms、窄屏 open-run-details 1516ms，存在本机波动，作为趋势样本记录。
- 2026-06-12 前端性能测量体系：`EventsTab` 普通事件行模型抽为 `buildEventRowModels` 并补稳定性测试；`smoke:interaction-performance` 支持 `ALARIC_SMOKE_REPEAT` 多轮采样，repeat=3 时输出 median。本轮 repeat=3 median：桌面 open-readme-file 852ms、open-run-details 552ms，窄屏 open-readme-file 848ms、open-run-details 1058ms。
- 2026-06-12 前端文件打开首屏预览：`RightContext` 和 `RightPanel` 的 Monaco lazy fallback 改为显示当前文件内容，避免 Suspense 加载 MonacoEditor chunk 时用 `Loading editor` 挡住文件内容。repeat=3 median：桌面 open-readme-file 62ms、open-run-details 509ms，窄屏 open-readme-file 64ms、open-run-details 1115ms。
- 2026-06-12 右侧高频面板预取：`smoke:interaction-performance` 窄屏路径去掉固定等待并改为 DOM 可见等待；`RightContext` 空闲时预取 `WorkspaceTab` 和 `EventsTab`。repeat=3 median：桌面 open-workspace-panel 924ms、open-readme-file 62ms、open-run-details 190ms；窄屏 open-workspace-panel 928ms、open-readme-file 51ms、open-run-details 818ms。主入口约 128.72kB，较上一轮增加约 0.42kB。
- 2026-06-12 WorkspaceTab 立即预取：`WorkspaceTab` 挂载后立即预取，`EventsTab` 仍保留 idle 预取。repeat=3 median：桌面 open-workspace-panel 428ms、open-readme-file 59ms、open-run-details 193ms；窄屏 open-workspace-panel 1031ms、open-readme-file 59ms、open-run-details 671ms。
- 2026-06-12 窄屏侧栏动效提速：`.mobile-panel` transform 动画从 250ms 降到 150ms，并添加 `will-change: transform`。repeat=3 median：窄屏 mobile-open-sidebar 165ms、open-workspace-panel 750ms、open-readme-file 60ms、open-run-details 493ms；桌面 open-run-details 178ms。
- 2026-06-12 性能优化阶段收口：`personal-quick-check.ps1 -FastOnly` 通过；最终 repeat=3 median：桌面 initial-load 262ms、select-session 128ms、open-workspace-panel 930ms、open-readme-file 59ms、open-run-details 193ms；窄屏 initial-load 283ms、mobile-open-sidebar 157ms、select-session 185ms、open-workspace-panel 759ms、open-readme-file 54ms、open-run-details 476ms。
- 2026-06-12 工作区首开细分与根目录树预取：`smoke:interaction-performance` 增加 `ALARIC_SMOKE_DETAIL=1` 子指标，定位桌面 `open-workspace-panel` 主要成本在 `workspace.wait-readme`。`RightContext` 预载 `WorkspaceTab` 时同步预取 `/workspace/tree?depth=1`，`WorkspaceTab` 挂载后复用模块级请求结果。repeat=3 detail median：桌面 open-workspace-panel 489ms、workspace.click-tab 166ms、workspace.wait-readme 323ms、open-readme-file 61ms、open-run-details 242ms；窄屏 open-workspace-panel 756ms、workspace.mobile-sidebar 138ms、workspace.click-tab 250ms、workspace.select-root 48ms、workspace.wait-readme 320ms、open-readme-file 58ms、open-run-details 534ms。
- 2026-06-21 性能基线复跑（方向一，见 [PERFORMANCE_NEXT_ROUND_PLAN.md](PERFORMANCE_NEXT_ROUND_PLAN.md)）。环境：Windows 10.0.26220，i7-12700H，Go 1.26.2。复跑过程中出现系统资源不足（`Insufficient system resources exist to complete the requested service`），导致 `internal/app` 首次编译失败，单独重跑后成功。后端 benchmark 内存分配数据全部与基线一致，耗时数据受 I/O 性能下降影响普遍偏高（tree/search/file preview），但 status 冷聚合反而更快。前端 smoke `open-workspace-panel` 大幅改善。

  后端 benchmark 关键数据（`-benchtime 1s -count 1`）：
  - `internal/app`：HandleSessionEvents 0.58ms/op（基线 0.50-0.58ms，一致）、HandleSessionEventsCached 26.7us/op（基线 23-30us，一致）、HandleStatus 0.17s/op（基线 0.52-0.58s，**快 3 倍**，可能 git 状态差异）、HandleStatusCached 17.2us/op（基线 9-11us，偏高）、HandleWorkspaceTreeLargeDirectory 21.3ms/op 5.12MB/op 23743 allocs（基线 10.6-12.1ms 5.13MB 23749 allocs，**内存一致耗时偏高**，系统资源影响）、HandleWorkspaceSearchLargeWorkspace 98.5ms/op 1.19MB/op（基线 31.6-35.3ms 1.18-1.22MB，**内存一致耗时偏高 2.8 倍**，系统资源影响）、HandleWorkspaceSearchCached 16.3us/op（基线 9.7-11.9us，偏高）、HandleWorkspaceFilePreview 4.26ms/op（基线 2.18-2.24ms，偏高）、HandleWorkspaceFilePreviewCached 197.8us/op（基线 90-97us，偏高）。
  - `internal/benchmark`：WorkspaceTree 2.88ms/op（一致）、GrepSearch 1.94ms/op 3.02MB/op（一致）、SessionCreate 0.35ms/op（一致）、MessagePersist 2.72ms/op（一致）、TokenEstimation 0.038ms/op 0 allocs（一致）、MessageCopy 0.037ms/op（一致）、CompactionSummary 0.039ms/op（一致）、HarnessSingleTurn 0.024ms/op（一致）、Harness100Messages 0.135ms/op（一致）、HarnessCopy1000Messages 14.98ns/op 0 allocs（一致）。
  - `internal/db`：SaveMessageLongSession 1.38ms/op 3123B/op 93 allocs（基线 1.2ms，略高但在 30% 容忍内）、ListSessionEventsLargeLog 0.62ms/op 168892B/op 3631 allocs。
  - `internal/patch`：ScanForward_1K/10K/100K 986/1273/1650 ns/op 0 allocs、ApplyHunks_Small 4.89us/op、ApplyHunks_Large 0.45ms/op、FindMatch 11.37us/op、AtomicWriteFile 2.92ms/op。

  前端 `smoke:interaction-performance` repeat=3 detail median：
  - 桌面：initial-load 465ms（基线 262ms，**退化 78%**，系统资源影响 vite 编译）、select-session 214ms、workspace.click-tab 176ms、workspace.wait-readme 48ms（基线 323ms，**改善 85%**）、open-workspace-panel 224ms（基线 930ms，**改善 76%**）、expand-workspace-dir 103ms、open-readme-file 82ms（基线 59ms，退化 39%）、open-run-details 471ms（基线 193ms，**退化 144%**，系统资源影响）。
  - 窄屏：initial-load 453ms（基线 283ms，退化 60%）、mobile-open-sidebar 118ms、select-session 163ms、workspace.mobile-sidebar 165ms、workspace.click-tab 79ms、workspace.select-root 74ms、workspace.wait-readme 312ms（基线 320ms，基本持平）、open-workspace-panel 634ms（基线 759ms，改善 16%）、expand-workspace-dir 53ms、open-readme-file 82ms（基线 54ms，退化 52%）、open-run-details 388ms（基线 476ms，改善 18%）。

  关键结论：
  1. `open-workspace-panel` 桌面从 930ms 降到 224ms，`workspace.wait-readme` 从 323ms 降到 48ms，说明工作区现有改动（ParallelTaskPanel/ChatView/InputArea 等）已包含相关渲染优化，方向二攻坚优先级降低。
  2. `initial-load` 和 `open-run-details` 退化明显，但内存分配稳定、后端 I/O 耗时偏高，判断为系统资源不足的暂时现象，建议系统资源恢复后重跑确认。
  3. 后端 benchmark 内存分配全部稳定，代码逻辑无退化；耗时偏高是 I/O 性能下降导致。
  4. `smoke:acceptance` 脚本已确认可用（[frontend/scripts/smoke-acceptance.mjs](../frontend/scripts/smoke-acceptance.mjs) 存在），早期调研误报为缺失已纠正。
- 2026-06-22 多 Agent 编排 benchmark 补齐（方向四）。环境同上，本轮只测本地 mock provider，不使用真实 provider key。`BenchmarkOrchestratorSpawnParallel` 改为不绑定 DB，避免 SQLite 并发写锁把纯 fan-out 成本淹没；`BenchmarkOrchestratorRunSequential` 保留 DB 路径，用于测 coordinator → workers → reviewer 串行编排端到端开销。

  后端 benchmark 关键数据：
  - `go test -run '^$' -bench 'BenchmarkOrchestrator(SpawnParallel|RunSequential)|BenchmarkRegistry' -benchmem ./internal/agent` - PASS。
  - `BenchmarkOrchestratorSpawnParallel/tasks=2`：约 1.44ms/op、36.8KB/op、225 allocs/op。
  - `BenchmarkOrchestratorSpawnParallel/tasks=4`：约 1.51ms/op、77.1KB/op、447 allocs/op。
  - `BenchmarkOrchestratorSpawnParallel/tasks=8`：约 1.51ms/op、167.6KB/op、892 allocs/op。
  - `BenchmarkOrchestratorSpawnParallel/tasks=16`：约 1.59ms/op、359.0KB/op、1786 allocs/op。
  - `BenchmarkOrchestratorRunSequential`：约 23.3ms/op、1.63MB/op、25284 allocs/op。
  - `BenchmarkRegistryAttemptEntryParallel`：约 124ns/op、272B/op、5 allocs/op。
  - `BenchmarkRegistryUnregister/agents=10/50/100`：约 2.27us/7.61us/14.85us，对应 allocs 为 10/50/100，增长趋势符合当前全表扫描实现。
  - `go test -run '^$' -bench BenchmarkWorktree -benchmem ./internal/worktree` - PASS；`BenchmarkWorktreeCreateRemove` 约 1.05s/op、213KB/op、2570 allocs/op。

  关键结论：
  1. 纯 SpawnParallel fan-out 在 2 到 16 任务下耗时基本稳定在 1.4-1.6ms，但内存分配随任务数线性增长。
  2. RunSequential 端到端约 23ms/op，当前更受 DB 写入、事件持久化和多次 SpawnSync 影响。
  3. Registry Unregister 成本随 Agent 数增长明显，但绝对值仍在微秒级；短期不急于拆锁，先保留数据观察。
  4. Worktree create/remove 单次约 1.05s，是多 Agent 隔离路径里最值得后续池化或复用评估的 I/O 成本。
- 2026-06-23 worktree pooling 评估数据补齐。`BenchmarkWorktreeCreateRemove`、`BenchmarkWorktreeCreate`、`BenchmarkWorktreeRemove`、`BenchmarkWorktreeCreateParallel` 均覆盖 10/100/1000 文件仓库维度。`-benchtime=1x` 样本中，端到端 create/remove 在 1000 文件下约 1.84s/op，create 单项约 1.09s/op，remove 单项约 0.64s/op，并发 create 1000 文件约 1.63s/op。结论：worktree 隔离成本主要来自真实 git I/O，1000 文件维度已足够支持后续评估 worktree pooling。
- 2026-06-27 worktree benchmark 守护复核。`BenchmarkWorktreeCreateRemove`、`BenchmarkWorktreeCreate`、`BenchmarkWorktreeRemove`、`BenchmarkWorktreeCreateParallel` 的 10/100/1000 文件维度仍可复跑；本机 `-benchtime=1x` 样本中，1000 文件 create/remove 约 1.65s/op，create 约 1.03s/op，remove 约 0.43s/op，并发 create 约 1.53s/op。当前结论不变：pooling 主要应评估 create/remove 真实 Git I/O 是否能被摊薄。
- 2026-06-27 worktree 复用清理对照补齐。新增 `BenchmarkWorktreeReuseResetClean`，预先创建一个 worktree 后只测 `git reset --hard HEAD` + `git clean -fdx` 的归还清理成本；本机 `-benchtime=1x` 样本中，10/100/1000 文件分别约 0.35s/1.51s/1.64s。同期 create/remove 1000 文件约 1.40s、create 约 1.12s、remove 约 0.50s。结论：如果 pooling 每次归还都要 reset+clean，收益不稳定；只有能命中 clean/no-write 快速路径或避免真实 Git 清理时，pooling 才更值得继续实现。
- 2026-06-27 结构化 perf baseline 复跑：`scripts/perf-baseline.ps1 -BenchTime 1x -Count 1` 通过并写入 `.alaric/perf/latest.json`；comparison 为 `review`，报告 13 条 regression、25 条 improvement。聚焦复测后，workspace cached 两项回到约 46-56us 与 21-40us，属于 1x 抖动；worktree `cleanup_clean` 1000 文件 5 次约 0.66s-6.50s，median 约 1.62s，说明真实 Git I/O 波动需要用 repeat median 判断，不宜用单次样本直接阻塞。
- 2026-06-23 status 冷聚合 breakdown fixture 改为真实临时 git repo + 小型 DB 样本。`gitSummary` 是主要热点；合并 branch/status 查询并按需跳过 diff 后，10x breakdown 中 `gitSummary` 约 0.99s/op、436KB/op、3967 allocs/op，其余 DB/process/localEnv 项均低于 0.11ms/op 量级。继续优化应优先考虑状态页是否能接受延迟加载 diff 细节，而不是继续压缩 DB summary。
- 2026-06-23 性能补强四项收口。`scripts/perf-baseline.ps1 -BenchTime 1x -Count 1` 通过并写入 `.alaric/perf/latest.json`，共 78 条 benchmark 记录。

  后端 benchmark 关键数据：
  - status：默认 `BenchmarkHandleStatus` 约 305ms/op、810KB/op、9851 allocs/op；显式 `include_git_diff=1` 的 `BenchmarkHandleStatusWithGitDiff` 约 659ms/op。`BenchmarkHandleStatusBreakdown/gitSummaryQuick` 约 235ms/op，`gitSummaryWithDiff` 约 706ms/op。默认 `/api/status` 已改为不返回 diff 行和 last commit，详情按需请求。
  - workspace 10000 文件：`BenchmarkHandleWorkspaceTreeHugeDirectory` 约 52.5ms/op、21.98MB/op、103761 allocs/op；缓存命中约 70us/op。`BenchmarkHandleWorkspaceSearchHugeWorkspace` 约 88.9ms/op、3.09MB/op、24960 allocs/op；缓存命中约 37us/op。当前看 10000 文件 tree/search 不是最高优先级瓶颈。
  - worktree enabled Orchestrator：`BenchmarkOrchestratorSpawnSyncWithWorktree/files=10/100/1000` 约 1.38s/3.05s/10.35s；`BenchmarkOrchestratorSpawnParallelWithWorktree/tasks=2/4 files=100` 约 2.85s/3.13s。对比原始 `BenchmarkWorktreeCreateRemove/files=1000` 约 1.73s，真实编排路径还叠加工具初始化、diff stat/files 和 cleanup 成本。

  前端 `smoke:interaction-performance` repeat=3 detail median：
  - 桌面：initial-load 251ms、select-session 155ms、workspace.click-tab 138ms、workspace.wait-readme 39ms、open-workspace-panel 174ms、open-readme-file 65ms、open-run-details 269ms。
  - 窄屏：initial-load 267ms、mobile-open-sidebar 75ms、select-session 105ms、workspace.wait-readme 820ms、open-workspace-panel 1019ms、open-readme-file 61ms、open-run-details 258ms。

  关键结论：
  1. worktree pooling 或 worktree 复用值得作为下一轮最高优先级 spike；需要同时拆 `git worktree add/remove`、tool factory、`DiffStat` 和 `DiffFiles` 成本。
  2. status 默认冷聚合已降到约 0.3s 级别，剩余主要是单次 `git status --porcelain -b` 子进程成本；短期不建议为了几十到一两百毫秒引入复杂并行化。
  3. workspace 10000 文件 tree/search 在本机仍低于 100ms，缓存命中为微秒级；除非真实 P95 暴露问题，不优先继续优化。
  4. 窄屏 `workspace.wait-readme` 本轮 820ms，需下一轮先复跑确认是否稳定退化；桌面工作区首开已很快。
- 2026-06-23 follow-up 补强：`BenchmarkOrchestratorWorktreeSegments` 已拆分启用 worktree 的 Orchestrator 固定成本。初始 `-benchtime=1x` 样本中，1000 文件仓库维度：create 约 1.56s/op，remove 约 0.83s/op，tool_factory 约 0.075ms/op，diff_stat_clean 约 1.53s/op，diff_files_clean 约 2.69s/op，cleanup_clean 约 7.22s/op。随后已实现 clean worktree 快速路径：Orchestrator 先取 changed files，clean 时跳过 `DiffStat`。本轮 `cleanup_clean` 约 3.07s/op，`BenchmarkOrchestratorSpawnSyncWithWorktree/files=1000` 约 4.77s/op，较上一轮约 10.35s/op 明显下降。进一步补充 no-write 快速路径：Harness 记录非只读工具调用，agent 未调用潜在写工具时 Orchestrator 直接清理 worktree，不再跑 `DiffFiles`；1000 文件 sync 样本约 2.68s/op。单项 `diff_files_clean` 在 Windows 上仍有较大波动，本轮曾到约 10.14s/op，后续应使用多轮 median。
- 2026-06-23 窄屏 workspace 尖峰复查与修复：复跑确认 `workspace.wait-readme` 会在 300ms 与 800ms 级之间波动。App idle 阶段动态预取 `WorkspaceTab` root tree 和 `EventsTab`，并在 `LeftTree` 打开“工作区/工具”分组时补充预加载。修复后两轮 repeat=3 detail median：窄屏 `workspace.wait-readme` 323ms/321ms，`open-workspace-panel` 517ms/513ms，`open-run-details` 271ms/273ms。
- patch 路径当前不优先优化，除非真实大 diff 或多文件 apply 暴露新瓶颈。
- benchmark 不作为发布硬阻塞项，但如果同机同命令出现 30% 以上退化，应先解释原因再继续合并优化。

## 复跑方式

```powershell
.\scripts\perf-baseline.ps1
```

脚本会继续打印 `go test -bench` 原始输出，并把解析后的 benchmark 条目写入本地忽略文件 `.alaric/perf/latest.json`。默认会在覆盖前读取上一份 `.alaric/perf/latest.json`，按同名 benchmark 对比 `ns/op`；超过 `-RegressionThresholdPercent`（默认 30%）会在 JSON 的 `comparison.status` 标记为 `review`，但不直接让脚本失败，避免单次 benchmark 抖动造成误阻塞。该本地结果不提交到仓库。

如果使用 `-Count 2` 或更高轮数，脚本会把同一 `package+benchmark` 的多条样本聚合为一条 benchmark 记录，`ns_per_op` 使用 median，并写入 `sample_count`、`min_ns_per_op`、`max_ns_per_op`、`benchmark_sample_count` 和 `benchmark_aggregation=median_by_package_and_name`。comparison 使用聚合后的 median 数据，而不是最后一条样本。

前端交互性能需要更稳定数据时使用三轮 median：

```powershell
cd frontend
$env:ALARIC_SMOKE_REPEAT='3'
npm run smoke:interaction-performance
Remove-Item Env:\ALARIC_SMOKE_REPEAT
```

需要定位工作区首开或 Run Details 首开的子步骤时开启详细指标：

```powershell
cd frontend
$env:ALARIC_SMOKE_REPEAT='3'
$env:ALARIC_SMOKE_DETAIL='1'
npm run smoke:interaction-performance
Remove-Item Env:\ALARIC_SMOKE_REPEAT -ErrorAction SilentlyContinue
Remove-Item Env:\ALARIC_SMOKE_DETAIL -ErrorAction SilentlyContinue
```

需要更稳定的数据时可以提高次数：

```powershell
.\scripts\perf-baseline.ps1 -Count 3 -BenchTime 2s
```

## 下一步

下一轮优先级：worktree clean cleanup 和 no-write 快速跳过均已落地，后续再做 worktree pooling / 复用 spike 时，重点评估 create/remove 是否还能被池化摊薄，以及有写工具路径下 `DiffFiles` 在 Windows 上的波动是否需要多轮 median 或替代探测策略。窄屏 workspace 尖峰已通过 idle 预加载压住，后续只需继续观察 repeat=3 median。status 默认冷聚合已降到约 0.3s，workspace 10000 文件 tree/search 仍低于 100ms，短期不作为最高优先级优化点。
