package db

import (
	"github.com/alaric-ai/alaric/internal/vault"
	"testing"
)

func TestVaultEntryCRUD(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	e1 := &vault.CredentialEntry{
		Provider:    "openai",
		EnvVarName:  "OPENAI_API_KEY",
		Scope:       vault.ScopeProvider,
		Source:      vault.SourceEnvironment,
		Status:      vault.StatusLoaded,
		Description: "OpenAI GPT Provider",
	}
	if err := database.SaveVaultEntry(e1); err != nil {
		t.Fatalf("SaveVaultEntry 1 failed: %v", err)
	}
	if e1.ID == "" {
		t.Fatal("expected ID to be set after save")
	}

	got, err := database.GetVaultEntry(e1.ID)
	if err != nil {
		t.Fatalf("GetVaultEntry failed: %v", err)
	}
	if got.Provider != "openai" {
		t.Errorf("Provider = %q, want %q", got.Provider, "openai")
	}
	if got.EnvVarName != "OPENAI_API_KEY" {
		t.Errorf("EnvVarName = %q, want %q", got.EnvVarName, "OPENAI_API_KEY")
	}
	if got.Scope != vault.ScopeProvider {
		t.Errorf("Scope = %q, want %q", got.Scope, vault.ScopeProvider)
	}
	if got.Source != vault.SourceEnvironment {
		t.Errorf("Source = %q, want %q", got.Source, vault.SourceEnvironment)
	}
	if got.Status != vault.StatusLoaded {
		t.Errorf("Status = %q, want %q", got.Status, vault.StatusLoaded)
	}

	e2 := &vault.CredentialEntry{
		Provider: "ollama",
		Scope:    vault.ScopeProvider,
		Source:   vault.SourceNotRequired,
		Status:   vault.StatusLoaded,
	}
	if err := database.SaveVaultEntry(e2); err != nil {
		t.Fatalf("SaveVaultEntry 2 failed: %v", err)
	}

	entries, err := database.ListVaultEntries()
	if err != nil {
		t.Fatalf("ListVaultEntries failed: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("ListVaultEntries returned %d, want 2", len(entries))
	}

	providerEntries, err := database.ListVaultEntriesByScope(vault.ScopeProvider)
	if err != nil {
		t.Fatalf("ListVaultEntriesByScope failed: %v", err)
	}
	if len(providerEntries) != 2 {
		t.Errorf("ListVaultEntriesByScope returned %d, want 2", len(providerEntries))
	}

	if err := database.DeleteVaultEntry(e1.ID); err != nil {
		t.Fatalf("DeleteVaultEntry failed: %v", err)
	}
	_, err = database.GetVaultEntry(e1.ID)
	if err == nil {
		t.Error("expected error after delete, got nil")
	}
}
