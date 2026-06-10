package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/alaric-ai/alaric/internal/types"
)

const (
	EnvironmentCommandInstall = "install"
	EnvironmentCommandStart   = "start"
	EnvironmentCommandTest    = "test"
	EnvironmentCommandBuild   = "build"
	EnvironmentCommandLint    = "lint"
	EnvironmentCommandRelease = "release"
)

var environmentCommandCategoryOrder = []string{
	EnvironmentCommandInstall,
	EnvironmentCommandStart,
	EnvironmentCommandTest,
	EnvironmentCommandBuild,
	EnvironmentCommandLint,
	EnvironmentCommandRelease,
}

type EnvironmentProfile struct {
	WorkingDirName    string                      `json:"working_dir_name"`
	ProjectTypes      []string                    `json:"project_types,omitempty"`
	PackageManagers   []string                    `json:"package_managers,omitempty"`
	Commands          []EnvironmentProfileCommand `json:"commands,omitempty"`
	MissingCategories []string                    `json:"missing_categories,omitempty"`
	Warnings          []string                    `json:"warnings,omitempty"`
}

type EnvironmentProfileCommand struct {
	Category   string `json:"category"`
	Label      string `json:"label"`
	Command    string `json:"command"`
	WorkingDir string `json:"working_dir,omitempty"`
	Source     string `json:"source,omitempty"`
	Confidence string `json:"confidence,omitempty"`
}

func InferEnvironmentProfile(workingDir string) EnvironmentProfile {
	workingDir = strings.TrimSpace(workingDir)
	if workingDir == "" {
		workingDir = "."
	}
	cleaned := filepath.Clean(workingDir)
	profile := EnvironmentProfile{
		WorkingDirName: filepath.Base(cleaned),
	}
	if profile.WorkingDirName == "." || profile.WorkingDirName == string(filepath.Separator) {
		profile.WorkingDirName = "workspace"
	}
	if info, err := os.Stat(cleaned); err != nil || !info.IsDir() {
		profile.Warnings = append(profile.Warnings, "working directory is not accessible")
		profile.MissingCategories = append([]string(nil), environmentCommandCategoryOrder...)
		return profile
	}

	detectGoProfile(&profile, cleaned)
	detectNodePackageProfile(&profile, cleaned, ".")
	if hasDir(cleaned, "frontend") {
		detectNodePackageProfile(&profile, filepath.Join(cleaned, "frontend"), "frontend")
	}
	detectMakeProfile(&profile, cleaned)
	detectPythonProfile(&profile, cleaned)
	detectCargoProfile(&profile, cleaned)
	detectReleaseScriptProfile(&profile, cleaned)

	profile.ProjectTypes = uniqueSorted(profile.ProjectTypes)
	profile.PackageManagers = uniqueSorted(profile.PackageManagers)
	profile.MissingCategories = missingEnvironmentCategories(profile.Commands)
	return profile
}

func (p EnvironmentProfile) CommandStrings() []string {
	out := make([]string, 0, len(p.Commands))
	for _, cmd := range p.Commands {
		if strings.TrimSpace(cmd.Command) != "" {
			out = append(out, cmd.Command)
		}
	}
	return out
}

func (p EnvironmentProfile) HasCommandCategory(category string) bool {
	for _, cmd := range p.Commands {
		if cmd.Category == category {
			return true
		}
	}
	return false
}

func (p EnvironmentProfile) ToConfirmedEnvironmentProfile(workingDir, name string) types.EnvironmentProfile {
	workingDir = strings.TrimSpace(workingDir)
	if workingDir == "" {
		workingDir = "."
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "推断环境 - " + p.WorkingDirName
	}
	return types.EnvironmentProfile{
		Name:            name,
		Description:     "由项目接入 smoke 推断，需由用户确认后保存。",
		WorkingDir:      workingDir,
		SandboxLevel:    types.SandboxLevelPlatform,
		NetworkAllowed:  true,
		ReadablePaths:   []string{workingDir},
		WritablePaths:   []string{workingDir},
		AllowedCommands: commandExecutables(p.Commands),
		MaxFileSize:     100 * 1024 * 1024,
		Timeout:         30000,
		PackageManagers: environmentPackageManagers(p.PackageManagers),
		Commands:        toTypeEnvironmentCommands(p.Commands),
	}
}

func commandExecutables(commands []EnvironmentProfileCommand) []string {
	var names []string
	for _, cmd := range commands {
		name := commandExecutable(cmd.Command)
		if name != "" {
			names = append(names, name)
		}
	}
	return uniqueSorted(names)
}

func commandExecutable(command string) string {
	fields := strings.Fields(strings.TrimSpace(command))
	for i, field := range fields {
		token := strings.Trim(field, `"'`)
		if token == "" || token == "cd" || token == "&&" || token == "/c" || token == "-c" || strings.EqualFold(token, "-command") {
			continue
		}
		if token == "cmd" || token == "sh" || token == "bash" || token == "powershell" || token == "pwsh" {
			continue
		}
		if i > 0 && fields[i-1] == "cd" {
			continue
		}
		token = filepath.Base(strings.ReplaceAll(token, "\\", "/"))
		if token != "" {
			return token
		}
	}
	return ""
}

func environmentPackageManagers(values []string) []types.PackageManager {
	var out []types.PackageManager
	for _, value := range values {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case string(types.PackageManagerNpm), "pnpm", "yarn":
			out = append(out, types.PackageManagerNpm)
		case string(types.PackageManagerPip), "python":
			out = append(out, types.PackageManagerPip)
		case string(types.PackageManagerGo):
			out = append(out, types.PackageManagerGo)
		case string(types.PackageManagerCargo):
			out = append(out, types.PackageManagerCargo)
		}
	}
	return uniquePackageManagers(out)
}

func uniquePackageManagers(values []types.PackageManager) []types.PackageManager {
	seen := map[types.PackageManager]struct{}{}
	var out []types.PackageManager
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func toTypeEnvironmentCommands(commands []EnvironmentProfileCommand) []types.EnvironmentCommand {
	out := make([]types.EnvironmentCommand, 0, len(commands))
	for _, cmd := range commands {
		if strings.TrimSpace(cmd.Command) == "" || strings.TrimSpace(cmd.Category) == "" {
			continue
		}
		out = append(out, types.EnvironmentCommand{
			Category:   cmd.Category,
			Label:      cmd.Label,
			Command:    cmd.Command,
			WorkingDir: cmd.WorkingDir,
			Source:     cmd.Source,
			Confidence: cmd.Confidence,
		})
	}
	return out
}

func detectGoProfile(profile *EnvironmentProfile, workingDir string) {
	if !hasFile(workingDir, "go.mod") {
		return
	}
	profile.ProjectTypes = append(profile.ProjectTypes, "go")
	profile.PackageManagers = append(profile.PackageManagers, "go")
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandTest,
		Label:      "Go test",
		Command:    "go test -count=1 ./...",
		Source:     "go.mod",
		Confidence: "high",
	})
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandBuild,
		Label:      "Go build",
		Command:    "go build ./...",
		Source:     "go.mod",
		Confidence: "high",
	})
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandLint,
		Label:      "Go vet",
		Command:    "go vet ./...",
		Source:     "go.mod",
		Confidence: "high",
	})
}

func detectNodePackageProfile(profile *EnvironmentProfile, packageDir, relDir string) {
	if !hasFile(packageDir, "package.json") {
		return
	}
	profile.ProjectTypes = append(profile.ProjectTypes, "node")
	pm := nodePackageManager(packageDir)
	profile.PackageManagers = append(profile.PackageManagers, pm)
	sourcePrefix := "package.json"
	if relDir != "." && relDir != "" {
		sourcePrefix = filepath.ToSlash(filepath.Join(relDir, "package.json"))
	}
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandInstall,
		Label:      strings.ToUpper(pm[:1]) + pm[1:] + " install",
		Command:    commandInRelativeDir(relDir, nodeInstallCommand(pm, packageDir)),
		WorkingDir: normalizeProfileRelDir(relDir),
		Source:     sourcePrefix,
		Confidence: "high",
	})

	scripts := readPackageScripts(filepath.Join(packageDir, "package.json"))
	addFirstPackageScript(profile, pm, relDir, sourcePrefix, scripts, EnvironmentCommandStart, "Start server", []string{"dev", "start", "serve", "preview"})
	addFirstPackageScript(profile, pm, relDir, sourcePrefix, scripts, EnvironmentCommandTest, "NPM test", []string{"test", "test:unit", "test:e2e"})
	addFirstPackageScript(profile, pm, relDir, sourcePrefix, scripts, EnvironmentCommandBuild, "NPM build", []string{"build:embed", "build"})
	addFirstPackageScript(profile, pm, relDir, sourcePrefix, scripts, EnvironmentCommandLint, "NPM lint", []string{"lint"})
	addFirstPackageScript(profile, pm, relDir, sourcePrefix, scripts, EnvironmentCommandRelease, "NPM release check", []string{"release", "check", "ci"})
}

func addFirstPackageScript(profile *EnvironmentProfile, pm, relDir, sourcePrefix string, scripts map[string]string, category, label string, names []string) {
	if len(scripts) == 0 {
		return
	}
	for _, name := range names {
		if _, ok := scripts[name]; !ok {
			continue
		}
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   category,
			Label:      label,
			Command:    commandInRelativeDir(relDir, nodeRunCommand(pm, name)),
			WorkingDir: normalizeProfileRelDir(relDir),
			Source:     sourcePrefix + " script:" + name,
			Confidence: "high",
		})
		return
	}
}

func detectMakeProfile(profile *EnvironmentProfile, workingDir string) {
	makefile := ""
	for _, name := range []string{"Makefile", "makefile"} {
		if hasFile(workingDir, name) {
			makefile = filepath.Join(workingDir, name)
			break
		}
	}
	if makefile == "" {
		return
	}
	targets := readMakeTargets(makefile)
	if len(targets) == 0 {
		return
	}
	profile.ProjectTypes = append(profile.ProjectTypes, "make")
	addFirstMakeTarget(profile, targets, EnvironmentCommandInstall, "Make install", []string{"install", "deps"})
	addFirstMakeTarget(profile, targets, EnvironmentCommandStart, "Make start", []string{"start", "dev", "run"})
	addFirstMakeTarget(profile, targets, EnvironmentCommandTest, "Make test", []string{"test"})
	addFirstMakeTarget(profile, targets, EnvironmentCommandBuild, "Make build", []string{"build"})
	addFirstMakeTarget(profile, targets, EnvironmentCommandLint, "Make lint", []string{"lint"})
	addFirstMakeTarget(profile, targets, EnvironmentCommandRelease, "Make release check", []string{"release", "check", "ci"})
}

func addFirstMakeTarget(profile *EnvironmentProfile, targets map[string]struct{}, category, label string, names []string) {
	for _, name := range names {
		if _, ok := targets[name]; !ok {
			continue
		}
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   category,
			Label:      label,
			Command:    "make " + name,
			Source:     "Makefile target:" + name,
			Confidence: "medium",
		})
		return
	}
}

func detectPythonProfile(profile *EnvironmentProfile, workingDir string) {
	if !hasFile(workingDir, "pyproject.toml") && !hasFile(workingDir, "requirements.txt") {
		return
	}
	profile.ProjectTypes = append(profile.ProjectTypes, "python")
	profile.PackageManagers = append(profile.PackageManagers, "pip")
	if hasFile(workingDir, "requirements.txt") {
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   EnvironmentCommandInstall,
			Label:      "Pip install",
			Command:    "python -m pip install -r requirements.txt",
			Source:     "requirements.txt",
			Confidence: "medium",
		})
	}
	if hasDir(workingDir, "tests") || hasFile(workingDir, "pytest.ini") || fileContains(workingDir, "pyproject.toml", "pytest") {
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   EnvironmentCommandTest,
			Label:      "Pytest",
			Command:    "python -m pytest",
			Source:     "pyproject.toml",
			Confidence: "medium",
		})
	}
}

func detectCargoProfile(profile *EnvironmentProfile, workingDir string) {
	if !hasFile(workingDir, "Cargo.toml") {
		return
	}
	profile.ProjectTypes = append(profile.ProjectTypes, "rust")
	profile.PackageManagers = append(profile.PackageManagers, "cargo")
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandTest,
		Label:      "Cargo test",
		Command:    "cargo test",
		Source:     "Cargo.toml",
		Confidence: "high",
	})
	addEnvironmentCommand(profile, EnvironmentProfileCommand{
		Category:   EnvironmentCommandBuild,
		Label:      "Cargo build",
		Command:    "cargo build",
		Source:     "Cargo.toml",
		Confidence: "high",
	})
}

func detectReleaseScriptProfile(profile *EnvironmentProfile, workingDir string) {
	if runtime.GOOS == "windows" && hasFile(workingDir, filepath.Join("scripts", "build.bat")) {
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   EnvironmentCommandRelease,
			Label:      "Windows release build",
			Command:    `cmd /c scripts\build.bat`,
			Source:     "scripts/build.bat",
			Confidence: "high",
		})
		return
	}
	if hasFile(workingDir, filepath.Join("scripts", "build.sh")) {
		addEnvironmentCommand(profile, EnvironmentProfileCommand{
			Category:   EnvironmentCommandRelease,
			Label:      "Release build",
			Command:    "./scripts/build.sh",
			Source:     "scripts/build.sh",
			Confidence: "high",
		})
	}
}

func addEnvironmentCommand(profile *EnvironmentProfile, cmd EnvironmentProfileCommand) {
	cmd.Command = strings.TrimSpace(cmd.Command)
	if cmd.Command == "" || cmd.Category == "" {
		return
	}
	for _, existing := range profile.Commands {
		if existing.Category == cmd.Category && existing.Command == cmd.Command && existing.WorkingDir == cmd.WorkingDir {
			return
		}
	}
	profile.Commands = append(profile.Commands, cmd)
}

func nodePackageManager(dir string) string {
	if hasFile(dir, "pnpm-lock.yaml") {
		return "pnpm"
	}
	if hasFile(dir, "yarn.lock") {
		return "yarn"
	}
	if pm := packageManagerFromPackageJSON(filepath.Join(dir, "package.json")); pm != "" {
		return pm
	}
	return "npm"
}

func packageManagerFromPackageJSON(path string) string {
	data, err := os.ReadFile(path) // #nosec G304 -- path is a package.json candidate discovered under the selected project directory.
	if err != nil {
		return ""
	}
	var pkg struct {
		PackageManager string `json:"packageManager"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return ""
	}
	pm := strings.ToLower(strings.TrimSpace(pkg.PackageManager))
	switch {
	case strings.HasPrefix(pm, "pnpm@"):
		return "pnpm"
	case strings.HasPrefix(pm, "yarn@"):
		return "yarn"
	case strings.HasPrefix(pm, "npm@"):
		return "npm"
	default:
		return ""
	}
}

func nodeInstallCommand(pm, dir string) string {
	switch pm {
	case "pnpm":
		if hasFile(dir, "pnpm-lock.yaml") {
			return "pnpm install --frozen-lockfile"
		}
		return "pnpm install"
	case "yarn":
		if hasFile(dir, "yarn.lock") {
			return "yarn install --frozen-lockfile"
		}
		return "yarn install"
	default:
		if hasFile(dir, "package-lock.json") || hasFile(dir, "npm-shrinkwrap.json") {
			return "npm ci"
		}
		return "npm install"
	}
}

func nodeRunCommand(pm, script string) string {
	switch pm {
	case "pnpm":
		return "pnpm run " + script
	case "yarn":
		return "yarn run " + script
	default:
		return "npm run " + script
	}
}

func readPackageScripts(path string) map[string]string {
	data, err := os.ReadFile(path) // #nosec G304 -- path is a package.json candidate discovered under the selected project directory.
	if err != nil {
		return nil
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}
	return pkg.Scripts
}

func readMakeTargets(path string) map[string]struct{} {
	data, err := os.ReadFile(path) // #nosec G304 -- path is a Makefile candidate discovered under the selected project directory.
	if err != nil {
		return nil
	}
	targets := map[string]struct{}{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ".") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		for _, target := range strings.Fields(line[:idx]) {
			if isSafeMakeTarget(target) {
				targets[target] = struct{}{}
			}
		}
	}
	return targets
}

func isSafeMakeTarget(target string) bool {
	if target == "" {
		return false
	}
	for _, r := range target {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func commandInRelativeDir(relDir, command string) string {
	relDir = normalizeProfileRelDir(relDir)
	if relDir == "" {
		return command
	}
	return "cd " + filepath.ToSlash(relDir) + " && " + command
}

func normalizeProfileRelDir(relDir string) string {
	relDir = strings.TrimSpace(relDir)
	if relDir == "" || relDir == "." {
		return ""
	}
	return filepath.ToSlash(filepath.Clean(relDir))
}

func missingEnvironmentCategories(commands []EnvironmentProfileCommand) []string {
	present := map[string]struct{}{}
	for _, cmd := range commands {
		if cmd.Category != "" {
			present[cmd.Category] = struct{}{}
		}
	}
	var missing []string
	for _, category := range environmentCommandCategoryOrder {
		if _, ok := present[category]; !ok {
			missing = append(missing, category)
		}
	}
	return missing
}

func uniqueSorted(values []string) []string {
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
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func fileContains(workingDir, name, needle string) bool {
	data, err := os.ReadFile(filepath.Join(workingDir, name)) // #nosec G304 -- name is a fixed release-profile candidate under the selected working directory.
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(data)), strings.ToLower(needle))
}
