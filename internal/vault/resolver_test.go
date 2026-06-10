package vault

import (
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func testKeyLikeValue(suffix string) string {
	return strings.Join([]string{string([]byte{'s', 'k'}), suffix}, "-")
}

func TestSyncFromProviders_HasAPIKey(t *testing.T) {
	v := New()
	v.SyncFromProviders(map[types.ModelProvider]struct {
		EnvAPIKey   string
		HasAPIKey   bool
		Description string
	}{
		types.ProviderOpenAI: {EnvAPIKey: "OPENAI_API_KEY", HasAPIKey: true, Description: "OpenAI"},
	})

	e, ok := v.Get("openai", ScopeProvider)
	if !ok {
		t.Fatal("应找到 openai 条目")
	}
	if e.Source != SourceEnvironment {
		t.Errorf("Source = %q, want %q", e.Source, SourceEnvironment)
	}
	if e.Status != StatusLoaded {
		t.Errorf("Status = %q, want %q", e.Status, StatusLoaded)
	}
}

func TestSyncFromProviders_EmptyEnvAPIKey(t *testing.T) {
	v := New()
	v.SyncFromProviders(map[types.ModelProvider]struct {
		EnvAPIKey   string
		HasAPIKey   bool
		Description string
	}{
		types.ProviderOllama: {EnvAPIKey: "", HasAPIKey: false, Description: "Ollama"},
	})

	e, ok := v.Get("ollama", ScopeProvider)
	if !ok {
		t.Fatal("应找到 ollama 条目")
	}
	if e.Source != SourceNotRequired {
		t.Errorf("Source = %q, want %q", e.Source, SourceNotRequired)
	}
	if e.Status != StatusLoaded {
		t.Errorf("Status = %q, want %q", e.Status, StatusLoaded)
	}
}

func TestSyncFromProviders_MissingKey(t *testing.T) {
	v := New()
	v.SyncFromProviders(map[types.ModelProvider]struct {
		EnvAPIKey   string
		HasAPIKey   bool
		Description string
	}{
		types.ProviderAnthropic: {EnvAPIKey: "ANTHROPIC_API_KEY", HasAPIKey: false, Description: "Anthropic"},
	})

	e, ok := v.Get("anthropic", ScopeProvider)
	if !ok {
		t.Fatal("应找到 anthropic 条目")
	}
	if e.Source != SourceMissing {
		t.Errorf("Source = %q, want %q", e.Source, SourceMissing)
	}
	if e.Status != StatusMissing {
		t.Errorf("Status = %q, want %q", e.Status, StatusMissing)
	}
}

func TestResolveCredential_VaultHasEntry(t *testing.T) {
	v := New()
	v.Register(CredentialEntry{
		Provider:   "openai",
		Scope:      ScopeProvider,
		Source:     SourceEnvironment,
		Status:     StatusLoaded,
		EnvVarName: "OPENAI_API_KEY",
	})

	metas := []ProviderMeta{{Provider: "openai", EnvAPIKey: "OPENAI_API_KEY"}}
	e := v.ResolveCredential("openai", metas)
	if e.Source != SourceEnvironment {
		t.Errorf("应返回 Vault 中已有条目，Source = %q", e.Source)
	}
}

func TestResolveCredential_VaultNoEntry(t *testing.T) {
	v := New()
	metas := []ProviderMeta{{Provider: "openai", EnvAPIKey: "OPENAI_API_KEY", Description: "OpenAI"}}
	e := v.ResolveCredential("openai", metas)
	// 环境变量未设置，应为 missing
	if e.Source != SourceMissing {
		t.Errorf("Source = %q, want %q", e.Source, SourceMissing)
	}
}

func TestResolveAll_VaultOnly(t *testing.T) {
	v := New()
	v.Register(CredentialEntry{
		Provider: "openai",
		Scope:    ScopeProvider,
		Source:   SourceEnvironment,
		Status:   StatusLoaded,
	})

	entries := v.ResolveAll(nil)
	if len(entries) != 1 {
		t.Fatalf("应返回 1 条，实际 %d 条", len(entries))
	}
	if entries[0].Provider != "openai" {
		t.Errorf("Provider = %q, want openai", entries[0].Provider)
	}
}

func TestResolveAll_MetasOnly(t *testing.T) {
	v := New()
	metas := []ProviderMeta{
		{Provider: "ollama", EnvAPIKey: "", Description: "Ollama"},
	}

	entries := v.ResolveAll(metas)
	if len(entries) < 1 {
		t.Fatalf("应至少返回 1 条，实际 %d 条", len(entries))
	}
	found := false
	for _, e := range entries {
		if e.Provider == "ollama" {
			found = true
			if e.Source != SourceNotRequired {
				t.Errorf("Ollama Source = %q, want %q", e.Source, SourceNotRequired)
			}
		}
	}
	if !found {
		t.Error("应包含 ollama 条目")
	}
}

func TestResolveAll_Dedup(t *testing.T) {
	v := New()
	v.Register(CredentialEntry{
		Provider: "openai",
		Scope:    ScopeProvider,
		Source:   SourceEnvironment,
		Status:   StatusLoaded,
	})

	metas := []ProviderMeta{
		{Provider: "openai", EnvAPIKey: "OPENAI_API_KEY"},
		{Provider: "ollama", EnvAPIKey: ""},
	}

	entries := v.ResolveAll(metas)
	// openai 不应重复
	openaiCount := 0
	for _, e := range entries {
		if e.Provider == "openai" {
			openaiCount++
		}
	}
	if openaiCount != 1 {
		t.Errorf("openai 出现 %d 次，应只出现 1 次（去重）", openaiCount)
	}
}

func TestDetectCredentialEntry_EmptyEnvAPIKey(t *testing.T) {
	metas := []ProviderMeta{
		{Provider: "ollama", EnvAPIKey: "", Description: "Ollama"},
	}
	e := detectCredentialEntry("ollama", metas)
	if e.Source != SourceNotRequired {
		t.Errorf("Source = %q, want %q", e.Source, SourceNotRequired)
	}
	if e.Status != StatusLoaded {
		t.Errorf("Status = %q, want %q", e.Status, StatusLoaded)
	}
}

func TestDetectCredentialEntry_EnvSet(t *testing.T) {
	t.Setenv("TEST_VAULT_KEY", "test-value-123")
	metas := []ProviderMeta{
		{Provider: "test-provider", EnvAPIKey: "TEST_VAULT_KEY", Description: "Test"},
	}
	e := detectCredentialEntry("test-provider", metas)
	if e.Source != SourceEnvironment {
		t.Errorf("Source = %q, want %q", e.Source, SourceEnvironment)
	}
	if e.Status != StatusLoaded {
		t.Errorf("Status = %q, want %q", e.Status, StatusLoaded)
	}
}

func TestDetectCredentialEntry_EnvNotSet(t *testing.T) {
	metas := []ProviderMeta{
		{Provider: "missing-provider", EnvAPIKey: "MISSING_VAULT_KEY_12345", Description: "Missing"},
	}
	e := detectCredentialEntry("missing-provider", metas)
	if e.Source != SourceMissing {
		t.Errorf("Source = %q, want %q", e.Source, SourceMissing)
	}
	if e.Status != StatusMissing {
		t.Errorf("Status = %q, want %q", e.Status, StatusMissing)
	}
}

func TestDetectCredentialEntry_NotInMetas(t *testing.T) {
	e := detectCredentialEntry("unknown-provider", nil)
	if e.Source != SourceUnknown {
		t.Errorf("Source = %q, want %q", e.Source, SourceUnknown)
	}
	if e.Status != StatusMissing {
		t.Errorf("Status = %q, want %q", e.Status, StatusMissing)
	}
}

func TestScrubEventData_StringSlice(t *testing.T) {
	input := []string{"api_key=" + testKeyLikeValue("proj-abc123def456ghi789")}
	result := ScrubEventData(input)
	slice, ok := result.([]string)
	if !ok {
		t.Fatalf("expected []string, got %T", result)
	}
	if slice[0] != "api_key=<redacted>" {
		t.Errorf("got %q, want %q", slice[0], "api_key=<redacted>")
	}
}

func TestScrubEventData_NestedMap(t *testing.T) {
	input := map[string]any{
		"nested": map[string]any{
			"key": "api_key=" + testKeyLikeValue("abc123def456"),
		},
	}
	result := ScrubEventData(input)
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", result)
	}
	nested, ok := m["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map, got %T", m["nested"])
	}
	if nested["key"] != "api_key=<redacted>" {
		t.Errorf("nested key = %q, want redacted", nested["key"])
	}
}

func TestVault_NilEntries(t *testing.T) {
	v := &Vault{} // 不调用 New()，entries 为 nil

	v.Register(CredentialEntry{Provider: "test", Scope: ScopeProvider, Status: StatusLoaded})
	_, ok := v.Get("test", ScopeProvider)
	if !ok {
		t.Error("Register 后应能 Get")
	}

	list := v.List()
	if len(list) != 1 {
		t.Errorf("List 返回 %d 条，want 1", len(list))
	}
}

func TestVault_Get_NotFound(t *testing.T) {
	v := New()
	_, ok := v.Get("nonexistent", ScopeProvider)
	if ok {
		t.Error("不存在的条目应返回 false")
	}
}
