package lsp

import (
	"encoding/json"
	"testing"
)

func TestClientHandlePublishDiagnosticsNotification(t *testing.T) {
	client := &Client{
		diagnostics: make(map[string][]Diagnostic),
	}
	params := map[string]any{
		"uri": pathToURI("C:/repo/main.go"),
		"diagnostics": []map[string]any{{
			"range": map[string]any{
				"start": map[string]any{"line": 2, "character": 4},
			},
			"severity": 1,
			"message":  "undefined: thing",
		}},
	}
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	client.handleNotification(jsonRPCNotification{
		Method: "textDocument/publishDiagnostics",
		Params: json.RawMessage(raw),
	})

	all := client.GetAllDiagnostics()
	if len(all) != 1 {
		t.Fatalf("diagnostics = %#v", all)
	}
	var got Diagnostic
	for _, diags := range all {
		if len(diags) != 1 {
			t.Fatalf("diags = %#v", diags)
		}
		got = diags[0]
	}
	if got.Line != 2 || got.Column != 4 || got.Severity != 1 || got.Message != "undefined: thing" {
		t.Fatalf("unexpected diagnostic: %#v", got)
	}
}

func TestClientOpenFilesTrackVersions(t *testing.T) {
	client := &Client{fileVersions: map[string]int{"b.go": 2, "a.go": 1}}
	if !client.IsFileOpen("a.go") {
		t.Fatal("a.go should be open")
	}
	files := client.OpenFiles()
	if len(files) != 2 || files[0] != "a.go" || files[1] != "b.go" {
		t.Fatalf("OpenFiles = %#v", files)
	}
}
