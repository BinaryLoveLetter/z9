package vault

import (
	"time"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Vault — 凭证引用模型
// 绝不存储真实 API Key 值，只保存引用元数据（环境变量名、来源标记）
// ============================================================================

// CredentialSource 凭证来源
type CredentialSource string

const (
	SourceEnvironment  CredentialSource = "environment"
	SourceConfigFile   CredentialSource = "config_file"
	SourceNotRequired  CredentialSource = "not_required"
	SourceMissing      CredentialSource = "missing"
	SourceUnknown      CredentialSource = "unknown"
)

// CredentialStatus 凭证状态
type CredentialStatus string

const (
	StatusLoaded  CredentialStatus = "loaded"
	StatusMissing CredentialStatus = "missing"
	StatusError   CredentialStatus = "error"
)

// CredentialScope 凭证作用域
type CredentialScope string

const (
	ScopeProvider CredentialScope = "provider"
	ScopeMCP      CredentialScope = "mcp"
	ScopeLSP      CredentialScope = "lsp"
	ScopeCustom   CredentialScope = "custom"
)

// CredentialEntry 凭证元数据条目（不含真实值）
type CredentialEntry struct {
	ID          string           `json:"id"`
	Provider    string           `json:"provider"`
	EnvVarName  string           `json:"env_var_name,omitempty"`
	Scope       CredentialScope  `json:"scope"`
	Source      CredentialSource `json:"source"`
	Status      CredentialStatus `json:"status"`
	Description string           `json:"description,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// CredentialHealth 凭证健康摘要
type CredentialHealth struct {
	Total     int              `json:"total"`
	Loaded    int              `json:"loaded"`
	Missing   int              `json:"missing"`
	NotNeeded int              `json:"not_needed"`
	Entries   []CredentialEntry `json:"entries"`
}

// Vault 凭证管理器
type Vault struct {
	entries map[string]CredentialEntry
}

// New 创建 Vault 实例
func New() *Vault {
	return &Vault{
		entries: make(map[string]CredentialEntry),
	}
}

// Register 注册凭证元数据
func (v *Vault) Register(entry CredentialEntry) {
	if v.entries == nil {
		v.entries = make(map[string]CredentialEntry)
	}
	key := entryKey(entry.Provider, entry.Scope)
	entry.UpdatedAt = time.Now()
	if _, exists := v.entries[key]; !exists {
		entry.CreatedAt = entry.UpdatedAt
	}
	v.entries[key] = entry
}

// Get 获取凭证元数据
func (v *Vault) Get(provider string, scope CredentialScope) (CredentialEntry, bool) {
	if v.entries == nil {
		return CredentialEntry{}, false
	}
	e, ok := v.entries[entryKey(provider, scope)]
	return e, ok
}

// List 列出所有凭证元数据
func (v *Vault) List() []CredentialEntry {
	if v.entries == nil {
		return nil
	}
	out := make([]CredentialEntry, 0, len(v.entries))
	for _, e := range v.entries {
		out = append(out, e)
	}
	return out
}

// Health 返回凭证健康摘要
func (v *Vault) Health() CredentialHealth {
	h := CredentialHealth{
		Entries: v.List(),
	}
	for _, e := range h.Entries {
		h.Total++
		if e.Source == SourceNotRequired {
			h.NotNeeded++
		} else {
			switch e.Status {
			case StatusLoaded:
				h.Loaded++
			case StatusMissing:
				h.Missing++
			}
		}
	}
	return h
}

// SyncFromProviders 从 Provider 配置同步凭证元数据
func (v *Vault) SyncFromProviders(providers map[types.ModelProvider]struct {
	EnvAPIKey   string
	HasAPIKey   bool
	Description string
}) {
	for name, info := range providers {
		source := SourceMissing
		status := StatusMissing
		if info.EnvAPIKey == "" {
			source = SourceNotRequired
			status = StatusLoaded
		}
		if info.HasAPIKey {
			source = SourceEnvironment
			status = StatusLoaded
		}
		v.Register(CredentialEntry{
			Provider:    string(name),
			EnvVarName:  info.EnvAPIKey,
			Scope:       ScopeProvider,
			Source:      source,
			Status:      status,
			Description: info.Description,
		})
	}
}

func entryKey(provider string, scope CredentialScope) string {
	return provider + ":" + string(scope)
}
