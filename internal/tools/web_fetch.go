package tools

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
)

// WebFetchTool fetches content from a URL
// Reference: Claude Code's web_fetch tool
type WebFetchTool struct {
	BaseTool
}

func NewWebFetchTool() *WebFetchTool {
	return &WebFetchTool{
		BaseTool: NewBaseTool("web_fetch", GetToolDescription("web_fetch"), true, true, []schema.Field{
			{Name: "url", Type: schema.TypeString, Description: "URL to fetch", Required: true},
		}),
	}
}

func (t *WebFetchTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	url := getString(input, "url")
	if url == "" {
		return types.ToolResult{Error: "url is required", IsError: true}, nil
	}

	// 只允许 http/https scheme
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return types.ToolResult{Error: "only http/https URLs are allowed", IsError: true}, nil
	}

	// Create HTTP client with timeout and SSRF protection
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			DialContext: ssrfSafeDialContext,
		},
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to create request: %v", err), IsError: true}, nil
	}

	// Set user agent
	req.Header.Set("User-Agent", "Alaric/1.0")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to fetch URL: %v", err), IsError: true}, nil
	}
	defer func() { _ = resp.Body.Close() }()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return types.ToolResult{Error: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status), IsError: true}, nil
	}

	// Read response body (limit to 1MB)
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return types.ToolResult{Error: fmt.Sprintf("failed to read response: %v", err), IsError: true}, nil
	}

	return types.ToolResult{
		Content: string(body),
	}, nil
}

// ssrfSafeDialContext 拦截对内网 IP 的连接，防止 SSRF 攻击
func ssrfSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid address %q: %w", addr, err)
	}

	// 解析域名获取 IP
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("DNS lookup failed for %q: %w", host, err)
	}

	for _, ip := range ips {
		if isPrivateIP(ip.IP) {
			return nil, fmt.Errorf("SSRF blocked: %s resolves to private IP %s", host, ip.IP)
		}
	}

	// 所有 IP 安全，使用默认 dialer 建立连接
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return dialer.DialContext(ctx, network, addr)
}

// isPrivateIP 检查 IP 是否为内网/保留地址
func isPrivateIP(ip net.IP) bool {
	privateRanges := []struct {
		network *net.IPNet
	}{
		{mustParseCIDR("127.0.0.0/8")},     // 回环
		{mustParseCIDR("10.0.0.0/8")},       // RFC 1918
		{mustParseCIDR("172.16.0.0/12")},    // RFC 1918
		{mustParseCIDR("192.168.0.0/16")},   // RFC 1918
		{mustParseCIDR("169.254.0.0/16")},   // 链路本地（云元数据）
		{mustParseCIDR("::1/128")},           // IPv6 回环
		{mustParseCIDR("fc00::/7")},          // IPv6 唯一本地
		{mustParseCIDR("fe80::/10")},         // IPv6 链路本地
	}
	for _, r := range privateRanges {
		if r.network.Contains(ip) {
			return true
		}
	}
	return ip.IsUnspecified()
}

func mustParseCIDR(s string) *net.IPNet {
	_, network, err := net.ParseCIDR(s)
	if err != nil {
		panic(fmt.Sprintf("invalid CIDR %q: %v", s, err))
	}
	return network
}
