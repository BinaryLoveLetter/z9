package vault

import (
	"os"

	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Runtime Resolver — 凭证运行时解析
// 只返回凭证状态，绝不返回真实值
// ============================================================================

// ProviderMeta Provider 元数据，由调用方注入，解耦 vault 对 provider 包的依赖
type ProviderMeta struct {
	Provider    types.ModelProvider
	EnvAPIKey   string
	Description string
}

// ResolveCredential 解析指定 Provider 的凭证状态
func (v *Vault) ResolveCredential(providerName types.ModelProvider, metas []ProviderMeta) CredentialEntry {
	if e, ok := v.Get(string(providerName), ScopeProvider); ok {
		return e
	}
	return DetectCredential(providerName, metas)
}

// ResolveAll 解析所有已知 Provider 的凭证状态
func (v *Vault) ResolveAll(metas []ProviderMeta) []CredentialEntry {
	seen := make(map[string]bool)
	var out []CredentialEntry

	for _, e := range v.List() {
		if e.Scope == ScopeProvider {
			key := entryKey(e.Provider, e.Scope)
			if !seen[key] {
				seen[key] = true
				out = append(out, e)
			}
		}
	}

	for _, d := range metas {
		key := entryKey(string(d.Provider), ScopeProvider)
		if !seen[key] {
			seen[key] = true
			out = append(out, DetectCredential(d.Provider, metas))
		}
	}

	return out
}

// DetectCredential 从当前进程环境重新检测 provider 凭证元数据，不复用 Vault 缓存。
func DetectCredential(providerName types.ModelProvider, metas []ProviderMeta) CredentialEntry {
	return detectCredentialEntry(providerName, metas)
}

// detectCredentialEntry 从环境变量检测凭证状态
func detectCredentialEntry(providerName types.ModelProvider, metas []ProviderMeta) CredentialEntry {
	for _, d := range metas {
		if d.Provider != providerName {
			continue
		}
		if d.EnvAPIKey == "" {
			return CredentialEntry{
				Provider:    string(providerName),
				Scope:       ScopeProvider,
				Source:      SourceNotRequired,
				Status:      StatusLoaded,
				Description: d.Description,
			}
		}
		apiKey := os.Getenv(d.EnvAPIKey)
		if apiKey != "" {
			return CredentialEntry{
				Provider:    string(providerName),
				EnvVarName:  d.EnvAPIKey,
				Scope:       ScopeProvider,
				Source:      SourceEnvironment,
				Status:      StatusLoaded,
				Description: d.Description,
			}
		}
		return CredentialEntry{
			Provider:    string(providerName),
			EnvVarName:  d.EnvAPIKey,
			Scope:       ScopeProvider,
			Source:      SourceMissing,
			Status:      StatusMissing,
			Description: d.Description,
		}
	}
	return CredentialEntry{
		Provider: string(providerName),
		Scope:    ScopeProvider,
		Source:   SourceUnknown,
		Status:   StatusMissing,
	}
}
