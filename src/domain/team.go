package domain

import "time"

// Team is a lead task and the tasks its agents started, in its project or in
// others.
type Team struct {
	LeadTaskID string `json:"leadTaskId"`
	// Members are the tasks of the team, the lead first.
	Members []TeamMember `json:"members"`
	Signals []TeamSignal `json:"signals"`
}

// TeamMember is a task of a team.
type TeamMember struct {
	TaskID       string     `json:"taskId"`
	Title        string     `json:"title"`
	Project      string     `json:"project"`
	Branch       string     `json:"branch"`
	WorktreePath string     `json:"worktreePath"`
	Status       TaskStatus `json:"status"`
	Lead         bool       `json:"lead,omitempty"`
	// WaitsFor are the signals its agent will be told about.
	WaitsFor []string `json:"waitsFor,omitempty"`
}

// TeamSignal tells the agents of a team that something they may wait for is
// ready, such as a generated client, or failed.
type TeamSignal struct {
	Name       string    `json:"name"`
	Failed     bool      `json:"failed"`
	Message    string    `json:"message"`
	FromTaskID string    `json:"fromTaskId"`
	RaisedAt   time.Time `json:"raisedAt"`
}

// TeamSignalWait is the answer to an agent that waits for a signal.
type TeamSignalWait struct {
	// Signal is set when it was already raised.
	Signal *TeamSignal `json:"signal,omitempty"`
	// WillBeTold tells that Overdrive writes to the agent once the signal is
	// raised. It is false when the signal is there, and for an agent
	// Overdrive cannot safely write to, which has to ask again.
	WillBeTold bool `json:"willBeTold"`
}
