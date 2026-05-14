package vault

import (
	"os"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// Runtime Resolver — 凭证运行时解析
// 只返回凭证状态，绝不返回真实值
// ============================================================================

// ResolveCredential 解析指定 Provider 的凭证状态
func (v *Vault) ResolveCredential(providerName types.ModelProvider) CredentialEntry {
	if e, ok := v.Get(string(providerName), ScopeProvider); ok {
		return e
	}
	return detectCredentialEntry(providerName)
}

// ResolveAll 解析所有已知 Provider 的凭证状态
func (v *Vault) ResolveAll() []CredentialEntry {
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

	for _, d := range provider.DetectableProviders {
		key := entryKey(string(d.Provider), ScopeProvider)
		if !seen[key] {
			seen[key] = true
			out = append(out, detectCredentialEntry(d.Provider))
		}
	}

	return out
}

// detectCredentialEntry 从环境变量检测凭证状态
func detectCredentialEntry(providerName types.ModelProvider) CredentialEntry {
	for _, d := range provider.DetectableProviders {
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
