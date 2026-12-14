package reviews

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// sonarCloudSite is the address used when no SonarQube Server is set.
const sonarCloudSite = "https://sonarcloud.io"

// sonarIssuesPageSize is the most issues Sonar sends in one page.
const sonarIssuesPageSize = 500

// sonarGateName names the quality gate among the builds of a branch.
const sonarGateName = "Quality gate"

// Types of Sonar issues.
const (
	SonarIssueBug             = "BUG"
	SonarIssueVulnerability   = "VULNERABILITY"
	SonarIssueCodeSmell       = "CODE_SMELL"
	SonarIssueSecurityHotspot = "SECURITY_HOTSPOT"
)

// sonar talks to SonarQube Server or SonarQube Cloud with a user token.
type sonar struct {
	client  *http.Client
	siteURL string
	token   string
}

// SonarIssue is an open issue Sonar found on a branch or a pull request.
type SonarIssue struct {
	Key string `json:"key"`
	// Path is the file of the issue, from the root of the project; empty for
	// an issue on the whole project.
	Path string `json:"path"`
	// Line is 0 for an issue on a whole file.
	Line int `json:"line"`
	// Type is BUG, VULNERABILITY, CODE_SMELL or SECURITY_HOTSPOT.
	Type string `json:"type"`
	// Severity is BLOCKER, CRITICAL, MAJOR, MINOR or INFO.
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Rule     string `json:"rule"`
	URL      string `json:"url"`
}

// SonarIssues are the open issues of the analysis of a branch.
type SonarIssues struct {
	// ProjectKey is empty when the project has no Sonar project.
	ProjectKey string       `json:"projectKey"`
	URL        string       `json:"url"`
	Issues     []SonarIssue `json:"issues"`
	// Total counts every issue, more than Issues holds when there are many.
	Total int `json:"total"`
}

// SonarIssuesRequest names the branch, and its pull request if it has one,
// whose issues are read.
type SonarIssuesRequest struct {
	ProjectID    string `json:"projectId"`
	WorktreePath string `json:"worktreePath"`
	Branch       string `json:"branch"`
	// PullRequestNumber is the open pull request of the branch, analysed
	// instead of the branch; 0 without one.
	PullRequestNumber int `json:"pullRequestNumber"`
}

// sonarTarget is what an analysis is of: a pull request, else a branch.
type sonarTarget struct {
	projectKey  string
	branch      string
	pullRequest int
	// folder is where Sonar reads the files from, from the root of the
	// repository, such as "app"; empty for the root.
	folder string
}

// notAnalysed says in a few words that the analysis does not exist yet.
func (target sonarTarget) notAnalysed() string {
	if target.pullRequest > 0 {
		return fmt.Sprintf("no analysis of pull request #%d yet", target.pullRequest)
	}
	return "no analysis of this branch yet"
}

// repositoryPath turns a path Sonar gives into one from the root of the
// repository.
func (target sonarTarget) repositoryPath(path string) string {
	if path == "" || target.folder == "" {
		return path
	}
	return target.folder + "/" + path
}

func (target sonarTarget) parameters() url.Values {
	parameters := url.Values{}
	if target.pullRequest > 0 {
		parameters.Set("pullRequest", strconv.Itoa(target.pullRequest))
	} else if target.branch != "" {
		parameters.Set("branch", target.branch)
	}
	return parameters
}

// authorization sends the token as the user name, which both SonarQube
// Server, whatever its version, and SonarQube Cloud accept.
func (server sonar) authorization() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(server.token+":"))
}

func (server sonar) get(path string, parameters url.Values, target any) error {
	address := server.siteURL + path
	if len(parameters) > 0 {
		address += "?" + parameters.Encode()
	}
	return call(server.client, apiRequest{
		service:       "Sonar",
		method:        http.MethodGet,
		address:       address,
		authorization: server.authorization(),
	}, target)
}

func (server sonar) account() (string, error) {
	var user struct {
		Login      string `json:"login"`
		Name       string `json:"name"`
		IsLoggedIn bool   `json:"isLoggedIn"`
	}
	if err := server.get("/api/users/current", nil, &user); err != nil {
		return "", err
	}
	if !user.IsLoggedIn {
		return "", refusedSonarToken()
	}
	return firstNonEmpty(user.Name, user.Login), nil
}

// webAddress is the page of the analysis on Sonar, extra naming more
// parameters such as the issue to open.
func (server sonar) webAddress(path string, target sonarTarget, extra url.Values) string {
	parameters := target.parameters()
	parameters.Set("id", target.projectKey)
	for name, values := range extra {
		parameters[name] = values
	}
	return server.siteURL + path + "?" + parameters.Encode()
}

// gate is the quality gate of the analysis; it is not built when the branch
// or the pull request was never analysed.
func (server sonar) gate(target sonarTarget) (*Build, error) {
	address := server.webAddress("/dashboard", target, nil)
	parameters := target.parameters()
	parameters.Set("projectKey", target.projectKey)
	var answer struct {
		ProjectStatus struct {
			Status     string `json:"status"`
			Conditions []struct {
				Status string `json:"status"`
			} `json:"conditions"`
		} `json:"projectStatus"`
	}
	if err := server.get("/api/qualitygates/project_status", parameters, &answer); err != nil {
		if err == errNotFoundResponse {
			return notAnalysedGate(target, address), nil
		}
		return nil, err
	}
	failed := 0
	for _, condition := range answer.ProjectStatus.Conditions {
		if condition.Status == sonarStatusError {
			failed++
		}
	}
	status, summary := sonarGateStatus(answer.ProjectStatus.Status, failed)
	if status == BuildNone {
		return notAnalysedGate(target, address), nil
	}
	return &Build{Provider: ProviderSonar, Name: sonarGateName, Status: status, Summary: summary, URL: address}, nil
}

func notAnalysedGate(target sonarTarget, address string) *Build {
	return &Build{Provider: ProviderSonar, Name: sonarGateName, Status: BuildNone, Summary: target.notAnalysed(), URL: address}
}

// sonarWithoutProject is the gate of a project whose Sonar project is not
// known, so that a connected Sonar always shows.
func sonarWithoutProject() Build {
	return Build{Provider: ProviderSonar, Name: sonarGateName, Status: BuildNone, Summary: "no Sonar project found: set its key in the settings"}
}

// States of a quality gate, as Sonar names them.
const (
	sonarStatusPassed  = "OK"
	sonarStatusWarning = "WARN"
	sonarStatusError   = "ERROR"
)

// sonarGateStatus turns the status of a quality gate into that of a build.
func sonarGateStatus(status string, failedConditions int) (string, string) {
	switch status {
	case sonarStatusPassed:
		return BuildPassing, "Quality gate passed"
	case sonarStatusWarning:
		return BuildUnstable, "Quality gate passed with warnings"
	case sonarStatusError:
		if failedConditions == 1 {
			return BuildFailing, "1 condition failed"
		}
		if failedConditions > 1 {
			return BuildFailing, fmt.Sprintf("%d conditions failed", failedConditions)
		}
		return BuildFailing, "Quality gate failed"
	}
	return BuildNone, ""
}

// issues reads the open issues of the analysis: those of the pull request,
// or the new ones of the branch.
func (server sonar) issues(target sonarTarget) (SonarIssues, error) {
	result := SonarIssues{
		ProjectKey: target.projectKey,
		URL:        server.webAddress("/project/issues", target, url.Values{"resolved": {"false"}}),
		Issues:     []SonarIssue{},
	}
	parameters := target.parameters()
	parameters.Set("componentKeys", target.projectKey)
	parameters.Set("resolved", "false")
	parameters.Set("ps", strconv.Itoa(sonarIssuesPageSize))
	if target.pullRequest == 0 {
		parameters.Set("inNewCodePeriod", "true")
	}
	var answer struct {
		Total  int `json:"total"`
		Issues []struct {
			Key       string `json:"key"`
			Rule      string `json:"rule"`
			Severity  string `json:"severity"`
			Component string `json:"component"`
			Line      int    `json:"line"`
			Message   string `json:"message"`
			Type      string `json:"type"`
		} `json:"issues"`
		Components []struct {
			Key  string `json:"key"`
			Path string `json:"path"`
		} `json:"components"`
	}
	if err := server.get("/api/issues/search", parameters, &answer); err != nil {
		if err == errNotFoundResponse {
			return result, nil
		}
		return SonarIssues{}, err
	}
	paths := make(map[string]string, len(answer.Components))
	for _, component := range answer.Components {
		paths[component.Key] = component.Path
	}
	for _, issue := range answer.Issues {
		path, found := paths[issue.Component]
		if !found {
			path = strings.TrimPrefix(issue.Component, target.projectKey+":")
			if path == target.projectKey {
				path = ""
			}
		}
		result.Issues = append(result.Issues, SonarIssue{
			Key:      issue.Key,
			Path:     target.repositoryPath(path),
			Line:     issue.Line,
			Type:     issue.Type,
			Severity: issue.Severity,
			Message:  issue.Message,
			Rule:     issue.Rule,
			URL:      server.webAddress("/project/issues", target, url.Values{"open": {issue.Key}}),
		})
	}
	result.Total = max(answer.Total, len(result.Issues))
	return result, nil
}

func refusedSonarToken() error {
	return failures.New(failures.KindInvalidInput, "Sonar refused the token")
}
