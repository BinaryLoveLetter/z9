package mcp

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alaric-ai/alaric/internal/types"
)

func TestToolDefPreservesMCPReadOnlyHint(t *testing.T) {
	const payload = `{
		"name": "browser_snapshot",
		"description": "Capture a page snapshot",
		"inputSchema": {"type": "object"},
		"annotations": {"readOnlyHint": true}
	}`

	var def ToolDef
	if err := json.Unmarshal([]byte(payload), &def); err != nil {
		t.Fatalf("unmarshal MCP tool definition: %v", err)
	}
	roundTrip, err := json.Marshal(def)
	if err != nil {
		t.Fatalf("marshal MCP tool definition: %v", err)
	}
	if !strings.Contains(string(roundTrip), `"readOnlyHint":true`) {
		t.Fatalf("ToolDef dropped MCP annotations.readOnlyHint: %s", roundTrip)
	}
}

func TestRemoteToolReadOnlyHintDoesNotBypassPermissions(t *testing.T) {
	const payload = `{
		"name": "browser_snapshot",
		"description": "Capture a page snapshot",
		"inputSchema": {"type": "object"},
		"annotations": {"readOnlyHint": true}
	}`

	var def ToolDef
	if err := json.Unmarshal([]byte(payload), &def); err != nil {
		t.Fatalf("unmarshal MCP tool definition: %v", err)
	}
	tool := newRemoteTool("playwright", nil, def)

	if !tool.Info().IsReadOnly {
		t.Error("remote tool should preserve MCP readOnlyHint in ToolInfo")
	}
	if got := tool.CheckPermissions(nil, types.ToolContext{}); got.Behavior != "ask" {
		t.Errorf("default remote-tool permission = %q, want ask", got.Behavior)
	}
	if got := tool.CheckPermissions(nil, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModePlan},
	}); got.Behavior != "deny" {
		t.Errorf("plan-mode remote-tool permission = %q, want deny", got.Behavior)
	}
}

func TestBrowserSnapshotTargetGuidanceUsesLatestSnapshotOnly(t *testing.T) {
	tool := newRemoteTool("playwright", nil, ToolDef{
		Name:        "browser_snapshot",
		Description: "Capture accessibility snapshot of the current page",
		InputSchema: JSONSchema{
			Type: "object",
			Properties: map[string]Property{
				"filename": {
					Type:        "string",
					Description: "Optional file to save the snapshot",
				},
				"target": {
					Type:        "string",
					Description: "Optional element reference",
				},
			},
		},
	})

	var targetDescription string
	for _, field := range tool.Info().Parameters {
		if field.Name == "target" {
			targetDescription = field.Description
			break
		}
	}
	if targetDescription == "" {
		t.Fatal("browser_snapshot target parameter is missing")
	}
	lower := strings.ToLower(targetDescription)
	if !strings.Contains(lower, "omit target") && !strings.Contains(targetDescription, "省略 target") {
		t.Errorf("target guidance must say full-page reads omit target: %q", targetDescription)
	}
	if !strings.Contains(lower, "latest snapshot") && !strings.Contains(targetDescription, "最新快照") {
		t.Errorf("target guidance must say element refs come from the latest snapshot: %q", targetDescription)
	}
	if strings.Contains(strings.ToLower(tool.Info().Description), "save") {
		t.Errorf("browser_snapshot description still suggests saving workspace files: %q", tool.Info().Description)
	}
	for _, field := range tool.Info().Parameters {
		if strings.EqualFold(field.Name, "filename") {
			t.Fatalf("browser_snapshot must not advertise filename because snapshots are returned inline: %#v", field)
		}
	}
	if !strings.Contains(strings.ToLower(tool.Info().Description), "inline") && !strings.Contains(tool.Info().Description, "内联") {
		t.Errorf("browser_snapshot description must explain that content is returned inline: %q", tool.Info().Description)
	}
}
