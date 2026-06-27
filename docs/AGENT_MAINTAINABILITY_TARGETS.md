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
   提供本地脚本把目标、验证命令、验证状态、失败分类、工具调用摘要、分支和改动文件写入 `.alaric/changes/`。记录同时包含醒来可读的 Markdown 和便于后续自动汇总的 JSON sidecar，且不保存完整 diff 或真实密钥。再用本地汇总脚本生成 `.alaric/changes/latest.json` 和 compact `.alaric/changes/latest-summary.json`，让用户醒来后能直接查看最近任务、验证状态和失败分类，同时避免 wake 热路径读取完整 record index；summary 还保留 `duration_ms` 和 `phase_timings`，用于定位文件枚举、cache 读取、record 处理和聚合阶段慢项。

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

## 第三阶段范围

第三阶段按私人自用、本机可审计为目标，不做云端沙箱或公开分发。

1. 本地硬权限边界
   统一管住 `bash`、MCP、网络、文件写入和 Git 操作。所有真实执行入口要能被本机权限规则拦截，并保留可审计、可回放的决策摘要。优先复用 `permission.Engine`，避免 Web、工具、MCP 和脚本各自维护一套判断。权限引擎保留最近决策的脱敏内存审计轨迹，记录 tool、mode、rule、reason、session/call 标识和截断输入摘要，并支持不追加新记录的 replay 检查；`/api/status` 暴露最近脱敏摘要、replay drift 计数，以及 `boundary_coverage`，按 bash、MCP、network、file_write、git 五类汇总最近审计命中次数、观察到的工具和最后一次决策，方便本机确认关键边界是否真的走过审计路径。`/api/audit/export` 的 `security.permission_audit` 也会带出同一类脱敏摘要、replay 和边界覆盖，便于把单次 run 的审计包保存下来复盘。`BashTool` 执行前必须绑定有效工作目录、设置非交互环境、保留有限 `WaitDelay`，并对 permission UI、本地 hook 和命令输出里的常见密钥片段做脱敏。`/api/status` 的 Web shell action 虽然只接受白名单命令，也必须绑定已存在工作目录、禁用 shell profile/交互提示、设置非交互环境、保留有限 `WaitDelay` 并脱敏输出；允许和拒绝结果都要进入共享 permission audit，并能通过 status replay 和 bash boundary coverage 复盘，避免本地状态面板绕过工具层命令边界。文件写入路径解析必须同时拒绝相对路径逃逸和符号链接逃逸；Web workspace 的预览、打开、保存和 diff 必须复用同一类安全路径解析，不能通过 symlink 读写工作区外文件；Web Git changed-file 列表、rollback 文件列表和 unified diff artifact 输入必须复用敏感路径过滤，不能把 `.env`、secret、token、password 等路径暴露给状态面板或用于本地恢复操作；`grep` 这类只读本地子进程也必须绑定安全工作目录、设置非交互环境、保留有限 `WaitDelay` 并脱敏输出；`format_code`、`test_coverage`、`test_run`、`lint`、`lint_check`、`dependency_analyze` 和无 `file_path` 的 `test_report` 这类本地子进程也必须绑定安全工作目录、设置非交互环境和有限 `WaitDelay`，其中 `test_coverage`、`lint`、`lint_check`、`dependency_analyze` 不得标成 read-only，`test_report` 不能因为支持读取已有报告就全局标成 read-only。没有显式权限模型的未知副作用工具在 `accept_edits` 下仍必须走确认。网络工具默认走确认，`accept_edits` 不自动放行，`plan` 模式直接拒绝网络访问，并且 `web_fetch` / `web_search` 必须优先走共享 permission checker；审计输入只允许保留脱敏后的 origin 或工具名，不能保存 URL query、userinfo 或搜索词。内置 `mcp_read_resource` 必须进入共享权限检查，审计 rule 只保留 server 名称；`mcp_read_resource.resource_uri` 进入本地 hook 和占位输出前必须替换为脱敏摘要，不能回显 URI path、query、token 或 private value。MCP stdio server 进程必须使用非交互环境、有限 `WaitDelay` 和启动取消竞态保护，关闭或初始化失败时要 kill 后 wait，避免配置进程残留或被 pager/credential prompt 拖住。`browser` / `desktop` 交互工具可以原文执行本地动作，但传给 permission UI 和本地 hook 的 runtime input 只能保留 action、坐标、target、handle 等低敏审计字段；URL 只保留 origin/back/forward，输入文本、selector、query、prompt、keys 必须替换为脱敏摘要；工具结果也不得回显 navigate path/query、typed text、find query 或 hotkey keys。代码内真实 Git 子进程必须使用本地超时、非交互环境和有限 `WaitDelay`，内置 `git_*` 工具必须走共享 helper，避免 pager、credential prompt 或 Windows pipe 等待拖死状态聚合、review、工具调用或 worktree 流程。

2. Subagent 本地 review/merge 工作流
   基于现有 worktree 隔离和 run artifact，明确子 agent 修改了什么、worktree 保留在哪、如何接受、丢弃或合并。第一目标是本地 review/apply/discard 顺畅，不默认推送远端。apply/discard 后追加 resolved artifact，记录已采纳或已丢弃、原 worktree 路径和处理时间，避免前端继续把已删除的 worktree 当成待审查；对已处理 artifact 的重复 apply/discard 返回明确冲突，不再触碰已删除 worktree。`/api/status` 暴露 `agent_reviews` 摘要，列出最近待处理 review 的 session、thread、worktree、文件计数、文件预览、是否还能找到 worktree，以及 ready/manual_review/stale/resolved 计数，醒来后不用逐个 artifact 查找。`scripts/export-agent-review-summary.ps1` 只访问本机 loopback `/api/status`，把 `agent_reviews` 导出到 ignored 的 `.alaric/agent-reviews/latest.json`；本地 Web 未启动时写入结构化 `skipped/server_unavailable`，不把缺少常驻服务当成失败；服务可用时只保留脱敏 review 队列计数、少量 item、worktree 路径和文件样本，不保存完整 status、diff、stdout/stderr 或文件内容。`scripts/export-worktree-review-plan.ps1` 和 `worktree-review` workflow 把当前 dirty worktree 导出为 ignored 的 `.alaric/worktree/review-plan.json` / `.alaric/worktree/review-plan.md`，大目录超过阈值时按二级路径拆成更小 review group，再给出 review、diff、validation、内容敏感的 `group_fingerprint`、accept/discard/manual merge 提示；fingerprint 使用 Git raw metadata 与工作区文件字节 hash，不依赖 PowerShell 版本对 diff 正文的解码；其中 review/diff 辅助命令继续使用 `--` 并对 scope 做 shell quoting，避免本地文件名影响后续人工复制执行；但不保存 diff 正文、不保存文件内容、不生成破坏性 discard 命令。`scripts/record-worktree-review-decision.ps1` 校验 group id 来自当前 review plan，并把 accept/discard/manual merge/defer/needs_review 决策、验证状态、备注和 group fingerprint 写入 ignored 的 `.alaric/worktree/review-decisions/latest.json` 与 `history.jsonl`；当全局 worktree fingerprint 已变化但目标 group 内容 fingerprint 未变化时，仍允许记录该 group 决策，避免小改动迫使所有 group 重新审查；若目标 group 的 Git raw metadata 或工作区文件 hash 已变化，则拒绝复用旧 plan；该脚本只记录本地决策，不执行采纳、丢弃或合并。`worktree.Manager` 内部串行化 create/remove/GC 这类 mutation，避免多个子 agent 直接争用同一个 Git worktree 管理锁。

3. 本地 skills/workflow 体系
   将 `AGENTS.md`、context pack、测试分层、性能基线和密钥规则沉淀成可触发的 workflow。目标是让 Agent 能按本地规则自动选择验证和维护动作，而不是每轮依赖口头提示。当前入口是 `scripts/run-local-workflow.ps1`，支持 `agent-context`、`change-gate`、`quick-check`、`security-boundary`、`maintenance-health`、`race-check`、`performance-baseline`、`provider-connection`、`provider-models`、`worktree-review` 和 `wake-summary`，并可用 `-PlanOnly` / 多文件 `-ChangedFiles` 做安全预览；`PlanOnly` 输出和 JSON report 里的可复制命令文本必须 quote 参数，实际执行仍使用参数数组。每次执行或计划默认写入 Git ignored 的 `.alaric/workflows/latest.json`，记录步骤状态、耗时、退出码和失败分类；`agent-context`、`change-gate`、`quick-check`、`maintenance-health`、`wake-summary`、`worktree-review` 和 `PlanOnly` 不写入 `.alaric/workflows/latest-subject.json`，避免醒来汇总、安全预览、常规验证或维护性审查刷新覆盖上一轮实际推进 workflow；`security-boundary` 会先运行权限引擎、工具、MCP、status audit、status shell permission audit 和 audit export permission audit 的聚焦 Go 测试，再跑 agent regression、提交前敏感扫描计划和 Doctor；`maintenance-health` 只读检查本地配置、升级/迁移、Go race 环境并预览 ignored 本地产物清理；`race-check` 包装 `check-go-race-env.ps1 -Run -OutputPath .alaric/race/latest.json`，环境 ready 时执行默认 race 包集合并把本次 `race_run` 执行状态、exit code、耗时和包列表写进 race 报告，环境缺失时写入结构化 skipped 报告并正常结束；普通 env-only 检查仍保留本次 `race_run.status=not_run`，但必须从同一 ignored 报告延续最近一次真实执行的 `last_race_run`，避免 Doctor 刷新环境状态时抹掉 race 实跑证据；`provider-connection` 包装 `check-provider-connection.ps1 -Json -OutputPath .alaric/provider/latest.json`，用于安全探测 OpenAI-compatible `/chat/completions`；`provider-models` 包装 `check-provider-models.ps1 -Json -OutputPath .alaric/provider/models.json`，用于安全探测 OpenAI-compatible `/models`；`worktree-review` 刷新 worktree summary 并导出本地审查计划；`wake-summary` 同步刷新 `.alaric/changes/latest.json`、`.alaric/changes/latest-summary.json`、`.alaric/worktree/latest.json`、`.alaric/worktree/review-plan.json`、`.alaric/agent-reviews/latest.json`、`.alaric/doctor/latest.json` 与 `.alaric/wake/latest.json`，并读取最近的 `.alaric/regression/latest-summary.json` 来展示 Agent 回归状态和慢项；Doctor cache-hit 必须同时校验 Doctor state fingerprint、summary sidecar 和当前请求的 health report 复用窗口，避免 wake-summary 复用语义不同的 no-reuse Doctor 报告。
   `worktree-review` 和 `wake-summary` 同步写 `.alaric/worktree/latest-summary.json`，只保留状态、数量、status/worktree 指纹、分组数量、area/status 计数和阶段耗时，供 workflow 热路径判断 worktree summary cache-hit；完整 `.alaric/worktree/latest.json` 仍保留文件样本和审查分组，供 review plan 导出使用。完整 summary 和 compact sidecar 都保留 `duration_ms` 与 `phase_timings`，用于定位 input boundary、status 读取、state fingerprint、cache 读取、content fingerprint 和 review grouping 慢项。

4. 长期任务可观测性
   结构化记录目标、任务步骤、工具调用摘要、失败原因分类和验证结果。用户离开后，Agent 继续推进时要能留下醒来可读的执行轨迹，说明做了什么、卡在哪里、验证是否通过。当前已有 `.alaric/changes/latest.json` 聚合任务级记录并保留可复用 `record_index`，`.alaric/changes/latest-summary.json` 保留最新记录、最近记录、计数和 failure/status 聚合供 wake 热路径读取，`.alaric/worktree/latest.json` 记录当前 dirty worktree 的 area/status 计数、审查分组、大目录二级拆分结果、建议验证命令和少量文件样本，`.alaric/worktree/review-plan.json` 和 `.alaric/worktree/review-plan.md` 记录当前 dirty worktree 的本地审查计划、分组命令、内容敏感的 group fingerprint 和非破坏性处理提示，`.alaric/worktree/review-decisions/latest.json` 记录最近 review group 决策，`.alaric/worktree/review-decisions/latest-summary.json` 保留最近记录和每个 group 的最新记录供 wake 热路径读取，`history.jsonl` 保留完整历史审计，`.alaric/agent-reviews/latest.json` 记录 subagent review 队列的 pending/ready/manual/stale/resolved 计数和少量脱敏 item，`.alaric/workflows/latest.json` 记录最近一次本地 workflow 步骤级状态和失败分类，`.alaric/workflows/latest-subject.json` 记录最近一个实际推进 workflow，跳过 `agent-context`、`change-gate`、`quick-check`、`maintenance-health`、`wake-summary`、`worktree-review` 和 `PlanOnly`，避免安全预览、常规验证和维护性审查刷新覆盖真实推进线索；若旧 subject 文件已经记录这些维护类 workflow，wake summary 会按 `ignored` 处理，不把它展示为有效 subject。`.alaric/doctor/latest.json` 保留最近一次本机 Doctor 健康快照，`.alaric/regression/latest.json` 保留最近一次 Agent 回归的总耗时、check 耗时和最慢 check 摘要；`.alaric/wake/latest.json` 把这些信息合并成单一醒来总览，只保存状态、计数、失败分类、worktree 分布、审查分组、review plan 路径、最新 review decision、当前 fingerprint 或 group fingerprint 的 coverage、subagent review 队列、非破坏性标志、建议验证命令、样本、workflow 步骤数、失败步骤、最慢步骤、Doctor check 耗时、最慢 Doctor 检查、Agent 回归耗时、最慢 Agent 回归检查、source/build 细分耗时、脱敏摘要和 `recommended_actions` 本地恢复动作。AI change record/summary、workflow report/PlanOnly 输出、worktree summary/review plan/review decision、agent review summary、config/upgrade/race/Doctor 健康报告、agent regression report、performance baseline report、wake summary 和 wake display 写入或展示 goal、validation command、notes、tool summary、changed files、sample files、command、package/path、finding、recommended action 时必须先脱敏，覆盖 `key=value`、Bearer、`sk-`、`github_pat_`、`gh*`、`ya29.`、`xox*` 等常见 token 形态。`scripts/record-ai-change.ps1` 支持 `-ChangedFiles`，长期托管时可以让每轮记录只保存本轮文件清单，并在 JSON 中标明 `changed_files_source`，避免最新任务误统计整个 dirty worktree。Doctor 处于 review 时，wake 摘要会优先给出具体本地恢复动作；当脏工作树的 review decision coverage 已全量 pass 时，推荐动作会指向已覆盖的 review plan/醒来总览，而不是泛化的 `git status`；否则会提示检查脏工作树或复查 Go race cgo/gcc 环境；最新 review decision 处于 `needs_review`、`defer`、未验证或需要人工确认时，wake 摘要会优先给出对应 group 的 review、validate 或 confirm 命令；subagent review 队列有 pending item 时会给出 `review-agent-worktrees`；Agent 回归处于 review/block 时，会给出重跑本地回归的恢复动作。`scripts/show-wake-state.ps1` 可把这份 JSON 打印成人可读短摘要，并显示最新任务的 `tool_summary`、当前 worktree 分布、review plan 路径、最新 review decision 和审查分组、subagent review 队列、最近实际推进 workflow、步骤数、失败步骤、最慢步骤、最慢 Doctor 检查、最慢 Agent 回归检查、推荐动作数量、动作原因和本地命令，醒来后不用手写 `ConvertFrom-Json`。

   当脏工作树的 review decision coverage 已全量 pass 时，wake 推荐动作会直接给出读取 `.alaric/worktree/review-plan.md` 的命令，而不是泛化的 `git status` 或只回到状态摘要。

5. 本地分发和维护体验
   自用也要稳定：持续补强一键 doctor、升级/迁移检查、配置健康检查、环境缺失提示和本地产物清理。Doctor 需要检查 workflow runner 是否可列出固定 workflow、`.alaric/workflows/`、`.alaric/doctor/`、`.alaric/config/`、`.alaric/provider/`、`.alaric/upgrade/`、`.alaric/race/`、`.alaric/agent-reviews/` 和 `.alaric/wake/` 是否被 Git ignore，以及已有 latest workflow report、配置健康报告、升级健康报告、Go race 环境报告与 wake overview 是否满足 schema 和敏感策略；检查 workflow runner 时可用脱敏但不截断的临时输出做匹配，报告里仍只保存短输出，避免 workflow 列表变长造成假 block；ignore 规则检查使用 `git check-ignore --stdin` 批量预热本地缓存，常用端口检查使用本机 active TCP listener 查询，避免慢速命令路径；`wake-summary` 调用 Doctor 时可以复用 900 秒内的 config、upgrade、race 健康报告来加快醒来总览，直接运行 Doctor 默认仍刷新。本地产物清理必须先确认目标位于仓库内且被 Git ignore，并拒绝 symlink/junction 这类 reparse point，避免递归删除跨出固定本地产物边界。`scripts/check-local-config.ps1` 负责只读检查 `.z9.example.toml`、私有配置 ignore 状态和 provider 环境变量名称是否存在；它不读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，不保存真实密钥值。`scripts/check-provider-connection.ps1` 负责显式参数驱动的 OpenAI-compatible provider 连通性检查，可写入 ignored 的 `.alaric/provider/latest.json`；它只读取指定环境变量值用于请求，不输出或保存真实密钥，不读取私有配置文件内容，不保存完整 prompt 或完整响应。`scripts/check-provider-models.ps1` 负责显式参数驱动的 OpenAI-compatible `/models` 探测，可写入 ignored 的 `.alaric/provider/models.json`；它只读取指定环境变量值用于请求，不输出或保存真实密钥，不保存 Provider 原始完整响应。`scripts/check-local-upgrade.ps1` 负责只读检查 `go.mod`、本机 Go/Node/npm 版本、`frontend/package.json` engines 和 `package-lock` 根依赖对齐状态；它不执行升级、不修改依赖。`scripts/check-go-race-env.ps1` 负责只读检查 Windows 下 `go test -race` 所需的 cgo 和 C 编译器，一次性汇总缺失条件，识别常见 MSYS2 gcc 路径并临时补 PATH，输出 ignored 的 `.alaric/race/latest.json`；报告包含盘符级 `disk_space`、`install_footprint`、`race-env:disk`、本次检查的 `race_run` 摘要和最近一次真实 race 测试的 `last_race_run` 摘要，缺环境时归类为可恢复 review，不保存完整测试输出、完整用户路径或真实密钥值；Doctor、wake summary 和 wake display 必须同时透传 `race_run` 与 `last_race_run`，明确区分环境 ready、`not_run`、实际 race 测试通过/失败和最近一次实跑证据；`race-check` workflow 固定包装 `-Run -OutputPath .alaric/race/latest.json`，环境 ready 时执行默认 race 包集合，环境缺失时同样生成结构化 skip 报告并正常结束，方便本机自动化回放。所有输出必须避免真实密钥和 private value。
