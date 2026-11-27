package jira

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	searchResultLimit = 20
	searchFields      = "summary,status,issuetype"
	// myOpenIssues is what an empty search lists.
	myOpenIssues = "assignee = currentUser() AND statusCategory != Done ORDER BY updated DESC"
)

// jqlReservedCharacters break a text search; they become spaces.
var jqlReservedCharacters = strings.NewReplacer(
	`"`, " ", `\`, " ", "+", " ", "-", " ", "&", " ", "|", " ", "!", " ", "(", " ", ")", " ",
	"{", " ", "}", " ", "[", " ", "]", " ", "^", " ", "~", " ", "*", " ", "?", " ", ":", " ",
)

// SearchIssues finds issues: the user's open issues for an empty query, an
// issue by its key, or issues whose text matches the words.
func (service *Service) SearchIssues(query string) ([]IssueSummary, error) {
	credentials, err := service.credentials()
	if err != nil {
		return nil, err
	}
	parameters := url.Values{
		"jql":        {searchJQL(query)},
		"fields":     {searchFields},
		"maxResults": {strconv.Itoa(searchResultLimit)},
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
