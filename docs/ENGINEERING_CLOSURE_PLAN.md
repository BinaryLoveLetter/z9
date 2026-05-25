# 上线前工程收口计划

## 当前核查结论

- 工作树：当前 `git status --short` 为空，没有未提交代码改动。
- 今日提交：2026-05-25 已有多次本地提交，最近提交为 `0cd2cac docs: record project memory smoke`。
- `internal/app/web.go`：当前约 8514 行，仍是最大维护风险之一。
- 根目录产物：`alaric.exe`、`alaric-smoke.exe`、`z9.exe` 和 `tmp_*` 文件均已被 `.gitignore` 覆盖，不会误提交，但会干扰排查并占用磁盘。
- `claude/angry-dewdney-d82e1d`：该分支已合入 `master`，但被 `.claude/worktrees/angry-dewdney-d82e1d` 工作树占用，不能直接删除分支。
- 文档：计划类文档数量偏多，`DEV_PROGRESS.md` 和 `docs/development-log.md` 已变成历史日志，不适合继续作为第一入口。

## P0：先保持代码和数据安全

1. 每轮开发后继续保持本地提交闭环。
2. 清理前先确认目标是 ignored 文件或已合并工作树，避免误删用户工作。
3. 不把真实 API key、token、密码或私密值写入文档、测试或提交。

## P1：根目录产物清理

目标：让根目录只保留源码、文档和必要配置，减少排查噪声。

建议清理对象：

- `alaric.exe`
- `alaric-smoke.exe`
- `z9.exe`
- `z9.exe~`
- `tmp_*.png`
- `tmp_*.log`

推荐命令：

```powershell
Remove-Item -LiteralPath alaric.exe,alaric-smoke.exe,z9.exe,z9.exe~ -Force
Remove-Item -LiteralPath (Get-ChildItem -File -Filter 'tmp_*').FullName -Force
```

验收：

```powershell
git status --short
git status --short --ignored
```

## P1：孤立工作树收口

当前 `claude/angry-dewdney-d82e1d` 已合入 `master`，但被 Claude Code 工作树占用。

安全收口步骤：

```powershell
git -C .claude/worktrees/angry-dewdney-d82e1d status --short
git worktree remove .claude/worktrees/angry-dewdney-d82e1d
git branch -d claude/angry-dewdney-d82e1d
```

验收：

```powershell
git worktree list --porcelain
git branch --list
```

注意：如果工作树里出现未提交内容，先停止清理并人工确认。

## P1：`web.go` 拆分

目标：先降低维护风险，不做一次性大迁移。

建议分三步：

1. 后端路由和中间件拆分
   - 保留 `RunWeb` 和核心类型在 `web.go`。
   - 把认证、路由注册、静态资源处理拆到单独文件。
   - 验证：`go test -count=1 ./internal/app`。

2. 前端资源迁移到 `frontend/`
   - 以现有 `frontend/dist` 为前端构建产物入口。
   - 发布构建必须执行 `cd frontend && npm run build:embed`，同步 `frontend/dist` 到 `internal/app/dist` 后再让 Go `go:embed` 打包。
   - `internal/app` 只保留 `go:embed dist/*` 和静态服务，不提交构建产物本身。
   - 验证：`cd frontend && npm run build:embed`，再 `go test -count=1 ./internal/app`。

3. 删除大段内嵌 HTML/CSS/JS
   - 确认所有页面标记、Web API、状态面板和烟测都从构建产物加载。
   - 验证：真实 Web smoke，包括 `/ping`、`/api/status`、`/api/start`。

## P2：计划文档合并

建议保留入口：

- `README.md`
- `docs/INDEX.md`
- `docs/USER_TEST_GUIDE.md`
- `docs/ENGINEERING_CLOSURE_PLAN.md`
- `DEV_PROGRESS.md`

建议归档到 `docs/archive/`：

- 过时的 `next-phase-plan.md`
- 过时的 `next-stage-plan.md`
- 已完成的 `optimization-plan.md`
- 已完成的 `OPTIMIZATION_EXECUTION_PLAN.md`
- 已完成或被替代的 `NEXT_OPTIMIZATION_EXECUTION_PLAN.md`

验收：

```powershell
git status --short
rg -n "OPTIMIZATION|next-stage|next-phase" docs/INDEX.md docs
```

## 下一步执行顺序

1. 清理 ignored 根目录产物。
2. 收口已合并 Claude 工作树。
3. 做 `web.go` 后端路由/中间件第一步拆分。
4. 再决定是否迁移前端资源。
