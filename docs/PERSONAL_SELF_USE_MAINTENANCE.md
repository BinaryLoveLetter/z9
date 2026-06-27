# 个人自用维护手册

## 定位

这个项目按个人自用工具维护，不按公开产品发布节奏推进。目标是让 Windows 11 本地使用可靠、密钥不外泄、改坏后能快速回滚，并把日常维护成本压低。

`v1.1.1-rc1` 这类 tag 在这里不是公开发布承诺，只是个人备份点和回滚点。以后需要恢复时，可以回到对应 tag 或 commit。

## 日常检查入口

本机 Doctor：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-doctor.ps1
```

适合场景：

- 想快速确认当前 Windows 11 本机环境、Git 状态、端口、依赖和敏感文件忽略规则是否正常。
- 准备继续开发前先看一眼仓库是否存在明显阻断项。
- 不想打印任何真实密钥，只需要确认密钥文件是否被 Git 忽略。
- 想知道 ignored 的本地临时 QA 产物是否已经开始堆积。
- 默认只检查 Web 主服务端口 `9876`；需要排查额外端口时可传入 `-Ports 9876,5177`。

Doctor 会把问题分成三类：

- `pass`：可以继续。
- `review`：需要留意，但不一定阻断开发，例如本地有未提交改动或常用端口被占用。
- `block`：应先修复，例如缺少必要命令、敏感配置文件未被 Git 忽略，或敏感文件模式被跟踪。

如果 Doctor 对 `artifacts.local_cleanup` 给出 `review`，先运行 `scripts\clean-local-artifacts.ps1` 查看候选，再确认是否使用 `-Apply` 清理。Doctor 本身只预览，不会删除文件。

配置健康检查：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-config.ps1
```

适合场景：

- 改了 `.z9.example.toml`、`.gitignore` 或本地配置说明后，确认示例配置仍要求凭据走环境变量。
- 想确认 `.env`、`.z9.toml`、`.z9.local.toml` 和 `.alaric.toml` 仍被 Git 忽略且没有被跟踪。
- 想确认当前会话能看到至少一个 provider 环境变量名称，但不打印真实密钥值。

脚本会写入可选的 `.alaric/config/latest.json`，Doctor 会自动刷新这份报告。脚本不会读取 `.env`、`.z9.toml` 或 `.alaric.toml` 内容，只检查存在性、Git ignore 状态和环境变量是否已设置。

升级健康检查：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-local-upgrade.ps1
```

适合场景：

- 改了 `go.mod`、`go.sum`、`frontend/package.json` 或 `frontend/package-lock.json` 后，确认本机工具链和 lockfile 状态没有漂移。
- 升级 Go、Node、npm 或前端依赖前后，确认版本仍满足仓库声明的边界。
- 想生成 ignored 的 `.alaric/upgrade/latest.json` 给 Doctor 和 wake summary 使用。

脚本只读 manifest 和本机版本，不执行 `go get`、`go mod tidy`、`npm install` 或任何依赖升级操作。

最轻自检：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -FastOnly
```

适合场景：

- 刚做了很小的后端改动。
- 想快速确认仓库安全检查、核心 Go 包、构建和启动前置检查没坏。
- 还没准备提交，只想低成本看一眼。

`-FastOnly` 会跳过 MCP 真实 stdio 覆盖、Web local runner smoke 和 frontend lint。涉及 MCP、Web runner、frontend 或准备提交时，不要只依赖这个模式。

快速自检：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1
```

适合场景：

- 刚改完 Go 代码。
- 准备提交前想快速确认常用路径没坏。
- CI 失败后，本地先复现核心问题。

这个脚本会做：

- 本机 Doctor。
- workspace 空白字符和明显敏感信息检查。
- 快速 Go package 测试。
- Web local runner 关键 smoke 测试。
- 如果 `frontend/node_modules` 已存在且 `npm` 在 PATH 中可用，则运行 frontend lint；否则跳过并提示。
- 构建 `alaric.exe`，检查 `--version`。
- 执行 Web 启动前置检查。

模式选择：

- `-FastOnly`：日常最轻检查，适合小改后的快速反馈。
- 默认模式：日常提交前检查，包含 MCP 和 Web runner 关键路径。
- `-Full`：大改后完整自检，运行全项目 short tests、`go vet` 和可用的 Go lint；真正推送前使用下面的 `personal-push-gate.ps1`。

完整本地守门：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -Full
```

`-Full` 会运行 `go test -short -count=1 ./... -timeout 1500s`、`go vet ./...`，并在本机存在 `golangci-lint` 时运行 lint。这个模式耗时明显更长，适合大改后使用；真正推送前仍以 `personal-push-gate.ps1` 为准。

私人仓库推送前门禁：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-push-gate.ps1
```

适合场景：

- 本地提交完成，准备推送到私人仓库前。
- 想确认工作区干净、明显敏感信息没有进入 diff、完整本地检查通过。
- 想把进程健康脚本入口、本地临时产物预览和前端交互性能详细指标一起复测。

默认情况下，推送前门禁会要求工作区干净。如果只是开发脚本本身，需要验证门禁流程，可以临时加 `-AllowDirty`；不要把它当成真正推送前的通过标准。

性能详细复测：

```powershell
.\scripts\perf-baseline.ps1
```

后端 benchmark 会继续打印原始 `go test -bench` 输出，同时写入本地忽略文件 `.alaric/perf/latest.json`。脚本默认会在覆盖前读取上一份 `.alaric/perf/latest.json`，按同名 benchmark 对比 `ns/op`；超过 `-RegressionThresholdPercent`（默认 30%）会在 JSON 的 `comparison.status` 标记为 `review`，但不直接让脚本失败。`.alaric/` 属于本地运行数据，不提交。

前端交互性能复测：

```powershell
cd frontend
$env:ALARIC_SMOKE_REPEAT = "3"
$env:ALARIC_SMOKE_DETAIL = "1"
npm run smoke:interaction-performance
Remove-Item Env:\ALARIC_SMOKE_REPEAT -ErrorAction SilentlyContinue
Remove-Item Env:\ALARIC_SMOKE_DETAIL -ErrorAction SilentlyContinue
```

`ALARIC_SMOKE_DETAIL=1` 会额外输出 `workspace.click-tab`、`workspace.wait-readme` 等子指标，用来判断 `open-workspace-panel` 的波动来自点击、移动侧栏、列表选择还是等待文件树渲染。

Go race detector 环境检查：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1
```

Windows 下 `go test -race` 需要 `CGO_ENABLED=1` 和可用的 C 编译器（例如 MSYS2 mingw-w64 的 `gcc`）。环境 ready 后可执行：

```powershell
$env:CGO_ENABLED = "1"
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Run
Remove-Item Env:\CGO_ENABLED -ErrorAction SilentlyContinue
```

如果本机缺少 cgo 或 gcc，脚本会输出 `race-env:skipped ...` 并以 0 退出，避免把本地工具链缺口误判为代码失败。脚本同时会输出 `race-env:hint ...`，给出当前 PowerShell 会话可直接尝试的 `CGO_ENABLED`、`PATH` 或 MSYS2 `gcc` 配置方向；常见 Windows 路径是 `C:\msys64\mingw64\bin`、`C:\msys64\ucrt64\bin`、`D:\msys64\mingw64\bin` 或 `D:\msys64\ucrt64\bin`。如果这些路径已有 `gcc.exe` 但没有进入全局 `PATH`，脚本会在本次检查进程里临时补 PATH，不需要重新安装。

缺少 gcc 且需要安装时，脚本会额外输出 `race-env:disk ...` 并在 JSON 中写入 `disk_space` 与 `install_footprint`。MSYS2 mingw-w64 gcc 经验占用约 `1.5-3GB`，再加 package cache 和临时文件，建议安装盘和 `TEMP` 所在盘都至少保留 `6GB` 空间；低于这个余量时先清理磁盘或调整 `TEMP`，不要直接自动安装。

需要写入本地结构化环境状态时：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\check-go-race-env.ps1 -Json -OutputPath .alaric/race/latest.json
```

`.alaric/race/latest.json` 是 Git ignored 本地产物，只记录 `status`、`reason`、Go 环境摘要、默认 race 包集合、盘符级剩余空间、安装占用估算、建议修复方向和敏感策略，不保存完整测试输出、完整用户路径或真实密钥值。`scripts/personal-doctor.ps1` 会刷新并读取这份报告；环境 ready 时 `race.env` 为 pass，缺少 cgo 或 gcc 时为 review，用于提示本机环境缺口。

长会话观察：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\watch-process-health.ps1 -DurationMinutes 240 -IntervalSeconds 600
```

适合场景：

- 本地 Web 已运行，想观察长时间使用时的 goroutine、heap、近期错误数和历史计数变化。
- 做大改后，确认没有明显的进程泄漏或错误堆积。

每周维护：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-weekly-maintenance.ps1
```

适合场景：

- 每周或阶段性大改后做一次长期维护巡检。
- 组合运行 Doctor、diff/secret scan、完整个人自检、进程健康脚本预检、本地临时产物清理预览和前端详细性能 smoke。
- 时间紧时可以加 `-Quick`，只跑最轻自检和健康脚本预检。

前端本地版本边界：

- CI 使用 Node 20。
- 本地支持 Node `>=20 <25`、npm `>=10`。
- 当前 Windows 11 本机使用 Node 24 也在支持范围内；如遇到前端依赖或构建差异，优先用 Node 20 复现 CI 行为。

临时产物清理预览：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1
```

确认预览只包含 `tmp_*`、`tmp_process_health_*.json` 或前端 QA 日志后，再执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\clean-local-artifacts.ps1 -Apply
```

这个脚本只处理已被 Git 忽略的低价值本地临时产物，不清理依赖目录、`.alaric/`、本地配置、构建二进制或数据库运行数据。

## 自用维护节奏

平时小改：

1. 先确认 `git status --short`。
2. 修改代码或文档。
3. 运行 `scripts\personal-quick-check.ps1`。
4. 通过后提交到本地。
5. 需要远端备份时再 push 到私人仓库。

大改或准备设置备份点：

1. 运行 `scripts\personal-push-gate.ps1`。
2. 如涉及 frontend，先在 `frontend` 目录运行 `npm ci`，再运行脚本。
3. 推送到私人仓库后查看 GitHub Actions。
4. CI 通过后再打 tag，例如 `v1.1.1-rc1`。

每周或阶段性巡检：

1. 确认不准备提交的临时文件已清理。
2. 运行 `scripts\personal-weekly-maintenance.ps1`。
3. 如发现性能或长会话异常，把输出记录到 `DEV_PROGRESS.md` 后再处理。
4. 周检不要求公开发布，只用于确认个人自用主线仍可继续演进。

## 密钥规则

- 真实 API key、token、cookie、Bearer value、密码和 private value 只能放本地环境变量或被 `.gitignore` 忽略的本地配置文件。
- 不把真实密钥写进 README、docs、测试 fixture、日志、截图、release notes 或 commit message。
- 提交前至少运行 `scripts\pre-commit-local.ps1 -PlanOnly` 或 `scripts\personal-quick-check.ps1`。
- 发现疑似泄露时，先停止提交和 push，再移除内容、轮换密钥，并用 gitleaks 或等价工具复查。

## 换行策略

- 仓库使用克制版 `.gitattributes` 固定常见源码、文档和配置文件的换行，降低 Windows 全局 `core.autocrlf=true` 带来的假脏概率。
- 本策略只约束后续 checkout/add 的文本类型，不运行 `git add --renormalize .`，避免一次性改写大量文件。
- 如果后续确实需要批量换行归一化，单独开一轮任务，先确认影响文件列表和 staged diff，再分批提交。

## 回滚方式

查看最近备份点：

```powershell
git tag --sort=-creatordate
```

回看某个备份点：

```powershell
git show --stat v1.1.1-rc1
```

临时切到备份点验证：

```powershell
git switch --detach v1.1.1-rc1
```

验证完回到主分支：

```powershell
git switch master
```

不要在不确定时直接执行 `git reset --hard`。需要真正回滚主分支时，先确认要保留哪些本地改动，再决定使用 revert、reset 或新 commit 修复。

## 当前优先级

当前优先级不是公开发布，而是：

1. 缩短常用测试耗时，尤其是 `internal/app`。
2. 保持 Windows 11 上的进程清理和文件句柄释放稳定。
3. 保持本地 Web runner、MCP stdio、配置和日志链路可靠。
4. 保持文档少而准，优先记录你自己会用到的命令。

## 不做的事

- 不做公开产品发布流程。
- 不写营销式说明。
- 不为了外部用户补复杂安装包。
- 不默认上传任何真实任务数据、密钥、日志或本地配置。
