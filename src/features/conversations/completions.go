package conversations

import (
	"bufio"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// maximumFiles bounds the files a worktree offers to mention.
const maximumFiles = 20000

// fileListLifetime is how long a worktree's file list is reused.
const fileListLifetime = 15 * time.Second

// Command is a slash command an agent accepts.
type Command struct {
	// Name is the command without its slash, such as "compact" or "frontend:review".
	Name        string `json:"name"`
	Description string `json:"description"`
	// Source tells where the command comes from: "builtin", "project",
	// "personal", "plugin", or "skill".
	Source string `json:"source"`
	// Argument hints what follows the command, empty when nothing does.
	Argument string `json:"argument"`
	// Interactive tells that the command, sent without an argument, opens a
	// screen of the agent in its terminal, such as a picker, rather than
	// writing an answer in the conversation. The chat shows the pickers of
	// /resume and /rewind itself, so they are not.
	Interactive bool `json:"interactive,omitempty"`
}

type cachedFiles struct {
	files  []string
	readAt time.Time
}

// Files returns the files and folders of a task's worktree, relative to it
// with forward slashes, folders ending with one. Files git ignores are among
// them, such as a local configuration, but not the folders it ignores whole,
// such as dependencies.
func (service *Service) Files(taskID string) ([]string, error) {
	worktree, err := service.worktrees.WorktreePath(taskID)
	if err != nil {
		return nil, err
	}
	if worktree == "" {
		return []string{}, nil
	}
	service.mutex.Lock()
	cached, found := service.files[worktree]
	service.mutex.Unlock()
	if found && time.Since(cached.readAt) < fileListLifetime {
		return cached.files, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	runner := gitcommand.NewRunner(worktree)
	output, err := runner.Run(ctx,
		"-c", "core.quotePath=false", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not list the files of the worktree", err)
	}
	paths := strings.Split(output, "\x00")
	ignored, err := runner.Run(ctx,
		"-c", "core.quotePath=false", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not list the ignored files of the worktree", err)
	}
	for _, path := range strings.Split(ignored, "\x00") {
		if !strings.HasSuffix(path, "/") {
			paths = append(paths, path)
		}
	}
	files := withFolders(paths)
	service.mutex.Lock()
	service.files[worktree] = cachedFiles{files: files, readAt: time.Now()}
	service.mutex.Unlock()
	return files, nil
}

// withFolders adds the folders of the files, then sorts and bounds them.
func withFolders(paths []string) []string {
	seen := map[string]bool{}
	entries := []string{}
	add := func(entry string) {
		if entry != "" && !seen[entry] {
			seen[entry] = true
			entries = append(entries, entry)
		}
	}
	for _, path := range paths {
		if path == "" {
			continue
		}
		for index := strings.Index(path, "/"); index >= 0; {
			add(path[:index+1])
			next := strings.Index(path[index+1:], "/")
			if next < 0 {
				break
			}
			index += next + 1
		}
		add(path)
	}
	sort.Strings(entries)
	if len(entries) > maximumFiles {
		entries = entries[:maximumFiles]
	}
	return entries
}

// maximumFolderEntries bounds the entries a folder offers to mention.
const maximumFolderEntries = 5000

// FolderEntries returns the files and folders of a folder, for mentioning
// a file outside the worktree: the folder is written as in the message,
// relative to the worktree as in "../", from the home folder as in "~/", or
// absolute, with forward slashes. Folders end with a slash. A folder that
// does not exist, as one being typed, has no entries.
func (service *Service) FolderEntries(taskID string, folder string) ([]string, error) {
	worktree, err := service.worktrees.WorktreePath(taskID)
	if err != nil {
		return nil, err
	}
	path := service.resolveFolder(worktree, folder)
	if path == "" {
		return []string{}, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return []string{}, nil
	}
	names := []string{}
	for _, entry := range entries {
		name := entry.Name()
		isFolder := entry.IsDir()
		if entry.Type()&fs.ModeSymlink != 0 {
			if information, err := os.Stat(filepath.Join(path, name)); err == nil {
				isFolder = information.IsDir()
			}
		}
		if isFolder {
			name += "/"
		}
		names = append(names, name)
		if len(names) == maximumFolderEntries {
			break
		}
	}
	sort.Strings(names)
	return names, nil
}

// resolveFolder turns a folder written in a message into a path, empty when
// it is relative and there is no worktree to start from.
func (service *Service) resolveFolder(worktree string, folder string) string {
	native := filepath.FromSlash(folder)
	switch {
	case folder == "~" || strings.HasPrefix(folder, "~/"):
		if service.homeDirectory == "" {
			return ""
		}
		return filepath.Join(service.homeDirectory, filepath.FromSlash(strings.TrimPrefix(folder, "~")))
	case filepath.IsAbs(native) || strings.HasPrefix(folder, "/"):
		return native
	case worktree == "":
		return ""
	default:
		return filepath.Join(worktree, native)
	}
}

// Commands returns the slash commands the agent of a terminal accepts: its
// own, then the custom commands and skills of the project and of the user,
// then the other skills the agent says it has.
func (service *Service) Commands(taskID string, terminalID string, providerIdentifier string) ([]Command, error) {
	worktree, err := service.worktrees.WorktreePath(taskID)
	if err != nil {
		return nil, err
	}
	commands := append([]Command{}, builtinCommands[providerIdentifier]...)
	switch providerIdentifier {
	case "claude-code":
		if worktree != "" {
			commands = append(commands, markdownCommands(filepath.Join(worktree, ".claude", "commands"), "project")...)
			commands = append(commands, skills(filepath.Join(worktree, ".claude", "skills"))...)
		}
		if service.homeDirectory != "" {
			commands = append(commands, markdownCommands(filepath.Join(service.homeDirectory, ".claude", "commands"), "personal")...)
			commands = append(commands, skills(filepath.Join(service.homeDirectory, ".claude", "skills"))...)
			commands = append(commands, pluginCommands(filepath.Join(service.homeDirectory, ".claude"))...)
		}
		listed, err := service.listedSkills(taskID, terminalID)
		if err != nil {
			return nil, err
		}
		commands = append(commands, listed...)
	case "codex":
		if service.homeDirectory != "" {
			for _, prompt := range markdownCommands(filepath.Join(service.homeDirectory, ".codex", "prompts"), "personal") {
				if !strings.Contains(prompt.Name, ":") {
					prompt.Name = "prompts:" + prompt.Name
					commands = append(commands, prompt)
				}
			}
		}
	}
	return unique(commands), nil
}

// markdownCommands reads the commands of a folder of Markdown files; a
// subfolder becomes a prefix, as in "frontend:review".
func markdownCommands(folder string, source string) []Command {
	commands := []Command{}
	_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		relative, err := filepath.Rel(folder, path)
		if err != nil {
			return nil
		}
		name := strings.TrimSuffix(filepath.ToSlash(relative), filepath.Ext(relative))
		header := readHeader(path)
		commands = append(commands, Command{
			Name:        strings.ReplaceAll(name, "/", ":"),
			Description: header.description,
			Source:      source,
			Argument:    header.argument,
		})
		return nil
	})
	return commands
}

// skills reads the skills of a folder, one SKILL.md in each subfolder, which
// names the skill whatever its front matter says.
func skills(folder string) []Command {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}
	commands := []Command{}
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name(), "SKILL.md")
		if _, err := os.Stat(path); err != nil {
			continue
		}
		header := readHeader(path)
		commands = append(commands, Command{Name: entry.Name(), Description: header.description, Source: "skill", Argument: header.argument})
	}
	return commands
}

// pluginCommands reads the skills and commands of the Claude Code plugins
// the user enabled, prefixed with their plugin as in "superpowers:brainstorming".
// shortcut: only plugins enabled in the user's settings.json count, read the
// project's settings too if plugins enabled per project go missing.
func pluginCommands(configurationDirectory string) []Command {
	var installed struct {
		Plugins map[string][]struct {
			InstallPath string `json:"installPath"`
		} `json:"plugins"`
	}
	var settings struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"`
	}
	if !readJSON(filepath.Join(configurationDirectory, "plugins", "installed_plugins.json"), &installed) ||
		!readJSON(filepath.Join(configurationDirectory, "settings.json"), &settings) {
		return nil
	}
	commands := []Command{}
	for key, installations := range installed.Plugins {
		if !settings.EnabledPlugins[key] || len(installations) == 0 {
			continue
		}
		plugin, _, _ := strings.Cut(key, "@")
		folder := installations[0].InstallPath
		found := append(skills(filepath.Join(folder, "skills")), markdownCommands(filepath.Join(folder, "commands"), "plugin")...)
		for _, command := range found {
			command.Name = plugin + ":" + command.Name
			commands = append(commands, command)
		}
	}
	return commands
}

// readJSON decodes a JSON file, and tells whether it could.
func readJSON(path string, value any) bool {
	content, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(content, value) == nil
}

type markdownHeader struct {
	description string
	argument    string
}

// readHeader reads the front matter of a command or skill, and takes the
// first line of text as its description when it has none.
func readHeader(path string) markdownHeader {
	file, err := os.Open(path)
	if err != nil {
		return markdownHeader{}
	}
	defer func() { _ = file.Close() }()
	header := markdownHeader{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	inFrontMatter := false
	for line := 0; scanner.Scan() && line < 200; line++ {
		text := strings.TrimSpace(scanner.Text())
		if line == 0 && text == "---" {
			inFrontMatter = true
			continue
		}
		if inFrontMatter {
			if text == "---" {
				inFrontMatter = false
				continue
			}
			key, value, found := strings.Cut(text, ":")
			if !found {
				continue
			}
			value = strings.Trim(strings.TrimSpace(value), `"'`)
			switch strings.TrimSpace(key) {
			case "description":
				header.description = value
			case "argument-hint":
				header.argument = value
			}
			continue
		}
		if header.description == "" && text != "" {
			header.description = firstLine(strings.TrimLeft(text, "# "))
		}
		if header.description != "" {
			break
		}
	}
	header.description = firstLine(header.description)
	return header
}

// unique keeps the first command of each name: the agent's own, then the
// project's before the user's.
func unique(commands []Command) []Command {
	seen := map[string]bool{}
	kept := []Command{}
	for _, command := range commands {
		if command.Name == "" || seen[command.Name] {
			continue
		}
		seen[command.Name] = true
		kept = append(kept, command)
	}
	return kept
}

// builtinCommands are the commands each agent understands without any
// setup, the most used ones.
var builtinCommands = map[string][]Command{
	"claude-code": {
		{Name: "add-dir", Description: "Add a working directory", Source: "builtin", Argument: "path"},
		{Name: "agents", Description: "Manage subagents", Source: "builtin", Interactive: true},
		{Name: "clear", Description: "Clear the conversation and start afresh", Source: "builtin"},
		{Name: "compact", Description: "Summarize the conversation to free context", Source: "builtin", Argument: "instructions"},
		{Name: "config", Description: "Open the settings", Source: "builtin", Interactive: true},
		{Name: "context", Description: "Show how the context is used", Source: "builtin"},
		{Name: "cost", Description: "Show the cost of the session", Source: "builtin"},
		{Name: "doctor", Description: "Check the installation", Source: "builtin", Interactive: true},
		{Name: "effort", Description: "Set the reasoning effort", Source: "builtin", Interactive: true, Argument: "low|medium|high|xhigh|max"},
		{Name: "export", Description: "Export the conversation", Source: "builtin", Interactive: true},
		{Name: "help", Description: "Show the commands", Source: "builtin", Interactive: true},
		{Name: "hooks", Description: "Manage hooks", Source: "builtin", Interactive: true},
		{Name: "init", Description: "Write a CLAUDE.md for the project", Source: "builtin"},
		{Name: "mcp", Description: "Manage MCP servers", Source: "builtin", Interactive: true},
		{Name: "memory", Description: "Edit the memory files", Source: "builtin", Interactive: true},
		{Name: "model", Description: "Switch the model", Source: "builtin", Interactive: true, Argument: "model"},
		{Name: "permissions", Description: "Manage the permissions", Source: "builtin", Interactive: true},
		{Name: "plugin", Description: "Manage plugins", Source: "builtin", Interactive: true},
		{Name: "resume", Description: "Resume another conversation", Source: "builtin"},
		{Name: "review", Description: "Review a pull request", Source: "builtin"},
		{Name: "rewind", Description: "Go back to an earlier point", Source: "builtin"},
		{Name: "security-review", Description: "Review the pending changes for security", Source: "builtin"},
		{Name: "status", Description: "Show the version, model and account", Source: "builtin", Interactive: true},
		{Name: "usage", Description: "Show the plan usage", Source: "builtin", Interactive: true},
	},
	"codex": {
		{Name: "approvals", Description: "Choose what runs without asking", Source: "builtin", Interactive: true},
		{Name: "compact", Description: "Summarize the conversation to free context", Source: "builtin"},
		{Name: "diff", Description: "Show the changes, untracked files included", Source: "builtin"},
		{Name: "init", Description: "Write an AGENTS.md for the project", Source: "builtin"},
		{Name: "mcp", Description: "List the MCP tools", Source: "builtin"},
		{Name: "mention", Description: "Mention a file", Source: "builtin", Interactive: true},
		{Name: "model", Description: "Choose the model and its reasoning effort", Source: "builtin", Interactive: true},
		{Name: "new", Description: "Start a new conversation", Source: "builtin"},
		{Name: "review", Description: "Review the current changes", Source: "builtin"},
		{Name: "status", Description: "Show the session configuration and usage", Source: "builtin"},
	},
}
