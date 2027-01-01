// Package jira connects overdrive to a Jira site, so a task can start from
// an issue: its summary names the task and its description briefs the agent.
package jira

// Configuration is the Jira connection as the settings show it; the API
// token itself never leaves the backend.
type Configuration struct {
	SiteURL  string `json:"siteUrl"`
	Email    string `json:"email"`
	HasToken bool   `json:"hasToken"`
}

// Connected reports whether the connection is complete.
func (configuration Configuration) Connected() bool {
	return configuration.SiteURL != "" && configuration.HasToken
}

// SaveRequest changes the connection. An empty token keeps the saved one.
type SaveRequest struct {
	SiteURL string `json:"siteUrl"`
	Email   string `json:"email"`
	Token   string `json:"token"`
}

// Account is the Jira user the token belongs to.
type Account struct {
	DisplayName string `json:"displayName"`
}

// Issue is a Jira issue, as much as a task needs.
type Issue struct {
	Key     string `json:"key"`
	Summary string `json:"summary"`
	// Description is in Markdown, as are the comments.
	Description string `json:"description"`
	URL         string `json:"url"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	// StatusCategory is "new", "indeterminate" or "done", whatever the
	// workflow calls its statuses.
	StatusCategory string `json:"statusCategory"`
	Priority       string `json:"priority"`
	Assignee       string `json:"assignee"`
	// AssignedToMe tells whether the assignee is the connected account.
	AssignedToMe bool      `json:"assignedToMe"`
	Labels       []string  `json:"labels"`
	Comments     []Comment `json:"comments"`
	// Parent is the issue this one belongs to, such as its epic; nil for none.
	Parent *IssueParent `json:"parent,omitempty"`
	// Brief is the issue written for the agent, in Markdown.
	Brief string `json:"brief"`
}

// IssueParent is the issue another one belongs to.
type IssueParent struct {
	Key     string `json:"key"`
	Summary string `json:"summary"`
	Type    string `json:"type"`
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
