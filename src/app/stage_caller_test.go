package app

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/workflows"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// TestAnAgentDoesNotPassForTheUser moves a task to its end before the merge of
// its pull request, which only the user may do, as an agent that tells its task
// and as one that took it out of its environment.
func TestAnAgentDoesNotPassForTheUser(t *testing.T) {
	commandLine := func(connectionFile string) string {
		var output bytes.Buffer
		cli.Run([]string{"stage", "move", "task", "--to", "Done"}, connectionFile, cli.Streams{Output: &output, Errors: &output})
		return output.String()
	}
	tool := func(connectionFile string) string {
		input, requests := io.Pipe()
		answers, output := io.Pipe()
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			cli.RunMCPServer(connectionFile, "test", cli.Streams{Input: input, Output: output, Errors: io.Discard})
		}()
		_, _ = io.WriteString(requests, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"stage_move","arguments":{"task":"task","stage":"Done"}}}`+"\n")
		// The server withdraws the calls still running once its input closes.
		answer, _ := bufio.NewReader(answers).ReadString('\n')
		_ = requests.Close()
		<-stopped
		return answer
	}
	for name, testCase := range map[string]struct {
		taskID string
		move   func(connectionFile string) string
	}{
		"command line, task told":  {"task", commandLine},
		"command line, task unset": {"", commandLine},
		"tool, task told":          {"task", tool},
		"tool, task unset":         {"", tool},
	} {
		t.Run(name, func(t *testing.T) {
			paths, err := applicationpaths.ResolveAt(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			featureServices, err := newServicesAt(paths, terminalhost.Local{})
			if err != nil {
				t.Fatal(err)
			}
			defer featureServices.shutdown()
			placeInReview(t, featureServices)
			if err := featureServices.commandServer.Start(); err != nil {
				t.Fatal(err)
			}

			if testCase.taskID == "" {
				actAsNobody(t)
			} else {
				actAs(t, featureServices, testCase.taskID, domain.SandboxChoiceOff)
			}
			agent := sandboxedAgent{services: featureServices, paths: paths}
			var answer string
			move := func(decision sandboxexits.Decision) []sandboxexits.Exit {
				return agent.answered(t, decision, func() { answer = testCase.move(paths.CommandLineConnectionFile()) })
			}
			questions := move(sandboxexits.DecisionDeny)
			standing, err := workflows.Standing(featureServices.Workflows, "task")
			if err != nil {
				t.Fatal(err)
			}
			if standing.Stage.Name != "Review" {
				t.Errorf("the task is in %s before its merge; the command answered %s", standing.Stage.Name, answer)
			}
			if testCase.taskID != "" {
				if len(questions) != 0 || !strings.Contains(answer, "not known to be merged") {
					t.Errorf("asked %+v, answered %s, want why the task stays", questions, answer)
				}
				return
			}
			if len(questions) != 1 || questions[0].Action != sandboxexits.ActionStageMove || questions[0].Subject != "t" || questions[0].Command != "Review → Done" {
				t.Errorf("asked %+v", questions)
			}
			// The user still moves it, once they say so in the window.
			move(sandboxexits.DecisionOnce)
			if standing, err := workflows.Standing(featureServices.Workflows, "task"); err != nil || standing.Stage.Name != "Done" {
				t.Errorf("allowed, the task is in %s, %v; the command answered %s", standing.Stage.Name, err, answer)
			}
		})
	}
}

// placeInReview puts a task in the review of an agent, which the merge of its
// pull request follows.
func placeInReview(t *testing.T, featureServices *services) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO settings (key, value) VALUES ('experimental.factory', 'true')`,
		`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'p', '/p', 'main', '')`,
		`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 't', 'b', '/w', '', 'claude-code', 'idle', '', '')`,
	} {
		if _, err := featureServices.database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	workflow, err := featureServices.Workflows.Save(workflows.Workflow{
		Name: "Review first",
		Stages: []workflows.Stage{
			{ID: "review", Name: "Review", Owner: workflows.OwnerAgent, Entry: workflows.EntryCreated},
			{ID: "done", Name: "Done", Owner: workflows.OwnerAgent, Entry: workflows.EntryPullRequestMerged, Final: true},
		},
		Links: []workflows.Link{{FromStageID: "review", ToStageID: "done"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := featureServices.Workflows.Place(workflows.Placement{TaskID: "task", WorkflowID: workflow.ID, StageID: "review"}); err != nil {
		t.Fatal(err)
	}
}
