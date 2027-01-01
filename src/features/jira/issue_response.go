package jira

import (
	"encoding/json"
	"fmt"
	"strings"
)

// named is a Jira object shown by its name, such as a status or a priority.
type named struct {
	Name string `json:"name"`
}

// user is a person in Jira: Jira Cloud identifies them by an account
// identifier, Jira Server and Data Center by a key.
type user struct {
	AccountID   string `json:"accountId"`
	Key         string `json:"key"`
	DisplayName string `json:"displayName"`
}

func (person user) is(other user) bool {
	if person.AccountID != "" {
		return person.AccountID == other.AccountID
	}
	return person.Key != "" && person.Key == other.Key
}

type issueResponse struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string          `json:"summary"`
		Description json.RawMessage `json:"description"`
		Status      *struct {
			Name           string `json:"name"`
			StatusCategory struct {
				Key string `json:"key"`
			} `json:"statusCategory"`
		} `json:"status"`
		IssueType *named   `json:"issuetype"`
		Priority  *named   `json:"priority"`
		Assignee  *user    `json:"assignee"`
		Labels    []string `json:"labels"`
		Parent    *struct {
			Key    string `json:"key"`
			Fields struct {
				Summary   string `json:"summary"`
				IssueType *named `json:"issuetype"`
			} `json:"fields"`
		} `json:"parent"`
		Comment *struct {
			Comments []struct {
				Author *struct {
					DisplayName string `json:"displayName"`
				} `json:"author"`
				Body    json.RawMessage `json:"body"`
				Created string          `json:"created"`
			} `json:"comments"`
		} `json:"comment"`
	} `json:"fields"`
}

func (response issueResponse) issue(siteURL string) Issue {
	fields := response.Fields
	issue := Issue{
		Key:         response.Key,
		Summary:     fields.Summary,
		Description: markdownOf(fields.Description),
		URL:         siteURL + "/browse/" + response.Key,
		Labels:      fields.Labels,
	}
	if fields.Status != nil {
		issue.Status, issue.StatusCategory = fields.Status.Name, fields.Status.StatusCategory.Key
	}
	if fields.IssueType != nil {
		issue.Type = fields.IssueType.Name
	}
	if fields.Priority != nil {
		issue.Priority = fields.Priority.Name
	}
	if fields.Assignee != nil {
		issue.Assignee = fields.Assignee.DisplayName
	}
	if fields.Parent != nil && fields.Parent.Key != "" {
		issue.Parent = &IssueParent{Key: fields.Parent.Key, Summary: fields.Parent.Fields.Summary}
		if fields.Parent.Fields.IssueType != nil {
			issue.Parent.Type = fields.Parent.Fields.IssueType.Name
		}
	}
	if issue.Labels == nil {
		issue.Labels = []string{}
	}
	issue.Comments = []Comment{}
	if fields.Comment != nil {
		for _, comment := range fields.Comment.Comments {
			author := ""
			if comment.Author != nil {
				author = comment.Author.DisplayName
			}
			issue.Comments = append(issue.Comments, Comment{Author: author, Body: markdownOf(comment.Body), Created: comment.Created})
		}
	}
	return issue
}

// brief writes the issue as Markdown for the agent: what it is, where it
// stands, what it says and what people said about it.
func brief(issue Issue) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "# %s: %s\n\n%s\n", issue.Key, issue.Summary, issue.URL)
	facts := []string{}
	for _, fact := range []struct{ label, value string }{
		{"Type", issue.Type},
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
