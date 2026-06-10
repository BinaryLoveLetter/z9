package architecture

import (
	"encoding/json"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const modulePath = "github.com/alaric-ai/alaric"

type packageInfo struct {
	ImportPath string
	Imports    []string
}

func TestCorePackagesDoNotDependOnOuterLayers(t *testing.T) {
	t.Parallel()

	rules := map[string][]string{
		"internal/db": {
			"internal/app",
			"internal/agent",
			"internal/goal",
			"internal/harness",
			"internal/provider",
			"internal/runner",
		},
		"internal/goal": {
			"internal/app",
			"internal/agent",
			"internal/db",
			"internal/harness",
			"internal/provider",
			"internal/runner",
		},
		"internal/provider": {
			"internal/app",
			"internal/agent",
			"internal/db",
			"internal/harness",
			"internal/runner",
		},
		"internal/harness": {
			"internal/agent",
			"internal/app",
			"internal/runner",
		},
		"internal/runner": {
			"internal/agent",
			"internal/app",
			"internal/db",
			"internal/provider",
		},
		"internal/agent": {
			"internal/app",
			"internal/runner",
		},
		"internal/git": {
			"internal/app",
			"internal/agent",
			"internal/harness",
			"internal/runner",
			"internal/provider",
		},
		"internal/safety": {
			"internal/app",
			"internal/agent",
			"internal/harness",
			"internal/runner",
			"internal/provider",
		},
		"internal/tools": {
			"internal/app",
			"internal/agent",
			"internal/harness",
			"internal/runner",
		},
	}

	for pkg, forbidden := range rules {
		pkg := pkg
		forbidden := forbidden
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			info := goListPackage(t, modulePath+"/"+pkg)
			for _, dep := range info.Imports {
				internalDep, ok := strings.CutPrefix(dep, modulePath+"/")
				if !ok {
					continue
				}
				if slices.Contains(forbidden, internalDep) {
					t.Fatalf("%s must not depend on %s", info.ImportPath, dep)
				}
			}
		})
	}
}

func goListPackage(t *testing.T, pkg string) packageInfo {
	t.Helper()
	output, err := exec.Command("go", "list", "-json", pkg).CombinedOutput()
	if err != nil {
		t.Fatalf("go list %s failed: %v\n%s", pkg, err, output)
	}
	var info packageInfo
	if err := json.Unmarshal(output, &info); err != nil {
		t.Fatalf("decode go list %s: %v", pkg, err)
	}
	return info
}
