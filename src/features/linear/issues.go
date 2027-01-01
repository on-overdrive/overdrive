package linear

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// latestCommentCount is how many of the last comments the brief keeps.
const latestCommentCount = 5

// commentLimit is how many comments are read with an issue.
const commentLimit = 50

// searchResultLimit is how many issues a search lists.
const searchResultLimit = 20

// readyIssueLimit is how many issues ready to start are listed.
const readyIssueLimit = 50

const summaryFields = `identifier title url priority priorityLabel state { name type } team { name }`

var issueQuery = `query Issue($id: String!) {
  issue(id: $id) {
    ` + summaryFields + `
    description
    assignee { name displayName isMe }
    labels { nodes { name } }
    comments(first: ` + strconv.Itoa(commentLimit) + `) { nodes { body createdAt user { name displayName } } }
  }
}`

const assignedIssuesQuery = `query AssignedIssues($first: Int!) {
  viewer {
    assignedIssues(first: $first, orderBy: updatedAt, filter: { state: { type: { nin: ["completed", "canceled"] } } }) {
      nodes { ` + summaryFields + ` }
    }
  }
}`

// readyIssuesQuery leaves out the backlog and the triage: what is there is not
// planned yet.
const readyIssuesQuery = `query ReadyIssues($first: Int!) {
  viewer {
    assignedIssues(first: $first, orderBy: updatedAt, filter: { state: { type: { eq: "unstarted" } } }) {
      nodes { ` + summaryFields + ` }
    }
  }
}`

const searchQuery = `query SearchIssues($term: String!, $first: Int!) {
  searchIssues(term: $term, first: $first) {
    nodes { ` + summaryFields + ` }
  }
}`

type person struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	IsMe        bool   `json:"isMe"`
}

func (person *person) label() string {
	if person == nil {
		return ""
	}
	if person.DisplayName != "" {
		return person.DisplayName
	}
	return person.Name
}

type issueResponse struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	State      *struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"state"`
	Team *struct {
		Name string `json:"name"`
	} `json:"team"`
	Description   string `json:"description"`
	PriorityLabel string `json:"priorityLabel"`
	// Priority goes from 1, urgent, to 4, low; 0 is none.
	Priority float64 `json:"priority"`
	Assignee *person `json:"assignee"`
	Labels   struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
	Comments struct {
		Nodes []struct {
			Body      string  `json:"body"`
			CreatedAt string  `json:"createdAt"`
			User      *person `json:"user"`
		} `json:"nodes"`
	} `json:"comments"`
}

// statusCategoryOf groups the workflow state types of Linear like the status
// categories of Jira.
func statusCategoryOf(stateType string) string {
	switch stateType {
	case "started":
		return "indeterminate"
	case "completed", "canceled":
		return "done"
	default:
		return "new"
	}
}

func (response issueResponse) summary() IssueSummary {
	summary := IssueSummary{Key: response.Identifier, Summary: response.Title, URL: response.URL, StatusCategory: "new", Priority: response.PriorityLabel}
	// Linear calls the absence of a priority "No priority".
	if strings.EqualFold(summary.Priority, "No priority") {
		summary.Priority = ""
	}
	if response.State != nil {
		summary.Status = response.State.Name
		summary.StatusCategory = statusCategoryOf(response.State.Type)
	}
	if response.Team != nil {
		summary.Type = response.Team.Name
	}
	return summary
}

func (response issueResponse) issue() Issue {
	summary := response.summary()
	issue := Issue{
		Key:            summary.Key,
		Summary:        summary.Summary,
		Description:    response.Description,
		URL:            summary.URL,
		Type:           summary.Type,
		Status:         summary.Status,
		StatusCategory: summary.StatusCategory,
		Priority:       summary.Priority,
		Assignee:       response.Assignee.label(),
		AssignedToMe:   response.Assignee != nil && response.Assignee.IsMe,
		Labels:         []string{},
		Comments:       []Comment{},
	}
	for _, label := range response.Labels.Nodes {
		issue.Labels = append(issue.Labels, label.Name)
	}
	for _, comment := range response.Comments.Nodes {
		issue.Comments = append(issue.Comments, Comment{Author: comment.User.label(), Body: comment.Body, Created: comment.CreatedAt})
	}
	// Oldest first, as a conversation reads; the dates are RFC 3339.
	sort.SliceStable(issue.Comments, func(left, right int) bool {
		return issue.Comments[left].Created < issue.Comments[right].Created
	})
	return issue
}

// Issue reads an issue by its identifier, such as ENG-123, with what an
// agent needs to work on it.
func (service *Service) Issue(key string) (Issue, error) {
	key = strings.ToUpper(strings.TrimSpace(key))
	if !issueKeyPattern.MatchString(key) {
		return Issue{}, failures.New(failures.KindInvalidInput, key+" is not a Linear issue identifier")
	}
	apiKey, err := service.apiKey()
	if err != nil {
		return Issue{}, err
	}
	var response struct {
		Issue *issueResponse `json:"issue"`
	}
	if err := query(service.client, service.endpoint, apiKey, issueQuery, map[string]any{"id": key}, &response); err != nil {
		if failures.Is(err, failures.KindNotFound) {
			return Issue{}, failures.Wrap(failures.KindNotFound, "issue "+key+" not found in Linear", err)
		}
		return Issue{}, err
	}
	if response.Issue == nil {
		return Issue{}, failures.New(failures.KindNotFound, "issue "+key+" not found in Linear")
	}
	issue := response.Issue.issue()
	issue.Brief = brief(issue)
	return issue, nil
}

// SearchIssues finds issues: the user's open issues for an empty query, an
// issue by its identifier, or issues whose text matches the words.
func (service *Service) SearchIssues(text string) ([]IssueSummary, error) {
	apiKey, err := service.apiKey()
	if err != nil {
		return nil, err
	}
	text = strings.TrimSpace(text)
	if key := strings.ToUpper(text); issueKeyPattern.MatchString(key) {
		issue, err := service.Issue(key)
		if failures.Is(err, failures.KindNotFound) {
			return []IssueSummary{}, nil
		}
		if err != nil {
			return nil, err
		}
		return []IssueSummary{{Key: issue.Key, Summary: issue.Summary, Type: issue.Type, Status: issue.Status, StatusCategory: issue.StatusCategory, Priority: issue.Priority, URL: issue.URL}}, nil
	}

	var nodes []issueResponse
	if text == "" {
		if nodes, err = service.assignedIssues(apiKey, assignedIssuesQuery, searchResultLimit); err != nil {
			return nil, err
		}
	} else {
		var response struct {
			SearchIssues struct {
				Nodes []issueResponse `json:"nodes"`
			} `json:"searchIssues"`
		}
		if err := query(service.client, service.endpoint, apiKey, searchQuery, map[string]any{"term": text, "first": searchResultLimit}, &response); err != nil {
			return nil, err
		}
		nodes = response.SearchIssues.Nodes
	}
	return summaries(nodes), nil
}

// ReadyIssues lists the issues of the user that wait to be started, the most
// urgent first.
func (service *Service) ReadyIssues() ([]IssueSummary, error) {
	apiKey, err := service.apiKey()
	if err != nil {
		return nil, err
	}
	nodes, err := service.assignedIssues(apiKey, readyIssuesQuery, readyIssueLimit)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(nodes, func(left, right int) bool {
		return nodes[left].urgency() < nodes[right].urgency()
	})
	return summaries(nodes), nil
}

// urgency orders the issues by priority, those without one last.
func (response issueResponse) urgency() float64 {
	if response.Priority == 0 {
		return math.Inf(1)
	}
	return response.Priority
}

// assignedIssues runs a query for issues assigned to the user.
func (service *Service) assignedIssues(apiKey string, document string, limit int) ([]issueResponse, error) {
	var response struct {
		Viewer struct {
			AssignedIssues struct {
				Nodes []issueResponse `json:"nodes"`
			} `json:"assignedIssues"`
		} `json:"viewer"`
	}
	if err := query(service.client, service.endpoint, apiKey, document, map[string]any{"first": limit}, &response); err != nil {
		return nil, err
	}
	return response.Viewer.AssignedIssues.Nodes, nil
}

func summaries(nodes []issueResponse) []IssueSummary {
	results := make([]IssueSummary, 0, len(nodes))
	for _, node := range nodes {
		results = append(results, node.summary())
	}
	return results
}

// brief writes the issue as Markdown for the agent: what it is, where it
// stands, what it says and what people said about it.
func brief(issue Issue) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "# %s: %s\n\n%s\n", issue.Key, issue.Summary, issue.URL)
	facts := []string{}
	for _, fact := range []struct{ label, value string }{
		{"Team", issue.Type},
		{"Status", issue.Status},
		{"Priority", issue.Priority},
		{"Assignee", issue.Assignee},
		{"Labels", strings.Join(issue.Labels, ", ")},
	} {
		if fact.value != "" {
			facts = append(facts, fmt.Sprintf("- %s: %s", fact.label, fact.value))
		}
	}
	if len(facts) > 0 {
		builder.WriteString("\n" + strings.Join(facts, "\n") + "\n")
	}
	if description := strings.TrimSpace(issue.Description); description != "" {
		builder.WriteString("\n## Description\n\n" + description + "\n")
	}
	if len(issue.Comments) > 0 {
		builder.WriteString("\n## Latest comments\n")
		comments := issue.Comments
		if len(comments) > latestCommentCount {
			comments = comments[len(comments)-latestCommentCount:]
		}
		for _, comment := range comments {
			fmt.Fprintf(&builder, "\n**%s** (%s):\n%s\n", comment.Author, comment.Created, strings.TrimSpace(comment.Body))
		}
	}
	return builder.String()
}
