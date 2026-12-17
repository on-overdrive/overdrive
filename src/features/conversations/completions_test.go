package conversations

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

type fakeWorktrees map[string]string

func (worktrees fakeWorktrees) WorktreePath(taskID string) (string, error) {
	return worktrees[taskID], nil
}

func write(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFilesListsTheWorktreeWithItsFolders(t *testing.T) {
	worktree := t.TempDir()
	if output, err := exec.Command("git", "-C", worktree, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, output)
	}
	write(t, filepath.Join(worktree, ".gitignore"), "build/\napplication-local.yaml\n")
	write(t, filepath.Join(worktree, "src", "app", "main.go"), "package main")
	write(t, filepath.Join(worktree, "src", "app", "application-local.yaml"), "ignored, but listed")
	write(t, filepath.Join(worktree, "my notes.md"), "notes")
	write(t, filepath.Join(worktree, "build", "out.bin"), "ignored")

	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{"task": worktree}, nil)
	files, err := service.Files("task")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{".gitignore", "my notes.md", "src/", "src/app/", "src/app/application-local.yaml", "src/app/main.go"}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("files = %q, want %q", files, want)
	}
}

func TestCommandsOfClaudeCode(t *testing.T) {
	worktree, home := t.TempDir(), t.TempDir()
	write(t, filepath.Join(worktree, ".claude", "commands", "frontend", "review.md"),
		"---\ndescription: Review the frontend\nargument-hint: [file]\n---\nReview $ARGUMENTS")
	write(t, filepath.Join(worktree, ".claude", "commands", "ship.md"), "# Ship the branch\n\nPush it.")
	write(t, filepath.Join(home, ".claude", "commands", "ship.md"), "Personal ship, hidden by the project's")
	write(t, filepath.Join(home, ".claude", "skills", "voiden", "SKILL.md"),
		"---\nname: voiden\ndescription: \"Edit .void files\"\n---\n# Voiden")
	write(t, filepath.Join(home, ".claude", "skills", "empty", "README.md"), "not a skill")

	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{"task": worktree}, nil)
	service.homeDirectory = home
	commands, err := service.Commands("task", "task:agent", "claude-code")
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Command{}
	for _, command := range commands {
		byName[command.Name] = command
	}
	if byName["compact"].Source != "builtin" {
		t.Fatalf("missing built-in compact: %+v", commands)
	}
	if got := byName["frontend:review"]; got != (Command{Name: "frontend:review", Description: "Review the frontend", Source: "project", Argument: "[file]"}) {
		t.Fatalf("frontend:review = %+v", got)
	}
	if got := byName["ship"]; got.Source != "project" || got.Description != "Ship the branch" {
		t.Fatalf("ship = %+v", got)
	}
	if got := byName["voiden"]; got.Source != "skill" || got.Description != "Edit .void files" {
		t.Fatalf("voiden = %+v", got)
	}
	if _, found := byName["empty"]; found {
		t.Fatal("a folder without SKILL.md is no skill")
	}
}

func TestCommandsOfCodexIncludeItsPrompts(t *testing.T) {
	home := t.TempDir()
	write(t, filepath.Join(home, ".codex", "prompts", "draftpr.md"), "Draft a pull request")
	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	service.homeDirectory = home
	commands, err := service.Commands("task", "task:agent", "codex")
	if err != nil {
		t.Fatal(err)
	}
	last := commands[len(commands)-1]
	if last.Name != "prompts:draftpr" || last.Description != "Draft a pull request" {
		t.Fatalf("last = %+v", last)
	}
}

func TestFolderEntriesReachOutsideTheWorktree(t *testing.T) {
	parent, home := t.TempDir(), t.TempDir()
	worktree := filepath.Join(parent, "project")
	write(t, filepath.Join(worktree, "main.go"), "package main")
	write(t, filepath.Join(parent, "shared", "notes.md"), "notes")
	write(t, filepath.Join(parent, "readme.txt"), "read me")
	write(t, filepath.Join(home, "documents", "plan.md"), "plan")

	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{"task": worktree}, nil)
	service.homeDirectory = home
	for _, test := range []struct {
		folder string
		want   []string
	}{
		{"../", []string{"project/", "readme.txt", "shared/"}},
		{"../shared/", []string{"notes.md"}},
		{"~/", []string{"documents/"}},
		{"~/documents/", []string{"plan.md"}},
		{filepath.ToSlash(parent) + "/shared/", []string{"notes.md"}},
		{"../missing/", []string{}},
	} {
		entries, err := service.FolderEntries("task", test.folder)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(entries, test.want) {
			t.Errorf("%s: entries = %q, want %q", test.folder, entries, test.want)
		}
	}

	withoutWorktree := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	if entries, _ := withoutWorktree.FolderEntries("task", "../"); len(entries) != 0 {
		t.Fatalf("a relative folder was read without a worktree: %q", entries)
	}
}

func TestCommandsOfClaudeCodeIncludeTheEnabledPlugins(t *testing.T) {
	home := t.TempDir()
	enabled, disabled := filepath.Join(home, "cache", "superpowers"), filepath.Join(home, "cache", "old")
	installed, _ := json.Marshal(map[string]any{"plugins": map[string]any{
		"superpowers@official": []map[string]string{{"installPath": enabled}},
		"old@official":         []map[string]string{{"installPath": disabled}},
	}})
	write(t, filepath.Join(home, ".claude", "plugins", "installed_plugins.json"), string(installed))
	write(t, filepath.Join(home, ".claude", "settings.json"),
		`{"enabledPlugins": {"superpowers@official": true, "old@official": false}}`)
	write(t, filepath.Join(enabled, "skills", "brainstorming", "SKILL.md"),
		"---\nname: brainstorming\ndescription: Explore ideas\nargument-hint: topic\n---\n")
	write(t, filepath.Join(enabled, "commands", "plan.md"), "Write a plan")
	write(t, filepath.Join(disabled, "skills", "hidden", "SKILL.md"), "---\nname: hidden\n---\n")

	service := NewService(fakeSessions{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	service.homeDirectory = home
	commands, err := service.Commands("task", "task:agent", "claude-code")
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Command{}
	for _, command := range commands {
		byName[command.Name] = command
	}
	if got := byName["superpowers:brainstorming"]; got != (Command{Name: "superpowers:brainstorming", Description: "Explore ideas", Source: "skill", Argument: "topic"}) {
		t.Fatalf("superpowers:brainstorming = %+v", got)
	}
	if got := byName["superpowers:plan"]; got.Source != "plugin" || got.Description != "Write a plan" {
		t.Fatalf("superpowers:plan = %+v", got)
	}
	if _, found := byName["old:hidden"]; found {
		t.Fatalf("a disabled plugin is listed: %+v", commands)
	}
}
