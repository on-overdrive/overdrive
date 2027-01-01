package jira

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	searchResultLimit = 20
	readyIssueLimit   = 50
	searchFields      = "summary,status,issuetype,priority"
	// myOpenIssues is what an empty search lists.
	myOpenIssues = "assignee = currentUser() AND statusCategory != Done ORDER BY updated DESC"
	// myReadyIssues are those nobody started, the most urgent first.
	myReadyIssues = `assignee = currentUser() AND statusCategory = "To Do" ORDER BY priority DESC, updated DESC`
)

// jqlReservedCharacters break a text search; they become spaces.
var jqlReservedCharacters = strings.NewReplacer(
	`"`, " ", `\`, " ", "+", " ", "-", " ", "&", " ", "|", " ", "!", " ", "(", " ", ")", " ",
	"{", " ", "}", " ", "[", " ", "]", " ", "^", " ", "~", " ", "*", " ", "?", " ", ":", " ",
)

// SearchIssues finds issues: the user's open issues for an empty query, an
// issue by its key, or issues whose text matches the words.
func (service *Service) SearchIssues(query string) ([]IssueSummary, error) {
	return service.search(searchJQL(query), searchResultLimit)
}

// ReadyIssues lists the issues of the user that wait to be started, the most
// urgent first.
func (service *Service) ReadyIssues() ([]IssueSummary, error) {
	return service.search(myReadyIssues, readyIssueLimit)
}

func (service *Service) search(jql string, limit int) ([]IssueSummary, error) {
	credentials, err := service.credentials()
	if err != nil {
		return nil, err
	}
	parameters := url.Values{
		"jql":        {jql},
		"fields":     {searchFields},
		"maxResults": {strconv.Itoa(limit)},
	}
	var response struct {
		Issues []issueResponse `json:"issues"`
	}
	// Jira Cloud searches through version 3; Jira Server only has version 2.
	err = get(service.client, credentials, apiVersion3+"search/jql", parameters, &response)
	if failures.Is(err, failures.KindNotFound) {
		err = get(service.client, credentials, apiVersion2+"search", parameters, &response)
	}
	if err != nil {
		return nil, err
	}
	results := make([]IssueSummary, 0, len(response.Issues))
	for _, found := range response.Issues {
		issue := found.issue(credentials.siteURL)
		results = append(results, IssueSummary{
			Key:            issue.Key,
			Summary:        issue.Summary,
			Type:           issue.Type,
			Status:         issue.Status,
			StatusCategory: issue.StatusCategory,
			Priority:       issue.Priority,
			URL:            issue.URL,
		})
	}
	return results, nil
}

// searchJQL turns what the user typed into a Jira query.
func searchJQL(query string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return myOpenIssues
	}
	if key := strings.ToUpper(query); issueKeyPattern.MatchString(key) {
		return `key = "` + key + `"`
	}
	words := strings.Join(strings.Fields(jqlReservedCharacters.Replace(query)), " ")
	if words == "" {
		return myOpenIssues
	}
	return `text ~ "` + words + `" ORDER BY updated DESC`
}
