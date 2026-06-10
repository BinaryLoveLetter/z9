package tools

import (
	"strings"
	"testing"
)

// ============================================================================
// DetectSecrets 纯函数测试
// ============================================================================

func TestDetectSecrets_AWSAccessKey(t *testing.T) {
	content := "aws_key = AKIA" + "IOSFODNN7EXAMPLE"
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect AWS Access Key")
	}
	found := false
	for _, v := range vulns {
		if strings.Contains(v.Message, "AWS Access Key") {
			found = true
			if v.Type != "secret" {
				t.Errorf("expected type 'secret', got %q", v.Type)
			}
			if v.Severity != "critical" {
				t.Errorf("expected severity 'critical', got %q", v.Severity)
			}
			if v.Line != 1 {
				t.Errorf("expected line 1, got %d", v.Line)
			}
		}
	}
	if !found {
		t.Error("expected AWS Access Key vulnerability")
	}
}

func TestDetectSecrets_GitHubToken(t *testing.T) {
	content := "token = ghp_" + "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghij"
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect GitHub Token")
	}
	found := false
	for _, v := range vulns {
		if strings.Contains(v.Message, "GitHub Token") {
			found = true
		}
	}
	if !found {
		t.Error("expected GitHub Token vulnerability")
	}
}

func TestDetectSecrets_GenericPassword(t *testing.T) {
	content := `password = "super_secret_123"`
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect generic password")
	}
}

func TestDetectSecrets_GenericAPIKey(t *testing.T) {
	content := `api_key = "` + testSecretValue("sk", "abc123def456") + `"`
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect generic API key")
	}
}

func TestDetectSecrets_NoSecrets(t *testing.T) {
	content := "hello world\nthis is safe code\nno secrets here"
	vulns := DetectSecrets(content)
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities, got %d", len(vulns))
	}
}

func TestDetectSecrets_MultiLine(t *testing.T) {
	content := "safe line\napi_key = \"" + testSecretValue("sk", "abc123def456") + "\"\nanother safe line"
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect secret on line 2")
	}
	found := false
	for _, v := range vulns {
		if v.Line == 2 {
			found = true
		}
	}
	if !found {
		t.Error("expected vulnerability on line 2")
	}
}

func TestDetectSecrets_JWTToken(t *testing.T) {
	content := "token = " + strings.Join([]string{
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9",
		"eyJzdWIiOiIxMjM0NTY3ODkwIn0",
		"dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U",
	}, ".")
	vulns := DetectSecrets(content)
	if len(vulns) == 0 {
		t.Fatal("expected to detect JWT Token")
	}
}

func testSecretValue(prefix, body string) string {
	return prefix + "-" + body
}

// ============================================================================
// DetectSQLInjection 纯函数测试
// ============================================================================

func TestDetectSQLInjection_StringConcatenation(t *testing.T) {
	content := `query = "SELECT * FROM users WHERE id = " + userId`
	vulns := DetectSQLInjection(content, "go")
	if len(vulns) == 0 {
		t.Fatal("expected to detect SQL injection via string concatenation")
	}
	if vulns[0].Type != "sql_injection" {
		t.Errorf("expected type 'sql_injection', got %q", vulns[0].Type)
	}
	if vulns[0].Severity != "high" {
		t.Errorf("expected severity 'high', got %q", vulns[0].Severity)
	}
}

func TestDetectSQLInjection_Sprintf(t *testing.T) {
	content := `query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", name)`
	vulns := DetectSQLInjection(content, "go")
	if len(vulns) == 0 {
		t.Fatal("expected to detect SQL injection via fmt.Sprintf")
	}
}

func TestDetectSQLInjection_SafeParameterized(t *testing.T) {
	content := `db.Query("SELECT * FROM users WHERE id = $1", userId)`
	vulns := DetectSQLInjection(content, "go")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for parameterized query, got %d", len(vulns))
	}
}

func TestDetectSQLInjection_NoSQL(t *testing.T) {
	content := "let x = 1 + 2"
	vulns := DetectSQLInjection(content, "javascript")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for non-SQL code, got %d", len(vulns))
	}
}

func TestDetectSQLInjection_InsertWithConcat(t *testing.T) {
	content := `sql := "INSERT INTO users (name) VALUES (" + userName + ")"`
	vulns := DetectSQLInjection(content, "go")
	if len(vulns) == 0 {
		t.Fatal("expected to detect SQL injection in INSERT statement")
	}
}

// ============================================================================
// DetectXSS 纯函数测试
// ============================================================================

func TestDetectXSS_InnerHTML(t *testing.T) {
	content := `element.innerHTML = userInput`
	vulns := DetectXSS(content, "javascript")
	if len(vulns) == 0 {
		t.Fatal("expected to detect XSS via innerHTML")
	}
	if vulns[0].Type != "xss" {
		t.Errorf("expected type 'xss', got %q", vulns[0].Type)
	}
	if vulns[0].Severity != "high" {
		t.Errorf("expected severity 'high', got %q", vulns[0].Severity)
	}
}

func TestDetectXSS_Eval(t *testing.T) {
	content := `eval(userInput)`
	vulns := DetectXSS(content, "javascript")
	if len(vulns) == 0 {
		t.Fatal("expected to detect XSS via eval()")
	}
	found := false
	for _, v := range vulns {
		if strings.Contains(v.Message, "eval()") {
			found = true
		}
	}
	if !found {
		t.Error("expected eval() vulnerability message")
	}
}

func TestDetectXSS_SafeTextContent(t *testing.T) {
	content := `element.textContent = userInput`
	vulns := DetectXSS(content, "javascript")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for textContent, got %d", len(vulns))
	}
}

func TestDetectXSS_NoJavaScript(t *testing.T) {
	content := "fmt.Println(\"hello world\")"
	vulns := DetectXSS(content, "go")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for Go code, got %d", len(vulns))
	}
}

// ============================================================================
// DetectPathTraversal 纯函数测试
// ============================================================================

func TestDetectPathTraversal_DotDotOpen(t *testing.T) {
	content := `f = open("../../etc/passwd")`
	vulns := DetectPathTraversal(content, "python")
	if len(vulns) == 0 {
		t.Fatal("expected to detect path traversal")
	}
	if vulns[0].Type != "path_traversal" {
		t.Errorf("expected type 'path_traversal', got %q", vulns[0].Type)
	}
	if vulns[0].Severity != "high" {
		t.Errorf("expected severity 'high', got %q", vulns[0].Severity)
	}
}

func TestDetectPathTraversal_DotDotRead(t *testing.T) {
	content := `data = file.read("../../secret/data")`
	vulns := DetectPathTraversal(content, "python")
	if len(vulns) == 0 {
		t.Fatal("expected to detect path traversal via read")
	}
}

func TestDetectPathTraversal_SafePath(t *testing.T) {
	content := `f = open("data/config.json")`
	vulns := DetectPathTraversal(content, "python")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for safe path, got %d", len(vulns))
	}
}

func TestDetectPathTraversal_DotDotWithoutOpen(t *testing.T) {
	content := `path = "../../something"`
	vulns := DetectPathTraversal(content, "python")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for .. without open/read, got %d", len(vulns))
	}
}

// ============================================================================
// DetectCommandInjection 纯函数测试
// ============================================================================

func TestDetectCommandInjection_ExecCommandConcat(t *testing.T) {
	content := `exec.Command("git", "clone " + repoUrl)`
	vulns := DetectCommandInjection(content, "go")
	if len(vulns) == 0 {
		t.Fatal("expected to detect command injection via exec.Command with +")
	}
}

func TestDetectCommandInjection_OsSystemConcat(t *testing.T) {
	content := `os.system("rm " + filename)`
	vulns := DetectCommandInjection(content, "python")
	if len(vulns) == 0 {
		t.Fatal("expected to detect command injection via os.system with +")
	}
	if vulns[0].Type != "command_injection" {
		t.Errorf("expected type 'command_injection', got %q", vulns[0].Type)
	}
	if vulns[0].Severity != "high" {
		t.Errorf("expected severity 'high', got %q", vulns[0].Severity)
	}
}

func TestDetectCommandInjection_Sprintf(t *testing.T) {
	content := `cmd := exec.Command(fmt.Sprintf("curl %s", url))`
	vulns := DetectCommandInjection(content, "go")
	if len(vulns) == 0 {
		t.Fatal("expected to detect command injection via fmt.Sprintf")
	}
}

func TestDetectCommandInjection_SafeParameterized(t *testing.T) {
	content := `exec.Command("ls", "-la", dir)`
	vulns := DetectCommandInjection(content, "go")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for parameterized command, got %d", len(vulns))
	}
}

func TestDetectCommandInjection_NoExec(t *testing.T) {
	content := `fmt.Println("hello world")`
	vulns := DetectCommandInjection(content, "go")
	if len(vulns) != 0 {
		t.Fatalf("expected no vulnerabilities for code without exec, got %d", len(vulns))
	}
}

// ============================================================================
// FormatScanResult 纯函数测试
// ============================================================================

func TestFormatScanResult_WithVulns(t *testing.T) {
	result := &SecurityScanResult{
		Vulnerabilities: []Vulnerability{
			{
				Type:     "secret",
				Severity: "critical",
				File:     "config.go",
				Line:     10,
				Column:   5,
				Message:  "Possible AWS Access Key detected",
				Code:     "AKIA" + "IOSFODNN7EXAMPLE",
				Fix:      "Remove hardcoded secret",
			},
		},
		Summary: ScanSummary{
			TotalFiles:    5,
			TotalVulns:    1,
			CriticalVulns: 1,
		},
	}

	output := FormatScanResult(result)
	if !strings.Contains(output, "安全扫描报告") {
		t.Error("expected report header")
	}
	if !strings.Contains(output, "扫描文件数: 5") {
		t.Error("expected total files count")
	}
	if !strings.Contains(output, "发现漏洞数: 1") {
		t.Error("expected total vulns count")
	}
	if !strings.Contains(output, "严重: 1") {
		t.Error("expected critical count")
	}
	if !strings.Contains(output, "config.go:10:5") {
		t.Error("expected file:line:column format")
	}
	if !strings.Contains(output, "Possible AWS Access Key detected") {
		t.Error("expected vulnerability message")
	}
}

func TestFormatScanResult_NoVulns(t *testing.T) {
	result := &SecurityScanResult{
		Vulnerabilities: nil,
		Summary: ScanSummary{
			TotalFiles: 3,
			TotalVulns: 0,
		},
	}

	output := FormatScanResult(result)
	if !strings.Contains(output, "未发现安全漏洞") {
		t.Error("expected 'no vulnerabilities' message")
	}
}

// ============================================================================
// ScanResultToJSON 纯函数测试
// ============================================================================

func TestScanResultToJSON(t *testing.T) {
	result := &SecurityScanResult{
		Vulnerabilities: []Vulnerability{
			{Type: "xss", Severity: "high", File: "app.js", Line: 42, Message: "XSS via innerHTML"},
		},
		Summary: ScanSummary{TotalFiles: 1, TotalVulns: 1, HighVulns: 1},
	}

	output := ScanResultToJSON(result)
	if !strings.Contains(output, `"type": "xss"`) {
		t.Error("expected xss type in JSON output")
	}
	if !strings.Contains(output, `"severity": "high"`) {
		t.Error("expected high severity in JSON output")
	}
	if !strings.Contains(output, `"total_files": 1`) {
		t.Error("expected total_files in JSON output")
	}
}
