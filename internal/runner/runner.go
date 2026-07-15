package runner

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/alaric-ai/alaric/internal/harness"
	"github.com/alaric-ai/alaric/internal/types"
	"github.com/alaric-ai/alaric/internal/vault"
)

// Kind identifies the execution backend behind a runner.
type Kind string

const (
	KindLocal    Kind = "local"
	KindWorktree Kind = "worktree"
	KindCloud    Kind = "cloud"
)

// EventType is the normalized event stream emitted by a runner.
type EventType string

const (
	EventPrepared      EventType = "prepared"
	EventStarted       EventType = "started"
	EventContentDelta  EventType = "content_delta"
	EventToolCall      EventType = "tool_call"
	EventToolResult    EventType = "tool_result"
	EventArtifactReady EventType = "artifact_ready"
	EventCompleted     EventType = "completed"
	EventFailed        EventType = "failed"
	EventCleanup       EventType = "cleanup"
)

// Status describes the terminal outcome of a run.
type Status string

const (
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCanceled  Status = "canceled"
	StatusSkipped   Status = "skipped"
)

// Spec is the stable request contract for local, worktree, and future cloud runners.
type Spec struct {
	ID          string          `json:"id,omitempty"`
	SessionID   string          `json:"session_id,omitempty"`
	ThreadID    string          `json:"thread_id,omitempty"`
	Kind        Kind            `json:"kind"`
	WorkingDir  string          `json:"working_dir,omitempty"`
	Prompt      string          `json:"prompt"`
	Messages    []types.Message `json:"messages,omitempty"`
	Metadata    map[string]any  `json:"metadata,omitempty"`
	Environment Environment     `json:"environment,omitempty"`
}

// Environment captures the execution envelope without storing secret values.
type Environment struct {
	Package EnvironmentPackage `json:"package,omitempty"`
}

// EnvironmentPackage is the versioned, secret-free execution envelope shared by runner adapters.
type EnvironmentPackage struct {
	Version         int                       `json:"version"`
	Repository      EnvironmentRepository     `json:"repository"`
	Profile         EnvironmentProfileSummary `json:"profile,omitempty"`
	AllowedCommands []string                  `json:"allowed_commands,omitempty"`
	DeniedCommands  []string                  `json:"denied_commands,omitempty"`
	Validation      []EnvironmentCommand      `json:"validation,omitempty"`
	SensitiveRules  EnvironmentSensitiveRules `json:"sensitive_rules,omitempty"`
}

// EnvironmentRepository summarizes the source checkout without embedding remote credentials.
type EnvironmentRepository struct {
	WorkingDir string `json:"working_dir,omitempty"`
	Branch     string `json:"branch,omitempty"`
	DirtyFiles int    `json:"dirty_files,omitempty"`
}

// EnvironmentProfileSummary is the active profile subset needed to reproduce runner policy.
type EnvironmentProfileSummary struct {
	ID              string   `json:"id,omitempty"`
	Name            string   `json:"name,omitempty"`
	SandboxLevel    string   `json:"sandbox_level,omitempty"`
	NetworkAllowed  bool     `json:"network_allowed"`
	ReadablePaths   []string `json:"readable_paths,omitempty"`
	WritablePaths   []string `json:"writable_paths,omitempty"`
	DeniedPaths     []string `json:"denied_paths,omitempty"`
	PackageManagers []string `json:"package_managers,omitempty"`
}

// EnvironmentCommand is a user-confirmed or inferred command that can be used for validation.
type EnvironmentCommand struct {
	Category   string `json:"category"`
	Label      string `json:"label,omitempty"`
	Command    string `json:"command"`
	WorkingDir string `json:"working_dir,omitempty"`
	Source     string `json:"source,omitempty"`
	Confidence string `json:"confidence,omitempty"`
}

// EnvironmentSensitiveRules summarizes secret/path policy without secret values.
type EnvironmentSensitiveRules struct {
	DenyPaths       []string `json:"deny_paths,omitempty"`
	ContentPatterns []string `json:"content_patterns,omitempty"`
	SecretScanning  bool     `json:"secret_scanning"`
}

// EnvironmentPackageInput contains local facts used to build a runner environment package.
type EnvironmentPackageInput struct {
	WorkingDir     string
	GitBranch      string
	DirtyFiles     int
	Profile        types.EnvironmentProfile
	PolicySnapshot map[string]any
}

// Prepared is returned after a runner has reserved local resources.
type Prepared struct {
	RunID      string         `json:"run_id"`
	Kind       Kind           `json:"kind"`
	WorkingDir string         `json:"working_dir,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	StartedAt  time.Time      `json:"started_at,omitempty"`
}

// Event is the normalized stream unit for UI and audit replay.
type Event struct {
	Type      EventType      `json:"type"`
	RunID     string         `json:"run_id,omitempty"`
	Message   string         `json:"message,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// Artifact summarizes the output collected after a run.
type Artifact struct {
	RunID        string    `json:"run_id"`
	Status       Status    `json:"status"`
	Summary      string    `json:"summary,omitempty"`
	DiffStat     string    `json:"diff_stat,omitempty"`
	DiffFiles    []string  `json:"diff_files,omitempty"`
	TestOutput   string    `json:"test_output,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	Worktree     string    `json:"worktree,omitempty"`
	StartedAt    time.Time `json:"started_at,omitempty"`
	FinishedAt   time.Time `json:"finished_at,omitempty"`
}

// Result is the terminal response from Run.
type Result struct {
	RunID    string           `json:"run_id"`
	Status   Status           `json:"status"`
	Messages []types.Message  `json:"messages,omitempty"`
	Artifact Artifact         `json:"artifact"`
	RunStats harness.RunStats `json:"run_stats,omitempty"`
}

// Runner is the minimal execution interface shared by local, worktree, and cloud adapters.
type Runner interface {
	Kind() Kind
	Prepare(context.Context, Spec) (Prepared, error)
	Run(context.Context, Prepared, Spec) (Result, error)
	Events() <-chan Event
	CollectArtifacts(context.Context, Prepared) (Artifact, error)
	Cleanup(context.Context, Prepared) error
}

// UnavailableReason classifies why a runner cannot execute.
type UnavailableReason string

const (
	UnavailableNotConfigured  UnavailableReason = "not_configured"
	UnavailableNotImplemented UnavailableReason = "not_implemented"
	UnavailablePermission     UnavailableReason = "permission_denied"
	UnavailableCapacity       UnavailableReason = "capacity_unavailable"
)

// UnavailableError is returned by adapters that cannot currently execute.
type UnavailableError struct {
	Kind   Kind              `json:"kind"`
	Reason UnavailableReason `json:"reason"`
	Detail string            `json:"detail,omitempty"`
}

func (e UnavailableError) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("%s runner unavailable: %s", e.Kind, e.Reason)
	}
	return fmt.Sprintf("%s runner unavailable: %s: %s", e.Kind, e.Reason, e.Detail)
}

// ValidateSpec checks the minimal contract before a runner prepares work.
func ValidateSpec(spec Spec) error {
	if spec.Kind == "" {
		return fmt.Errorf("runner kind required")
	}
	switch spec.Kind {
	case KindLocal, KindWorktree, KindCloud:
	default:
		return fmt.Errorf("unsupported runner kind: %s", spec.Kind)
	}
	if strings.TrimSpace(spec.Prompt) == "" && len(spec.Messages) == 0 {
		return fmt.Errorf("runner prompt or messages required")
	}
	if err := ValidateEnvironment(spec.Environment); err != nil {
		return err
	}
	return nil
}

// BuildEnvironmentPackage converts local project/profile/policy facts into a stable runner envelope.
func BuildEnvironmentPackage(input EnvironmentPackageInput) EnvironmentPackage {
	profile := input.Profile
	workingDir := firstNonEmpty(input.WorkingDir, profile.WorkingDir)
	pkg := EnvironmentPackage{
		Version: 1,
		Repository: EnvironmentRepository{
			WorkingDir: cleanPath(workingDir),
			Branch:     strings.TrimSpace(input.GitBranch),
			DirtyFiles: input.DirtyFiles,
		},
		Profile: EnvironmentProfileSummary{
			ID:              strings.TrimSpace(profile.ID),
			Name:            strings.TrimSpace(profile.Name),
			SandboxLevel:    string(profile.SandboxLevel),
			NetworkAllowed:  profile.NetworkAllowed,
			ReadablePaths:   cleanStringList(profile.ReadablePaths),
			WritablePaths:   cleanStringList(profile.WritablePaths),
			DeniedPaths:     cleanStringList(profile.DeniedPaths),
			PackageManagers: packageManagerStrings(profile.PackageManagers),
		},
		AllowedCommands: cleanStringList(profile.AllowedCommands),
		DeniedCommands:  cleanStringList(profile.DeniedCommands),
		Validation:      environmentCommands(profile.Commands),
		SensitiveRules:  sensitiveRulesFromPolicy(input.PolicySnapshot),
	}
	if len(pkg.AllowedCommands) == 0 {
		pkg.AllowedCommands = stringListFromPath(input.PolicySnapshot, "sandbox", "allowed_commands")
	}
	if len(pkg.DeniedCommands) == 0 {
		pkg.DeniedCommands = stringListFromPath(input.PolicySnapshot, "sandbox", "denied_commands")
	}
	if len(pkg.SensitiveRules.DenyPaths) == 0 {
		pkg.SensitiveRules.DenyPaths = stringListFromPath(input.PolicySnapshot, "sensitive_rules", "deny_paths")
	}
	return pkg.Normalize()
}

// Normalize returns a trimmed, deduplicated, deterministic copy of pkg.
func (pkg EnvironmentPackage) Normalize() EnvironmentPackage {
	pkg.Version = normalizeVersion(pkg.Version)
	pkg.Repository.WorkingDir = cleanPath(pkg.Repository.WorkingDir)
	pkg.Repository.Branch = strings.TrimSpace(pkg.Repository.Branch)
	if pkg.Repository.DirtyFiles < 0 {
		pkg.Repository.DirtyFiles = 0
	}
	pkg.Profile.ID = strings.TrimSpace(pkg.Profile.ID)
	pkg.Profile.Name = strings.TrimSpace(pkg.Profile.Name)
	pkg.Profile.SandboxLevel = strings.TrimSpace(pkg.Profile.SandboxLevel)
	pkg.Profile.ReadablePaths = cleanStringList(pkg.Profile.ReadablePaths)
	pkg.Profile.WritablePaths = cleanStringList(pkg.Profile.WritablePaths)
	pkg.Profile.DeniedPaths = cleanStringList(pkg.Profile.DeniedPaths)
	pkg.Profile.PackageManagers = cleanStringList(pkg.Profile.PackageManagers)
	pkg.AllowedCommands = cleanStringList(pkg.AllowedCommands)
	pkg.DeniedCommands = cleanStringList(pkg.DeniedCommands)
	pkg.Validation = cleanEnvironmentCommands(pkg.Validation)
	pkg.SensitiveRules.DenyPaths = cleanStringList(pkg.SensitiveRules.DenyPaths)
	pkg.SensitiveRules.ContentPatterns = cleanStringList(pkg.SensitiveRules.ContentPatterns)
	return pkg
}

// ValidateEnvironment checks that a populated environment package is structurally useful.
func ValidateEnvironment(env Environment) error {
	raw := env.Package
	if environmentPackageEmpty(raw) {
		return nil
	}
	for _, command := range raw.Validation {
		if strings.TrimSpace(command.Category) == "" {
			return fmt.Errorf("runner environment validation category required")
		}
		if strings.TrimSpace(command.Command) == "" {
			return fmt.Errorf("runner environment validation command required")
		}
	}
	pkg := raw.Normalize()
	if pkg.Version != 1 {
		return fmt.Errorf("unsupported runner environment package version: %d", pkg.Version)
	}
	if pkg.Repository.WorkingDir == "" {
		return fmt.Errorf("runner environment working_dir required")
	}
	for _, command := range pkg.Validation {
		if strings.TrimSpace(command.Category) == "" {
			return fmt.Errorf("runner environment validation category required")
		}
		if strings.TrimSpace(command.Command) == "" {
			return fmt.Errorf("runner environment validation command required")
		}
	}
	return nil
}

func environmentPackageEmpty(pkg EnvironmentPackage) bool {
	return pkg.Version == 0 &&
		strings.TrimSpace(pkg.Repository.WorkingDir) == "" &&
		strings.TrimSpace(pkg.Repository.Branch) == "" &&
		strings.TrimSpace(pkg.Profile.ID) == "" &&
		strings.TrimSpace(pkg.Profile.Name) == "" &&
		len(pkg.AllowedCommands) == 0 &&
		len(pkg.DeniedCommands) == 0 &&
		len(pkg.Validation) == 0 &&
		len(pkg.SensitiveRules.DenyPaths) == 0 &&
		len(pkg.SensitiveRules.ContentPatterns) == 0 &&
		!pkg.SensitiveRules.SecretScanning
}

func environmentCommands(commands []types.EnvironmentCommand) []EnvironmentCommand {
	out := make([]EnvironmentCommand, 0, len(commands))
	for _, command := range commands {
		out = append(out, EnvironmentCommand{
			Category:   command.Category,
			Label:      command.Label,
			Command:    command.Command,
			WorkingDir: command.WorkingDir,
			Source:     command.Source,
			Confidence: command.Confidence,
		})
	}
	return cleanEnvironmentCommands(out)
}

func cleanEnvironmentCommands(commands []EnvironmentCommand) []EnvironmentCommand {
	seen := map[string]struct{}{}
	out := make([]EnvironmentCommand, 0, len(commands))
	for _, command := range commands {
		command.Category = cleanEnvironmentText(command.Category)
		command.Label = cleanEnvironmentText(command.Label)
		command.Command = vault.ScrubSecrets(strings.TrimSpace(command.Command))
		command.WorkingDir = vault.ScrubSecrets(cleanRelPath(command.WorkingDir))
		command.Source = cleanEnvironmentText(command.Source)
		command.Confidence = cleanEnvironmentText(command.Confidence)
		if command.Category == "" || command.Command == "" {
			continue
		}
		key := command.Category + "\x00" + command.Command + "\x00" + command.WorkingDir
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, command)
	}
	return out
}

func cleanEnvironmentText(value string) string {
	return vault.ScrubSecrets(strings.TrimSpace(value))
}

func packageManagerStrings(values []types.PackageManager) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}
	return cleanStringList(out)
}

func sensitiveRulesFromPolicy(policy map[string]any) EnvironmentSensitiveRules {
	return EnvironmentSensitiveRules{
		DenyPaths:       stringListFromPath(policy, "sensitive_rules", "deny_paths"),
		ContentPatterns: stringListFromPath(policy, "sensitive_rules", "content_patterns"),
		SecretScanning:  boolFromPath(policy, "sensitive_rules", "secret_scanning"),
	}
}

func stringListFromPath(root map[string]any, section, key string) []string {
	if len(root) == 0 {
		return nil
	}
	data, _ := root[section].(map[string]any)
	if len(data) == 0 {
		return nil
	}
	switch values := data[key].(type) {
	case []string:
		return cleanStringList(values)
	case []any:
		out := make([]string, 0, len(values))
		for _, value := range values {
			out = append(out, fmt.Sprint(value))
		}
		return cleanStringList(out)
	default:
		return nil
	}
}

func boolFromPath(root map[string]any, section, key string) bool {
	data, _ := root[section].(map[string]any)
	if len(data) == 0 {
		return false
	}
	value, _ := data[key].(bool)
	return value
}

func cleanStringList(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		value = vault.ScrubSecrets(value)
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func cleanPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return filepath.Clean(value)
}

func cleanRelPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "." {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(value))
}

func normalizeVersion(version int) int {
	if version <= 0 {
		return 1
	}
	return version
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
