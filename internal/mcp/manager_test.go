package mcp

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alaric-ai/alaric/internal/config"
	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

func TestFakeMCPServerHelper(t *testing.T) {
	if os.Getenv("Z9_MCP_FAKE_SERVER") != "1" {
		return
	}
	server := NewServer("fake-server", "1.0.0", []tools.Tool{newTestTool()})
	if err := server.ServeStdio(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(0)
}

func TestManagerStartsServerAndExposesTool(t *testing.T) {
	manager := NewManager(context.Background(), map[string]config.MCPServerConfig{
		"fake server": {
			Command: os.Args[0],
			Args:    []string{"-test.run=TestFakeMCPServerHelper"},
			Env: map[string]string{
				"Z9_MCP_FAKE_SERVER": "1",
				"Z9_MCP_TEST_ENV":    "private-value-must-not-leak",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Configured != 1 || status.Connected != 1 || status.ToolCount != 1 {
		t.Fatalf("unexpected manager status: %#v", status)
	}
	if strings.Contains(fmt.Sprintf("%#v", status), "private-value-must-not-leak") {
		t.Fatalf("status leaked env value: %#v", status)
	}

	tls := manager.Tools()
	if len(tls) != 1 {
		t.Fatalf("expected one remote tool, got %d", len(tls))
	}
	if tls[0].Info().Name != "mcp_fake_server_test_tool" {
		t.Fatalf("unexpected tool name: %s", tls[0].Info().Name)
	}

	decision := tls[0].CheckPermissions(map[string]any{"message": "hello"}, types.ToolContext{})
	if decision.Behavior != "ask" {
		t.Fatalf("default MCP permission should ask, got %#v", decision)
	}
	result, err := tools.ExecuteTool(context.Background(), tls[0], map[string]any{"message": "hello"}, types.ToolContext{
		Permissions: &types.PermissionContext{Mode: types.ModeAcceptEdits},
	})
	if err != nil {
		t.Fatalf("ExecuteTool failed: %v", err)
	}
	if result.IsError || !strings.Contains(result.Content, "hello") {
		t.Fatalf("unexpected remote result: %#v", result)
	}
}

func TestManagerRecordsDisabledAndFailedServers(t *testing.T) {
	disabled := false
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	manager := NewManager(ctx, map[string]config.MCPServerConfig{
		"disabled": {
			Command: "unused",
			Enabled: &disabled,
		},
		"bad": {
			Command: "definitely-missing-alaric-mcp-server",
			Env: map[string]string{
				"Z9_MCP_HIDDEN_ENV": "hidden-value",
			},
		},
	})
	defer manager.Close()

	status := manager.Status()
	if status.Configured != 2 || status.Connected != 0 || status.ToolCount != 0 {
		t.Fatalf("unexpected status: %#v", status)
	}
	if status.LastError == "" {
		t.Fatalf("expected failed server error: %#v", status)
	}
	text := fmt.Sprintf("%#v", status)
	if strings.Contains(text, "hidden-value") {
		t.Fatalf("status leaked env value: %#v", status)
	}
	if len(status.Servers) != 2 || status.Servers[0].Name != "bad" || status.Servers[1].Name != "disabled" {
		t.Fatalf("servers should be sorted and complete: %#v", status.Servers)
	}
}

func TestSchemaFieldsFromJSONSchema(t *testing.T) {
	fields := schemaFieldsFromJSONSchema(JSONSchema{
		Properties: map[string]Property{
			"enabled": {Type: "boolean", Description: "toggle"},
			"count":   {Type: "integer"},
			"mode":    {Type: "string", Enum: []string{"fast", "safe"}},
		},
		Required: []string{"mode"},
	})
	if len(fields) != 3 {
		t.Fatalf("fields = %#v", fields)
	}
	if fields[0].Name != "count" || fields[0].Type != schema.TypeNumber {
		t.Fatalf("unexpected count field: %#v", fields[0])
	}
	if fields[1].Name != "enabled" || fields[1].Type != schema.TypeBoolean {
		t.Fatalf("unexpected enabled field: %#v", fields[1])
	}
	if fields[2].Name != "mode" || !fields[2].Required || len(fields[2].Enum) != 2 {
		t.Fatalf("unexpected mode field: %#v", fields[2])
	}
}
