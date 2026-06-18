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
3. 评估现有 patch/edit 能否增加更稳定的锚点策略，避免大文件或相似代码段误改。

参考项目：oh-my-pi、Cline、Aider。
验收标准：一次普通修复任务完成后，不看 Git CLI 也能在 Web 里复盘、验证、继续或回滚。

### P0-2：VS Code 原生工作流

目标：让 Alaric 在编辑器里完成高频自用路径，而不是只把 Web 功能搬进 webview。

具体任务：

1. 当前文件/选区修复：自动带上文件路径、选区、诊断和最近验证失败。已完成第一阶段。
2. Diff 预览与接受/拒绝：优先使用 VS Code 原生 diff editor 或稳定 virtual document。已完成 review diff 接入和接受/拒绝修正。
3. 会话切换和连接状态：明确显示本地 Alaric 服务状态、当前 session 和失败重试。已完成连接状态刷新和最近 session 摘要，后续如需要再深化主动 session 选择。

参考项目：Nanocoder VS Code diff 预览、Cline、Continue。
验收标准：在 VS Code 内完成“选中错误代码 -> 让 Alaric 修复 -> 看 diff -> 接受 -> 跑验证”的闭环。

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
