package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 安全扫描工具
// ============================================================================

// SecretScanTool 密钥泄露检测工具
type SecretScanTool struct {
	BaseTool
	workingDir string
}

func NewSecretScanTool(workingDir string) *SecretScanTool {
	return &SecretScanTool{
		BaseTool: NewBaseTool("secret_scan", GetToolDescription("secret_scan"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，扫描整个项目）"},
			{Name: "content", Type: schema.TypeString, Description: "要扫描的内容（可选）"},
		}),
		workingDir: workingDir,
	}
}

func (t *SecretScanTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	content := getString(input, "content")

	// 构建扫描请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"content":   redactedRuntimeValueSummary(content),
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("密钥泄露扫描请求: %s", string(requestJSON)),
	}, nil
}

// SQLInjectionTool SQL 注入检测工具
type SQLInjectionTool struct {
	BaseTool
	workingDir string
}

func NewSQLInjectionTool(workingDir string) *SQLInjectionTool {
	return &SQLInjectionTool{
		BaseTool: NewBaseTool("sql_injection", GetToolDescription("sql_injection"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，扫描整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *SQLInjectionTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// 构建扫描请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("SQL 注入检测请求: %s", string(requestJSON)),
	}, nil
}

// XSSDetectionTool XSS 攻击检测工具
type XSSDetectionTool struct {
	BaseTool
	workingDir string
}

func NewXSSDetectionTool(workingDir string) *XSSDetectionTool {
	return &XSSDetectionTool{
		BaseTool: NewBaseTool("xss_detection", GetToolDescription("xss_detection"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，扫描整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *XSSDetectionTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// 构建扫描请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("XSS 攻击检测请求: %s", string(requestJSON)),
	}, nil
}

// PathTraversalTool 路径遍历检测工具
type PathTraversalTool struct {
	BaseTool
	workingDir string
}

func NewPathTraversalTool(workingDir string) *PathTraversalTool {
	return &PathTraversalTool{
		BaseTool: NewBaseTool("path_traversal", GetToolDescription("path_traversal"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，扫描整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *PathTraversalTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// 构建扫描请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("路径遍历检测请求: %s", string(requestJSON)),
	}, nil
}

// CommandInjectionTool 命令注入检测工具
type CommandInjectionTool struct {
	BaseTool
	workingDir string
}

func NewCommandInjectionTool(workingDir string) *CommandInjectionTool {
	return &CommandInjectionTool{
		BaseTool: NewBaseTool("command_injection", GetToolDescription("command_injection"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "文件路径（可选，扫描整个项目）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *CommandInjectionTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	filePath := getString(input, "file_path")
	language := getString(input, "language")

	// 自动检测语言
	if language == "" && filePath != "" {
		language = detectLanguage(filePath)
	}

	// 构建扫描请求
	request := map[string]any{
		"file_path": redactCommandOutput(filePath),
		"language":  language,
	}

	requestJSON, _ := json.Marshal(request)
	return types.ToolResult{
		Content: fmt.Sprintf("命令注入检测请求: %s", string(requestJSON)),
	}, nil
}

// SecurityScanResult 安全扫描结果
type SecurityScanResult struct {
	Vulnerabilities []Vulnerability `json:"vulnerabilities"`
	Summary         ScanSummary     `json:"summary"`
}

// Vulnerability 漏洞
type Vulnerability struct {
	Type     string `json:"type"`     // secret, sql_injection, xss, path_traversal, command_injection
	Severity string `json:"severity"` // critical, high, medium, low
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Message  string `json:"message"`
	Code     string `json:"code"`
	Fix      string `json:"fix"`
}

// ScanSummary 扫描摘要
type ScanSummary struct {
	TotalFiles    int `json:"total_files"`
	TotalVulns    int `json:"total_vulns"`
	CriticalVulns int `json:"critical_vulns"`
	HighVulns     int `json:"high_vulns"`
	MediumVulns   int `json:"medium_vulns"`
	LowVulns      int `json:"low_vulns"`
}

// SecretPatterns 密钥模式
var SecretPatterns = []struct {
	Name    string
	Pattern *regexp.Regexp
}{
	{"AWS Access Key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"AWS Secret Key", regexp.MustCompile(`[0-9a-zA-Z/+]{40}`)},
	{"GitHub Token", regexp.MustCompile(`gh[ps]_[A-Za-z0-9_]{36}`)},
	{"Slack Token", regexp.MustCompile(`xox[bporas]-[0-9]{10,13}-[0-9]{10,13}[a-zA-Z0-9-]*`)},
	{"Stripe API Key", regexp.MustCompile(`sk_live_[0-9a-zA-Z]{24}`)},
	{"Google API Key", regexp.MustCompile(`AIza[0-9A-Za-z-_]{35}`)},
	{"JWT Token", regexp.MustCompile(`eyJ[A-Za-z0-9-_]+\.eyJ[A-Za-z0-9-_]+\.[A-Za-z0-9-_.+/=]+`)},
	{"Generic API Key", regexp.MustCompile(`(?i)(api[_-]?key|apikey|api[_-]?secret)[^a-zA-Z0-9]?[=:]\s*['"][^'"]+['"]`)},
	{"Generic Password", regexp.MustCompile(`(?i)(password|passwd|pwd)[^a-zA-Z0-9]?[=:]\s*['"][^'"]+['"]`)},
	{"Generic Token", regexp.MustCompile(`(?i)(token|secret)[^a-zA-Z0-9]?[=:]\s*['"][^'"]+['"]`)},
}

// DetectSecrets 检测密钥泄露
func DetectSecrets(content string) []Vulnerability {
	var vulns []Vulnerability

	lines := strings.Split(content, "\n")
	for lineNum, line := range lines {
		for _, pattern := range SecretPatterns {
			matches := pattern.Pattern.FindAllStringIndex(line, -1)
			for _, match := range matches {
				vulns = append(vulns, Vulnerability{
					Type:     "secret",
					Severity: "critical",
					Line:     lineNum + 1,
					Column:   match[0] + 1,
					Message:  fmt.Sprintf("Possible %s detected", pattern.Name),
					Code:     line[match[0]:match[1]],
					Fix:      "Remove hardcoded secret and use environment variables or secret management",
				})
			}
		}
	}

	return vulns
}

// DetectSQLInjection 检测 SQL 注入
func DetectSQLInjection(content string, language string) []Vulnerability {
	var vulns []Vulnerability

	lines := strings.Split(content, "\n")
	for lineNum, line := range lines {
		// 检测字符串拼接 SQL
		if strings.Contains(line, "SELECT") || strings.Contains(line, "INSERT") ||
			strings.Contains(line, "UPDATE") || strings.Contains(line, "DELETE") {
			if strings.Contains(line, "+") || strings.Contains(line, "fmt.Sprintf") ||
				strings.Contains(line, "fmt.Printf") {
				vulns = append(vulns, Vulnerability{
					Type:     "sql_injection",
					Severity: "high",
					Line:     lineNum + 1,
					Message:  "Possible SQL injection detected",
					Code:     strings.TrimSpace(line),
					Fix:      "Use parameterized queries instead of string concatenation",
				})
			}
		}
	}

	return vulns
}

// DetectXSS 检测 XSS 攻击
func DetectXSS(content string, language string) []Vulnerability {
	var vulns []Vulnerability

	lines := strings.Split(content, "\n")
	for lineNum, line := range lines {
		// 检测 innerHTML 使用
		if strings.Contains(line, "innerHTML") {
			vulns = append(vulns, Vulnerability{
				Type:     "xss",
				Severity: "high",
				Line:     lineNum + 1,
				Message:  "Possible XSS via innerHTML",
				Code:     strings.TrimSpace(line),
				Fix:      "Use textContent or properly sanitize input",
			})
		}

		// 检测 eval 使用
		if strings.Contains(line, "eval(") {
			vulns = append(vulns, Vulnerability{
				Type:     "xss",
				Severity: "high",
				Line:     lineNum + 1,
				Message:  "Possible XSS via eval()",
				Code:     strings.TrimSpace(line),
				Fix:      "Avoid using eval() with user input",
			})
		}
	}

	return vulns
}

// DetectPathTraversal 检测路径遍历
func DetectPathTraversal(content string, language string) []Vulnerability {
	var vulns []Vulnerability

	lines := strings.Split(content, "\n")
	for lineNum, line := range lines {
		// 检测路径拼接
		if strings.Contains(line, "..") && (strings.Contains(line, "open") || strings.Contains(line, "read")) {
			vulns = append(vulns, Vulnerability{
				Type:     "path_traversal",
				Severity: "high",
				Line:     lineNum + 1,
				Message:  "Possible path traversal detected",
				Code:     strings.TrimSpace(line),
				Fix:      "Validate and sanitize file paths",
			})
		}
	}

	return vulns
}

// DetectCommandInjection 检测命令注入
func DetectCommandInjection(content string, language string) []Vulnerability {
	var vulns []Vulnerability

	lines := strings.Split(content, "\n")
	for lineNum, line := range lines {
		// 检测命令执行
		if strings.Contains(line, "exec.Command") || strings.Contains(line, "os.system") ||
			strings.Contains(line, "subprocess") {
			if strings.Contains(line, "+") || strings.Contains(line, "fmt.Sprintf") {
				vulns = append(vulns, Vulnerability{
					Type:     "command_injection",
					Severity: "high",
					Line:     lineNum + 1,
					Message:  "Possible command injection detected",
					Code:     strings.TrimSpace(line),
					Fix:      "Use parameterized command execution",
				})
			}
		}
	}

	return vulns
}

// FormatScanResult 格式化扫描结果
func FormatScanResult(result *SecurityScanResult) string {
	var sb strings.Builder

	sb.WriteString("安全扫描报告:\n\n")
	sb.WriteString(fmt.Sprintf("扫描文件数: %d\n", result.Summary.TotalFiles))
	sb.WriteString(fmt.Sprintf("发现漏洞数: %d\n", result.Summary.TotalVulns))
	sb.WriteString(fmt.Sprintf("  严重: %d\n", result.Summary.CriticalVulns))
	sb.WriteString(fmt.Sprintf("  高危: %d\n", result.Summary.HighVulns))
	sb.WriteString(fmt.Sprintf("  中危: %d\n", result.Summary.MediumVulns))
	sb.WriteString(fmt.Sprintf("  低危: %d\n\n", result.Summary.LowVulns))

	if len(result.Vulnerabilities) > 0 {
		sb.WriteString("漏洞详情:\n")
		for i, vuln := range result.Vulnerabilities {
			sb.WriteString(fmt.Sprintf("\n%d. [%s] %s\n", i+1, vuln.Severity, vuln.Type))
			sb.WriteString(fmt.Sprintf("   文件: %s:%d:%d\n", vuln.File, vuln.Line, vuln.Column))
			sb.WriteString(fmt.Sprintf("   描述: %s\n", vuln.Message))
			sb.WriteString(fmt.Sprintf("   代码: %s\n", vuln.Code))
			sb.WriteString(fmt.Sprintf("   修复: %s\n", vuln.Fix))
		}
	} else {
		sb.WriteString("未发现安全漏洞\n")
	}

	return sb.String()
}

// ScanResultToJSON 将扫描结果转换为 JSON
func ScanResultToJSON(result *SecurityScanResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
