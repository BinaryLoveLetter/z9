package app

import (
	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/vault"
)

// syncVaultFromProviders 从 Provider 配置同步凭证元数据到 Vault
func (a *App) syncVaultFromProviders() {
	if a.Vault == nil || a.Config == nil {
		return
	}
	for _, d := range provider.DetectableProviders {
		entry := a.Vault.ResolveCredential(d.Provider)
		if a.DB != nil {
			persisted, err := a.DB.ListVaultEntriesByScope(vault.ScopeProvider)
			if err == nil {
				for _, pe := range persisted {
					if pe.Provider == string(d.Provider) {
						entry.ID = pe.ID
						entry.CreatedAt = pe.CreatedAt
						break
					}
				}
			}
			if entry.ID == "" {
				_ = a.DB.SaveVaultEntry(&entry)
			} else {
				_ = a.DB.SaveVaultEntry(&entry)
			}
		}
		a.Vault.Register(entry)
	}
}
