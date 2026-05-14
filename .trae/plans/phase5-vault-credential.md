# Phase 5: Vault / 凭证引用模型

## 目标
把当前分散的凭证处理统一为 Vault 模型，确保 API Key 永远不进入日志、事件、工具输出和 Web 响应。

## 当前状态
- API Key 通过 `.alaric.toml` 或环境变量加载，存储在 `ProviderConfig.APIKey` 和 `ProviderEntry.APIKey` 中
- 三层独立脱敏逻辑：`web.go`、`harness.go`、`safety.go`（正则基本一致但有微妙差异）
- `webCredentialSummary` 已只显示环境变量名，不显示值
- `ProviderEntry.APIKey` 有 `json:"api_key"` 标签，存在序列化泄露风险

## 执行步骤

### Step 1: Vault 类型定义 (`internal/vault/vault.go`)
- 定义 `CredentialEntry` 类型：provider、env_var_name、scope、source、status
- 定义 `Vault` 结构体：管理凭证元数据，提供安全查询接口
- 绝不存储真实 API Key 值，只保存引用信息（环境变量名、来源标记）

### Step 2: DB 持久化 (`internal/db/db.go`)
- 新增 `vault_entries` 表：id / provider / env_var_name / scope / source / status / created_at / updated_at
- CRUD 方法：SaveVaultEntry / GetVaultEntry / ListVaultEntries / DeleteVaultEntry
- 初始化时从 Provider 配置和环境变量自动同步 vault entries

### Step 3: 统一 Secret Scrubber (`internal/vault/scrubber.go`)
- 将 `web.go`、`harness.go`、`safety.go` 的脱敏正则统一到 `vault.ScrubSecrets()`
- 提供统一的 `ScrubEventData()` 递归脱敏函数
- 更新 `harness.go` 和 `web.go` 调用统一接口

### Step 4: Runtime Resolver (`internal/vault/resolver.go`)
- `ResolveCredential(provider)` — 返回凭证状态（loaded/missing/source），不返回值
- `CredentialHealth()` — 返回所有凭证的健康状态摘要
- 集成到 App 初始化流程

### Step 5: Web API + 前端
- 新增 `/api/vault/entries` — 列出所有凭证元数据
- 新增 `/api/vault/health` — 凭证健康状态
- 更新 Web Runtime 面板，展示 Vault 凭证状态
- 确保 `ProviderEntry.APIKey` 不再通过 JSON 序列化泄露

### Step 6: 测试覆盖
- Vault CRUD 测试
- Scrubber 统一脱敏测试
- Resolver 凭证健康测试
- Web API 安全测试（确认无 key 泄露）

### Step 7: 全量验证 + Git 提交
