# 个人自用维护手册

## 定位

这个项目按个人自用工具维护，不按公开产品发布节奏推进。目标是让 Windows 11 本地使用可靠、密钥不外泄、改坏后能快速回滚，并把日常维护成本压低。

`v1.1.1-rc1` 这类 tag 在这里不是公开发布承诺，只是个人备份点和回滚点。以后需要恢复时，可以回到对应 tag 或 commit。

## 日常检查入口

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

- workspace 空白字符和明显敏感信息检查。
- 快速 Go package 测试。
- Web local runner 关键 smoke 测试。
- 如果 `frontend/node_modules` 已存在，则运行 frontend lint；不存在则跳过并提示。
- 构建 `alaric.exe`，检查 `--version`。
- 执行 Web 启动前置检查。

模式选择：

- `-FastOnly`：日常最轻检查，适合小改后的快速反馈。
- 默认模式：日常提交前检查，包含 MCP 和 Web runner 关键路径。
- `-Full`：大改或推送前检查，运行全项目 short tests、`go vet` 和可用的 Go lint。

完整本地守门：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts\personal-quick-check.ps1 -Full
```

`-Full` 会运行 `go test -short -count=1 ./... -timeout 1500s`、`go vet ./...`，并在本机存在 `golangci-lint` 时运行 lint。这个模式耗时明显更长，适合推送前或大改后使用。

## 自用维护节奏

平时小改：

1. 先确认 `git status --short`。
2. 修改代码或文档。
3. 运行 `scripts\personal-quick-check.ps1`。
4. 通过后提交到本地。
5. 需要远端备份时再 push 到私人仓库。

大改或准备设置备份点：

1. 运行 `scripts\personal-quick-check.ps1 -Full`。
2. 如涉及 frontend，先在 `frontend` 目录运行 `npm ci`，再运行脚本。
3. 推送到私人仓库后查看 GitHub Actions。
4. CI 通过后再打 tag，例如 `v1.1.1-rc1`。

## 密钥规则

- 真实 API key、token、cookie、Bearer value、密码和 private value 只能放本地环境变量或被 `.gitignore` 忽略的本地配置文件。
- 不把真实密钥写进 README、docs、测试 fixture、日志、截图、release notes 或 commit message。
- 提交前至少运行 `scripts\pre-commit-local.ps1 -PlanOnly` 或 `scripts\personal-quick-check.ps1`。
- 发现疑似泄露时，先停止提交和 push，再移除内容、轮换密钥，并用 gitleaks 或等价工具复查。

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
