package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type recordedCallers struct{ claims *[]Claim }

func (callers recordedCallers) Identify(claim Claim) (Caller, error) {
	*callers.claims = append(*callers.claims, claim)
	return Caller{TaskID: "proven"}, nil
}

// The token reaches what recognises the agent, and nothing after it.
func TestTheTokenOfTheAgentTravelsWithItsCommand(t *testing.T) {
	claims, activity := []Claim{}, &observedInvocations{}
	server := NewServer(Ports{Callers: recordedCallers{&claims}, Projects: fakeProjects{}, Activity: activity}, filepath.Join(t.TempDir(), "cli.json"))
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Stop()
	t.Setenv(taskIDVariable, "declared")
	for _, proof := range []string{"secret", ""} {
		t.Setenv(domain.AgentProofVariable, proof)
		var output bytes.Buffer
		Run([]string{"project", "list"}, server.connectionFile, Streams{Input: strings.NewReader(""), Output: &output, Errors: &output})
		if claim := claims[len(claims)-1]; claim.Proof != proof || claim.TaskID != "declared" {
			t.Errorf("claim = %+v, want the token %q", claim, proof)
		}
	}
	for _, invocation := range activity.invocations {
		if invocation.Proof != "" || invocation.TaskID != "proven" {
			t.Errorf("the activity sees %+v", invocation)
		}
	}
}

func TestOnlyAProvenAgentUsesItsPermissions(t *testing.T) {
	for _, arguments := range [][]string{{"sandbox", "run", "--", "true"}, {"ssh", "run", "host", "--", "true"}, {"app", "run", "--outside-sandbox"}} {
		_, err := newCommands(Ports{
			Callers: trustingCallers{confined: true, unproven: true}, Tasks: fakeTasks{tasks: []domain.Task{{ID: "task"}}},
		}).run(context.Background(), Invocation{Arguments: arguments, TaskID: "task"})
		if err == nil || !strings.Contains(err.Error(), "does not know which agent") {
			t.Errorf("%v: %v", arguments, err)
		}
	}
}

type observedInvocations struct{ invocations []Invocation }

func (fake *observedInvocations) Observe(invocation Invocation, _ any, _ error) {
	fake.invocations = append(fake.invocations, invocation)
}
