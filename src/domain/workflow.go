package domain

// WorkflowStage is a stage of a workflow as an agent reads it.
type WorkflowStage struct {
	Name string `json:"name"`
	// ForUser tells that the user does the work of the stage, not an agent.
	ForUser bool `json:"forUser"`
	// Final marks the stage where the work is over.
	Final bool `json:"final"`
	// Instruction is what the agent has to do there.
	Instruction string `json:"instruction,omitempty"`
	// Condition tells when a task goes there, among the stages that follow.
	Condition string `json:"condition,omitempty"`
}

// WorkflowStanding tells where a task is in its workflow, and where it can go.
type WorkflowStanding struct {
	TaskID   string `json:"taskId"`
	Workflow string `json:"workflow"`
	// Stage is the one the task is in.
	Stage WorkflowStage `json:"stage"`
	// Next are the stages that may follow it.
	Next []WorkflowStage `json:"next"`
	// Stages names every stage of the workflow.
	Stages []string `json:"stages"`
	// Report is what the agent of the stage before said of its work.
	Report string `json:"report,omitempty"`
	// Advice tells the agent that moved the task what to do now.
	Advice string `json:"advice,omitempty"`
}

// WorkflowTaskMovedEvent tells that a task went to another stage without the
// user putting it there.
type WorkflowTaskMovedEvent struct {
	TaskID string `json:"taskId"`
	Stage  string `json:"stage"`
	// Problem tells why its agent did not get the instruction of the stage;
	// empty when it did, or when there is none.
	Problem string `json:"problem"`
	// Stopped tells that the task came back too often, and went to the user.
	Stopped bool `json:"stopped"`
}

// WorkflowChecksChangedEvent tells that the checks a task waits for started or
// ended.
type WorkflowChecksChangedEvent struct {
	TaskID  string `json:"taskId"`
	Running bool   `json:"running"`
}

// WorkflowHoldChangedEvent tells that a task stalled in its stage, or that it
// goes on again.
type WorkflowHoldChangedEvent struct {
	TaskID string `json:"taskId"`
}

// WorkflowTestsChangedEvent tells that the cases to test of a task changed.
type WorkflowTestsChangedEvent struct {
	TaskID string `json:"taskId"`
}
