package vault

import (
	"strings"
	"testing"
)

func testSecretValue(prefix, body string) string {
	return prefix + "-" + body
}

func testJWTValue(parts ...string) string {
	return strings.Join(parts, ".")
}

func TestScrubSecrets(t *testing.T) {
	openAIKey := testSecretValue("sk", "abc123def456")
	projectKey := testSecretValue("sk", "proj-abc123def456ghi789")
	tokenPlanKey := testSecretValue("tp", "fixture1")
	githubToken := "ghp_" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	awsKey := "AKIA" + "IOSFODNN7EXAMPLE"
	jwt := testJWTValue("eyJhbGciOiJIUzI1NiJ9", "abc")
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"api_key assignment", "api_key=" + openAIKey, `api_key=<redacted>`},
		{"bearer token", "Authorization: Bearer " + jwt, `Authorization: bearer <redacted>`},
		{"sk-key", "key=" + projectKey, `key=sk-<redacted>`},
		{"token-plan key", "provider echoed " + tokenPlanKey, `provider echoed tp-<redacted>`},
		{"github token", "token=" + githubToken, `token=<redacted>`},
		{"aws key", "aws_key=" + awsKey, `aws_key=AKIA<redacted>`},
		{"password assignment", `password=mysecret123`, `password=<redacted>`},
		{"token assignment", "auth_token=" + "abcdef1234567890abcd", `auth_token=<redacted>`},
		{"no secrets", `hello world 123`, `hello world 123`},
		{"quoted api_key", `api_key: "` + testSecretValue("sk", "longkey12345678") + `"`, `api_key=<redacted>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ScrubSecrets(tt.input)
			if got != tt.want {
				t.Errorf("ScrubSecrets(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestHasSecrets(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"api_key=" + testSecretValue("sk", "abc123def456"), true},
		{"Bearer " + testJWTValue("eyJhbGciOiJIUzI1NiJ9", "abc"), true},
		{testSecretValue("sk", "proj-abc123def456ghi789"), true},
		{testSecretValue("tp", "fixture1"), true},
		{"ghp_" + "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", true},
		{"AKIA" + "IOSFODNN7EXAMPLE", true},
		{`password=mysecret123`, true},
		{`hello world 123`, false},
		{`just a normal log line`, false},
		{`0123456789abcdef0123456789abcdef01234567`, false},
		{`VGhpcyBpcyBhIG5vcm1hbCBsb25nIGJhc2U2NC1saWtlIHN0cmluZw`, false},
	}

	for _, tt := range tests {
		got := HasSecrets(tt.input)
		if got != tt.want {
			t.Errorf("HasSecrets(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestScrubEventData(t *testing.T) {
	tests := []struct {
		name  string
		input any
		check func(t *testing.T, result any)
	}{
		{
			"string with secret",
			"api_key=" + testSecretValue("sk", "abc123def456"),
			func(t *testing.T, result any) {
				s, ok := result.(string)
				if !ok {
					t.Fatal("expected string")
				}
				if s != "api_key=<redacted>" {
					t.Errorf("got %q", s)
				}
			},
		},
		{
			"map with secret",
			map[string]any{"header": "Authorization: Bearer " + testJWTValue("eyJhbGciOiJIUzI1NiJ9", "abc")},
			func(t *testing.T, result any) {
				m, ok := result.(map[string]any)
				if !ok {
					t.Fatal("expected map")
				}
				if m["header"] != "Authorization: bearer <redacted>" {
					t.Errorf("got %q", m["header"])
				}
			},
		},
		{
			"slice with secret",
			[]any{testSecretValue("sk", "proj-abc123def456ghi789")},
			func(t *testing.T, result any) {
				s, ok := result.([]any)
				if !ok {
					t.Fatal("expected slice")
				}
				if s[0] != "sk-<redacted>" {
					t.Errorf("got %q", s[0])
				}
			},
		},
		{
			"non-string value",
			42,
			func(t *testing.T, result any) {
				if result != 42 {
					t.Errorf("got %v", result)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ScrubEventData(tt.input)
			tt.check(t, result)
		})
	}
}

func TestVaultRegisterAndGet(t *testing.T) {
	v := New()
	entry := CredentialEntry{
		Provider:   "openai",
		EnvVarName: "OPENAI_API_KEY",
		Scope:      ScopeProvider,
		Source:     SourceEnvironment,
		Status:     StatusLoaded,
	}
	v.Register(entry)

	got, ok := v.Get("openai", ScopeProvider)
	if !ok {
		t.Fatal("expected to find entry")
	}
	if got.Provider != "openai" {
		t.Errorf("Provider = %q, want %q", got.Provider, "openai")
	}
	if got.EnvVarName != "OPENAI_API_KEY" {
		t.Errorf("EnvVarName = %q, want %q", got.EnvVarName, "OPENAI_API_KEY")
	}
	if got.Status != StatusLoaded {
		t.Errorf("Status = %q, want %q", got.Status, StatusLoaded)
	}
}

func TestVaultList(t *testing.T) {
	v := New()
	v.Register(CredentialEntry{Provider: "openai", Scope: ScopeProvider, Status: StatusLoaded})
	v.Register(CredentialEntry{Provider: "anthropic", Scope: ScopeProvider, Status: StatusMissing})

	list := v.List()
	if len(list) != 2 {
		t.Fatalf("List() returned %d entries, want 2", len(list))
	}
}

func TestVaultHealth(t *testing.T) {
	v := New()
	v.Register(CredentialEntry{Provider: "openai", Scope: ScopeProvider, Status: StatusLoaded, Source: SourceEnvironment})
	v.Register(CredentialEntry{Provider: "anthropic", Scope: ScopeProvider, Status: StatusMissing, Source: SourceMissing})
	v.Register(CredentialEntry{Provider: "ollama", Scope: ScopeProvider, Status: StatusLoaded, Source: SourceNotRequired})

	h := v.Health()
	if h.Total != 3 {
		t.Errorf("Total = %d, want 3", h.Total)
	}
	if h.Loaded != 1 {
		t.Errorf("Loaded = %d, want 1", h.Loaded)
	}
	if h.Missing != 1 {
		t.Errorf("Missing = %d, want 1", h.Missing)
	}
	if h.NotNeeded != 1 {
		t.Errorf("NotNeeded = %d, want 1", h.NotNeeded)
	}
}

func TestScrubMapValues(t *testing.T) {
	input := map[string]string{
		"api_key": testSecretValue("sk", "abc123def456"),
		"auth":    "Bearer " + testJWTValue("eyJhbGciOiJIUzI1NiJ9", "abc"),
		"normal":  "hello world",
		"secret":  "mysecret",
		"token":   "tok_abc123",
	}
	result := ScrubMapValues(input)

	if result["api_key"] != "<redacted>" {
		t.Errorf("api_key = %q, want <redacted>", result["api_key"])
	}
	if result["auth"] != "<redacted>" {
		t.Errorf("auth = %q, want <redacted>", result["auth"])
	}
	if result["normal"] != "hello world" {
		t.Errorf("normal = %q, want hello world", result["normal"])
	}
	if result["secret"] != "<redacted>" {
		t.Errorf("secret = %q, want <redacted>", result["secret"])
	}
	if result["token"] != "<redacted>" {
		t.Errorf("token = %q, want <redacted>", result["token"])
	}
}
