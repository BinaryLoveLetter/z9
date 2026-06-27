package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// ============================================================================
// 依赖漏洞检测工具
// ============================================================================

// DependencyVulnTool 依赖漏洞检测工具
type DependencyVulnTool struct {
	BaseTool
	workingDir string
}

func NewDependencyVulnTool(workingDir string) *DependencyVulnTool {
	return &DependencyVulnTool{
		BaseTool: NewBaseTool("dependency_vuln", GetToolDescription("dependency_vuln"), true, true, []schema.Field{
			{Name: "file_path", Type: schema.TypeString, Description: "依赖文件路径（可选，自动检测）"},
			{Name: "language", Type: schema.TypeString, Description: "编程语言（可选，自动检测）"},
		}),
		workingDir: workingDir,
	}
}

func (t *DependencyVulnTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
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
		Content: fmt.Sprintf("依赖漏洞检测请求: %s", string(requestJSON)),
	}, nil
}

// DependencyVulnResult 依赖漏洞结果
type DependencyVulnResult struct {
	Vulnerabilities []DependencyVulnerability `json:"vulnerabilities"`
	Summary         DependencyVulnSummary     `json:"summary"`
}

// DependencyVulnerability 依赖漏洞
type DependencyVulnerability struct {
	Package     string   `json:"package"`
	Version     string   `json:"version"`
	VulnID      string   `json:"vuln_id"`
	Severity    string   `json:"severity"` // critical, high, medium, low
	Title       string   `json:"title"`
	Description string   `json:"description"`
	FixedIn     string   `json:"fixed_in"`
	References  []string `json:"references"`
}

// DependencyVulnSummary 依赖漏洞摘要
type DependencyVulnSummary struct {
	TotalDeps     int `json:"total_deps"`
	VulnDeps      int `json:"vuln_deps"`
	CriticalVulns int `json:"critical_vulns"`
	HighVulns     int `json:"high_vulns"`
	MediumVulns   int `json:"medium_vulns"`
	LowVulns      int `json:"low_vulns"`
}

// KnownVulnerabilities 已知漏洞数据库（示例）
var KnownVulnerabilities = map[string][]DependencyVulnerability{
	"log4j": {
		{
			Package:     "log4j",
			Version:     "< 2.17.0",
			VulnID:      "CVE-2021-44228",
			Severity:    "critical",
			Title:       "Log4Shell RCE",
			Description: "Remote code execution vulnerability in Log4j",
			FixedIn:     "2.17.0",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2021-44228"},
		},
	},
	"lodash": {
		{
			Package:     "lodash",
			Version:     "< 4.17.21",
			VulnID:      "CVE-2021-23337",
			Severity:    "high",
			Title:       "Command Injection",
			Description: "Command injection via template function",
			FixedIn:     "4.17.21",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2021-23337"},
		},
	},
	"express": {
		{
			Package:     "express",
			Version:     "< 4.17.3",
			VulnID:      "CVE-2022-24999",
			Severity:    "high",
			Title:       "Prototype Pollution",
			Description: "Prototype pollution via qs module",
			FixedIn:     "4.17.3",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2022-24999"},
		},
	},
	"django": {
		{
			Package:     "django",
			Version:     "< 3.2.18",
			VulnID:      "CVE-2023-23969",
			Severity:    "high",
			Title:       "DoS via Accept-Language",
			Description: "Denial of service via Accept-Language header",
			FixedIn:     "3.2.18",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2023-23969"},
		},
	},
	"flask": {
		{
			Package:     "flask",
			Version:     "< 2.3.2",
			VulnID:      "CVE-2023-30861",
			Severity:    "medium",
			Title:       "Cookie Parsing Issue",
			Description: "Cookie parsing issue on Windows",
			FixedIn:     "2.3.2",
			References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2023-30861"},
		},
	},
}

// DetectDependencyVulns 检测依赖漏洞
func DetectDependencyVulns(content string, language string) []DependencyVulnerability {
	var vulns []DependencyVulnerability

	// 解析依赖文件
	deps := parseDependencies(content, language)

	// 检查每个依赖
	for _, dep := range deps {
		if knownVulns, ok := KnownVulnerabilities[dep.Name]; ok {
			for _, vuln := range knownVulns {
				vulns = append(vulns, DependencyVulnerability{
					Package:     dep.Name,
					Version:     dep.Version,
					VulnID:      vuln.VulnID,
					Severity:    vuln.Severity,
					Title:       vuln.Title,
					Description: vuln.Description,
					FixedIn:     vuln.FixedIn,
					References:  vuln.References,
				})
			}
		}
	}

	return vulns
}

// Dependency 依赖
type Dependency struct {
	Name    string
	Version string
}

// parseDependencies 解析依赖
func parseDependencies(content string, language string) []Dependency {
	var deps []Dependency

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		switch language {
		case "go":
			// go.mod 格式: module version
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				deps = append(deps, Dependency{
					Name:    parts[0],
					Version: parts[1],
				})
			}
		case "javascript", "typescript":
			// package.json 格式: "name": "version"
			if strings.Contains(line, ":") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					name := strings.Trim(strings.TrimSpace(parts[0]), "\"")
					version := strings.Trim(strings.TrimSpace(parts[1]), "\",")
					if name != "" && version != "" {
						deps = append(deps, Dependency{
							Name:    name,
							Version: version,
						})
					}
				}
			}
		case "python":
			// requirements.txt 格式: name==version
			if strings.Contains(line, "==") {
				parts := strings.SplitN(line, "==", 2)
				if len(parts) == 2 {
					deps = append(deps, Dependency{
						Name:    strings.TrimSpace(parts[0]),
						Version: strings.TrimSpace(parts[1]),
					})
				}
			}
		}
	}

	return deps
}

// FormatVulnResult 格式化漏洞结果
func FormatVulnResult(result *DependencyVulnResult) string {
	var sb strings.Builder

	sb.WriteString("依赖漏洞扫描报告:\n\n")
	sb.WriteString(fmt.Sprintf("依赖总数: %d\n", result.Summary.TotalDeps))
	sb.WriteString(fmt.Sprintf("漏洞依赖: %d\n", result.Summary.VulnDeps))
	sb.WriteString(fmt.Sprintf("  严重: %d\n", result.Summary.CriticalVulns))
	sb.WriteString(fmt.Sprintf("  高危: %d\n", result.Summary.HighVulns))
	sb.WriteString(fmt.Sprintf("  中危: %d\n", result.Summary.MediumVulns))
	sb.WriteString(fmt.Sprintf("  低危: %d\n\n", result.Summary.LowVulns))

	if len(result.Vulnerabilities) > 0 {
		sb.WriteString("漏洞详情:\n")
		for i, vuln := range result.Vulnerabilities {
			sb.WriteString(fmt.Sprintf("\n%d. [%s] %s\n", i+1, vuln.Severity, vuln.Title))
			sb.WriteString(fmt.Sprintf("   包: %s@%s\n", vuln.Package, vuln.Version))
			sb.WriteString(fmt.Sprintf("   ID: %s\n", vuln.VulnID))
			sb.WriteString(fmt.Sprintf("   描述: %s\n", vuln.Description))
			sb.WriteString(fmt.Sprintf("   修复版本: %s\n", vuln.FixedIn))
			if len(vuln.References) > 0 {
				sb.WriteString(fmt.Sprintf("   参考: %s\n", strings.Join(vuln.References, ", ")))
			}
		}
	} else {
		sb.WriteString("未发现依赖漏洞\n")
	}

	return sb.String()
}

// VulnResultToJSON 将漏洞结果转换为 JSON
func VulnResultToJSON(result *DependencyVulnResult) string {
	data, _ := json.MarshalIndent(result, "", "  ")
	return string(data)
}
