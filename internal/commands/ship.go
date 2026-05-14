package commands

import (
	"context"
	"fmt"
	"strings"
)

// shipHandler auto-reviews changes, runs git add, blocks on warnings.
type shipHandler struct{ svc *ServiceContext }

func (h *shipHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	workingDir := sessionCtx.WorkingDir
	status := runGitCmd(workingDir, "status", "--short")
	if strings.TrimSpace(status) == "" {
		return CommandResult{Content: "No changes to commit.", Action: ActionContinue}, nil
	}
	runGitCmd(workingDir, "add", "-A")
	diff := runGitCmd(workingDir, "diff", "--staged")
	warnings := reviewShipChanges(diff)
	if len(warnings) > 0 {
		runGitCmd(workingDir, "reset", "HEAD")
		msg := "Commit blocked:\n" + strings.Join(warnings, "\n")
		return CommandResult{Content: msg, Action: ActionContinue}, nil
	}
	files := runGitCmd(workingDir, "diff", "--staged", "--name-only")
	stat := runGitCmd(workingDir, "diff", "--staged", "--stat")
	out := fmt.Sprintf("Changes staged:\n%s\n\n%s\n\nUse /commit to generate a message.", files, stat)
	return CommandResult{Content: out, Action: ActionContinue}, nil
}

// reviewShipChanges checks diff for common issues before commit.
func reviewShipChanges(diff string) []string {
	var w []string
	if strings.Contains(diff, "sk-") || strings.Contains(diff, "BEGIN PRIVATE KEY") {
		w = append(w, "CRITICAL: possible secret leak detected")
	}
	for _, p := range []string{"fmt.Println(", "console.log(", "debugger"} {
		if strings.Contains(diff, p) {
			w = append(w, "WARN: debug code - "+p)
			break
		}
	}
	return w
}
