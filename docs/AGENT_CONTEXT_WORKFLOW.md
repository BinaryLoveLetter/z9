# Agent 上下文工作流

本工作流用于减少 Agent 每次开工时的重复扫描成本。它不替代源码阅读、测试或 LSP，只提供一个本地、可丢弃、可重新生成的上下文入口。

## 生成入口

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\update-agent-context-pack.ps1
```

脚本会生成：

- `.alaric/repo-map.md`：仓库目录和主要符号摘要。
- `.alaric/context/agent-context.md`：Agent 开工上下文包。

这两个文件都位于 `.alaric/`，必须保持 Git 忽略，不提交。

## 上下文包内容

上下文包只汇总适合开工前快速阅读的材料：

- `AGENTS.md`：项目级 Agent 规则。
- `docs/PERSONAL_WORKING_RULES.md`：个人自用协作、验证、提交和安全约定。
- `docs/PROJECT_CONTEXT_SUMMARY.md`：项目技术栈、入口和验证方式。
- `docs/PERSONAL_TESTING_TIERS.md`：按变更影响选择 `pre-commit-local.ps1 -PlanOnly`、聚焦测试、阶段性门禁和完整门禁。
- `DEV_PROGRESS.md` 顶部摘录：最近完成事项和当前阶段；如果达到限行阈值，生成结果会明确标记已截断。
- `.alaric/repo-map.md`：本地生成的仓库摘要。
- `docs/MCP_SECURITY_POLICY.md`：MCP server、网络访问和外部写操作边界。
- `docs/LSP_CONTEXT_POLICY.md`：LSP 诊断、符号信息和上下文使用规则。

## 使用规则

- Agent 开工前优先读取 `AGENTS.md` 和上下文包。
- 上下文包只作为导航，不作为真实源码依据。
- 涉及接口、参数、返回值、权限和数据结构时，必须继续查真实源码。
- 上下文包过期时重新生成，不手工编辑。

## 安全边界

- 上下文包不包含 `.env`、`.z9.toml`、`.alaric.toml`、真实密钥或完整 diff。
- 如果发现上下文包误包含敏感信息，立即删除 `.alaric/context/agent-context.md` 并修复生成脚本。
- 不把 `.alaric/context/` 加入提交。
