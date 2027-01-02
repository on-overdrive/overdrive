package app

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/notifications"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/gittest"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

func waitUntil(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestTaskLifecycle drives the wired services like the frontend does: add a
// project, create a task running a custom agent in a real terminal, report a
// hook, then delete the task and its worktree.
func TestTaskLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the agent is a Unix shell command")
	}
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	defer featureServices.shutdown()
	if err := featureServices.hookListener.Start(); err != nil {
		t.Fatal(err)
	}

	repository := gittest.NewRepository(t)
	gittest.WriteFile(t, repository, ".env", "TOKEN=1\n")
	gittest.WriteFile(t, repository, domain.ProjectConfigurationFileName, "worktree:\n  sharedFiles: [.env]\n")
	project, err := featureServices.Projects.Add(repository)
	if err != nil {
		t.Fatal(err)
	}

	err = featureServices.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
		Identifier:  "echo",
		DisplayName: "Echo",
		Command:     []string{"/bin/sh", "-c", `echo "agent started in $PWD"; sleep 30`},
	}})
	if err != nil {
		t.Fatal(err)
	}

	task, err := featureServices.Tasks.Create(tasks.CreateRequest{
		ProjectID:          project.ID,
		Title:              "Integration check",
		ProviderIdentifier: "echo",
		StartPoint:         tasks.StartPoint{Kind: "base"},
		Notes:              "Keep it short.",
	})
	if err != nil {
		t.Fatal(err)
	}

	agentTerminal := domain.AgentTerminalID(task.ID)
	waitUntil(t, "the agent output", func() bool {
		snapshot, err := featureServices.Terminals.Snapshot(agentTerminal)
		if err != nil {
			return false
		}
		output, _ := base64.StdEncoding.DecodeString(snapshot.Data)
		return strings.Contains(string(output), "agent started in")
	})

	listed, _ := featureServices.Tasks.List()
	created := listed[0]
	if created.Branch != "integration-check" || created.Status != domain.TaskStatusIdle {
		t.Fatalf("task = %+v", created)
	}
	if content, err := os.ReadFile(filepath.Join(created.WorktreePath, ".env")); err != nil || string(content) != "TOKEN=1\n" {
		t.Fatalf("the shared .env was not copied: %q, %v", content, err)
	}
	if context, err := os.ReadFile(filepath.Join(created.WorktreePath, ".overdrive", "context.md")); err != nil || !strings.Contains(string(context), "Keep it short.") {
		t.Fatalf("context file = %q, %v", context, err)
	}

	for name, value := range featureServices.hookListener.Environment(task.ID, domain.AgentTerminalID(task.ID)) {
		t.Setenv(name, value)
	}
	if _, err := notifications.SendHookReport("needsInput", nil); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the hook status", func() bool {
		listed, _ := featureServices.Tasks.List()
		return listed[0].Status == domain.TaskStatusWaitingForInput
	})

	statusLine := []byte(`{"model":{"display_name":"Opus"},"context_window":{"used_percentage":12,"context_window_size":200000},"rate_limits":{"five_hour":{"used_percentage":58,"resets_at":4102444800}}}`)
	if _, err := notifications.SendHookReport(notifications.HookEventStatusLine, statusLine); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the status line usage", func() bool {
		snapshot := featureServices.Usage.Current()
		return len(snapshot.Tasks) == 1 && snapshot.Account.FiveHour != nil && snapshot.Account.FiveHour.UsedPercentage == 58
	})

	if err := featureServices.Tasks.Stop(task.ID); err != nil {
		t.Fatal(err)
	}
	if err := featureServices.Tasks.Delete(tasks.DeleteRequest{TaskID: task.ID, DeleteBranch: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(created.WorktreePath); !os.IsNotExist(err) {
		t.Fatalf("the worktree still exists: %v", err)
	}
}

// TestDeleteAWorktreeWhoseAgentFailed deletes a task after its agent exited
// with an error, like a Claude Code session that could not resume.
func TestDeleteAWorktreeWhoseAgentFailed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the agent is a Unix shell command")
	}
	paths, err := applicationpaths.ResolveAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	featureServices, err := newServicesAt(paths, terminalhost.Local{})
	if err != nil {
		t.Fatal(err)
	}
	defer featureServices.shutdown()

	project, err := featureServices.Projects.Add(gittest.NewRepository(t))
	if err != nil {
		t.Fatal(err)
	}
	err = featureServices.Agents.SaveCustomAgents([]domain.CustomAgentDefinition{{
		Identifier: "failing", DisplayName: "Failing", Command: []string{"/bin/sh", "-c", "echo cannot resume; exit 1"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	task, err := featureServices.Tasks.Create(tasks.CreateRequest{
		ProjectID: project.ID, Title: "Failing agent", ProviderIdentifier: "failing", StartPoint: tasks.StartPoint{Kind: "base"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var worktreePath string
	waitUntil(t, "the failed status", func() bool {
		listed, _ := featureServices.Tasks.List()
		for _, listedTask := range listed {
			if listedTask.ID == task.ID {
				worktreePath = listedTask.WorktreePath
				return listedTask.Status == domain.TaskStatusFailed
			}
		}
		return false
	})

	done := make(chan error, 1)
	go func() { done <- featureServices.Tasks.Delete(tasks.DeleteRequest{TaskID: task.ID, DeleteBranch: true}) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Delete() did not return")
	}
	if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
		t.Fatalf("the worktree still exists: %v", err)
	}
	listed, _ := featureServices.Tasks.List()
	for _, listedTask := range listed {
		if listedTask.ID == task.ID {
			t.Fatal("the task is still listed")
		}
	}
}
