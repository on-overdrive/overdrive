package agents

import "testing"

func TestStartAgentOnBranchIsOffUntilTurnedOn(t *testing.T) {
	service := NewService(NewRegistry(), memorySettings{}, nil)

	if service.StartAgentOnBranch() {
		t.Fatal("the branch of a project starts an agent from the start")
	}
	for _, enabled := range []bool{true, false} {
		if err := service.SetStartAgentOnBranch(enabled); err != nil {
			t.Fatal(err)
		}
		if got := service.StartAgentOnBranch(); got != enabled {
			t.Fatalf("StartAgentOnBranch() = %t, want %t", got, enabled)
		}
	}
}
