package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	// versionCommandTimeout bounds how long `--version` may take.
	versionCommandTimeout = 10 * time.Second
	// cliUpdateTerminalTitle names the terminal an update runs in.
	cliUpdateTerminalTitle = "Update %s"
	// registryTimeout bounds how long the package registry may take.
	registryTimeout = 10 * time.Second
	// claudeCodePackage is the npm package of Claude Code, whose release tags
	// also name the versions its native installs update to.
	claudeCodePackage = "@anthropic-ai/claude-code"
	// claudeCodeIdentifier names Claude Code among the agents.
	claudeCodeIdentifier = "claude-code"
	// claudeDirectoryVariable points Claude Code to its configuration folder.
	claudeDirectoryVariable = "CLAUDE_CONFIG_DIR"
)

// registryAddress serves the release tags of npm packages; a variable so
// that tests serve their own.
var registryAddress = "https://registry.npmjs.org"

// githubAddress serves the releases of GitHub repositories; a variable so
// that tests serve their own.
var githubAddress = "https://api.github.com"

// openCodeRepository publishes the releases of OpenCode, whose npm package
// stopped at 1.x.
const openCodeRepository = "anomalyco/opencode"

// versionPattern finds a version such as 2.1.348 in what a command prints.
var versionPattern = regexp.MustCompile(`\d+\.\d+\.\d+`)

// cliUpdateSource tells where the latest version of an agent command line
// is read, and how it updates.
type cliUpdateSource struct {
	// remoteLatest asks the network for the latest version; nil when there is
	// no known place to ask, empty when the answer did not come.
	// Claude Code reads its update channel in the configuration folder given.
	remoteLatest func(claudeDirectory string) string
	// localLatest reads the latest version the command line itself noted,
	// without the network; nil when it notes none, so its updates are not
	// told.
	localLatest func(home string) string
	// updateCommand is what updates the command line, given its executable.
	updateCommand func(executablePath string) []string
}

// cliUpdateSources are the agents whose version Overdrive reads, by
// provider identifier. OpenCode notes no latest version, and its npm package
// stopped at 1.x: its GitHub releases tell. Pi and Kimi Code have no known
// source yet.
var cliUpdateSources = map[string]cliUpdateSource{
	claudeCodeIdentifier: {
		remoteLatest:  claudeCodeRemoteLatest,
		localLatest:   claudeCodeLatest,
		updateCommand: func(executable string) []string { return []string{executable, "update"} },
	},
	"codex": {
		localLatest:   codexLatest,
		updateCommand: codexUpdateCommand,
	},
	"opencode": {
		remoteLatest:  func(string) string { return githubLatestRelease(openCodeRepository) },
		updateCommand: func(executable string) []string { return []string{executable, "upgrade"} },
	},
}

// CLIUpdate is where an installed agent command line stands against its
// latest version.
type CLIUpdate struct {
	Identifier       string `json:"identifier"`
	DisplayName      string `json:"displayName"`
	InstalledVersion string `json:"installedVersion"`
	// LatestVersion is empty when it could not be read.
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	// UpdateCommand is what updates it, shown and run on request.
	UpdateCommand string `json:"updateCommand"`
}

// UpdateTerminals starts the terminal an update runs in, outside any task.
type UpdateTerminals interface {
	StartUpdate(terminalID string, title string, command []string, environment map[string]string) error
}

// cliUpdateDependencies are what the updates need from outside.
type cliUpdateDependencies struct {
	mutex     sync.Mutex
	terminals UpdateTerminals
	// claudeAccount returns the configuration folder of the default Claude
	// account, empty for the one Claude Code uses on its own; nil for none.
	claudeAccount func() string
}

// UseClaudeAccount makes the updates of Claude Code follow the channel of the
// default Claude account, whose folder is asked for each time.
//
//wails:ignore
func (service *Service) UseClaudeAccount(directory func() string) {
	service.updates.mutex.Lock()
	defer service.updates.mutex.Unlock()
	service.updates.claudeAccount = directory
}

// claudeAccountDirectory returns the configuration folder of the default
// Claude account; empty for the one Claude Code uses on its own.
func (service *Service) claudeAccountDirectory() string {
	service.updates.mutex.Lock()
	claudeAccount := service.updates.claudeAccount
	service.updates.mutex.Unlock()
	if claudeAccount == nil {
		return ""
	}
	return claudeAccount()
}

// updateEnvironment makes Claude Code update on the channel of the default
// Claude account; nil for the other agents.
func (service *Service) updateEnvironment(identifier string) map[string]string {
	if identifier != claudeCodeIdentifier {
		return nil
	}
	directory := service.claudeAccountDirectory()
	if directory == "" {
		return nil
	}
	return map[string]string{claudeDirectoryVariable: directory}
}

// UseUpdateTerminals gives the service the terminals updates run in.
//
//wails:ignore
func (service *Service) UseUpdateTerminals(terminals UpdateTerminals) {
	service.updates.mutex.Lock()
	defer service.updates.mutex.Unlock()
	service.updates.terminals = terminals
}

// CLIUpdates reads, for each installed agent whose updates are known, its
// version and the latest one. An agent whose version cannot be read, or that
// the user turned off, is left out.
func (service *Service) CLIUpdates() []CLIUpdate {
	home, _ := os.UserHomeDir()
	claudeDirectory := service.claudeAccountDirectory()
	if claudeDirectory == "" {
		claudeDirectory = ownClaudeDirectory(home)
	}
	updates := []CLIUpdate{}
	for _, available := range service.Providers() {
		source, known := cliUpdateSources[available.Identifier]
		if !known || !available.Installed || available.Disabled || available.Source != SourceBuiltIn {
			continue
		}
		installed := installedVersion(available.ExecutablePath)
		if installed == "" {
			continue
		}
		latest := ""
		if source.remoteLatest != nil {
			latest = source.remoteLatest(claudeDirectory)
		}
		// The note of the command line stands in when the network does not
		// answer; it may lag behind, never run ahead.
		if source.localLatest != nil {
			if noted := source.localLatest(home); latest == "" || compareVersions(noted, latest) > 0 {
				latest = noted
			}
		}
		updates = append(updates, CLIUpdate{
			Identifier:       available.Identifier,
			DisplayName:      available.DisplayName,
			InstalledVersion: installed,
			LatestVersion:    latest,
			UpdateAvailable:  latest != "" && compareVersions(latest, installed) > 0,
			UpdateCommand:    strings.Join(source.updateCommand(available.ExecutablePath), " "),
		})
	}
	return updates
}

// UpdateCLI runs the update command of an agent in a new terminal, whose
// output the user follows.
func (service *Service) UpdateCLI(identifier string, terminalID string) error {
	source, known := cliUpdateSources[identifier]
	if !known {
		return failures.New(failures.KindInvalidInput, "Overdrive does not know how to update "+identifier)
	}
	provider, err := service.registry.Find(identifier)
	if err != nil {
		return err
	}
	descriptor := provider.Descriptor()
	executable, err := executablelookup.Find(descriptor.Executable)
	if err != nil {
		return failures.New(failures.KindExecutableMissing, descriptor.DisplayName+" is not installed on this computer")
	}
	service.updates.mutex.Lock()
	terminals := service.updates.terminals
	service.updates.mutex.Unlock()
	if terminals == nil {
		return failures.New(failures.KindConflict, "updates cannot run yet")
	}
	return terminals.StartUpdate(terminalID, fmt.Sprintf(cliUpdateTerminalTitle, descriptor.DisplayName), source.updateCommand(executable), service.updateEnvironment(identifier))
}

// installedVersion runs the command line with --version and reads the
// version it prints; empty when it prints none.
func installedVersion(executable string) string {
	ctx, cancel := context.WithTimeout(context.Background(), versionCommandTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "--version")
	process.HideConsoleWindow(command)
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return versionPattern.FindString(string(output))
}

// claudeCodeRemoteLatest asks the npm registry for the version Claude Code
// updates to on the channel the user chose, latest unless set to stable.
// The changelog Claude Code keeps can lag behind by days.
func claudeCodeRemoteLatest(claudeDirectory string) string {
	tag := "latest"
	if claudeCodeChannel(claudeDirectory) == "stable" {
		tag = "stable"
	}
	return registryTag(claudeCodePackage, tag)
}

// ownClaudeDirectory is the configuration folder Claude Code uses on its
// own: CLAUDE_CONFIG_DIR, or ~/.claude.
func ownClaudeDirectory(home string) string {
	if directory := os.Getenv(claudeDirectoryVariable); directory != "" {
		return directory
	}
	return filepath.Join(home, ".claude")
}

// claudeCodeChannel reads the update channel in the settings of Claude Code,
// in the configuration folder given; empty when none is set.
func claudeCodeChannel(claudeDirectory string) string {
	content, err := os.ReadFile(filepath.Join(claudeDirectory, "settings.json"))
	if err != nil {
		return ""
	}
	var settings struct {
		AutoUpdatesChannel string `json:"autoUpdatesChannel"`
	}
	if json.Unmarshal(content, &settings) != nil {
		return ""
	}
	return settings.AutoUpdatesChannel
}

// registryTag reads the version a release tag of an npm package names;
// empty when the registry does not answer.
func registryTag(packageName string, tag string) string {
	ctx, cancel := context.WithTimeout(context.Background(), registryTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, registryAddress+"/-/package/"+packageName+"/dist-tags", nil)
	if err != nil {
		return ""
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return ""
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return ""
	}
	var tags map[string]string
	if json.NewDecoder(response.Body).Decode(&tags) != nil {
		return ""
	}
	return versionPattern.FindString(tags[tag])
}

// githubLatestRelease reads the version of the latest release of a GitHub
// repository; empty when GitHub does not answer.
func githubLatestRelease(repository string) string {
	ctx, cancel := context.WithTimeout(context.Background(), registryTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, githubAddress+"/repos/"+repository+"/releases/latest", nil)
	if err != nil {
		return ""
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return ""
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return ""
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if json.NewDecoder(response.Body).Decode(&release) != nil {
		return ""
	}
	return versionPattern.FindString(release.TagName)
}

// claudeCodeLatest reads the newest version in the changelog Claude Code
// keeps: it may lag behind a release, never run ahead of one.
func claudeCodeLatest(home string) string {
	content, err := os.ReadFile(filepath.Join(home, ".claude", "cache", "changelog.md"))
	if err != nil {
		return ""
	}
	return latestChangelogVersion(string(content))
}

// latestChangelogVersion is the version of the first "## " title of a
// changelog.
func latestChangelogVersion(changelog string) string {
	for _, line := range strings.Split(changelog, "\n") {
		if title, isTitle := strings.CutPrefix(strings.TrimSpace(line), "## "); isTitle {
			return versionPattern.FindString(title)
		}
	}
	return ""
}

// codexLatest reads the latest version Codex noted when it last checked.
func codexLatest(home string) string {
	content, err := os.ReadFile(filepath.Join(home, ".codex", "version.json"))
	if err != nil {
		return ""
	}
	var noted struct {
		LatestVersion string `json:"latest_version"`
	}
	if json.Unmarshal(content, &noted) != nil {
		return ""
	}
	return versionPattern.FindString(noted.LatestVersion)
}

// codexUpdateCommand updates Codex through the package manager that
// installed it: Homebrew, or npm otherwise.
func codexUpdateCommand(executable string) []string {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		resolved = executable
	}
	if strings.Contains(resolved, "/Cellar/") || strings.Contains(resolved, "/Caskroom/") {
		return []string{"brew", "upgrade", "codex"}
	}
	return []string{"npm", "install", "--global", "@openai/codex@latest"}
}

// compareVersions compares two versions such as 2.1.348 part by part:
// negative, zero or positive as first is older, the same or newer.
func compareVersions(first string, second string) int {
	firstParts, secondParts := strings.Split(first, "."), strings.Split(second, ".")
	for position := 0; position < len(firstParts) || position < len(secondParts); position++ {
		difference := versionPart(firstParts, position) - versionPart(secondParts, position)
		if difference != 0 {
			return difference
		}
	}
	return 0
}

func versionPart(parts []string, position int) int {
	if position >= len(parts) {
		return 0
	}
	number, _ := strconv.Atoi(parts[position])
	return number
}
