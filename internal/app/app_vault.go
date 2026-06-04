package app

import (
	"log/slog"

	"github.com/alaric-ai/alaric/internal/provider"
	"github.com/alaric-ai/alaric/internal/vault"
)

// providerMetas 将 provider.DetectableProviders 转换为 vault.ProviderMeta 切片
func providerMetas() []vault.ProviderMeta {
	dps := provider.DetectableProviders
	metas := make([]vault.ProviderMeta, len(dps))
	for i, d := range dps {
		metas[i] = vault.ProviderMeta{
			Provider:    d.Provider,
			EnvAPIKey:   d.EnvAPIKey,
			Description: d.Description,
		}
	}
	return metas
}

// syncVaultFromProviders 从 Provider 配置同步凭证元数据到 Vault
func (a *App) syncVaultFromProviders() {
	if a.Vault == nil || a.Config == nil {
		return
	}
	metas := providerMetas()
	for _, d := range provider.DetectableProviders {
		entry := a.Vault.ResolveCredential(d.Provider, metas)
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
				if err := a.DB.SaveVaultEntry(&entry); err != nil {
					slog.Warn("vault: save new entry failed", "provider", d.Provider, "error", err)
					continue
				}
			} else {
				if err := a.DB.SaveVaultEntry(&entry); err != nil {
					slog.Warn("vault: update entry failed", "provider", d.Provider, "error", err)
					continue
				}
			}
		}
		a.Vault.Register(entry)
	}
}
