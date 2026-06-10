package safety

import (
	"testing"

	"github.com/alaric-ai/alaric/internal/patch"
)

func TestFileChecker_DenySystemFile(t *testing.T) {
	c := DefaultFileChecker()
	result := c.checkFilePath("/etc/passwd")
	if result.Decision != Reject {
		t.Errorf("系统文件应 Reject，得到 %s", result.Decision)
	}
}

func TestFileChecker_DenySSHKey(t *testing.T) {
	c := DefaultFileChecker()
	result := c.checkFilePath("/home/user/.ssh/id_rsa")
	if result.Decision != Reject {
		t.Errorf("SSH 私钥应 Reject，得到 %s", result.Decision)
	}
}

func TestFileChecker_DenyEnvFile(t *testing.T) {
	c := DefaultFileChecker()
	result := c.checkFilePath("/project/.env")
	if result.Decision != Reject {
		t.Errorf(".env 应 Reject，得到 %s", result.Decision)
	}
}

func TestFileChecker_DenyPathTraversal(t *testing.T) {
	c := DefaultFileChecker()
	result := c.checkFilePath("../../../etc/passwd")
	if result.Decision != Reject {
		t.Errorf("路径遍历应 Reject，得到 %s", result.Decision)
	}
}

func TestFileChecker_AllowNormalFile(t *testing.T) {
	c := DefaultFileChecker()
	result := c.checkFilePath("src/main.go")
	if result.Decision != AutoApprove {
		t.Errorf("普通文件应 AutoApprove，得到 %s", result.Decision)
	}
}

func TestFileChecker_DenyOutsideWritableRoot(t *testing.T) {
	c := DefaultFileChecker()
	c.WritableRoots = []string{"/home/user/project"}
	result := c.checkOutsideWritableRoots("/etc/hosts")
	if result.Decision != AskUser {
		t.Errorf("可写范围外的文件应 AskUser，得到 %s", result.Decision)
	}
}

func TestFileChecker_AllowInsideWritableRoot(t *testing.T) {
	c := DefaultFileChecker()
	c.WritableRoots = []string{"/home/user/project"}
	result := c.checkOutsideWritableRoots("/home/user/project/src/main.go")
	if result.Decision != AutoApprove {
		t.Errorf("可写范围内的文件应 AutoApprove，得到 %s", result.Decision)
	}
}

func TestDetectSecrets_APIKey(t *testing.T) {
	if !detectSecrets("api_key = '" + testSecretValue("sk", "abcdefghijklmnopqrstuvwxyz123456") + "'") {
		t.Error("应检测到 API Key")
	}
	if !detectSecrets("API_KEY=" + testSecretValue("sk", "12345678901234567890123456789012")) {
		t.Error("应检测到 API_KEY 环境变量格式")
	}
	if !detectSecrets("password: 'mysecret123'") {
		t.Error("应检测到密码")
	}
}

func TestDetectSecrets_NoSecrets(t *testing.T) {
	if detectSecrets("func main() { fmt.Println(\"hello\") }") {
		t.Error("普通代码不应检测到机密")
	}
	if detectSecrets("const version = '1.0.0'") {
		t.Error("版本号不应检测为机密")
	}
}

func TestDetectSecrets_GitHubToken(t *testing.T) {
	if !detectSecrets("ghp_" + "1234567890abcdef1234567890abcdef1234") {
		t.Error("应检测到 GitHub Token")
	}
}

func TestDetectSecrets_OpenAIKey(t *testing.T) {
	if !detectSecrets(testSecretValue("sk", "123456789012345678901234567890123456")) {
		t.Error("应检测到 OpenAI Key")
	}
}

func TestDetectSecrets_AWSKey(t *testing.T) {
	if !detectSecrets("AKIA" + "IOSFODNN7EXAMPLE") {
		t.Error("应检测到 AWS Access Key")
	}
}

func testSecretValue(prefix, body string) string {
	return prefix + "-" + body
}

func TestAssessPatch_RejectOnSensitiveFile(t *testing.T) {
	c := DefaultFileChecker()
	p, _ := patch.Parse(`*** Begin Patch
*** Update File: /etc/passwd
@@ root:
- root:x:0:0:root:/root:/bin/bash
+ root:x:0:0:root:/root:/bin/sh
*** End Patch`, patch.ModeStrict)

	result := c.AssessPatch(p)
	if result.Decision != Reject {
		t.Errorf("敏感文件 patch 应 Reject，得到 %s", result.Decision)
	}
}

func TestAssessPatch_AllowNormalUpdate(t *testing.T) {
	c := DefaultFileChecker()
	p, _ := patch.Parse(`*** Begin Patch
*** Update File: src/main.go
@@ func main() {
- old
+ new
*** End Patch`, patch.ModeStrict)

	result := c.AssessPatch(p)
	if result.Decision != AutoApprove {
		t.Errorf("普通文件应 AutoApprove，得到 %s(%s)", result.Decision, result.Reason)
	}
}

func TestAssessPatch_MultipleHunks_TakeStrictest(t *testing.T) {
	c := DefaultFileChecker()
	p, _ := patch.Parse(`*** Begin Patch
*** Update File: src/ok.go
@@ main
- old
+ new
*** Update File: /etc/shadow
@@ root:
*** End Patch`, patch.ModeStrict)

	result := c.AssessPatch(p)
	if result.Decision != Reject {
		t.Errorf("包含一个 Reject 文件时应整体 Reject，得到 %s", result.Decision)
	}
}

func TestExecPolicy_RejectDangerous(t *testing.T) {
	policy := NewExecPolicy()
	result := policy.Check("rm -rf /")
	if result.FinalDecision() != Reject {
		t.Errorf("rm -rf / 应 Reject，得到 %s", result.FinalDecision())
	}
}

func TestExecPolicy_WarnSudo(t *testing.T) {
	policy := NewExecPolicy()
	result := policy.Check("sudo apt update")
	if result.FinalDecision() != AskUser {
		t.Errorf("sudo 应 AskUser，得到 %s", result.FinalDecision())
	}
}

func TestExecPolicy_AllowGitStatus(t *testing.T) {
	policy := NewExecPolicy()
	result := policy.Check("git status")
	if result.FinalDecision() != AutoApprove {
		t.Errorf("git status 应 AutoApprove，得到 %s", result.FinalDecision())
	}
}

func TestExecPolicy_AllowGoBuild(t *testing.T) {
	policy := NewExecPolicy()
	result := policy.Check("go build ./...")
	if !result.AllowAll() {
		t.Errorf("go build 应 AllAllow，得到 fatal=%d warn=%d", len(result.Fatal), len(result.Warning))
	}
}

func TestExtractProgramName(t *testing.T) {
	if n := extractProgramName("npm install express"); n != "npm" {
		t.Errorf("期待 'npm'，得到 '%s'", n)
	}
	if n := extractProgramName("VAR=val go run main.go"); n != "go" {
		t.Errorf("带环境变量的命令应提取 'go'，得到 '%s'", n)
	}
}
