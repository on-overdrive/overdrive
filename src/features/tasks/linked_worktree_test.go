package tasks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// A sandbox opens the folder its agent starts in, wherever it is: a worktree
// another agent replaced by a link would open what the link leads to. A link
// where no agent writes is the user's, such as one left for a project moved.
func TestAnAgentDoesNotStartInAWorktreeAnotherOneMadeALink(t *testing.T) {
	for name, exposed := range map[string]bool{"a link an agent may have left": true, "a link of the user": false} {
		t.Run(name, func(t *testing.T) {
			environment := newTestEnvironment(t, domain.ProjectConfiguration{})
			task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Linked", ProviderIdentifier: "claude-code"})
			if err != nil {
				t.Fatal(err)
			}
			agent := domain.AgentTerminalID(task.ID)
			waitFor(t, func() bool { return environment.terminals.IsRunning(agent) })
			_ = environment.terminals.Close(agent)
			environment.orchestrator.ObserveExit(agent, task.ID, 0)
			worktree := filepath.Join(environment.worktrees.directory, "task")
			if err := os.Symlink(t.TempDir(), worktree); err != nil {
				t.Skip("no links here:", err)
			}
			gitcommand.Protect(&gitcommand.Protection{
				Folder: t.TempDir(), Applies: func(string) bool { return true },
				Exposed: func(path string) bool { return exposed && strings.HasPrefix(path, environment.worktrees.directory) },
			})
			t.Cleanup(func() { gitcommand.Protect(nil) })

			err = environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, TerminalID: agent})
			if started := environment.terminals.IsRunning(agent); started == exposed {
				t.Errorf("started = %t", started)
			}
			if exposed && (err == nil || !strings.Contains(err.Error(), worktree)) {
				t.Errorf("error = %v, want %s named", err, worktree)
			}
			if !exposed && err != nil {
				t.Errorf("error = %v", err)
			}
		})
	}
}
