// Package linear connects overdrive to a Linear workspace, so a task can
// start from an issue: its title names the task and its description briefs
// the agent. It talks to the GraphQL API of Linear with a personal API key.
package linear

// Configuration is the Linear connection as the settings show it; the API
// key itself never leaves the backend.
type Configuration struct {
	HasKey bool `json:"hasKey"`
	// Organization is the name of the workspace the key belongs to.
	Organization string `json:"organization"`
	// OrganizationKey is the part of linear.app addresses naming the workspace.
	OrganizationKey string `json:"organizationKey"`
	// TeamKeys are the prefixes of the issue identifiers of the workspace,
	// such as ENG in ENG-123, as last read from Linear.
	TeamKeys []string `json:"teamKeys"`
}

// Connected reports whether a key is saved.
func (configuration Configuration) Connected() bool {
	return configuration.HasKey
}

// SaveRequest changes the connection. An empty key keeps the saved one.
type SaveRequest struct {
	APIKey string `json:"apiKey"`
}

// Account is the Linear user the key belongs to.
type Account struct {
	DisplayName  string `json:"displayName"`
	Organization string `json:"organization"`
}

// Issue is a Linear issue, as much as a task needs. Its fields match the
// issues of the other trackers, so the interface shows them alike.
type Issue struct {
	Key         string `json:"key"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	URL         string `json:"url"`
	// Type is the team of the issue: Linear issues have no type.
	Type   string `json:"type"`
	Status string `json:"status"`
	// StatusCategory is "new", "indeterminate" or "done", whatever the team
	// calls its workflow states.
	StatusCategory string `json:"statusCategory"`
	Priority       string `json:"priority"`
	Assignee       string `json:"assignee"`
	// AssignedToMe tells whether the assignee is the connected account.
	AssignedToMe bool      `json:"assignedToMe"`
	Labels       []string  `json:"labels"`
	Comments     []Comment `json:"comments"`
	// Brief is the issue written for the agent, in Markdown.
	Brief string `json:"brief"`
}

// Comment is a comment of an issue.
type Comment struct {
	Author  string `json:"author"`
	Body    string `json:"body"`
	Created string `json:"created"`
}

// IssueSummary is an issue in a list of search results.
type IssueSummary struct {
	Key            string `json:"key"`
	Summary        string `json:"summary"`
	Type           string `json:"type"`
	Status         string `json:"status"`
	StatusCategory string `json:"statusCategory"`
	Priority       string `json:"priority"`
	URL            string `json:"url"`
}
