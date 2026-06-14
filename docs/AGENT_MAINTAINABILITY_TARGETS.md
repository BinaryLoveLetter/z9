# Agent 可维护性优化目标

本文档记录 Alaric 作为私人自用 AI coding assistant 的可维护性目标。目标来自对 Codex、Gemini CLI、OpenCode、Aider 等同类项目的对比，但只保留适合本地私有使用的部分。

## 核心目标

把项目从“功能可用”推进到“长期演进稳定”：规则可被 Agent 稳定读取，上下文可快速建立，AI 修改可追踪，关键安全边界可回归验证。

## 总体目标任务

1. Agent 规则标准化：根目录 `AGENTS.md` 是所有 Agent 的稳定入口。
2. 本地上下文标准化：用 repo map 和 context pack 降低重复扫描成本。
3. AI 变更可追踪：每轮重要修改都能在本地留下目标、验证和文件列表。
4. 行为边界可回归：用 fixture 检查密钥、推送、私有目录、上下文和脚本接线。
5. MCP/网络边界可审计：MCP server、网络访问和外部写操作有明确自用策略。
6. LSP 上下文可复用：诊断和相关符号进入 Agent 开工流程，而不是临时口头提醒。
7. 维护入口可持续：quick check、weekly maintenance 和文档索引能找到这些能力。

## 第一阶段范围

1. 标准化 Agent 规则入口
   在根目录维护 `AGENTS.md`，沉淀安全、验证、文档语言、Git 边界和最小改动原则。

2. 建立本地仓库摘要
   生成 `.alaric/repo-map.md`，记录目录、重要文件和主要符号。该文件是本地缓存，必须被 Git 忽略。

3. 建立 AI 变更留痕
   提供本地脚本把目标、验证命令、分支和改动文件写入 `.alaric/changes/`，便于后续复盘和回滚。

4. 固化 Agent 回归检查
   用脚本验证 `AGENTS.md`、敏感文件忽略、repo map 忽略、AI 变更记录目录等边界仍然存在。

## 非目标

- 不做公开发布流程。
- 不新增云端分享能力。
- 不把真实密钥、私有配置或本地运行产物纳入仓库。
- 不为兼容竞品而引入大规模架构重写。

## 后续候选方向

- 将 LSP 诊断和相关符号更稳定地注入上下文。
- 为 MCP server 增加更细的本地权限和健康状态检查。
- 增加 Agent 行为 fixture，覆盖禁止提交密钥、禁止无确认推送、必须先查源码等规则。
- 增强 AI 变更记录和 Git diff、验证日志之间的关联。

## 第二阶段范围

1. 生成 Agent 上下文包
   使用 `scripts/update-agent-context-pack.ps1` 组合 `AGENTS.md`、项目上下文摘要、开发进度摘录和 repo map，输出到 `.alaric/context/agent-context.md`。

2. 固化 Agent 行为 fixture
   使用 `scripts/agent-behavior-fixtures.ps1` 验证禁止密钥提交、禁止默认推送、私有目录忽略、上下文包生成、MCP/LSP 策略文档和回归脚本接线。

3. 明确 MCP/网络安全策略
   用 `docs/MCP_SECURITY_POLICY.md` 记录自用项目的 MCP server 准入、网络访问、外部写操作和敏感输出边界。

4. 明确 LSP 上下文策略
   用 `docs/LSP_CONTEXT_POLICY.md` 记录 Agent 开工时如何使用 LSP 诊断、符号和降级路径。

5. 接入现有门禁
   `scripts/agent-regression-check.ps1` 调用行为 fixture，`scripts/personal-quick-check.ps1` 间接覆盖第二阶段边界。
