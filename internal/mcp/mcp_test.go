package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/alaric-ai/alaric/internal/schema"
	"github.com/alaric-ai/alaric/internal/tools"
	"github.com/alaric-ai/alaric/internal/types"
)

type testTool struct {
	tools.BaseTool
}

func newTestTool() *testTool {
	return &testTool{
		BaseTool: tools.NewBaseTool("test_tool", "测试工具", false, true, []schema.Field{
			{Name: "message", Type: schema.TypeString, Required: true, Description: "消息"},
		}),
	}
}

func (t *testTool) Execute(ctx context.Context, input map[string]any, toolCtx types.ToolContext) (types.ToolResult, error) {
	msg := ""
	if v, ok := input["message"]; ok {
		msg = fmt.Sprintf("收到: %v", v)
	}
	return types.ToolResult{Content: msg}, nil
}

func (t *testTool) CheckPermissions(input map[string]any, ctx types.ToolContext) types.PermissionDecision {
	return types.PermissionDecision{Behavior: "allow"}
}

func TestServer_Initialize(t *testing.T) {
	s := NewServer("alaric-test", "1.0.0", nil)

	params, _ := json.Marshal(InitializeParams{
		ProtocolVersion: "2024-11-05",
		ClientInfo:      ClientInfo{Name: "test", Version: "1.0"},
		Capabilities:    Capabilities{Tools: &ToolsCapability{}},
	})
	req := Request{JSONRPC: "2.0", ID: 1, Method: MethodInitialize, Params: params}
	raw, _ := json.Marshal(req)

	resp, err := s.Handle(context.Background(), raw)
	if err != nil {
		t.Fatalf("Initialize 失败: %v", err)
	}
	if resp.Error != nil {
		t.Fatalf("Initialize 返回错误: %s", resp.Error.Message)
	}
}

func TestServer_ListTools(t *testing.T) {
	s := NewServer("z9", "1.0", []tools.Tool{newTestTool()})

	req := Request{JSONRPC: "2.0", ID: 1, Method: MethodListTools}
	raw, _ := json.Marshal(req)

	resp, err := s.Handle(context.Background(), raw)
	if err != nil {
		t.Fatalf("ListTools 失败: %v", err)
	}

	var result struct {
		Tools []ToolDef `json:"tools"`
	}
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	if len(result.Tools) != 1 {
		t.Fatalf("期待 1 个工具，得到 %d", len(result.Tools))
	}
	if result.Tools[0].Name != "test_tool" {
		t.Errorf("期待 test_tool，得到 %s", result.Tools[0].Name)
	}
}

func TestServer_CallTool(t *testing.T) {
	s := NewServer("z9", "1.0", []tools.Tool{newTestTool()})

	params := CallToolParams{
		Name:      "test_tool",
		Arguments: json.RawMessage(`{"message":"hello"}`),
	}
	paramsJSON, _ := json.Marshal(params)
	req := Request{JSONRPC: "2.0", ID: 1, Method: MethodCallTool, Params: paramsJSON}
	raw, _ := json.Marshal(req)

	resp, err := s.Handle(context.Background(), raw)
	if err != nil {
		t.Fatalf("CallTool 失败: %v", err)
	}

	var result CallToolResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		t.Fatalf("解析结果失败: %v", err)
	}
	if len(result.Content) == 0 {
		t.Fatal("应有内容")
	}
	if result.Content[0].Text != "收到: hello" {
		t.Errorf("期待 '收到: hello'，得到 '%s'", result.Content[0].Text)
	}
}

func TestServer_UnknownMethod(t *testing.T) {
	s := NewServer("z9", "1.0", nil)
	req := Request{JSONRPC: "2.0", ID: 1, Method: "unknown/method"}
	raw, _ := json.Marshal(req)

	resp, _ := s.Handle(context.Background(), raw)
	if resp.Error == nil {
		t.Fatal("未知方法应返回错误")
	}
	if resp.Error.Code != ErrMethodNotFound {
		t.Errorf("期待 %d，得到 %d", ErrMethodNotFound, resp.Error.Code)
	}
}

func TestServer_Notification(t *testing.T) {
	s := NewServer("z9", "1.0", nil)
	req := Request{JSONRPC: "2.0", Method: MethodInitialized}
	raw, _ := json.Marshal(req)

	resp, err := s.Handle(context.Background(), raw)
	if err != nil {
		t.Fatalf("通知应无错误: %v", err)
	}
	if resp != nil {
		t.Error("通知应无响应")
	}
}

func TestServer_InvalidParams(t *testing.T) {
	s := NewServer("z9", "1.0", []tools.Tool{newTestTool()})

	req := Request{JSONRPC: "2.0", ID: 1, Method: MethodCallTool, Params: []byte("invalid json")}
	raw, _ := json.Marshal(req)

	resp, _ := s.Handle(context.Background(), raw)
	if resp.Error == nil {
		t.Fatal("无效参数应返回错误")
	}
}

func TestNewResult(t *testing.T) {
	resp := newResult(1, map[string]string{"key": "value"})
	if resp.ID != 1 {
		t.Error("ID 不匹配")
	}
	if resp.Result == nil {
		t.Error("Result 不应为空")
	}
}

func TestNewErrorResponse(t *testing.T) {
	resp := newErrorResponse(2, ErrInternalError, "测试错误")
	if resp.Error.Code != ErrInternalError {
		t.Errorf("错误码应为 %d", ErrInternalError)
	}
	if resp.Error.Message != "测试错误" {
		t.Error("错误消息不匹配")
	}
}
