package contexts

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// ContextDirectory is the directory of the worktree holding the files
// overdrive writes for the agent. It is excluded from git.
const ContextDirectory = ".overdrive"

const contextFileName = "context.md"

// RenderRequest holds what the context of a task is made of.
type RenderRequest struct {
	TaskTitle   string
	Branch      string
	BaseBranch  string
	Profile     *domain.ContextProfile
	TaskContext domain.TaskContext
}

// Render returns the Markdown context given to the agent, or an empty string
// when there is nothing to say beyond the task title.
func Render(request RenderRequest) string {
	var sections []string
	if request.Profile != nil && strings.TrimSpace(request.Profile.Instructions) != "" {
		sections = append(sections, "## Instructions\n\n"+strings.TrimSpace(request.Profile.Instructions))
	}
	if issue := strings.TrimSpace(request.TaskContext.IssueDescription); issue != "" {
		sections = append(sections, "## Issue\n\n"+issue)
	}
	if notes := strings.TrimSpace(request.TaskContext.Notes); notes != "" {
		sections = append(sections, "## Notes\n\n"+notes)
	}
	files := pinnedFiles(request)
	if len(files) > 0 {
		lines := make([]string, len(files))
		for index, file := range files {
			lines[index] = "- `" + file + "`"
		}
		sections = append(sections, "## Files to read first\n\n"+strings.Join(lines, "\n"))
	}
	if len(sections) == 0 {
		return ""
	}

	header := fmt.Sprintf("# Task: %s\n\nYou work on branch `%s`, created from `%s`, in a dedicated git worktree.",
		request.TaskTitle, request.Branch, request.BaseBranch)
	return header + "\n\n" + strings.Join(sections, "\n\n") + "\n"
}

// Write renders the context into the worktree and returns the path of the
// file, or an empty path when the task has no context.
func Write(worktreePath string, request RenderRequest) (string, error) {
	content := Render(request)
	path := filepath.Join(worktreePath, ContextDirectory, contextFileName)
	if content == "" {
		_ = os.Remove(path)
		return "", nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("creating the context directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("writing the task context: %w", err)
	}
	return path, nil
}

func pinnedFiles(request RenderRequest) []string {
	seen := map[string]bool{}
	files := []string{}
	add := func(candidates []string) {
		for _, file := range candidates {
			file = strings.TrimSpace(file)
			if file != "" && !seen[file] {
				seen[file] = true
				files = append(files, file)
			}
		}
	}
	if request.Profile != nil {
		add(request.Profile.Files)
	}
	add(request.TaskContext.PinnedFiles)
	return files
}
