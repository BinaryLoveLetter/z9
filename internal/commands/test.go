package commands

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// testHandler runs go test and shows results.
type testHandler struct{ svc *ServiceContext }

func (h *testHandler) Handle(ctx context.Context, args []string, sessionCtx CommandContext) (CommandResult, error) {
	workingDir := sessionCtx.WorkingDir
	pkg := "./..."
	if len(args) > 0 {
		pkg = args[0]
	}

	// go test uses "go" not "git", so use custom exec
	output, runErr := runCmd(workingDir, "go", "test", pkg)

	if strings.TrimSpace(output) == "" {
		return CommandResult{Content: "No test output (tests may have been skipped or package has no tests).", Action: ActionContinue}, nil
	}

	// Parse results
	hasFail := strings.Contains(output, "--- FAIL") || strings.Contains(output, "FAIL\t")
	hasPass := strings.Contains(output, "--- PASS") || strings.Contains(output, "ok  \t")
	lines := strings.Split(strings.TrimSpace(output), "\n")
	lastLine := ""
	if len(lines) > 0 {
		lastLine = lines[len(lines)-1]
	}

	result := fmt.Sprintf("Test: go test %s\n\n%s\n\nResult: ", pkg, lastLine)
	if runErr != nil && !hasFail {
		result += "ERROR - " + runErr.Error()
	} else if hasFail {
		result += "FAIL - some tests failed. Use the TDD loop to auto-fix."
	} else if hasPass {
		result += "PASS - all tests passed."
	} else {
		result += "UNKNOWN - check output above."
	}

	return CommandResult{Content: result, Action: ActionContinue}, nil
}

// runCmd runs a command in the working directory, returns stdout.
func runCmd(workingDir string, name string, args ...string) (string, error) {
	// reuse exec approach from runGitCmd but for arbitrary commands
	cmd := exec.Command(name, args...) // #nosec G204 -- command is intentionally user-selected test runner and passed without a shell.
	cmd.Dir = workingDir
	var stdout strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stdout
	err := cmd.Run()
	return stdout.String(), err
}
