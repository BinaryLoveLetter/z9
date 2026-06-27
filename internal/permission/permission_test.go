package permission

import (
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestMatchWildcard_Exact(t *testing.T) {
	if !matchWildcard("npm install", "npm install") {
		t.Error("精确匹配应返回 true")
	}
	if matchWildcard("npm install", "npm run") {
		t.Error("不相同应返回 false")
	}
}

func TestMatchWildcard_Prefix(t *testing.T) {
	if !matchWildcard("npm install", "npm *") {
		t.Error("前缀匹配应匹配 npm install")
	}
	if !matchWildcard("npm run test", "npm *") {
		t.Error("前缀匹配应匹配 npm run test")
	}
	if !matchWildcard("npm test -- --coverage", "npm *") {
		t.Error("前缀匹配应匹配长命令")
	}
}

func TestMatchWildcard_Glob(t *testing.T) {
	if !matchWildcard("src/main.go", "*.go") {
		t.Error("glob 应匹配")
	}
	if !matchWildcard("src/internal/tools/builtin.go", "src/**/*.go") {
		t.Error("glob 应匹配深层路径: src/**/*.go")
	}
	if matchWildcard("README.md", "*.go") {
		t.Error(".md 不应匹配 *.go")
	}
}

func TestMatchWildcard_CompoundProtection(t *testing.T) {
	// npm * 不应该匹配包含 && 的复合命令
	result := matchWildcard("npm install && rm -rf /", "npm *")
	// 复合命令保护：前缀规则不匹配复合命令
	if result {
		t.Error("复合命令不应被命令型通配符规则匹配")
	}
	if matchWildcard("go test || echo pwned", "go test *") {
		t.Error("复合命令不应通过 glob fallback 匹配命令型规则")
	}
}

func TestEngine_CheckDenyPriority(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "rm *", Behavior: "deny", Source: "test",
	})
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "rm *", Behavior: "allow", Source: "test",
	})

	result := engine.Check("bash", "rm -rf /tmp", types.ToolContext{})
	if result.Behavior != "deny" {
		t.Errorf("deny 应优先于 allow，得到: %s", result.Behavior)
	}
}

func TestEngine_CheckBypass(t *testing.T) {
	engine := NewEngine(types.ModeBypass)

	result := engine.Check("bash", "rm -rf /", types.ToolContext{})
	if result.Behavior != "allow" {
		t.Errorf("bypass 模式应允许所有操作，得到: %s", result.Behavior)
	}
}

func TestEngine_CheckDangerousBashDeniedBeforeRules(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "*", Behavior: "allow", Source: "test",
	})

	cases := []string{
		"rm -rf /",
		"git status; rm -rf /*",
		"git push origin main",
		"env GIT_SSH_COMMAND=ssh git push origin main",
		"git reset --hard HEAD",
		"git clean -fdx",
		`rmdir /s /q C:\repo`,
		`rm -rf %USERPROFILE%\*`,
		"Remove-Item -Recurse -Force .",
		`python -c "print(1)"`,
		`python.exe -c "print(1)"`,
		`python -cprint(1)`,
		`node -e "console.log(1)"`,
		`node.exe -e "console.log(1)"`,
		`C:\Node\node.exe -e "console.log(1)"`,
		`node --eval=console.log(1)`,
		`powershell -Command "Get-ChildItem"`,
		`powershell.exe -Command "Get-ChildItem"`,
		`pwsh.exe -c "Get-ChildItem"`,
		"cmd /c dir",
		"cmd.exe /c dir",
		`C:\Windows\System32\cmd.exe /c dir`,
	}

	for _, command := range cases {
		result := engine.Check("bash", command, types.ToolContext{})
		if result.Behavior != "deny" {
			t.Errorf("%q 应被系统级拒绝，得到: %s", command, result.Behavior)
		}
		if result.Rule != "system_dangerous_bash" {
			t.Errorf("%q 应命中 system_dangerous_bash，得到: %s", command, result.Rule)
		}
	}
}

func TestEngine_CheckSafeBashCommandsStillUseRules(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRules(SafeGitRules())
	engine.AddRules(SafeBuildRules())

	cases := []string{
		"git status",
		"git diff -- README.md",
		"go test ./...",
	}

	for _, command := range cases {
		result := engine.Check("bash", command, types.ToolContext{})
		if result.Behavior != "allow" {
			t.Errorf("%q 应继续按安全规则允许，得到: %s", command, result.Behavior)
		}
	}

	result := engine.Check("bash", "rm -rf .alaric/tmp", types.ToolContext{})
	if result.Behavior == "deny" {
		t.Errorf("工作区内具体临时目录删除不应被硬拒绝，得到: %s", result.Reason)
	}
}

func TestSafeGitRules_DoNotAllowMutatingGitCommands(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRules(SafeGitRules())

	readOnlyCases := []string{
		"git branch",
		"git branch -a",
		"git branch --show-current",
		"git branch --list feature/*",
	}
	for _, command := range readOnlyCases {
		result := engine.Check("bash", command, types.ToolContext{})
		if result.Behavior != "allow" {
			t.Fatalf("%q should be allowed by safe git rules, got %#v", command, result)
		}
	}

	mutatingCases := []string{
		"git branch -D old",
		"git branch -d old",
		"git checkout -b feature/test",
		"git switch feature/test",
		"git commit -m test",
	}
	for _, command := range mutatingCases {
		result := engine.Check("bash", command, types.ToolContext{})
		if result.Behavior != "ask" {
			t.Fatalf("%q should require confirmation, got %#v", command, result)
		}
	}
}

func TestEngine_CheckPlanMode(t *testing.T) {
	engine := NewEngine(types.ModePlan)

	result := engine.Check("read", "anyfile", types.ToolContext{})
	if result.Behavior != "allow" {
		t.Errorf("plan 模式应允许读取，得到: %s", result.Behavior)
	}

	result = engine.Check("write", "anyfile", types.ToolContext{})
	if result.Behavior != "deny" {
		t.Errorf("plan 模式应拒绝写入，得到: %s", result.Behavior)
	}

	result = engine.Check("bash", "ls", types.ToolContext{})
	if result.Behavior != "deny" {
		t.Errorf("plan 模式应拒绝 bash，得到: %s", result.Behavior)
	}
}

func TestEngine_CheckDontAsk(t *testing.T) {
	engine := NewEngine(types.ModeDontAsk)

	result := engine.Check("bash", "ls -la", types.ToolContext{})
	if result.Behavior != "deny" {
		t.Errorf("dont_ask 模式无规则时应拒绝，得到: %s", result.Behavior)
	}
}

func TestEngine_AcceptEditsDenyRulesTakePriority(t *testing.T) {
	engine := NewEngine(types.ModeAcceptEdits)
	engine.AddRules(DefaultDenyRules())

	for _, toolName := range []string{"write", "copy_file", "batch_delete", "format_code", "test_coverage"} {
		result := engine.Check(toolName, ".env", types.ToolContext{})
		if result.Behavior != "deny" {
			t.Fatalf("%s 在 accept_edits 下仍应拒绝敏感路径，得到 %#v", toolName, result)
		}
	}
}

func TestEngine_FileMutationHardDeniesPrivateFileNames(t *testing.T) {
	engine := NewEngine(types.ModeAcceptEdits)

	cases := []struct {
		toolName string
		path     string
	}{
		{"write", ".z9.toml"},
		{"edit", "config/credentials.json"},
		{"patch", "nested/private.key"},
		{"copy_file", "service-account-dev.json"},
		{"batch_delete", "secrets.yaml"},
		{"format_code", "keys/id_ed25519"},
		{"export_to_file", "certs/local.pem"},
	}

	for _, tc := range cases {
		t.Run(tc.toolName+"/"+tc.path, func(t *testing.T) {
			result := engine.Check(tc.toolName, tc.path, types.ToolContext{})
			if result.Behavior != "deny" {
				t.Fatalf("expected private file path to be denied, got %#v", result)
			}
			if result.Rule != "system_sensitive_path" {
				t.Fatalf("expected system sensitive path rule, got %#v", result)
			}
		})
	}
}

func TestEngine_CheckAllowRule(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "git status", Behavior: "allow", Source: "test",
	})

	result := engine.Check("bash", "git status", types.ToolContext{})
	if result.Behavior != "allow" {
		t.Errorf("git status 应被允许，得到: %s", result.Behavior)
	}
}

func TestBuildPermissionString(t *testing.T) {
	result := BuildPermissionString("bash", "npm install")
	if result != "bash(npm install)" {
		t.Errorf("期待 'bash(npm install)'，得到 '%s'", result)
	}

	result = BuildPermissionString("read", "src/main.go")
	if result != "read(src/main.go)" {
		t.Errorf("期待 'read(src/main.go)'，得到 '%s'", result)
	}
}

func TestIsCompoundCommand(t *testing.T) {
	if !isCompoundCommand("ls && rm") {
		t.Error("&& 是复合命令")
	}
	if !isCompoundCommand("ls || rm") {
		t.Error("|| 是复合命令")
	}
	if !isCompoundCommand("ls; rm") {
		t.Error("; 是复合命令")
	}
	if !isCompoundCommand("ls | grep") {
		t.Error("| 是复合命令")
	}
	if isCompoundCommand("npm install") {
		t.Error("普通命令不是复合命令")
	}
}

func TestDefaultDenyRules_AreAllDeny(t *testing.T) {
	rules := DefaultDenyRules()
	for _, r := range rules {
		if r.Behavior != "deny" {
			t.Errorf("默认禁止规则 %s 的 behavior 应为 deny，得到 %s", r.Pattern, r.Behavior)
		}
	}
}

func TestDefaultAllowRules_AreAllAllow(t *testing.T) {
	rules := DefaultAllowRules()
	for _, r := range rules {
		if r.Behavior != "allow" {
			t.Errorf("默认允许规则 %s 的 behavior 应为 allow，得到 %s", r.Pattern, r.Behavior)
		}
	}
}

func TestDefaultAllowRules_DoNotAutoAllowNetworkTools(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRules(DefaultAllowRules())

	for _, toolName := range []string{"web_fetch", "web_search"} {
		result := engine.Check(toolName, "https://example.com", types.ToolContext{})
		if result.Behavior != "ask" {
			t.Fatalf("%s should require confirmation without an explicit rule, got %#v", toolName, result)
		}
	}
}

func TestEngine_CheckMultipleRulesSamePriority(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "git *", Behavior: "allow", Source: "test",
	})
	engine.AddRule(types.PermissionRule{
		ToolName: "bash", Pattern: "git push *", Behavior: "deny", Source: "test",
	})

	// deny 应该优先
	result := engine.Check("bash", "git push origin main", types.ToolContext{})
	if result.Behavior != "deny" {
		t.Errorf("git push 应被 deny（覆盖 allow），得到: %s", result.Behavior)
	}
}

func TestEngine_AuditTrailRecordsDecisionMetadata(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRules(SafeGitRules())

	decision := engine.Check("bash", "git status", types.ToolContext{
		SessionID: "session-1",
		AgentID:   "agent-1",
		CallID:    "call-1",
	})
	if decision.Behavior != "allow" {
		t.Fatalf("expected allow, got %#v", decision)
	}

	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected one audit record, got %d", len(trail))
	}
	got := trail[0]
	if got.Sequence != 1 || got.ToolName != "bash" || got.Input != "git status" {
		t.Fatalf("unexpected audit identity fields: %#v", got)
	}
	if got.Mode != types.ModeDefault || got.Behavior != "allow" || got.Rule == "" || got.Reason == "" {
		t.Fatalf("unexpected audit decision fields: %#v", got)
	}
	if got.SessionID != "session-1" || got.AgentID != "agent-1" || got.CallID != "call-1" {
		t.Fatalf("tool context fields were not recorded: %#v", got)
	}
	if got.CheckedAt.IsZero() {
		t.Fatalf("checked_at should be set")
	}
}

func TestEngine_AuditTrailRedactsSecretsAndRetainsRecentRecords(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.SetAuditLimit(3)

	engine.Check("web_fetch", "https://example.test/?api_key=demo-value", types.ToolContext{})
	engine.Check("bash", "curl -H 'Authorization: Bearer demo-token' https://example.test", types.ToolContext{})
	engine.Check("bash", "echo github_pat_demo", types.ToolContext{})
	classicGitHubToken := "gh" + "p_" + "demoClassicToken1234567890"
	engine.Check("bash", "echo "+classicGitHubToken, types.ToolContext{})

	trail := engine.AuditTrail()
	if len(trail) != 3 {
		t.Fatalf("expected ring buffer to retain three records, got %d", len(trail))
	}
	joined := trail[0].Input + " " + trail[1].Input + " " + trail[2].Input
	for _, forbidden := range []string{"demo-value", "demo-token", "github_pat_demo", classicGitHubToken} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("audit input leaked secret fragment %q in %q", forbidden, joined)
		}
	}
	if !strings.Contains(joined, "<redacted>") {
		t.Fatalf("expected redacted marker in audit inputs, got %q", joined)
	}
	if trail[0].Sequence != 2 || trail[1].Sequence != 3 || trail[2].Sequence != 4 {
		t.Fatalf("unexpected sequence after ring trim: %#v", trail)
	}
}

func TestSafeAuditInputPrefersEarliestSecretSeparator(t *testing.T) {
	got, truncated := safeAuditInput("../token=demo-value.txt: 拒绝访问工作目录外路径", 240)
	if truncated {
		t.Fatalf("short audit input should not be truncated")
	}
	if strings.Contains(got, "demo-value") {
		t.Fatalf("audit input leaked token value when ':' follows assignment: %q", got)
	}
	if !strings.Contains(got, "token=<redacted>") {
		t.Fatalf("audit input should keep token key and redact value, got %q", got)
	}
}

func TestEngine_AuditTrailRedactsDecisionReasonAndRule(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRule(types.PermissionRule{
		ToolName: "bash",
		Pattern:  "echo token=demo-value:*",
		Behavior: "deny",
		Source:   "test",
	})

	decision := engine.Check("bash", "echo token=demo-value: denied", types.ToolContext{})
	if decision.Behavior != "deny" {
		t.Fatalf("expected deny decision, got %#v", decision)
	}

	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected one audit record, got %d", len(trail))
	}
	joined := trail[0].Input + " " + trail[0].Reason + " " + trail[0].Rule
	if strings.Contains(joined, "demo-value") {
		t.Fatalf("audit record leaked decision reason/rule value: %#v", trail[0])
	}
	if !strings.Contains(joined, "token=<redacted>") {
		t.Fatalf("audit record should keep redacted marker, got %#v", trail[0])
	}
}

func TestEngine_ReplayAuditRecordDoesNotAppendAudit(t *testing.T) {
	engine := NewEngine(types.ModeDefault)
	engine.AddRules(SafeGitRules())

	original := engine.Check("bash", "git status", types.ToolContext{})
	if original.Behavior != "allow" {
		t.Fatalf("expected original allow, got %#v", original)
	}
	trail := engine.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("expected one audit record, got %d", len(trail))
	}

	replayed := engine.ReplayAuditRecord(trail[0], types.ToolContext{})
	if replayed.Behavior != original.Behavior || replayed.Rule != original.Rule {
		t.Fatalf("replay changed decision: original=%#v replayed=%#v", original, replayed)
	}
	if len(engine.AuditTrail()) != 1 {
		t.Fatalf("replay should not append an audit record")
	}
}
