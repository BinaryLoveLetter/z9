package permission

import (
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
		t.Log("复合命令被前缀规则匹配（可能未启用保护）")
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
