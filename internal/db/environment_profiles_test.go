package db

import (
	"github.com/alaric-ai/alaric/internal/types"
	"testing"
)

func TestEnvironmentProfileCRUD(t *testing.T) {
	database, err := Connect(t.TempDir())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer database.Close()

	p1 := &types.EnvironmentProfile{
		Name:            "严格沙箱",
		Description:     "无网络，只读工作目录",
		WorkingDir:      "/workspace",
		SandboxLevel:    types.SandboxLevelPlatform,
		NetworkAllowed:  false,
		ReadablePaths:   []string{"/workspace", "/tmp"},
		WritablePaths:   []string{"/workspace/out"},
		DeniedPaths:     []string{"/etc", "/var"},
		AllowedCommands: []string{"go", "npm", "git"},
		DeniedCommands:  []string{"sudo", "rm"},
		MaxFileSize:     50 * 1024 * 1024,
		Timeout:         15000,
		PackageManagers: []types.PackageManager{types.PackageManagerGo},
		Commands: []types.EnvironmentCommand{{
			Category:   "test",
			Label:      "Go test",
			Command:    "go test -count=1 ./...",
			Source:     "go.mod",
			Confidence: "high",
		}},
		IsActive: true,
	}
	if err := database.SaveEnvironmentProfile(p1); err != nil {
		t.Fatalf("SaveEnvironmentProfile 1 failed: %v", err)
	}
	if p1.ID == "" {
		t.Fatal("expected ID to be assigned")
	}

	p2 := &types.EnvironmentProfile{
		Name:            "宽松环境",
		WorkingDir:      ".",
		SandboxLevel:    types.SandboxLevelPolicy,
		NetworkAllowed:  true,
		AllowedCommands: []string{"go", "npm", "python", "docker"},
		Timeout:         60000,
		PackageManagers: []types.PackageManager{types.PackageManagerGo, types.PackageManagerNpm},
	}
	if err := database.SaveEnvironmentProfile(p2); err != nil {
		t.Fatalf("SaveEnvironmentProfile 2 failed: %v", err)
	}

	got, err := database.GetEnvironmentProfile(p1.ID)
	if err != nil {
		t.Fatalf("GetEnvironmentProfile failed: %v", err)
	}
	if got.Name != "严格沙箱" {
		t.Fatalf("name mismatch: %s", got.Name)
	}
	if got.NetworkAllowed {
		t.Fatal("expected network_allowed=false")
	}
	if len(got.ReadablePaths) != 2 {
		t.Fatalf("expected 2 readable paths, got %d", len(got.ReadablePaths))
	}
	if got.MaxFileSize != 50*1024*1024 {
		t.Fatalf("max_file_size mismatch: %d", got.MaxFileSize)
	}
	if len(got.Commands) != 1 || got.Commands[0].Category != "test" || got.Commands[0].Command != "go test -count=1 ./..." {
		t.Fatalf("commands mismatch: %#v", got.Commands)
	}

	active, err := database.GetActiveEnvironmentProfile()
	if err != nil {
		t.Fatalf("GetActiveEnvironmentProfile failed: %v", err)
	}
	if active.ID != p1.ID {
		t.Fatalf("expected active profile %s, got %s", p1.ID, active.ID)
	}

	if err := database.ActivateEnvironmentProfile(p2.ID); err != nil {
		t.Fatalf("ActivateEnvironmentProfile failed: %v", err)
	}
	active2, err := database.GetActiveEnvironmentProfile()
	if err != nil {
		t.Fatalf("GetActiveEnvironmentProfile 2 failed: %v", err)
	}
	if active2.ID != p2.ID {
		t.Fatalf("expected active profile %s, got %s", p2.ID, active2.ID)
	}

	profiles, err := database.ListEnvironmentProfiles()
	if err != nil {
		t.Fatalf("ListEnvironmentProfiles failed: %v", err)
	}
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}

	if err := database.DeleteEnvironmentProfile(p1.ID); err != nil {
		t.Fatalf("DeleteEnvironmentProfile failed: %v", err)
	}
	profiles, _ = database.ListEnvironmentProfiles()
	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile after delete, got %d", len(profiles))
	}
}
