package sshconnections

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

func TestArgumentsCarryTheSettingsOfTheConnection(t *testing.T) {
	full := Connection{Host: "deploy.example.com", User: "ops", Port: 2222, IdentityFile: "~/.ssh/deploy"}
	alias := Connection{Host: "prod"}
	ipv6 := Connection{Host: "fe80::1"}
	cases := []struct {
		name     string
		actual   []string
		expected []string
	}{
		{
			"run with every setting",
			runArguments(full, "uptime"),
			[]string{"ssh", "-o", "BatchMode=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "NumberOfPasswordPrompts=3", "-o", "ConnectTimeout=10", "-o", "User=ops", "-o", "Port=2222",
				"-i", "~/.ssh/deploy", "-o", "IdentitiesOnly=yes", "-T", "--", "deploy.example.com", "uptime"},
		},
		{
			"run on an alias of the ssh configuration",
			runArguments(alias, "ls -la"),
			[]string{"ssh", "-o", "BatchMode=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "NumberOfPasswordPrompts=3", "-o", "ConnectTimeout=10", "-T", "--", "prod", "ls -la"},
		},
		{
			"interactive session, without batch mode",
			sessionArguments(full),
			[]string{"ssh", "-o", "ConnectTimeout=10", "-o", "User=ops", "-o", "Port=2222",
				"-i", "~/.ssh/deploy", "-o", "IdentitiesOnly=yes", "--", "deploy.example.com"},
		},
		{
			"upload",
			uploadArguments(alias, "/work/build", "/srv/app"),
			[]string{"scp", "-r", "-o", "BatchMode=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "NumberOfPasswordPrompts=3", "-o", "ConnectTimeout=10", "--", "/work/build", "prod:/srv/app"},
		},
		{
			"download from an IPv6 address",
			downloadArguments(ipv6, "/var/log/app.log", "/work/app.log"),
			[]string{"scp", "-r", "-o", "BatchMode=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "NumberOfPasswordPrompts=3", "-o", "ConnectTimeout=10", "--", "[fe80::1]:/var/log/app.log", "/work/app.log"},
		},
		{
			"forward",
			forwardArguments(alias, 50123, "db.internal", 5432),
			[]string{"ssh", "-o", "BatchMode=no", "-o", "PasswordAuthentication=no", "-o", "KbdInteractiveAuthentication=no", "-o", "NumberOfPasswordPrompts=3", "-o", "ConnectTimeout=10", "-N", "-o", "ExitOnForwardFailure=yes",
				"-L", "127.0.0.1:50123:db.internal:5432", "--", "prod"},
		},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			if !slices.Equal(current.actual, current.expected) {
				t.Fatalf("arguments = %q, expected %q", current.actual, current.expected)
			}
		})
	}
}

func TestLocalPathsStayInsideTheWorktree(t *testing.T) {
	worktree := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(worktree, "build.tar"), []byte("archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(worktree, "escape")); err != nil {
		t.Skip("symbolic links unavailable")
	}
	cases := []struct {
		path    string
		allowed bool
	}{
		{"build.tar", true},
		{"logs/new.log", true},
		{filepath.Join(worktree, "build.tar"), true},
		{"../elsewhere", false},
		{filepath.Join(outside, "secret"), false},
		{"escape/secret", false},
		{"", false},
	}
	for _, current := range cases {
		_, err := insideWorktree(worktree, current.path)
		if (err == nil) != current.allowed {
			t.Errorf("path %q: allowed = %v, error = %v", current.path, current.allowed, err)
		}
	}
}

func TestBoundedBufferKeepsTheFirstBytes(t *testing.T) {
	buffer := &boundedBuffer{limit: 5}
	_, _ = buffer.Write([]byte("abc"))
	_, _ = buffer.Write([]byte("defgh"))
	if buffer.String() != "abcde" || !buffer.truncated {
		t.Fatalf("buffer = %q, truncated = %v", buffer.String(), buffer.truncated)
	}
}

func TestValidationRefusesNamesAndHostsSSHWouldMisread(t *testing.T) {
	cases := []struct {
		connection Connection
		valid      bool
	}{
		{Connection{Name: "prod-db", Host: "db.example.com"}, true},
		{Connection{Name: "staging", Host: "staging", User: "deploy", Port: 22}, true},
		{Connection{Name: "two words", Host: "host"}, false},
		{Connection{Name: "prod", Host: ""}, false},
		{Connection{Name: "prod", Host: "-oProxyCommand=evil"}, false},
		{Connection{Name: "prod", Host: "host", User: "-l"}, false},
		{Connection{Name: "prod", Host: "host", Port: 70000}, false},
	}
	for _, current := range cases {
		if err := validate(normalized(current.connection)); (err == nil) != current.valid {
			t.Errorf("%+v: valid = %v, error = %v", current.connection, current.valid, err)
		}
	}
}

type recordedEvents struct {
	names chan string
}

func (events recordedEvents) Publish(name string, _ any) {
	events.names <- name
}

func newTestRepository(t *testing.T) *Repository {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	_, err = connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('project', 'api', '/work/api', 'main', '')`)
	if err == nil {
		_, err = connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES ('task', 'project', 'Task', 'feature', '/work/api', 'main', 'claude-code', 'idle', '', ''),
			('other', 'project', 'Other', 'other', '/work/other', 'main', 'claude-code', 'idle', '', '')`)
	}
	if err != nil {
		t.Fatal(err)
	}
	repository := NewRepository(connection)
	if err := repository.Save(Connection{ID: "connection", Name: "prod", Host: "prod", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	return repository
}

func request(taskID string) AccessRequest {
	return AccessRequest{ConnectionID: "connection", ConnectionName: "prod", TaskID: taskID, ProjectID: "project", Action: ActionRun, Detail: "uptime"}
}

// answer authorizes in the background and answers the request it publishes.
func answer(t *testing.T, gatekeeper *Gatekeeper, events recordedEvents, taskID string, decision Decision) error {
	t.Helper()
	result := make(chan error, 1)
	go func() {
		_, err := gatekeeper.Authorize(context.Background(), request(taskID))
		result <- err
	}()
	if name := <-events.names; name != "ssh:access-requested" {
		t.Fatalf("published %s", name)
	}
	pending := gatekeeper.Pending()
	if len(pending) != 1 {
		t.Fatalf("pending = %+v", pending)
	}
	if err := gatekeeper.Decide(pending[0].ID, decision, ""); err != nil {
		t.Fatal(err)
	}
	err := <-result
	if name := <-events.names; name != "ssh:access-decided" {
		t.Fatalf("published %s", name)
	}
	return err
}

func TestGatekeeperAsksUntilTheUserGrantsAScope(t *testing.T) {
	repository := newTestRepository(t)
	events := recordedEvents{names: make(chan string, 4)}
	gatekeeper := NewGatekeeper(repository, events)

	if err := answer(t, gatekeeper, events, "task", DecisionDeny); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("denied request returned %v", err)
	}
	if err := answer(t, gatekeeper, events, "task", DecisionOnce); err != nil {
		t.Fatal(err)
	}
	// Allowed once: the next action asks again, and is allowed for the task.
	if err := answer(t, gatekeeper, events, "task", DecisionTask); err != nil {
		t.Fatal(err)
	}
	if _, err := gatekeeper.Authorize(context.Background(), request("task")); err != nil {
		t.Fatalf("task grant not applied: %v", err)
	}
	// Another task of the project still asks, until the whole project is allowed.
	if err := answer(t, gatekeeper, events, "other", DecisionProject); err != nil {
		t.Fatal(err)
	}
	if _, err := gatekeeper.Authorize(context.Background(), request("other")); err != nil {
		t.Fatalf("project grant not applied: %v", err)
	}
	grants, err := repository.Grants()
	if err != nil || len(grants) != 2 {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
}

func TestGatekeeperGivesUpWhenTheAgentLeavesOrNobodyAnswers(t *testing.T) {
	repository := newTestRepository(t)
	events := recordedEvents{names: make(chan string, 4)}
	gatekeeper := NewGatekeeper(repository, events)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := gatekeeper.Authorize(ctx, request("task")); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("withdrawn request returned %v", err)
	}
	gatekeeper.waitLimit = time.Millisecond
	if _, err := gatekeeper.Authorize(context.Background(), request("task")); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("unanswered request returned %v", err)
	}
	if pending := gatekeeper.Pending(); len(pending) != 0 {
		t.Fatalf("requests still pending: %+v", pending)
	}
}

func TestDeletingATaskDropsItsGrants(t *testing.T) {
	repository := newTestRepository(t)
	if err := repository.AddGrant(Grant{ID: "grant", ConnectionID: "connection", TaskID: "task", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.database.Exec(`DELETE FROM tasks WHERE id = 'task'`); err != nil {
		t.Fatal(err)
	}
	if granted, err := repository.HasGrant("connection", "task", "project"); err != nil || granted {
		t.Fatalf("grant survived its task: %v, %v", granted, err)
	}
}

func TestConnectionNamesAreUniqueIgnoringCase(t *testing.T) {
	repository := newTestRepository(t)
	err := repository.Save(Connection{ID: "second", Name: "PROD", Host: "other", CreatedAt: time.Now()})
	if !failures.Is(err, failures.KindConflict) {
		t.Fatalf("duplicate name saved: %v", err)
	}
	found, err := repository.FindByName("Prod")
	if err != nil || found.ID != "connection" {
		t.Fatalf("found %+v, %v", found, err)
	}
}

func TestExecuteReportsTheExitCodeAndTheTimeout(t *testing.T) {
	result, err := execute(context.Background(), []string{"sh", "-c", "echo out; echo err >&2; exit 3"}, nil, time.Minute)
	if err != nil || result.Output != "out\n" || result.Errors != "err\n" || result.ExitCode != 3 {
		t.Fatalf("result = %+v, %v", result, err)
	}
	result, err = execute(context.Background(), []string{"sleep", "5"}, nil, 10*time.Millisecond)
	if err != nil || !result.TimedOut {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if _, err := execute(context.Background(), []string{"overdrive-missing-executable"}, nil, time.Minute); !failures.Is(err, failures.KindExecutableMissing) {
		t.Fatalf("missing executable returned %v", err)
	}
}

func TestExplainSSHFailure(t *testing.T) {
	tests := []struct {
		printed string
		want    string
	}{
		{"user@host: Permission denied (publickey).\n", "the host refused the key: choose the key file, or add it to the agent with ssh-add (user@host: Permission denied (publickey).)"},
		{"ssh: Could not resolve hostname nowhere: nodename nor servname provided\n", "the host name is unknown: check it, or the Host of your ssh configuration (ssh: Could not resolve hostname nowhere: nodename nor servname provided)"},
		{"something new\n", "something new"},
		{"", "ssh failed"},
	}
	for _, test := range tests {
		if got := explainSSHFailure(test.printed); got != test.want {
			t.Errorf("explainSSHFailure(%q) = %q, want %q", test.printed, got, test.want)
		}
	}
}

func TestTestSettingsRefusesAHostThatIsAnOption(t *testing.T) {
	service := &Service{}
	if _, err := service.TestSettings(Connection{Host: "-oProxyCommand=evil"}, ""); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("tested an option as a host: %v", err)
	}
}
