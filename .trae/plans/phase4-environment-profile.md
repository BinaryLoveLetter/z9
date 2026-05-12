# 阶段四：Environment Profile / Sandbox 收敛 — 详细执行计划

## 现有基础审计

| 组件 | 状态 | 文件 |
|------|------|------|
| `sandbox.Config` (Enabled/Level/Paths/Network/Commands/Timeout) | ✅ 已有 | [sandbox.go:L50-61](file:///d:/AI/github氛围编程/z9/internal/sandbox/sandbox.go#L50-L61) |
| `sandbox.Level` (None/Policy/Platform/Kernel) | ✅ 已有 | [sandbox.go:L22-43](file:///d:/AI/github氛围编程/z9/internal/sandbox/sandbox.go#L22-L43) |
| `sandbox.Manager` (Prepare/Cleanup/Status) | ✅ 已有 | [sandbox.go:L593-679](file:///d:/AI/github氛围编程/z9/internal/sandbox/sandbox.go#L593-L679) |
| `sandbox.DefaultConfig()` | ✅ 已有 | [sandbox.go:L72-90](file:///d:/AI/github氛围编程/z9/internal/sandbox/sandbox.go#L72-L90) |
| `safety.ExecPolicy` (rules/Check) | ✅ 已有 | [safety.go:L275-357](file:///d:/AI/github氛围编程/z9/internal/safety/safety.go#L275-L357) |
| `safety.FileChecker` (WritableRoots/DenyPaths) | ✅ 已有 | [safety.go:L63-70](file:///d:/AI/github氛围编程/z9/internal/safety/safety.go#L63-L70) |
| `config.SandboxConfig` (Enabled) | ✅ 已有 | [config.go:L286-288](file:///d:/AI/github氛围编程/z9/internal/config/config.go#L286-L288) |
| App 初始化沙箱 (DefaultConfig + WorkingDir) | ✅ 已有 | [app.go:L120-128](file:///d:/AI/github氛围编程/z9/internal/app/app.go#L120-L128) |
| `ToolRuntime` 桥接 SandboxManager | ✅ 已有 | [app.go:L234-256](file:///d:/AI/github氛围编程/z9/internal/app/app.go#L234-L256) |

## 缺失 Gap（5 项）

### Gap 1: EnvironmentProfile 统一类型
**现状**: sandbox.Config 和 safety.ExecPolicy 分散，无统一 Profile 概念。
**动作**:
- `types.go`: 新增 `EnvironmentProfile` 结构体
  - Name/Description
  - WorkingDir
  - SandboxLevel (映射 sandbox.Level)
  - NetworkAllowed
  - ReadablePaths/WritablePaths/DeniedPaths
  - AllowedCommands/DeniedCommands
  - MaxFileSize/Timeout
  - PackageManager (npm/pip/go/cargo)
  - CreatedAt/UpdatedAt
- `types.go`: 新增 `DefaultEnvironmentProfile()` 工厂函数

### Gap 2: DB 持久化 environment_profiles 表
**现状**: 无持久化，每次重启丢失。
**动作**:
- `db.go`: CREATE TABLE environment_profiles + 索引
- `db.go`: SaveEnvironmentProfile / GetEnvironmentProfile / ListEnvironmentProfiles / DeleteEnvironmentProfile
- `db.go`: GetActiveEnvironmentProfile(sessionID) — 获取会话当前激活的 profile

### Gap 3: Profile → sandbox.Config + safety 转换
**现状**: App 初始化硬编码 DefaultConfig()。
**动作**:
- `sandbox.go`: 新增 `ConfigFromProfile(profile EnvironmentProfile) Config`
- `app.go`: 初始化时从 DB 加载 profile，fallback 到 DefaultConfig
- `app.go`: 新增 `ApplyEnvironmentProfile(profileID string)` 方法

### Gap 4: Web API
**现状**: 无 environment 相关 API。
**动作**:
- `web.go`: GET `/api/environment/profiles` — 列出所有 profile
- `web.go`: POST `/api/environment/profile` — 创建/更新 profile
- `web.go`: GET `/api/environment/active` — 获取当前激活 profile
- `web.go`: POST `/api/environment/activate` — 激活指定 profile

### Gap 5: Web 前端 Environment 面板
**现状**: Inspector 无环境信息面板。
**动作**:
- Inspector 运行面板增加 "环境" 区域
- 显示当前 profile 名称、沙箱级别、网络策略、路径配置
- Profile 选择下拉框
- 简洁卡片式展示

---

## 执行计划

| Step | 内容 | 文件 | 依赖 |
|------|------|------|------|
| Step 1 | EnvironmentProfile 类型 + DefaultProfile | types.go | 无 |
| Step 2 | DB 表 + CRUD 方法 | db.go | Step1 |
| Step 3 | ConfigFromProfile 转换 + App 集成 | sandbox.go + app.go | Step1 |
| Step 4 | Web API 4 个端点 | web.go | Step2+3 |
| Step 5 | Web 前端 Environment 面板 | web.go HTML/CSS/JS | Step4 |
| Step 6 | 测试 | db_test.go + sandbox_test.go | Step2+3 |
| Step 7 | 全量验证 + Git 提交 | ALL | ALL |