// Package claudecode adapts the Claude Code command line interface.
package claudecode

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// Identifier names Claude Code among the agents.
const Identifier = identifier

const (
	identifier = "claude-code"
	executable = "claude"
	// autoCompactVariable sets the share of the context, in percent, at which
	// Claude Code compacts the conversation.
	autoCompactVariable = "CLAUDE_AUTOCOMPACT_PCT_OVERRIDE"
	// configurationVariable points Claude Code to the configuration folder of
	// a Claude account.
	configurationVariable = "CLAUDE_CONFIG_DIR"
)

// Provider launches Claude Code. The session identifier is chosen up front
// with --session-id, hooks are declared through --settings and the task
// context is appended to the system prompt.
type Provider struct {
	// projectsDirectory holds the transcripts of Claude Code, one folder per
	// working directory and one file per session.
	projectsDirectory string
	// sessionsDirectory holds one file per running Claude Code process.
	sessionsDirectory string
	// system is the one Claude Code runs on, as Go names it.
	system string
	// gitCopiesFolder keeps the copies of Git the sandboxes use.
	gitCopiesFolder string
	mutex           sync.Mutex
	// accounts returns the configuration folders of the Claude accounts,
	// whose transcripts and processes are looked for too; nil for none.
	accounts func() []string
	// defaultAccount returns the configuration folder of the default Claude
	// account, empty for the one Claude Code uses on its own; nil for none.
	defaultAccount func() string
}

// UseAccounts makes the provider look for transcripts and processes in the
// configuration folders of every Claude account, besides the default one.
func (provider *Provider) UseAccounts(directories func() []string) {
	provider.mutex.Lock()
	defer provider.mutex.Unlock()
	provider.accounts = directories
}

// UseDefaultAccount makes the provider open the configuration files of the
// default Claude account, whose folder is asked for each time.
func (provider *Provider) UseDefaultAccount(directory func() string) {
	provider.mutex.Lock()
	defer provider.mutex.Unlock()
	provider.defaultAccount = directory
}

// defaultAccountDirectory returns the configuration folder of the default
// Claude account.
func (provider *Provider) defaultAccountDirectory() string {
	return cmp.Or(provider.addedDefaultAccount(), ConfigurationDirectory())
}

// addedDefaultAccount returns the folder of the default account when the user
// added it, empty for the one Claude Code uses on its own.
func (provider *Provider) addedDefaultAccount() string {
	provider.mutex.Lock()
	defaultAccount := provider.defaultAccount
	provider.mutex.Unlock()
	if defaultAccount == nil {
		return ""
	}
	return defaultAccount()
}

// folders returns a folder of each Claude account, such as its "projects",
// the default account first.
func (provider *Provider) folders(defaultFolder string, name string) []string {
	provider.mutex.Lock()
	accounts := provider.accounts
	provider.mutex.Unlock()
	folders := []string{defaultFolder}
	if accounts == nil {
		return folders
	}
	for _, directory := range accounts() {
		if folder := filepath.Join(directory, name); folder != defaultFolder {
			folders = append(folders, folder)
		}
	}
	return folders
}

// New returns the Claude Code provider reading transcripts from the Claude
// Code configuration folder.
func New() *Provider {
	return &Provider{
		projectsDirectory: ProjectsDirectory(),
		sessionsDirectory: filepath.Join(ConfigurationDirectory(), "sessions"),
		system:            runtime.GOOS,
	}
}

// ProjectsDirectory is where Claude Code keeps its transcripts: one folder
// per working directory, one file per session.
func ProjectsDirectory() string {
	return filepath.Join(ConfigurationDirectory(), "projects")
}

// hasTranscript reports whether Claude Code saved the session. It saves a
// session only once it receives a first message, so an agent closed before
// that has nothing to resume.
func (provider *Provider) hasTranscript(sessionIdentifier string) bool {
	return provider.Transcript(sessionIdentifier) != ""
}

// Transcript returns the file Claude Code records a session in, in the
// folder of whichever Claude account ran it. Should two hold it, the one
// written last tells.
func (provider *Provider) Transcript(sessionIdentifier string) string {
	if sessionIdentifier == "" {
		return ""
	}
	latest, latestTime := "", time.Time{}
	for _, projects := range provider.folders(provider.projectsDirectory, "projects") {
		matches, err := filepath.Glob(filepath.Join(projects, "*", sessionIdentifier+".jsonl"))
		if err != nil {
			continue
		}
		for _, match := range matches {
			information, err := os.Stat(match)
			if err != nil {
				continue
			}
			if latest == "" || information.ModTime().After(latestTime) {
				latest, latestTime = match, information.ModTime()
			}
		}
	}
	return latest
}

// Descriptor describes Claude Code.
func (provider *Provider) Descriptor() agents.Descriptor {
	return agents.Descriptor{
		Identifier:     identifier,
		DisplayName:    "Claude Code",
		Executable:     executable,
		SupportsResume: true,
		SupportsHooks:  true,
		SupportsPrompt: true,
		// --mcp-config declares stdio and HTTP servers, --disallowedTools
		// leaves a tool out.
		SupportsMCPServers:    true,
		SupportsMCPToolFilter: true,
		Source:                agents.SourceBuiltIn,
	}
}

// ReportsRequests tells that no request of the agent goes unnoticed: its permission hook tells of each one.
func (provider *Provider) ReportsRequests() bool {
	return true
}

// Launch starts a new Claude Code session with a known identifier.
func (provider *Provider) Launch(request agents.LaunchRequest) (agents.Launch, error) {
	request, confined := provider.confine(request)
	sessionIdentifier := domain.NewIdentifier()
	arguments := append([]string{executable, "--session-id", sessionIdentifier}, commonArguments(request, confined)...)
	return agents.Launch{Arguments: withPrompt(arguments, request.Prompt), SessionIdentifier: sessionIdentifier, Environment: confinedEnvironment(environment(request), confined), Confinement: confined}, nil
}

// withPrompt ends the arguments with the prompt, if any: after "--", so a
// variadic option does not swallow it and a prompt starting with a dash is
// not read as an option.
func withPrompt(arguments []string, prompt string) []string {
	if prompt == "" {
		return arguments
	}
	return append(arguments, "--", prompt)
}

// Resume continues an earlier Claude Code session, or the most recent one of
// the directory when the identifier is unknown. A session Claude Code never
// saved starts again as a new session.
func (provider *Provider) Resume(request agents.LaunchRequest, sessionIdentifier string) (agents.Launch, error) {
	if sessionIdentifier != "" && !provider.hasTranscript(sessionIdentifier) {
		return provider.Launch(request)
	}
	request, confined := provider.confine(request)
	if sessionIdentifier == "" {
		arguments := append([]string{executable, "--continue"}, commonArguments(request, confined)...)
		return agents.Launch{Arguments: withPrompt(arguments, request.Prompt), Environment: confinedEnvironment(environment(request), confined), Confinement: confined}, nil
	}
	arguments := append([]string{executable, "--resume", sessionIdentifier}, commonArguments(request, confined)...)
	return agents.Launch{Arguments: withPrompt(arguments, request.Prompt), SessionIdentifier: sessionIdentifier, Environment: confinedEnvironment(environment(request), confined), Confinement: confined}, nil
}

// environment tells Claude Code when to compact, when the user chose it, and
// the folder of the Claude account it runs with, other than the default one.
func environment(request agents.LaunchRequest) map[string]string {
	variables := map[string]string{}
	if request.AutoCompactPercentage > 0 {
		variables[autoCompactVariable] = strconv.Itoa(request.AutoCompactPercentage)
	}
	if request.AccountDirectory != "" {
		variables[configurationVariable] = request.AccountDirectory
	}
	if len(variables) == 0 {
		return nil
	}
	return variables
}

// DiscoverSession is never needed: the identifier is chosen at launch.
func (provider *Provider) DiscoverSession(context.Context, string, time.Time) (string, error) {
	return "", agents.ErrSessionUnknown
}

func commonArguments(request agents.LaunchRequest, confined *confinement.Confinement) []string {
	arguments := []string{}
	if len(request.MCPServers) > 0 {
		arguments = append(arguments, "--mcp-config", mcpConfiguration(request.MCPServers))
	}
	if tools := disallowedTools(request.MCPServers); tools != "" {
		// One value, comma separated: the option is variadic and would swallow
		// the arguments after it.
		arguments = append(arguments, "--disallowedTools", tools)
	}
	if request.HookExecutable != "" || request.Sandbox != nil {
		arguments = append(arguments, "--settings", launchSettings(request))
	}
	if instructions := instructionsOf(request, confined); instructions != "" {
		arguments = append(arguments, "--append-system-prompt", instructions)
	}
	return append(arguments, request.ExtraArguments...)
}

// instructionsOf is the context of the task, with the way out of the sandbox
// for an agent that works in one, and the folders it cannot write for being
// links.
func instructionsOf(request agents.LaunchRequest, confined *confinement.Confinement) string {
	added := ""
	if request.Sandbox != nil {
		_, linked := withoutLinks(writableFolders(*request.Sandbox))
		added = sandboxInstructions + linkInstructions(linked, allowingLinkedFolder)
	} else if confined != nil {
		_, linked := withoutLinks(confined.CacheFolders)
		added = linkInstructions(linked, replacingLinkedFolder)
	}
	instructions := agents.ReadContext(request.ContextFile)
	if added == "" {
		return instructions
	}
	return strings.TrimLeft(strings.TrimRight(instructions, "\n")+"\n\n"+strings.TrimLeft(added, "\n"), "\n")
}

// questionTools match the tools that wait for the user.
const questionTools = "AskUserQuestion|ExitPlanMode"

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	// Timeout is in seconds; zero keeps the agent's default.
	Timeout int `json:"timeout,omitempty"`
}

type hookMatcher struct {
	// Matcher limits the hooks to some tools; empty means every one.
	Matcher string        `json:"matcher,omitempty"`
	Hooks   []hookCommand `json:"hooks"`
}

// answerHook waits for the user's answer from the chat.
func answerHook(hookExecutable string, event string) hookCommand {
	return hookCommand{Type: "command", Command: agents.HookShellCommand(hookExecutable, event), Timeout: agents.AnswerHookTimeout}
}

type statusLineSetting struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type permissionsSetting struct {
	Allow []string `json:"allow"`
}

type settingsDocument struct {
	Hooks       map[string][]hookMatcher `json:"hooks,omitempty"`
	StatusLine  *statusLineSetting       `json:"statusLine,omitempty"`
	Permissions *permissionsSetting      `json:"permissions,omitempty"`
	Sandbox     *sandboxSetting          `json:"sandbox,omitempty"`
}

// launchSettings are the settings Overdrive gives Claude Code at launch: its
// hooks, and its sandbox when the user asked for one.
func launchSettings(request agents.LaunchRequest) string {
	settings := settingsDocument{}
	if request.HookExecutable != "" {
		settings = hookSettings(request.HookExecutable, request.MCPServers)
	}
	if request.Sandbox != nil {
		settings.Sandbox = sandboxSettings(*request.Sandbox)
	}
	encoded, _ := json.Marshal(settings)
	return string(encoded)
}

// hookSettings declares the Claude Code hooks that report the state of the
// agent (a prompt was sent, a tool runs, input is needed, the turn ended)
// and the subagents it runs, and the status line command reporting context and plan usage. The status
// line command still shows the user's own status line. The tools of the MCP
// servers of Overdrive need no permission from Claude Code: Overdrive asks
// the user itself before they act.
func hookSettings(hookExecutable string, mcpServers []agents.MCPServer) settingsDocument {
	matcherFor := func(event string) []hookMatcher {
		return []hookMatcher{{Hooks: []hookCommand{{Type: "command", Command: agents.HookShellCommand(hookExecutable, event)}}}}
	}
	settings := settingsDocument{
		Hooks: map[string][]hookMatcher{
			"SessionStart":     matcherFor(agents.HookEventSessionStarted),
			"UserPromptSubmit": matcherFor(agents.HookEventPromptSubmitted),
			"PreToolUse": {
				matcherFor(agents.HookEventToolStarted)[0],
				{Matcher: "AskUserQuestion", Hooks: []hookCommand{answerHook(hookExecutable, agents.HookEventQuestion)}},
			},
			"Notification": matcherFor(agents.HookEventNeedsInput),
			"Stop":         matcherFor(agents.HookEventTurnCompleted),
			// Claude Code reports it instead of Stop when an error of the API,
			// such as a usage limit reached, ends the turn.
			"StopFailure":   matcherFor(agents.HookEventTurnFailed),
			"SubagentStart": matcherFor(agents.HookEventSubagentStarted),
			"SubagentStop":  matcherFor(agents.HookEventSubagentFinished),
			// Once a question is answered, the agent works again.
			"PostToolUse": {{Matcher: questionTools, Hooks: matcherFor(agents.HookEventToolFinished)[0].Hooks}},
			// The chat answers questions and permission requests when it shows
			// the agent; otherwise these hooks decide nothing and the terminal asks.
			"PermissionRequest": {{Hooks: []hookCommand{answerHook(hookExecutable, agents.HookEventPermission)}}},
		},
		StatusLine: &statusLineSetting{Type: "command", Command: agents.HookShellCommand(hookExecutable, agents.HookEventStatusLine)},
	}
	if len(mcpServers) > 0 {
		settings.Permissions = &permissionsSetting{}
		for _, server := range mcpServers {
			settings.Permissions.Allow = append(settings.Permissions.Allow, "mcp__"+server.Name)
		}
	}
	return settings
}

type mcpServerSetting struct {
	Type    string            `json:"type"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// disallowedTools lists the tools the servers leave out, as Claude Code names
// them: mcp__<server>__<tool>.
func disallowedTools(servers []agents.MCPServer) string {
	names := []string{}
	for _, server := range servers {
		for _, tool := range server.LeftOutTools {
			names = append(names, "mcp__"+server.Name+"__"+tool)
		}
	}
	return strings.Join(names, ",")
}

// mcpConfiguration declares the MCP servers in the format of --mcp-config,
// which adds them to the servers the user configured.
func mcpConfiguration(servers []agents.MCPServer) string {
	settings := map[string]mcpServerSetting{}
	for _, server := range servers {
		if server.Remote() {
			settings[server.Name] = mcpServerSetting{Type: "http", URL: server.URL, Headers: server.Headers}
			continue
		}
		arguments := server.Arguments
		if arguments == nil {
			arguments = []string{}
		}
		settings[server.Name] = mcpServerSetting{Type: "stdio", Command: server.Command, Args: arguments, Env: server.Environment}
	}
	encoded, _ := json.Marshal(map[string]any{"mcpServers": settings})
	return string(encoded)
}
