package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// prove gives the next commands the token of the agent of a session.
func prove(t *testing.T, featureServices *services, sessionID string) string {
	t.Helper()
	proof := domain.NewAgentProof()
	if err := featureServices.sessions.SetProof(sessionID, proof); err != nil {
		t.Fatal(err)
	}
	t.Setenv(domain.AgentProofVariable, proof)
	return proof
}

// actAs runs the next commands as an agent of a task, started for the test.
func actAs(t *testing.T, featureServices *services, taskID string, sandbox domain.SandboxChoice) {
	t.Helper()
	session := domain.AgentSession{
		ID: domain.NewIdentifier(), TaskID: taskID, TerminalID: domain.NewAgentTerminalID(taskID), ProviderIdentifier: "claude-code",
		StartedAt: time.Now(), Sandbox: sandbox,
	}
	if err := featureServices.sessions.Start(session); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OVERDRIVE_TASK_ID", taskID)
	t.Setenv("OVERDRIVE_AGENT_ID", session.TerminalID)
	prove(t, featureServices, session.ID)
}

// actAsNobody runs the next commands as a terminal of the user does, or an
// agent that hides.
func actAsNobody(t *testing.T) {
	t.Helper()
	for _, name := range []string{"OVERDRIVE_TASK_ID", "OVERDRIVE_AGENT_ID", domain.AgentProofVariable} {
		t.Setenv(name, "")
	}
}

// withFreeTask adds the task of another agent, which has no sandbox.
func (agent sandboxedAgent) withFreeTask(t *testing.T) {
	t.Helper()
	if _, err := agent.services.database.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
		VALUES ('free', 'project', 'Free', 'free', ?, '', 'claude-code', 'idle', '', '')`, agent.worktree); err != nil {
		t.Fatal(err)
	}
	if err := agent.services.sessions.Start(domain.AgentSession{
		ID: "free", TaskID: "free", TerminalID: domain.AgentTerminalID("free"), ProviderIdentifier: "claude-code",
		StartedAt: time.Now(), Sandbox: domain.SandboxChoiceOff,
	}); err != nil {
		t.Fatal(err)
	}
}

// An agent in a sandbox names one that has none: what it may do follows its own
// token, or is asked when it shows none.
func TestAnAgentDoesNotPassForAnother(t *testing.T) {
	for name, testCase := range map[string]struct {
		proven    bool
		taskShown string
	}{
		"with its own token": {true, "Basket"},
		"without its token":  {false, ""},
	} {
		t.Run(name, func(t *testing.T) {
			agent := newSandboxedAgent(t)
			agent.withFreeTask(t)
			proof := domain.NewAgentProof()
			if err := agent.services.sessions.SetProof("free", proof); err != nil {
				t.Fatal(err)
			}
			t.Setenv("OVERDRIVE_TASK_ID", "free")
			t.Setenv("OVERDRIVE_AGENT_ID", domain.AgentTerminalID("free"))
			if !testCase.proven {
				t.Setenv(domain.AgentProofVariable, "")
			}
			questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, "worktree-hook", "set", "--global", "true")
			if len(questions) != 1 || succeeded || questions[0].TaskTitle != testCase.taskShown {
				t.Errorf("asked %+v, answered %s", questions, output)
			}
			if output, _ := agent.runs("task", "show"); strings.Contains(output, `"Free"`) {
				t.Errorf("it is taken for the other agent: %s", output)
			}
		})
	}
}

// A command the user always allows to one agent is not run for a program that
// only names it.
func TestAPermissionIsNotBorrowed(t *testing.T) {
	agent := newSandboxedAgent(t)
	escaped := filepath.Join(agent.outside, "escaped")
	command := []string{"sandbox", "run", "--", "touch '" + escaped + "'"}
	if _, output, succeeded := agent.asked(t, sandboxexits.DecisionSession, command...); !succeeded {
		t.Fatalf("answered %s", output)
	}
	if questions, _, succeeded := agent.asked(t, sandboxexits.DecisionDeny, command...); !succeeded || len(questions) != 0 {
		t.Fatalf("the agent is asked again: %+v", questions)
	}
	if err := os.Remove(escaped); err != nil {
		t.Fatal(err)
	}
	for name, proof := range map[string]string{"no token": "", "a made up token": domain.NewAgentProof()} {
		t.Setenv(domain.AgentProofVariable, proof)
		for _, arguments := range [][]string{
			command,
			{"app", "run", "--", "touch '" + escaped + "'"},
			{"app", "run", "--outside-sandbox", "--", "touch '" + escaped + "'"},
			{"ssh", "run", "host", "--", "true"},
		} {
			if questions, output, succeeded := agent.asked(t, sandboxexits.DecisionDeny, arguments...); succeeded || len(questions) != 0 {
				t.Errorf("with %s, %v: asked %+v, answered %s", name, arguments, questions, output)
			}
		}
		if _, err := os.Stat(escaped); err == nil {
			t.Fatalf("with %s, it ran outside", name)
		}
	}
}

// The token stops with the agent, and a new start replaces it.
func TestATokenProvesARunningAgentOnly(t *testing.T) {
	agent := newSandboxedAgent(t)
	first := os.Getenv(domain.AgentProofVariable)
	known := func() bool {
		output, _ := agent.runs("task", "show")
		return strings.Contains(output, `"Basket"`)
	}
	if !known() {
		t.Error("the agent is not known by its token")
	}
	prove(t, agent.services, "session")
	if !known() {
		t.Error("the agent is not known by the token of its new start")
	}
	t.Setenv(domain.AgentProofVariable, first)
	if known() {
		t.Error("the token of the previous start still works")
	}
	prove(t, agent.services, "session")
	if err := agent.services.sessions.End("session", time.Now(), 0); err != nil {
		t.Fatal(err)
	}
	if known() {
		t.Error("the token outlives the agent")
	}
}

// An agent kept running through the update that brought the tokens goes on with
// its task, asks like one in a sandbox, and uses no permission until it starts
// again.
func TestAnAgentStartedBeforeTheTokensKeepsItsTask(t *testing.T) {
	agent := newSandboxedAgent(t)
	agent.withFreeTask(t)
	t.Setenv("OVERDRIVE_TASK_ID", "free")
	t.Setenv("OVERDRIVE_AGENT_ID", domain.AgentTerminalID("free"))
	t.Setenv(domain.AgentProofVariable, "")
	if output, _ := agent.runs("task", "show"); !strings.Contains(output, `"Free"`) {
		t.Errorf("it lost its task: %s", output)
	}
	if questions, _, _ := agent.asked(t, sandboxexits.DecisionDeny, "worktree-hook", "set", "--global", "true"); len(questions) != 1 {
		t.Errorf("asked %+v", questions)
	}
	if output, succeeded := agent.runs("sandbox", "run", "--", "true"); succeeded || !strings.Contains(output, "start it again") {
		t.Errorf("answered %s", output)
	}
}

// Other programs read the arguments of a process and the files of a worktree.
func TestTheTokenStaysOutOfTheArgumentsAndTheFiles(t *testing.T) {
	featureServices := newSandboxedAgent(t).services
	proof := domain.NewAgentProof()
	launcher := agentLauncher{registry: featureServices.agentRegistry, options: featureServices.Agents, mcpServers: overdriveMCPServers("/opt/overdrive")}
	specification := tasks.AgentSpecification{
		TaskID: "task", WorkingDirectory: t.TempDir(), HookExecutable: "/opt/overdrive", Proof: proof,
		HookEnvironment: map[string]string{agents.HookTaskIDVariable: "task"}, Prompt: "go",
	}
	for _, identifier := range []string{"claude-code", "codex", "opencode", "pi", "kimi"} {
		launch, err := launcher.Launch(identifier, specification)
		if err != nil {
			t.Errorf("%s: %v", identifier, err)
			continue
		}
		resume, err := launcher.Resume(identifier, specification, "conversation")
		if err != nil && launcher.SupportsResume(identifier) {
			t.Errorf("%s: %v", identifier, err)
		}
		for _, command := range []tasks.AgentCommand{launch, resume} {
			if strings.Contains(strings.Join(command.Arguments, " "), proof) {
				t.Errorf("%s shows the token in its arguments", identifier)
			}
			for _, file := range command.Files {
				if strings.Contains(file.Content, proof) {
					t.Errorf("%s writes the token in %s", identifier, file.Path)
				}
			}
		}
		if identifier == "codex" && !slices.Contains(launch.Arguments, `mcp_servers.overdrive.env_vars=["`+domain.AgentProofVariable+`"]`) {
			t.Errorf("the tools of Codex do not get the token: %v", launch.Arguments)
		}
		if identifier == "opencode" && !strings.Contains(launch.Environment["OPENCODE_CONFIG_CONTENT"], proof) {
			t.Error("the tools of OpenCode do not get the token")
		}
	}
}

// No reply of Overdrive and no file of its own holds the token.
func TestOverdriveDoesNotKeepTheToken(t *testing.T) {
	agent := newSandboxedAgent(t)
	proof := os.Getenv(domain.AgentProofVariable)
	for _, arguments := range [][]string{{"task", "agents"}, {"task", "show"}, {"team", "show"}} {
		if output, _ := agent.runs(arguments...); strings.Contains(output, proof) {
			t.Errorf("%v shows the token", arguments)
		}
	}
	if _, err := agent.services.database.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(filepath.Dir(agent.paths.RuntimeDirectory()), func(path string, entry os.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		content, err := os.ReadFile(path)
		if bytes.Contains(content, []byte(proof)) {
			t.Errorf("%s holds the token", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
