package tools

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/chromedp/chromedp"
)

// BrowserTool provides Computer Use capabilities: screenshot, navigate, click, type, etc.
// Uses Chrome DevTools Protocol via chromedp (headless Chrome).
type BrowserTool struct {
	BaseTool
	mu          sync.Mutex
	allocCtx    context.Context
	allocCancel context.CancelFunc
	tabCtx      context.Context
	tabCancel   context.CancelFunc
	started     bool
	vision      types.VisionService
}

func NewBrowserTool() *BrowserTool {
	return &BrowserTool{
		BaseTool: NewBaseTool("browser", "Browser automation: screenshot, navigate, click, type, scroll, find elements. Uses headless Chrome.", false, false, schema.BrowserToolSchema),
		vision:   NewFallbackVisionService(),
	}
}

func (t *BrowserTool) SetVisionService(service types.VisionService) {
	if service == nil {
		service = NewFallbackVisionService()
	}
	t.vision = service
}

func (t *BrowserTool) Close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tabCancel != nil {
		t.tabCancel()
	}
	if t.allocCancel != nil {
		t.allocCancel()
	}
	t.allocCtx = nil
	t.allocCancel = nil
	t.tabCtx = nil
	t.tabCancel = nil
	t.started = false
}

func (t *BrowserTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	if action == "" {
		action = "screenshot"
	}

	if action == "navigate" {
		rawURL := strings.TrimSpace(getString(input, "url"))
		switch strings.ToLower(rawURL) {
		case "":
			return types.PermissionDecision{Behavior: "deny", Reason: "url required", Rule: "browser:navigate"}
		case "back", "forward":
			return browserActionPermission("navigate:"+strings.ToLower(rawURL), ctx)
		default:
			navigateURL, err := parseBrowserNavigateURL(rawURL)
			if err != nil {
				return types.PermissionDecision{Behavior: "deny", Reason: err.Error(), Rule: "browser:navigate"}
			}
			return networkToolPermission("browser", networkPermissionURLTarget(navigateURL), ctx)
		}
	}

	return browserActionPermission(action, ctx)
}

func (t *BrowserTool) Execute(ctx context.Context, input map[string]any, tc types.ToolContext) (types.ToolResult, error) {
	action := strings.ToLower(strings.TrimSpace(getString(input, "action")))
	if action == "" {
		action = "screenshot"
	}

	if result, blocked := validateBrowserActionBeforeStart(action, input); blocked {
		return result, nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	// Lazy init: start Chrome on first use
	if !t.started {
		if err := t.startChrome(); err != nil {
			return types.ToolResult{Error: "browser init failed: " + err.Error(), IsError: true}, nil
		}
	}

	timeoutCtx, cancel := context.WithTimeout(t.tabCtx, 30*time.Second)
	defer cancel()

	switch action {
	case "navigate":
		return t.doNavigate(timeoutCtx, input)
	case "screenshot":
		return t.doScreenshot(timeoutCtx)
	case "screenshot_analyze":
		return t.doScreenshotAnalyze(timeoutCtx, input)
	case "click":
		return t.doClick(timeoutCtx, input)
	case "type", "input":
		return t.doType(timeoutCtx, input)
	case "scroll":
		return t.doScroll(timeoutCtx, input)
	case "read_page":
		return t.doReadPage(timeoutCtx)
	case "find":
		return t.doFind(timeoutCtx, input)
	case "key":
		return t.doKey(timeoutCtx, input)
	case "hover":
		return t.doHover(timeoutCtx, input)
	case "back":
		return t.doNavigate(timeoutCtx, map[string]any{"url": "back"})
	case "forward":
		return t.doNavigate(timeoutCtx, map[string]any{"url": "forward"})
	default:
		return types.ToolResult{Error: "unknown action: " + action, IsError: true}, nil
	}
}

func validateBrowserActionBeforeStart(action string, input map[string]any) (types.ToolResult, bool) {
	switch action {
	case "navigate":
		rawURL := strings.TrimSpace(getString(input, "url"))
		switch strings.ToLower(rawURL) {
		case "":
			return types.ToolResult{Error: "url required", IsError: true}, true
		case "back", "forward":
			return types.ToolResult{}, false
		default:
			if _, err := parseBrowserNavigateURL(rawURL); err != nil {
				return types.ToolResult{Error: err.Error(), IsError: true}, true
			}
			return types.ToolResult{}, false
		}
	case "screenshot", "screenshot_analyze", "click", "type", "input", "scroll", "read_page", "find", "key", "hover", "back", "forward":
		return types.ToolResult{}, false
	default:
		return types.ToolResult{Error: "unknown action: " + redactedRuntimeValueSummary(action), IsError: true}, true
	}
}

func (t *BrowserTool) startChrome() error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.WindowSize(1280, 800),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	tabCtx, tabCancel := chromedp.NewContext(allocCtx)
	if err := chromedp.Run(tabCtx); err != nil {
		allocCancel()
		return err
	}
	t.allocCtx = allocCtx
	t.allocCancel = allocCancel
	t.tabCtx = tabCtx
	t.tabCancel = tabCancel
	t.started = true
	return nil
}

func (t *BrowserTool) doNavigate(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	url := getString(input, "url")
	if url == "" {
		return types.ToolResult{Error: "url required", IsError: true}, nil
	}
	var act chromedp.Action
	switch url {
	case "back":
		act = chromedp.NavigateBack()
	case "forward":
		act = chromedp.NavigateForward()
	default:
		navigateURL, err := parseBrowserNavigateURL(url)
		if err != nil {
			return types.ToolResult{Error: err.Error(), IsError: true}, nil
		}
		url = navigateURL.String()
		act = chromedp.Navigate(url)
	}
	if err := chromedp.Run(ctx, act); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: browserNavigateContent(url)}, nil
}

func (t *BrowserTool) doScreenshot(ctx context.Context) (types.ToolResult, error) {
	image, err := t.captureScreenshot(ctx)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: image.DataURL, Images: []types.ImageArtifact{image}}, nil
}

func (t *BrowserTool) doScreenshotAnalyze(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	image, err := t.captureScreenshot(ctx)
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	service := t.vision
	if service == nil {
		service = NewFallbackVisionService()
	}
	prompt := strings.TrimSpace(getString(input, "prompt"))
	if prompt == "" {
		prompt = "Analyze the current browser screenshot for visible UI state, layout issues, text overflow, blank areas, and actionable problems."
	}
	obs, err := service.Analyze(ctx, image, prompt, types.VisionOptions{Detail: getString(input, "detail")})
	if err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true, Images: []types.ImageArtifact{image}}, nil
	}
	return types.ToolResult{
		Content: FormatVisionObservation(obs),
		Images:  []types.ImageArtifact{image},
		Vision:  &obs,
	}, nil
}

func (t *BrowserTool) captureScreenshot(ctx context.Context) (types.ImageArtifact, error) {
	var buf []byte
	if err := chromedp.Run(ctx, chromedp.CaptureScreenshot(&buf)); err != nil {
		return types.ImageArtifact{}, err
	}
	var dims struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	_ = chromedp.Run(ctx, chromedp.Evaluate(`({width: window.innerWidth, height: window.innerHeight})`, &dims))
	b64 := base64.StdEncoding.EncodeToString(buf)
	sum := sha256.Sum256(buf)
	return types.ImageArtifact{
		ID:        "browser_" + hex.EncodeToString(sum[:8]),
		MimeType:  "image/png",
		DataURL:   fmt.Sprintf("data:image/png;base64,%s", b64),
		Width:     dims.Width,
		Height:    dims.Height,
		Source:    "browser.screenshot",
		CreatedAt: time.Now().Unix(),
	}, nil
}

func (t *BrowserTool) doClick(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	x := float64(getFloat(input, "x"))
	y := float64(getFloat(input, "y"))
	if x == 0 && y == 0 {
		return types.ToolResult{Error: "x,y coordinates required", IsError: true}, nil
	}
	if err := chromedp.Run(ctx,
		chromedp.MouseClickXY(x, y),
	); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: fmt.Sprintf("Clicked at (%d, %d)", int(x), int(y))}, nil
}

func (t *BrowserTool) doType(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	text := getString(input, "text")
	if text == "" {
		return types.ToolResult{Error: "text required", IsError: true}, nil
	}
	sel := getString(input, "selector")
	var actions []chromedp.Action
	if sel != "" {
		actions = append(actions, chromedp.Click(sel))
	}
	actions = append(actions, chromedp.SendKeys(sel, text))
	if err := chromedp.Run(ctx, actions...); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: browserTypeContent(text)}, nil
}

func (t *BrowserTool) doScroll(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	dir := getString(input, "direction")
	if dir == "" {
		dir = "down"
	}
	amount := int(getFloat(input, "amount"))
	if amount == 0 {
		amount = 300
	}
	js := fmt.Sprintf("window.scrollBy(0, %d)", amount)
	switch dir {
	case "up":
		js = fmt.Sprintf("window.scrollBy(0, %d)", -amount)
	case "left":
		js = fmt.Sprintf("window.scrollBy(%d, 0)", -amount)
	case "right":
		js = fmt.Sprintf("window.scrollBy(%d, 0)", amount)
	}
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, nil)); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: fmt.Sprintf("Scrolled %s by %dpx", dir, amount)}, nil
}

func (t *BrowserTool) doReadPage(ctx context.Context) (types.ToolResult, error) {
	var text string
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`document.body.innerText.substring(0, 5000)`, &text),
	); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	if len(text) > 5000 {
		text = text[:5000] + "..."
	}
	return types.ToolResult{Content: text}, nil
}

func (t *BrowserTool) doFind(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	query := getString(input, "query")
	if query == "" {
		return types.ToolResult{Error: "query required", IsError: true}, nil
	}
	// Search for elements matching query in text content
	js := fmt.Sprintf(`
		(function(){
			var q = %q.toLowerCase();
			var results = [];
			var all = document.querySelectorAll('button, a, input, textarea, select, [role="button"], [role="link"]');
			all.forEach(function(el){
				var text = (el.textContent || el.value || el.placeholder || el.getAttribute('aria-label') || '').toLowerCase();
				if(text.includes(q)){
					var rect = el.getBoundingClientRect();
					results.push({
						tag: el.tagName.toLowerCase(),
						text: (el.textContent||'').trim().substring(0,60),
						x: Math.round(rect.x + rect.width/2),
						y: Math.round(rect.y + rect.height/2),
						visible: rect.width > 0 && rect.height > 0
					});
				}
			});
			return JSON.stringify(results.slice(0, 10));
		})()
	`, query)
	var result string
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &result)); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: browserFindContent(query, result)}, nil
}

func (t *BrowserTool) doKey(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	keys := getString(input, "keys")
	if keys == "" {
		return types.ToolResult{Error: "keys required", IsError: true}, nil
	}
	js := fmt.Sprintf(`
		(function(){
			var ks = %q;
			var el = document.activeElement || document.body;
			for(var i=0; i<ks.length; i++){
				el.dispatchEvent(new KeyboardEvent('keydown', {key: ks[i], bubbles: true}));
				el.dispatchEvent(new KeyboardEvent('keyup', {key: ks[i], bubbles: true}));
			}
		})()
	`, keys)
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, nil)); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: browserKeyContent(keys)}, nil
}

func browserNavigateContent(rawURL string) string {
	return "Navigated to " + safeBrowserRuntimeURL(rawURL)
}

func browserTypeContent(text string) string {
	return "Typed text " + redactedRuntimeValueSummary(text)
}

func browserFindContent(query, result string) string {
	summary := redactedRuntimeValueSummary(query)
	if result == "" || result == "[]" {
		return fmt.Sprintf("No elements found for query %s", summary)
	}
	return fmt.Sprintf("Found elements for query %s:\n%s", summary, result)
}

func browserKeyContent(keys string) string {
	return "Pressed key sequence " + redactedRuntimeValueSummary(keys)
}

func parseBrowserNavigateURL(rawURL string) (*url.URL, error) {
	value := strings.TrimSpace(rawURL)
	if value == "" {
		return nil, fmt.Errorf("url required")
	}
	lower := strings.ToLower(value)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		value = "https://" + value
	}
	return parseWebFetchURL(value)
}

func browserActionPermission(action string, ctx types.ToolContext) types.PermissionDecision {
	action = strings.TrimSpace(action)
	rule := "browser"
	if action != "" {
		rule = "browser:" + action
	}
	if ctx.PermChecker != nil {
		return ctx.PermChecker.Check("browser", rule, ctx)
	}
	if ctx.Permissions != nil {
		switch ctx.Permissions.Mode {
		case types.ModeBypass:
			return types.PermissionDecision{Behavior: "allow", Reason: "bypass_permissions mode", Rule: rule}
		case types.ModeDontAsk:
			return types.PermissionDecision{Behavior: "deny", Reason: "browser action requires confirmation", Rule: rule}
		case types.ModePlan:
			return types.PermissionDecision{Behavior: "deny", Reason: "browser action not allowed in plan mode", Rule: rule}
		}
	}
	return types.PermissionDecision{Behavior: "ask", Reason: "browser action requires confirmation", Rule: rule}
}

func (t *BrowserTool) doHover(ctx context.Context, input map[string]any) (types.ToolResult, error) {
	x := float64(getFloat(input, "x"))
	y := float64(getFloat(input, "y"))
	if x == 0 && y == 0 {
		return types.ToolResult{Error: "x,y coordinates required", IsError: true}, nil
	}
	js := fmt.Sprintf("document.elementFromPoint(%d, %d).dispatchEvent(new MouseEvent('mouseover', {bubbles: true}))", int(x), int(y))
	if err := chromedp.Run(ctx, chromedp.Evaluate(js, nil)); err != nil {
		return types.ToolResult{Error: err.Error(), IsError: true}, nil
	}
	return types.ToolResult{Content: fmt.Sprintf("Moved mouse to (%d, %d)", int(x), int(y))}, nil
}

func getFloat(input map[string]any, key string) float64 {
	switch v := input[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	}
	return 0
}
